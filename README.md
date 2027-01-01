# Ledger Guard

A synthetic VND ledger that tests what happens when writes race, clients retry and delivery fails.

[Five-minute walkthrough](docs/PORTFOLIO.md) · [Recovery measurements](docs/OPERATIONS.md) · [Monolith vs service](docs/adr/006-reconciliation.md)

Use dev or a reviewed feature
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

Terraform and GitOps drills require a disposable Linux Docker host. Read
[ADR 005](docs/adr/005-gitops.md) before running either profile.

## Reproduce the evidence

|Question|Command|What to inspect|
|---|---|---|
|Can a retry debit twice?| `make chaos CASE=duplicate` |One result and nineteen replays.|
|Can interrupted delivery catch up?| `make delivery` |Pending depth and oldest age per target, final drain and projection lag.|
|Does monitoring see the failure?| `make observe-test` |Scrape on 9091 and alert firing and clearing.|
|When can clients write after restore?| `make drill` |SQL, readiness and fresh write timings.|
|Can I reproduce the demonstration?| `make walkthrough` |See the [timed script](docs/PORTFOLIO.md).|

Use the [isolated comparison branch](https://github.com/SteveKO00/ledger-guard/pull/25)
only for the service experiment. Never run the experimental consumer against
the current ledger. The [business backlog](https://github.com/SteveKO00/ledger-guard/issues/9)
tracks final validation and remaining limitations.

See [wallet freeze and unfreeze](docs/adr/008-wallet-controls.md) for the operator and admin lab.

## Identity lab (#37)

See [OpenAPI](schemas/openapi.yaml) and [ADR 009](docs/adr/009-authentication.md).
Run `make test` for identity, lifecycle, cookie, authorization and lock-wait
regressions. Registration creates an operator and a zero-balance wallet;
funding is now available through the simulated maker-checker workflow. Login returns a one-hour bearer
session, or a Secure HttpOnly SameSite Strict cookie in browser mode.
Use exactly one credential mechanism. Browser mode is restricted to
localhost:8080 or 127.0.0.1:8080; Secure cookies on HTTP require a browser
localhost exception. Cookie writes require exact Origin and X-LG-Browser: 1.
No public exposure, real funds or production deployment. Never persist raw
tokens in browser storage or share fixture credentials. Legacy admin keys
manage identity states; disabled identities cannot be unlocked.

## Browser lab and final validation (#49)

Run `make serve` on a private host, open http://127.0.0.1:8080/wallet
and register a synthetic customer. Open /admin separately with a lab admin
key for funding approvals. Never expose ports or fixture credentials.
For automated browser evidence install distro Selenium and matching Chrome
and ChromeDriver, export CHROMEDRIVER to the executable, run `make browser-test`.
Run `make final-regression` for mixed transfer/clearing contention and audit
failure recovery. See [validation matrix](docs/FINAL_VALIDATION.md) and
[portfolio](docs/PORTFOLIO.md). No production or compliance claims.

## Verified business completion

Phase 9.1–9.7 passed on dev b8fcff4, CI 53066615131. See
[final validation](docs/FINAL_VALIDATION.md) for measured results and limitations.
`make mixed-load` runs the paced mixed workload. #8 verified tag remains open;
no production deployment or release is implied.
