package tests

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCustomerWallet(t *testing.T) {
	f, other := setup(t), setup(t)
	res := f.call("GET", "/v1/wallets", f.key, "", "")
	res.want(t, 200, "OK")
	var data struct {
		Wallets []struct {
			ID      string `json:"id"`
			Balance string `json:"balance_vnd"`
		} `json:"wallets"`
	}
	check(t, json.Unmarshal([]byte(res.raw), &data))
	if len(data.Wallets) != 2 || strings.Contains(res.raw, other.a) || strings.Contains(res.raw, other.b) {
		t.Fatal("wallet ownership scope")
	}
	for _, w := range data.Wallets {
		if (w.ID == f.a && w.Balance != "1000000") || (w.ID == f.b && w.Balance != "100000") {
			t.Fatal("incorrect balance")
		}
	}
	f.exec(t, "UPDATE clients SET role='auditor' WHERE id=$1", other.actor)
	f.call("GET", "/v1/wallets", other.key, "", "").want(t, 403, "FORBIDDEN")
	f.exec(t, "REVOKE INSERT ON outbox FROM lg_customer")
	defer f.exec(t, "GRANT INSERT ON outbox TO lg_customer")
	f.call("GET", "/v1/wallets", f.key, "", "").want(t, 503, "UNAVAILABLE")
}
