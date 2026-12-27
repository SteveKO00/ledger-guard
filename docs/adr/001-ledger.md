# ADR 001 · Accepted · architecture 1

Use Go with net/http, database/sql and pinned lib/pq. This keeps the binary
small and the SQL visible. Put transfer consistency in one PostgreSQL
transaction. Row locks serialize hot wallets. Advisory key locks also protect
concurrent requests for disjoint wallets sharing a key. A digest collision
would add contention. The unique constraint remains authoritative. Use
append-only audit and an outbox to isolate downstream failure. Delivery can
repeat. This trades cross-service atomicity for local recovery. Retention
grows storage. Review pruning only with a replay horizon and archive plan.
Rollback by reverting the feature PR and retaining the original DB for
inspection. Use a fresh lab cluster to replay the previous schema.
