package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestRiskObserve(t *testing.T) {
	f := setup(t)
	worker := open(t, "lg_worker")
	observe := func(id string, want bool) {
		t.Helper()
		var got bool
		check(t, worker.QueryRow("SELECT risk_observe('transfer',$1)", id).Scan(&got))
		if got != want {
			t.Fatalf("risk observation got %t want %t", got, want)
		}
	}
	normal := f.post(ledger.ID(), 1)
	normal.want(t, 201, "POSTED")
	observe(normal.result.ID, false)
	large := f.post(ledger.ID(), 400000)
	large.want(t, 201, "POSTED")
	observe(large.result.ID, true)
	observe(large.result.ID, false)
	third := f.post(ledger.ID(), 1)
	third.want(t, 201, "POSTED")
	observe(third.result.ID, true)
	f.expect(t, 1, "SELECT count(*) FROM risk_alerts WHERE source_id=$1 AND score=60 AND high_value AND NOT velocity", large.result.ID)
	f.expect(t, 1, "SELECT count(*) FROM risk_alerts WHERE source_id=$1 AND score=40 AND velocity AND NOT high_value", third.result.ID)
	observe(ledger.ID(), false)
	if _, err := f.api.Store.DB.Exec("SELECT risk_observe('transfer',$1)", large.result.ID); err == nil {
		t.Fatal("API can invoke worker risk observer")
	}
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
