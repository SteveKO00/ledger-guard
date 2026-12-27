# Ledger Guard architecture review

**Decision · Keep the Go modular monolith and PostgreSQL. Fix two integrity gaps before adding infrastructure or wallet operations.** The lab already demonstrates real failure handling. The main risk is the gap between what the normal API path does and what configuration or database permissions allow.

Reviewed on 2026-12-27 for [#16](https://github.com/SteveKO00/ledger-guard/issues/16) against [dev at af8c93a](https://github.com/SteveKO00/ledger-guard/tree/af8c93a91a3d9c418202d3bd89e59c9f117e41bf), architecture 1. This is a documentation review of a single-user, synthetic VND lab. Findings are recommendations. No runtime fix, additional phase, deployment or release is included.

|Priority|Decision rule|Next action|
|---|---|---|
|P0|An invalid configuration permits a write, or a runtime role can break financial integrity.|Fail closed at startup, then constrain the posting boundary. Require negative tests before expansion.|
|P1|A failure can mislead operators, lose recovery evidence or block reliable delivery.|Finish recovery evidence and address one failure mode per PR. Keep infrastructure and service experiments separate.|
|P2|A maintainability or presentation improvement with no immediate integrity impact.|Schedule after measured needs or while editing the affected module.|

## System and transaction boundary

```mermaid
flowchart TD
    C["Lab client"] --> H["Go HTTP API"]
    H --> A["Authenticate and validate"]
    A --> T["PostgreSQL transaction"]
    T --> L["Lock key, then wallets in UUID order"]
    L --> R{"Authorized replay?"}
    R -->|Yes| P["Return stored result"]
    R -->|New| D{"Rate, health and business policy"}
    D -->|Post| E["Balances and two immutable entries"]
    D -->|Business denial| F["Final denial"]
    E --> W["Result, audit and per-target outbox"]
    F --> W
    W --> K["Commit"]
    K --> O["Worker leases committed rows"]
    O --> S["S3 audit objects"]
    O --> Q["SQS transfer events"]
    Q --> I["Commit inbox and projection, then ACK"]
```

The diagram follows valid authorized requests. Authentication and schema rejects use a separate sanitized audit transaction. A key mismatch returns 409. Rate or destination failures record a denial without reserving a final result. A mandatory audit failure aborts a posting. Losing the response after commit requires retrying the same key.

**What to preserve.** [Store.Apply](../internal/adapters/postgres.go) takes a transaction-scoped advisory lock for client, operation and key digest, then [locks wallets in a consistent order](https://www.postgresql.org/docs/17/explicit-locking.html). Authorization precedes replay. A fingerprint over the parsed request and original transfer ID distinguishes a retry from a changed instruction. The unique database key remains the final duplicate guard. A replay releases the wallet row locks and advisory lock through deferred rollback. Signed integer VND, nonnegative balances, overflow checks, deferred leg validation, immutable transfers and unique linked reversals are appropriate for this scope. The API never calls AWS inside the transaction.

**Why two locks matter.** Requests sharing a key serialize before reading the saved decision. Different keys bypass that lock, so the second writer must read the updated balance after the first releases the wallet row. At the normal [PostgreSQL READ COMMITTED setting](https://www.postgresql.org/docs/17/transaction-iso.html), a plain read followed by a separate update would not give the same protection. Opposite-direction transfers acquire both rows in the same order. A hot wallet and the per-client rate row still serialize traffic. Measure lock wait and pool saturation before raising the current 25-connection cap per process. Treat an ambiguous commit as an unknown outcome. Look up or retry the same instruction with the same key.

**Delivery guarantee.** The worker claims one row per target with a 15-second lease and a fresh token. A stale completion cannot mark another worker’s claim as sent. A crash between send and mark can still produce duplicates. The stable S3 key and transactional SQS inbox limit the effects. Strict mode checks two stored health observations newer than ten seconds. A successful probe cannot guarantee the next delivery will succeed.

**Where the design stops.** [The ledger package](../internal/ledger/model.go) mainly handles parsing and identifiers. SQL, decision sequencing, event construction and HTTP result codes share one adapter. Keep one transaction owner. Extract a pure posting decision and typed outcomes when changing this path, with HTTP status mapping at the edge. Avoid a generic repository layer or a second database for commands. Authorization currently permits an ordinary transfer to an eligible destination owned by another client, but reversal requires both wallets under one owner. Decide how an authorized cross-owner correction should work before exposing it. Never expand debit permission just to make a reversal succeed.

## P0 · Corrections before further implementation

### A. Startup can silently relax policy

**Observed.** [cmd/api/main.go](../cmd/api/main.go) discards both integer conversion errors. A positive [ParseInt overflow](https://pkg.go.dev/strconv#ParseInt) returns the upper bound with an error. [Config.Valid](../internal/policy/policy.go) accepts the positive result. Only the literal `1` selects strict mode. [The launch script](../scripts/profile.sh) also replaces limit and RPM values, so handler-only tests do not exercise this boundary.

|Disposable process probe|Actual result at the reviewed SHA|Required result|
|---|---|---|
|`LG_LIMIT=9223372036854775808`, 600,000 VND, valid version and RPM|201 POSTED|Reject configuration before listening|
|`LG_STRICT=true`, empty health table, fresh one-VND instruction|201 POSTED|Reject unknown syntax or support it explicitly as strict|
|`LG_STRICT=1`, same health conditions, fresh key|503 DESTINATION_UNAVAILABLE|Keep this behavior|
|Normal demo with 500,000 VND limit, 600,000 VND request|403 LIMIT_EXCEEDED|Keep this behavior|

**Smallest fix.** Parse configuration once, propagate errors, define supported values and safe defaults explicitly and validate positive bounds. Keep intentional lab defaults in one place. Distinguish an absent optional switch from invalid input. Emit only a safe field name on error. The audit policy identifier must distinguish materially different configurations.

**Acceptance.** Table-test missing, zero, negative, malformed, over-range and valid values for both numeric settings and strict mode. Exercise the built API with a disposable fixture. Invalid settings must exit before either listener opens and leave no transfer, entry or outbox side effect. Keep the two demo cases, stale-health denial, authorized replay and recovery green. Roll back by reverting the parser change and using only verified launch values until repaired.

### B. The database can accept a balance without its posting

**Observed.** [Migration 001](../migrations/001.sql) validates batches when entries or transfers are inserted. It grants `lg_api` direct balance updates and entry inserts. A disposable transaction using that role changed one wallet by one VND without inserting entries. Forcing all deferred checks to run succeeded. The drift view changed from zero rows to one and returned to zero after rollback. This was a role-level check, with no evidence of an HTTP request causing that change.

**Consequence.** Balanced legs protect batches that exist. There is no [deferred check](https://www.postgresql.org/docs/17/sql-createtrigger.html) initiated by a standalone balance change. The API role can also create opening-style batches. A future faulty writer could change spendable balances without the intended posting, audit or event.

**Smallest fix.** In a forward migration, move balance mutation to one narrow posting routine or an entry-driven trigger. Revoke direct balance updates and runtime opening-entry privileges. Keep fixture funding owner-only. Use a dedicated non-login owner, fixed trusted search path and explicit execute grants if elevated routine privileges are needed. Preserve UUID lock order and the existing transaction for result, audit and outbox. In PostgreSQL, [FOR UPDATE requires update privileges](https://www.postgresql.org/docs/17/sql-select.html) on at least one column of the locked table. Move the ordered lock into the narrow routine as well, then retest replay and denial with the restricted role. Avoid summing a wallet's entire history on every write.

**Acceptance.** Prove that a runtime role cannot change a balance alone, invent an opening, omit or misdirect a leg, change an entry, or post without required evidence. Force constraints at commit, including reversal and competing debits. Verify zero drift and no partial effects on failure. Rehearse migration on a restored fixture, compare totals before and after, stop writers on mismatch and retain evidence. Never rewrite posted history to repair drift.

## P1 · Reliability, security and operations

|Finding and evidence|Small change and proof of completion|
|---|---|
|**Replay, revocation and admission.** Authorization checks the current owner and active role, but authentication happens before the transaction. Key rotation during a wait is untested. Replays and conflicts take wallet locks before rate limiting. GET, early denials and replays are outside the new-write budget.|Document the exact 30/minute scope. Test rotation while a request waits, reversed wallet order, simultaneous distinct keys near the limit, 409 after normalization and reads during strict outage. If immediate revocation is required, recheck credential version inside the same decision. Bound pre-auth work separately before shared access.|
|**Worker capacity.** [The loop](../cmd/worker/main.go) takes one S3 row, one SQS row and one receive per 200 ms tick, sequentially. Its ideal ceiling is about five each per second. At 25 sustained successful posts/s, each target can accumulate at least 20 rows/s before latency. Denials add S3 work. A slow destination can also delay health probes.|Measure ingress, delivered rate, oldest age by target, consumer lag and drain time for a sustained test. Try bounded batches per target with existing lease fencing, probe deadlines and backpressure. Require a stable backlog under the chosen load and a measured return to baseline after outage. Keep 25/s a target.|
|**Poison events and redrive.** [Project and Redrive](../internal/outbox/worker.go) deduplicate by event ID. A different ID for an existing transfer can repeatedly fail the projection primary key. The malformed-message path stores only a digest. Redrive accepts the next correctly shaped rejection and any valid replacement. [The test](../tests/aws_test.go) replays an unrelated prior event.|Keep a safe quarantine ID and explicit linkage to reviewed source evidence. Refuse mismatches without ACK. Bound retries for schema-valid permanent failures. Exercise two outstanding rejections in reverse order, altered duplicate content, ACK failure after commit and dead-row recovery. Prove one projection and unchanged ledger.|
|**Audit, identity and privilege.** [Audit records](../internal/audit/audit.go) mint a new request ID and hardcode a version. [Telemetry](../internal/transport/telemetry.go) creates an unrelated trace. The worker has table-wide outbox UPDATE, including payload. The single-user lab shares a credential directory. DB unavailability can prevent all durable audit.|Generate a safe request reference once, propagate it across decision and trace without using it as a metric label. Restrict worker UPDATE to delivery state. Separate runtime files from owner credentials. Check log, queue, error, audit and metric canaries, including failures. Test immutable event content and alert on unrecordable decisions.|
|**Observability and recovery.** [Metrics](../internal/transport/http.go) mix GET, POST and reversal. A replayed denial counts again. An all-history aggregate runs on each scrape. The [smoke test](../scripts/observe.sh) uses an ephemeral HTTP listener for TestSignals while Prometheus targets 9091. It verifies dashboards, collector output and Loki, without proving the real scrape or alerts.|Use a finite operation/outcome set and separate attempts from decisions. Check a live Prometheus target and a measured counter delta. Exercise a real alert and its recovery. Scope backlog queries to pending rows. Restore and verify IDs, per-wallet sums, replay and the first successful request, beyond aggregate counts.|
|**CI and trust.** [CI](../.github/workflows/ci.yml) pins checkout and Go setup, requests read-only contents, runs race, emulator, security and recovery jobs. [Security checks](../scripts/security.sh) run the actual UID but inject constant privilege and volume fields into the policy input. A generated SBOM alone gives no producer verification. GitHub returned no active protection for dev or repository rulesets at review time.|Check the actual intended runtime configuration. Preserve redaction and fixture denials. Tie an SBOM and verified provenance to the built digest before distribution. Recommend [required checks](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches) and a fresh base check. No settings changed. Test the merged tree when the base advances.|
|**GitOps experiment.** [PR #15](https://github.com/SteveKO00/ledger-guard/pull/15) is separate from dev. [Infrastructure job](https://github.com/SteveKO00/ledger-guard/actions/runs/52069646983/job/161001274966) passed the Terraform lifecycle. K3s reported Ready at 15 s, then the first loopback readiness read reset. The root cause is unknown.|Capture bounded, sanitized container state, API readiness and restart counts before cleanup. Require three consecutive successful probes with a deadline. Repeat comparable cold and warm samples for both engines. Prove policy denial, Git rollback and provenance separately from marker self-healing. Keep the PR open until verified.|

**Order within P1.** Finish the #5 recovery evidence, observe delivery lag with sustained ingress, then address capacity and redrive. Check privileges with the affected change. Treat cluster readiness and artifact verification as #6 gates. If a worker change regresses delivery, stop new consumers, preserve outbox and inbox rows, restore the prior worker, wait for leases and verify drain without duplicate projections.

## P2 · Technical debt and scope

- Align [OpenAPI](../schemas/openapi.yaml) and [request schema](../schemas/transfer.v1.json) with exact JSON parsing, lowercase UUIDs, duplicate-key rejection, reversal errors, replay headers and admin access. Add contract fixtures for both accepted and rejected requests. Keep one source for seed values.
- Keep the small [local adapter](../internal/adapters/localaws/client.go) while the closed endpoint, isolated CA, generated credentials and no-redirect checks pass. Revisit a full SDK only when protocol maintenance exceeds the value of this limited surface.
- Publish a five-minute evidence walkthrough after the P0 fixes. Defer extra stores, Kafka, a service mesh and ML until a named bottleneck has a repeatable measurement. No additional controller is needed for the review.

## Measurements and evidence limits

Reviewed on Linux amd64 with Go 1.26.12, PostgreSQL 17.12 and local AWS Emulator 1.0.1406. [Baseline CI](https://github.com/SteveKO00/ledger-guard/actions/runs/52069447462) passed. Docker was unavailable in the review workspace. Image and stack claims rely on the hosted run.

|Check|Observed evidence|Limit|
|---|---|---|
|`go vet ./...`, `make demo` and `make test`|PASS. Clean checkout repeated both demo and race tests. A/B ended at 800,000/300,000 VND, two balanced posting legs, one posted event and two audits.|Only synthetic fixtures.|
|`make chaos` and `bash scripts/security.sh source`|PASS. Included 20 concurrent requests, contention, rollback, retry, S3/SQS round trips, lease recovery, outage tests, source scans and policy fixtures.|DBDown closes the client pool. LostReply discards a received response. Neither injects a real host failure.|
|Internal coverage with emulator enabled|`go tool cover -func` reported 80.2% total, 82.7% Apply, 57.1% Decide, 63.6% Redrive and 12.5% observe.|Statement coverage of `./internal/...` only. The CLI startup parser was outside this measurement.|
|`make drill`|0.167 s to verified SQL state. Snapshot age at injected fault 0.117 s. One subsequent freeze absent, zero drift.|One snapshot and one deliberate change. No service failover, RPO guarantee or multi-zone test.|
|`make load`|100 one-VND posts, four clients sharing a pair with the rate budget raised. Zero errors, p50 13.66 ms, p95 25.17 ms, p99 44.65 ms, 251.99 TPS and 4,334,344 bytes allocated.|API plus DB only. The [previous run](OPERATIONS.md) measured 78.62 TPS and p95 70.96 ms. Different runs of the same code cannot establish a speedup. No steady-state capacity claim.|

For reproducible coverage after installing the emulator, use the repository root and its pinned executable on PATH.

```sh
export PATH="$PWD/.lab/emulator/opt/aws-emulator/bin:$PATH"
scripts/aws.sh scripts/pg.sh env LG_AWS_TEST=1 go test -count=1 -coverpkg=./internal/... -coverprofile=coverage.out ./tests
go tool cover -func=coverage.out
```

**Capacity assumptions.** At 5 average writes/s and two reads per write, estimate 15 QPS and 157.68 million writes/year. At 3 KiB/write that is about 451 GiB before WAL, replicas and indexes. A 500 GiB volume leaves little margin for unbounded idempotency, inbox, audit and outbox retention. Measure bytes per posting, archive completed deliveries and define a replay horizon before purging any key. The [illustrative $342/month model](OPERATIONS.md) excludes backups, traffic and monitoring. These are hypothetical inputs. A real availability claim requires a tested standby, recovery to a chosen point in time and verification of replay after promotion.

## Roadmap and portfolio assessment

The [roadmap](../ROADMAP.md) is coherent through Phase 5. Its 30-day calendar is an ordering aid. Cluster selection and service decomposition are experiments with separate evidence requirements. Keep the wallet monolith as the reference. A previous isolated 40-request sample per mode recorded 30.71 versus 28.51 end-to-end transfers/s and 154.39 versus 230.60 ms for the second drain. The standalone result includes process startup. It had a lower API p95 but higher CPU time. This was local evidence only, without a published experiment head or CI. Repeat it before deciding. Defer the unfinished #9 workflows explicitly.

|Interview question|Evidence to show|What a convincing answer must explain|
|---|---|---|
|What stops two different keys from overspending a wallet?|[Replay and contention tests](../tests/integrity_test.go)|Trace the two lock orders, unique decision and rollback path. Distinguish a duplicate instruction from concurrent spending.|
|What if the worker dies after send?|[Emulator recovery test](../tests/aws_test.go) and [ADR 003](adr/003-delivery.md)|Explain lease expiry, fencing, stable event ID, commit before ACK and the remaining redrive gap.|
|Why retain the monolith?|The load table, worker loop and isolated sample above|Separate API latency from settled throughput, name the actual bottleneck and specify evidence that would justify changing the design.|
|Does zero drift prove recovery?|[Restore drill](../scripts/drill.py)|Explain the missing freeze, client-visible recovery, replay state, WAL and residual data loss.|

The strongest portfolio evidence is a repeatable failure, a bounded correction and a regression test. Show what remains unverified. Passing lab CI does not establish production fitness, certification or individual proficiency.
