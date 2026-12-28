package adapters

import (
	"context"
	"database/sql"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
)

func (s *Store) AuthenticateSession(ctx context.Context, digest string) (id, role string, err error) {
	err = s.DB.QueryRowContext(ctx, "SELECT * FROM identity_session($1)", digest).Scan(&id, &role)
	return
}

// LookupAuthorized checks the exact credential before returning owner-scoped data.
func (s *Store) LookupAuthorized(ctx context.Context, actor, credential, id string) (r ledger.Request, err error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return r, err
	}
	defer tx.Rollback()
	var allowed bool
	err = tx.QueryRowContext(ctx, "SELECT coalesce(credential_role($1,$2) IN ('operator','admin','auditor'),false)", actor, credential).Scan(&allowed)
	if err != nil {
		return r, err
	}
	if !allowed {
		return r, sql.ErrNoRows
	}
	err = tx.QueryRowContext(ctx, "SELECT t.source,t.destination,t.amount,t.currency FROM transfers t JOIN accounts a ON a.id=t.source WHERE t.id=$1 AND a.owner_id=$2", id, actor).Scan(&r.Source, &r.Destination, &r.Amount, &r.Currency)
	if err != nil {
		return r, err
	}
	err = tx.Commit()
	return
}
