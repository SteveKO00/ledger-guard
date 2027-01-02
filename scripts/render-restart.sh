#!/usr/bin/env bash
# Isolated PostgreSQL 17+ exercise, no cloud URL or live credentials required.
set -euo pipefail
umask 077
unset LG_STORAGE LG_NEON_URL PGHOST PGUSER PGDATABASE PGSERVICE PGPASSWORD PGOPTIONS PGDATA
for pg in /usr/lib/postgresql/*/bin; do
  if [[ -x "$pg/initdb" ]]; then PATH="$pg:$PATH"; fi
done
d=$(mktemp -d /tmp/lgtest.XXXXXXXX)
export PGHOST=127.0.0.1 PGUSER=owner_root PGDATABASE=postgres PGDATA="$d/data"
export PGPORT=$(python3 -c "import socket; s=socket.socket(); s.bind(('127.0.0.1',0)); print(s.getsockname()[1])")
openssl rand -hex 32 > "$d/password"
PGPASSWORD=$(cat "$d/password")
export PGPASSWORD
cleanup(){
 if [[ -f "$PGDATA/postmaster.pid" ]]; then pg_ctl -m fast -w stop >/dev/null || return 1; fi
 rm -rf -- "$d"
}
trap cleanup EXIT
go build -buildvcs=false -o "$d/api" ./cmd/api
go build -buildvcs=false -o "$d/edge" ./deploy/render
initdb --auth-local=reject --auth-host=scram-sha-256 --pwfile="$d/password" --no-locale -E UTF8 -U owner_root >/dev/null
pg_ctl -o "-k '' -h 127.0.0.1 -p $PGPORT -c jit=off" -l "$d/server.log" -w -t 30 start >/dev/null
printf "CREATE ROLE test_boot LOGIN CREATEROLE PASSWORD '%s';\nCREATE DATABASE ledger OWNER test_boot;\n" "$PGPASSWORD"|psql -Xq -v ON_ERROR_STOP=1
export PGUSER=test_boot PGDATABASE=ledger
python3 deploy/render/restart_test.py
