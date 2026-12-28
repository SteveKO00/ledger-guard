package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestClearingSchema(t *testing.T) {
	f := setup(t)
	id := ledger.ID()
	f.exec(t, "INSERT INTO clearing_requests(id,wallet,maker,maker_version,wallet_version,direction,amount,expires_at) VALUES($1,$2,$3,0,0,'deposit',100,clock_timestamp()+interval '15 minutes')", id, f.a, f.actor)
	f.expect(t, 1, "SELECT count(*) FROM clearing_requests WHERE id=$1 AND amount=100", id)
	for _, query := range []string{
		"UPDATE clearing_requests SET amount=200 WHERE id=$1",
		"DELETE FROM clearing_requests WHERE id=$1",
	} {
		if _, err := f.db.Exec(query, id); err == nil {
			t.Fatal("mutable clearing instruction")
		}
	}
	if _, err := f.api.Store.DB.Exec("INSERT INTO clearing_requests SELECT * FROM clearing_requests WHERE false"); err == nil {
		t.Fatal("runtime has direct clearing insert privilege")
	}
	f.expect(t, 1000000, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
