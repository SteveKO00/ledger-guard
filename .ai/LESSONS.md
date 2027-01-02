Some restricted workspaces lack Unix socket support. Bind PostgreSQL only
to loopback with a random port and per-run SCRAM credentials. Go must be
the compiler. Check go version before starting.
SQS missing queues may return HTTP 400. Classify known transient errors before applying permanent failure rules. Test the backlog after service restoration.
Use os.OpenRoot for lab credentials and allowlist role filenames. Verify
both taint analysis and actual emulator behavior after filesystem changes.

## Review #16

- Test the entry point with the actual environment. Handler tests can miss
  a conversion error and startup wrappers can replace the test value.
- Test the runtime role independently of the normal API. Force deferred
  checks in a disposable transaction, then roll back and verify zero drift.
- Distinguish Go allocations from peak RSS, SQL restore from service
  recovery and API latency from the time to drain both outbox targets.
- A green CI run on a PR head says nothing about a later merge commit.
  Verify the push run separately and preserve unpublished work at handoff.
Reserve both ports in the startup regression to distinguish policy failure from bind failure (#18).
Test denials using SQLSTATE 42501 to distinguish revoked privileges from malformed SQL.
Do not infer host failover or PITR from a same-cluster database switch.
Measure final drain in addition to admission throughput.
Queue age can rise even with few pending rows when a lease survives a pause.
Correlate via a generated attempt ID, never a client-controlled metric label.
Do not aggregate K3s runs with different bundled components.

Use actual Git revisions in rollback tests. Verify the live marker and
Synced SHA. Record failures separately from successful timings. A passing
comparison measures this fixture only and cannot establish production SLOs.
Resolve a cursor under the same ownership filter as the page.
A late commit can change a historical result. Append another observation.
Changing ownership back must not revive a pending approval.

#37: Authentication middleware alone cannot preserve credential rechecks
at the financial transaction boundary. Test expiry and revocation there.

#37: JavaScript String.replace replacement strings interpret $$ as one
literal dollar. Use callback replacements and count matching SQL delimiters
before publishing migrations. CI caught this at bootstrap.

#37: Always set Secure on session cookies, including clearing cookies;
conditional TLS flags fail G124 and create an insecure cookie path. Local
browser compatibility must not be obtained by weakening cookie attributes.

#37: JavaScript replacement strings interpret $' as the suffix; use callback
replacements for regex anchors and validate serialized YAML in CI.

Verify issue number via canonical issue URL before constructing a feature ref.

#39: PL/pgSQL parameter names can collide with ON CONFLICT column names.
Use ON CONFLICT ON CONSTRAINT with the explicit primary key name.

#39: Closed-day tests share a database and append-only records; assign
separate historical fixture dates rather than deleting evidence or weakening
aggregate assertions.

#41: preserve GNU make double-dollar regex anchors with JavaScript callback
replacement; direct replacement strings collapse double dollars. Inspect
rendered make recipes before publishing.

#43: shared append-only scheduler evidence requires baseline-relative exact
counts; do not delete prior observations or relax the expected delta.

#45: convergence timeout must report stage and allowlisted status fields
before cleanup; absent condition messages are insufficient for root cause.

#47: use explicit mobile viewport emulation, constrain intrinsic grid
tracks and UUID text; require Redis readiness before Argo application sync.

#47: explicitly refill username after page reload and wait for enabled
controls; preload verified manifest image before cluster rollout.

#47: a queued cross-tab click can become a new payment after completion;
reject overlap instead and require explicit new submission.

#49: distinguish measured single-run latency from sustained capacity and
same-host snapshot recovery from disaster recovery objectives.

#49: compare mixed logical latency including request and approval, not
individual transfer TPS; retain observed variability across CI runs.

#49/#51: distinguish acceptance of bounded lab workflows from production
certification; retain exact run IDs and close only after post-merge CI.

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
