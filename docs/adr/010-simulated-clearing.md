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
