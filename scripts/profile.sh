#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/lg seed
go build -o "$LG_SOCKET/api" ./cmd/api
go build -o "$LG_SOCKET/worker" ./cmd/worker
echo "Private fixture directory $LG_SOCKET"
unset PGPASSWORD
"$LG_SOCKET/worker" &
worker=$!
LG_POLICY_VERSION=lab-v1 LG_LIMIT=500000 LG_RPM=30 "$LG_SOCKET/api" &
api=$!
trap 'kill "$worker" "$api" 2>/dev/null || true; wait || true' EXIT
wait -n
