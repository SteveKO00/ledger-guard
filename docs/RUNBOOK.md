# Operations · synthetic data only

## Possible key exposure

Stop the affected client. Disable its clients.active flag using the lab
owner. Identify the actor by digest, never by printing the key. Inspect
decision counts, revoke any affected credentials, rotate locally, retest
401 on the old credential and verify ownership before reactivation. Preserve
sanitized evidence. Recreate the disposable fixture if needed.

## Duplicate transfer report

Suspend the caller. Compare client, operation, digest and fingerprint counts
in idempotency. Join transfers to entries by transfer_id and group by ID.
Expect two legs and zero sum per transfer. Compare inbox duplicates by event,
then check drift. Reproduce with make chaos CASE=duplicate and CASE=race.
For a real extra posting in the lab, use a reviewed linked compensating
transfer once. Keep the original rows. Verify drift and replay before restart.

## Delivery backlog

Inspect lg_backlog, lg_oldest_seconds, lg_dead, lg_pending_retries and health.
Check the local CA and endpoints, then bucket and queue existence. Stop the
worker before modifying dead items. Repair the destination, review each event
ID and retry a bounded set. Replay only the reviewed, source-linked outbox payload for rejected
events. Confirm zero outstanding rows, one projection per transfer, matching
S3 keys and zero drift. Strict mode remains unavailable while either probe is
negative or stale. Keep read access during recovery. Exercise make aws-test.

## Lab incident record · missing SQS queue

T0 injected a missing queue, default admission persisted a transfer. T1 the
probe closed strict admission while a replay still worked. T2 restoring the
queue left one pending item. A missing-queue HTTP 400 was misclassified as
permanent. T3 classified known transient SQS codes before the general 4xx
rule. T4 reran both outage cases on the emulator. SQL confirmed zero pending
events, no missing projections and zero drift. Times are relative stages.
This was a controlled drill. Retain a regression test for the backlog.

## Identity restore (#37)

Stop API writers before restoring a private snapshot. Compare identity,
session and approval records without printing their contents. Before
reopening access, revoke all restored unrevoked sessions using the audited
identity_logout routine as the trusted database owner. Reconcile password
rotation and lock/disable changes after the snapshot against trusted evidence;
if unavailable keep access closed. Run make drill in the disposable lab.
