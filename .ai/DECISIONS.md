Architecture 1. See docs/adr/001-ledger.md. Keep the monolith as default
until a matched service experiment supports a different choice.

## Review #16 · 2026-12-27

- Keep architecture 1, Go, PostgreSQL, the transactional outbox and SQS.
  No new store, queue or service is justified by the current load evidence.
- Prioritize strict configuration parsing and a database-enforced posting
  boundary. These are proposed corrections, with no change to runtime behavior.
- Revisit topology after matched measurements of end-to-end delivery,
  recovery and resources. Keep experiment code off dev. See the
  [review](../docs/architecture-review.md) and [current checkpoint](CHECKPOINT.md).
Use explicit demo defaults for absent fields only. Reject unknown strict syntax (#18).
Use a non-login posting owner and generate success evidence atomically (#20, ADR 004).
Measure recovery through the first new committed posting after replay.
Separate fixed delivery loops keep slow sends outside probe scheduling.
A reviewed receipt must map to the immutable source, never a supplied body.
Recheck the same credential digest after lock acquisition.
Keep Argo CD operations limited to the marker namespace.

#7 and #8 · Retain the modular monolith. Both local and hosted paired runs
favored in-process settlement. ADR 006 lists conditions for a new trial.
Use a scoped keyset cursor and mandatory read audit for history.
Use closed UTC intervals and record current drift separately.
Bind reviews to wallet, direction, request UUID and control version.

#37 proposed: standard-library PBKDF2-SHA256 and opaque random sessions,
PostgreSQL digest storage. No runtime integration yet. See ADR 009.

#37 implemented: PBKDF2, opaque digest sessions, credential-version binding,
fixed admission buckets and guarded Secure cookies. Restore revokes tokens
before startup. Shared deployment remains out of scope.

#39: immutable clearing instructions first; no posting authority until
balanced legs and independent review are enforced at the database boundary.

#41: observe committed postings via worker-only SQL, versioned deterministic
rules, immutable alerts. Review before any existing maker-checker freeze.

#41: cyclic durable cursor revisits late event-time sources; append distinct
score observations rather than rewriting alerts or earlier review decisions.

#41: link escalated alerts to existing owner-made freeze requests; risk
role has no wallet write permission. Admin approval remains separate.

#41: separate investigation role can change frozen only after distinct admin
approval of an escalated alert; no balance authority or automatic freeze.

#41: bind investigation maker to monotonic legacy admin authority epoch;
restoring old key/role/active state cannot revive pending request. Lock
client rows in UUID order; no registered admin session support in this lab.

#43: reuse immutable day checks, durable one-day cursor and bounded recent
revisit. Escalate discrepancies without modifying financial state.

#43: reconciliation listing returns immutable run/check joins, exact decimal
VND strings, and requires admin/auditor credential plus atomic read audit.

#43: test actual competing worker calls and persisted retry state across
snapshot restore; preserve all earlier immutable observations.

#45: extend embedded console, fixed database projections and existing
command APIs; do not create parallel mutation authority.

#45: external same-origin script replaces inline script CSP allowance;
clear in-memory access on authorization denial, retain backend checks.

#45: use real headless Chrome and distro Selenium in isolated CI fixture;
no mock API, no browser download manager, no bypass on missing dependencies.

#47: reuse existing secure cookie and origin checks, audited owner-only
projection and existing financial commands. No new frontend framework.

#47: preserve opaque retry IDs and payload fingerprints across reload;
fail closed on changed payload and require explicit acknowledgement to clear.

#47: nonqueued Web Locks serialize same-wallet operation and acknowledgement;
fail closed without browser support; hash wallet scope, retain unresolved IDs
until verified success or explicit acknowledgement after investigation.

#49: reuse existing hosted gates, add cross-command contention and atomic
failure/retry evidence rather than another infrastructure stack.

#49: paced mixed workload uses real clearing admission, independent
checkers, exact counts and balance assertions; report logical operations
separately from HTTP writes. No capacity claim from a short sample.

#51: close verified business scope, synchronize documentation via separate
PR to dev, preserve historical evidence and record remaining lab boundaries.
No release, no experimental merge, no tag replacement.

PR #54 exact head 399109f CI 53277665384 PASS: ledger 164992849161,
infrastructure 164992849166, render-overlay 164992848880. Docker build,
restart step and container smoke passed; scoped_funding=1 foreign_origin_denied=1
cross_session_denied=1 replay=1 balance=75000. Recovery SQL 0.409s ready
0.480s fresh write 1.160s drift=0. Pin runtime PG to digest observed in CI.
Added loopback TLS Chromium gate with ephemeral certificate SPKI trust and
unchanged browser Host/Origin. New execution pending. Hosted TLS, provider
quota/compatibility, overlay-specific vulnerability review and public
cutover remain blocked. No paid infrastructure, no main or #25 changes.

CI 53288065790 at 8aacd65: infrastructure 165025947107 passed,
render-overlay 165025947571 failed at first balance wait with IndexError
on empty text; container build and all HTTP smoke markers passed.
Ledger 165025947398 was still running at inspection. Fix wait predicate to
handle empty text without changing expected balance or timeout. Actual TLS
browser workflow remains unverified. Overlay scan and hosted gates pending.
No public deploy, no paid infrastructure, no main or experiment changes.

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
