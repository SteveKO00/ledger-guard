package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/identity"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestIdentityRoutines(t *testing.T) {
	f := setup(t)
	db := f.api.Store.DB
	actor, wallet := ledger.ID(), ledger.ID()
	name := "routine_" + actor[:8]
	hash, err := identity.HashPassword("synthetic routine passphrase")
	check(t, err)
	var ok bool
	check(t, db.QueryRow("SELECT identity_register($1,$2,$3,$4,$5)", actor, wallet, name, hash, ledger.ID()).Scan(&ok))
	if !ok {
		t.Fatal("registration denied")
	}
	check(t, db.QueryRow("SELECT identity_register($1,$2,$3,$4,$5)", ledger.ID(), ledger.ID(), name, hash, ledger.ID()).Scan(&ok))
	if ok {
		t.Fatal("duplicate registration accepted")
	}
	f.expect(t, 1, "SELECT count(*) FROM accounts WHERE id=$1 AND owner_id=$2 AND balance=0", wallet, actor)
	f.expect(t, 1, "SELECT count(*) FROM clients WHERE id=$1 AND role='operator'", actor)
	var got, encoded string
	var version int64
	check(t, db.QueryRow("SELECT * FROM identity_lookup($1)", name).Scan(&got, &encoded, &version))
	if got != actor || encoded != hash || version != 1 {
		t.Fatal("identity lookup mismatch")
	}
	_, digest, err := identity.NewSession()
	check(t, err)
	check(t, db.QueryRow("SELECT identity_issue($1,$2,$3,$4)", actor, version, digest, ledger.ID()).Scan(&ok))
	if !ok {
		t.Fatal("session issue denied")
	}
	var role string
	check(t, db.QueryRow("SELECT * FROM identity_session($1)", digest).Scan(&got, &role))
	if got != actor || role != "operator" {
		t.Fatal("session authorization mismatch")
	}
	check(t, db.QueryRow("SELECT identity_logout($1,$2)", digest, ledger.ID()).Scan(&ok))
	if !ok {
		t.Fatal("logout denied")
	}
	f.expect(t, 0, "SELECT count(*) FROM identity_session($1)", digest)
	f.expect(t, 0, "SELECT count(*) FROM drift")
	f.expect(t, 3, "SELECT count(*) FROM audit_events a JOIN outbox o ON a.event_id=o.event_id WHERE o.target='s3' AND a.payload=o.payload AND a.payload->>'actor_ref'=$1", ledger.Digest(actor)[:24])
}
