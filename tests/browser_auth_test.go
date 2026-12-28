package tests

import (
	"encoding/json"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBrowserAuthentication(t *testing.T) {
	f := setup(t)
	f.exec(t, "UPDATE identity_budget SET window_start=date_trunc('minute',clock_timestamp()),requests=0")
	body, err := json.Marshal(map[string]string{"username": "browser_" + ledger.ID()[:8], "password": "synthetic browser passphrase"})
	check(t, err)
	call := func(method, path, payload, origin string, marker bool, cookie *http.Cookie, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "http://127.0.0.1:8080"+path, strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if marker {
			req.Header.Set("X-LG-Browser", "1")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		f.api.Mux().ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s: HTTP %d want %d", path, rec.Code, status)
		}
		return rec
	}
	const origin = "http://127.0.0.1:8080"
	call("POST", "/v1/auth/register", string(body), origin, true, nil, 201)
	call("POST", "/v1/auth/login", string(body), "http://foreign.invalid", true, nil, 403)
	login := call("POST", "/v1/auth/login", string(body), origin, true, nil, 200)
	cookies := login.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].Path != "/" || !cookies[0].Secure || strings.Contains(login.Body.String(), cookies[0].Value) {
		t.Fatal("unsafe browser login response")
	}
	cookie := cookies[0]
	call("GET", "/v1/transfers", "", "", false, cookie, 200)
	call("POST", "/v1/auth/logout", "", "", false, cookie, 401)
	call("POST", "/v1/auth/logout", "", "http://foreign.invalid", true, cookie, 401)
	logout := call("POST", "/v1/auth/logout", "", origin, true, cookie, 200)
	cleared := logout.Result().Cookies()
	if len(cleared) != 1 || cleared[0].MaxAge >= 0 || !cleared[0].Secure || !cleared[0].HttpOnly || cleared[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("cookie not cleared")
	}
	call("GET", "/v1/transfers", "", "", false, cookie, 401)
	reset := call("POST", "/v1/auth/reset", "", origin, true, cookie, 200)
	if len(reset.Result().Cookies()) != 1 || reset.Result().Cookies()[0].MaxAge >= 0 {
		t.Fatal("stale cookie not cleared")
	}
	login = call("POST", "/v1/auth/login", string(body), origin, true, nil, 200)
	cookie = login.Result().Cookies()[0]
	call("POST", "/v1/auth/reset", "", "http://foreign.invalid", true, cookie, 403)
	call("GET", "/v1/transfers", "", "", false, cookie, 200)
	call("POST", "/v1/auth/reset", "", origin, true, cookie, 200)
	call("GET", "/v1/transfers", "", "", false, cookie, 401)
	call("POST", "/v1/auth/reset", "", origin, true, &http.Cookie{Name: "lg_session", Value: "invalid"}, 200)
	call("POST", "/v1/auth/reset", "", origin, true, nil, 200)
	call("POST", "/v1/auth/login", string(body), origin, true, nil, 200)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
