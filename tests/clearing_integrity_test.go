package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/identity"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestClearingIntegrity(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	base := "/v1/clearing/"
	deposit := `{"direction":"deposit","amount_vnd":"100"}`
	withdrawal := `{"direction":"withdrawal","amount_vnd":"100001"}`
	funds := base + f.b + "/" + ledger.ID() + "/"
	f.call("POST", funds+"request", f.key, "", withdrawal).want(t, 202, "PENDING")
	f.call("POST", funds+"approve", admin.key, "", withdrawal).want(t, 403, "INSUFFICIENT_FUNDS")
	frozen := base + f.a + "/" + ledger.ID() + "/"
	f.call("POST", frozen+"request", f.key, "", deposit).want(t, 202, "PENDING")
	f.exec(t, "UPDATE accounts SET frozen=true WHERE id=$1", f.a)
	f.call("POST", frozen+"approve", admin.key, "", deposit).want(t, 409, "STALE")
	f.call("POST", base+f.a+"/"+ledger.ID()+"/request", f.key, "", deposit).want(t, 403, "FORBIDDEN")
	f.exec(t, "UPDATE accounts SET frozen=false WHERE id=$1", f.a)
	f.call("POST", frozen+"approve", admin.key, "", deposit).want(t, 409, "STALE")
	id := ledger.ID()
	path := base + f.a + "/" + id + "/"
	f.call("POST", path+"request", f.key, "", deposit).want(t, 202, "PENDING")
	f.exec(t, "REVOKE INSERT ON outbox FROM lg_clearing")
	defer f.exec(t, "GRANT INSERT ON outbox TO lg_clearing")
	failed := f.call("POST", path+"approve", admin.key, "", deposit)
	failed.want(t, 503, "UNAVAILABLE")
	f.expect(t, 0, "SELECT count(*) FROM entries WHERE batch=$1", id)
	f.expect(t, 0, "SELECT count(*) FROM clearing_reviews WHERE request_id=$1", id)
	f.expect(t, 0, "SELECT count(*) FROM audit_events WHERE payload->>'request_id'=$1", failed.h.Get("X-Request-ID"))
	f.expect(t, 1000000, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.exec(t, "GRANT INSERT ON outbox TO lg_clearing")
	f.call("POST", path+"approve", admin.key, "", deposit).want(t, 200, "POSTED")
	f.expect(t, 1000100, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 100000, "SELECT balance FROM accounts WHERE id=$1", f.b)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}

func TestClearingStaleMaker(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	hash, err := identity.HashPassword("synthetic clearing passphrase")
	check(t, err)
	f.exec(t, "INSERT INTO identities(client_id,username,password_hash) VALUES($1,$2,$3)", f.actor, "clearing_"+f.actor[:8], hash)
	_, digest, err := identity.NewSession()
	check(t, err)
	var ok bool
	check(t, f.api.Store.DB.QueryRow("SELECT identity_issue($1,1,$2,$3)", f.actor, digest, ledger.ID()).Scan(&ok))
	if !ok {
		t.Fatal("session issue denied")
	}
	id := ledger.ID()
	var code string
	check(t, f.api.Store.DB.QueryRow("SELECT clearing_command($1,$2,$3,$4,'deposit',100,'request',$5)", f.actor, "session:"+digest, f.a, id, ledger.ID()).Scan(&code))
	if code != "PENDING" {
		t.Fatal(code)
	}
	for _, command := range []string{"lock", "unlock"} {
		check(t, f.api.Store.DB.QueryRow("SELECT identity_state_change($1,$2,$3,$4,$5)", admin.actor, ledger.Digest(admin.key), f.actor, command, ledger.ID()).Scan(&ok))
		if !ok {
			t.Fatal("state change denied")
		}
	}
	f.call("POST", "/v1/clearing/"+f.a+"/"+id+"/approve", admin.key, "", `{"direction":"deposit","amount_vnd":"100"}`).want(t, 409, "STALE")
	f.expect(t, 0, "SELECT count(*) FROM entries WHERE batch=$1", id)
	f.expect(t, 0, "SELECT count(*) FROM clearing_reviews WHERE request_id=$1", id)
	f.expect(t, 1000000, "SELECT balance FROM accounts WHERE id=$1", f.a)
}

func TestClearingExpired(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	id := ledger.ID()
	f.exec(t, "INSERT INTO clearing_requests(id,wallet,maker,maker_version,wallet_version,direction,amount,created_at,expires_at) VALUES($1,$2,$3,0,0,'deposit',100,clock_timestamp()-interval '20 minutes',clock_timestamp()-interval '5 minutes')", id, f.a, f.actor)
	path := "/v1/clearing/" + f.a + "/" + id + "/"
	body := `{"direction":"deposit","amount_vnd":"100"}`
	f.call("POST", path+"request", f.key, "", body).want(t, 409, "STALE")
	f.call("POST", path+"approve", admin.key, "", body).want(t, 409, "STALE")
	f.expect(t, 0, "SELECT count(*) FROM clearing_reviews WHERE request_id=$1", id)
	f.expect(t, 0, "SELECT count(*) FROM entries WHERE batch=$1", id)
	f.expect(t, 1000000, "SELECT balance FROM accounts WHERE id=$1", f.a)
}
