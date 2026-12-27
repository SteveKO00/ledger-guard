package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"os"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	if os.Getenv("LG_LOAD") != "1" {
		t.Skip("make load")
	}
	f := setup(t)
	f.api.Store.Policy.RPM = 5000
	const clients = 4
	const loops = 25
	samples := make([]time.Duration, clients*loops)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	rs := concurrent(clients, func(i int) response {
		var r response
		for j := range loops {
			begin := time.Now()
			r = f.post(ledger.ID(), 1)
			samples[i*loops+j] = time.Since(begin)
			if r.status != 201 {
				return r
			}
		}
		return r
	})
	d := time.Since(start)
	runtime.ReadMemStats(&after)
	for _, r := range rs {
		r.want(t, 201, "POSTED")
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	f.expect(t, 100, "SELECT count(*) FROM transfers WHERE source=$1", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift")
	t.Logf("clients=4 hot_pair=1 n=100 errors=0 p50=%v p95=%v p99=%v TPS=%.2f heap_allocated=%d", samples[49], samples[94], samples[98], 100/d.Seconds(), after.TotalAlloc-before.TotalAlloc)
}
func TestAdminRoles(t *testing.T) {
	f := setup(t)
	f.call("GET", "/v1/admin/summary", f.key, "", "").want(t, 403, "FORBIDDEN")
	for _, role := range []string{"admin", "auditor"} {
		f.exec(t, "UPDATE clients SET role=$1 WHERE id=$2", role, f.actor)
		r := f.call("GET", "/v1/admin/summary", f.key, "", "")
		r.want(t, 200, "")
		if role == "auditor" {
			f.post(ledger.ID(), 100).want(t, 403, "FORBIDDEN")
		}
	}
}
func TestSignals(t *testing.T) {
	if os.Getenv("LG_OBSERVE") != "1" {
		t.Skip("run the observation profile")
	}
	f := setup(t)
	f.post(ledger.ID(), 200000).want(t, 201, "POSTED")
	if !strings.Contains(f.metrics(t), "lg_posted_total 1\n") {
		t.Fatal("posted metric")
	}
	time.Sleep(2 * time.Second)
}
