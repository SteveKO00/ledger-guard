package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestWalletControls(t *testing.T) {
	f, admin, other := setup(t), setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id IN ($1,$2)", admin.actor, other.actor)
	key := ledger.ID()
	f.post(key, 1).want(t, 201, "POSTED")
	call := func(who *fixture, path string) response {
		return f.call("POST", path, who.key, "", "")
	}
	base := "/v1/wallets/" + f.a
	freeze := base + "/freeze/" + ledger.ID()
	call(admin, freeze+"/request").want(t, 403, "FORBIDDEN")
	call(f, freeze+"/request").want(t, 202, "PENDING")
	call(f, freeze+"/request").want(t, 202, "PENDING")
	call(f, base+"/freeze/"+ledger.ID()+"/request").want(t, 409, "CONFLICT")
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", f.actor)
	call(f, freeze+"/approve").want(t, 403, "FORBIDDEN")
	f.exec(t, "UPDATE clients SET role='operator' WHERE id=$1", f.actor)
	f.exec(t, "REVOKE INSERT ON outbox FROM lg_controls")
	defer f.exec(t, "GRANT INSERT ON outbox TO lg_controls")
	call(admin, freeze+"/approve").want(t, 503, "UNAVAILABLE")
	f.expect(t, 0, "SELECT count(*) FROM accounts WHERE id=$1 AND frozen", f.a)
	f.expect(t, 0, "SELECT count(*) FROM wallet_reviews v JOIN wallet_requests r ON r.id=v.request_id WHERE wallet=$1", f.a)
	f.exec(t, "GRANT INSERT ON outbox TO lg_controls")
	reviewers := []*fixture{admin, other}
	rs := concurrent(2, func(i int) response { return call(reviewers[i], freeze+"/approve") })
	winner := 0
	if rs[0].status != 200 {
		winner = 1
	}
	rs[winner].want(t, 200, "APPROVED")
	rs[1-winner].want(t, 409, "CONFLICT")
	call(reviewers[winner], freeze+"/approve").want(t, 200, "APPROVED")
	f.post(ledger.ID(), 1).want(t, 403, "FROZEN")
	f.post(key, 1).want(t, 201, "POSTED")
	f.expect(t, 999999, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 2, "SELECT count(*) FROM entries WHERE transfer_id IS NOT NULL AND account_id IN ($1,$2)", f.a, f.b)
	unfreeze := base + "/unfreeze/" + ledger.ID()
	call(f, unfreeze+"/request").want(t, 202, "PENDING")
	call(admin, unfreeze+"/reject").want(t, 200, "REJECTED")
	call(admin, unfreeze+"/approve").want(t, 409, "CONFLICT")
	f.expect(t, 1, "SELECT count(*) FROM accounts WHERE id=$1 AND frozen", f.a)
	unfreeze = base + "/unfreeze/" + ledger.ID()
	call(f, unfreeze+"/request").want(t, 202, "PENDING")
	call(admin, unfreeze+"/approve").want(t, 200, "APPROVED")
	f.expect(t, 3, "SELECT count(*) FROM wallet_reviews v JOIN wallet_requests r ON r.id=v.request_id JOIN audit_events a ON a.event_id=v.event_id JOIN outbox o ON o.event_id=a.event_id WHERE r.wallet=$1 AND o.target='s3' AND a.payload=o.payload", f.a)
	f.post(ledger.ID(), 1).want(t, 201, "POSTED")
	f.expect(t, 0, "SELECT count(*) FROM drift")
}

func TestWalletAuthority(t *testing.T) {
	f, admin, stranger := setup(t), setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	id := ledger.ID()
	path := "/v1/wallets/" + f.a + "/freeze/" + id
	call := func(key, suffix string) response {
		return f.call("POST", path+suffix, key, "", "")
	}
	call("", "/request").want(t, 401, "UNAUTHORIZED")
	call(stranger.key, "/request").want(t, 403, "FORBIDDEN")
	call(f.key, "/remove").want(t, 400, "INVALID_REQUEST")
	call(f.key, "/request").want(t, 202, "PENDING")
	f.exec(t, "UPDATE clients SET role='auditor' WHERE id=$1", stranger.actor)
	call(stranger.key, "/approve").want(t, 403, "FORBIDDEN")
	f.call("POST", "/v1/wallets/"+f.a+"/unfreeze/"+id+"/approve", admin.key, "", "").want(t, 403, "FORBIDDEN")
	f.exec(t, "UPDATE accounts SET owner_id=$1 WHERE id=$2", stranger.actor, f.a)
	f.exec(t, "UPDATE accounts SET owner_id=$1 WHERE id=$2", f.actor, f.a)
	call(admin.key, "/approve").want(t, 409, "STALE")
	// Insert an already expired owner fixture without weakening append-only triggers.
	expired := ledger.ID()
	f.exec(t, "INSERT INTO wallet_requests SELECT $1,id,owner_id,true,control_version,now()-interval '1 minute',(SELECT event_id FROM audit_events WHERE payload->>'action'='freeze_approve' ORDER BY occurred_at DESC LIMIT 1) FROM accounts WHERE id=$2", expired, f.a)
	path = "/v1/wallets/" + f.a + "/freeze/" + expired
	call(admin.key, "/approve").want(t, 409, "STALE")
	for _, q := range []string{"UPDATE accounts SET frozen=true", "DELETE FROM wallet_requests", "DELETE FROM wallet_reviews"} {
		if _, err := f.api.Store.DB.Exec(q); err == nil {
			t.Fatal("direct modification allowed")
		}
	}
	f.expect(t, 0, "SELECT count(*) FROM accounts WHERE id=$1 AND frozen", f.a)
}
