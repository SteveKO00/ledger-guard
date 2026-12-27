package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestDayCheck(t *testing.T) {
	f := setup(t)
	worker := open(t, "lg_worker")
	const day = "2001-01-02"
	for _, stamp := range []string{"2001-01-01T23:59:59Z", "2001-01-02T00:00:00Z", "2001-01-02T23:59:59Z", "2001-01-03T00:00:00Z"} {
		id := ledger.ID()
		tx, e := f.db.Begin()
		check(t, e)
		_, e = tx.Exec("INSERT INTO transfers(id,source,destination,amount,currency,created_at) VALUES($1,$2,$3,3,'VND',$4)", id, f.a, f.b, stamp)
		check(t, e)
		_, e = tx.Exec("INSERT INTO entries(batch,transfer_id,account_id,delta) VALUES($1,$1,$2,-3),($1,$1,$3,3)", id, f.a, f.b)
		check(t, e)
		_, e = tx.Exec("UPDATE accounts SET balance=balance+CASE WHEN id=$1 THEN -3 ELSE 3 END WHERE id IN ($1,$2)", f.a, f.b)
		check(t, e)
		check(t, tx.Commit())
	}
	const query = "SELECT passed FROM check_day($1)"
	var ok bool
	check(t, worker.QueryRow(query, day).Scan(&ok))
	if !ok {
		t.Fatal("balanced day failed")
	}
	f.exec(t, "UPDATE accounts SET balance=balance+1 WHERE id=$1", f.a)
	check(t, worker.QueryRow(query, day).Scan(&ok))
	if ok {
		t.Fatal("live drift missed")
	}
	f.exec(t, "UPDATE accounts SET balance=balance-1 WHERE id=$1", f.a)
	check(t, worker.QueryRow(query, day).Scan(&ok))
	f.expect(t, 3, "SELECT count(*) FROM day_checks WHERE business_day=$1 AND postings=2 AND debit_vnd=6 AND credit_vnd=6 AND run_by='lg_worker'", day)
	f.expect(t, 1, "SELECT count(*) FROM day_checks WHERE business_day=$1 AND NOT passed AND current_drift=1", day)
	if _, e := f.api.Store.DB.Exec(query, day); e == nil {
		t.Fatal("API ran owner check")
	}
	for _, q := range []string{"DELETE FROM day_checks", "UPDATE day_checks SET postings=0", "SELECT check_day('infinity')", "SELECT check_day((now() AT TIME ZONE 'UTC')::date)"} {
		if _, e := worker.Exec(q); e == nil {
			t.Fatal("unsafe operation accepted")
		}
	}
}
