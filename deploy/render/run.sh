#!/bin/bash
set -euo pipefail
if [[ ${LG_STORAGE:-temporary} == temporary ]]; then
  ./lg seed
  openssl rand -hex 32 | tr -d '\n' > "$LG_SOCKET/tour.key"
fi
exec 3< <(cat "$LG_SOCKET/admin.key" "$LG_SOCKET/tour.key")
export DEMO_RECIPIENT=$(sed -n "s/^B=//p" "$LG_SOCKET/client.env")
unset PGPASSWORD PGUSER
./api --lab-defaults 3<&- &
api=$!
trap 'kill "$api" ${edge:+"$edge"} 2>/dev/null || true; wait || true' EXIT
for i in {1..60}; do
  if curl --noproxy '*' -fs http://127.0.0.1:9091/ready >/dev/null; then break; fi
  sleep 0.5
done
curl --noproxy '*' -fs http://127.0.0.1:9091/ready >/dev/null
unset LG_SOCKET PGHOST PGPORT PGDATABASE LG_DB_HOST LG_DB_NAME
./edge <&3 3<&- &
exec 3<&-
edge=$!
wait -n "$api" "$edge"
