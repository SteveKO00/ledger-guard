package transport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/SteveKO00/ledger-guard/internal/audit"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"io"
	"net/http"
	"net/url"
	"time"
)

func (s *Server) risk(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(audit.WithRequest(r.Context()), 4*time.Second)
	defer cancel()
	ref := audit.RequestID(ctx)
	w.Header().Set("X-Request-ID", ref)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	send := func(status int, code string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(ledger.Result{Code: code})
	}
	actor, _, credential, err := s.requestCredential(ctx, r)
	reject := func(status int, code string) {
		if s.Store.Reject(ctx, actor, "risk", code) != nil {
			send(503, "UNAVAILABLE")
			return
		}
		send(status, code)
	}
	if errors.Is(err, sql.ErrNoRows) {
		reject(401, "UNAUTHORIZED")
		return
	}
	if err != nil {
		send(503, "UNAVAILABLE")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1))
	if err != nil || len(body) != 0 {
		reject(400, "INVALID_REQUEST")
		return
	}
	var code string
	if r.Method == http.MethodGet {
		q, queryErr := url.ParseQuery(r.URL.RawQuery)
		var cursor any
		if queryErr != nil || len(q) > 1 || (len(q) == 1 && (len(q["cursor"]) != 1 || !ledger.ValidID(q.Get("cursor")))) {
			reject(400, "INVALID_REQUEST")
			return
		}
		if len(q) == 1 {
			cursor = q.Get("cursor")
		}
		var payload []byte
		err = s.Store.DB.QueryRowContext(ctx, "SELECT risk_list($1,$2,$3,$4)", actor, credential, cursor, ref).Scan(&payload)
		if err == nil {
			var result ledger.Result
			err = json.Unmarshal(payload, &result)
			code = result.Code
			if err == nil && code == "OK" {
				_, _ = w.Write(payload)
				return
			}
		}
	} else {
		alert, decision, request := r.PathValue("alert"), r.PathValue("decision"), r.PathValue("request")
		if r.URL.RawQuery != "" || !ledger.ValidID(alert) ||
			(request == "" && decision != "false_positive" && decision != "escalate") ||
			(request != "" && (!ledger.ValidID(request) || (decision != "" && decision != "request" && decision != "approve" && decision != "reject"))) {
			reject(400, "INVALID_REQUEST")
			return
		}
		if request != "" && decision != "" {
			err = s.Store.DB.QueryRowContext(ctx, "SELECT investigation_control($1,$2,$3,$4,$5,$6)", actor, credential, alert, request, decision, ref).Scan(&code)
		} else if request != "" {
			err = s.Store.DB.QueryRowContext(ctx, "SELECT risk_link_freeze($1,$2,$3,$4,$5)", actor, credential, alert, request, ref).Scan(&code)
		} else {
			err = s.Store.DB.QueryRowContext(ctx, "SELECT risk_review($1,$2,$3,$4,$5)", actor, credential, alert, decision, ref).Scan(&code)
		}
	}
	if err != nil {
		s.Store.AuditFailures.Add(1)
		send(503, "UNAVAILABLE")
		return
	}
	switch code {
	case "PENDING":
		send(202, code)
	case "REVIEWED", "LINKED", "APPROVED", "REJECTED":
		send(200, code)
	case "FORBIDDEN":
		send(403, code)
	case "CONFLICT", "STALE":
		send(409, code)
	default:
		send(503, "UNAVAILABLE")
	}
}
