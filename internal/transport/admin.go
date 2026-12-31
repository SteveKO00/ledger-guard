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
	w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; style-src 'unsafe-inline'; script-src 'self'; frame-ancestors 'none'; form-action 'none'")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(admin.Page)
}
func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	ctx, c := context.WithTimeout(r.Context(), 3*time.Second)
	defer c()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	actor, role, credential, e := s.requestCredential(ctx, r)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		w.WriteHeader(503)
		return
	}
	if e != nil || (role != "admin" && role != "auditor") {
		if s.Store.Reject(ctx, actor, "summary", "FORBIDDEN") != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(403)
		_, _ = w.Write([]byte(`{"code":"FORBIDDEN"}`))
		return
	}
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	defer tx.Rollback()
	var allowed bool
	if err = tx.QueryRowContext(ctx, "SELECT coalesce(credential_role($1,$2) IN ('admin','auditor'),false)", actor, credential).Scan(&allowed); err != nil {
		w.WriteHeader(503)
		return
	}
	if !allowed {
		_ = tx.Rollback()
		if s.Store.Reject(ctx, actor, "summary", "FORBIDDEN") != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(403)
		_, _ = w.Write([]byte("{\"code\":\"FORBIDDEN\"}"))
		return
	}
	var n, backlog, drift int64
	if tx.QueryRowContext(ctx, "SELECT (SELECT count(*) FROM transfers),(SELECT count(*) FROM outbox WHERE sent_at IS NULL),(SELECT count(*) FROM drift)").Scan(&n, &backlog, &drift) != nil {
		w.WriteHeader(503)
		return
	}
	if err = tx.Commit(); err != nil {
		w.WriteHeader(503)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]int64{"transfers": n, "backlog": backlog, "drift": drift})
}

func (s *Server) dashboardScript(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(admin.Script)
}
