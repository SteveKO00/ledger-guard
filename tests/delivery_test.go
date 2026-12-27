package tests

import (
	"context"
	"github.com/SteveKO00/ledger-guard/internal/adapters/localaws"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"github.com/SteveKO00/ledger-guard/internal/outbox"
	"os"
	"testing"
	"time"
)

func TestSustained(t *testing.T) {
	if os.Getenv("LG_DELIVERY") != "1" {
		t.Skip("make delivery")
	}
	f := setup(t)
	f.api.Store.Policy.RPM = 10000
	c, e := localaws.New()
	check(t, e)
	w := outbox.Worker{Client: c, DB: open(t, "lg_worker")}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	check(t, w.Bootstrap(ctx, "sustained"))
	startWorker := func() func() {
		run, stop := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() { defer close(done); w.Run(run, func(name string) { t.Log(name, "pending") }) }()
		return func() { stop(); <-done }
	}
	sample := func() int {
		var pending int
		for _, target := range []string{"s3", "sqs"} {
			var count int
			var age float64
			check(t, f.db.QueryRow("SELECT count(*),coalesce(extract(epoch FROM now()-min(created_at)),0) FROM outbox WHERE target=$1 AND sent_at IS NULL", target).Scan(&count, &age))
			pending += count
			t.Logf("%s pending=%d oldest=%.3fs", target, count, age)
		}
		return pending
	}
	const n = 250
	start := time.Now()
	stop := startWorker()
	defer func() { stop() }()
	for i := range n {
		time.Sleep(time.Until(start.Add(time.Duration(i) * 40 * time.Millisecond)))
		if i == 100 {
			stop()
			stop = func() {}
		}
		if i == 125 {
			sample()
			stop = startWorker()
		}
		f.post(ledger.ID(), 1).want(t, 201, "POSTED")
		if i%50 == 49 {
			sample()
		}
	}
	end := time.Now()
	for {
		var ready bool
		check(t, f.db.QueryRow("SELECT NOT EXISTS(SELECT FROM outbox WHERE sent_at IS NULL) AND (SELECT count(*) FROM projection)=$1", n).Scan(&ready))
		if ready {
			break
		}
		if ctx.Err() != nil {
			sample()
			t.Fatal("failed to drain")
		}
		time.Sleep(50 * time.Millisecond)
	}
	elapsed := time.Since(start)
	var lag float64
	check(t, f.db.QueryRow("SELECT percentile_cont(0.95) WITHIN GROUP (ORDER BY extract(epoch FROM p.projected_at-t.created_at)) FROM transfers t JOIN projection p ON p.transfer_id=t.id").Scan(&lag))
	f.expect(t, 0, "SELECT count(*) FROM drift")
	f.expect(t, 2*n, "SELECT count(*) FROM outbox WHERE sent_at IS NOT NULL AND NOT dead")
	t.Logf("ingress=%.2f/s settled_per_target=%.2f/s final_drain=%v projection_p95=%.3fs", n/end.Sub(start).Seconds(), n/elapsed.Seconds(), elapsed-end.Sub(start), lag)
}
