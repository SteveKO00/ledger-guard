# Final validation (#49) · work in progress

Verified baseline: dev 20482d3ef63da9166ed411b3a534a712901f97dd,
[CI 53052841878](https://github.com/SteveKO00/ledger-guard/actions/runs/53052841878),
ledger 164279090137, infrastructure 164279090456. Both passed.

|Gate|Reproduce|Status|
|---|---|---|
|Identity, ownership, maker-checker, immutable ledger|make test|Baseline pass|
|Admin and customer browser, CSRF, reload and cross-tab|make browser-test|Baseline scripts passed; new target pending|
|Mixed transfer and clearing contention, audit failure rollback and retry|make final-regression|New regression pending|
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

Remaining: verify new exact-head tests, examine sustained mixed workload,
supply-chain and telemetry gaps, review all changes, record exact evidence,
merge only if gates pass and verify dev again before closing #49 or #9.
Local execution and independent review unavailable. No production claims.
