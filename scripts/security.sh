#!/usr/bin/env bash
set -euo pipefail
export SYFT_CHECK_FOR_APP_UPDATE=false
mkdir -p .lab
gitleaks git --redact --no-banner
gitleaks dir --redact --no-banner cmd
gosec -quiet ./cmd/... ./internal/...
conftest test -p policies/opa policies/opa/fixtures/good.json
for fixture in root privileged socket; do
 if conftest test -p policies/opa "policies/opa/fixtures/$fixture.json" >.lab/result; then exit 1;fi
 grep -q '1 failure' .lab/result || { cat .lab/result; exit 1; }
 echo "Denied $fixture"
done
if [[ ${1:-} == source ]];then exit 0;fi
docker build -t ledger-guard:lab .
test "$(docker run --rm --network none --read-only --cap-drop ALL ledger-guard:lab --uid)" = 10001
docker image inspect ledger-guard:lab --format '{{json .Config.User}}' | jq '{user:., privileged:false,volumes:[]}' >.lab/runtime.json
conftest test -p policies/opa .lab/runtime.json
syft docker:ledger-guard:lab -o spdx-json=.lab/sbom.spdx.json
trivy image --scanners vuln --severity HIGH,CRITICAL --exit-code 1 ledger-guard:lab
trivy fs --scanners vuln --severity HIGH,CRITICAL --exit-code 1 --skip-dirs .lab .
