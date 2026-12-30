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

Scanner slice: one durable cyclic keyset cursor serialized by row lock,
100 sources per call, separate worker lane every five seconds with four-second
deadline. Revisit old sources after wrap; late events may add a higher score
observation, never overwrite the prior alert or disposition. Deduplicate
source/policy/score. Admin-only review records false_positive or escalate;
matching same-reviewer replay is a no-op, conflicting disposition denied.
No wallet mutation. Row limit bounds processed sources, not query work;
full-history scan cost and backlog latency must be measured. HTTP and freeze
linkage remain pending. Stop worker lane to roll back observation; retain data.

HTTP slice: admin/auditor list at most 20 observations per page, exact
credential checked with mandatory audit in one SQL call. Admin-only review
and immutable alert-to-freeze-request link. Link requires escalated review,
same wallet and existing owner-made freeze instruction; does not create or
approve it. Existing wallet_control remains authoritative. This deliberately
requires owner participation; admin-initiated investigation freeze is deferred.

Investigation slice supersedes owner-only restriction for escalated alerts:
separate lg_investigation role, immutable request and independent admin
review, wallet control version, 15-minute expiry, exact checker credential,
atomic audit/outbox. No direct balance mutation. Existing owner freeze
workflow remains unchanged. Restore regression includes risk review replay.
Maker legacy credential rotation/version binding and scan benchmark remain
review items. New CI pending.

Hosted recovery at 2a38f34, CI 52422587577: SQL 0.513s, ready 0.584s,
fresh write 1.136s, snapshot age 0.066s, risk review replay=1, drift=0.
Investigation requests now bind a monotonic legacy admin authority epoch;
client row locks serialize key/role/active changes against decisions. A
restored old key does not restore the epoch. Registered admin sessions are
not enabled. Profile measures two 100-source batches on 200 synthetic
balanced transfers, not production throughput. New CI pending.

Accepted for synthetic lab at d064e74, dev CI 52437278073 passed. Dev scan
200 sources in 45.849ms (4362.1/s), recovery risk replay=1 and drift=0.
Scale and independent review remain unverified.
