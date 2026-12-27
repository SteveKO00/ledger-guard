package tests

import (
	"encoding/json"
	"github.com/SteveKO00/ledger-guard/internal/adapters"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"strings"
	"testing"
)

func TestTransferHistory(t *testing.T) {
	f := setup(t)
	other := setup(t)
	const path = "/v1/transfers"
	read := func(key, query string) adapters.HistoryPage {
		r := f.call("GET", path+query, key, "", "")
		r.want(t, 200, "")
		var page adapters.HistoryPage
		check(t, json.Unmarshal([]byte(r.raw), &page))
		if page.Items == nil || r.h.Get("Cache-Control") != "no-store" {
			t.Fatal("missing array or unsafe caching")
		}
		f.expect(t, 1, "SELECT count(*) FROM audit_events a JOIN outbox o USING(event_id) WHERE o.target='s3' AND a.payload->>'action'='history' AND a.payload->>'request_id'=$1", r.h.Get("X-Request-ID"))
		return page
	}
	for range 21 {
		f.post(ledger.ID(), 1).want(t, 201, "POSTED")
	}
	first := read(f.key, "")
	if len(first.Items) != 20 || first.Next != first.Items[19].ID {
		t.Fatal("first page")
	}
	if len(read(other.key, "").Items) != 0 || len(read(other.key, "?cursor="+first.Next).Items) != 0 {
		t.Fatal("foreign history")
	}
	original := first.Items[0].ID
	f.call("POST", path+"/"+original+"/reverse", f.key, ledger.ID(), "").want(t, 201, "POSTED")
	second := read(f.key, "?cursor="+first.Next)
	if len(second.Items) != 1 || second.Next != "" || read(f.key, "").Items[0].Reversal != original {
		t.Fatal("pagination across reversal")
	}
	seen := map[string]bool{}
	for _, item := range append(first.Items, second.Items...) {
		if seen[item.ID] || item.Source != f.a || item.Destination != f.b || item.Amount != 1 || item.Currency != "VND" {
			t.Fatal("unexpected history item")
		}
		seen[item.ID] = true
	}
	for _, query := range []string{"?cursor=x", "?cursor=", "?unknown=1", "?cursor=" + original + "&cursor=" + original} {
		f.call("GET", path+query, f.key, "", "").want(t, 400, "INVALID_REQUEST")
	}
	f.call("GET", path, "", "", "").want(t, 401, "UNAUTHORIZED")
	f.exec(t, "UPDATE clients SET role='auditor' WHERE id=$1", other.actor)
	f.call("GET", path, other.key, "", "").want(t, 403, "FORBIDDEN")
	f.exec(t, "REVOKE INSERT ON audit_events FROM lg_api")
	defer f.exec(t, "GRANT INSERT ON audit_events TO lg_api")
	failed := f.call("GET", path, f.key, "", "")
	failed.want(t, 503, "UNAVAILABLE")
	if strings.Contains(failed.raw, original) {
		t.Fatal("data returned without audit")
	}
	f.expect(t, 999980, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
