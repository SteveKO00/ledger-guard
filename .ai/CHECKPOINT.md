# Phase 8 · #8 · report and portfolio

Reference dev 1a6fed0 after #6 PR #15 at 2cbe562, CI 52141000234 PASS.
Verify push 52141601486 via #6. #18 #20 #5 #23 #26 #27 closed. See
ROADMAP.md and linked GitHub issues for the verified merge history.
#7 closed as an isolated experiment. Draft #25 d56c632 passed 52095287653.
Never merge its consumer. #9 remains open with scope and acceptance gaps.

feature/8-portfolio from the integrated Phase 6 tree. See #8 for the exact
report SHA, PR, CI and eventual dev verification. No uncommitted or unpushed
changes expected on this branch after publication. Keep the monolith per
ADR 006. K3s timing uses a reduced profile. Argo used loopback Git.
PASS make walkthrough on a clean candidate checkout in 21.733 seconds,
including demo, replay, role checks, rollback, emulator and restore.
Local make verify BLOCKED at Docker after tests, reconciliation and source
scans passed. Require both hosted jobs. No release or tag made here.

Next git status -sb, git fetch origin dev, git ls-files -u, inspect #8
and its linked Actions runs, then make verify and make walkthrough on
Linux with Docker and pinned tools. Verify the exact dev push after merge.
Record final SHA and evidence on #8 rather than editing a SHA into itself.
