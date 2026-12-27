# Ledger Guard

A synthetic VND ledger that tests what happens when writes race, clients retry and delivery fails.

[Five-minute walkthrough](docs/PORTFOLIO.md) · [Recovery measurements](docs/OPERATIONS.md) · [Monolith vs service](docs/adr/006-reconciliation.md)

Synthetic VND transfers for a local lab. Use dev or a reviewed feature
branch in Codespaces. Keep forwarded ports private. On Linux install Go
1.26.12, PostgreSQL 15+ server and client, make, Python 3, OpenSSL and GCC.
Run as a regular user.

```sh
make demo
make test
```

Each command starts a fresh cluster, waits, migrates and removes only its
own temporary directory on exit. The demo uses two real HTTP requests and
SQL assertions. No AWS account is required. Stop the Codespace when done.
See [design](ARCHITECTURE.md) and [roadmap](ROADMAP.md).

## Optional profiles

- Run `make serve` to serve the API on 127.0.0.1:8080. The command prints
  the private fixture directory. Source its client.env in a private shell.
  Use X-API-Key and a new Idempotency-Key for each new transfer. The internal
  listener on 9091 exposes /live, /ready and /metrics. Keep ports private.
- Run `make chaos` for all cases including the emulator or `make chaos CASE=timeout` for one case.
  Run `make reconcile` for an isolated seeded check.
- On Linux amd64, run `make emulator` then `make aws-test` for the local
  S3/SQS and worker drills. Run `make aws` for a foreground API and worker.
  Strict admission is opt-in with LG_STRICT=1. Never use personal AWS config.
- Run `make tools` on Linux amd64 to install checksum-pinned scanners under
  .lab. Run `make security` with Docker and jq. `make verify` combines the
  profiles after dependencies are installed. Stop foreground commands with
  Ctrl-C. `make down` stops the optional Compose profile without deleting data.

See the [threat model](docs/THREAT_MODEL.md) and [runbook](docs/RUNBOOK.md).

Run `make drill` for an isolated backup and restore, `make load` for the
hot-wallet workload and `make observability` for Linux Docker monitoring.
Read [operations](docs/OPERATIONS.md) for private access and measurements.
