# Phase 9.1 · #37 authentication

Verified dev ca9d64f687de2b75ee937ef79b53882bd1123da1, #36 merged,
#35 closed, dev CI 52208444349 PASS. #8 remains open; #25 isolated.
Feature branch feature/37-authentication. Credential primitives commit
c3e3a0a8a24abe9ff1058c780cca13d964f74abf. See branch head for subsequent checkpoint and draft PR.
Password hashing and token generation plus unit tests written, not executed.
Migration, session persistence, HTTP routes, account lifecycle, pre-auth
admission, exact credential rechecks and integration tests remain pending.
Local git fetch and test gates not verified. No merge allowed while WIP.
No unpublished edits from connector writes. Next inspect scripts/pg.sh,
migrations/005.sql, internal/adapters and transport, then implement identity
migration and authorization boundary. Run gofmt, go vet, make demo and
make test; inspect exact-head hosted CI and review before merge.

Migration 006 schema, embedding, lab bootstrap and privilege regression test
added after the credential primitives. Runtime access deliberately denied
until restricted identity routines are implemented. Tests not yet verified.

CI 52216082006 passed at 9a9d9d8. Restricted registration, lookup,
session issue/validation/logout routines and regression test added as WIP.
No HTTP routes yet. Next implement bounded login admission and adapter/HTTP,
then lifecycle and exact credential rechecks. New head CI pending.

CI 52219337017 at 4ada185 failed in make demo: migration 006 SQL syntax
error near '$' (job 161481300747). Infrastructure passed; later ledger
steps skipped. Repaired six dollar-quoted routine bodies using named
$identity$ delimiters. New exact-head CI pending; do not merge. Next verify
both jobs, then implement HTTP admission and authentication handlers.

CI 52221972190 PASS at f52bfac (SQL quoting fixed). Added WIP HTTP
registration/login/logout, bounded shared pre-auth admission, dummy KDF
and HTTP regression tests. Bearer token not accepted by financial routes
until exact credential integration. New CI pending; no merge. Next:
account lifecycle, rotation, session/legacy authorization and negative tests.

CI 52224153252 PASS at 177b6fb. Added lifecycle persistence routines and
regression test: lock/unlock/disable, session revocation, password rotation,
shared identity lock and correlated admin/target audit. New CI pending.
Next expose lifecycle HTTP routes with old-password verification and then
integrate exact session authorization into financial routes. No WIP merge.

CI 52225069885 PASS at b63d41c. Added HTTP password change and admin
lock/unlock/disable, bounded admission, strict JSON and end-to-end lifecycle
regression. Registration returns client_id. Exact-head CI pending; no merge.
Next integrate session credential checks in financial routes, then test
revocation during wallet lock waits, ownership, expiry and replay.

CI 52229031834 PASS at 1bb7fc7. Added explicit Bearer/legacy credential
selection, session identity lock after wallet locks, transfer/reverse,
history/detail authorization and HTTP regression. Exact-head CI pending.
Next integrate wallet controls/summary, prevent stale maker approval after
identity state transitions, test concurrent revocation and expiry. Browser
transport and final gates remain open. No WIP merge.

CI 52233821006 PASS at 9b6938f; both ledger and infrastructure passed.
Added wallet control and summary exact credential rechecks, maker version
binding and stale request regression. Migration 005 unchanged; 006 replaces
wallet_control. New CI pending. Next concurrency/expiry security tests,
browser transport, contract alignment and final gates. No WIP merge.

CI 52234644437 PASS at 2b47b33; ledger and infrastructure both passed.
Added deterministic wallet-blocking regression for logout before new/replay,
expiry before replay and rotation before reversal. Asserts denial, no new
posting/idempotency, matched audit/outbox and zero drift. New CI pending.
Next browser transport, API contract, security review and final gates.

CI 52235429531 PASS at c5ac3d9. Added browser cookie login and shared
cookie authentication with exact loopback origin/custom-header write guard,
HttpOnly, SameSite Strict, TLS Secure flag, logout/rotation clearing and
regression tests. New CI pending. Next contract alignment and final review.

CI 52236838649 FAIL at 9b077b6. Ledger job 161536991958 passed demo/test
but gosec G124 flagged conditional Secure on browser cookie. Set Secure
unconditionally and assert on issuance and clearing. No scanner suppression.
Infrastructure job 161536991664 failed after Argo application creation;
log shows no specific reconciliation error before cleanup. Root cause not
established; rerun unchanged gate on new head. Both jobs required.
Next verify CI, investigate GitOps if repeat failure, then API contract.

