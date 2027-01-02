# 017 · Session-scoped interview tour

Status: limited to the temporary Render overlay, issue #8.

Use the existing Go API, private loopback PostgreSQL, migrations and
seed command. Serve first-party assets under a restrictive CSP. Preserve
exact host and HTTPS origin checks, browser header, Secure HttpOnly Strict
cookies and the deny-by-default edge. Only expose Boolean readiness.
No API keys or bearer credentials are accepted from the public side.

Create random, unrecoverable demo credentials on the server. Keep up to
1,000 visit records indexed by a session digest for up to one hour.
Expired records are pruned at the next visit. Recheck wallet ownership
through the API on every visit read and decision. Bind one request ID and
one transfer idempotency key to each visit. The reviewer proxy accepts no
body, wallet, amount, target URL or arbitrary operation. It only approves
or rejects that visit's pending deposit of exactly 100,000 synthetic VND.
A mismatched request header fails closed. The loopback API rechecks the
request in SQL. Normal registered users have no reviewer capability.

The visitor simulates both roles. The database sees separate principals,
but there is no independent human control here. The seed checker is
privileged and held by the edge process. Never use it with a real ledger.
The owner read and review use separate transactions. A logout racing an
already authorized action need not cancel that action. Bound scope to a
single simulated deposit. No global admin UI or metrics are published.
The guest's fixed guided transfer supports safe retries. Manual operations
retain the existing customer Web Locks and retry references.

A durable database is deferred. The lab bootstrap requires role creation
and loopback isolation. The free web container has no durable volume and
the free managed Render database expires. Recreate a fresh visit instead
of storing user data or credentials in a shared third-party store.
See deploy/render/README.md for verification, suspension and rollback.
