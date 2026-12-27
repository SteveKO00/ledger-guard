package outbox

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/SteveKO00/ledger-guard/internal/adapters/localaws"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"io"
	"time"
)

type Event struct {
	Version  int    `json:"schema_version"`
	ID       string `json:"event_id"`
	Transfer string `json:"transfer_id"`
	Amount   int64  `json:"amount_vnd"`
	Kind     string `json:"kind"`
}

func Decode(b []byte) (Event, error) {
	var e Event
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&e) != nil || d.Decode(new(any)) != io.EOF || e.Version != 1 || e.Kind != "TransferPosted" || !ledger.ValidID(e.ID) || !ledger.ValidID(e.Transfer) || e.Amount < 1 {
		return Event{}, errors.New("invalid event")
	}
	return e, nil
}

type Worker struct {
	DB                 *sql.DB
	Client             *localaws.Client
	Queue, DLQ, Bucket string
}
type Job struct {
	ID, Target, Lease string
	Payload           []byte
	Attempts          int
}

func (w *Worker) Bootstrap(ctx context.Context, name string) error {
	w.Bucket = "lg-" + name
	if _, e := w.Client.Object(ctx, "PUT", w.Bucket, nil); e != nil {
		return e
	}
	for suffix, dest := range map[string]*string{"-posted": &w.Queue, "-dlq": &w.DLQ} {
		r, e := w.Client.Queue(ctx, "CreateQueue", localaws.Args{"QueueName": w.Bucket + suffix, "Attributes": map[string]string{"VisibilityTimeout": "2"}})
		if e != nil {
			return e
		}
		*dest = r.QueueUrl
	}
	return nil
}
func (w *Worker) Probe(ctx context.Context) error {
	_, s3 := w.Client.Object(ctx, "HEAD", w.Bucket, nil)
	_, sqs := w.Client.Queue(ctx, "GetQueueAttributes", localaws.Args{"QueueUrl": w.Queue, "AttributeNames": []string{"QueueArn"}})
	for dest, e := range map[string]error{"s3": s3, "sqs": sqs} {
		if _, err := w.DB.ExecContext(ctx, "INSERT INTO health VALUES($1,$2,clock_timestamp()) ON CONFLICT(target) DO UPDATE SET ok=excluded.ok,checked_at=excluded.checked_at", dest, e == nil); err != nil {
			return err
		}
	}
	return errors.Join(s3, sqs)
}
func (w *Worker) Claim(ctx context.Context, target string) (j Job, err error) {
	j.Lease = ledger.ID()
	j.Target = target
	err = w.DB.QueryRowContext(ctx, `UPDATE outbox SET lease=$2, attempts=attempts+1,available_at=clock_timestamp()+interval '15 seconds'
 WHERE target=$1 AND event_id=(SELECT event_id FROM outbox WHERE target=$1 AND sent_at IS NULL AND NOT dead AND available_at<=clock_timestamp()
 ORDER BY available_at FOR UPDATE SKIP LOCKED LIMIT 1) RETURNING event_id,payload,attempts`, target, j.Lease).Scan(&j.ID, &j.Payload, &j.Attempts)
	return
}
func (w *Worker) Send(ctx context.Context, queue string, b []byte) error {
	_, e := w.Client.Queue(ctx, "SendMessage", localaws.Args{"QueueUrl": queue, "MessageBody": string(b)})
	return e
}
func (w *Worker) Dispatch(ctx context.Context, j Job) error {
	if j.Target == "s3" {
		_, e := w.Client.Object(ctx, "PUT", w.Bucket+"/audit/"+j.ID+".json", j.Payload)
		return e
	}
	return w.Send(ctx, w.Queue, j.Payload)
}
func (w *Worker) Finish(ctx context.Context, j Job, delivery error) error {
	var jitter [1]byte
	rand.Read(jitter[:])
	delay := (1<<min(j.Attempts, 6))*1000 + int(jitter[0])
	var status localaws.Status
	permanent := errors.As(delivery, &status) && status >= 400 && status < 500 && status != 408 && status != 429 && status != 404
	res, e := w.DB.ExecContext(ctx, `UPDATE outbox SET lease=NULL,sent_at=CASE WHEN $4 THEN clock_timestamp() END,
 dead=NOT $4 AND (attempts>=8 OR $5),available_at=clock_timestamp()+$6*interval '1 millisecond'
 WHERE target=$1 AND event_id=$2 AND lease=$3`, j.Target, j.ID, j.Lease, delivery == nil, permanent, delay)
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if e != nil || n != 1 {
		return errors.New("lease lost")
	}
	return delivery
}
func (w *Worker) Deliver(ctx context.Context, target string) error {
	j, e := w.Claim(ctx, target)
	if e != nil {
		return e
	}
	return w.Finish(ctx, j, w.Dispatch(ctx, j))
}
func (w *Worker) Receive(ctx context.Context, q string) (localaws.Message, error) {
	r, e := w.Client.Queue(ctx, "ReceiveMessage", localaws.Args{"QueueUrl": q, "MaxNumberOfMessages": 1})
	if e != nil {
		return localaws.Message{}, e
	}
	if len(r.Messages) == 0 {
		return localaws.Message{}, sql.ErrNoRows
	}
	return r.Messages[0], nil
}
func (w *Worker) Ack(ctx context.Context, q string, m localaws.Message) error {
	_, e := w.Client.Queue(ctx, "DeleteMessage", localaws.Args{"QueueUrl": q, "ReceiptHandle": m.ReceiptHandle})
	return e
}

