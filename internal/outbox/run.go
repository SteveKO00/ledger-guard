package outbox

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"
)

// Run has a fixed number of lanes and at most one active call in each.
// Never claim a batch in advance: the lease starts only when ready to send.
func (w *Worker) Run(ctx context.Context, warn func(string)) {
	var wg sync.WaitGroup
	lane := func(name string, period, deadline time.Duration, limit int, work func(context.Context) error) {
		wg.Go(func() {
			tick := time.NewTicker(period)
			defer tick.Stop()
			for ctx.Err() == nil {
				for range limit {
					c, cancel := context.WithTimeout(ctx, deadline)
					err := work(c)
					cancel()
					if err != nil {
						if !errors.Is(err, sql.ErrNoRows) && ctx.Err() == nil {
							warn(name)
						}
						break
					}
				}
				select {
				case <-ctx.Done():
					return
				case <-tick.C:
				}
			}
		})
	}
	lane("probe", 3*time.Second, 7*time.Second, 1, w.Probe)
	lane("report", time.Minute, 8*time.Second, 1, w.Report)
	lane("risk", 5*time.Second, 4*time.Second, 1, w.ScanRisk)
	lane("reconcile", time.Minute, 8*time.Second, 1, w.ReconcileDay)
	for _, target := range []string{"s3", "sqs"} {
		lane(target, 200*time.Millisecond, 10*time.Second, 10, func(c context.Context) error { return w.Deliver(c, target) })
	}
	lane("consume", 200*time.Millisecond, 10*time.Second, 10, w.Consume)
	wg.Wait()
}
