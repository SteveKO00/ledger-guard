package tests

import "testing"

func TestReconcileSchedule(t *testing.T) {
	f := setup(t)
	worker := open(t, "lg_worker")
	// Other tests share this append-only database. Count only new runs.
	var baseline int64
	check(t, f.db.QueryRow("SELECT count(*) FROM reconciliation_runs r JOIN outbox o ON o.event_id=r.event_id AND o.target='s3'").Scan(&baseline))
	tick := func(want string) {
		t.Helper()
		var got string
		check(t, worker.QueryRow("SELECT reconcile_tick()").Scan(&got))
		if got != want {
			t.Fatalf("tick got %s want %s", got, want)
		}
	}
	f.exec(t, "UPDATE reconciliation_schedule SET next_day=(now() AT TIME ZONE 'UTC')::date-2,revisit_cycle=(now() AT TIME ZONE 'UTC')::date,revisit_offset=8,retry_after='-infinity',failures=0")
	var priorDay int64
	check(t, f.db.QueryRow("SELECT count(*) FROM reconciliation_runs WHERE outcome='PASS' AND business_day=(now() AT TIME ZONE 'UTC')::date-2").Scan(&priorDay))
	tick("PASS")
	f.expect(t, priorDay+1, "SELECT count(*) FROM reconciliation_runs WHERE outcome='PASS' AND business_day=(now() AT TIME ZONE 'UTC')::date-2")
	f.exec(t, "UPDATE accounts SET balance=balance+1 WHERE id=$1", f.a)
	tick("DISCREPANCY")
	f.expect(t, 1, "SELECT count(*) FROM reconciliation_runs r JOIN day_checks d ON d.id=r.check_id WHERE r.outcome='DISCREPANCY' AND d.current_drift=1")
	f.exec(t, "UPDATE accounts SET balance=balance-1 WHERE id=$1", f.a)
	tick("IDLE")
	f.exec(t, "UPDATE reconciliation_schedule SET revisit_offset=1")
	f.exec(t, "REVOKE INSERT ON day_checks FROM lg_reconciler")
	defer f.exec(t, "GRANT INSERT ON day_checks TO lg_reconciler")
	tick("RETRY")
	tick("BACKOFF")
	f.expect(t, 1, "SELECT count(*) FROM reconciliation_runs WHERE outcome='RETRY' AND check_id IS NULL")
	f.exec(t, "GRANT INSERT ON day_checks TO lg_reconciler")
	f.exec(t, "UPDATE reconciliation_schedule SET retry_after='-infinity'")
	tick("PASS")
	f.expect(t, 1, "SELECT count(*) FROM reconciliation_runs WHERE outcome='DISCREPANCY'")
	f.expect(t, baseline+4, "SELECT count(*) FROM reconciliation_runs r JOIN outbox o ON o.event_id=r.event_id AND o.target='s3'")
	if _, err := f.api.Store.DB.Exec("SELECT reconcile_tick()"); err == nil {
		t.Fatal("API can invoke reconciliation scheduler")
	}
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
