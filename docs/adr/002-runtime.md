# ADR 002 · Accepted · runtime and recovery

Use separate runtime roles with no audit update/delete privileges. A random
fixture key lives on the test client. Retain only its digest in PostgreSQL.
The disposable lab process owner can read local files. This single-user
boundary does not provide host isolation. Use make serve for loopback only.
Only new authorized writes consume a fixed minute budget. Boundary bursts
and abuse before authentication require a separate ingress limit.

At 100 sequential one-VND posts, Go 1.26.12 and PostgreSQL 17.12 on linux/amd64
measured 14.15 ms/op, 38558 B/op, 681 allocs/op. This implies about 71
requests/s serially on this fixture. It is not a saturation test.
Reproduce with scripts/pg.sh go test ./tests -run '^$' -bench Transfer
-benchtime=100x -benchmem. Restore the previous binaries and keep the database
for inspection if a regression appears. Replay final decisions by key.
