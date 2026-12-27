# Phase 2 regression · #18 · 2026-12-27

Branch feature/18-policy-config from dev cdd7189 (#17, push CI 52090871327 PASS).
See #18 for PR, current head and CI. Startup failed before the fix on both
positive overflows and unknown strict syntax. PASS after fix for go vet ./...,
make demo test chaos reconcile and bash scripts/security.sh source.
Use only explicit 0/1 strict mode. No local Docker. Hosted CI pending.
No other pending edits in this checkout at publication. Recheck git status -sb,
git fetch origin dev and git ls-files -u. Verify PR and push CI before closing.
Next isolate the posting boundary per docs/architecture-review.md.
#5 recovery remains open. #6 PR #15 at 8e94d04 failed run 52069646983.
#7 local lab c50d1d180d0a85c18fef28addc38b94b0790fc63 remains isolated.
