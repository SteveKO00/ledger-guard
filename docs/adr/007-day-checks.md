# ADR 007 · Closed-day evidence (#33)

Run `go run ./cmd/lg close-day` against a configured local fixture as the
worker to check yesterday UTC. For a disposable smoke test run
`scripts/pg.sh go run ./cmd/lg close-day`. No scheduler is installed.
Use `SELECT * FROM check_day(DATE '2001-01-02')` as lg_worker to revisit
a prior day. A failed check commits its evidence and the built CLI exits
2. Stop new writes on drift, preserve evidence, investigate affected
accounts, reconcile late commits and rerun. Never overwrite an observation.

Migration 004 checks transfers by created_at in a half-open UTC interval.
It counts reversals as independent postings and excludes fixture funding
from daily turnover. Per-batch direction and amount are checked separately.
Current drift includes opening funding and every committed posting as of
the observation. It is not a reconstruction of historical balances.
Transactions can commit late, so repeat after writers settle. Live drift
scans full history. Measure this before scaling or increasing frequency.

Only the worker can invoke the routine among runtime roles. The non-login
owner has no mutation grants on the ledger. Reports store the database
principal and aggregates, never raw requests. This assumes the trusted
single-user lab. The periodic S3 drift probe remains independent.
Provision lg_reconciler NOLOGIN before restoring a v4 dump on a new host.
To roll back, stop calling close-day and restore the previous CLI while
retaining the evidence table. Do not drop evidence or relax grants.
