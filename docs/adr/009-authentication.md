# ADR 009 · Proposed · Identity and revocable sessions (#37)

Keep PostgreSQL and the Go modular monolith. Use the standard library
PBKDF2-HMAC-SHA256 with 600,000 iterations, independent 128-bit salts and
256-bit derived keys. Version the encoding and reject unrecognized
parameters. This avoids a new dependency. Argon2id is an alternative with
better memory-hardness; benchmark both on the lab host before changing the
format. Do not implement a custom KDF. Measure password verification cost
and bound concurrent work before exposing any login endpoint.

Use 256-bit random opaque tokens, persist only their SHA-256 digests, and
enforce absolute expiration and revocation in PostgreSQL. Never store or
log raw tokens. Do not use JWTs or a separate session store for this lab.

The existing client UUID remains the authorization principal. Registration
must assign only the customer/operator role server-side, create a zero-balance
wallet without a posting, and never grant admin or auditor. Preserve legacy
API keys and do not convert a session into a legacy key. Recheck the exact
credential and current role after wallet locks, before replay or posting.
Use the same check for history, detail, summary and wallet controls.
Lock, disable and password rotation revoke existing sessions atomically;
unlock must not revive them. Define and test lock order and in-flight cutoff.

Browser transport requires same-origin requests, HttpOnly cookies, CSRF
protection and Secure cookies under HTTPS. A loopback HTTP fixture is not
a shared deployment. Limit authentication before expensive hashing, use a
dummy hash for nonexistent users, return generic denials, and audit sanitized
outcomes without usernames, passwords or tokens.

Rollback: stop new identity traffic, revoke sessions, retain identity and
audit evidence, and preserve the previous API-key path. Never alter balances
or erase ledger history. Migration and runtime integration remain pending.

## HTTP slice (WIP)

POST /v1/auth/register and /login accept exact JSON username and password;
/logout accepts an Authorization: Bearer token and an empty body. Return
no-store responses. Bearer tokens are for the loopback API test only; no
cookie or financial-route session integration yet. A shared PostgreSQL
minute window allows 30 combined registration/login attempts and a separate
120 logout attempts. Four nonblocking process slots per bucket bound KDF
and DB concurrency. Saturated admission returns 429 without a per-request
audit write to avoid amplification. This global lab limit can deny service
to legitimate users and admits boundary bursts. Add separate ingress and
per-identity controls before shared use. Duplicate registration returns a
conflict, so registration can reveal username availability. No claim of
complete enumeration resistance. Benchmark and lifecycle work remain open.

## Lifecycle persistence (WIP)

Identity issuance, logout, password rotation and administrative state changes
serialize on a target identity advisory transaction lock. Lock/unlock/disable
advance credential_version and revoke sessions. Disabled is terminal in this
lab; only active legacy admins may change operator identities, never their
own identity or a privileged target. State-change audit records the admin and
a separate target event with the same server request ID. Rotation requires
an active exact session and its observed version; the trusted API must first
verify the old password and hash the new password outside the transaction.
HTTP lifecycle routes and financial-route credential checks remain pending.

HTTP lifecycle: POST /v1/auth/password requires bearer token and exact
old_password/new_password JSON; success revokes all sessions. POST
/v1/admin/identities/{client}/{command} requires legacy admin key and empty
body. Registration returns client_id and account_id. Admin has a separate
60/minute admission budget and four process slots. Password change shares
the credential budget. No browser session or financial authorization yet.

Financial route slice (WIP): explicit mutually exclusive Bearer or API key.
Session credential_role takes the identity lock after wallet locks, checks
exact token, expiry, version and active role, and holds it to transaction
end. Legacy checks preserve existing raw-digest callers but reject identity
clients. History uses read committed with one scoped page query; detail
checks the exact credential in a transaction. Wallet controls, summary,
concurrent revocation tests and browser transport remain pending.

Wallet controls and summary accept explicit session or legacy credentials.
Wallet requests retain the maker credential version (zero for legacy).
Review checks the current maker version under its identity lock; pending
requests from previous versions do not block fresh requests. Completed
reviews remain immutable. Identity lifecycle does not take wallet locks.
Privileged session provisioning remains a trusted fixture, not a public API.

Concurrency regression (pending CI): hold a wallet lock on a known backend,
observe the blocked API query with pg_blocking_pids, then commit logout or
rotation, or observe actual session expiry before releasing the wallet.
Assert denial before posting or replay, unchanged balances and idempotency,
and paired denial audit/outbox. No timing-based assumption about reaching
wallet lock; expiry uses a short synthetic session lifetime.

Browser mode: send X-LG-Browser: 1 and exact Origin for login and cookie
writes. Only localhost:8080 or 127.0.0.1:8080 are allowed. HttpOnly,
SameSite Strict, host-only cookie, Secure unconditionally. HTTP is loopback
lab only; use localhost with a browser supporting the Secure-cookie
localhost exception or direct TLS. Do not relax Secure for other browsers. No forwarded header trust, no CORS opt-in. Cookie login returns
no raw token in JSON. Logout and rotation clear cookie. Existing cookie
must be removed before a new login; expired cookie can be cleared locally
via browser site data (future UI should expose a safe reset workflow).

Contract and threat model updated after Secure-cookie CI passed. Recovery,
per-identity admission, browser reset and final review remain open.

Login admission now applies eight attempts/minute per fixed name-hash bucket
(4096 preallocated buckets) before lookup or KDF, in addition to global
admission. Known and unknown names share identical rules. Collisions can
throttle unrelated names; fixed windows permit boundary bursts and targeted
availability loss. No account existence lookup in the limiter. Registration
and rotation retain global admission. Separate ingress controls remain a
shared-deployment prerequisite.

Browser reset uses POST /v1/auth/reset, exact Origin and browser marker,
empty body and no explicit credential headers. A canonical cookie is
revoked via the existing audited logout routine before clearing; stale or
missing cookies may be cleared idempotently. Database errors fail closed.
Restore drill compares identities, sessions, clients and approval records,
then revokes restored sessions offline before API startup. Snapshot restore
can also roll back password changes and administrative state; operators must
reconcile those changes against trusted post-snapshot evidence before any
shared use. Lab drill does not establish production recovery guarantees.

Hosted recovery evidence at 35d3256, run 52266052726: SQL 0.306s,
ready 0.381s, first fresh write 0.621s, snapshot age 0.064s, one restored
session revoked and zero drift. Single disposable fixture, not an SLO.
Contract review repaired malformed YAML and added a focused CI check.

Acceptance review: hosted contract coverage, demo/test, security and
recovery gates passed at 9374e86 (52267549997). Local browser automation
and full semantic OpenAPI validation are not verified. Retain loopback
restriction and documented residual risks. Final merge verification pending.
