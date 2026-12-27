# ADR 004 · Restricted posting (#20)

Keep admission and replay in Go. Lock wallets in UUID order through a
restricted function because SELECT FOR UPDATE needs an update grant.
A second call inside post_transfer makes the ordering apply to direct
calls too. The non-login owner can insert both legs, apply the same
signed quantity, and persist a successful result, audit and two events.
The caller cannot supply arbitrary legs. Deferred checks validate the
batch and inverse at commit. Any exception rolls back all effects.
The API still owns the identity assertion, rate and limit decisions.
This protects posting consistency against faulty writers. It does not
authenticate end users inside PostgreSQL or protect against the DB owner.
Worker updates are limited to dispatch state.

Stop writers, save a logical backup and run scripts/pg.sh rehearse in
a disposable cluster. Apply migrations/002.sql once as the bootstrap
administrator on v1 with the dedicated role name unused. Never grant
membership in lg_poster. Compare wallet IDs, balances, entries and drift
before restarting. Stop on mismatch, preserve the source, dump and logs.
For rollback restore the verified v1 backup into a separate cluster with
v1 roles, compare evidence and replay any later committed work through
a reviewed recovery procedure before switching binaries. Do not rewrite
history or re-enable the old runtime grants on a live v2 database.
For v2 logical restores provision lg_poster NOLOGIN alongside the other
roles first. A single database dump does not contain cluster roles.
