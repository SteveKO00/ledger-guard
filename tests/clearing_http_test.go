package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"sync"
	"testing"
)

func TestClearingHTTP(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	id := ledger.ID()
	path := "/v1/clearing/" + f.a + "/" + id + "/"
	body := `{"direction":"deposit","amount_vnd":"100"}`
	f.call("POST", path+"request", f.key, "", `{"direction":"deposit","amount_vnd":"0100"}`).want(t, 400, "INVALID_REQUEST")
	f.call("POST", path+"request", f.key, "", body).want(t, 202, "PENDING")
	f.call("POST", path+"approve", f.key, "", body).want(t, 403, "FORBIDDEN")
	var wg sync.WaitGroup
	results := make(chan response, 12)
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- f.call("POST", path+"approve", admin.key, "", body)
		}()
	}
	wg.Wait()
	close(results)
	for result := range results {
		result.want(t, 200, "POSTED")
	}
	f.expect(t, 1000100, "SELECT balance FROM accounts WHERE id=$1", f.a)
	f.expect(t, 2, "SELECT count(*) FROM entries WHERE batch=$1", id)
	f.expect(t, 1, "SELECT count(*) FROM clearing_reviews WHERE request_id=$1", id)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