var ErrConflict = errors.New("event identity conflict")

func Project(ctx context.Context, db *sql.DB, e Event) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	digest := ledger.Digest(fmt.Sprintf("%s/%s/%d", e.ID, e.Transfer, e.Amount))
	res, err := tx.ExecContext(ctx, "INSERT INTO inbox(consumer,event_id,content_digest) VALUES('reconcile-v1',$1,$2) ON CONFLICT DO NOTHING", e.ID, digest)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		var matches bool
		if err = tx.QueryRowContext(ctx, "SELECT coalesce(content_digest=$2,false) FROM inbox WHERE consumer='reconcile-v1' AND event_id=$1", e.ID, digest).Scan(&matches); err != nil {
			return err
		}
		if !matches {
			return ErrConflict
		}
	} else {
		res, err = tx.ExecContext(ctx, "INSERT INTO projection(transfer_id,amount) VALUES($1,$2) ON CONFLICT DO NOTHING", e.Transfer, e.Amount)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrConflict
		}
	}
	return tx.Commit()
}

type rejection struct {
	Digest string `json:"digest"`
	Reason string `json:"reason"`
}

func (w *Worker) Consume(ctx context.Context) error {
	m, err := w.Receive(ctx, w.Queue)
	if err != nil {
		return err
	}
	event, err := Decode([]byte(m.Body))
	reason := "INVALID_EVENT"
	if err == nil {
		err = Project(ctx, w.DB, event)
		if err == nil {
			return w.Ack(ctx, w.Queue, m)
		}
		if !errors.Is(err, ErrConflict) {
			return err
		}
		reason = "CONFLICT"
	}
	// Recover references only from parseable envelopes. Never forward the raw body.
	var ref struct {
		ID       string `json:"event_id"`
		Transfer string `json:"transfer_id"`
	}
	if json.Unmarshal([]byte(m.Body), &ref) != nil || !ledger.ValidID(ref.ID) || !ledger.ValidID(ref.Transfer) {
		ref.ID = ""
		ref.Transfer = ""
	}
	r := rejection{ledger.Digest(m.Body), reason}
	if _, err = w.DB.ExecContext(ctx, "INSERT INTO quarantine(digest,source_event,source_transfer,reason) VALUES($1,NULLIF($2,'')::uuid,NULLIF($3,'')::uuid,$4) ON CONFLICT DO NOTHING", r.Digest, ref.ID, ref.Transfer, reason); err != nil {
		return err
	}
	body, _ := json.Marshal(r)
	if err = w.Send(ctx, w.DLQ, body); err != nil {
		return err
	}
	return w.Ack(ctx, w.Queue, m)
}

// Redrive uses the reviewed receipt, not the next message in the queue.
// The only replacement is the corresponding original outbox payload.
func (w *Worker) Redrive(ctx context.Context, m localaws.Message, approvedDigest string) error {
	var r rejection
	if json.Unmarshal([]byte(m.Body), &r) != nil || len(approvedDigest) != 64 || r.Digest != approvedDigest || m.ReceiptHandle == "" {
		return errors.New("unreviewed rejection")
	}
	var source []byte
	if err := w.DB.QueryRowContext(ctx, `SELECT o.payload FROM quarantine q JOIN outbox o
 ON o.target='sqs' AND o.event_id=q.source_event AND o.payload->>'transfer_id'=q.source_transfer::text
 WHERE q.digest=$1 AND q.reason=$2 AND o.payload->>'event_id'=o.event_id::text`, approvedDigest, r.Reason).Scan(&source); err != nil {
		return err
	}
	if _, err := Decode(source); err != nil {
		return err
	}
	if err := w.Send(ctx, w.Queue, source); err != nil {
		return err
	}
	return w.Ack(ctx, w.DLQ, m)
}
func (w *Worker) Report(ctx context.Context) error {
	var count int64
	if e := w.DB.QueryRowContext(ctx, "SELECT count(*) FROM drift").Scan(&count); e != nil {
		return e
	}
	_, e := w.Client.Object(ctx, "PUT", w.Bucket+"/reports/"+time.Now().UTC().Format("2006-01-02")+".json", []byte(fmt.Sprintf(`{"drift":%d}`, count)))
	return e
}
