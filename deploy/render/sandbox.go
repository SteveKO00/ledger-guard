package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/SteveKO00/ledger-guard/internal/ledger"
)

//go:embed public/*
var assets embed.FS

func page(w http.ResponseWriter, name, media string) {
	data, err := assets.ReadFile("public/" + name)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", media+"; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
	_, _ = w.Write(data)
}
func servePage(w http.ResponseWriter, path string) bool {
	switch path {
	case "/":
		page(w, "index.html", "text/html")
	case "/demo":
		page(w, "demo.html", "text/html")
	case "/wallet":
		page(w, "wallet.html", "text/html")
	case "/style.css":
		page(w, "style.css", "text/css")
	case "/tour.js", "/home.js":
		page(w, path[1:], "text/javascript")
	case "/ledger.svg":
		page(w, "ledger.svg", "image/svg+xml")
	default:
		return false
	}
	return true
}

type visit struct {
	Wallet    string `json:"wallet"`
	Request   string `json:"request"`
	Transfer  string `json:"transfer"`
	Recipient string `json:"recipient"`
	expires   time.Time
}
type sandbox struct {
	api, checker, recipient string
	client                  *http.Client
	mu                      sync.Mutex
	visits                  map[string]visit
}

func newSandbox(api, key, dest string) *sandbox {
	return &sandbox{api: api, checker: key, recipient: dest, visits: make(map[string]visit),
		client: &http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 4, IdleConnTimeout: 30 * time.Second}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// Only server-built paths and bodies reach the loopback checker. Do not
// forward request headers or propagate upstream payloads, logs or redirects.
func (s *sandbox) call(ctx context.Context, path string, body any, cookie *http.Cookie, checker bool, out any) (int, *http.Cookie) {
	method := "GET"
	var data []byte
	if body != nil {
		method = "POST"
		data, _ = json.Marshal(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.api+path, bytes.NewReader(data))
	if err != nil {
		return 503, nil
	}
	req.Header.Set("Content-Type", "application/json")
	if checker {
		req.Header.Set("X-API-Key", s.checker)
	} else {
		req.Header.Set("X-LG-Browser", "1")
		if body != nil {
			req.Header.Set("Origin", s.api)
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
	}
	res, err := s.client.Do(req)
	if err != nil {
		return 503, nil
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return res.StatusCode, nil
	}
	if json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(out) != nil {
		return 503, nil
	}
	for _, c := range res.Cookies() {
		if c.Name == "lg_session" && c.HttpOnly && c.Secure && c.SameSite == http.SameSiteStrictMode && c.Value != "" {
			return res.StatusCode, c
		}
	}
	return res.StatusCode, nil
}

func (s *sandbox) start(w http.ResponseWriter, r *http.Request) {
	if len(r.CookiesNamed("lg_session")) != 0 {
		w.WriteHeader(409)
		return
	}
	creds := map[string]string{"username": "tour_" + ledger.Secret()[:24], "password": ledger.Secret()}
	var user struct {
		ID string `json:"account_id"`
	}
	status, _ := s.call(r.Context(), "/v1/auth/register", creds, nil, false, &user)
	if status == 429 {
		w.WriteHeader(429)
		return
	}
	if status != 201 || !ledger.ValidID(user.ID) {
		w.WriteHeader(503)
		return
	}
	var result ledger.Result
	status, c := s.call(r.Context(), "/v1/auth/login", creds, nil, false, &result)
	if status == 429 {
		w.WriteHeader(429)
		return
	}
	if status != 200 || c == nil || result.Code != "LOGGED_IN" {
		w.WriteHeader(503)
		return
	}
	v := visit{user.ID, ledger.ID(), ledger.ID(), s.recipient, time.Now().Add(time.Hour)}
	s.mu.Lock()
	for id, old := range s.visits {
		if time.Now().After(old.expires) {
			delete(s.visits, id)
		}
	}
	if len(s.visits) >= 1000 {
		s.mu.Unlock()
		w.WriteHeader(429)
		return
	}
	s.visits[ledger.Digest(c.Value)] = v
	s.mu.Unlock()
	http.SetCookie(w, c)
	w.WriteHeader(201)
	_ = json.NewEncoder(w).Encode(v)
}

type snapshot struct {
	Wallets []struct {
		ID       string
		Clearing []struct {
			ID, Direction, Status string
			Amount                string `json:"amount_vnd"`
		}
	}
}

func (s *sandbox) handle(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength != 0 || r.URL.RawQuery != "" {
		w.WriteHeader(400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/demo/health":
		req, _ := http.NewRequestWithContext(r.Context(), "GET", "http://127.0.0.1:9091/ready", nil)
		res, err := s.client.Do(req)
		if err != nil {
			w.WriteHeader(503)
			return
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			w.WriteHeader(503)
			return
		}
		_, _ = io.WriteString(w, `{"ready":true}`)
		return
	case "/demo/start":
		s.start(w, r)
		return
	}
	cookies := r.CookiesNamed("lg_session")
	if len(cookies) != 1 {
		w.WriteHeader(401)
		return
	}
	s.mu.Lock()
	v, ok := s.visits[ledger.Digest(cookies[0].Value)]
	s.mu.Unlock()
	if !ok || !time.Now().Before(v.expires) {
		w.WriteHeader(403)
		return
	}
	var state snapshot
	status, _ := s.call(r.Context(), "/v1/wallets", nil, cookies[0], false, &state)
	if status >= 500 {
		w.WriteHeader(503)
		return
	}
	if status != 200 || len(state.Wallets) != 1 || state.Wallets[0].ID != v.Wallet {
		w.WriteHeader(401)
		return
	}
	switch r.URL.Path {
	case "/admin":
		page(w, "demo.html", "text/html")
		return
	case "/demo/session":
		_ = json.NewEncoder(w).Encode(v)
		return
	case "/demo/approve", "/demo/reject":
	default:
		w.WriteHeader(404)
		return
	}
	if len(r.Header.Values("X-LG-Request")) != 1 || r.Header.Get("X-LG-Request") != v.Request {
		w.WriteHeader(409)
		return
	}
	for _, q := range state.Wallets[0].Clearing {
		if q.ID != v.Request || q.Status != "PENDING" || q.Direction != "deposit" || q.Amount != "100000" {
			continue
		}
		decision := "approve"
		if r.URL.Path == "/demo/reject" {
			decision = "reject"
		}
		var result ledger.Result
		status, _ = s.call(r.Context(), "/v1/clearing/"+v.Wallet+"/"+v.Request+"/"+decision, map[string]string{"direction": "deposit", "amount_vnd": "100000"}, nil, true, &result)
		if status == 429 {
			w.WriteHeader(429)
			return
		}
		if status >= 500 {
			w.WriteHeader(503)
			return
		}
		if status != 200 || (result.Code != "POSTED" && result.Code != "REJECTED") {
			w.WriteHeader(409)
			return
		}
		_ = json.NewEncoder(w).Encode(ledger.Result{Code: result.Code})
		return
	}
	w.WriteHeader(409)
}
