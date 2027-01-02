# Delivery plan · architecture 1

Start with the [current checkpoint](.ai/CHECKPOINT.md) and [handoff](.ai/HANDOFF.md).
Days are relative to kickoff. Review [#16](https://github.com/SteveKO00/ledger-guard/issues/16)
assessed `dev` at `af8c93a`. Passing a milestone does not retire later findings.
Require a verified PR to `dev` and issue-specific evidence before closing work.

## Implementation after #16

|Finding|Evidence|
|---|---|
|Policy startup|#18 · #19 at 812df92. TestStartup fails closed on overflow and ambiguous strict values.|
|Posting integrity|#20 · #21 at 12bebcf. [ADR 004](docs/adr/004-posting.md) and TestPostingPrivileges cover permissions and atomicity.|
|Recovery|#5 · #22 at a8ca387. [Operations](docs/OPERATIONS.md) records the client-visible recovery and lost freeze.|
|Delivery capacity|#23 · #24 at bfe8153. [ADR 003](docs/adr/003-delivery.md) records throughput and lease tails.|
|Quarantine|#26 · #28 at c36b8d8. TestAWSWorker covers reversed DLQ order, conflicts and lost ACK.|
|Credential rotation|#27 · #29 at d7f5cdb. TestRotationWhileWaiting rechecks access before replay.|

Keep contract alignment, stronger ingress controls and externally trusted
provenance as follow-ups. See the [portfolio](docs/PORTFOLIO.md) for a demo.

## Phase gates

|Phase|Milestone|Days|Issue and evidence at review|Remaining gate|
|---|---|---|---|---|
|0|M1 P0|1|#1 closed · [#10](https://github.com/SteveKO00/ledger-guard/pull/10)|Revalidate access, branch safety and recovery at every handoff.|
|1|M1 P0|1–5|#1 closed · `38d78c5`|Keep clean PostgreSQL bootstrap, API success and denial, schema and CI green.|
|2|M2 P0|6–10|#2 closed · [#11](https://github.com/SteveKO00/ledger-guard/pull/11) · `42313e8`|Preserve concurrency, authorization, reversal, audit and reconciliation while addressing P0-A/B.|
|3|M3 P0|11–13|#3 closed · [#12](https://github.com/SteveKO00/ledger-guard/pull/12) · `006c714`|Retain SQS, S3, DLQ and recovery tests. Extend redrive evidence under P1.|
|4|M3 P0|14–15|#4 closed · [#13](https://github.com/SteveKO00/ledger-guard/pull/13) · `931de41`|Repeat chaos, security, threat review and policy checks on changed boundaries.|
|5|M4 P1|16–21|#5 closed, #14 and #22 merged|Repeat recovery and alert checks after schema or dashboard changes.|
|6|M5 P1|22–26|[Infrastructure #15](https://github.com/SteveKO00/ledger-guard/pull/15)|See [GitOps ADR](docs/adr/005-gitops.md) and #6 for exact run evidence.|
|7|M6 P1|27–29|[Lab #25](https://github.com/SteveKO00/ledger-guard/pull/25) at d56c632, CI 52095287653 passed|Keep branch isolated. [ADR 006](docs/adr/006-reconciliation.md) records the architecture decision.|
|8|M6 P1|30|#8 report and demo|Verify report PR and dev jobs. Keep branding and deployment claims limited to the local lab.|

## Business scope and deferrals

#9 tracks accounts, login, simulated funding and withdrawals, transfers,
history, reversal, rule-based anomaly checks, freeze, daily reconciliation,
operator, admin, auditor and maker-checker. The lab has transfers, restricted
reversals, reconciliation and key-based roles. A fixture or a database column
alone does not complete a user workflow. Carry gaps into the next milestone.
Defer Kafka, alternate stores, sagas, CQRS, event sourcing, mesh, SIEM, Vault
and ML until P0/P1 gates pass and a measured need exists.
First #9 implementation slice: #31 audited, paginated source-owner history.
Second #9 slice: #33 closed-day evidence. See [ADR 007](docs/adr/007-day-checks.md).
Third #9 slice: #35 maker-checker for wallet controls, see [ADR 008](docs/adr/008-wallet-controls.md).

## Phase 9 · Fintech business completion

Parent #9 closed after verified Phase 9 completion. Historical baseline: #35 closed, #36 merged at ca9d64f,
dev push CI 52208444349 passed. #8 lab tag remains open.

|Phase|Priority|Issue|Gate|
|---|---|---|---|
|9.1 Identity and sessions|P0|#37 closed; dev 3399d70 verified|Registration, login, logout, rotation, role/ownership checks, lifecycle, pre-auth limits, audit and security regression|
|9.2 Simulated clearing|P0|#39 closed; dev 546d7b8 verified|Atomic balanced deposit/withdrawal, approval, idempotency, reversal and reconciliation|
|9.3 Fraud and risk|P1|#41 closed; dev d064e74 verified|Explainable rules, velocity, review queue, freeze workflow and false-positive tests|
|9.4 Automated reconciliation|P1|#43 closed; dev 88287aa verified|UTC cutoff, late commits, retry, immutable observations and escalation|
|9.5 Admin dashboard|P1|#45 closed; dev e670e28 verified|Role-scoped approvals, risk, audit, reconciliation and health|
|9.6 Customer wallet|P1|#47 closed; dev 20482d3 verified|Responsive browser workflows backed by actual lab API and PostgreSQL|
|9.7 End-to-end validation|P0|#49 closed; dev b8fcff4 verified|Security, concurrency, recovery, financial integrity, supply chain and reproducible demo|

No production claims. No new infrastructure without measured need.

Final business acceptance: PR #50, dev b8fcff4, CI 53066615131.
#51 synchronizes final evidence; #8 remains open for its separate tag and
demo gates. #25 remains isolated. See [final validation](docs/FINAL_VALIDATION.md).

## Phase 10 · isolated portfolio

Follow the [P0/P1 plan and cutover gates](docs/PHASE_10.md) for #8.
No production claim. The hosted durability gate requires a real instance replacement.
