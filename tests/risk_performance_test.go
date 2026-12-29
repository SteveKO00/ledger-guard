package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
	"time"
)

func TestRiskScanProfile(t *testing.T) {
	f := setup(t)
	worker := open(t, "lg_worker")
	// 200 real balanced synthetic postings, one transaction, no external calls.
	tx, err := f.db.Begin()
	check(t, err)
	defer tx.Rollback()
	for i := range 200 {
		id := ledger.ID()
		stamp := time.Date(2004, 1, 1, 0, i, 0, 0, time.UTC)
		_, err = tx.Exec("INSERT INTO transfers(id,source,destination,amount,currency,created_at) VALUES($1,$2,$3,1,'VND',$4)", id, f.a, f.b, stamp)
		check(t, err)
		_, err = tx.Exec("INSERT INTO entries(batch,transfer_id,account_id,delta) VALUES($1,$1,$2,-1),($1,$1,$3,1)", id, f.a, f.b)
		check(t, err)
	}
	_, err = tx.Exec("UPDATE accounts SET balance=balance+CASE WHEN id=$1 THEN -200 ELSE 200 END WHERE id IN ($1,$2)", f.a, f.b)
	check(t, err)
	check(t, tx.Commit())
	f.exec(t, "UPDATE risk_cursor SET posted_at='2003-12-31T00:00:00Z',source_kind='transfer',source_id=$1", ledger.ID())
	start := time.Now()
	for range 2 {
		var n int
		check(t, worker.QueryRow("SELECT risk_scan(100)").Scan(&n))
		if n != 100 {
			t.Fatalf("expected full batch, got %d", n)
		}
	}
	elapsed := time.Since(start)
	t.Logf("risk_profile postings=200 batches=2 elapsed_ms=%.3f sources_per_second=%.1f", float64(elapsed.Microseconds())/1000, 200/elapsed.Seconds())
	f.expect(t, 198, "SELECT count(*) FROM risk_alerts WHERE wallet=$1 AND score=40", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