CI 52248140932 PASS at 37a5382 (both jobs). Updated OpenAPI identity and
summary routes, authentication schemes, README and threat model. New CI
pending. Final review still requires recovery/identity evidence, browser
reset UX, admission residuals, contract validation and exact-head gates.
No merge until acceptance and review are satisfied.

CI 52255070799 PASS at 1b956be. Added fixed 4096-bucket login name admission
(8/minute), before lookup/KDF, with quota and privilege regression tests.
New CI pending. Next browser reset, recovery evidence, contract validation
and final review. No WIP merge.

CI 52259279277 PASS at c90d749. Added browser session reset with guarded
revocation and cookie clearing, HTTP regression, and extended restore drill
with identity/session comparison, offline session revocation and fresh login.
New CI pending. Next verify both jobs, contract and final acceptance review.

CI 52266052726 PASS at 35d3256 (ledger 161631234896, infrastructure
161631235318). Recovery log: SQL 0.306s, ready 0.381s, fresh write 0.621s,
snapshot age 0.064s, one restored session revoked, drift 0. Contract review
found malformed YAML from JS replacement expansion of $' in username regex.
Repaired components and added CI YAML/reference/route checks. New head CI
required; no merge yet. Full OpenAPI semantic validator not run. No reviews
present at inspected PR head. Recheck exact head/base and acceptance next.

Acceptance review: 9374e86, CI 52267549997 passed both hosted jobs,
including the contract checker and recovery drill (SQL 0.244s, ready 0.315s,
fresh write 0.535s, snapshot age 0.057s, one restored session revoked,
drift 0). Branch was 17 ahead/0 behind dev ca9d64f; clean mergeability.
No independent review submitted; no self-approval. Branch metadata says
unprotected; detailed rules API unavailable. Local gates remain BLOCKED;
hosted demo/test/security/infra evidence available. Ready for exact-head
merge-gate recheck after this documentation commit. Keep #37 open until
verified dev push; #9 and #8 remain open. Next Phase 9.2 from verified dev.

Phase 9.1 complete: #38 merged at 3399d7004e4009b095ea0b161584ae02ee2730fb;
dev CI 52271176357 passed ledger and infrastructure; evidence posted and
#37 closed. Phase 9.2 issue #39 starts from that verified dev SHA. Migration
007 adds immutable clearing instructions, no runtime writes or posting grants;
schema regression and ADR 010 added. Next implement authorized maker request,
independent review and balanced posting model. New CI pending. #9 remains open.

CI 52272714697 PASS at 3b0aaf1. Implemented database clearing command,
independent immutable reviews, exact credential/version checks, atomic
wallet/counter-leg posting and deferred integrity constraints. Added direct
SQL integration regression. New CI pending. HTTP routes, reversal, daily
reconciliation inclusion, limits and failure/race tests remain open.

CI 52278234479 PASS at cb1a294. Added guarded clearing HTTP endpoint,
strict canonical decimal VND input, OpenAPI route and concurrent 12-way
approval replay regression. New CI pending. Reversal, admission limits,
reconciliation and recovery remain open. No WIP merge.

CI 52284391134 PASS at 9498af2. Added linked inverse clearing requests,
unique successful reversal, deferred link checks, fixed per-actor admission
(30/minute), HTTP and OpenAPI reversal route, daily reconciliation union
using review audit timestamps, and reversal/quota regression. New CI pending.
Next validate day-check coverage, rollback, stale/frozen/funds and recovery.

CI 52293089376 FAIL at 7d6a7de. Ledger job 161721172214: SQLSTATE
42702 ambiguous actor in clearing_budget ON CONFLICT(actor); HTTP tests
returned 503 and direct SQL test exposed the error. Use explicit primary
key constraint as conflict target, preserving quota and atomicity. Existing
posting, HTTP and reversal tests exercise the repaired branch. Infrastructure
job 161721171832 also failed gitops-test; no gate waived. New CI pending.
Next verify both jobs, then add day-check, rollback, stale/funds/frozen,
concurrent reversal and recovery regressions.

