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
