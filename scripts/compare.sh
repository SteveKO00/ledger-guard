#!/usr/bin/env bash
set -euo pipefail
umask 077
openssl rand -hex 32 > "$LG_SOCKET/reader"
printf "CREATE ROLE lg_reader LOGIN PASSWORD '%s';\n" "$(cat "$LG_SOCKET/reader")" | psql -Xq -v ON_ERROR_STOP=1
psql -Xq -v ON_ERROR_STOP=1 -c 'REVOKE CONNECT ON DATABASE ledger FROM PUBLIC; GRANT CONNECT ON DATABASE ledger TO lg_worker,lg_api;'
createdb readmodel
psql -Xq -d readmodel -v ON_ERROR_STOP=1 <<'SQL'
CREATE TABLE inbox(consumer text,event_id uuid, received_at timestamptz DEFAULT now(),PRIMARY KEY(consumer,event_id));
CREATE TABLE projection(transfer_id uuid PRIMARY KEY, amount bigint NOT NULL CHECK(amount>0),projected_at timestamptz DEFAULT now());
GRANT INSERT,SELECT ON inbox,projection TO lg_reader;
SQL
go build -o "$LG_SOCKET/reconciler" ./cmd/reconciler
LG_COMPARE=1 go test -v -count=1 -timeout=150s ./tests -run '^(TestServiceComparison|TestEventContract)$'