CI 52294956204 PASS at 4bffe76, ledger 161727409456 and infrastructure
161727409682. K3s timeout did not reproduce; underlying cause unknown.
Added funds/frozen/stale maker and atomic outbox rollback regressions,
concurrent competing reversal approvals, closed-day approval timestamp
fixture and restore drill covering clearing state and reversal replay.
New CI pending. Next review results and remaining authorization, audit,
contract and recovery risks before merge. Local execution remains blocked.

CI 52298577755 FAIL at ae056fc: infrastructure 161739461269 passed;
ledger 161739461877 failed TestDayCheck because TestClearingDay inserted
an additional approved posting on its shared historical fixture date
2001-01-02. Isolate clearing fixture on 2002-01-02; retain both exact
assertions and all CI gates. Other ledger tests reported no failures;
recovery drill was not reached. New exact-head CI required before review.

CI 52305168470 PASS at f4004c8: ledger 161761606129, infrastructure
161761606706. Recovery SQL 0.309s, ready 0.382s, fresh write 0.824s,
snapshot age 0.061s, clearing reversal replay=1, restored sessions revoked=1,
drift=0. Final review found expiry sampled before potentially blocking maker
identity lock. Recheck wall clock after maker version check; add expired
instruction regression. New CI required. No merge until verified. Remaining
risks: lab fixed quota, raw API role trusted, shared deployment out of scope;
local checkout and independent review unavailable.

Phase 9.2 complete: #40 merged at 546d7b879042404ae9336133ad42fd2892c3b24c;
dev CI 52325786529 passed ledger 161831788311 and infrastructure 161831787824.
Recovery SQL 0.345s, ready 0.419s, fresh write 0.868s, snapshot age 0.062s,
clearing reversal replay=1, restored sessions revoked=1, drift=0. #39 closed.
Phase 9.3 #41 on feature/41-fraud-risk starts from verified dev. Migration
008 adds worker-only committed-source risk observation, fixed explainable
high-value/velocity scoring, immutable deduplicated alerts and S3 audit.
Regression covers normal, threshold, velocity, replay and API denial.
New CI pending. Next implement bounded scan, late-event handling, review
and freeze workflow linkage. No automatic financial mutations. #9 open.

CI 52327151686 PASS at c68c215: ledger 161836508523, infra 161836509004.
Added durable cyclic keyset scanner (max 100 sources/call), dedicated worker
lane (5s cadence, 4s deadline), append-only score revisions deduplicated by
source/policy/score, admin-only immutable false-positive/escalate review and
atomic audit. Regression covers late event, review replay/conflict, no freeze.
New CI pending. Full scan cost is not bounded by row limit; measure backlog
and query plan. HTTP review/list, freeze linkage, recovery and audit tests
remain open. No automatic financial mutations.

CI 52343471123 PASS at f94231a: ledger 161892501992, infra 161892501331.
Added credential-rechecked admin/auditor risk listing (20 items, keyset),
admin review and immutable escalated-alert link to existing owner-made
freeze request; link does not create/approve freeze. Existing wallet
maker-checker remains authoritative. HTTP routes, contract, concurrent
review, permission and audit regression added. New CI pending. Next
validate pagination, conflict and rollback, recovery and scan performance.

CI 52345060667 PASS at 9037fda: ledger 161897929118, infra 161897928523.
Added separate narrow investigation role, two-admin immutable freeze requests
and decisions, same-wallet version and expiry checks, audit/outbox atomicity,
HTTP/OpenAPI route, pagination, concurrent approval and rollback regression.
Extended restore drill with actual clearing risk observation and review replay.
New CI pending. Scan performance benchmark and final review still open;
admin maker legacy credential rotation/version binding needs review.

CI 52422587577 PASS at 2a38f34: ledger 162161958038, infra 162161958588.
Recovery SQL 0.513s, ready 0.584s, fresh write 1.136s, snapshot age 0.066s,
risk review replay=1, clearing reversal replay=1, drift=0. Added monotonic
admin authority epoch on key/role/active changes; bind investigation maker
and lock legacy admin rows during approval, recheck expiry after locks.
Added rotate-and-restore stale request regression and measured 200-posting
scan profile in demo gate. New CI pending; no performance claims yet.
Final review after exact-head CI; shared deployment, local execution and
independent review remain unverified. No merge before new gates pass.

CI 52427917617 FAIL at 4c2acfe: infrastructure 162179918387 passed;
ledger 162179917872 stopped before database bootstrap in make demo with
bash unexpected EOF while looking for matching single quote. Both demo
regex anchors had a single dollar due to JavaScript replacement expansion;
GNU make requires double dollars to pass literal regex anchors to shell.
Restore both anchors using callback replacement; preserve exact test filters
and all CI gates. Benchmark and recovery on this head were not reached.
New CI required before final review and merge.

