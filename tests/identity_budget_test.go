package tests

import (
	"encoding/json"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIdentityNameBudget(t *testing.T) {
	f := setup(t)
	f.exec(t, "UPDATE identity_budget SET window_start=date_trunc('minute',clock_timestamp()),requests=0")
	name := "budget_" + ledger.ID()[:8]
	other := "other_" + ledger.ID()[:8]
	var slot, otherSlot int
	check(t, f.db.QueryRow("SELECT (hashtextextended($1,37) & 4095)::int", name).Scan(&slot))
	for {
		check(t, f.db.QueryRow("SELECT (hashtextextended($1,37) & 4095)::int", other).Scan(&otherSlot))
		if slot != otherSlot {
			break
		}
		other = "other_" + ledger.ID()[:8]
	}
	f.exec(t, "UPDATE identity_name_budget SET window_start=date_trunc('minute',clock_timestamp()),requests=0 WHERE bucket IN ($1,$2)", slot, otherSlot)
	call := func(path, user string, want int) {
		t.Helper()
		body, err := json.Marshal(map[string]string{"username": user, "password": "synthetic budget passphrase"})
		check(t, err)
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/"+path, strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		f.api.Mux().ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s: HTTP %d want %d", path, rec.Code, want)
		}
		if want == 429 && rec.Header().Get("Retry-After") == "" {
			t.Fatal("missing retry hint")
		}
	}
	call("register", name, 201)
	// Exercise atomic quota without KDF cost or minute-boundary flakiness.
	f.exec(t, "UPDATE identity_name_budget SET window_start=date_trunc('minute',clock_timestamp()),requests=0 WHERE bucket=$1", slot)
	var allowed bool
	for range 8 {
		check(t, f.api.Store.DB.QueryRow("SELECT identity_name_admit($1)", name).Scan(&allowed))
		if !allowed {
			t.Fatal("premature quota denial")
		}
	}
	f.exec(t, "UPDATE identity_name_budget SET window_start=clock_timestamp()+interval '1 minute',requests=8 WHERE bucket=$1", slot)
	defer f.exec(t, "UPDATE identity_name_budget SET window_start=date_trunc('minute',clock_timestamp()),requests=0 WHERE bucket IN ($1,$2)", slot, otherSlot)
	call("login", name, 429)
	call("login", other, 401)
	f.expect(t, 4096, "SELECT count(*) FROM identity_name_budget")
	f.expect(t, 0, "SELECT count(*) FROM sessions s JOIN identities i ON i.client_id=s.client_id WHERE i.username=$1", name)
	if _, err := f.api.Store.DB.Exec("UPDATE identity_name_budget SET requests=0"); err == nil {
		t.Fatal("runtime can reset quota")
	}
}
