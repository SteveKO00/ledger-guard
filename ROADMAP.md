# Delivery plan · architecture 1

Days are relative to kickoff. Advance when the evidence passes. Issues remain
open until a reviewed change reaches dev and required evidence is linked.

|Phase|Milestone|Days|Gate|
|---|---|---|---|
|0|M1 P0|1|#1 Access, workflow, recovery notes|
|1|M1 P0|1–5|#1 Fresh PostgreSQL, two HTTP cases, schema, CI|
|2|M2 P0|6–10|#2 Concurrency, authorization, reversal, audit and reconciliation|
|3|M3 P0|11–13|#3 Local SQS, S3, DLQ and recovery|
|4|M3 P0|14–15|#4 Chaos, signals, supply chain and threats|
|5|M4 P1|16–21|#5 Restore, incident, load, telemetry, dashboard and RBAC|
|6|M5 P1|22–26|#6 Terraform, measured cluster comparison and GitOps|
|7|M6 P1|27–29|#7 Separate read-only reconciliation service on feature/7-microservices-lab|
|8|M6 P1|30|#8 Evidence PR, demo, checklist and architecture decision|

#9 tracks accounts, login, simulated funding and withdrawals, transfers,
history, reversal, anomaly rules, freeze, daily reconciliation, operator,
admin, auditor and maker-checker. Carry gaps forward explicitly. Defer
Kafka, alternate stores, sagas, event sourcing, mesh, SIEM, Vault and ML
until P0/P1 exit gates have evidence.
