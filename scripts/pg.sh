#!/usr/bin/env bash
set -euo pipefail
umask 077
if ! command -v initdb >/dev/null; then
 for pg in /usr/lib/postgresql/*/bin; do
   if [ -x "$pg/initdb" ]; then PATH="$pg:$PATH"; fi
 done
fi
command -v initdb >/dev/null || { echo "BLOCKED: install PostgreSQL 15+ server and client"; exit 2; }
unset PGHOST PGPORT PGUSER PGSERVICE PGDATABASE PGPASSWORD PGOPTIONS
export LG_SOCKET=$(mktemp -d /tmp/lg.XXXXXXXX)
export PGHOST=127.0.0.1 PGUSER=lg_owner PGDATABASE=ledger
export PGPORT=$(python3 -c "import socket; s=socket.socket(); s.bind(('127.0.0.1',0)); print(s.getsockname()[1])")
for user in lg_owner lg_api lg_worker; do
 mkdir -m 700 "$LG_SOCKET/$user"
 openssl rand -hex 32 > "$LG_SOCKET/$user/password"
done
export PGPASSWORD=$(cat "$LG_SOCKET/lg_owner/password")
cleanup(){
 if [ -e "$LG_SOCKET/data/postmaster.pid" ];then pg_ctl -D "$LG_SOCKET/data" -m fast -w stop >/dev/null || return 1;fi
 rm -rf -- "$LG_SOCKET"
}
trap cleanup EXIT
initdb -D "$LG_SOCKET/data" --auth-local=reject --auth-host=scram-sha-256 --pwfile="$LG_SOCKET/lg_owner/password" --no-locale -E UTF8 -U lg_owner >/dev/null
pg_ctl -D "$LG_SOCKET/data" -o "-k '' -h 127.0.0.1 -p $PGPORT -c jit=off" -l "$LG_SOCKET/server.log" -w -t 30 start >/dev/null
createdb ledger
for user in lg_api lg_worker; do
 printf "CREATE ROLE %s LOGIN PASSWORD '%s';\n" "$user" "$(cat "$LG_SOCKET/$user/password")" | psql -Xq -v ON_ERROR_STOP=1
done
psql -Xq -v ON_ERROR_STOP=1 -f migrations/001.sql
if [[ ${1:-} == rehearse ]]; then bash scripts/rehearse.sh; exit; fi
psql -Xq -v ON_ERROR_STOP=1 -f migrations/002.sql
psql -Xq -v ON_ERROR_STOP=1 -f migrations/003.sql
psql -Xq -v ON_ERROR_STOP=1 -f migrations/004.sql
psql -Xq -v ON_ERROR_STOP=1 -f migrations/005.sql
psql -Xq -v ON_ERROR_STOP=1 -f migrations/006.sql
psql -Xq -v ON_ERROR_STOP=1 -f migrations/007.sql
psql -Xq -v ON_ERROR_STOP=1 -f migrations/008.sql
psql -Xq -v ON_ERROR_STOP=1 -f migrations/009.sql
psql -Xq -v ON_ERROR_STOP=1 -f migrations/010.sql
psql -Xq -v ON_ERROR_STOP=1 -f migrations/011.sql
"$@"
