package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestRiskScanReview(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	worker := open(t, "lg_worker")
	// Synthetic event-time fixtures: the third posting commits before its predecessors.
	insert := func(stamp string, qty int64) string {
		t.Helper()
		id := ledger.ID()
		tx, err := f.db.Begin()
		check(t, err)
		defer tx.Rollback()
		_, err = tx.Exec("INSERT INTO transfers(id,source,destination,amount,currency,created_at) VALUES($1,$2,$3,$4,'VND',$5)", id, f.a, f.b, qty, stamp)
		check(t, err)
		_, err = tx.Exec("INSERT INTO entries(batch,transfer_id,account_id,delta) VALUES($1,$1,$2,-$4::bigint),($1,$1,$3,$4::bigint)", id, f.a, f.b, qty)
		check(t, err)
		_, err = tx.Exec("UPDATE accounts SET balance=balance+CASE WHEN id=$1 THEN -$3::bigint ELSE $3::bigint END WHERE id IN ($1,$2)", f.a, f.b, qty)
		check(t, err)
		check(t, tx.Commit())
		return id
	}
	third := insert("2003-01-02T00:03:00Z", 400000)
	var created bool
	check(t, worker.QueryRow("SELECT risk_observe('transfer',$1)", third).Scan(&created))
	if !created {
		t.Fatal("high value alert missing")
	}
	insert("2003-01-02T00:01:00Z", 1)
	insert("2003-01-02T00:02:00Z", 1)
	// Cursor starts after the late sources; cyclic scanning must revisit them.
	f.exec(t, "UPDATE risk_cursor SET posted_at='2003-01-02T00:03:00Z',source_kind='transfer',source_id=$1", third)
	for range 2 {
		for i := 0; ; i++ {
			if i > 1000 {
				t.Fatal("scan did not finish")
			}
			var n int
			check(t, worker.QueryRow("SELECT risk_scan(100)").Scan(&n))
			if n < 0 || n > 100 {
				t.Fatal("batch bound violated")
			}
			if n < 100 {
				break
			}
		}
	}
	f.expect(t, 2, "SELECT count(*) FROM risk_alerts WHERE source_id=$1 AND score IN (60,100)", third)
	var alert string
	check(t, f.db.QueryRow("SELECT id FROM risk_alerts WHERE source_id=$1 AND score=100", third).Scan(&alert))
	review := func(who *fixture, decision, want string) {
		t.Helper()
		var got string
		check(t, f.api.Store.DB.QueryRow("SELECT risk_review($1,$2,$3,$4,$5)", who.actor, ledger.Digest(who.key), alert, decision, ledger.ID()).Scan(&got))
		if got != want {
			t.Fatalf("review got %s want %s", got, want)
		}
	}
	review(f, "false_positive", "FORBIDDEN")
	review(admin, "false_positive", "REVIEWED")
	review(admin, "false_positive", "REVIEWED")
	review(admin, "escalate", "CONFLICT")
	f.expect(t, 1, "SELECT count(*) FROM risk_reviews WHERE alert_id=$1 AND disposition='false_positive'", alert)
	f.expect(t, 0, "SELECT count(*) FROM accounts WHERE id=$1 AND frozen", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
