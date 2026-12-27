package tests

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/SteveKO00/ledger-guard/internal/adapters/localaws"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"github.com/SteveKO00/ledger-guard/internal/outbox"
	"os"
	"os/exec"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestEventContract(t *testing.T) {
	body := fmt.Sprintf(`{"schema_version":1,"event_id":"%s","transfer_id":"%s","amount_vnd":1,"kind":"TransferPosted"}`, ledger.ID(), ledger.ID())
	_, e := outbox.Decode([]byte(body))
	check(t, e)
	for _, bad := range []string{strings.Replace(body, "Posted", "Denied", 1), strings.Replace(body, "version\":1", "version\":2", 1), body + body, strings.Replace(body, "vnd\":1", "vnd\":-1", 1)} {
		if _, e = outbox.Decode([]byte(bad)); e == nil {
			t.Fatal("invalid event accepted")
		}
	}
}
func usage(who int) (float64, int64) {
	var u syscall.Rusage
	_ = syscall.Getrusage(who, &u)
	return float64(u.Utime.Nano()+u.Stime.Nano()) / 1e6, u.Maxrss
}
func TestServiceComparison(t *testing.T) {
	if os.Getenv("LG_COMPARE") != "1" {
		t.Skip("make compare")
	}
	for _, mode := range []string{"monolith", "service"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			f := setup(t)
			f.api.Store.Policy.RPM = 1000
			c, e := localaws.New()
			check(t, e)
			w := outbox.Worker{Client: c, DB: open(t, "lg_worker")}
			check(t, w.Bootstrap(ctx, "compare-"+mode))
			read := f.db
			dir := os.Getenv("LG_SOCKET")
			pwd, e := os.ReadFile(dir + "/reader")
			check(t, e)
			if mode == "service" {
				read, e = sql.Open("postgres", "host=127.0.0.1 dbname=readmodel user=lg_reader sslmode=disable password="+strings.TrimSpace(string(pwd)))
				check(t, e)
				defer read.Close()
			}
			const count = 40
			var lat, lag []time.Duration
			var recovery time.Duration
			cpu0, _ := usage(syscall.RUSAGE_SELF)
			child0, _ := usage(syscall.RUSAGE_CHILDREN)
			begin := time.Now()
			for batch := 0; batch < 2; batch++ {
				started := map[string]time.Time{}
				for range count / 2 {
					start := time.Now()
					r := f.post(ledger.ID(), 1)
					r.want(t, 201, "POSTED")
					lat = append(lat, time.Since(start))
					started[r.result.ID] = time.Now()
					check(t, w.Deliver(ctx, "sqs"))
				}
				// Hold consumption for a fixed batch, then restart it and drain the queue.
				recoveryStart := time.Now()
				if mode == "monolith" {
					for range count / 2 {
						check(t, w.Consume(ctx))
					}
				} else {
					cmd := exec.CommandContext(ctx, dir+"/reconciler")
					cmd.Env = []string{"PGPORT=" + os.Getenv("PGPORT"), "PGPASSWORD=" + strings.TrimSpace(string(pwd)), "AWS_SHARED_CREDENTIALS_FILE=" + os.Getenv("AWS_SHARED_CREDENTIALS_FILE"), "AWS_ENDPOINT_URL=" + localaws.Endpoint, "AWS_EC2_METADATA_DISABLED=true", "LG_QUEUE=" + w.Queue, "LG_DLQ=" + w.DLQ, fmt.Sprintf("LG_BATCH=%d", count/2)}
					cmd.Stderr = os.Stderr
					check(t, cmd.Run())
				}
				recovery = time.Since(recoveryStart)
				for id, start := range started {
					var projected time.Time
					var amount int64
					check(t, read.QueryRow("SELECT projected_at,amount FROM projection WHERE transfer_id=$1", id).Scan(&projected, &amount))
					if amount != 1 {
						t.Fatal("amount mismatch")
					}
					lag = append(lag, projected.Sub(start))
				}
			}
			elapsed := time.Since(begin)
			cpu, rss := usage(syscall.RUSAGE_SELF)
			child, crss := usage(syscall.RUSAGE_CHILDREN)
			sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
			sort.Slice(lag, func(i, j int) bool { return lag[i] < lag[j] })
			f.expect(t, count, "SELECT count(*) FROM transfers WHERE source=$1", f.a)
			f.expect(t, 0, "SELECT count(*) FROM drift")
			t.Logf("mode=%s n=40 errors=0 APIp95=%v e2eTPS=%.2f lagP95=%v restartDrain=%v cpu_ms=%.1f parent_peak_KiB=%d child_peak_KiB=%d", mode, lat[37], count/elapsed.Seconds(), lag[37], recovery, cpu-cpu0+child-child0, rss, crss)
		})
	}
}
