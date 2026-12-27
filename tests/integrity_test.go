package tests

import (
	"context"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"github.com/SteveKO00/ledger-guard/internal/policy"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

func (f *fixture) exec(t testing.TB, q string, a ...any) {
	t.Helper()
	_, e := f.db.Exec(q, a...)
	check(t, e)
}
func (f *fixture) metrics(t testing.TB) string {
	resp, e := http.Get(f.internal + "/metrics")
	check(t, e)
	defer resp.Body.Close()
	b, e := io.ReadAll(resp.Body)
	check(t, e)
	return string(b)
}
func concurrent(n int, fn func(int) response) []response {
	var wg sync.WaitGroup
	start := make(chan struct{})
	rs := make([]response, n)
	for i := range n {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; rs[i] = fn(i) }()
	}
	close(start)
	wg.Wait()
	return rs
}
func TestReplay20(t *testing.T) {
	f := setup(t)
	key := ledger.ID()
	rs := concurrent(20, func(int) response { return f.post(key, 200000) })
	for _, r := range rs {
		r.want(t, 201, "POSTED")
		if r.raw != rs[0].raw {
			t.Fatal("reply mismatch")
		}
	}
	f.verify(t, 0)
	if !strings.Contains(f.metrics(t), "lg_replay_total 19\n") {
		t.Fatal("replay metric")
	}
	f.post(key, 100).want(t, 409, "IDEMPOTENCY_CONFLICT")
	k := ledger.ID()
	f.post(k, 600000).want(t, 403, "LIMIT_EXCEEDED")
	f.post(k, 600000).want(t, 403, "LIMIT_EXCEEDED")
	f.verify(t, 1, 1)
	f.exec(t, "UPDATE clients SET active=false WHERE id=$1", f.actor)
	f.post(key, 200000).want(t, 401, "UNAUTHORIZED")
}
func TestBalanceRace(t *testing.T) {
	f := setup(t)
	f.post(ledger.ID(), 400000).want(t, 201, "POSTED")
	a := concurrent(2, func(int) response { return f.post(ledger.ID(), 400000) })
	if a[0].status != 201 {
		a[0], a[1] = a[1], a[0]
	}
	a[0].want(t, 201, "POSTED")
	a[1].want(t, 403, "INSUFFICIENT_FUNDS")
	f.expect(t, 200000, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift WHERE id=$1", f.a)
}
func TestAuditRollback(t *testing.T) {
	f := setup(t)
	key := ledger.ID()
	f.exec(t, "REVOKE INSERT ON audit_events FROM lg_poster")
	defer f.exec(t, "GRANT INSERT ON audit_events TO lg_poster")
	f.post(key, 200000).want(t, 503, "UNAVAILABLE")
	f.expect(t, 1000000, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 0, "SELECT count(*) FROM idempotency WHERE client_id=$1", f.actor)
	f.expect(t, 0, "SELECT count(*) FROM transfers WHERE source=$1", f.a)
	if !strings.Contains(f.metrics(t), "lg_audit_failures_total 1") {
		t.Fatal("missing signal")
	}
	f.exec(t, "GRANT INSERT ON audit_events TO lg_poster")
	f.post(key, 200000).want(t, 201, "POSTED")
	f.verify(t, 0)
	for _, q := range []string{"DELETE FROM audit_events", "UPDATE entries SET delta=0", "DELETE FROM transfers"} {
		if _, e := f.api.Store.DB.Exec(q); e == nil {
			t.Fatal("runtime write allowed")
		}
	}
}
func TestAuthAndReversal(t *testing.T) {
	f := setup(t)
	other := setup(t)
	k := ledger.ID()
	r := f.post(k, 200000)
	r.want(t, 201, "POSTED")
	path := "/v1/transfers/" + r.result.ID
	f.call("GET", path, f.key, "", "").want(t, 200, "")
	f.call("GET", path, other.key, "", "").want(t, 403, "FORBIDDEN")
	f.call("POST", "/v1/transfers", other.key, k, f.body(200000)).want(t, 403, "FORBIDDEN")
	f.exec(t, "UPDATE accounts SET owner_id=$1 WHERE id=$2", other.actor, f.a)
	f.post(k, 200000).want(t, 403, "FORBIDDEN")
	f.exec(t, "UPDATE accounts SET owner_id=$1 WHERE id=$2", f.actor, f.a)
	for range 2 {
		f.call("POST", path+"/reverse", f.key, k, "").want(t, 201, "POSTED")
	}
	f.call("POST", path+"/reverse", f.key, ledger.ID(), "").want(t, 403, "ALREADY_REVERSED")
	f.expect(t, 1000000, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 1, "SELECT count(*) FROM transfers WHERE reversal_of=$1", r.result.ID)
	f.expect(t, 0, "SELECT count(*) FROM drift WHERE id=$1", f.a)
	f.exec(t, "UPDATE accounts SET balance=balance+1 WHERE id=$1", f.a)
	f.expect(t, 1, "SELECT count(*) FROM drift WHERE id=$1", f.a)
	f.exec(t, "UPDATE accounts SET balance=balance-1 WHERE id=$1", f.a)
}
func TestSchemaAndCanary(t *testing.T) {
	f := setup(t)
	body := f.body(123)
	mark := "synthetic-CANARY-" + ledger.ID()
	for _, v := range []string{"0", "-1", "1.2", "1e3", "9223372036854775808", "null", `"123"`} {
		f.call("POST", "/v1/transfers", f.key, mark, strings.Replace(body, "123,", v+",", 1)).want(t, 400, "INVALID_REQUEST")
	}
	for _, v := range []string{body + body, strings.Replace(body, f.b, f.a, 1), strings.Replace(body, f.b, "fake", 1), strings.Replace(body, "VND", "USD", 1), `{"currency":"VND",` + body[1:], `{"secret":"` + mark + `",` + body[1:]} {
		f.call("POST", "/v1/transfers", f.key, mark, v).want(t, 400, "INVALID_REQUEST")
	}
	r := f.call("POST", "/v1/transfers", mark, mark, body)
	r.want(t, 401, "UNAUTHORIZED")
	f.post("", 200000).want(t, 400, "INVALID_KEY")
	f.post(mark, 200000).want(t, 201, "POSTED")
	if strings.Contains(f.metrics(t)+r.raw, mark) {
		t.Fatal("leak")
	}
	for _, v := range []string{mark, f.key} {
		f.expect(t, 0, "SELECT count(*) FROM (SELECT payload FROM audit_events UNION ALL SELECT payload FROM outbox) x WHERE position($1 IN payload::text)>0", v)
	}
}
func TestRateLimit(t *testing.T) {
	f := setup(t)
	f.api.Store.Policy.RPM = 1
	k := ledger.ID()
	f.post(k, 200000).want(t, 201, "POSTED")
	r := f.post(ledger.ID(), 10)
	r.want(t, 429, "RATE_LIMITED")
	if r.h.Get("Retry-After") == "" {
		t.Fatal("retry hint missing")
	}
	f.post(k, 200000).want(t, 201, "POSTED")
	f.verify(t, 0, 1)
}
func TestPolicy(t *testing.T) {
	f := setup(t)
	f.api.Store.Policy = policy.Config{}
	k := ledger.ID()
	f.post(k, 100).want(t, 503, "POLICY_INVALID")
	f.api.Store.Policy = policy.Default()
	f.post(k, 100).want(t, 201, "POSTED")
}
func TestStrict(t *testing.T) {
	for _, target := range []string{"s3", "sqs"} {
		t.Run(target, func(t *testing.T) {
			f := setup(t)
			f.exec(t, "INSERT INTO health VALUES('s3',true,now()),('sqs',true,now()) ON CONFLICT(target) DO UPDATE SET ok=true,checked_at=now()")
			f.exec(t, "UPDATE health SET ok=false WHERE target=$1", target)
			k := ledger.ID()
			r := f.post(k, 200000)
			r.want(t, 201, "POSTED")
			f.api.Store.Policy.Strict = true
			f.exec(t, "UPDATE health SET ok=true, checked_at=now()-interval '1 minute'")
			f.post(ledger.ID(), 1).want(t, 503, "DESTINATION_UNAVAILABLE")
			f.exec(t, "UPDATE health SET ok=(target<>$1),checked_at=now()", target)
			retry := ledger.ID()
			f.post(retry, 1).want(t, 503, "DESTINATION_UNAVAILABLE")
			f.post(k, 200000).want(t, 201, "POSTED")
			f.call("GET", "/v1/transfers/"+r.result.ID, f.key, "", "").want(t, 200, "")
			f.exec(t, "UPDATE health SET ok=true,checked_at=now()")
			f.post(retry, 1).want(t, 201, "POSTED")
		})
	}
}
func TestTimeoutBeforeCommit(t *testing.T) {
	f := setup(t)
	tx, e := f.db.Begin()
	check(t, e)
	defer tx.Rollback()
	_, e = tx.Exec("SELECT id FROM accounts WHERE id=$1 FOR UPDATE", f.a)
	check(t, e)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	r, e := ledger.Parse([]byte(f.body(200000)))
	check(t, e)
	k := ledger.ID()
	if _, e = f.api.Store.Apply(ctx, f.actor, ledger.Digest(f.key), k, r, ""); e == nil {
		t.Fatal("timeout required")
	}
	check(t, tx.Rollback())
	f.expect(t, 0, "SELECT count(*) FROM idempotency WHERE client_id=$1", f.actor)
	f.post(k, 200000).want(t, 201, "POSTED")
	f.verify(t, 0)
}
func TestLostReply(t *testing.T) {
	f := setup(t)
	k := ledger.ID()
	_ = f.post(k, 200000)
	r := f.post(k, 200000)
	r.want(t, 201, "POSTED")
	if r.h.Get("Idempotent-Replay") != "true" {
		t.Fatal("replay missing")
	}
	f.verify(t, 0)
}
func TestDBDown(t *testing.T) {
	f := setup(t)
	check(t, f.api.Store.DB.Close())
	f.post(ledger.ID(), 200000).want(t, 503, "UNAVAILABLE")
	for path, want := range map[string]int{"/ready": 503, "/live": 200} {
		r, e := http.Get(f.internal + path)
		check(t, e)
		r.Body.Close()
		if r.StatusCode != want {
			t.Fatal("health mismatch")
		}
	}
	f.expect(t, 0, "SELECT count(*) FROM transfers WHERE source=$1", f.a)
}
func BenchmarkTransfer(b *testing.B) {
	f := setup(b)
	f.api.Store.Policy.RPM = 10000000
	b.ResetTimer()
	for range b.N {
		f.post(ledger.ID(), 1).want(b, 201, "POSTED")
	}
}

func TestRotationWhileWaiting(t *testing.T) {
	f := setup(t)
	tx, e := f.db.Begin()
	check(t, e)
	defer tx.Rollback()
	_, e = tx.Exec("SELECT id FROM accounts WHERE id=$1 FOR UPDATE", f.a)
	check(t, e)
	k := ledger.ID()
	done := make(chan response, 1)
	go func() { done <- f.post(k, 1) }()
	deadline := time.Now().Add(2 * time.Second)
	for {
		var waiting bool
		check(t, f.db.QueryRow("SELECT EXISTS(SELECT FROM pg_stat_activity WHERE usename='lg_api' AND wait_event_type='Lock' AND query LIKE '%lock_wallets%')").Scan(&waiting))
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("wallet lock not observed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	replacement := ledger.Secret()
	f.exec(t, "UPDATE clients SET key_digest=$1 WHERE id=$2", ledger.Digest(replacement), f.actor)
	check(t, tx.Commit())
	denied := <-done
	denied.want(t, 403, "FORBIDDEN")
	f.expect(t, 0, "SELECT count(*) FROM idempotency WHERE client_id=$1", f.actor)
	f.key = replacement
	posted := f.post(k, 1)
	posted.want(t, 201, "POSTED")
	for _, r := range []response{denied, posted} {
		ref := r.h.Get("X-Request-ID")
		if !ledger.ValidID(ref) || strings.Contains(f.metrics(t), ref) {
			t.Fatal("invalid reference")
		}
		f.expect(t, 1, "SELECT count(*) FROM audit_events WHERE payload->>'request_id'=$1", ref)
	}
}

func TestOppositeAndBudget(t *testing.T) {
	f := setup(t)
	rs := concurrent(2, func(i int) response {
		body := f.body(1)
		if i == 1 {
			body = strings.NewReplacer(f.a, f.b, f.b, f.a).Replace(body)
		}
		return f.call("POST", "/v1/transfers", f.key, ledger.ID(), body)
	})
	for _, r := range rs {
		r.want(t, 201, "POSTED")
	}
	f.expect(t, 1000000, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift")
	f = setup(t)
	f.api.Store.Policy.RPM = 1
	// Keep the race away from a fixed-window boundary.
	if time.Now().UTC().Second() >= 58 {
		time.Sleep(2 * time.Second)
	}
	rs = concurrent(4, func(int) response { return f.post(ledger.ID(), 1) })
	var success int
	for _, r := range rs {
		if r.status == 201 {
			success++
		} else {
			r.want(t, 429, "RATE_LIMITED")
		}
	}
	if success != 1 {
		t.Fatal("budget mismatch")
	}
}

func TestCanonicalReplay(t *testing.T) {
	f := setup(t)
	k := ledger.ID()
	first := f.post(k, 1)
	first.want(t, 201, "POSTED")
	replay := f.call("POST", "/v1/transfers", f.key, k, " \n"+f.body(1))
	if replay.raw != first.raw || replay.h.Get("Idempotent-Replay") != "true" {
		t.Fatal("normalization")
	}
	f.post(k, 2).want(t, 409, "IDEMPOTENCY_CONFLICT")
}
