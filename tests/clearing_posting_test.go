package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestClearingPosting(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	command := func(who *fixture, id, direction string, amount int64, decision, want string) {
		t.Helper()
		var got string
		check(t, f.api.Store.DB.QueryRow("SELECT clearing_command($1,$2,$3,$4,$5,$6,$7,$8)", who.actor, ledger.Digest(who.key), f.a, id, direction, amount, decision, ledger.ID()).Scan(&got))
		if got != want {
			t.Fatalf("clearing %s: got %s want %s", decision, got, want)
		}
	}
	deposit, withdrawal := ledger.ID(), ledger.ID()
	command(f, deposit, "deposit", 100, "request", "PENDING")
	command(f, deposit, "deposit", 100, "approve", "FORBIDDEN")
	command(admin, deposit, "deposit", 100, "approve", "POSTED")
	command(admin, deposit, "deposit", 100, "approve", "POSTED")
	command(f, deposit, "deposit", 101, "request", "CONFLICT")
	command(f, withdrawal, "withdrawal", 200, "request", "PENDING")
	command(admin, withdrawal, "withdrawal", 200, "approve", "POSTED")
	f.expect(t, 999900, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 4, "SELECT count(*) FROM entries WHERE batch IN ($1,$2)", deposit, withdrawal)
	f.expect(t, 0, "SELECT sum(delta) FROM entries WHERE batch IN ($1,$2)", deposit, withdrawal)
	f.expect(t, 2, "SELECT count(*) FROM clearing_reviews WHERE request_id IN ($1,$2) AND approved", deposit, withdrawal)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
