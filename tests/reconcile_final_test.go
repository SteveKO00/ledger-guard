package tests

import (
	"encoding/json"
	"sync"
	"testing"
)

func TestReconcileReplicaPagination(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	worker := open(t, "lg_worker")
	var baseline int64
	check(t, f.db.QueryRow("SELECT count(*) FROM reconciliation_runs").Scan(&baseline))
	f.exec(t, "UPDATE reconciliation_schedule SET next_day=(now() AT TIME ZONE 'UTC')::date-25,revisit_cycle=(now() AT TIME ZONE 'UTC')::date,revisit_offset=8,retry_after='-infinity',failures=0")
	// Competing calls can process different days or return BUSY; each day is
	// advanced exactly once. Complete remaining work after the contention.
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 8 {
		wg.Go(func() {
			<-start
			var got string
			if err := worker.QueryRow("SELECT reconcile_tick()").Scan(&got); err != nil {
				t.Error(err)
			} else if got != "PASS" && got != "BUSY" {
				t.Errorf("unexpected replica result %s", got)
			}
		})
	}
	close(start)
	wg.Wait()
	for i := 0; ; i++ {
		if i > 25 {
			t.Fatal("catch-up did not finish")
		}
		var got string
		check(t, worker.QueryRow("SELECT reconcile_tick()").Scan(&got))
		if got == "IDLE" {
			break
		}
		if got != "PASS" {
			t.Fatalf("catch-up got %s", got)
		}
	}
	f.expect(t, baseline+25, "SELECT count(*) FROM reconciliation_runs")
	f.expect(t, 1, "SELECT count(*) FROM reconciliation_schedule WHERE next_day=(now() AT TIME ZONE 'UTC')::date")
	type page struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Next string `json:"next_cursor"`
	}
	path := "/v1/admin/reconciliation"
	seen := map[string]bool{}
	for i := 0; ; i++ {
		if i > 100 {
			t.Fatal("pagination did not finish")
		}
		res := f.call("GET", path, admin.key, "", "")
		res.want(t, 200, "OK")
		var p page
		check(t, json.Unmarshal([]byte(res.raw), &p))
		if len(p.Items) > 20 {
			t.Fatal("page too large")
		}
		for _, item := range p.Items {
			if seen[item.ID] {
				t.Fatal("duplicate run")
			}
			seen[item.ID] = true
		}
		if p.Next == "" {
			break
		}
		path = "/v1/admin/reconciliation?cursor=" + p.Next
	}
	if int64(len(seen)) != baseline+25 {
		t.Fatalf("pagination returned %d want %d", len(seen), baseline+25)
	}
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
