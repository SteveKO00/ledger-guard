package transport

import (
	"github.com/SteveKO00/ledger-guard/internal/identity"
	"net/http"
	"strings"
)

const browserCookie = "lg_session"

// Browser sessions are restricted to the fixed loopback lab origin.
// Never trust forwarded headers to decide whether a request is secure.
func browserOrigin(r *http.Request) bool {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if r.Host != "127.0.0.1:8080" && r.Host != "localhost:8080" {
		return false
	}
	origins := r.Header.Values("Origin")
	return len(origins) == 1 && origins[0] == scheme+"://"+r.Host &&
		len(r.Header.Values("X-LG-Browser")) == 1 && r.Header.Get("X-LG-Browser") == "1"
}

func browserCookies(r *http.Request) []*http.Cookie {
	return r.CookiesNamed(browserCookie)
}

func writeBrowserCookie(w http.ResponseWriter, r *http.Request, token string) {
	age := 3600
	if token == "" {
		age = -1
	}
	http.SetCookie(w, &http.Cookie{Name: browserCookie, Value: token, Path: "/", HttpOnly: true,
		Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode, MaxAge: age})
}

// Session extraction is shared by logout, rotation and financial routes.
// Cookie authentication requires an exact origin and custom header on writes.
func sessionCredential(r *http.Request) (digest string, cookie bool, ok bool) {
	headers, cookies := r.Header.Values("Authorization"), browserCookies(r)
	if len(r.Header.Values("X-API-Key")) != 0 {
		return "", false, false
	}
	var token string
	switch {
	case len(headers) == 1 && len(cookies) == 0 && strings.HasPrefix(headers[0], "Bearer "):
		token = strings.TrimPrefix(headers[0], "Bearer ")
	case len(headers) == 0 && len(cookies) == 1:
		if r.Host != "127.0.0.1:8080" && r.Host != "localhost:8080" {
			return "", false, false
		}
		if r.Method != http.MethodGet && !browserOrigin(r) {
			return "", false, false
		}
		token, cookie = cookies[0].Value, true
	default:
		return "", false, false
	}
	digest, err := identity.SessionDigest(token)
	return digest, cookie, err == nil
}
