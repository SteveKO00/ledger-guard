package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"os"
	"sort"
	"testing"
	"time"
)

// A paced mixed workload, not a saturation or production capacity claim.
// Each maker stays below the real 30/min clearing admission limit.
func TestMixedLoad(t *testing.T) {
	if os.Getenv("LG_MIXED_LOAD") != "1" {
		t.Skip("make mixed-load")
	}
	const clients = 4
	const loops = 100
	fs := make([]*fixture, clients)
	admins := make([]*fixture, clients)
	for i := range fs {
		admins[i] = setup(t)
		admins[i].exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admins[i].actor)
		fs[i] = setup(t)
		fs[i].api.Store.Policy.RPM = 5000
	}
	samples := make([]time.Duration, clients*loops)
	start := time.Now()
	rs := concurrent(clients, func(i int) response {
		f := fs[i]
		var r response
		for j := range loops {
			time.Sleep(time.Until(start.Add(time.Duration(j) * 200 * time.Millisecond)))
			begin := time.Now()
			if j%5 == 0 {
				path := "/v1/clearing/" + f.a + "/" + ledger.ID() + "/"
				const body = `{"direction":"deposit","amount_vnd":"2"}`
				r = f.call("POST", path+"request", f.key, "", body)
				if r.status != 202 || r.result.Code != "PENDING" {
					return r
				}
				r = f.call("POST", path+"approve", admins[i].key, "", body)
				if r.status != 200 || r.result.Code != "POSTED" {
					return r
				}
			} else {
				r = f.post(ledger.ID(), 1)
				if r.status != 201 || r.result.Code != "POSTED" {
					return r
				}
			}
			samples[i*loops+j] = time.Since(begin)
		}
		return r
	})
	elapsed := time.Since(start)
	for _, r := range rs {
		r.want(t, 201, "POSTED")
	}
	for _, f := range fs {
		f.expect(t, 999960, "SELECT balance FROM accounts WHERE id=$1", f.a)
		f.expect(t, 100080, "SELECT balance FROM accounts WHERE id=$1", f.b)
		f.expect(t, 80, "SELECT count(*) FROM transfers WHERE source=$1", f.a)
		f.expect(t, 20, "SELECT count(*) FROM clearing_requests q JOIN clearing_reviews v ON v.request_id=q.id WHERE q.wallet=$1 AND v.approved", f.a)
	}
	fs[0].expect(t, 0, "SELECT count(*) FROM drift")
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	t.Logf("mixed_load=1 clients=%d logical_ops=%d transfers=320 clearing=80 http_writes=480 elapsed=%v logical_ops_per_sec=%.2f p50=%v p95=%v p99=%v errors=0 drift=0", clients, len(samples), elapsed, float64(len(samples))/elapsed.Seconds(), samples[199], samples[379], samples[395])
}
