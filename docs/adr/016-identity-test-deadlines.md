# ADR 016 · Identity deadlines under race instrumentation (#37)

Registration and login each perform a full password derivation. Rotation
verifies the old password and derives its replacement. With Go 1.26.12 on
a constrained host, instrumented HTTP tests intermittently returned 503.
The handler starts its four-second context before deriving the hash. The
next database call can therefore see an expired context. The status alone
cannot distinguish this case from an actual database failure.

Keep the four-second deadline for every deployed binary, including a
race-built server. Keep PBKDF2 parameters, admission, caller cancellation,
audit failures and error assertions unchanged. Run the HTTP identity and
browser authentication tests on a fresh database at the original deadline
before running the entire race suite. Only race-instrumented Go tests give
the three password routes extra wall time (15 seconds per derivation,
30 for rotation). Keep the race package bounded at 240 seconds. No
environment variable or request header selects this behavior.

The longer test deadlines can mask slow operations in the instrumented
run. The ordinary run is mandatory and exercises the same requests. Neither
run proves capacity under load. Investigate any recurring 503 in the
ordinary build separately. This change requires no alternative crypto
provider, schema change or new dependency.

To roll back, revert this change, rerun make demo and make test, and
record timing failures before changing resource allocation. No data
rollback is needed.
