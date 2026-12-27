// Standalone projection service. It does not receive ledger credentials.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/SteveKO00/ledger-guard/internal/adapters/localaws"
	"github.com/SteveKO00/ledger-guard/internal/outbox"
	_ "github.com/lib/pq"
	"log"
	"os"
	"strconv"
	"time"
)

func main() {
	c, e := localaws.New()
	if e != nil {
		log.Fatal("emulator unavailable")
	}
	q := os.Getenv("LG_QUEUE")
	if !localaws.ValidQueue(q) {
		log.Fatal("invalid queue")
	}
	port, e := strconv.ParseUint(os.Getenv("PGPORT"), 10, 16)
	if e != nil {
		log.Fatal("invalid local port")
	}
	dns := fmt.Sprintf("host=127.0.0.1 port=%d user=lg_reader sslmode=disable connect_timeout=2 dbname=", port)
	ledger, e := sql.Open("postgres", dns+"ledger")
	if e != nil || ledger.Ping() == nil {
		log.Fatal("ledger isolation check failed")
	}
	_ = ledger.Close()
	db, e := sql.Open("postgres", dns+"readmodel")
	if e != nil || db.Ping() != nil {
		log.Fatal("projection unavailable")
	}
	defer db.Close()
	w := outbox.Worker{DB: db, Client: c, Queue: q, DLQ: os.Getenv("LG_DLQ")}
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Second)
	defer cancel()
	n, e := strconv.Atoi(os.Getenv("LG_BATCH"))
	if e != nil || n < 1 || n > 1000 {
		log.Fatal("invalid batch")
	}
	for n > 0 {
		e = w.Consume(ctx)
		if errors.Is(e, sql.ErrNoRows) {
			time.Sleep(5 * time.Millisecond)
			continue
		}
		if e != nil {
			log.Fatal("consume failed")
		}
		n--
	}
}
