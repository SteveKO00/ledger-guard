#!/usr/bin/env bash
set -euo pipefail
export LG_GRAFANA_PASSWORD=$(openssl rand -hex 32)
compose=(docker compose -f infra/compose.yaml)
"${compose[@]}" up -d
if [[ ${1:-} != test ]];then exit 0;fi
trap '"${compose[@]}" down' EXIT
for path in 9090/-/ready 3100/ready 3000/api/health 3000/api/dashboards/uid/ledger-health;do
 curl -fsS --retry 30 --retry-delay 2 --retry-all-errors -o /dev/null "http://127.0.0.1:$path"
done
LG_OBSERVE=1 scripts/pg.sh go test -count=1 -v ./tests -run '^TestSignals$'
sleep 3
"${compose[@]}" logs otel | grep -i 'spans' >/dev/null
curl -fsSG --data-urlencode 'query={job="ledger"}' http://127.0.0.1:3100/loki/api/v1/query_range | jq -e '.data.result|length>0'
