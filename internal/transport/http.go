package transport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/SteveKO00/ledger-guard/internal/adapters"
	"github.com/SteveKO00/ledger-guard/internal/audit"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

type Server struct {
	Store                                        *adapters.Store
	posted, denied, replay, failed, total, nanos atomic.Int64
	buckets                                      [4]atomic.Int64
	attempts                                     [3][4]atomic.Int64
}

func (s *Server) Mux() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /admin", s.dashboard)
	m.HandleFunc("GET /wallet", s.walletPage)
	m.HandleFunc("GET /wallet/app.js", s.walletScript)
	m.HandleFunc("GET /v1/wallets", s.customerWallet)
	m.HandleFunc("GET /admin/console.js", s.dashboardScript)
	m.HandleFunc("POST /v1/auth/register", s.identityHTTP)
	m.HandleFunc("POST /v1/auth/login", s.identityHTTP)
	m.HandleFunc("POST /v1/auth/logout", s.identityHTTP)
	m.HandleFunc("POST /v1/auth/reset", s.identityHTTP)
	m.HandleFunc("POST /v1/auth/password", s.identityLifecycle)
	m.HandleFunc("POST /v1/admin/identities/{client}/{command}", s.identityLifecycle)
	m.HandleFunc("POST /v1/wallets/{wallet}/{action}/{request}/{decision}", s.control)
	m.HandleFunc("GET /v1/admin/summary", s.summary)
	m.HandleFunc("GET /v1/admin/operations/{section}", s.operations)
	m.HandleFunc("GET /v1/admin/risk", s.risk)
	m.HandleFunc("GET /v1/admin/reconciliation", s.reconciliation)
	m.HandleFunc("POST /v1/admin/risk/{alert}/investigation/{request}/{decision}", s.risk)
	m.HandleFunc("POST /v1/admin/risk/{alert}/review/{decision}", s.risk)
	m.HandleFunc("POST /v1/admin/risk/{alert}/freeze/{request}", s.risk)
	m.HandleFunc("POST /v1/clearing/{wallet}/{request}/{decision}", s.clearing)
	m.HandleFunc("POST /v1/clearing/{wallet}/{request}/reverse/{original}/{decision}", s.clearing)
	m.HandleFunc("GET /v1/transfers", s.api)
	m.HandleFunc("POST /v1/transfers", s.api)
	m.HandleFunc("POST /v1/transfers/{id}/reverse", s.api)
	m.HandleFunc("GET /v1/transfers/{id}", s.api)
	return m
}
func (s *Server) Internal() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /live", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	m.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, c := context.WithTimeout(r.Context(), time.Second)
		defer c()
		if !s.Store.Policy.Valid() || s.Store.DB.PingContext(ctx) != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(200)
	})
	m.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		for k, v := range map[string]int64{"posted_total": s.posted.Load(), "denied_total": s.denied.Load(), "replay_total": s.replay.Load(), "unavailable_total": s.failed.Load(), "audit_failures_total": s.Store.AuditFailures.Load()} {
			fmt.Fprintf(w, "lg_%s %d\n", k, v)
		}
		fmt.Fprintln(w, "# TYPE lg_seconds histogram")
		for i, n := range []string{"0.01", "0.05", "0.25", "+Inf"} {
			fmt.Fprintf(w, "lg_seconds_bucket{le=%q} %d\n", n, s.buckets[i].Load())
		}
		fmt.Fprintf(w, "lg_seconds_count %d\nlg_seconds_sum %f\n", s.total.Load(), float64(s.nanos.Load())/1e9)
		for i, op := range []string{"transfer", "reverse", "read"} {
			for j, outcome := range []string{"success", "denied", "replay", "unavailable"} {
				fmt.Fprintf(w, "lg_attempts_total{operation=%q,outcome=%q} %d\n", op, outcome, s.attempts[i][j].Load())
			}
		}
		var count, retry, dead int64
		var age float64
		if s.Store.DB.QueryRowContext(r.Context(), "SELECT count(*),coalesce(sum(greatest(attempts-1,0)),0),count(*) FILTER(WHERE dead),coalesce(extract(epoch FROM now()-min(created_at)),0) FROM outbox WHERE sent_at IS NULL").Scan(&count, &retry, &dead, &age) == nil {
			fmt.Fprintf(w, "lg_backlog %d\nlg_oldest_seconds %f\nlg_pending_retries %d\nlg_dead %d\n", count, age, retry, dead)
		}
	})
	return m
}
func (s *Server) api(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		d := time.Since(start)
		s.total.Add(1)
		s.nanos.Add(int64(d))
		for i, v := range []time.Duration{10 * time.Millisecond, 50 * time.Millisecond, 250 * time.Millisecond, time.Hour} {
			if d <= v {
				s.buckets[i].Add(1)
			}
		}
	}()
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	ctx = audit.WithRequest(ctx)
	ref := audit.RequestID(ctx)
	w.Header().Set("X-Request-ID", ref)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	op := 0
	if r.Method == http.MethodGet {
		op = 2
	} else if r.PathValue("id") != "" {
		op = 1
	}
	send := func(status int, v any) {
		outcome := 0
		if w.Header().Get("Idempotent-Replay") == "true" {
			outcome = 2
		} else if status == 503 {
			outcome = 3
		} else if status >= 400 {
			outcome = 1
		}
		s.attempts[op][outcome].Add(1)
		observe(start, status, ref)
		if status == 503 {
			s.failed.Add(1)
		} else if outcome == 1 {
			s.denied.Add(1)
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	fail := func() { send(503, ledger.Result{Code: "UNAVAILABLE"}) }
	actor, role, credential, err := s.requestCredential(ctx, r)
	reject := func(n int, reason string) {
		if s.Store.Reject(ctx, actor, r.Method, reason) != nil {
			fail()
			return
		}
		send(n, ledger.Result{Code: reason})
	}
	if errors.Is(err, sql.ErrNoRows) {
		reject(401, "UNAUTHORIZED")
		return
	}
	if err != nil {
		fail()
		return
	}
	id := r.PathValue("id")
	if r.Method == http.MethodGet && id == "" {
		query, err := url.ParseQuery(r.URL.RawQuery)
		cursor := query.Get("cursor")
		if err != nil || (len(query) != 0 && (len(query) != 1 || len(query["cursor"]) != 1 || !ledger.ValidID(cursor))) {
			reject(400, "INVALID_REQUEST")
			return
		}
		page, err := s.Store.History(ctx, actor, credential, cursor)
		if errors.Is(err, sql.ErrNoRows) {
			reject(403, "FORBIDDEN")
			return
		}
		if err != nil {
			fail()
			return
		}
		send(200, page)
		return
	}
	if id != "" && !ledger.ValidID(id) {
		reject(400, "INVALID_REQUEST")
		return
	}
	if r.Method == http.MethodGet {
		t, e := s.Store.LookupAuthorized(ctx, actor, credential, id)
		if errors.Is(e, sql.ErrNoRows) {
			reject(403, "FORBIDDEN")
			return
		}
		if e != nil {
			fail()
			return
		}
		send(200, t)
		return
	}
	if role == "auditor" {
		reject(403, "FORBIDDEN")
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if len(r.Header.Values("Idempotency-Key")) != 1 || len(key) > 128 || strings.TrimSpace(key) == "" {
		reject(400, "INVALID_KEY")
		return
	}
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	if e != nil {
		reject(400, "INVALID_REQUEST")
		return
	}
	var t ledger.Request
	if id == "" {
		t, e = ledger.Parse(b)
		if e != nil {
			reject(400, "INVALID_REQUEST")
			return
		}
	} else if len(b) > 0 {
		reject(400, "INVALID_REQUEST")
		return
	}
	reply, e := s.Store.Apply(ctx, actor, credential, key, t, id)
	if e != nil {
		fail()
		return
	}
	if reply.Replay {
		s.replay.Add(1)
		w.Header().Set("Idempotent-Replay", "true")
	} else if reply.Status == 201 {
		s.posted.Add(1)
	}
	if reply.Status == 429 {
		w.Header().Set("Retry-After", fmt.Sprint(60-time.Now().UTC().Second()))
	}
	send(reply.Status, reply.Result)
}
