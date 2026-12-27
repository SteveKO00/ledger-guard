#!/usr/bin/env bash
set -euo pipefail
make demo
make chaos CASE=duplicate
scripts/pg.sh go test -count=1 -v ./tests -run '^Test(PostingPrivileges|PostingFailure|AuditRollback)$'
make aws-test
make drill
