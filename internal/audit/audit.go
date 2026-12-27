package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"time"
)

type requestKey struct{}

func WithRequest(ctx context.Context) context.Context {
	return context.WithValue(ctx, requestKey{}, ledger.ID())
}
func RequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestKey{}).(string); ok {
		return id
	}
	return ledger.ID()
}

type Event struct {
	Version  int       `json:"schema_version"`
	ID       string    `json:"event_id"`
	At       time.Time `json:"occurred_at"`
	Request  string    `json:"request_id"`
	Actor    string    `json:"actor_ref"`
	Action   string    `json:"action"`
	Outcome  string    `json:"outcome"`
	Reason   string    `json:"reason_code"`
	Policy   string    `json:"policy_version"`
	Transfer string    `json:"transfer_id,omitempty"`
}

func Record(ctx context.Context, tx *sql.Tx, actor, action, outcome, reason, transfer, policyID string) error {
	e := Event{1, ledger.ID(), time.Now().UTC(), RequestID(ctx), ledger.Digest(actor)[:24], action, outcome, reason, policyID, transfer}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO audit_events VALUES($1,$2,$3)", e.ID, e.At, string(b)); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO outbox(event_id,target,kind,payload) VALUES($1,'s3','AuditRecorded',$2)", e.ID, string(b))
	return err
}
