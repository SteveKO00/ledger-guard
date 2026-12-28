package tests

import (
	"encoding/json"
	"github.com/SteveKO00/ledger-guard/internal/identity"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSessionControls(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	hash, err := identity.HashPassword("synthetic maker passphrase")
	check(t, err)
	f.exec(t, "INSERT INTO identities(client_id,username,password_hash) VALUES($1,$2,$3)", f.actor, "maker_"+f.actor[:8], hash)
	issue := func(version int) string {
		t.Helper()
		token, digest, err := identity.NewSession()
		check(t, err)
		var ok bool
		check(t, f.api.Store.DB.QueryRow("SELECT identity_issue($1,$2,$3,$4)", f.actor, version, digest, ledger.ID()).Scan(&ok))
		if !ok {
			t.Fatal("session issue denied")
		}
		return token
	}
	request := func(method, path, token string, want int, code string) {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		f.api.Mux().ServeHTTP(rec, req)
		var result ledger.Result
		check(t, json.Unmarshal(rec.Body.Bytes(), &result))
		if rec.Code != want || result.Code != code {
			t.Fatalf("status %d code %s; want %d %s", rec.Code, result.Code, want, code)
		}
	}
	token := issue(1)
	base := "/v1/wallets/" + f.a + "/freeze/"
	stale := base + ledger.ID()
	request(http.MethodPost, stale+"/request", token, 202, "PENDING")
	request(http.MethodGet, "/v1/admin/summary", token, 403, "FORBIDDEN")
	var ok bool
	for _, command := range []string{"lock", "unlock"} {
		check(t, f.api.Store.DB.QueryRow("SELECT identity_state_change($1,$2,$3,$4,$5)", admin.actor, ledger.Digest(admin.key), f.actor, command, ledger.ID()).Scan(&ok))
		if !ok {
			t.Fatal("state change denied")
		}
	}
	admin.call("POST", stale+"/approve", admin.key, "", "").want(t, 409, "STALE")
	request(http.MethodPost, stale+"/request", token, 401, "UNAUTHORIZED")
	token = issue(3)
	request(http.MethodPost, stale+"/request", token, 409, "STALE")
	fresh := base + ledger.ID()
	request(http.MethodPost, fresh+"/request", token, 202, "PENDING")
	admin.call("POST", fresh+"/approve", admin.key, "", "").want(t, 200, "APPROVED")
	f.expect(t, 1, "SELECT count(*) FROM accounts WHERE id=$1 AND frozen", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
