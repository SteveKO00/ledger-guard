# 018 · Dedicated PostgreSQL for the portfolio

This supersedes the in-memory visit and storage portions of ADR 017. Keep
the API and monitoring listeners on loopback. The optional external DB is
a dedicated Neon Free database with synthetic data only. Local lab profiles
remain disposable. No auth relaxation, external worker or real payment.

## Bootstrap and failure handling

On the managed path, only the initializer receives the direct owner URL.
It rejects unexpected hosts, pooler addresses and unsafe options. It uses
verified TLS and SCRAM channel binding with psql. A transaction-scoped
advisory lock serializes initializers. Run migrations 001–011 once in one
transaction. Grant the initializer membership in newly created definer
roles so a non-superuser can transfer ownership. Temporary schema CREATE
rights are revoked before commit. The worker is NOLOGIN. Refuse a foreign
schema, incompatible migration bundle, wrong seed, unsafe API privileges
or balance drift. No destructive reinitialization. No fallback on failure.

The bootstrap uses separate HMAC labels on a random provider password
for the app password, review credential and visit signing key. Neon rejects precomputed
verifiers. Send the generated credential as COPY data on stdin over verified
TLS to a private, transaction-local temporary table. A fixed role statement
quotes the validated 64-hex value server-side and requests SCRAM storage.
The provider must be trusted with the credential during activation. Do not
enable nested SQL tracing. Discard the temporary table on commit. The database stores a reviewer digest.
The owner secret is removed before exec. Go accepts only lg_api over
verify-full TLS against a direct Neon host with a bounded pool. The edge
keeps the reviewer and signing keys and receives no DB URL. Processes
share one OS identity. Render operators and the build pipeline must be
trusted. Rotating the database owner password requires a coordinated
maintenance window and rekeying lg_api and the reviewer digest. An
uncoordinated change blocks startup and invalidates previous visit receipts.

Use an HttpOnly Secure SameSite=Strict host-only signed receipt for guided
request IDs, bound to the API session. The receipt alone grants no access.
The API checks expiry, revocation and ownership from PostgreSQL. The
one-hour session limit and 15-minute approval expiry still apply. Manual
users can sign back in. Guided accounts are intentionally unrecoverable
after logout. Synthetic evidence is retained, not silently pruned. The
shared request budget bounds identity creation. Monitor database usage and
suspend before exceeding the Free quota. A full DB or exhausted compute
budget can interrupt the demo. No keepalive or paid fallback.

## Verification and rollback

Run the isolated restart test and the hosted cutover in docs/PHASE_10.md.
Free persistence is not a durable backup strategy. Previous temporary
container data cannot be recovered after the container has been replaced.
Only new data written after cutover is covered. Roll back only to a verified
deployment with a compatible bootstrap and migrations. Preserve all DB
records and secrets. If none exists, suspend and fix forward.

CI 53277665384 passed isolated restart and temporary container smoke.
The new runtime image digest and local TLS browser gate require fresh CI.
Provider TLS, free quota and actual instance replacement remain separate.

Exact head 523f89c CI 53288657280 passed ledger 165027799142,
infrastructure 165027798844, render-overlay 165027799139. Actual Chrome
loopback TLS: render_https_browser=1 secure_context=1 scoped_funding=1
reload_replay=1 mobile=1 csp=1 logout=1 balance=75000. Local restart
pending/posted/replay/history/revoked passed, balances 75000/25000 drift=0.
Added fail-closed HIGH/CRITICAL Trivy scan of the exact built overlay image
using existing checksum-locked tools; no ignore-unfixed or bypass.
New CI pending. Shared rate budget, same OS identity, synthetic evidence
retention, provider credentials and real hosted TLS/replacement remain
risks. No deployment or new cloud resources. #54 stays draft.

CI 53290499598 at 216f16c: ledger 165033599283 and infrastructure
165033599010 passed; render-overlay 165033599299 failed strict Trivy scan.
Debian 12.15 runtime: 117 HIGH, 3 CRITICAL; inherited gosu built with
Go 1.24.6: 29 HIGH, 1 CRITICAL; app/api, app/edge and app/lg: zero findings.
Removed unused gosu from actual runtime filesystem (direct non-root entry),
moved Swagger build/download tools into build stage, eliminated explicit
runtime curl/yaml dependencies and applied available apt upgrades. Local
readiness now uses existing Python HTTP client with explicit loopback/200.
No CVE exclusions or weakened scanner. Debian unfixed findings may remain;
public promotion stays BLOCKED until full scan passes. New CI required.
No provider resources created; no main/dev or #25 changes.

### Neon activation recovery

Two hosted starts stopped at COMMIT (step 1535). The first schema transaction
now creates a NOLOGIN API role. A second serialized transaction installs the
SCRAM credential, enables login and clears the private activation marker together.
Retry only a pending activation. A previously disabled account stays disabled.
Older completed databases have no marker and cannot trigger activation.
On error, expose only step and SQLSTATE. Do not reset data or fall back to
local storage. Preserve the original database and repair forward if pending.
