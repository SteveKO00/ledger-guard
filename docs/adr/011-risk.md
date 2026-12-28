# ADR 011 · Proposed · Explainable risk observation (#41)

Derive deterministic observations from committed transfer and approved clearing
records. No caller-supplied scores, external services or ML. Lab v1 rules:
amount >= 400000 VND adds 60 points; at least three source-wallet postings
within the trailing five-minute event-time window adds 40. These are
synthetic policy choices, not calibrated fraud probabilities. A score
above zero creates an immutable deduplicated alert and S3 audit evidence
in one transaction. No balance or freeze mutation. Only the worker role
may execute observation. Equal timestamps use a stable source-kind/UUID
tie-break. Transfer uses source wallet; clearing uses the affected wallet.

Initial slice: callable database observer, no scheduler or review endpoint.
Late committed events can change velocity; design a bounded rescan and
append-only revised observations before acceptance. Add independent review,
false-positive disposition and existing maker-checker freeze linkage.
Measure scan cost and false positives; no production claims.

Rollback: stop observer invocation and retain alerts/evidence. Existing ledger
and wallet controls remain authoritative. Never delete alerts or auto-freeze.
