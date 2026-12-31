# ADR 015 · Proposed · Integrated validation (#49)

Retain the monolith and existing local profiles. Add a competing
transfer/clearing test and failure/retry assertions against real PostgreSQL.
Expose a repeatable browser target using installed Chrome and Selenium.
Record exact run evidence separately from targets; do not weaken gates.
Rollback removes new test targets and documentation only; financial evidence
and prior migration history remain intact. Sustained mixed load and final
security/observability review remain open. No production claim.

Initial candidate CI 53055293259 passed mixed regression and existing gates.
Add paced mixed load with actual clearing quota and per-maker independent
checker; report logical operations and HTTP counts separately. CI pending.
