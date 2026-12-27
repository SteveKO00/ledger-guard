# ledger-guard
Ledger Guard — A Security-First, Resilient Financial Transaction Platform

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
