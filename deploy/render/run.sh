#!/bin/bash
set -euo pipefail
unset PGPASSWORD PGUSER
./api --lab-defaults &
api=$!
trap 'kill "$api" ${edge:+"$edge"} 2>/dev/null || true; wait || true' EXIT
for i in {1..60}; do
  if curl --noproxy '*' -fs http://127.0.0.1:9091/ready >/dev/null; then break; fi
  sleep 0.5
done
curl --noproxy '*' -fs http://127.0.0.1:9091/ready >/dev/null
unset LG_SOCKET PGHOST PGPORT PGDATABASE
./edge &
edge=$!
wait -n "$api" "$edge"
