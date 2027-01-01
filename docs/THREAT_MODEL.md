# Threat model · architecture 1

Protect balance integrity, final decisions, service credentials, audit history,
availability and reproducible builds. Synthetic data only. The client crosses
a loopback HTTP boundary into the Go API. The runtime role crosses into
PostgreSQL. A separate worker crosses a local TLS boundary into S3 and SQS.
CI consumes untrusted PR content on a disposable runner with read-only checkout.
The cluster owner, host and bootstrap process are trusted.

|STRIDE risk|Control|Evidence|Residual exposure|
|---|---|---|---|
|Spoofing a client|Random 256-bit key, digest, active client and source owner|TestAuthAndReversal, TestReplay20|Stolen active key on a shared host|
|Tampering with balances or events|Ordered locks, deferred leg checks, immutable rows, authenticated emulator traffic|TestBalanceRace, TestAuditRollback, TestAWSWorker|DB owner can alter schema, privileged producers can forge events|
|Repudiation of denials|Append-only audit and decision in transaction|TestDemo, TestAuditRollback|DB outage denies access without durable audit|
|Information disclosure|Allowlist, pseudonyms, generic errors, private ports, redacted scans|TestSchemaAndCanary, make security|Host operator sees fixture files and metadata|
|Denial of service|Body limit, deadlines, admission rate, retry cap and age signal|TestRateLimit, TestTimeoutBeforeCommit, TestStrict|Minute boundary burst, unauthenticated load, unbounded retention|
|Elevation of privilege|Separate database roles, non-root image, policy checks, read-only CI|TestAuditRollback, TestEndpoint, conftest fixtures|No tenant RLS, no hardware-backed identity or independent approvals|

## Practice mapping

|Reference|Exercise|Gap|
|---|---|---|
|OWASP API Security|Object authorization and resource bounds|No complete API review|
|PCI DSS|Least privilege, audit and change checks|No cardholder environment or assessment|
|ISO 27001|Risk and incident records|No audited management system|
|NIST CSF|Identify assets, protect, detect, respond and recover|Limited operational history|
|CIS|Runtime identity and mount checks|No node benchmark|
|SOC 2|Evidence linked to change records|No operating effectiveness audit|

These are study mappings. No certification or compliance claim. Keep JWT,
mTLS and multi-party approval behind explicit integration tests. Never expose
this lab on a public port or reuse the emulator credentials.

## Identity and sessions (#37)

|Risk|Control|Regression evidence|Residual exposure|
|---|---|---|---|
|Password guessing|PBKDF2-SHA256, random salts, dummy verification, shared admission and bounded KDF slots|TestIdentityHTTP|Global budget can deny legitimate users; registration conflict reveals availability; per-identity ingress limit pending|
|Stolen or stale session|Digest storage, absolute expiry, lifecycle revocation, exact credential recheck under identity lock|TestSessionFinancial, TestSessionRevocationWhileWaiting, TestLifecycleHTTP|Active stolen token usable until revocation or expiry; trusted host|
|CSRF and token disclosure|Secure HttpOnly SameSite Strict cookie, exact loopback origin and custom header on writes, no CORS opt-in|TestBrowserAuthentication|XSS and hostile local services remain threats; no shared deployment|
|Privilege escalation|Fixed operator registration, legacy admin state changes, maker version binding|TestSessionControls, TestIdentityLifecycle|Privileged provisioning and DB owner trusted|
|Audit failure|Atomic lifecycle evidence and outbox; generic errors|TestIdentityRoutines|Saturated pre-auth requests do not produce individual durable audit events|

Security review must verify recovery of identity state, session invalidation
and maker-version evidence. No production readiness or compliance claim.

Login name admission adds eight attempts/minute per fixed hash bucket before
KDF; TestIdentityNameBudget covers quota, isolation and direct reset denial.
Bucket collisions and boundary bursts remain residual risks.

## Integrated workflows (#49 review)

|Risk|Control|Verified baseline evidence|Residual exposure|
|---|---|---|---|
|Duplicate clearing/transfer|Database locks, idempotency, balanced legs, independent approval|Customer/admin browser, clearing tests, dev 53052841878|Cross-device new keys and sequential duplicates|
|Browser session abuse|Exact origin, custom header, secure cookies, revocation, external script CSP|customer_browser, admin_browser|Trusted loopback host, stale tabs, stolen active cookie|
|Retry metadata leakage|Opaque IDs, hashed scope and payload fingerprint, Web Locks|cross_tab_lock, hashed_retry_scope|Shared origin storage, guessing low-entropy metadata, deletion|
|Unauthorized dashboard reads|Owner/role scoped audited projections|Customer wallet and operations tests|Unbounded audit retention, aggregate query cost|
|False fraud alerts or missed late transactions|Explainable rules, manual review, immutable reconciliation|Risk/reconciliation regressions and restore|Full history scan costs, older late commits require manual review|
|Restored stale authority|Revoke restored sessions and inspect post-snapshot decisions|customer_restore, operations_restore, lost=1_freeze|Snapshot cannot restore later decisions; no PITR or multi-host failover|
|Supply-chain compromise|Pinned workflow actions, checksummed tools, SBOM, local attestation, vulnerability gates|make security on dev 53052841878|No externally trusted signature or complete reproducibility|

No claim of comprehensive penetration testing or independent review.
