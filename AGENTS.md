# Ledger Guard · architecture 1

Work in English. Read ROADMAP.md, ARCHITECTURE.md and .ai/ before editing.
Use one writer. Check git status, fetch origin, inspect divergence and unmerged
paths, check current issues, milestones, reviews and CI. Treat a checkpoint as
a hint until verified. Preserve unrelated changes. Never reset or force push.

Use feature/<issue>-<slug> and target dev only. Issue numbers map to
ROADMAP.md. Resolve real issue numbers before publishing. No main changes,
releases, new projects, paid infrastructure, real AWS, real funds, credentials,
personal notes or raw requests. Only synthetic fixtures and loopback services.
Keep external calls outside ledger transactions. Preserve append-only evidence.

Run make demo, make test and relevant profiles. Review security, design, diff,
risk coverage, docs, debt and redundant tools at each phase. Log observed
measurements separately from targets. Add ADRs and rollback steps. Report
missing gates as BLOCKED. Update .ai/ and PR evidence without self-referential
SHAs. Never self-approve, weaken rules or skip required CI. Recheck base,
exact head, conflicts, reviews and CI immediately before merging. Verify dev
and update the issue with actual SHA and evidence before closing. Only tag
verified dev lab commits without replacing tags. Keep experiments isolated.
