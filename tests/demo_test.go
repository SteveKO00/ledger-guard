package tests

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/SteveKO00/ledger-guard/internal/adapters"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"github.com/SteveKO00/ledger-guard/internal/policy"
	"github.com/SteveKO00/ledger-guard/internal/transport"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

type fixture struct {
	db                              *sql.DB
	api                             *transport.Server
	url, internal, key, actor, a, b string
}

func check(t testing.TB, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func open(t testing.TB, user string) *sql.DB {
	t.Helper()
	db, e := adapters.Open(user)
	check(t, e)
	t.Cleanup(func() { db.Close() })
	return db
}
func setup(t testing.TB) *fixture {
	t.Helper()
	if os.Getenv("LG_SOCKET") == "" {
		t.Fatal("run make test to start private PostgreSQL")
	}
	f := &fixture{db: open(t, "lg_owner"), key: ledger.Secret(), actor: ledger.ID(), a: ledger.ID(), b: ledger.ID()}
	tx, e := f.db.Begin()
	check(t, e)
	defer tx.Rollback()
	_, e = tx.Exec("INSERT INTO clients VALUES($1,$2,'operator',true)", f.actor, ledger.Digest(f.key))
	check(t, e)
	for id, bal := range map[string]int64{f.a: 1000000, f.b: 100000} {
		_, e = tx.Exec("INSERT INTO accounts(id,owner_id,balance) VALUES($1,$2,$3)", id, f.actor, bal)
		check(t, e)
		_, e = tx.Exec("INSERT INTO entries(batch,account_id,delta) VALUES($1,$2,$3::bigint),($1,NULL,-$3::bigint)", ledger.ID(), id, bal)
		check(t, e)
	}
	check(t, tx.Commit())
	f.api = &transport.Server{Store: &adapters.Store{DB: open(t, "lg_api"), Policy: policy.Default()}}
	s := httptest.NewServer(f.api.Mux())
	t.Cleanup(s.Close)
	f.url = s.URL
	h := httptest.NewServer(f.api.Internal())
	t.Cleanup(h.Close)
	f.internal = h.URL
	return f
}
func (f *fixture) body(n int) string {
	return fmt.Sprintf(`{"source_account_id":"%s","destination_account_id":"%s","amount_vnd":%d,"currency":"VND"}`, f.a, f.b, n)
}

type response struct {
	status int
	raw    string
	h      http.Header
	result ledger.Result
}

func (f *fixture) call(method, path, auth, key, body string) response {
	req, e := http.NewRequest(method, f.url+path, strings.NewReader(body))
	if e != nil {
		panic(e)
	}
	req.Header.Set("X-API-Key", auth)
	req.Header.Set("Idempotency-Key", key)
	req.Header.Set("Content-Type", "application/json")
	resp, e := http.DefaultClient.Do(req)
	if e != nil {
		panic(e)
	}
	defer resp.Body.Close()
	b, e := io.ReadAll(resp.Body)
	if e != nil {
		panic(e)
	}
	v := response{status: resp.StatusCode, raw: string(b), h: resp.Header}
	_ = json.Unmarshal(b, &v.result)
	return v
}
func (f *fixture) post(key string, n int) response {
	return f.call("POST", "/v1/transfers", f.key, key, f.body(n))
}
func (r response) want(t testing.TB, status int, code string) {
	t.Helper()
	if r.status != status || r.result.Code != code {
		t.Fatalf("got HTTP %d code %s, want %d %s", r.status, r.result.Code, status, code)
	}
}
func (f *fixture) expect(t testing.TB, n int64, q string, args ...any) {
	t.Helper()
	var got int64
	check(t, f.db.QueryRow(q, args...).Scan(&got))
	if got != n {
		t.Fatalf("query %s: got %d want %d", q, got, n)
	}
}
func (f *fixture) verify(t testing.TB, denied int64, extra ...int64) {
	t.Helper()
	f.expect(t, 800000, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 300000, "SELECT balance FROM accounts WHERE id=$1", f.b)
	f.expect(t, 2, "SELECT count(*) FROM entries WHERE transfer_id IS NOT NULL AND account_id IN ($1,$2)", f.a, f.b)
	f.expect(t, 0, "SELECT sum(delta) FROM entries WHERE transfer_id IS NOT NULL AND account_id IN ($1,$2)", f.a, f.b)
	ref := ledger.Digest(f.actor)[:24]
	f.expect(t, 1, "SELECT count(*) FROM audit_events WHERE payload->>'actor_ref'=$1 AND payload->>'outcome'='POSTED'", ref)
	f.expect(t, denied, "SELECT count(*) FROM audit_events WHERE payload->>'actor_ref'=$1 AND payload->>'outcome'='DENIED' AND payload->>'reason_code'='LIMIT_EXCEEDED'", ref)
	total := 1 + denied
	for _, count := range extra {
		total += count
	}
	f.expect(t, total, "SELECT count(*) FROM outbox WHERE kind='AuditRecorded' AND payload->>'actor_ref'=$1", ref)
	f.expect(t, 1, "SELECT count(*) FROM outbox o JOIN transfers t ON o.payload->>'transfer_id'=t.id::text WHERE source=$1 AND kind='TransferPosted'", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift WHERE id IN ($1,$2)", f.a, f.b)
}
func TestDemo(t *testing.T) {
	f := setup(t)
	t.Run("post", func(t *testing.T) {
		f.post(ledger.ID(), 200000).want(t, 201, "POSTED")
		f.verify(t, 0)
		t.Log("201 POSTED A=800000 B=300000 entries=2 sum=0 posted_events=1 audits=1")
	})
	t.Run("limit", func(t *testing.T) {
		f.post(ledger.ID(), 600000).want(t, 403, "LIMIT_EXCEEDED")
		f.verify(t, 1)
		t.Log("403 LIMIT_EXCEEDED A=800000 B=300000 entries=2 sum=0 posted_events=1 audits=2")
	})
}
