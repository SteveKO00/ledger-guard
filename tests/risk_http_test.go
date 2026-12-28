package tests

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
)

func TestRiskHTTP(t *testing.T) {
	f, admin, auditor := setup(t), setup(t), setup(t)
	f.exec(t, "UPDATE clients SET role='admin' WHERE id=$1", admin.actor)
	f.exec(t, "UPDATE clients SET role='auditor' WHERE id=$1", auditor.actor)
	p := f.post(ledger.ID(), 400000)
	p.want(t, 201, "POSTED")
	worker := open(t, "lg_worker")
	var created bool
	check(t, worker.QueryRow("SELECT risk_observe('transfer',$1)", p.result.ID).Scan(&created))
	if !created {
		t.Fatal("missing alert")
	}
	var id string
	check(t, f.db.QueryRow("SELECT id FROM risk_alerts WHERE source_id=$1", p.result.ID).Scan(&id))
	base := "/v1/admin/risk"
	f.call("GET", base, f.key, "", "").want(t, 403, "FORBIDDEN")
	list := f.call("GET", base, auditor.key, "", "")
	list.want(t, 200, "OK")
	f.expect(t, 1, "SELECT count(*) FROM audit_events WHERE payload->>'request_id'=$1 AND payload->>'action'='risk_list'", list.h.Get("X-Request-ID"))
	path := base + "/" + id
	f.call("POST", path+"/review/escalate", auditor.key, "", "").want(t, 403, "FORBIDDEN")
	rs := concurrent(2, func(i int) response {
		return f.call("POST", path+"/review/escalate", admin.key, "", "")
	})
	for _, res := range rs {
		res.want(t, 200, "REVIEWED")
	}
	f.expect(t, 1, "SELECT count(*) FROM risk_reviews WHERE alert_id=$1", id)
	f.call("POST", path+"/review/false_positive", admin.key, "", "").want(t, 409, "CONFLICT")
	rid := ledger.ID()
	freeze := "/v1/wallets/" + f.a + "/freeze/" + rid
	f.call("POST", freeze+"/request", f.key, "", "").want(t, 202, "PENDING")
	f.call("POST", path+"/freeze/"+rid, auditor.key, "", "").want(t, 403, "FORBIDDEN")
	link := f.call("POST", path+"/freeze/"+rid, admin.key, "", "")
	link.want(t, 200, "LINKED")
	f.expect(t, 1, "SELECT count(*) FROM risk_freeze_links WHERE alert_id=$1 AND request_id=$2", id, rid)
	f.expect(t, 1, "SELECT count(*) FROM outbox WHERE payload->>'request_id'=$1 AND payload->>'action'='risk_link_freeze'", link.h.Get("X-Request-ID"))
	f.expect(t, 0, "SELECT count(*) FROM accounts WHERE id=$1 AND frozen", f.a)
	f.call("POST", freeze+"/approve", admin.key, "", "").want(t, 200, "APPROVED")
	f.expect(t, 1, "SELECT count(*) FROM accounts WHERE id=$1 AND frozen", f.a)
	f.expect(t, 0, "SELECT count(*) FROM drift")
}
