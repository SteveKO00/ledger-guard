package tests

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/SteveKO00/ledger-guard/internal/adapters/localaws"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"github.com/SteveKO00/ledger-guard/internal/outbox"
	"os"
	"strings"
	"testing"
	"time"
)

func TestEndpoint(t *testing.T) {
	for _, v := range []string{"", "https://sqs.us-east-1.amazonaws.com/a", "http://127.0.0.1:9297/a", "https://127.0.0.1:9297@localhost/a", "https://127.0.0.1:9297/../x"} {
		t.Setenv("AWS_ENDPOINT_URL", v)
		if localaws.ValidQueue(v) {
			t.Fatal("accepted queue")
		}
		if _, e := localaws.New(); e == nil {
			t.Fatal("accepted endpoint")
		}
	}
}
func TestAWS(t *testing.T) {
	if os.Getenv("LG_AWS_TEST") != "1" {
		t.Skip("use make aws-test")
	}
	ctx := context.Background()
	c, e := localaws.New()
	check(t, e)
	_, e = c.Object(ctx, "PUT", "lg-guard", nil)
	check(t, e)
	_, e = c.Object(ctx, "PUT", "lg-guard/probe", []byte("roundtrip"))
	check(t, e)
	b, e := c.Object(ctx, "GET", "lg-guard/probe", nil)
	check(t, e)
	if string(b) != "roundtrip" {
		t.Fatal("s3 mismatch")
	}
	t.Log("S3 PUT and GET passed")
	q, e := c.Queue(ctx, "CreateQueue", localaws.Args{"QueueName": "lg-check"})
	check(t, e)
	_, e = c.Queue(ctx, "SendMessage", localaws.Args{"QueueUrl": q.QueueUrl, "MessageBody": "roundtrip"})
	check(t, e)
	m, e := c.Queue(ctx, "ReceiveMessage", localaws.Args{"QueueUrl": q.QueueUrl, "WaitTimeSeconds": 1})
	check(t, e)
	if len(m.Messages) != 1 || m.Messages[0].Body != "roundtrip" {
		t.Fatal("sqs mismatch")
	}
	_, e = c.Queue(ctx, "DeleteMessage", localaws.Args{"QueueUrl": q.QueueUrl, "ReceiptHandle": m.Messages[0].ReceiptHandle})
	check(t, e)
	t.Log("SQS send, receive and delete passed")
}

