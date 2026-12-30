package tests

import (
	"encoding/json"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestReconcileConcurrentLate(t *testing.T) {
	f := setup(t)
	worker := open(t, "lg_worker")
	tick := func(want string) {
		t.Helper()
		var got string
		check(t, worker.QueryRow("SELECT reconcile_tick()").Scan(&got))
		if got != want {
			t.Fatalf("tick got %s want %s", got, want)
		}
	}
	f.exec(t, "UPDATE reconciliation_schedule SET next_day=(now() AT TIME ZONE 'UTC')::date-1,revisit_cycle=(now() AT TIME ZONE 'UTC')::date,revisit_offset=8,retry_after='-infinity',failures=0")
	lock, err := f.db.Begin()
	check(t, err)
	defer lock.Rollback()
	_, err = lock.Exec("SELECT singleton FROM reconciliation_schedule FOR UPDATE")
	check(t, err)
	tick("BUSY")
	check(t, lock.Rollback())
	tx, err := f.db.Begin()
	check(t, err)
	defer tx.Rollback()
	id := ledger.ID()
	_, err = tx.Exec("INSERT INTO transfers(id,source,destination,amount,currency,created_at) VALUES($1,$2,$3,123,'VND',(((now() AT TIME ZONE 'UTC')::date-1)::timestamp AT TIME ZONE 'UTC'))", id, f.a, f.b)
	check(t, err)
	_, err = tx.Exec("INSERT INTO entries(batch,transfer_id,account_id,delta) VALUES($1,$1,$2,-123),($1,$1,$3,123)", id, f.a, f.b)
	check(t, err)
	_, err = tx.Exec("UPDATE accounts SET balance=balance+CASE WHEN id=$1 THEN -123 ELSE 123 END WHERE id IN ($1,$2)", f.a, f.b)
	check(t, err)
	var first string
	tick("PASS")
	check(t, f.db.QueryRow("SELECT check_id FROM reconciliation_runs ORDER BY observed_at DESC,id DESC LIMIT 1").Scan(&first))
	check(t, tx.Commit())
	f.exec(t, "UPDATE reconciliation_schedule SET revisit_offset=1")
	tick("PASS")
	f.expect(t, 1, "SELECT count(*) FROM day_checks a JOIN day_checks b ON b.business_day=a.business_day WHERE a.id=$1 AND b.postings=a.postings+1 AND b.debit_vnd=a.debit_vnd+123 AND b.credit_vnd=a.credit_vnd+123 AND b.passed", first)
	f.expect(t, 1, "SELECT count(*) FROM day_checks WHERE id=$1 AND passed", first)
	f.exec(t, "UPDATE reconciliation_schedule SET revisit_offset=1")
	f.exec(t, "REVOKE INSERT ON outbox FROM lg_reconciler")
	defer f.exec(t, "GRANT INSERT ON outbox TO lg_reconciler")
	var before int64
	check(t, f.db.QueryRow("SELECT count(*) FROM day_checks").Scan(&before))
	var ignored string
	if err := worker.QueryRow("SELECT reconcile_tick()").Scan(&ignored); err == nil {
		t.Fatal("audit failure did not abort tick")
	}
	f.expect(t, before, "SELECT count(*) FROM day_checks")
	f.expect(t, 1, "SELECT revisit_offset FROM reconciliation_schedule")
	f.exec(t, "GRANT INSERT ON outbox TO lg_reconciler")
	tick("PASS")
	if _, err := worker.Exec("SELECT check_day((now() AT TIME ZONE 'UTC')::date)"); err == nil {
		t.Fatal("open UTC day accepted")
	}
	f.expect(t, 0, "SELECT count(*) FROM drift")
}

func TestReconciliationHTTP(t *testing.T) {
	f, admin, auditor := setup(t), setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	f.exec(t, "UPDATE clients SET role='auditor' WHERE id=$1", auditor.actor)
	path := "/v1/admin/reconciliation"
	f.call("GET", path, f.key, "", "").want(t, 403, "FORBIDDEN")
	f.call("GET", path+"?cursor=bad", admin.key, "", "").want(t, 400, "INVALID_REQUEST")
	res := f.call("GET", path, auditor.key, "", "")
	res.want(t, 200, "OK")
	var page struct {
		Items []json.RawMessage `json:"items"`
	}
	check(t, json.Unmarshal([]byte(res.raw), &page))
	if len(page.Items) > 20 {
		t.Fatal("page exceeds bound")
	}
	f.expect(t, 1, "SELECT count(*) FROM outbox WHERE payload->>'request_id'=$1 AND payload->>'action'='reconciliation_list'", res.h.Get("X-Request-ID"))
	f.exec(t, "REVOKE INSERT ON outbox FROM lg_reconciler")
	defer f.exec(t, "GRANT INSERT ON outbox TO lg_reconciler")
	f.call("GET", path, admin.key, "", "").want(t, 503, "UNAVAILABLE")
}
