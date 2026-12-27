package main

import (
	"fmt"
	"github.com/SteveKO00/ledger-guard/internal/adapters"
	"github.com/SteveKO00/ledger-guard/internal/policy"
	"github.com/SteveKO00/ledger-guard/internal/transport"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--uid" {
		fmt.Println(os.Geteuid())
		return
	}
	db, e := adapters.Open("lg_api")
	if e != nil {
		log.Fatal("local configuration unavailable")
	}
	defer db.Close()
	p := policy.Config{Version: os.Getenv("LG_POLICY_VERSION"), Strict: os.Getenv("LG_STRICT") == "1"}
	p.Limit, _ = strconv.ParseInt(os.Getenv("LG_LIMIT"), 10, 64)
	p.RPM, _ = strconv.ParseInt(os.Getenv("LG_RPM"), 10, 64)
	if !p.Valid() {
		log.Fatal("invalid policy")
	}
	s := &transport.Server{Store: &adapters.Store{DB: db, Policy: p}}
	serve := func(port string, h http.Handler) {
		srv := &http.Server{Addr: "127.0.0.1:" + port, Handler: h, ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 7 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192, ErrorLog: log.New(io.Discard, "", 0)}
		if srv.ListenAndServe() != nil {
			log.Fatal("listener stopped")
		}
	}
	fmt.Println("Ledger API on loopback 8080, internal health on 9091")
	go serve("9091", s.Internal())
	serve("8080", s.Mux())
}
