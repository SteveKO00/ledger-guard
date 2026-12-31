package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

// Exercise competing financial command families against the same wallet,
// not merely concurrent requests within one endpoint.
func TestMixedFinancialWorkflow(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	f.api.Store.Policy.RPM = 5000
	rid, key := ledger.ID(), ledger.ID()
	path := "/v1/clearing/" + f.a + "/" + rid + "/"
	const body = `{"direction":"withdrawal","amount_vnd":"100000"}`
	f.call("POST", path+"request", f.key, "", body).want(t, 202, "PENDING")
	rs := concurrent(12, func(i int) response {
		if i%2 == 0 {
			return f.call("POST", path+"approve", admin.key, "", body)
		}
		return f.post(key, 200000)
	})
	for i, r := range rs {
		if i%2 == 0 {
			r.want(t, 200, "POSTED")
		} else {
			r.want(t, 201, "POSTED")
		}
	}
	f.expect(t, 700000, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 300000, "SELECT balance FROM accounts WHERE id=$1", f.b)
	f.expect(t, 1, "SELECT count(*) FROM transfers WHERE source=$1", f.a)
	f.expect(t, 1, "SELECT count(*) FROM clearing_reviews WHERE request_id=$1 AND approved", rid)
	f.expect(t, 2, "SELECT count(*) FROM entries WHERE batch=$1", rid)
	f.expect(t, 0, "SELECT sum(delta) FROM entries WHERE batch=$1", rid)
	f.expect(t, 0, "SELECT count(*) FROM drift")
	// Fail the clearing audit delivery insert, then recover the same request.
	next := ledger.ID()
	path = "/v1/clearing/" + f.a + "/" + next + "/"
	f.call("POST", path+"request", f.key, "", body).want(t, 202, "PENDING")
	f.exec(t, "REVOKE INSERT ON outbox FROM lg_clearing")
	defer f.exec(t, "GRANT INSERT ON outbox TO lg_clearing")
	f.call("POST", path+"approve", admin.key, "", body).want(t, 503, "UNAVAILABLE")
	f.expect(t, 700000, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 0, "SELECT count(*) FROM clearing_reviews WHERE request_id=$1", next)
	f.expect(t, 0, "SELECT count(*) FROM entries WHERE batch=$1", next)
	f.exec(t, "GRANT INSERT ON outbox TO lg_clearing")
	f.call("POST", path+"approve", admin.key, "", body).want(t, 200, "POSTED")
	f.expect(t, 600000, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift")
	t.Log("mixed_financial=1 atomic_failure_retry=1 drift=0")
}
