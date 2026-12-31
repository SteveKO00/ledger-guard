package tests

import (
	"encoding/json"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestOperationsSecurity(t *testing.T) {
	f, admin, auditor := setup(t), setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	f.exec(t, "UPDATE clients SET role='auditor' WHERE id=$1", auditor.actor)
	for _, path := range []string{"/admin", "/admin/console.js"} {
		res, err := http.Get(f.url + path)
		check(t, err)
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		check(t, err)
		if res.StatusCode != 200 || res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Fatal("unsafe static response")
		}
		if path == "/admin" && (!strings.Contains(res.Header.Get("Content-Security-Policy"), "script-src 'self'") || strings.Contains(string(body), "<script>")) {
			t.Fatal("inline scripts permitted")
		}
	}
	base := "/v1/admin/operations/"
	for range 12 {
		setup(t)
	}
	var count int64
	check(t, f.db.QueryRow("SELECT count(*) FROM accounts").Scan(&count))
	seen := map[string]bool{}
	path := base + "wallets"
	for i := 0; ; i++ {
		if i > 100 {
			t.Fatal("pagination did not terminate")
		}
		res := f.call("GET", path, auditor.key, "", "")
		res.want(t, 200, "OK")
		var page struct {
			Items []struct {
				ID string `json:"id"`
			} `json:"items"`
			Next string `json:"next_cursor"`
		}
		check(t, json.Unmarshal([]byte(res.raw), &page))
		if len(page.Items) > 20 {
			t.Fatal("page too large")
		}
		for _, row := range page.Items {
			if seen[row.ID] {
				t.Fatal("duplicate wallet")
			}
			seen[row.ID] = true
		}
		if page.Next == "" {
			break
		}
		path = base + "wallets?cursor=" + page.Next
	}
	if int64(len(seen)) != count {
		t.Fatal("missing wallet")
	}
	rid := ledger.ID()
	control := "/v1/wallets/" + f.a + "/freeze/" + rid + "/"
	f.call("POST", control+"request", f.key, "", "").want(t, 202, "PENDING")
	f.call("POST", control+"approve", auditor.key, "", "").want(t, 403, "FORBIDDEN")
	f.call("POST", control+"approve", admin.key, "", "").want(t, 200, "APPROVED")
	f.expect(t, 1, "SELECT count(*) FROM accounts WHERE id=$1 AND frozen", f.a)
	f.exec(t, "UPDATE clients SET active=false WHERE id=$1", admin.actor)
	f.call("GET", base+"overview", admin.key, "", "").want(t, 401, "UNAUTHORIZED")
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
