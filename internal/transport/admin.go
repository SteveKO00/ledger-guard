package transport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/SteveKO00/ledger-guard/web/admin"
	"net/http"
	"time"
)

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; frame-ancestors 'none'; form-action 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(admin.Page)
}
func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	ctx, c := context.WithTimeout(r.Context(), 3*time.Second)
	defer c()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	actor, role, e := s.Store.Authenticate(ctx, r.Header.Get("X-API-Key"))
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		w.WriteHeader(503)
		return
	}
	if len(r.Header.Values("X-API-Key")) != 1 || e != nil || (role != "admin" && role != "auditor") {
		if s.Store.Reject(ctx, actor, "summary", "FORBIDDEN") != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(403)
		_, _ = w.Write([]byte(`{"code":"FORBIDDEN"}`))
		return
	}
	var n, backlog, drift int64
	if s.Store.DB.QueryRowContext(ctx, "SELECT (SELECT count(*) FROM transfers),(SELECT count(*) FROM outbox WHERE sent_at IS NULL),(SELECT count(*) FROM drift)").Scan(&n, &backlog, &drift) != nil {
		w.WriteHeader(503)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]int64{"transfers": n, "backlog": backlog, "drift": drift})
}
