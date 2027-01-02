package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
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
	h := edge(host, backend)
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
