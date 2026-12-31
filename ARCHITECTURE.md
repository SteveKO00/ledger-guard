# Architecture 1 · synthetic VND wallets

A Go API owns a PostgreSQL ledger. Separate adapters translate HTTP and SQL.
The database holds the only authoritative state. All amounts are signed
64-bit integers. The opening equity leg uses a null wallet. A deferred
constraint checks leg direction, amount and balance at commit. Correction
adds an inverse pair linked to one original. Only the source owner can read
a transfer. Reversing requires control of both accounts in this lab.

1. Authenticate the client by server-side digest. Reject invalid schema,
   duplicate fields, unknown names, non-integers and malformed keys.
2. Lock the client/operation/key digest and both wallets in UUID order.
   Recheck current ownership and client access before replay. Compare the
   canonical payload fingerprint. Retain final results indefinitely.
3. Apply a per-client fixed UTC minute budget to new authorized operations.
   Replays bypass it. Admission checks precede business rules. Missing policy
   fails closed. Frozen, limit, funds and overflow denials are durable.
4. Commit balances, entries, result, audit and per-target outbox together.
   Errors roll back. A lost response requires the same key. If PostgreSQL is
   down, a database audit cannot be guaranteed. Count failures separately.
5. Delivery runs outside the transaction. Never feed an audit back into the
   write path. Keep monitoring endpoints off the client listener.

The demo runs on loopback with per-run credentials and a disposable private
cluster. This is a single-node exercise with no production availability claim.

## Startup policy (#18)

Before binding either listener require LG_POLICY_VERSION=lab-v1 and
LG_LIMIT (VND), LG_RPM (requests/minute) as unsigned decimal strings in
1..9223372036854775807. LG_STRICT accepts only 0 (default when absent)
or 1. Empty values are errors. Only --lab-defaults (make serve/aws)
fills missing fields from policy.Default. Audit policy_version includes a
digest of the effective numeric settings and strict mode. On rollback
stop the process and verify all four settings before using a prior binary.

## Admission and identity (#27)

Only new authorized writes (transfers or reversals, including business
denials and strict failures) increment the per-client fixed minute counter.
Over-budget attempts also increment it. Reads, pre-auth rejects, conflicts
and replays bypass it. A boundary can admit two windows in quick succession.
Keep loopback isolation. Require a separate ingress limiter before sharing.
Recheck the submitted credential digest after locking wallets and before
reading replay state. Changes committed after this check can still race
an in-flight command. Rotate with writers stopped for a hard cutoff.

The server supplies X-Request-ID. A new decision uses that UUID for audit
and its compact form for the trace. A replay has a fresh attempt ID but
does not rewrite the initial decision. Role secrets live under separate
private subdirectories. The single OS user can still access all of them.
On rollback stop writers, restore the matching credential layout and
binary, rotate credentials and repeat authorization tests before restart.

## Owner history (#31)

GET /v1/transfers returns items and an optional next_cursor. Supply it as
?cursor=<uuid> to continue after the last row. Order by creation time then
UUID descending, 20 rows per page. Each request has its own consistent
snapshot. Unknown or foreign cursors return an empty array. Reversals are
separate postings. Operator and admin only see transfers whose source they
currently own. A successful read writes an audit and S3 outbox event before
returning data. Reads remain outside the POST budget. Benchmark the query
and size the audit backlog before shared deployment. Revert the route and
retain evidence for rollback.

Wallet state changes require a second identity. See [ADR 008](docs/adr/008-wallet-controls.md).

## Identity authorization (#37, WIP)

Transfer and reversal handlers accept one explicit API key or Bearer token.
Session digest is namespaced internally and checked after wallet locks.
Identity lifecycle shares the session principal advisory lock. History and
detail check the same credential before returning scoped data. Legacy keys
remain supported for legacy clients. Wallet controls and summary use exact credential rechecks; this is not a shared or production deployment.

Wallet control requests bind the maker credential version in addition to
wallet control version. A lock/unlock or password change invalidates an
unreviewed request. A fresh request is allowed. Admin summary rechecks
exact credential in the read transaction; no role elevation on registration.

Browser mode uses an HttpOnly SameSite Strict cookie with an exact
loopback origin and custom header for writes. Secure is always set; HTTP cookie use requires browser support for the
localhost exception. The HTTP server is a local lab only. No CORS or proxy trust is added.

## Integrated business workflows (#39–#47)

Simulated clearing and investigation controls retain independent approval,
append-only decisions and transactional audit. Risk rules and reconciliation
run in bounded worker lanes; external delivery stays outside posting.
Admin and customer projections recheck credentials and audit reads; browser
pages use external same-origin scripts. Customer retry references survive
reload in local storage and nonqueued Web Locks reject same-origin overlap.
Storage deletion and cross-device operations remain outside this guarantee.
See ADRs 010–014 and the final validation matrix.
