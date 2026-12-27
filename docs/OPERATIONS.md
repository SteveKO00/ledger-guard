# Lab operations · architecture 1

Run make observability on a dedicated Linux Docker host. Use LG_OBSERVE=1
make serve in another terminal. The lab binds only to loopback. Leave
Codespaces ports private. Open /admin on 8080 for counts. Use the temporary
auditor.key from the fixture directory. The dashboard clears its input and
does not persist credentials. Operators cannot view global counts. Auditors
cannot transfer money. Admins can see counts and operate only their wallets.
This is key-based RBAC. There is no identity provider or dual approval yet.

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
