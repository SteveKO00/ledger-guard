package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestClearingReversal(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	original, first, second := ledger.ID(), ledger.ID(), ledger.ID()
	base := "/v1/clearing/" + f.a + "/"
	deposit := `{"direction":"deposit","amount_vnd":"100"}`
	inverse := `{"direction":"withdrawal","amount_vnd":"100"}`
	f.call("POST", base+original+"/request", f.key, "", deposit).want(t, 202, "PENDING")
	f.call("POST", base+original+"/approve", admin.key, "", deposit).want(t, 200, "POSTED")
	a, b := base+first+"/reverse/"+original+"/", base+second+"/reverse/"+original+"/"
	f.call("POST", a+"request", f.key, "", inverse).want(t, 202, "PENDING")
	f.call("POST", b+"request", f.key, "", inverse).want(t, 202, "PENDING")
	results := concurrent(2, func(i int) response {
		return f.call("POST", []string{a, b}[i]+"approve", admin.key, "", inverse)
	})
	winner := 0
	if results[0].status != 200 {
		winner = 1
	}
	results[winner].want(t, 200, "POSTED")
	results[1-winner].want(t, 409, "CONFLICT")
	f.call("POST", []string{a, b}[winner]+"approve", admin.key, "", inverse).want(t, 200, "POSTED")
	f.expect(t, 1000000, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 1, "SELECT count(*) FROM clearing_reversals WHERE original=$1", original)
	f.expect(t, 4, "SELECT count(*) FROM entries WHERE batch IN ($1,$2,$3)", original, first, second)
	f.expect(t, 0, "SELECT count(*) FROM drift")
	f.exec(t, "UPDATE clearing_budget SET window_start=clock_timestamp()+interval '1 minute',requests=30 WHERE actor=$1", f.actor)
	f.call("POST", base+ledger.ID()+"/request", f.key, "", deposit).want(t, 429, "RATE_LIMITED")
}
