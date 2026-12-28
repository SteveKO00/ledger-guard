package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestClearingDay(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	const day = "2001-01-02"
	worker := open(t, "lg_worker")
	var before, after int64
	check(t, worker.QueryRow("SELECT postings FROM check_day($1::date)", day).Scan(&before))
	id, event := ledger.ID(), ledger.ID()
	tx, err := f.db.Begin()
	check(t, err)
	defer tx.Rollback()
	_, err = tx.Exec("INSERT INTO clearing_requests(id,wallet,maker,maker_version,wallet_version,direction,amount,created_at,expires_at) VALUES($1,$2,$3,0,0,'deposit',123,'2001-01-01 23:59:00+00','2001-01-02 00:14:00+00')", id, f.a, f.actor)
	check(t, err)
	_, err = tx.Exec("INSERT INTO audit_events VALUES($1,'2001-01-02 00:01:00+00',jsonb_build_object('schema_version',1,'event_id',$1::uuid,'occurred_at','2001-01-02T00:01:00Z','request_id',$2::uuid,'actor_ref',$3::text,'action','clearing_approve','outcome','ALLOWED','reason_code','POSTED','policy_version','clearing-v1'))", event, ledger.ID(), ledger.Digest(admin.actor)[:24])
	check(t, err)
	_, err = tx.Exec("INSERT INTO clearing_reviews VALUES($1,$2,true,$3)", id, admin.actor, event)
	check(t, err)
	_, err = tx.Exec("INSERT INTO entries(batch,account_id,delta) VALUES($1,$2,123),($1,NULL,-123)", id, f.a)
	check(t, err)
	_, err = tx.Exec("UPDATE accounts SET balance=balance+123 WHERE id=$1", f.a)
	check(t, err)
	check(t, tx.Commit())
	var passed bool
	var debit, credit string
	check(t, worker.QueryRow("SELECT postings,debit_vnd::text,credit_vnd::text,passed FROM check_day($1::date)", day).Scan(&after, &debit, &credit, &passed))
	if after != before+1 || debit != "123" || credit != "123" || !passed {
		t.Fatalf("clearing day mismatch: %d %s %s %t", after, debit, credit, passed)
	}
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
