package tests

import (
	"encoding/json"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"sort"
	"strings"
	"syscall"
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
	var ru, end syscall.Rusage
	check(t, syscall.Getrusage(syscall.RUSAGE_SELF, &ru))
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
	check(t, syscall.Getrusage(syscall.RUSAGE_SELF, &end))
	t.Logf("test process CPU=%v peakRSS_linux_KiB=%d", time.Duration(end.Utime.Nano()-ru.Utime.Nano()+end.Stime.Nano()-ru.Stime.Nano()), end.Maxrss)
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
	listener, e := net.Listen("tcp", "127.0.0.1:9091")
	check(t, e)
	srv := &http.Server{Handler: f.api.Internal(), ReadHeaderTimeout: 2 * time.Second}
	defer srv.Close()
	go srv.Serve(listener)
	waitMetric(t, `up{job="ledger"}`, "1")
	waitMetric(t, "lg_posted_total", "0")
	f.post(ledger.ID(), 200000).want(t, 201, "POSTED")
	if !strings.Contains(f.metrics(t), "lg_posted_total 1\n") {
		t.Fatal("posted metric")
	}
	waitMetric(t, "lg_posted_total", "1")
	f.exec(t, "UPDATE outbox SET dead=true")
	const alert = `sum(ALERTS{alertname="LedgerDeliveryStalled",alertstate="firing"}) or vector(0)`
	waitMetric(t, alert, "1")
	f.exec(t, "UPDATE outbox SET dead=false, sent_at=now()")
	waitMetric(t, "lg_backlog", "0")
	waitMetric(t, alert, "0")
}

func waitMetric(t *testing.T, query, want string) {
	t.Helper()
	client := http.Client{Timeout: 2 * time.Second}
	for start := time.Now(); time.Since(start) < 75*time.Second; time.Sleep(time.Second) {
		resp, e := client.Get("http://127.0.0.1:9090/api/v1/query?query=" + url.QueryEscape(query))
		check(t, e)
		var body struct {
			Data struct{ Result []struct{ Value []any } }
		}
		e = json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		check(t, e)
		rows := body.Data.Result
		if len(rows) == 1 && len(rows[0].Value) == 2 && rows[0].Value[1] == want {
			t.Logf("%s = %s", query, want)
			return
		}
	}
	t.Fatalf("Prometheus timeout waiting for %s = %s", query, want)
}

func TestAttemptCounters(t *testing.T) {
	f := setup(t)
	key := ledger.ID()
	for range 2 {
		f.post(key, 600000).want(t, 403, "LIMIT_EXCEEDED")
	}
	r := f.post(ledger.ID(), 1)
	r.want(t, 201, "POSTED")
	path := "/v1/transfers/" + r.result.ID
	f.call("GET", path, f.key, "", "").want(t, 200, "")
	f.call("POST", path+"/reverse", f.key, ledger.ID(), "").want(t, 201, "POSTED")
	m := f.metrics(t)
	for _, line := range []string{"lg_denied_total 1", `lg_attempts_total{operation="transfer",outcome="replay"} 1`, `lg_attempts_total{operation="read",outcome="success"} 1`, `lg_attempts_total{operation="reverse",outcome="success"} 1`} {
		if !strings.Contains(m, line+"\n") {
			t.Fatal(line)
		}
	}
}