Phase 9.3 complete: #42 merged at d064e74c968415cb9611b471a42e77a997d05d87;
dev CI 52437278073 passed ledger 162211376401 and infra 162211376039.
Dev profile 200 sources / 45.849ms / 4362.1 sources/s; recovery SQL 0.385s,
ready 0.458s, fresh write 1.026s, snapshot age 0.064s, risk replay=1, drift=0.
#41 closed. Phase 9.4 #43 starts on feature/43-automated-reconciliation.
Migration 009 adds durable UTC scheduler, catch-up, seven-day revisit,
retry/backoff, immutable runs and discrepancy audit/outbox; worker lane
and regression added. New CI pending. Next test late commits, concurrency,
rollback, restore, role-scoped listing and operational limits. #9 open.

CI 52490381658 PASS at 0a38554: ledger 162386751254, infra 162386751719.
Added audited admin/auditor reconciliation listing (20-row keyset pages,
exact decimal totals as strings), HTTP/OpenAPI, locked scheduler BUSY,
late committed posting revision, open UTC day denial, atomic outbox failure
rollback and restore evidence regressions. New CI pending. Next review
retry durability, concurrent worker and pagination coverage, inspect logs
and operational limits before merge. No automatic repair.

CI 52491857109 FAIL at 037a32d: infra 162391738045 passed; ledger
162391737378 failed TestReconcileSchedule line 34: expected four total
run/outbox pairs, found seven because TestReconcileConcurrentLate already
appended three pairs in the shared database. Measure baseline and assert
exactly four additional pairs; preserve append-only evidence and all gates.
Recovery drill not reached; new exact-head CI required before merge.

CI 52498141771 PASS at 8989dd2: ledger 162412888999, infra 162412889600.
Recovery SQL 0.398s, ready 0.469s, fresh write 1.086s, snapshot age 0.062s,
reconciliation_restore=1, risk replay=1, drift=0. Added competing worker
calls, 25-day catch-up and exact full pagination, baseline-relative shared
fixture counts, and durable retry snapshot/restore/resume regression.
New CI pending. Operational limits: one day per tick, recent seven-day
revisit, older late events require explicit check, no automatic repair.
Cancellation or audit failure may prevent retry evidence but leaves cursor
unchanged; large day query cost unmeasured. Local and independent review
unavailable. Final merge review after exact-head CI.

Phase 9.4 complete: #44 merged at 88287aae1ef716532e0fa0e26d966c6c67295641;
dev CI 52672884843 passed ledger 163008144645 and infra 163008144276.
Recovery SQL 0.636s, ready 0.712s, fresh write 1.488s, snapshot age 0.075s,
reconciliation_restore=1, reconciliation_retry_resume=1, drift=0. #43 closed.
Phase 9.5 #45 begins on feature/45-admin-dashboard. Migration 010 audited
role-scoped projections, embedded operations console with real API reads and
existing command actions, contract and projection regression. New CI pending.
Next verify browser security, full pagination, action permissions, health
and recovery. #9 open. No production claims.

CI 52674356804 FAIL at c3f4b99: ledger 163012958085 passed; infrastructure
163012957826 failed after Argo CD Application creation, before initial
marker convergence. Kind readiness, Pod Security and Terraform passed.
Existing diagnostics emitted no condition classes; underlying controller
cause is unconfirmed. Added allowlisted sync/health/revision, marker and
pod readiness diagnostics plus stage markers, preserving timeout and
all checks. New exact-head CI required; do not waive infra failure.
Next if green: browser/action/RBAC pagination, CSP and credential lifecycle,
health and recovery. If red: use new diagnostic fields to isolate failure.

CI 52909568262 PASS at 7b55d3d: ledger 163803475885, infra 163803475566.
Prior Argo timeout did not recur; underlying cause remains unconfirmed.
Externalized console script, strict same-origin script CSP, no-store/nosniff,
credential clear on 401/403, expired request action suppression, wallet
pagination and auditor denial/admin approval/disabled credential regression.
Restore drill now checks live operations overview and operator denial.
New CI pending. Actual browser execution, additional action paths and
health validation remain open; no merge before acceptance.

