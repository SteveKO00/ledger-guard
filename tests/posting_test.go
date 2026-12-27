package tests

import (
	"errors"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"github.com/lib/pq"
	"strings"
	"testing"
)

func TestPostingPrivileges(t *testing.T) {
	f := setup(t)
	f.post(ledger.ID(), 200000).want(t, 201, "POSTED")
	for _, role := range []string{"lg_api", "lg_worker"} {
		db := open(t, role)
		for _, q := range []string{
			"UPDATE accounts SET balance=balance+1",
			"INSERT INTO entries(batch,account_id,delta) SELECT gen_random_uuid(),id,1 FROM accounts",
			"INSERT INTO entries(batch,transfer_id,account_id,delta) SELECT id,id,destination,-amount FROM transfers",
			"INSERT INTO transfers(id,source,destination,amount,currency) SELECT gen_random_uuid(),source,destination,1,'VND' FROM transfers",
			"UPDATE entries SET delta=1",
			"UPDATE outbox SET payload='{}'",
		} {
			tx, e := db.Begin()
			check(t, e)
			_, e = tx.Exec(q)
			check(t, tx.Rollback())
			var p *pq.Error
			if !errors.As(e, &p) || p.Code != "42501" {
				t.Errorf("%s %s: expected privilege denial, got %v", role, q, e)
			}
		}
	}
	f.verify(t, 0)
}

func TestPostingFailure(t *testing.T) {
	f := setup(t)
	k := ledger.ID()
	f.exec(t, "REVOKE INSERT ON outbox FROM lg_poster")
	defer f.exec(t, "GRANT INSERT ON outbox TO lg_poster")
	f.post(k, 200000).want(t, 503, "UNAVAILABLE")
	f.expect(t, 0, "SELECT count(*) FROM audit_events WHERE payload->>'actor_ref'=$1", ledger.Digest(f.actor)[:24])
	f.expect(t, 0, "SELECT count(*) FROM idempotency WHERE client_id=$1", f.actor)
	f.expect(t, 0, "SELECT count(*) FROM transfers WHERE source=$1", f.a)
	f.expect(t, 1000000, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.exec(t, "GRANT INSERT ON outbox TO lg_poster")
	r := f.post(k, 200000)
	r.want(t, 201, "POSTED")
	for _, original := range []any{nil, r.result.ID} {
		tx, e := f.api.Store.DB.Begin()
		check(t, e)
		_, e = tx.Exec("SELECT post_transfer($1,$2,$3,1,$4,$5,$6,$7,$8,$9)", ledger.ID(), f.b, f.a, original, f.actor, ledger.Digest(ledger.ID()), ledger.Digest(k), f.api.Store.Policy.AuditID(), ledger.ID())
		check(t, e)
		if original == nil {
			check(t, tx.Rollback())
		} else if e = tx.Commit(); e == nil || !strings.Contains(e.Error(), "invalid reversal") {
			t.Fatalf("expected deferred reversal rejection: %v", e)
		}
	}
	f.verify(t, 0)
	f.expect(t, 0, "SELECT count(*) FROM transfers WHERE source=$1", f.b)
	f.expect(t, 1, "SELECT count(*) FROM idempotency WHERE client_id=$1", f.actor)
}
