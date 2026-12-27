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
cid=$(docker create --network none --read-only --cap-drop ALL ledger-guard:lab --uid)
trap 'docker rm "$cid" >/dev/null' EXIT
docker inspect "$cid" | jq '.[0] | {user:.Config.User,privileged:.HostConfig.Privileged,volumes:(.Mounts + (.HostConfig.Binds // []))}' >.lab/runtime.json
test "$(docker start -a "$cid")" = 10001
conftest test -p policies/opa .lab/runtime.json
syft docker:ledger-guard:lab -o spdx-json=.lab/sbom.spdx.json
bash scripts/provenance.sh
trivy image --scanners vuln --severity HIGH,CRITICAL --exit-code 1 ledger-guard:lab
trivy fs --scanners vuln --severity HIGH,CRITICAL --exit-code 1 --skip-dirs .lab .
