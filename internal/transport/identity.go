package transport

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/SteveKO00/ledger-guard/internal/audit"
	"github.com/SteveKO00/ledger-guard/internal/identity"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	loginName       = regexp.MustCompile("^[a-z0-9_]{3,64}$")
	credentialSlots = make(chan struct{}, 4)
	logoutSlots     = make(chan struct{}, 4)
)

func parseIdentityFields(w http.ResponseWriter, r *http.Request, fields map[string]*string) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	if err != nil || !utf8.Valid(body) {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(body))
	if token, e := d.Token(); e != nil || token != json.Delim('{') {
		return false
	}
	for d.More() {
		token, e := d.Token()
		key, valid := token.(string)
		if e != nil || !valid || fields[key] == nil || d.Decode(fields[key]) != nil {
			return false
		}
		delete(fields, key)
	}
	if _, e := d.Token(); e != nil || len(fields) != 0 || d.Decode(new(any)) != io.EOF {
		return false
	}
	return true
}

func validPassword(password string) bool {
	return utf8.ValidString(password) && len(password) <= 1024 && utf8.RuneCountInString(password) >= 15
}

func parseCredentials(w http.ResponseWriter, r *http.Request) (name, password string, ok bool) {
	ok = parseIdentityFields(w, r, map[string]*string{"username": &name, "password": &password})
	return name, password, ok && loginName.MatchString(name) && validPassword(password)
}

func (s *Server) identityHTTP(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(audit.WithRequest(r.Context()), identityTimeout(r.URL.Path))
	defer cancel()
	ref := audit.RequestID(ctx)
	w.Header().Set("X-Request-ID", ref)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	action := strings.TrimPrefix(r.URL.Path, "/v1/auth/")
	send := func(status int, value any) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(value)
	}
	code := func(status int, value string) { send(status, ledger.Result{Code: value}) }
	reject := func(status int, reason string) {
		if s.Store.Reject(ctx, "", action, reason) != nil {
			code(503, "UNAVAILABLE")
			return
		}
		code(status, reason)
	}
	throttle := func() {
		w.Header().Set("Retry-After", "60")
		code(429, "RATE_LIMITED")
	}
	bucket, slots := "credentials", credentialSlots
	if action == "logout" || action == "reset" {
		bucket, slots = "logout", logoutSlots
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
		code(503, "UNAVAILABLE")
		return
	}
	if !allowed {
		throttle()
		return
	}
	if r.URL.RawQuery != "" || len(r.Header.Values("X-API-Key")) != 0 {
		reject(400, "INVALID_REQUEST")
		return
	}
	if action == "reset" {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1))
		cookies := browserCookies(r)
		if err != nil || len(body) != 0 || !browserOrigin(r) || len(r.Header.Values("Authorization")) != 0 || len(cookies) > 1 {
			reject(403, "FORBIDDEN")
			return
		}
		if len(cookies) == 1 {
			digest, err := identity.SessionDigest(cookies[0].Value)
			if err == nil {
				if err = s.Store.DB.QueryRowContext(ctx, "SELECT identity_logout($1,$2)", digest, ref).Scan(&allowed); err != nil {
					code(503, "UNAVAILABLE")
					return
				}
			} else if s.Store.Reject(ctx, "", action, "INVALID_REQUEST") != nil {
				code(503, "UNAVAILABLE")
				return
			}
		}
		writeBrowserCookie(w, r, "")
		code(200, "SESSION_RESET")
		return
	}
	if action == "logout" {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1))
		if err != nil || len(body) != 0 {
			reject(401, "UNAUTHORIZED")
			return
		}
		digest, cookie, ok := sessionCredential(r)
		if !ok {
			reject(401, "UNAUTHORIZED")
			return
		}
		if err = s.Store.DB.QueryRowContext(ctx, "SELECT identity_logout($1,$2)", digest, ref).Scan(&allowed); err != nil {
			code(503, "UNAVAILABLE")
			return
		}
		if !allowed {
			code(401, "UNAUTHORIZED")
			return
		}
		if cookie {
			writeBrowserCookie(w, r, "")
		}
		code(200, "LOGGED_OUT")
		return
	}
	if len(r.Header.Values("Authorization")) != 0 {
		reject(400, "INVALID_REQUEST")
		return
	}
	browser := len(r.Header.Values("X-LG-Browser")) != 0
	if (browser && !browserOrigin(r)) || len(browserCookies(r)) != 0 || (len(r.Header.Values("Origin")) != 0 && !browser) {
		reject(403, "FORBIDDEN")
		return
	}
	name, password, ok := parseCredentials(w, r)
	if !ok {
		reject(400, "INVALID_REQUEST")
		return
	}
	if action == "register" {
		encoded, err := identity.HashPassword(password)
		if err != nil {
			code(503, "UNAVAILABLE")
			return
		}
		actor, wallet := ledger.ID(), ledger.ID()
		if err = s.Store.DB.QueryRowContext(ctx, "SELECT identity_register($1,$2,$3,$4,$5)", actor, wallet, name, encoded, ref).Scan(&allowed); err != nil {
			code(503, "UNAVAILABLE")
			return
		}
		if !allowed {
			code(409, "REGISTRATION_REJECTED")
			return
		}
		send(201, map[string]string{"code": "REGISTERED", "account_id": wallet, "client_id": actor})
		return
	}
	if err := s.Store.DB.QueryRowContext(ctx, "SELECT identity_name_admit($1)", name).Scan(&allowed); err != nil {
		code(503, "UNAVAILABLE")
		return
	}
	if !allowed {
		throttle()
		return
	}
	var actor, encoded string
	var version int64
	err := s.Store.DB.QueryRowContext(ctx, "SELECT * FROM identity_lookup($1)", name).Scan(&actor, &encoded, &version)
	missing := errors.Is(err, sql.ErrNoRows)
	if err != nil && !missing {
		code(503, "UNAVAILABLE")
		return
	}
	if missing {
		// Synthetic encoding used only to equalize KDF work on missing users.
		encoded = "pbkdf2-sha256-v1$" + strings.Repeat("0", 32) + "$" + strings.Repeat("0", 64)
	}
	if !identity.VerifyPassword(password, encoded) || missing {
		reject(401, "UNAUTHORIZED")
		return
	}
	token, digest, err := identity.NewSession()
	if err != nil {
		code(503, "UNAVAILABLE")
		return
	}
	if err = s.Store.DB.QueryRowContext(ctx, "SELECT identity_issue($1,$2,$3,$4)", actor, version, digest, ref).Scan(&allowed); err != nil {
		code(503, "UNAVAILABLE")
		return
	}
	if !allowed {
		code(401, "UNAUTHORIZED")
		return
	}
	if browser {
		writeBrowserCookie(w, r, token)
		code(200, "LOGGED_IN")
		return
	}
	send(200, map[string]string{"code": "LOGGED_IN", "session_token": token, "token_type": "Bearer"})
}
