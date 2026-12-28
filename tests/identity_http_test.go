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

func TestIdentityHTTP(t *testing.T) {
	f := setup(t)
	name := "http_" + ledger.ID()[:8]
	body := "{\"username\":\"" + name + "\",\"password\":\"synthetic test passphrase\"}"
	call := func(path, payload, token string, status int, code string) map[string]string {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/"+path, strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		f.api.Mux().ServeHTTP(rec, req)
		var result map[string]string
		check(t, json.Unmarshal(rec.Body.Bytes(), &result))
		if rec.Code != status || result["code"] != code || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("identity %s: status %d code %s", path, rec.Code, result["code"])
		}
		return result
	}
	call("register", body[:len(body)-1]+",\"role\":\"admin\"}", "", 400, "INVALID_REQUEST")
	call("register", body[:len(body)-1]+",\"username\":\"other\"}", "", 400, "INVALID_REQUEST")
	registered := call("register", body, "", 201, "REGISTERED")
	call("register", body, "", 409, "REGISTRATION_REJECTED")
	call("login", strings.Replace(body, name, "missing_"+name, 1), "", 401, "UNAUTHORIZED")
	call("login", strings.Replace(body, "synthetic test passphrase", "different test passphrase", 1), "", 401, "UNAUTHORIZED")
	login := call("login", body, "", 200, "LOGGED_IN")
	token := login["session_token"]
	digest, err := identity.SessionDigest(token)
	check(t, err)
	f.expect(t, 1, "SELECT count(*) FROM sessions WHERE token_digest=$1 AND revoked_at IS NULL", digest)
	f.expect(t, 1, "SELECT count(*) FROM accounts WHERE id=$1 AND balance=0", registered["account_id"])
	call("logout", "", token, 200, "LOGGED_OUT")
	call("logout", "", token, 401, "UNAUTHORIZED")
	f.expect(t, 0, "SELECT count(*) FROM identity_session($1)", digest)
	f.expect(t, 0, "SELECT count(*) FROM drift")
	// Force exhaustion without expensive repeated hashing or waiting on a minute boundary.
	f.exec(t, "UPDATE identity_budget SET window_start=clock_timestamp()+interval '1 minute',requests=30 WHERE bucket='credentials'")
	defer f.exec(t, "UPDATE identity_budget SET window_start=date_trunc('minute',clock_timestamp()),requests=0 WHERE bucket='credentials'")
	call("login", body, "", 429, "RATE_LIMITED")
	call("logout", "", token, 401, "UNAUTHORIZED")
}
