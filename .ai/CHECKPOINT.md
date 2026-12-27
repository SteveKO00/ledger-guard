# Current checkpoint · architecture 1 · 2026-12-27

Use this page and [HANDOFF](HANDOFF.md) for current state, blockers and next work.
`STATE.md`, `NEXT.md` and `BLOCKERS.md` are earlier phase notes. They predate this
review and overlap the open infrastructure PR. Reconcile them when integrating it.

**Review only.** [#16](https://github.com/SteveKO00/ledger-guard/issues/16),
`feature/16-architecture-review` → `dev`. The issue records the PR, checks and
actual merge SHA. Reviewed baseline `af8c93a91a3d9c418202d3bd89e59c9f117e41bf`.
No phase implementation or changes to `main`. See [review](../docs/architecture-review.md)
and [roadmap](../ROADMAP.md).

- #1–4 closed. #5 remains open. PR #14 merged and [dev CI](https://github.com/SteveKO00/ledger-guard/actions/runs/52069447462) passed. Missing evidence includes service recovery, incident timeline and process CPU/RSS.
- PASS on the baseline for `go vet ./...`, `make demo`, `make test`, `make chaos`, `make drill`, `make load` and `bash scripts/security.sh source`. Docker unavailable locally. Use the hosted run for image and observability evidence.
- **P0-A first.** An overflowed limit admitted 600,000 VND. `LG_STRICT=true` admitted a write with no destination health. Test process startup and fail closed.
- **P0-B next.** The API role changed a balance without entries. Deferred checks passed. Drift rows went 0 → 1 → 0 after rollback. Restrict postings and prove invariants on PostgreSQL.
- #6 [PR #15](https://github.com/SteveKO00/ledger-guard/pull/15) · `feature/6-local-infra` at `8e94d04`. [Infrastructure job](https://github.com/SteveKO00/ledger-guard/actions/runs/52069646983/job/161001274966) failed after K3s node Ready. API reset cause unknown. No verified cluster choice, rollback or provenance.
- #7 local-only commit `c50d1d180d0a85c18fef28addc38b94b0790fc63`. The remote branch still pointed to `af8c93a` at review. No verified lab PR, run or tag. #8 awaits the comparison. #9 remains backlog.

Recheck the live repository before acting. A green review PR only validates the unchanged application and the documentation delivery. Both P0 findings remain open.
