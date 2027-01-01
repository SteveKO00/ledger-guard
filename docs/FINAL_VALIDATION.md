# Final validation (#49) · accepted synthetic lab

Verified baseline: dev 20482d3ef63da9166ed411b3a534a712901f97dd,
[CI 53052841878](https://github.com/SteveKO00/ledger-guard/actions/runs/53052841878),
ledger 164279090137, infrastructure 164279090456. Both passed.

|Gate|Reproduce|Status|
|---|---|---|
|Identity, ownership, maker-checker, immutable ledger|make test|Baseline pass|
|Admin and customer browser, CSRF, reload and cross-tab|make browser-test|Verified on dev 53066615131|
|Mixed transfer and clearing contention, audit failure rollback and retry|make final-regression|Verified on dev 53066615131|
|Delivery failure and reconciliation|make emulator; make chaos; make reconcile|Baseline pass|
|Supply chain, non-root container, policy, SBOM and local attestation|make tools; make security|Baseline pass; external trust not established|
|Recovery, hot pair load and alert lifecycle|make drill; make load; make observe-test|Baseline pass|
|Terraform and GitOps|make infra-test; make gitops-test|Baseline pass|

Observed baseline: 100 writes, 4 clients, 1 hot pair, zero errors,
p50 5.700538 ms, p95 10.609618 ms, p99 23.413152 ms, 583.22 TPS.
SQL restore 0.411 s, ready 0.483 s, fresh write 1.172 s, snapshot age
0.064 s, dump 180027 bytes, drift=0. One freeze after snapshot absent.
customer_browser=1, reload_replay=1, cross_tab_lock=1,
hashed_retry_scope=1, customer_restore=1. Single hosted sample only.

Historical baseline; subsequent verified runs are recorded below.
Local execution and independent review unavailable. No production claims.

## Exact-head evidence: 41a3ea1

CI 53055293259, ledger 164287067627 and infrastructure 164287067957 passed.
`mixed_financial=1 atomic_failure_retry=1 drift=0`, admin and customer browser
markers passed, including cross-tab and reload replay. Security gate passed
Gitleaks, Gosec, OPA, non-root runtime, SBOM, Trivy and local attestation;
altered manifest rejected. Observability gate passed metric delta 0 to 1,
LedgerDeliveryStalled firing 1 then clearing 0, Loki query and collector
span presence. These are presence/lifecycle checks, not full trace correlation.

Hot pair 100 writes, 4 clients: 406.82 TPS, p50 7.982706 ms, p95 17.893245 ms,
p99 27.210939 ms, zero errors. SQL restore 0.681 s, ready 0.761 s, fresh write
1.693 s, snapshot age 0.087 s, 180019 bytes, drift=0; one newer freeze lost.

New `make mixed-load` gate: 4 independent maker/checker pairs, 100 logical
operations each at 200 ms intervals, 320 transfers and 80 two-request clearing
operations (480 HTTP writes). Expected exact balances and zero drift; measured
results recorded below. A roughly 20-second paced workload is not long-duration soak
or saturation capacity. No independent review or external attestation trust.
Issue #8 remains open until verified lab tag can be created without replacement.

## Final verified evidence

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

|Gate|Final dev result|
|---|---|
|Authorization, integrity and audit, race detector|PASS|
|Mixed financial contention and failure retry|PASS|
|Real admin/customer browser workflows|PASS|
|Paced mixed load and hot pair|PASS|
|Same-host snapshot restore and replay|PASS|
|Secret/static/vulnerability scans, SBOM, non-root container, local attestation|PASS|
|Metric delta, log/span presence, alert firing and clearing|PASS|
|Terraform and Argo CD|PASS|

Feature exact-head a284a05 CI 53058301728 also passed: mixed 20.20 ops/s,
p50 4.867572 ms, p95 6.674570 ms, p99 23.101599 ms; hot pair 363.13 TPS.
Observed variation is not a performance improvement guarantee. Mixed workload
is paced, not saturation. Snapshot recovery excludes host provisioning and
loses post-snapshot state; no RPO/RTO or availability claim.
