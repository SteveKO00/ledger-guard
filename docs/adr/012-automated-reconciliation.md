# ADR 012 · Proposed · Automated closed-day reconciliation (#43)

Reuse check_day and its immutable balanced transfer/clearing observations.
A singleton durable schedule row serializes one closed UTC day per tick.
Initialize at yesterday on migration, catch up missed days in order, then
revisit seven recent closed days once per UTC day. No permanent day seal.
Older late postings require an explicit historical check. No auto repair.
Worker lane runs every minute with an eight-second deadline. Failed check
subtransaction records RETRY and bounded exponential backoff; failure of
audit/outbox rolls back the whole tick, so cursor does not advance.
Discrepancy retains failed evidence and emits S3 audit outbox plus worker
warning; successful later checks never erase a failure. Database loss or
cancellation cannot guarantee durable retry evidence but cursor is unchanged.
No new infrastructure. Rollback stops the scheduler lane and retains evidence.
Initial tests cover catch-up, idle, drift, retry/backoff, recovery of retry
and API denial. Concurrent workers, late commit, restore, listing and
performance remain required before acceptance.

Initial scheduler CI 52490381658 passed both jobs. Added keyset listing
for admin/auditor, exact decimal VND strings, mandatory read audit, BUSY
lock regression, late commit revision, UTC open-day denial, outbox rollback
and snapshot/restore checks. New hosted validation pending.
