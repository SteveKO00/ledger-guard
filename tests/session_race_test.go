package tests

import (
	"context"
	"github.com/SteveKO00/ledger-guard/internal/adapters"
	"github.com/SteveKO00/ledger-guard/internal/audit"
	"github.com/SteveKO00/ledger-guard/internal/identity"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"testing"
	"time"
)

func TestSessionRevocationWhileWaiting(t *testing.T) {
	for _, mode := range []string{"logout-new", "logout-replay", "expiry-replay", "rotation-reversal"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			hash, err := identity.HashPassword("synthetic race passphrase")
			check(t, err)
			f.exec(t, "INSERT INTO identities(client_id,username,password_hash) VALUES($1,$2,$3)", f.actor, "race_"+f.actor[:8], hash)
			_, digest, err := identity.NewSession()
			check(t, err)
			var allowed bool
			check(t, f.api.Store.DB.QueryRow("SELECT identity_issue($1,1,$2,$3)", f.actor, digest, ledger.ID()).Scan(&allowed))
			if !allowed {
				t.Fatal("session issue denied")
			}
			credential := "session:" + digest
			req, err := ledger.Parse([]byte(f.body(10)))
			check(t, err)
			key, original := ledger.ID(), ""
			expectedBalance, expectedPostings := int64(1000000), int64(0)
			if mode != "logout-new" {
				first, err := f.api.Store.Apply(audit.WithRequest(context.Background()), f.actor, credential, key, req, "")
				check(t, err)
				if first.Status != 201 || first.Replay {
					t.Fatal("initial posting failed")
				}
				expectedBalance, expectedPostings = 999990, 1
				if mode == "rotation-reversal" {
					original, key = first.Result.ID, ledger.ID()
				}
			}

			// Lock the wallet on a known backend and observe an actual blocked
			// API query, rather than guessing that a sleep reached the race.
			tx, err := f.db.Begin()
			check(t, err)
			defer tx.Rollback()
			var blocker int
			check(t, tx.QueryRow("SELECT pg_backend_pid()").Scan(&blocker))
			_, err = tx.Exec("SELECT id FROM accounts WHERE id=$1 FOR UPDATE", f.a)
			check(t, err)
			if mode == "expiry-replay" {
				f.exec(t, "UPDATE sessions SET expires_at=clock_timestamp()+interval '2 seconds' WHERE token_digest=$1", digest)
			}
			f.expect(t, 1, "SELECT count(*) FROM identity_session($1)", digest)

			type outcome struct {
				reply adapters.Reply
				err   error
			}
			ctx, cancel := context.WithTimeout(audit.WithRequest(context.Background()), 10*time.Second)
			defer cancel()
			done := make(chan outcome, 1)
			go func() {
				rep, err := f.api.Store.Apply(ctx, f.actor, credential, key, req, original)
				done <- outcome{rep, err}
			}()
			deadline := time.Now().Add(3 * time.Second)
			for {
				var waiting bool
				check(t, f.db.QueryRow("SELECT EXISTS(SELECT FROM pg_stat_activity WHERE usename='lg_api' AND wait_event_type='Lock' AND query LIKE '%lock_wallets%' AND $1=ANY(pg_blocking_pids(pid)))", blocker).Scan(&waiting))
				if waiting {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("wallet wait not observed")
				}
				time.Sleep(10 * time.Millisecond)
			}
			switch mode {
			case "expiry-replay":
				deadline = time.Now().Add(4 * time.Second)
				for {
					var expired bool
					check(t, f.db.QueryRow("SELECT expires_at<=clock_timestamp() FROM sessions WHERE token_digest=$1", digest).Scan(&expired))
					if expired {
						break
					}
					if time.Now().After(deadline) {
						t.Fatal("session expiry not observed")
					}
					time.Sleep(20 * time.Millisecond)
				}
			case "rotation-reversal":
				changed, err := identity.HashPassword("synthetic changed race passphrase")
				check(t, err)
				check(t, f.api.Store.DB.QueryRow("SELECT identity_rotate($1,1,$2,$3)", digest, changed, ledger.ID()).Scan(&allowed))
				if !allowed {
					t.Fatal("rotation denied")
				}
			default:
				check(t, f.api.Store.DB.QueryRow("SELECT identity_logout($1,$2)", digest, ledger.ID()).Scan(&allowed))
				if !allowed {
					t.Fatal("logout denied")
				}
			}
			check(t, tx.Commit())
			got := <-done
			check(t, got.err)
			if got.reply.Status != 403 || got.reply.Result.Code != "FORBIDDEN" || got.reply.Replay || got.reply.Result.ID != "" {
				t.Fatal("invalid credential reached posting or replay")
			}
			f.expect(t, expectedBalance, "SELECT balance FROM accounts WHERE id=$1", f.a)
			f.expect(t, expectedPostings, "SELECT count(*) FROM transfers WHERE source IN ($1,$2)", f.a, f.b)
			f.expect(t, expectedPostings, "SELECT count(*) FROM idempotency WHERE client_id=$1", f.actor)
			f.expect(t, 1, "SELECT count(*) FROM audit_events a JOIN outbox o USING(event_id) WHERE o.target='s3' AND a.payload->>'request_id'=$1 AND a.payload->>'reason_code'='FORBIDDEN'", audit.RequestID(ctx))
			f.expect(t, 0, "SELECT count(*) FROM drift")
		})
	}
}
