package transport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/SteveKO00/ledger-guard/internal/audit"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"net/http"
	"strconv"
	"time"
)

func (s *Server) clearing(w http.ResponseWriter, r *http.Request) {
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
		if s.Store.Reject(ctx, actor, "clearing", code) != nil {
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
	wallet, id, decision := r.PathValue("wallet"), r.PathValue("request"), r.PathValue("decision")
	original := r.PathValue("original")
	var originalID any
	if original != "" {
		if !ledger.ValidID(original) || original == id {
			reject(400, "INVALID_REQUEST")
			return
		}
		originalID = original
	}
	var direction, amount string
	if r.URL.RawQuery != "" || !ledger.ValidID(wallet) || !ledger.ValidID(id) ||
		(decision != "request" && decision != "approve" && decision != "reject") ||
		!parseIdentityFields(w, r, map[string]*string{"direction": &direction, "amount_vnd": &amount}) {
		reject(400, "INVALID_REQUEST")
		return
	}
	qty, err := strconv.ParseInt(amount, 10, 64)
	if err != nil || qty < 1 || qty > 500000 || strconv.FormatInt(qty, 10) != amount ||
		(direction != "deposit" && direction != "withdrawal") {
		reject(400, "INVALID_REQUEST")
		return
	}
	var code string
	err = s.Store.DB.QueryRowContext(ctx, "SELECT clearing_command($1,$2,$3,$4,$5,$6,$7,$8,$9)", actor, credential, wallet, id, direction, qty, decision, ref, originalID).Scan(&code)
	if err != nil {
		s.Store.AuditFailures.Add(1)
		send(503, "UNAVAILABLE")
		return
	}
	switch code {
	case "PENDING":
		send(202, code)
	case "POSTED", "REJECTED":
		send(200, code)
	case "RATE_LIMITED":
		w.Header().Set("Retry-After", "60")
		send(429, code)
	case "FORBIDDEN", "INSUFFICIENT_FUNDS", "OVERFLOW":
		send(403, code)
	default:
		send(409, code)
	}
}
