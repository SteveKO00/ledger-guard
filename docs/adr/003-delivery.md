# ADR 003 · At-least-once delivery · architecture 1

Use [AWS Emulator 1.0.1406](https://github.com/aws/aws-emulator/releases/tag/v1.0.1406)
on a dedicated loopback HTTPS port. Verify the official package digest,
use its temporary CA and generated credentials and disable telemetry.
Only the signer comes from the AWS SDK. No default endpoint or host credential
chain. Use make emulator once on Linux amd64. Run make aws-test. Database
tests alone cannot verify emulator compatibility.

Lease one record per target using SKIP LOCKED for 15 seconds. Each client
call times out after 3 seconds. Fence completion by lease token. Use a stable
event ID and an audit object key per ID, a new lease for retries, exponential
backoff capped at 64 seconds plus up to 255 ms jitter, and quarantine after
eight failed attempts or permanent errors. SQS can report missing queues and
throttling as HTTP 400. These are retryable. Alert on dead records. Review
the cause before resetting attempts through an operator transaction.

The consumer commits its unique inbox row with the projection before ACK.
Invalid messages go to a separate queue as a digest. Redrive requires
reviewed, valid replacement data. The lab test uses an already processed
event to prove that redrive cannot post money twice. Never replay audit into
the ledger. S3 holds daily aggregate reconciliation counts.

Probe bucket HEAD and queue attributes every three seconds in the worker
loop. Each negative probe blocks strict admission after its DB update. A
stalled loop ages out after ten seconds. One successful pair restores
admission. In-flight probes and external changes leave a detection window.
This is an admission policy, not a distributed commit. Default mode keeps
posting while PostgreSQL persists audit and outbox. Check backlog, oldest
age and dead rows after recovery. Stop the worker before rollback and retain
pending events. Restart the matching binary to drain them.

## #23 · bounded delivery

Use separate fixed loops for probes, reports, S3, SQS and the consumer.
Each delivery loop processes at most ten sequential calls per tick and
stops on empty or error. Claim one at a time to preserve lease duration.
Each call has a 10 s deadline below the 15 s lease. A cancelled call can
leave an unacknowledged message or lease until timeout. Retry by event ID.
For rollback stop the new worker, wait for leases and restart the previous
binary. Monitor lag and reduce ingress if drain cannot match traffic.

Run make delivery on a clean emulator. One 250-post, 10 s local race-enabled
trial at 25/s with a one-second worker pause measured ingress 25.08/s,
settled 24.45/s per target including final drain, projection p95 1.077 s
from transfer transaction start, final drain 257 ms. Pending S3/SQS
4/4 before pause, 29/29 at restart (oldest 1.16 s), 4/4 one second
later and zero after drain. 500 sent rows, 250 projections, zero drift.
This synthetic burst exercises backpressure recovery, not sustained SLOs.

## #26 · reviewed redrive

Stop consumers and apply migration 003 after 002. Verify inbox digests
against retained SQS outbox evidence. Legacy rows without evidence remain
unknown. Investigate before replaying. A matching inbox ID must match
the canonical transfer and amount too. A new ID colliding with an existing
projection rolls back the inbox insert. Quarantine permanent errors on
first detection. Keep only the digest, bounded reason and valid references.

Receive a specific DLQ receipt, independently review its quarantine digest
and source event and pass both receipt and approved digest to Redrive.
Never supply a replacement body. Only the matching immutable outbox
payload can be sent. A rejection with no recoverable IDs stays quarantined
for manual review. A digest is a correlation key, not authentication.
ACK only after dispatch. Repeated sends are safe for identical content.
For an exhausted delivery verify the cause and payload before an operator
resets that single dead row. See TestAWSWorker for an isolated example.
On failure stop processing and retain inbox, outbox, quarantine and DLQ.
Do not return to a binary that accepts arbitrary replacements.

A second pause trial after 003 reached the same 25.08/s ingress and zero
drift but took 9.067 s after the last request to settle (13.13/s including
drain). The oldest S3 row kept aging while depth stayed below six. This is
consistent with an interrupted 15 s lease. Watch age as well as queue depth.
