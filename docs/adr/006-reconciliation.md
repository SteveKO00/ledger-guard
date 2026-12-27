# ADR 006 · Keep reconciliation in the worker

## Decision

Keep a Go modular monolith, one PostgreSQL ledger and the asynchronous
worker. Retain the separate reconciliation process as an isolated experiment.
The worker can already queue during an outage. A second database adds a
restore order, credentials, schema evolution and deployment coordination.

## What changed in the trial

Both cases used the same posting API and local SQS. Each sent 40 one-VND
transfers in two batches, withheld consumption and then drained. Only the
consumer process and projection store changed. The service had to connect
to readmodel and fail to connect to ledger. Only the repository's [lab
branch](https://github.com/SteveKO00/ledger-guard/pull/25) contains that code.

|Sample|Mode|API p95 ms|Settled/s|Lag p95 ms|Second drain ms|CPU ms|Extra child peak KiB|
|---|---|---:|---:|---:|---:|---:|---:|
|Local median of three pairs|In process|7.84|98.58|124.39|45.81|178.7|0|
|Local median of three pairs|Service|6.67|90.53|138.00|77.18|197.1|15572|
|Hosted single pair|In process|2.61|179.11|72.69|28.45|92.9|0|
|Hosted single pair|Service|3.27|129.92|98.36|54.06|114.0|17068|

[Hosted job](https://github.com/SteveKO00/ledger-guard/actions/runs/52095287653/job/161083337273)
on d56c632, derived from a8ca387. Zero observed errors or drift. Parent
RSS high-water marks were 35,340 KiB locally (median) and 34,092 KiB on
the runner. Peaks are not additive. CPU excludes PostgreSQL and the emulator.
Local numbers are medians of separate runs, not percentiles from pooled samples.

The lower local service API p95 did not carry over to Actions. In all pairs,
the service drained more slowly and settled fewer transfers per second.
Startup is part of the service drain. Fixed order, small batches, a shared
host and no S3 drain limit inference. The harness calls delivery directly.
It predates the new scheduler and quarantine schema. Never deploy the lab
consumer against a newer schema without porting and retesting its contract.

## Reconsideration and rollback

Repeat in randomized order with a warm long-lived process if an independent
security boundary becomes mandatory or sustained traffic violates the
60-second freshness target despite adequate worker resources. Compare
recovery under partial failure and include both stores in the cost model.
Stop the disposable lab to roll back. No production cutover is proposed.
