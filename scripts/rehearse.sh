#!/usr/bin/env bash
# Only called by pg.sh on a new v1 lab cluster.
set -euo pipefail
go run ./cmd/lg seed
snapshot(){
 psql -XAt -v ON_ERROR_STOP=1 -d "$1" -c "SELECT id,balance,(SELECT sum(balance) FROM accounts),
 (SELECT count(*) FROM drift),(SELECT count(*) FROM entries) FROM accounts ORDER BY id"
}
before=$(snapshot ledger)
pg_dump -Fc -f "$LG_SOCKET/v1.dump" ledger
createdb rehearsal
pg_restore --exit-on-error -d rehearsal "$LG_SOCKET/v1.dump"
test "$(snapshot rehearsal)" = "$before"
psql -Xq -d rehearsal -v ON_ERROR_STOP=1 -c 'UPDATE accounts SET balance=balance+1'
if psql -Xq -d rehearsal -v ON_ERROR_STOP=1 -f migrations/002.sql 2>"$LG_SOCKET/stop"; then exit 1; fi
grep -q 'stop writers: balance mismatch' "$LG_SOCKET/stop"
createdb clean_restore
pg_restore --exit-on-error -d clean_restore "$LG_SOCKET/v1.dump"
psql -Xq -d clean_restore -v ON_ERROR_STOP=1 -f migrations/002.sql
test "$(snapshot clean_restore)" = "$before"
test "$(snapshot ledger)" = "$before"
echo 'Migration blocked drift and preserved restored wallet IDs, balances and entry count'
