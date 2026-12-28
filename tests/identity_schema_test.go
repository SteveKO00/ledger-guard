package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/identity"
	"testing"
)

func TestIdentitySchema(t *testing.T) {
	f := setup(t)
	hash, err := identity.HashPassword("synthetic test passphrase")
	check(t, err)
	_, digest, err := identity.NewSession()
	check(t, err)
	f.exec(t, "INSERT INTO identities(client_id,username,password_hash) VALUES($1,$2,$3)", f.actor, "schema_"+f.actor[:8], hash)
	f.exec(t, "INSERT INTO sessions(token_digest,client_id,credential_version,expires_at) VALUES($1,$2,1,clock_timestamp()+interval '1 hour')", digest, f.actor)
	f.expect(t, 1, "SELECT count(*) FROM sessions WHERE client_id=$1 AND revoked_at IS NULL", f.actor)
	for _, q := range []string{
		"SELECT password_hash FROM identities",
		"SELECT token_digest FROM sessions",
		"UPDATE identities SET state='active'",
		"DELETE FROM sessions",
	} {
		if _, err := f.api.Store.DB.Exec(q); err == nil {
			t.Fatal("direct identity access allowed")
		}
	}
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
