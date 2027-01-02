// Public portfolio edge for an isolated Render HTTPS service.
package main

import (
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

var domain = regexp.MustCompile(`^[a-z0-9-]+\.onrender\.com$`)
var clearing = regexp.MustCompile(`^/v1/clearing/[a-f0-9-]{36}/[a-f0-9-]{36}/request$`)

func allowed(method, path string) bool {
	switch method {
	case "GET":
		return path == "/demo/session" || path == "/admin" || path == "/demo/health" || path == "/wallet/app.js" || path == "/v1/wallets" || path == "/v1/transfers"
	case "POST":
		switch path {
		case "/demo/start", "/demo/approve", "/demo/reject", "/v1/auth/register", "/v1/auth/login", "/v1/auth/reset", "/v1/auth/password", "/v1/auth/logout", "/v1/transfers":
			return true
		}
		return clearing.MatchString(path)
	}
	return false
}

func edge(host string, backend *url.URL, demo *sandbox) http.Handler {
	// Rebuild only the headers used by the wallet after external validation.
	proxy := &httputil.ReverseProxy{Rewrite: func(p *httputil.ProxyRequest) {
		p.SetURL(backend)
		p.Out.Host = backend.Host
		p.Out.Header = make(http.Header)
		for _, name := range []string{"Content-Type", "Idempotency-Key", "X-LG-Browser"} {
			for _, v := range p.In.Header.Values(name) {
				p.Out.Header.Add(name, v)
			}
		}
		for _, c := range p.In.CookiesNamed("lg_session") {
			p.Out.AddCookie(c)
		}
		if p.In.Method == "POST" {
			p.Out.Header.Set("Origin", backend.Scheme+"://"+backend.Host)
		}
	}, ModifyResponse: func(r *http.Response) error {
		if r.StatusCode == 200 {
			switch r.Request.URL.Path {
			case "/v1/auth/logout", "/v1/auth/reset", "/v1/auth/password":
				r.Header.Add("Set-Cookie", tourCookie("", -1).String())
			}
		}
		return nil
	}, ErrorLog: log.New(io.Discard, "", 0)}
	// Global bounded admission prevents unbounded work or per-IP state.
	slots := make(chan struct{}, 12)
	budget := make(chan struct{}, 12)
	for range cap(budget) {
		budget <- struct{}{}
	}
	tick := time.NewTicker(250 * time.Millisecond)
	go func() {
		for range tick.C {
			select {
			case budget <- struct{}{}:
			default:
			}
		}
	}()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		if r.Host != host || r.URL.RawPath != "" || r.URL.IsAbs() || len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("X-API-Key")) != 0 || r.Header.Get("Upgrade") != "" {
			w.WriteHeader(403)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method == "GET" && servePage(w, r) {
			return
		}
		if !allowed(r.Method, r.URL.Path) {
			w.WriteHeader(404)
			return
		}
		if r.Method == "POST" {
			if len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != "https://"+host || len(r.Header.Values("X-LG-Browser")) != 1 || r.Header.Get("X-LG-Browser") != "1" {
				w.WriteHeader(403)
				return
			}
		}
		if r.ContentLength > 4096 || r.ContentLength < 0 {
			w.WriteHeader(413)
			return
		}
		select {
		case <-budget:
		default:
			w.WriteHeader(429)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			w.WriteHeader(429)
			return
		}
		if r.URL.Path == "/admin" || strings.HasPrefix(r.URL.Path, "/demo/") {
			demo.handle(w, r)
			return
		}
		proxy.ServeHTTP(w, r)
	})
}

func main() {
	host := os.Getenv("RENDER_EXTERNAL_HOSTNAME")
	if !domain.MatchString(host) {
		log.Fatal("Render hostname required")
	}
	backend, _ := url.Parse("http://127.0.0.1:8080")
	key, err := io.ReadAll(io.LimitReader(os.Stdin, 129))
	recipient := os.Getenv("DEMO_RECIPIENT")
	if err != nil || !regexp.MustCompile("^[0-9a-f]{128}$").Match(key) || !ledger.ValidID(recipient) {
		log.Fatal("invalid lab fixture")
	}
	demo := newSandbox(backend.String(), string(key[:64]), recipient)
	demo.tourKey = key[64:]
	demo.managed = os.Getenv("LG_STORAGE") == "neon"
	s := http.Server{Addr: "0.0.0.0:" + os.Getenv("PORT"), Handler: edge(host, backend, demo), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 6 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 20 * time.Second, MaxHeaderBytes: 16384}
	log.Fatal(s.ListenAndServe())
}
