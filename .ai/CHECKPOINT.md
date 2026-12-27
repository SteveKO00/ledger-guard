# Phase 5 · delivery #23 · 2026-12-27

#18 and #20 closed. #21 push 52094500925 passed. #5 PR #22 b412d86
passed 52094598834 and merged at a8ca387. Check the push run on #5.
feature/23-delivery based on a8ca387. See #23 for published head, PR and
CI. No uncommitted work on this branch at publication. PASS go vet ./...,
make demo test chaos reconcile delivery and bash scripts/security.sh source.
250 posts, 500 sent, 250 projections, drift zero. See ADR 003. Local Docker
blocked. Recheck git status -sb, git fetch origin dev and make delivery.
Next bind poison-event redrive to source, recheck #15 and isolated #7.
#9 scope review on issue. Keep monolith. See #8 for final evidence.

#6 PR #15 feature/6-local-infra integrates dev bfe8153. f8125ee failed
warm K3s after 11 restarts, OOM false. See ADR 004 GitOps. bash -n PASS.
Check new CI for Terraform, Kind and K3s. Run make gitops-test on Docker.
No local pending changes to this branch at publication. #7 CI 52095287653
passed on isolated d56c632. Keep off dev.
