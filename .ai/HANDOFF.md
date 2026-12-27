# Resume at level 2 · architecture 1

Read [AGENTS](../AGENTS.md), the approved specification, [architecture](../ARCHITECTURE.md),
[roadmap](../ROADMAP.md), [checkpoint](CHECKPOINT.md), [review](../docs/architecture-review.md)
and the other project notes. Use one writer. Verify the current task authorizes code changes.

## Preflight

```sh
git status -sb
git fetch origin
git branch -vv
git log --oneline -6 origin/dev
git rev-list --left-right --count HEAD...origin/dev
git ls-files -u
git diff --stat
git diff --cached --stat
go version
```

Check repository identity, permissions, open issues, milestones, PRs, threads,
branch rules and latest runs. If the working tree has changes, preserve them
and use a clean worktree. Compare the current branch with its own upstream.
Never reset, overwrite an unpublished commit or force-push. Sync a clean
`dev` with `git merge --ff-only origin/dev` after switching to it.

## Historical #18 and #20 checklist (see CHECKPOINT.md for current progress)

1. Look for an existing issue covering **P0-A** from #16. If absent, create one with the review's acceptance and rollback criteria. Start `feature/<actual-issue>-policy-config` from fresh `origin/dev`. Leave #15 and #7 alone.
2. Read `cmd/api/main.go`, `internal/policy/policy.go`, `scripts/profile.sh`, the Makefile and `tests/integrity_test.go`. Start with failing table and process tests. Launch the built binary on a disposable PostgreSQL fixture. The normal launch wrappers supply their own numeric values.
3. Validate both numeric conversions, version and strict syntax once. Invalid configuration must exit before port 8080 or 9091 opens, without exposing values or writing data. Keep valid defaults and ensure a configured strict outage still returns 503 for a new write.
4. Run the checks below. Record failing-before and passing-after evidence. Include a rollback plan and update the checkpoint. Open a PR to `dev` only. Check `git merge-tree --write-tree origin/dev HEAD`, the exact diff, current head, base, required approvals, threads and CI immediately before merging. Recheck dev CI and link the merge SHA on the issue before closure.
5. Only after P0-A, start **P0-B** on a separate issue and branch. Read `migrations/001.sql` and `internal/adapters/postgres.go`. Add negative role tests before a forward migration. Preserve the transaction and verify rollback, balanced legs, audit, outbox, replay and reconciliation. Follow the [acceptance criteria](../docs/architecture-review.md). Then reassess #5 and #6.

```sh
go vet ./...
make demo && make test
CASE=policy make chaos && CASE=strict make chaos
make emulator && make chaos && make reconcile
make tools && PATH="$PWD/.lab/bin:$PATH" bash scripts/security.sh source
git diff --check origin/dev...HEAD
```

On a suitable isolated Linux Docker host also run `make security` and
`make observe-test`. Report absent dependencies as BLOCKED and verify hosted
CI. Use synthetic fixtures, loopback and private ports. Stop foreground labs,
run `make down` and stop an idle Codespace. Do not delete volumes.

## Recover the isolated #7 work only if needed

Check for the full commit in [the checkpoint](CHECKPOINT.md) first. If missing,
obtain the saved incremental bundle and set `BUNDLE` to its local path. The
repository must contain its prerequisite `af8c93a`. With a **new, unused**
recovery ref, verify before inspecting the diff.

```sh
git bundle verify "$BUNDLE" &&
git fetch "$BUNDLE" refs/heads/feature/7-microservices-lab:refs/heads/recovered/7-c50d1d1 &&
test "$(git rev-parse recovered/7-c50d1d1)" = c50d1d180d0a85c18fef28addc38b94b0790fc63 &&
git diff --stat af8c93a...recovered/7-c50d1d1
```

Do not import lab code into `dev`. Compare any newer remote work first.
For #6 use `make infra-test && make gitops-test` on its own branch. For #7
use `make lab && make compare` on its own branch. Neither is a prerequisite
for the first policy fix.
For #20 run scripts/pg.sh rehearse and follow docs/adr/004-posting.md before migration.
For #5 compare client-visible recovery, not only DB counts. Run make drill load observe-test.
Run make delivery on its own emulator. Compare pending samples at pause and restart.
Stop consumers for 003. See ADR 003 for unknown legacy digests.
Check rotation using TestRotationWhileWaiting on a private lab DB.
Inspect both jobs on PR #15. Never assume node readiness implies API stability.
