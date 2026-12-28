package main

import (
	"fmt"
	"github.com/SteveKO00/ledger-guard/internal/adapters"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"log"
	"os"
)

func require(err error) {
	if err != nil {
		log.Fatal("lab operation failed")
	}
}
func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: lg seed | reconcile | close-day")
	}
	switch os.Args[1] {
	case "close-day":
		db, e := adapters.Open("lg_worker")
		require(e)
		defer db.Close()
		var id, day string
		var ok bool
		require(db.QueryRow("SELECT id,business_day::text,passed FROM check_day((statement_timestamp() AT TIME ZONE 'UTC')::date-1)").Scan(&id, &day, &ok))
		fmt.Printf("day=%s evidence=%s passed=%t\n", day, id, ok)
		if !ok {
			os.Exit(2)
		}
	case "seed":
		db, e := adapters.Open("lg_owner")
		require(e)
		defer db.Close()
		tx, e := db.Begin()
		require(e)
		defer tx.Rollback()
		actor, key := ledger.ID(), ledger.Secret()
		_, e = tx.Exec("INSERT INTO clients VALUES($1,$2,'operator',true)", actor, ledger.Digest(key))
		require(e)
		a, b := ledger.ID(), ledger.ID()
		for id, bal := range map[string]int64{a: 1000000, b: 100000} {
			_, e = tx.Exec("INSERT INTO accounts(id,owner_id,balance) VALUES($1,$2,$3)", id, actor, bal)
			require(e)
			_, e = tx.Exec("INSERT INTO entries(batch,account_id,delta) VALUES($1,$2,$3::bigint),($1,NULL,-$3::bigint)", ledger.ID(), id, bal)
			require(e)
		}
		admin := ledger.Secret()
		_, e = tx.Exec("INSERT INTO clients VALUES($1,$2,'admin',true)", ledger.ID(), ledger.Digest(admin))
		require(e)
		auditor := ledger.Secret()
		_, e = tx.Exec("INSERT INTO clients VALUES($1,$2,'auditor',true)", ledger.ID(), ledger.Digest(auditor))
		require(e)
		require(tx.Commit())
		root, e := os.OpenRoot(os.Getenv("LG_SOCKET"))
		require(e)
		defer root.Close()
		require(root.WriteFile("admin.key", []byte(admin), 0600))
		require(root.WriteFile("auditor.key", []byte(auditor), 0600))
		require(root.WriteFile("client.env", []byte(fmt.Sprintf("LG_KEY=%s\nA=%s\nB=%s\n", key, a, b)), 0600))
		fmt.Println("Synthetic pair seeded. Private fixture in $LG_SOCKET/client.env")
	case "reconcile":
		db, e := adapters.Open("lg_worker")
		require(e)
		defer db.Close()
		var n int
		require(db.QueryRow("SELECT count(*) FROM drift").Scan(&n))
		fmt.Printf("drift=%d\n", n)
		if n != 0 {
			os.Exit(1)
		}
	default:
		log.Fatal("unknown operation")
	}
}
