# Ledger Guard · Evidence walkthrough

**Can a transfer survive contention, a lost reply and a broken destination?**
This synthetic VND lab demonstrates the guarantees separately. It never
uses a live account. A green run proves only the exercised cases.

```mermaid
flowchart TD
    R["Authenticated write"] --> K["Lock key and wallets"]
    K --> D{"Stored result?"}
    D -->|Same instruction| P["Replay"]
    D -->|New| T["PostgreSQL posting transaction"]
    T --> L["Balances and signed legs"]
    T --> A["Result, audit and outbox"]
    A --> W["Worker after commit"]
    W --> S["S3 audit object"]
    W --> Q["SQS message"]
    Q --> I["Inbox and projection"]
    I --> X["ACK"]
```

## Five-minute demo

Prepare the [dependencies](../README.md), warm the Go cache, install the
emulator and leave loopback ports free. Keep fixture keys and raw requests
off screen. Run `make walkthrough` on a private Linux host.

|Time|Show|Evidence to explain|
|---|---|---|
|0–1 min|Normal and over-limit transfers|201, balances 800,000 and 300,000 VND, two legs summing to zero, then 403 and a second audit.|
|1–2 min|Twenty simultaneous retries|One posting and nineteen replays. A different instruction with the same key conflicts.|
|2–3 min|Posting permissions and rollback|Direct balance changes fail. An outbox failure rolls back the debit. A bad reversal fails at commit.|
|3–4 min|Emulator failure and recovery|A lost acknowledgement may duplicate a message. Inbox deduplication keeps one projection. Strict admission recovers after probes.|
|4–5 min|Restore and architecture decision|Compare SQL recovery with the first fresh post. Explain the missing freeze and the [service comparison](adr/006-reconciliation.md).|

## What to inspect before trusting a result

- Recheck the tested SHA, migration versions and clean working tree. Use
  [policy tests](../tests/startup_test.go) and [role tests](../tests/posting_test.go)
  to verify both boundaries. A failed audit must stop the posting.
- Look at delivery depth **and age**. [Worker observations](adr/003-delivery.md)
  show why a small backlog can hide a stranded lease. Check dead rows and
  compare the projection to committed transfers before replaying anything.
- Verify the Prometheus target, counter delta and alert recovery with
  `make observe-test`. Follow the [runbook](RUNBOOK.md) when a signal fails.
- Verify wallet-level balances and request replay, then review all changes
  newer than the backup. [Recovery and sizing](OPERATIONS.md) document
  the single-host limitations, 451 GiB/year assumption and illustrative
  $342/month baseline. WAL, backups, traffic, monitoring and a second store
  would add cost. This is an estimate, not a bill or a current quote.
- Stop foreground profiles and run `make down`. Keep ports private. Preserve
  sanitized evidence, never API keys, raw bodies or credential files.

## Scope still open

[Business backlog](https://github.com/SteveKO00/ledger-guard/issues/9)
was closed after verified account lifecycle, simulated funding, maker-checker,
history, anomaly handling and daily cutoff controls. No production availability,
external identity provider, certified compliance or real funds are implied.

## Integrated browser demonstration

Use `make browser-test` with installed matching Chrome/ChromeDriver and
Selenium for reproducible isolated runs. Customer registers, logs in,
requests 1000 simulated VND, independent admin approves, transfers 125,
loses response, reloads and replays once, withdraws 75, sees 800 balance,
rotates password and signs out. Separate admin exercise escalates risk
and approves investigation freeze using two admins. Explain zero drift,
not a claim that all possible failures are covered. See FINAL_VALIDATION.md.

## Final evidence

See [final validation](FINAL_VALIDATION.md) and dev CI 53066615131 at
b8fcff4. All seven business milestones verified; #8 tag and separate timed
walkthrough acceptance remain open. Use `make browser-test`, `make final-regression`,
`make mixed-load`, `make drill` and `make observe-test` for repeatable evidence.
No production claims; describe the snapshot loss and browser retry boundaries.
