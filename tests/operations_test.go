package tests

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOperationsProjection(t *testing.T) {
	f, admin, auditor := setup(t), setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	f.exec(t, "UPDATE clients SET role='auditor' WHERE id=$1", auditor.actor)
	base := "/v1/admin/operations/"
	f.call("GET", base+"overview", f.key, "", "").want(t, 403, "FORBIDDEN")
	f.call("GET", base+"unknown", admin.key, "", "").want(t, 400, "INVALID_REQUEST")
	for _, section := range []string{"overview", "clients", "wallets", "transfers", "wallet_controls", "clearing", "investigations", "audit"} {
		res := f.call("GET", base+section, auditor.key, "", "")
		res.want(t, 200, "OK")
		var page struct {
			Role  string            `json:"role"`
			Items []json.RawMessage `json:"items"`
		}
		check(t, json.Unmarshal([]byte(res.raw), &page))
		if page.Role != "auditor" || len(page.Items) > 20 || strings.Contains(res.raw, "key_digest") || strings.Contains(res.raw, "password_hash") || strings.Contains(res.raw, "token_digest") {
			t.Fatal("unsafe projection")
		}
		f.expect(t, 1, "SELECT count(*) FROM outbox WHERE payload->>'request_id'=$1 AND payload->>'action'='operations_list'", res.h.Get("X-Request-ID"))
	}
	f.exec(t, "REVOKE INSERT ON outbox FROM lg_operations")
	defer f.exec(t, "GRANT INSERT ON outbox TO lg_operations")
	f.call("GET", base+"wallets", admin.key, "", "").want(t, 503, "UNAVAILABLE")
}
