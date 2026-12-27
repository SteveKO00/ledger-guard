# Reconciliation experiment · branch only

Run make emulator followed by make compare on Linux amd64. Both modes make
40 one-VND transfers through the same HTTP API in two batches of 20.
Each posting is relayed to a local SQS queue. Pause consumption for a
batch, then drain. In-process mode uses the worker database role. The
standalone executable uses a different PostgreSQL database and the lg_reader
role with only read model grants. It must fail to connect to ledger and
succeed against readmodel before consuming. No API, worker or owner key is
passed to this process. Host-level sandboxing is outside this single-user lab.

|Observed metric|In process|Separate service|
|---|---:|---:|
|API p95 ms|24.18|18.70|
|End-to-end transfers/s|30.71|28.51|
|Errors|0|0|
|Projection lag p95 ms|501.01|509.02|
|Second batch drain ms|154.39|230.60|
|Process CPU ms|383.5|562.4|
|Parent peak RSS KiB|36484|36484|
|Child peak RSS KiB|0|15676|

Single paired run. CPU excludes PostgreSQL and emulator. Peak RSS is the
process high-water mark and is not additive. Lag includes the deliberate
pause. The second drain includes startup for the standalone process.
Do not infer causal improvement from API p95. Keep the default monolith.
Rollback by stopping the disposable experiment. No ledger schema change.

## Recovered experiment on the #22 tree · 2026-12-27

Three paired runs per mode using make lab and two make compare invocations.
40 transfers per mode per run, zero errors and zero drift. Each row reports
medians of the three run-level metrics. p95 values are not pooled.

|Mode|API p95 ms|Settled/s|Lag p95 ms|Second drain ms|CPU ms|Parent peak KiB|Child peak KiB|
|---|---:|---:|---:|---:|---:|---:|---:|
|In process|7.84|98.58|124.39|45.81|178.7|35340|0|
|Service|6.67|90.53|138.00|77.18|197.1|35340|15572|

The API timing varied. The separate process had lower throughput and
slower drain in all three pairs. Same host, fixed order and short runs.
The test exercises SQS only. Do not extrapolate to independent scaling.