CI 52912267836 PASS at ecffd46: ledger 163812321453, infra 163812321607.
Recovery SQL 0.655s, ready 0.738s, fresh write 1.766s, snapshot age 0.097s,
operations_restore=1, reconciliation_retry_resume=1, drift=0.
Added mandatory real Chrome/Selenium CI exercise on disposable PG and real
loopback API: auditor clearing view, admin clearing approval, risk escalation,
independent investigation freeze, overview drift, inline CSP and revoked key
clear. Guard stale authorization responses against newer login generations.
New CI pending; browser dependencies on runner and actual execution unverified.
No merge before exact-head gates. Local execution/independent review unavailable.

Phase 9.5 complete: #46 merged e670e2819c30cbf79a8b712341189eb7fc6dda14;
dev CI 52920712890 passed ledger 163839845202 and infra 163839844847.
Browser admin_browser=1 clearing=1 risk=1 investigation=1 auditor_readonly=1
csp=1 credential_clear=1 drift=0. Recovery SQL 0.652s ready 0.731s fresh
write 1.624s snapshot age 0.079s operations_restore=1. #45 closed.
Phase 9.6 #47 feature/47-customer-wallet: embedded responsive wallet,
owner-scoped audited projection, existing cookie/CSRF commands, transfer,
clearing, outgoing history and password rotation UI. New CI pending.
Next add real browser E2E, cookie/CSRF and recovery checks; verify replay
across network loss and document refresh boundary. No real funds.

CI 52977173247 PASS at 31a1b71: ledger 164027193493, infra 164027193441.
Added mandatory customer browser scenario: mobile viewport, registration,
secure cookie, CSRF denial, owner isolation, independent funding approval,
transfer, committed response loss and reload replay, withdrawal, history,
password rotation and logout. Retry IDs and payload SHA256 fingerprints
persist by source wallet and operation in localStorage; no credentials or
raw payloads. Explicit user acknowledgement required to discard unresolved
references. Shared browser metadata and multi-tab race remain limitations.
Recovery drill checks restored owner projection and revoked token denial.
New exact-head CI pending; actual browser execution and final review open.

CI 52982896626 FAIL at a32e1d3: ledger 164046158596 reached customer
mobile width assertion after registration, cookie, CSRF, deposit, lost
response/reload replay, withdrawal and 800 VND balance assertions. Admin
browser passed. Password rotation/logout and customer restore not reached.
Infra 164046158172 initial Argo sync timed out with Redis Pending and blank
application status; exact Redis scheduling/image cause unconfirmed. Added
Redis readiness prerequisite and allowlisted failure diagnostics; preserve
all existing convergence checks. Fixed intrinsic grid/select widths and
long text wrapping; use explicit 390px mobile emulation and width assertion
with non-sensitive diagnostics. New CI pending. Cross-tab retry review open.

CI 52987843287 FAIL at d5e7d27: ledger 164062682685 reached password
rotation and cookie removal after passing exact 390px mobile assertions,
then timed out on re-login after reload. Likely missing username in newly
loaded form; explicitly re-enter it and wait for enabled controls. Infra
164062682442 confirmed Redis ImagePullBackOff. Preload exact image from
checksum-verified Argo manifest with bounded host pull retries, no image
substitution; keep all readiness/sync gates. Registry failure class not yet
confirmed. New exact-head CI required; cross-tab hardening remains open.

CI 52992475410 PASS at c47d287: ledger 164078284599 and infra 164078285169.
All customer browser markers passed incl mobile/relogin/logout; customer_restore=1,
SQL 0.820s ready 0.901s fresh write 1.844s snapshot age 0.091s drift=0.
Added Web Locks around complete intent lifecycle and manual acknowledgement;
nonqueued overlap rejection, ownership recheck, hashed storage scope with
legacy migration, exact success code validation and matching reference removal.
Real second-tab lock regression and hashed storage assertion added. New CI
pending. Residual: browser storage loss, sequential intentional payments,
shared-origin metadata and cross-device retries not solved; lab only.

