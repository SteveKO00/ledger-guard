# ADR 010 · Proposed · Simulated clearing (#39)

Use immutable maker instructions and independent admin decisions. Bind
wallet and identity versions, direction, amount and request UUID. Amounts
are integer VND; initial per-instruction cap is 500000, a lab policy target
not a measured capacity. No real funds or external rails.

Migration 007 introduces instruction storage only. No posting privileges,
HTTP route or balance mutation is enabled. Subsequent slices must implement
locked authorization, independent review, a balanced clearing batch with an
explicit clearing counter-leg, deferred integrity checks, replay and reversal.
Existing opening equity and transfer invariants must remain unchanged.
Evaluate a dedicated clearing event model against existing worker contracts
before granting posting authority. Audit and outbox commit atomically.

Rollback: stop clearing entry points, retain immutable evidence, never edit
balances or delete committed postings. Compensate through approved inverse
postings after that functionality is implemented. No deployment claim.

Database slice uses the existing entries table with NULL external clearing
counter-leg, distinguished from opening equity by immutable request UUID.
A non-login lg_clearing role owns the command; exact credential and maker
version are rechecked under wallet lock. Approval and two legs commit with
balance and S3 audit outbox. Repeated matching decisions return the same
result without posting again. Daily check and worker projection integration,
reversals, HTTP and further concurrency/rollback tests remain pending.

HTTP slice: POST /v1/clearing/{wallet}/{request}/{decision} accepts exactly
one existing credential mechanism and strict JSON direction/amount_vnd.
Amount is a canonical decimal string to avoid JSON number precision loss;
1..500000 VND. Request UUID binds the tuple, including on review. Concurrent
approval replay regression asserts one review, two legs and zero drift.
Reversal and shared admission are not implemented in this slice.

Compensation is an independently approved inverse instruction linked to an
approved original, never a reversal of a reversal. Unique immutable successful
link prevents duplicate compensation; wallet locking serializes competing
approvals. A fixed 30/minute per-actor clearing budget bounds new commands;
completed matching replays bypass it. Daily checks include approved clearing
batches using approval audit timestamps, not request creation. New CI pending;
separate day-check and recovery regressions remain required.

Regression slice adds competing reversal approvals, insufficient funds,
frozen/unfrozen wallet version invalidation, maker lock/unlock, outbox
permission failure rollback, closed-day approval timestamp evidence and
restore replay of compensated clearing. Hosted validation pending.

Hosted recovery at f4004c8 (52305168470): SQL 0.309s, ready 0.382s,
fresh write 0.824s, snapshot age 0.061s, reversal replay=1, drift=0.
Single disposable fixture, not a production SLO. Final review requires
expiry recheck after maker lock acquisition; regression added. New CI pending.

Accepted for synthetic lab: #40 merged at 546d7b8, dev CI 52325786529 passed.
Recovery replay and zero drift verified; local execution and independent
review not verified, clearing SQS projection deferred.
