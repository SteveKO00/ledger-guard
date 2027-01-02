# Resume from GitHub

Use the dev branch of SteveKO00/ledger-guard as the reference. Read AGENTS.md,
ARCHITECTURE.md, ROADMAP.md, docs/architecture-review.md, docs/adr and .ai.
The review is historical. No external chat, private archive or study notes
are needed. Inspect issue comments for PR, tested SHA, actual merge and push CI.

```sh
git status -sb
git fetch origin dev
git branch -vv
git rev-list --left-right --count HEAD...origin/dev
git ls-files -u
git diff --stat
git diff --cached --stat
git log --oneline -8 origin/dev
```

Preserve unexpected changes and unpublished refs. Check PRs, milestones,
review threads and current rules. Start new work on feature/<issue>-<slug>
from verified dev. Check git merge-tree --write-tree origin/dev HEAD,
git diff --check origin/dev...HEAD and Actions on the exact head. Verify
the resulting dev push before issue closure. Do not rewrite history.

## Verification

Use a clean Linux amd64 fixture. Run make demo test, make emulator, make
chaos reconcile drill load delivery walkthrough. With isolated Docker and
the pinned tools run make verify, make observe-test and the infrastructure
profiles. Inspect both Actions jobs when Docker is unavailable. See ADRs
003 and 004 for migration and rollback. Stop consumers for 003. Stop writers
on drift. See ADR 005 for GitOps. Stop foreground profiles and run make down.

## Isolated lab

The original c50d1d1 work is preserved on GitHub in draft #25 at d56c632.
Use a fresh checkout of feature/7-microservices-lab. Verify the head against
#25 and run make lab and make compare there only. Its schema predates
quarantine. Keep the experiment off dev. ADR 006 contains the comparison.
Check #31 for owner-scoped history. Keep #9 open for remaining workflows.
Run make reconcile and TestDayCheck. Preserve all failed observations.
Check TestWalletControls and TestWalletAuthority before enabling controls.

## Phase 9.1

Resume #37 on feature/37-authentication; inspect branch head and draft PR.
See ADR 009 and CHECKPOINT.md. Credential primitives alone do not enable login.

Phase 9.1 acceptance evidence is in CHECKPOINT.md; recheck exact-head CI
and mergeability before merge. Record verified dev SHA/run on #37 before
closing. Start Phase 9.2 independently from verified dev.

Phase 9.1 complete: #38 merged at 3399d7004e4009b095ea0b161584ae02ee2730fb;
dev CI 52271176357 passed ledger and infrastructure; evidence posted and
#37 closed. Phase 9.2 issue #39 starts from that verified dev SHA. Migration
007 adds immutable clearing instructions, no runtime writes or posting grants;
schema regression and ADR 010 added. Next implement authorized maker request,
independent review and balanced posting model. New CI pending. #9 remains open.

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

#8 Neon project reachable. Both managed boots failed at COMMIT; temporary
service remains active. Check the runtime scan, pending activation retry,
disabled-login refusal and hosted instance replacement before promotion.
Keep the QA branch isolated. Never reuse its fixture or share credentials.

CI 53293609633 passed all jobs. Hosted schema reached version 11 without
drift. API remained NOLOGIN with activation pending at SQLSTATE XX000 on
COMMIT. Replace unsupported prehashed input with private COPY data, then
recheck activation, hosted readiness and instance replacement.
