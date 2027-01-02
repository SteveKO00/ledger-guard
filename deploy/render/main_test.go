package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
)

func TestWalletBoundary(t *testing.T) {
	const host = "demo.onrender.com"
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "http://"+r.Host || r.Header.Get("X-LG-Browser") != "1" || r.Header.Get("X-Forwarded-Host") != "" {
			t.Error("unexpected upstream headers")
		}
		w.WriteHeader(204)
	}))
	defer up.Close()
	backend, _ := url.Parse(up.URL)
	h := edge(host, backend, newSandbox(up.URL, "", ""))
	for _, tt := range []struct {
		path, origin, header string
		want                 int
	}{
		{"/v1/auth/login", "https://" + host, "1", 204},
		{"/v1/auth/login", "https://other.invalid", "1", 403},
		{"/v1/auth/login", "https://" + host, "", 403},
		{"/admin", "", "", 404}, {"/v1/admin/summary", "", "", 404}, {"/ready", "", "", 404}, {"/metrics", "", "", 404},
	} {
		r := httptest.NewRequest("POST", tt.path, nil)
		r.Host = host
		r.Header.Set("Origin", tt.origin)
		r.Header.Set("X-LG-Browser", tt.header)
		r.Header.Set("X-Forwarded-Host", "other.invalid")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tt.want {
			t.Errorf("%s got %d want %d", tt.path, w.Code, tt.want)
		}
	}
}

func TestScopedReviewer(t *testing.T) {
	const host = "demo.onrender.com"
	const path = "/v1/clearing/wallet/request/approve"
	var checks atomic.Int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/wallets":
			if r.Header.Get("X-API-Key") != "" {
				t.Error("review credential in wallet read")
			}
			switch r.Header.Get("Cookie") {
			case "lg_session=first":
				_, _ = io.WriteString(w, `{"wallets":[{"id":"wallet","clearing":[{"id":"request","amount_vnd":"100000","direction":"deposit","status":"PENDING"}]}]}`)
			case "lg_session=second":
				_, _ = io.WriteString(w, `{"wallets":[{"id":"other","clearing":[]}]}`)
			default:
				w.WriteHeader(401)
			}
		case path:
			checks.Add(1)
			if r.Header.Get("X-API-Key") != "fixture" || r.Header.Get("Cookie") != "" {
				t.Error("mixed principals")
			}
			_, _ = io.WriteString(w, `{"code":"POSTED"}`)
		default:
			t.Error("unexpected path")
			w.WriteHeader(404)
		}
	}))
	defer up.Close()
	backend, _ := url.Parse(up.URL)
	demo := newSandbox(up.URL, "fixture", "")
	v := visit{Wallet: "wallet", Request: "request"}
	h := edge(host, backend, demo)
	for _, tt := range []struct {
		method, path, cookie, id string
		want                     int
	}{
		{"GET", "/admin", "", "", 401},
		{"GET", "/v1/admin/summary", "first", "", 404},
		{"GET", "/metrics", "first", "", 404},
		{"POST", "/demo/approve", "first", "wrong", 409},
		{"GET", "/admin", "ordinary", "", 403},
		{"GET", "/admin", "first", "", 200},
		{"POST", "/demo/approve", "first", "wrong", 409},
		{"POST", "/demo/approve", "second", "request", 401},
		{"POST", "/demo/approve", "revoked", "request", 401},
		{"POST", "/demo/approve?wallet=other", "first", "request", 400},
		{"POST", path, "first", "request", 404},
		{"POST", "/demo/approve", "first", "request", 200},
	} {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		req.Host = host
		if tt.cookie != "" {
			req.AddCookie(&http.Cookie{Name: "lg_session", Value: tt.cookie})
			if tt.cookie != "ordinary" {
				req.AddCookie(tourCookie(demo.seal(tt.cookie, v), 3600))
			}
		}
		req.Header.Set("Origin", "https://"+host)
		req.Header.Set("X-LG-Browser", "1")
		req.Header.Set("X-LG-Request", tt.id)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tt.want {
			t.Errorf("%s got %d want %d", tt.path, w.Code, tt.want)
		}
	}
	if checks.Load() != 1 {
		t.Error("unexpected number of reviewer calls")
	}
}

func TestRestartBinding(t *testing.T) {
	a := newSandbox("", "", "sink")
	b := newSandbox("", "", "sink")
	v := visit{Wallet: "wallet", Request: "request", Transfer: "transfer", Recipient: "sink"}
	signed := a.seal("first", v)
	if _, ok := b.openVisit("first", signed); ok {
		t.Fatal("accepted different deployment secret")
	}
	b.tourKey = a.tourKey
	got, ok := b.openVisit("first", signed)
	if !ok || got != v {
		t.Fatal("restart changed references")
	}
	if _, ok := b.openVisit("second", signed); ok {
		t.Fatal("accepted another principal")
	}
	if _, ok := b.openVisit("first", signed+"x"); ok {
		t.Fatal("accepted modification")
	}
}

func TestEdgeRejectsUntrustedHeaders(t *testing.T) {
	const host = "demo.onrender.com"
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("denied request reached upstream")
		w.WriteHeader(500)
	}))
	defer up.Close()
	backend, _ := url.Parse(up.URL)
	h := edge(host, backend, newSandbox(up.URL, "", ""))
	for _, tt := range []struct {
		name, header, value string
		want                int
	}{
		{"api key", "X-API-Key", "synthetic", 403},
		{"bearer", "Authorization", "Bearer synthetic", 403},
		{"foreign origin", "Origin", "https://other.invalid", 403},
		{"duplicate origin", "Origin", "https://demo.onrender.com", 403},
		{"duplicate browser header", "X-LG-Browser", "1", 403},
		{"upgrade", "Upgrade", "websocket", 403},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/v1/auth/login", nil)
			r.Host = host
			r.Header.Set("Origin", "https://"+host)
			r.Header.Set("X-LG-Browser", "1")
			r.Header.Add(tt.header, tt.value)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tt.want {
				t.Fatalf("status %d want %d", w.Code, tt.want)
			}
		})
	}
}
