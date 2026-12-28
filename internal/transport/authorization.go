package transport

import (
	"context"
	"database/sql"
	"github.com/SteveKO00/ledger-guard/internal/identity"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"net/http"
	"strings"
)

// requestCredential accepts exactly one explicit authentication mechanism.
// The internal namespace cannot be supplied via a legacy API key.
func (s *Server) requestCredential(ctx context.Context, r *http.Request) (actor, role, credential string, err error) {
	keys, headers := r.Header.Values("X-API-Key"), r.Header.Values("Authorization")
	if len(keys) == 1 && len(headers) == 0 {
		actor, role, err = s.Store.Authenticate(ctx, keys[0])
		return actor, role, ledger.Digest(keys[0]), err
	}
	if len(keys) != 0 || len(headers) != 1 || !strings.HasPrefix(headers[0], "Bearer ") {
		return "", "", "", sql.ErrNoRows
	}
	digest, e := identity.SessionDigest(strings.TrimPrefix(headers[0], "Bearer "))
	if e != nil {
		return "", "", "", sql.ErrNoRows
	}
	actor, role, err = s.Store.AuthenticateSession(ctx, digest)
	return actor, role, "session:" + digest, err
}
