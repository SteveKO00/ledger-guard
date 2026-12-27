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
func Project(ctx context.Context, db *sql.DB, e Event) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "INSERT INTO inbox(consumer,event_id) VALUES('reconcile-v1',$1) ON CONFLICT DO NOTHING", e.ID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 1 {
		if _, err = tx.ExecContext(ctx, "INSERT INTO projection(transfer_id,amount) VALUES($1,$2)", e.Transfer, e.Amount); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (w *Worker) Consume(ctx context.Context) error {
	m, e := w.Receive(ctx, w.Queue)
	if e != nil {
		return e
	}
	event, e := Decode([]byte(m.Body))
	if e != nil {
		// Never forward untrusted bodies. Keep only a digest for reviewed recovery.
		b, _ := json.Marshal(map[string]string{"reason": "INVALID_EVENT", "digest": ledger.Digest(m.Body)})
		if e = w.Send(ctx, w.DLQ, b); e != nil {
			return e
		}
	} else if e = Project(ctx, w.DB, event); e != nil {
		return e
	}
	return w.Ack(ctx, w.Queue, m)
}
func (w *Worker) Redrive(ctx context.Context, reviewed []byte) error {
	if _, e := Decode(reviewed); e != nil {
		return e
	}
	m, e := w.Receive(ctx, w.DLQ)
	if e != nil {
		return e
	}
	var rejection struct{ Digest, Reason string }
	if json.Unmarshal([]byte(m.Body), &rejection) != nil || rejection.Reason != "INVALID_EVENT" || len(rejection.Digest) != 64 {
		return errors.New("unknown rejection")
	}
	if e = w.Send(ctx, w.Queue, reviewed); e != nil {
		return e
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
