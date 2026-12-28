package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/identity"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestIdentityLifecycle(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	db := f.api.Store.DB
	actor := ledger.ID()
	name := "lifecycle_" + actor[:8]
	hash, err := identity.HashPassword("synthetic initial passphrase")
	check(t, err)
	changed, err := identity.HashPassword("synthetic changed passphrase")
	check(t, err)
	var ok bool
	check(t, db.QueryRow("SELECT identity_register($1,$2,$3,$4,$5)", actor, ledger.ID(), name, hash, ledger.ID()).Scan(&ok))
	if !ok {
		t.Fatal("registration failed")
	}
	issue := func(version int64, want bool) string {
		t.Helper()
		_, digest, err := identity.NewSession()
		check(t, err)
		check(t, db.QueryRow("SELECT identity_issue($1,$2,$3,$4)", actor, version, digest, ledger.ID()).Scan(&ok))
		if ok != want {
			t.Fatal("unexpected session issuance")
		}
		return digest
	}
	state := func(who *fixture, command string, want bool) {
		t.Helper()
		check(t, db.QueryRow("SELECT identity_state_change($1,$2,$3,$4,$5)", who.actor, ledger.Digest(who.key), actor, command, ledger.ID()).Scan(&ok))
		if ok != want {
			t.Fatal("unexpected lifecycle decision")
		}
	}
	a, b := issue(1, true), issue(1, true)
	state(f, "lock", false)
	state(admin, "lock", true)
	issue(1, false)
	f.expect(t, 0, "SELECT count(*) FROM identity_session($1)", a)
	f.expect(t, 0, "SELECT count(*) FROM identity_session($1)", b)
	state(admin, "unlock", true)
	issue(1, false)
	c := issue(3, true)
	var encoded string
	var version int64
	check(t, db.QueryRow("SELECT * FROM identity_rotation_lookup($1)", c).Scan(&encoded, &version))
	if encoded != hash || version != 3 {
		t.Fatal("rotation lookup mismatch")
	}
	check(t, db.QueryRow("SELECT identity_rotate($1,$2,$3,$4)", c, version, changed, ledger.ID()).Scan(&ok))
	if !ok {
		t.Fatal("rotation failed")
	}
	check(t, db.QueryRow("SELECT identity_rotate($1,$2,$3,$4)", c, version, hash, ledger.ID()).Scan(&ok))
	if ok {
		t.Fatal("revoked session rotated password")
	}
	f.expect(t, 0, "SELECT count(*) FROM identity_session($1)", c)
	d := issue(4, true)
	state(admin, "disable", true)
	state(admin, "unlock", false)
	issue(5, false)
	f.expect(t, 0, "SELECT count(*) FROM identity_session($1)", d)
	f.expect(t, 0, "SELECT count(*) FROM sessions WHERE client_id=$1 AND revoked_at IS NULL", actor)
	f.expect(t, 1, "SELECT count(*) FROM identities WHERE client_id=$1 AND state='disabled' AND credential_version=5 AND password_hash=$2", actor, changed)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