Phase 9.6 complete: PR #48 merged 20482d3ef63da9166ed411b3a534a712901f97dd.
Dev CI 53052841878 passed ledger 164279090137 infra 164279090456.
customer_browser=1 cross_tab_lock=1 hashed_retry_scope=1 reload_replay=1
customer_restore=1 drift=0; SQL 0.411s ready 0.483s fresh write 1.172s
snapshot age 0.064s. Hot pair 100 writes/4 clients, 583.22 TPS, p95
10.609618ms p99 23.413152ms zero errors. #47 closed.
Phase 9.7 #49 feature/49-final-validation begins: mixed financial concurrency
and audit failure retry regression, reproducible browser target, baseline
validation matrix and updated threat/portfolio/operations docs. New CI pending.
Next verify mixed regression, inspect supply chain and telemetry evidence,
expand mixed load and failure coverage, final review and dev CI. #9 open.

CI 53055293259 PASS at 41a3ea1: ledger 164287067627, infra 164287067957.
Mixed financial and atomic failure retry, both browsers, recovery, security,
local attestation and alert firing/clearing verified. Hot pair 406.82 TPS,
p50 7.982706ms p95 17.893245ms p99 27.210939ms, 100 writes zero errors.
SQL 0.681s ready 0.761s fresh write 1.693s snapshot age 0.087s drift=0.
Added mandatory paced mixed load: 4 makers/checkers, 400 logical operations,
320 transfers, 80 clearing approvals, 480 HTTP writes, ~20s, real quota,
exact balances/counts and drift. New CI pending. #8 tag capability unavailable;
leave open. #25 isolated. Final exact-head and dev verification still required.

## Verified Phase 9 completion (2027-01-01)

Phase 9 business scope complete: PR #50 merged b8fcff47e737cca1c01cc4f5be46b7ae9207bedc.
Dev CI 53066615131 passed ledger 164324052905 and infra 164324053337.
#49 and parent #9 closed after recording actual evidence.
Mixed load: 400 logical operations, 320 transfers, 80 clearing, 480 HTTP
writes, 19.804178679s, 20.20 ops/s, p50 3.353333ms p95 4.219609ms
p99 6.754397ms, errors=0 drift=0. Hot pair: 100 writes, 4 clients,
591.89 TPS, p50 5.610066ms p95 11.624219ms p99 21.684524ms, zero errors.
Recovery SQL 0.433s ready 0.505s fresh write 1.192s snapshot age 0.065s,
180007 bytes; one later freeze lost; all restore/replay markers passed.
Admin/customer browser, mixed_financial, atomic_failure_retry, cross_tab_lock,
hashed_retry_scope, reload_replay, security, alert lifecycle and GitOps passed.
Documentation-only #51 feature/51-final-handoff pending exact-head CI.
#8 remains open: no tag creation capability, separate timed demo acceptance
unverified. #25 remains isolated draft; never merge. No main or release changes.
Local execution, independent review, PITR, external trust, long soak and
full trace correlation remain unverified. Synthetic lab only.

## #37 follow-up · Identity test deadlines

Base dev 0143a06 includes #52. The feature branch splits the ordinary
identity HTTP check from the full race run. See ADR 016 for tradeoffs
and rollback. Local stock Go 1.26.12, PostgreSQL 17.12, GOMAXPROCS=4:
make demo, make test, go vet and OpenAPI checks passed. The ordinary
integration subset took 5.380 s and the full instrumented integration
package took 133.168 s. These are observations on one host.
Hosted checks and independent review remain required. No merge or tag.

## #8 · Phase 10 interview overlay

Demo branch only. Integrates the dev identity timeout fix. Local Chromium
at 375 px exercised the guided flow through reload and idempotent replay.
A local API check observed 100000 synthetic VND funded, 25000 transferred,
75000 remaining and one outgoing row after replay. See ADR 017 for scope.
Persistent storage, production readiness and independent review remain
unverified. No release or main change.

## #8 · Phase 10 persistence preparation

See docs/PHASE_10.md and ADR 018. On a disposable PostgreSQL 17 cluster,
a non-superuser provisioned the schema, retained one pending request
across an app restart and one posted transfer across a DB restart.
Replay preserved 75000/25000 and one outgoing row, drift zero. Revoked
access, foreign schema and incompatible version were rejected. Chromium
at 375 px exercised the guide and read-only Swagger UI. Hosted persistence
requires separate evidence of cutover and instance replacement.

## Render overlay review

Dev d7b4287 post-merge CI 53257626462 passed both jobs. Existing overlay
contains guided funding and optional managed persistence. Added draft PR CI
for Docker build, disposable container HTTP boundary and local restart;
actual results pending. No external service or credential used. Hosted TLS,
browser and managed DB cutover remain blocked. No public deployment.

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
