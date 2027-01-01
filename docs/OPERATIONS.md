# Lab operations · architecture 1

Run make observability on a dedicated Linux Docker host. Use LG_OBSERVE=1
make serve in another terminal. The lab binds only to loopback. Leave
Codespaces ports private. Open /admin on 8080 for counts. Use the temporary
auditor.key from the fixture directory. The dashboard clears its input and
does not persist credentials. Operators cannot view global counts. Auditors
cannot transfer money. Admins can see counts and operate only their wallets.
This is key-based RBAC. There is no external identity provider; simulated maker-checker approval is implemented.

Grafana on 3000 offers a local Viewer dashboard. Prometheus scrapes 9091.
Loki on 3100 receives status and random trace IDs. The OTLP HTTP receiver on
4318 exports trace counts to the collector debug sink. Export is best-effort
with eight slots. A saturated sink drops telemetry, never the durable audit.
Anonymous viewing and host networking are for an isolated lab only. Stop
with make down. No persistent telemetry or tracing backend is configured.

## Targets and evidence

Target 99.5% of transfer requests without 503 per rolling 30 days and
p95 under 250 ms at 25 writes/s. Observe 1 - rate(lg_unavailable_total[5m])
/ rate(lg_seconds_count[5m]) when traffic is nonzero. Track dead deliveries,
missing scrape, audit failure and backlog age. Investigate every failed
audit. Delivery freshness target is 60 seconds only while a worker is running.

Controlled drill on Linux amd64, PostgreSQL 17.12 and Go 1.26.12. make drill
created a custom dump of one posting and one denial, then froze a wallet
after the snapshot and restored into a second database. Recovery to verified
SQL state took 0.272 s. Snapshot age at fault was 0.202 s. One freeze was
absent after recovery as expected. Dump size 28,742 bytes. Balance drift was
zero. No failover or application restart was measured. Snapshot-only recovery
loses newer decisions. Preserve WAL and test PITR before stronger objectives.

make load used four clients sharing one hot pair, 100 one-VND transfers and
a lab-only RPM override. 78.62 TPS, p50 42.83 ms, p95 70.96 ms, p99 201.57 ms,
zero errors, 4,477,856 bytes of total Go allocations. The earlier sequential
baseline differs in concurrency. Do not infer a performance improvement.
For sizing only, 5 average writes/s at 3 KiB per write implies 157,680,000
writes and about 451 GiB per year before indexes, WAL and replicas. Assume
two reads/write for 15 API QPS. A two-zone design needs tested failover,
idempotent replay and backup validation. A hypothetical monthly model using
two nodes at $0.05/hour, two DB nodes at $0.15/hour and 500 GiB at $0.10/GiB
is $342 at 730 hours. Inputs are assumptions. Excludes traffic, backup,
monitoring and tax. No cloud deployment or pricing quote.

## Issue #5 · recovery through the client

One Linux amd64 sample on Go 1.26.12 and PostgreSQL 17.12 with migration
002. Run make drill on free loopback ports 8080 and 9091. The incident is
an API stop immediately after a post-dump freeze. The original DB stays in
the disposable cluster under incident_source. Compare wallet IDs, balances,
leg sums, all entries, transfers, idempotency results, audit and outbox.
Refuse cutover on mismatch. Compare the freeze separately. A real recovery
must quarantine affected accounts and review changes after the cutoff
before accepting traffic.

|Elapsed from fault|Observed milestone|
|---|---|
|−0.094 s|Started logical snapshot. One later freeze was absent on restore.|
|0.222 s|Restored SQL and verified snapshot.|
|0.305 s|Restarted binary ready after local DB name swap.|
|0.522 s|Replayed approved and denied keys without mutations, then posted one fresh VND. Drift zero.|

This measures a same-host rehearsal with a prebuilt binary. It excludes
host provisioning, WAL recovery, investigation, operator approval and
downstream drain. Repeat before setting objectives. If verification fails,
stop traffic, retain both databases and investigate before switching back.

In make load the Go test process (client and API together, DB excluded)
used 215.715 ms CPU during 100 writes and peaked at 33,156 KiB RSS over
its lifetime. Four clients, one hot pair, no errors, 272.93 TPS, p50
13.26 ms, p95 21.31 ms and p99 48.51 ms. This short burst excludes delivery.

Use lg_attempts_total by operation and outcome. Replayed denials increment
replay without increasing denial count. lg_pending_retries is a gauge over
unsent rows. In make observe-test the real 9091 handler must be scraped,
a posting must move the counter from 0 to 1 and injected dead rows must
fire LedgerDeliveryStalled. The fixture simulates drain to verify clearing.
This checks alert evaluation only. Never mark real records sent manually.

## Phase 9.6 verified baseline

Dev 20482d3, CI 53052841878: SQL restore 0.411 s, ready 0.483 s,
first fresh write 1.172 s, snapshot age 0.064 s, dump 180027 bytes,
customer_restore=1, drift=0. One post-snapshot freeze lost as designed.
Hot pair: 4 clients, 100 one-VND writes, zero errors, p50 5.700538 ms,
p95 10.609618 ms, p99 23.413152 ms, 583.22 TPS. Single hosted sample,
not sustained capacity, SLO attainment or a disaster recovery guarantee.

Phase 9.7 initial candidate 41a3ea1, CI 53055293259: hot pair 406.82 TPS,
p50 7.982706 ms, p95 17.893245 ms, p99 27.210939 ms, zero errors. Recovery
0.681 s SQL, 0.761 s ready, 1.693 s fresh write; drift zero. Variability
across hosted runs is expected. `make mixed-load` measures a paced 20-second
mixed scenario; new results pending.

## Final Phase 9 verified dev sample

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
