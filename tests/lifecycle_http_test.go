package tests

import (
	"encoding/json"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLifecycleHTTP(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	f.exec(t, "UPDATE identity_budget SET window_start=date_trunc('minute',clock_timestamp()),requests=0")
	name := "lifecycle_http_" + ledger.ID()[:8]
	old := "synthetic initial passphrase"
	next := "synthetic changed passphrase"
	credentials := func(password string) string {
		b, err := json.Marshal(map[string]string{"username": name, "password": password})
		check(t, err)
		return string(b)
	}
	call := func(path, body, key, token string, status int, code string) map[string]string {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("X-API-Key", key)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		f.api.Mux().ServeHTTP(rec, req)
		var result map[string]string
		check(t, json.Unmarshal(rec.Body.Bytes(), &result))
		if rec.Code != status || result["code"] != code {
			t.Fatalf("status %d code %s; want %d %s", rec.Code, result["code"], status, code)
		}
		return result
	}
	auth := "/v1/auth/"
	registered := call(auth+"register", credentials(old), "", "", 201, "REGISTERED")
	path := "/v1/admin/identities/" + registered["client_id"] + "/"
	token := call(auth+"login", credentials(old), "", "", 200, "LOGGED_IN")["session_token"]
	call(path+"lock", "", f.key, "", 403, "FORBIDDEN")
	call(path+"lock", "", admin.key, "", 200, "STATE_CHANGED")
	call(auth+"login", credentials(old), "", "", 401, "UNAUTHORIZED")
	call(path+"unlock", "", admin.key, "", 200, "STATE_CHANGED")
	change := func(password string) string {
		b, err := json.Marshal(map[string]string{"old_password": password, "new_password": next})
		check(t, err)
		return string(b)
	}
	call(auth+"password", change(old), "", token, 401, "UNAUTHORIZED")
	token = call(auth+"login", credentials(old), "", "", 200, "LOGGED_IN")["session_token"]
	call(auth+"password", change("incorrect test passphrase"), "", token, 401, "UNAUTHORIZED")
	call(auth+"password", change(old), "", token, 200, "PASSWORD_CHANGED")
	call(auth+"password", change(old), "", token, 401, "UNAUTHORIZED")
	call(auth+"login", credentials(old), "", "", 401, "UNAUTHORIZED")
	call(auth+"login", credentials(next), "", "", 200, "LOGGED_IN")
	call(path+"disable", "", admin.key, "", 200, "STATE_CHANGED")
	call(path+"unlock", "", admin.key, "", 403, "FORBIDDEN")
	call(auth+"login", credentials(next), "", "", 401, "UNAUTHORIZED")
	f.expect(t, 0, "SELECT count(*) FROM sessions WHERE client_id=$1 AND revoked_at IS NULL", registered["client_id"])
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
