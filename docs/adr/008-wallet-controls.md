# ADR 008 · Independent approval for wallet controls

An active operator can request a state change for an owned wallet. A
different active admin must approve or reject the exact wallet, action
and request ID. The client generates a fresh lowercase UUID per request.
The lab uses an out-of-band handoff of this tuple. A reviewer must verify
the instruction independently. There is no approval inbox or MFA yet.

Run make serve and keep the seed directory private. The operator uses
client.env and the reviewer uses admin.key. Use POST with X-API-Key and
an empty body on these routes. Replace the placeholders with lab values.

- /v1/wallets/{wallet}/freeze/{request}/request returns 202 PENDING.
- /v1/wallets/{wallet}/freeze/{request}/approve returns 200 APPROVED.
- Use reject instead of approve to leave the wallet unchanged.
- Use unfreeze with a new request ID and a second review to restore writes.

A retry with the same maker and tuple returns its current request result.
A repeated identical review by the same checker returns the original
decision without applying it again. A conflicting decision returns 409.
A past APPROVED result describes the decision, not today's wallet state.
Pending requests expire after 15 minutes. Any wallet owner or freeze
transition invalidates outstanding requests, even after a change back.
Role and key checks occur after locking the wallet. The lab assumes a
trusted API and OS user. It does not isolate malicious database clients
that already possess API credentials. Use a separate ingress limit before
sharing this local-only control endpoint.

The database serializes reviews with transfers on the same account.
Only a non-login routine owner has the runtime privilege to update frozen.
Request and review rows are append-only. Their audit IDs link to sanitized
events and the S3 outbox. No balance or posting is written by this routine.
A frozen wallet blocks new postings in either direction. Authorized replay
remains possible. A denial stored under a prior key remains a denial.

Run make test and make chaos CASE=controls. Restore v5 with lg_controls
NOLOGIN provisioned alongside the other roles. For rollback stop control
traffic and disable the route, keep all frozen states and preserve requests,
reviews and event history. Never mass-unfreeze accounts on rollback.
