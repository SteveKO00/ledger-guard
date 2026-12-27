package main

import (
	"context"
	"database/sql"
	"errors"
	"github.com/SteveKO00/ledger-guard/internal/adapters"
	"github.com/SteveKO00/ledger-guard/internal/adapters/localaws"
	"github.com/SteveKO00/ledger-guard/internal/outbox"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	c, e := localaws.New()
	if e != nil {
		log.Fatal("local emulator configuration required")
	}
	db, e := adapters.Open("lg_worker")
	if e != nil {
		log.Fatal("local database required")
	}
	defer db.Close()
	w := outbox.Worker{DB: db, Client: c}
	if w.Bootstrap(ctx, "wallet-lab") != nil {
		log.Fatal("bootstrap failed")
	}
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	var next, report time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			if now.After(next) {
				if w.Probe(ctx) != nil {
					log.Print("destination unavailable")
				}
				next = now.Add(3 * time.Second)
			}
			if now.After(report) {
				if w.Report(ctx) != nil {
					log.Print("report pending")
				}
				report = now.Add(time.Minute)
			}
			for _, target := range []string{"s3", "sqs"} {
				if e := w.Deliver(ctx, target); e != nil && !errors.Is(e, sql.ErrNoRows) {
					log.Print("delivery pending")
				}
			}
			if e := w.Consume(ctx); e != nil && !errors.Is(e, sql.ErrNoRows) {
				log.Print("consumer pending")
			}
		}
	}
}
