Local Docker unavailable in the review workspace. Use both hosted jobs.
The GitHub connector exposes branch updates but no tag creation. Verify
dev and existing tags before any authorized lab tag. Do not publish releases.
The isolated Git fixture does not verify external GitHub connectivity.
Direct git fetch TLS blocked. Compare the GitHub dev SHA and tree before editing.
No host scheduler configured. Run close-day explicitly.
The lab assumes separate identities but one trusted local OS user.

Current connector does not expose milestone or tag creation. Keep #8 open.
Local fetch, compiler and test execution not verified for #37; hosted CI pending.

CI 52236838649 infrastructure GitOps reconciliation failed without a
specific diagnostic after application creation. Retry unchanged test on
new head and investigate if repeated; not waived.

CI 52248140932 passed both jobs at 37a5382 without changing GitOps.
Prior infrastructure failure did not reproduce; root cause remains unknown.
Local gates remain unverified.

Hosted contract and recovery gates passed at 9374e86; local checkout and
full rules API remain unavailable. No full semantic OpenAPI validator or
independent browser automation run. Keep deployment loopback only.

#39 local execution not verified; hosted gates pending. Connector returned
an unexpected issue response shape; empty feature/undefined-simulated-clearing
ref was created at verified dev and is unused. No delete-ref action exposed.

CI 52293089376 infrastructure job 161721171832 failed gitops-test; ledger
failure independently traced to SQLSTATE 42702. Verify unchanged infra gate
on the repaired head; no waiver. Local execution remains unverified.

Both hosted gates passed at 4bffe76; prior K3s readiness timeout did not
reproduce. New regression changes require exact-head CI.

CI 52298577755 ledger failed shared historical date isolation; infra passed.
Recovery drill skipped by failed test gate. Recheck both on repaired head.

CI 52305168470 passed both jobs including recovery. New expiry correction
requires exact-head CI; local execution remains unverified.

#41 local execution unavailable; exact-head CI pending. Observer is not yet
scheduled; late-event handling and review remain open.

New scanner and review SQL require hosted CI. Full-history cyclic scan cost
and latency under load unmeasured; row limit is not a database work bound.

Risk HTTP integration pending exact-head CI. Recovery and scan performance
not verified; owner must initiate a freeze request in current workflow.

Investigation and restore tests pending hosted CI; scan performance unmeasured.

CI 52422587577 passed recovery; epoch correction and profile require new CI.
Profile is small lab workload, not a scalability proof.

CI 52427917617 ledger blocked at Makefile quoting; infra passed. No new
benchmark or recovery evidence. Recheck exact-head CI after repair.

#43 local execution unverified; hosted CI pending. Late commits older than
seven days need manual checks. Recovery and concurrent scheduler tests open.

Initial scheduler CI passed; new evidence API and regression slice pending
hosted CI. Local checkout and independent review remain unavailable.

CI 52491857109 ledger failed shared run/outbox count; infra passed. Recovery
not reached. Exact-head CI required after baseline-count correction.

Initial restore passed at 8989dd2; new retry-resume and replica/pagination
regressions pending CI. Large-day query cost and local execution unverified.

#45 initial console pending CI; browser execution and independent review
unverified. Audit pagination is live, not a fixed snapshot.

#45 infra marker convergence failure on 52674356804; cause beyond timeout
unconfirmed. New diagnostic commit pending CI. Ledger passed; no merge.

Infrastructure passed on 52909568262; new console hardening needs CI.
Actual browser execution remains unverified.

Operations restore verified at ecffd46; mandatory real browser gate added,
execution pending hosted CI. Chrome/driver compatibility unverified.

#47 initial customer UI and projection pending hosted CI. Real customer
browser execution, recovery and network-loss/reload behavior unverified.

#47 initial CI passed; new customer browser and restore evidence pending.
Retry metadata shared within browser origin; cross-tab concurrency, storage
loss and ambiguous denial handling need final review.

#47 mobile overflow and Argo Redis Pending blocked CI 52982896626.
New layout and Redis readiness fixes pending; no customer restore evidence.

#47 CI 52987843287 failed re-login and Redis ImagePullBackOff; fixes pending.
Mobile width passed; customer restore not reached. Cross-tab review open.

#47 c47d287 customer browser and restore PASS; cross-tab hardening pending CI.
Local execution and independent review unavailable; storage loss/cross-device
remain lab limitations. No merge before exact-head verification.

#47 verified on dev; #49 new regression pending CI. Independent review,
local execution, sustained mixed load and external provenance unverified.

#49 initial mixed regression passed; new paced mixed load pending CI.
No tag creation action available for #8; leave open. Independent review,
local execution, externally trusted provenance and long-duration capacity
remain unverified.

## Current status (supersedes historical pending gates)

Phase 9 functional and final CI gates passed; #49/#9 closed. #51 docs-only
PR pending CI. #8 tag creation unavailable and separate timed demo not
verified. Local checkout, independent review, externally trusted provenance,
PITR, long soak and complete trace correlation remain limitations, not
claims of production readiness. #25 remains isolated.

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
