# Delivery plan · architecture 1

Start with the [current checkpoint](.ai/CHECKPOINT.md) and [handoff](.ai/HANDOFF.md).
Days are relative to kickoff. Review [#16](https://github.com/SteveKO00/ledger-guard/issues/16)
assessed `dev` at `af8c93a`. Passing a milestone does not retire later findings.
Require a verified PR to `dev` and issue-specific evidence before closing work.

## Next work in priority order

1. **P0-A · #18 policy configuration.** PR #19 merged 812df92. Retain startup regression tests for overflow and ambiguous strict mode. Reject invalid configuration before binding. Preserve the 201, 403 and strict 503 cases.
2. **P0-B · #20 posting integrity.** PR #21 merged 12bebcf. Prevent standalone balance changes and opening entries by runtime roles. Prove atomic evidence, ordered locking, replay and zero drift on real PostgreSQL.
3. **P1 · operational evidence.** #5 and #23 closed. #26 merged via #28. Verify #27. Measure worker drain against sustained ingress, bind redrive to rejection evidence, narrow permissions and verify live alerts. Recheck #6 before choosing a cluster. Keep #7 isolated.
4. **P2 · follow-up.** Align contracts, streamline the demo and revisit dependencies only when justified. See the [review and acceptance tests](docs/architecture-review.md).

P0-A and P0-B are new findings from the review. Track them separately. These labels are independent of phase numbers.

## Phase gates

|Phase|Milestone|Days|Issue and evidence at review|Remaining gate|
|---|---|---|---|---|
|0|M1 P0|1|#1 closed · [#10](https://github.com/SteveKO00/ledger-guard/pull/10)|Revalidate access, branch safety and recovery at every handoff.|
|1|M1 P0|1–5|#1 closed · `38d78c5`|Keep clean PostgreSQL bootstrap, API success and denial, schema and CI green.|
|2|M2 P0|6–10|#2 closed · [#11](https://github.com/SteveKO00/ledger-guard/pull/11) · `42313e8`|Preserve concurrency, authorization, reversal, audit and reconciliation while addressing P0-A/B.|
|3|M3 P0|11–13|#3 closed · [#12](https://github.com/SteveKO00/ledger-guard/pull/12) · `006c714`|Retain SQS, S3, DLQ and recovery tests. Extend redrive evidence under P1.|
|4|M3 P0|14–15|#4 closed · [#13](https://github.com/SteveKO00/ledger-guard/pull/13) · `931de41`|Repeat chaos, security, threat review and policy checks on changed boundaries.|
|5|M4 P1|16–21|#5 PR #22 merged a8ca387 · [#14](https://github.com/SteveKO00/ledger-guard/pull/14) merged · `af8c93a`|See docs/OPERATIONS.md. Verify hosted alert transitions and link a timed drill, observed data loss, service recovery, load percentiles, CPU/RSS, role isolation, telemetry and residual risks.|
|6|M5 P1|22–26|#6 open · [#15](https://github.com/SteveKO00/ledger-guard/pull/15) blocked|Terraform lifecycle passed in CI. Check warm K3s restart evidence in GitOps ADR. Repeat Kind/K3s cold and warm trials with CPU/RAM and stability. Verify Argo CD sync, policy denial, rollback, provenance and Flux trade-off.|
|7|M6 P1|27–29|#7 open · unpublished experiment|Keep `feature/7-microservices-lab` separate. Prove a read-only SQS contract, independent process and store, comparable load, lag, errors, resources and recovery. Preserve verified lab evidence.|
|8|M6 P1|30|#8 open · report pending|Use a separate report PR to `dev`. Decide from matched results. Finish README, diagrams, ADR, five-minute demo and operating checklist before branding. No release to `main`.|

## Business scope and deferrals

#9 tracks accounts, login, simulated funding and withdrawals, transfers,
history, reversal, rule-based anomaly checks, freeze, daily reconciliation,
operator, admin, auditor and maker-checker. The lab has transfers, restricted
reversals, reconciliation and key-based roles. A fixture or a database column
alone does not complete a user workflow. Carry gaps into the next milestone.
Defer Kafka, alternate stores, sagas, CQRS, event sourcing, mesh, SIEM, Vault
and ML until P0/P1 gates pass and a measured need exists.