func TestAWSWorker(t *testing.T) {
	if os.Getenv("LG_AWS_TEST") != "1" {
		t.Skip("use make aws-test")
	}
	ctx := context.Background()
	c, e := localaws.New()
	check(t, e)
	f := setup(t)
	w := outbox.Worker{Client: c, DB: open(t, "lg_worker")}
	check(t, w.Bootstrap(ctx, "worker-test"))
	check(t, w.Probe(ctx))
	k := ledger.ID()
	r := f.post(k, 200000)
	r.want(t, 201, "POSTED")
	j, e := w.Claim(ctx, "sqs")
	check(t, e)
	check(t, w.Dispatch(ctx, j))
	if _, e = w.Claim(ctx, "sqs"); !errors.Is(e, sql.ErrNoRows) {
		t.Fatal("live lease stolen")
	}
	f.exec(t, "UPDATE outbox SET available_at=now() WHERE event_id=$1", j.ID)
	check(t, w.Deliver(ctx, "sqs"))
	if w.Finish(ctx, j, nil) == nil {
		t.Fatal("stale lease accepted")
	}
	check(t, w.Consume(ctx))
	check(t, w.Consume(ctx))
	f.expect(t, 1, "SELECT count(*) FROM projection WHERE transfer_id=$1", r.result.ID)
	f.expect(t, 1, "SELECT count(*) FROM inbox WHERE event_id=$1", j.ID)
	f.verify(t, 0)
	audit, e := w.Claim(ctx, "s3")
	check(t, e)
	check(t, w.Dispatch(ctx, audit))
	check(t, w.Dispatch(ctx, audit))
	check(t, w.Finish(ctx, audit, nil))
	b, e := c.Object(ctx, "GET", w.Bucket+"/audit/"+audit.ID+".json", nil)
	check(t, e)
	if string(b) != string(audit.Payload) {
		t.Fatal("audit mismatch")
	}
	check(t, w.Report(ctx))
	t.Log("expired lease, duplicate SQS delivery, S3 audit and reconciliation report passed")
	event, e := outbox.Decode(j.Payload)
	check(t, e)
	// Simulate a committed projection with a failed ACK and retry after visibility.
	check(t, w.Send(ctx, w.Queue, j.Payload))
	receipt, e := w.Receive(ctx, w.Queue)
	check(t, e)
	check(t, outbox.Project(ctx, w.DB, event))
	if w.Ack(ctx, w.Queue+"-missing", receipt) == nil {
		t.Fatal("expected failed ACK")
	}
	time.Sleep(2200 * time.Millisecond)
	check(t, w.Consume(ctx))
	event.Version = 2
	bad, _ := json.Marshal(event)
	event.Version = 1
	event.Amount++
	altered, _ := json.Marshal(event)
	for _, body := range [][]byte{bad, altered} {
		check(t, w.Send(ctx, w.Queue, body))
		check(t, w.Consume(ctx))
	}
	one, e := w.Receive(ctx, w.DLQ)
	check(t, e)
	two, e := w.Receive(ctx, w.DLQ)
	check(t, e)
	if strings.Contains(one.Body, ledger.Digest(string(altered))) {
		one, two = two, one
	}
	if w.Redrive(ctx, one, ledger.Digest(string(altered))) == nil {
		t.Fatal("mismatched review")
	}
	check(t, w.Redrive(ctx, two, ledger.Digest(string(altered))))
	check(t, w.Redrive(ctx, one, ledger.Digest(string(bad))))
	check(t, w.Consume(ctx))
	check(t, w.Consume(ctx))
	event.ID = ledger.ID()
	if !errors.Is(outbox.Project(ctx, w.DB, event), outbox.ErrConflict) {
		t.Fatal("changed event ID accepted")
	}
	f.expect(t, 0, "SELECT count(*) FROM inbox WHERE event_id=$1", event.ID)
	f.expect(t, 1, "SELECT count(*) FROM projection WHERE transfer_id=$1 AND amount=200000", r.result.ID)
	f.expect(t, 2, "SELECT count(*) FROM quarantine WHERE source_event=$1", j.ID)
	f.verify(t, 0)
	t.Log("quarantine and reviewed redrive passed")
	f.exec(t, "UPDATE outbox SET attempts=7,sent_at=NULL,available_at=now() WHERE event_id=$1", j.ID)
	last, e := w.Claim(ctx, "sqs")
	check(t, e)
	if w.Finish(ctx, last, errors.New("outage")) == nil {
		t.Fatal("failure lost")
	}
	f.expect(t, 1, "SELECT count(*) FROM outbox WHERE dead AND attempts=8 AND event_id=$1", j.ID)
	f.exec(t, "UPDATE outbox SET attempts=0,dead=false,available_at=now() WHERE dead AND event_id=$1", j.ID)
	check(t, w.Deliver(ctx, "sqs"))
	check(t, w.Consume(ctx))
	f.verify(t, 0)
	f.expect(t, 1, "SELECT count(*) FROM projection WHERE transfer_id=$1", r.result.ID)
	for _, dest := range []string{"s3", "sqs"} {
		t.Run(dest, func(t *testing.T) {
			goodB, goodQ := w.Bucket, w.Queue
			if dest == "s3" {
				w.Bucket = "missing-bucket"
			} else {
				w.Queue = goodQ + "-missing"
			}
			if w.Probe(ctx) == nil {
				t.Fatal("missing resource not detected")
			}
			f.api.Store.Policy.Strict = false
			f.post(ledger.ID(), 10).want(t, 201, "POSTED")
			if w.Deliver(ctx, dest) == nil {
				t.Fatal("expected outage")
			}
			f.expect(t, 1, "SELECT count(*) FROM outbox WHERE target=$1 AND attempts>0 AND sent_at IS NULL AND available_at>now()", dest)
			f.api.Store.Policy.Strict = true
			retry := ledger.ID()
			f.post(retry, 10).want(t, 503, "DESTINATION_UNAVAILABLE")
			f.post(k, 200000).want(t, 201, "POSTED")
			w.Bucket, w.Queue = goodB, goodQ
			check(t, w.Probe(ctx))
			f.post(retry, 10).want(t, 201, "POSTED")
			f.exec(t, "UPDATE outbox SET available_at=now() WHERE sent_at IS NULL")
			for _, d := range []string{"s3", "sqs"} {
				for i := 0; i < 30; i++ {
					e = w.Deliver(ctx, d)
					if errors.Is(e, sql.ErrNoRows) {
						break
					}
					check(t, e)
					if d == "sqs" {
						check(t, w.Consume(ctx))
					}
				}
			}
			f.expect(t, 0, "SELECT count(*) FROM outbox WHERE sent_at IS NULL")
			f.expect(t, 0, "SELECT count(*) FROM drift")
			f.expect(t, 0, "SELECT count(*) FROM transfers t LEFT JOIN projection p ON p.transfer_id=t.id WHERE p.transfer_id IS NULL")
		})
	}
}
