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

func (s *Server) customerWallet(w http.ResponseWriter, r *http.Request) {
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
		if s.Store.Reject(ctx, actor, "customer_wallet", code) != nil {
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
	if r.URL.RawQuery != "" {
		reject(400, "INVALID_REQUEST")
		return
	}
	var payload []byte
	var code string
	err = s.Store.DB.QueryRowContext(ctx, "SELECT customer_wallet($1,$2,$3)", actor, credential, ref).Scan(&payload)
	if err == nil {
		var result ledger.Result
		err = json.Unmarshal(payload, &result)
		code = result.Code
		if err == nil && code == "OK" {
			_, _ = w.Write(payload)
			return
		}
	}
	if err != nil {
		s.Store.AuditFailures.Add(1)
		send(503, "UNAVAILABLE")
		return
	}
	if code == "FORBIDDEN" {
		send(403, code)
		return
	}
	send(503, "UNAVAILABLE")
}
