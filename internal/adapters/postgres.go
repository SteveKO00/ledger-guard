package adapters

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/SteveKO00/ledger-guard/internal/audit"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"github.com/SteveKO00/ledger-guard/internal/policy"
	"github.com/lib/pq"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

type Store struct {
	DB            *sql.DB
	Policy        policy.Config
	AuditFailures atomic.Int64
}
type Reply struct {
	Status int
	Result ledger.Result
	Replay bool
}

func Open(user string) (*sql.DB, error) {
	dir := os.Getenv("LG_SOCKET")
	if len(dir) == 0 || dir[0] != '/' {
		return nil, errors.New("missing local socket")
	}
	if user != "lg_owner" && user != "lg_worker" && user != "lg_api" {
		return nil, errors.New("invalid role")
	}
	root, err := os.OpenRoot(dir + "/" + user)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	pwd, err := root.ReadFile("password")
	if err != nil {
		return nil, err
	}
	if os.Getenv("LG_STORAGE") == "neon" {
		host, name := os.Getenv("LG_DB_HOST"), os.Getenv("LG_DB_NAME")
		if user != "lg_api" || !regexp.MustCompile(`^ep-[a-z0-9-]+([.][a-z0-9-]+)+[.]neon[.]tech$`).MatchString(host) ||
			strings.HasSuffix(strings.Split(host, ".")[0], "-pooler") ||
			!regexp.MustCompile(`^[a-zA-Z0-9_]+$`).MatchString(name) ||
			!regexp.MustCompile(`^[0-9a-f]{64}$`).Match(pwd) {
			return nil, errors.New("invalid managed connection")
		}
		db, err := sql.Open("postgres", fmt.Sprintf("host=%s port=5432 dbname=%s user=lg_api password=%s sslmode=verify-full connect_timeout=5", host, name, pwd))
		if err == nil {
			db.SetMaxOpenConns(8)
			db.SetMaxIdleConns(2)
			db.SetConnMaxIdleTime(2 * time.Minute)
		}
		return db, err
	}
	port, err := strconv.ParseUint(os.Getenv("PGPORT"), 10, 16)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("postgres", fmt.Sprintf("host=127.0.0.1 port=%d dbname=ledger user=%s password=%s sslmode=disable connect_timeout=3", port, user, strings.TrimSpace(string(pwd))))
	if err == nil {
		db.SetMaxOpenConns(25)
	}
	return db, err
}
func (s *Store) Authenticate(ctx context.Context, key string) (id, role string, err error) {
	err = s.DB.QueryRowContext(ctx, "SELECT id,role FROM clients WHERE key_digest=$1 AND active", ledger.Digest(key)).Scan(&id, &role)
	return
}
func (s *Store) record(ctx context.Context, tx *sql.Tx, actor, action, outcome, reason, id string) error {
	err := audit.Record(ctx, tx, actor, action, outcome, reason, id, s.Policy.AuditID())
	if err != nil {
		s.AuditFailures.Add(1)
	}
	return err
}
func (s *Store) Reject(ctx context.Context, actor, action, reason string) error {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		s.AuditFailures.Add(1)
		return e
	}
	defer tx.Rollback()
	if e = s.record(ctx, tx, actor, action, "DENIED", reason, ""); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *Store) Lookup(ctx context.Context, actor, id string) (r ledger.Request, err error) {
	err = s.DB.QueryRowContext(ctx, "SELECT source,destination,amount,currency FROM transfers t JOIN accounts a ON t.source=a.id JOIN clients c ON c.id=a.owner_id WHERE t.id=$1 AND a.owner_id=$2 AND c.active", id, actor).Scan(&r.Source, &r.Destination, &r.Amount, &r.Currency)
	return
}
func (s *Store) Apply(ctx context.Context, actor, credentialDigest, key string, r ledger.Request, original string) (Reply, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Reply{}, err
	}
	defer tx.Rollback()
	op := "transfer"
	if original != "" {
		op = "reverse"
	}
	deny := func(status int, code string) (Reply, error) {
		if e := s.record(ctx, tx, actor, op, "DENIED", code, ""); e != nil {
			return Reply{}, e
		}
		return Reply{Status: status, Result: ledger.Result{Code: code}}, tx.Commit()
	}
	if original != "" {
		err = tx.QueryRowContext(ctx, "SELECT destination,source,amount,currency FROM transfers WHERE id=$1 AND reversal_of IS NULL", original).Scan(&r.Source, &r.Destination, &r.Amount, &r.Currency)
		if errors.Is(err, sql.ErrNoRows) {
			return deny(403, "FORBIDDEN")
		}
		if err != nil {
			return Reply{}, err
		}
	}
	payload, _ := json.Marshal(r)
	fingerprint := ledger.Digest(original + string(payload))
	digest := ledger.Digest(key)
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", actor+op+digest); err != nil {
		return Reply{}, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT id,owner_id,balance,frozen FROM lock_wallets($1,$2)", r.Source, r.Destination)
	if err != nil {
		return Reply{}, err
	}
	defer rows.Close()
	balances := map[string]int64{}
	frozen := false
	allowed := true
	for rows.Next() {
		var id, owner string
		var bal int64
		var f bool
		if err = rows.Scan(&id, &owner, &bal, &f); err != nil {
			return Reply{}, err
		}
		balances[id] = bal
		frozen = frozen || f
		if (id == r.Source || original != "") && owner != actor {
			allowed = false
		}
	}
	if err = rows.Err(); err != nil {
		return Reply{}, err
	}
	var active bool
	if err = tx.QueryRowContext(ctx, "SELECT coalesce(credential_role($1,$2) IN ('operator','admin'),false)", actor, credentialDigest).Scan(&active); err != nil {
		return Reply{}, err
	}
	if !active || len(balances) != 2 || !allowed {
		return deny(403, "FORBIDDEN")
	}
	var old string
	var data []byte
	var rep Reply
	err = tx.QueryRowContext(ctx, "SELECT fingerprint,status,result FROM idempotency WHERE client_id=$1 AND operation=$2 AND key_digest=$3", actor, op, digest).Scan(&old, &rep.Status, &data)
	if err == nil {
		if old != fingerprint {
			return deny(409, "IDEMPOTENCY_CONFLICT")
		}
		if err = json.Unmarshal(data, &rep.Result); err != nil {
			return Reply{}, err
		}
		rep.Replay = true
		return rep, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Reply{}, err
	}
	if !s.Policy.Valid() {
		return deny(503, "POLICY_INVALID")
	}
	var n int64
	err = tx.QueryRowContext(ctx, `INSERT INTO rate_windows VALUES($1,date_trunc('minute',clock_timestamp()),1)
 ON CONFLICT(client_id) DO UPDATE SET requests=CASE WHEN rate_windows.window_start=excluded.window_start THEN rate_windows.requests+1 ELSE 1 END,
 window_start=excluded.window_start RETURNING requests`, actor).Scan(&n)
	if err != nil {
		return Reply{}, err
	}
	if n > s.Policy.RPM {
		return deny(429, "RATE_LIMITED")
	}
	if s.Policy.Strict {
		var ok bool
		if err = tx.QueryRowContext(ctx, "SELECT count(*)=2 FROM health WHERE ok AND checked_at>clock_timestamp()-interval '10 seconds'").Scan(&ok); err != nil {
			return Reply{}, err
		}
		if !ok {
			return deny(503, "DESTINATION_UNAVAILABLE")
		}
	}
	code := s.Policy.Decide(r.Amount, balances[r.Source], balances[r.Destination], frozen)
	if original != "" {
		var reversed bool
		if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM transfers WHERE reversal_of=$1)", original).Scan(&reversed); err != nil {
			return Reply{}, err
		}
		if reversed {
			code = "ALREADY_REVERSED"
		}
	}
	rep.Status = 403
	rep.Result.Code = code

	if code == "POSTED" {
		rep.Status = 201
		id := ledger.ID()
		rep.Result.ID = id
		if _, err = tx.ExecContext(ctx, "SELECT post_transfer($1,$2,$3,$4,NULLIF($5,'')::uuid,$6,$7,$8,$9,$10)", id, r.Source, r.Destination, r.Amount, original, actor, digest, fingerprint, s.Policy.AuditID(), audit.RequestID(ctx)); err != nil {
			var cause *pq.Error
			if errors.As(err, &cause) && cause.Code == "LG001" {
				s.AuditFailures.Add(1)
			}
			return Reply{}, err
		}
		return rep, tx.Commit()
	}
	if err = s.record(ctx, tx, actor, op, "DENIED", code, rep.Result.ID); err != nil {
		return Reply{}, err
	}
	data, _ = json.Marshal(rep.Result)
	if _, err = tx.ExecContext(ctx, "INSERT INTO idempotency VALUES($1,$2,$3,$4,$5,$6)", actor, op, digest, fingerprint, rep.Status, string(data)); err != nil {
		return Reply{}, err
	}
	return rep, tx.Commit()
}
