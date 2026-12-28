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
	"time"
)

func (s *Server) control(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(audit.WithRequest(r.Context()), 4*time.Second)
	defer cancel()
	ref := audit.RequestID(ctx)
	w.Header().Set("X-Request-ID", ref)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	send := func(status int, code string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(ledger.Result{Code: code})
	}
	key := r.Header.Get("X-API-Key")
	actor, _, err := s.Store.Authenticate(ctx, key)
	reject := func(status int, code string) {
		if s.Store.Reject(ctx, actor, "wallet_control", code) != nil {
			send(503, "UNAVAILABLE")
			return
		}
		send(status, code)
	}
	if errors.Is(err, sql.ErrNoRows) || len(r.Header.Values("X-API-Key")) != 1 {
		reject(401, "UNAUTHORIZED")
		return
	}
	if err != nil {
		send(503, "UNAVAILABLE")
		return
	}
	wallet, id := r.PathValue("wallet"), r.PathValue("request")
	action, decision := r.PathValue("action"), r.PathValue("decision")
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1))
	if err != nil || len(body) != 0 || r.URL.RawQuery != "" || !ledger.ValidID(wallet) || !ledger.ValidID(id) ||
		(action != "freeze" && action != "unfreeze") || (decision != "request" && decision != "approve" && decision != "reject") {
		reject(400, "INVALID_REQUEST")
		return
	}
	var code string
	err = s.Store.DB.QueryRowContext(ctx, "SELECT wallet_control($1,$2,$3,$4,$5,$6,$7)", actor, ledger.Digest(key), wallet, id, action == "freeze", decision, ref).Scan(&code)
	if err != nil {
		s.Store.AuditFailures.Add(1)
		send(503, "UNAVAILABLE")
		return
	}
	switch code {
	case "PENDING":
		send(202, code)
	case "APPROVED", "REJECTED":
		send(200, code)
	case "FORBIDDEN":
		send(403, code)
	default:
		send(409, code)
	}
}
