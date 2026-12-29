package tests

import (
	"encoding/json"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestRiskInvestigation(t *testing.T) {
	f, maker, checker := setup(t), setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id IN ($1,$2)", maker.actor, checker.actor)
	p := f.post(ledger.ID(), 400000)
	p.want(t, 201, "POSTED")
	worker := open(t, "lg_worker")
	var created bool
	check(t, worker.QueryRow("SELECT risk_observe('transfer',$1)", p.result.ID).Scan(&created))
	if !created {
		t.Fatal("missing alert")
	}
	var aid string
	check(t, f.db.QueryRow("SELECT id FROM risk_alerts WHERE source_id=$1", p.result.ID).Scan(&aid))
	base := "/v1/admin/risk/" + aid
	f.call("POST", base+"/review/escalate", maker.key, "", "").want(t, 200, "REVIEWED")
	stale := base + "/investigation/" + ledger.ID() + "/"
	f.call("POST", stale+"request", maker.key, "", "").want(t, 202, "PENDING")
	old := maker.key
	maker.key = ledger.Secret()
	f.exec(t, "UPDATE clients SET key_digest=$1 WHERE id=$2", ledger.Digest(maker.key), maker.actor)
	f.call("POST", stale+"approve", checker.key, "", "").want(t, 409, "STALE")
	f.exec(t, "UPDATE clients SET key_digest=$1 WHERE id=$2", ledger.Digest(old), maker.actor)
	maker.key = old
	f.call("POST", stale+"request", maker.key, "", "").want(t, 409, "STALE")
	f.call("POST", stale+"approve", checker.key, "", "").want(t, 409, "STALE")
	f.expect(t, 0, "SELECT count(*) FROM accounts WHERE id=$1 AND frozen", f.a)
	rid := ledger.ID()
	path := base + "/investigation/" + rid + "/"
	f.call("POST", path+"request", maker.key, "", "").want(t, 202, "PENDING")
	f.call("POST", path+"approve", maker.key, "", "").want(t, 403, "FORBIDDEN")
	f.call("POST", path+"approve", f.key, "", "").want(t, 403, "FORBIDDEN")
	f.exec(t, "REVOKE INSERT ON outbox FROM lg_investigation")
	defer f.exec(t, "GRANT INSERT ON outbox TO lg_investigation")
	f.call("POST", path+"approve", checker.key, "", "").want(t, 503, "UNAVAILABLE")
	f.expect(t, 0, "SELECT count(*) FROM investigation_reviews WHERE request_id=$1", rid)
	f.expect(t, 0, "SELECT count(*) FROM accounts WHERE id=$1 AND frozen", f.a)
	f.exec(t, "GRANT INSERT ON outbox TO lg_investigation")
	for _, res := range concurrent(2, func(int) response {
		return f.call("POST", path+"approve", checker.key, "", "")
	}) {
		res.want(t, 200, "APPROVED")
	}
	f.expect(t, 1, "SELECT count(*) FROM investigation_reviews WHERE request_id=$1 AND approved", rid)
	f.expect(t, 1, "SELECT count(*) FROM accounts WHERE id=$1 AND frozen", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}

func TestRiskPagination(t *testing.T) {
	f, admin := setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	// Synthetic owner fixtures, no runtime insertion permission.
	for range 25 {
		f.exec(t, "INSERT INTO risk_alerts(source_kind,source_id,wallet,policy_version,score,high_value,velocity) VALUES('transfer',$1,$2,'risk-lab-v1',60,true,false)", ledger.ID(), f.a)
	}
	type page struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Next string `json:"next_cursor"`
	}
	seen := map[string]bool{}
	path := "/v1/admin/risk"
	for i := 0; ; i++ {
		if i > 100 {
			t.Fatal("pagination did not terminate")
		}
		res := f.call("GET", path, admin.key, "", "")
		res.want(t, 200, "OK")
		var p page
		check(t, json.Unmarshal([]byte(res.raw), &p))
		if len(p.Items) > 20 {
			t.Fatal("page too large")
		}
		for _, a := range p.Items {
			if seen[a.ID] {
				t.Fatal("duplicate alert")
			}
			seen[a.ID] = true
		}
		if p.Next == "" {
			break
		}
		path = "/v1/admin/risk?cursor=" + p.Next
	}
	if len(seen) < 25 {
		t.Fatal("missing alerts")
	}
}
