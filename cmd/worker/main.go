package main

import (
	"context"
	"github.com/SteveKO00/ledger-guard/internal/adapters"
	"github.com/SteveKO00/ledger-guard/internal/adapters/localaws"
	"github.com/SteveKO00/ledger-guard/internal/outbox"
	"log"
	"os"
	"os/signal"
	"syscall"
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
	w.Run(ctx, func(name string) { log.Print(name + " pending") })
}
