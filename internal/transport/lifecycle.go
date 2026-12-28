package transport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/SteveKO00/ledger-guard/internal/audit"
	"github.com/SteveKO00/ledger-guard/internal/identity"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"io"
	"net/http"
	"strings"
	"time"
)

var adminIdentitySlots = make(chan struct{}, 4)

func (s *Server) identityLifecycle(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(audit.WithRequest(r.Context()), 4*time.Second)
	defer cancel()
	ref := audit.RequestID(ctx)
	w.Header().Set("X-Request-ID", ref)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	admin := r.PathValue("client") != ""
	action, bucket, slots := "password_rotate", "credentials", credentialSlots
	if admin {
		action, bucket, slots = "identity_state", "admin", adminIdentitySlots
	}
	send := func(status int, code string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(ledger.Result{Code: code})
	}
	reject := func(status int, code string) {
		if s.Store.Reject(ctx, "", action, code) != nil {
			send(503, "UNAVAILABLE")
			return
		}
		send(status, code)
	}
	throttle := func() {
		w.Header().Set("Retry-After", "60")
		send(429, "RATE_LIMITED")
	}
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	default:
		throttle()
		return
	}
	var allowed bool
	if err := s.Store.DB.QueryRowContext(ctx, "SELECT identity_admit($1)", bucket).Scan(&allowed); err != nil {
		send(503, "UNAVAILABLE")
		return
	}
	if !allowed {
		throttle()
		return
	}
	if r.URL.RawQuery != "" {
		reject(400, "INVALID_REQUEST")
		return
	}
	if admin {
		target, command := r.PathValue("client"), r.PathValue("command")
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1))
		if err != nil || len(body) != 0 || !ledger.ValidID(target) || (command != "lock" && command != "unlock" && command != "disable") {
			reject(400, "INVALID_REQUEST")
			return
		}
		if len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("X-API-Key")) != 1 {
			reject(401, "UNAUTHORIZED")
			return
		}
		key := r.Header.Get("X-API-Key")
		actor, role, err := s.Store.Authenticate(ctx, key)
		if errors.Is(err, sql.ErrNoRows) {
			reject(401, "UNAUTHORIZED")
			return
		}
		if err != nil {
			send(503, "UNAVAILABLE")
			return
		}
		if role != "admin" {
			reject(403, "FORBIDDEN")
			return
		}
		if err = s.Store.DB.QueryRowContext(ctx, "SELECT identity_state_change($1,$2,$3,$4,$5)", actor, ledger.Digest(key), target, command, ref).Scan(&allowed); err != nil {
			send(503, "UNAVAILABLE")
			return
		}
		if !allowed {
			send(403, "FORBIDDEN")
			return
		}
		send(200, "STATE_CHANGED")
		return
	}
	header := r.Header.Get("Authorization")
	if len(r.Header.Values("X-API-Key")) != 0 || len(r.Header.Values("Authorization")) != 1 || !strings.HasPrefix(header, "Bearer ") {
		reject(401, "UNAUTHORIZED")
		return
	}
	digest, err := identity.SessionDigest(strings.TrimPrefix(header, "Bearer "))
	if err != nil {
		reject(401, "UNAUTHORIZED")
		return
	}
	var oldPassword, newPassword string
	if !parseIdentityFields(w, r, map[string]*string{"old_password": &oldPassword, "new_password": &newPassword}) ||
		!validPassword(oldPassword) || !validPassword(newPassword) || oldPassword == newPassword {
		reject(400, "INVALID_REQUEST")
		return
	}
	var encoded string
	var version int64
	err = s.Store.DB.QueryRowContext(ctx, "SELECT * FROM identity_rotation_lookup($1)", digest).Scan(&encoded, &version)
	if errors.Is(err, sql.ErrNoRows) {
		reject(401, "UNAUTHORIZED")
		return
	}
	if err != nil {
		send(503, "UNAVAILABLE")
		return
	}
	if !identity.VerifyPassword(oldPassword, encoded) {
		reject(401, "UNAUTHORIZED")
		return
	}
	changed, err := identity.HashPassword(newPassword)
	if err != nil {
		send(503, "UNAVAILABLE")
		return
	}
	if err = s.Store.DB.QueryRowContext(ctx, "SELECT identity_rotate($1,$2,$3,$4)", digest, version, changed, ref).Scan(&allowed); err != nil {
		send(503, "UNAVAILABLE")
		return
	}
	if !allowed {
		send(401, "UNAUTHORIZED")
		return
	}
	send(200, "PASSWORD_CHANGED")
}
