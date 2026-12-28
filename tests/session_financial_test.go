package tests

import (
	"encoding/json"
	"github.com/SteveKO00/ledger-guard/internal/identity"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSessionFinancial(t *testing.T) {
	f, other := setup(t), setup(t)
	actor := f.actor
	hash, err := identity.HashPassword("synthetic session passphrase")
	check(t, err)
	f.exec(t, "INSERT INTO identities(client_id,username,password_hash) VALUES($1,$2,$3)", actor, "session_"+actor[:8], hash)
	token, digest, err := identity.NewSession()
	check(t, err)
	var allowed bool
	check(t, f.api.Store.DB.QueryRow("SELECT identity_issue($1,1,$2,$3)", actor, digest, ledger.ID()).Scan(&allowed))
	if !allowed {
		t.Fatal("session issue failed")
	}
	call := func(method, path, body, key, bearer, legacy string, status int, code string) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		if legacy != "" {
			req.Header.Set("X-API-Key", legacy)
		}
		req.Header.Set("Idempotency-Key", key)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		f.api.Mux().ServeHTTP(rec, req)
		var result map[string]any
		check(t, json.Unmarshal(rec.Body.Bytes(), &result))
		if rec.Code != status || (code != "" && result["code"] != code) {
			t.Fatalf("HTTP %d code %v; want %d %s", rec.Code, result["code"], status, code)
		}
		return result
	}
	path, key := "/v1/transfers", ledger.ID()
	first := call(http.MethodPost, path, f.body(10), key, token, "", 201, "POSTED")
	id, ok := first["transfer_id"].(string)
	if !ok {
		t.Fatal("missing transfer id")
	}
	replay := call(http.MethodPost, path, f.body(10), key, token, "", 201, "POSTED")
	if replay["transfer_id"] != id {
		t.Fatal("replay mismatch")
	}
	call(http.MethodGet, path, "", "", token, "", 200, "")
	call(http.MethodGet, path+"/"+id, "", "", token, "", 200, "")
	call(http.MethodGet, path+"/"+id, "", "", "", other.key, 403, "FORBIDDEN")
	call(http.MethodPost, path, f.body(10), key, token, f.key, 401, "UNAUTHORIZED")
	call(http.MethodPost, path, f.body(10), key, "", f.key, 403, "FORBIDDEN")
	call(http.MethodPost, "/v1/auth/logout", "", "", token, "", 200, "LOGGED_OUT")
	call(http.MethodPost, path, f.body(10), key, token, "", 401, "UNAUTHORIZED")
	call(http.MethodGet, path+"/"+id, "", "", token, "", 401, "UNAUTHORIZED")
	f.expect(t, 999990, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
