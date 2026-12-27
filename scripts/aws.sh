#!/usr/bin/env bash
set -euo pipefail
umask 077
command -v aws-emulator >/dev/null || { echo 'BLOCKED: install aws-emulator 1.0.1406'; exit 2; }
work=$(mktemp -d)
export AWS_EC2_METADATA_DISABLED=true EMULATOR_TELEMETRY=off
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN AWS_PROFILE AWS_DEFAULT_PROFILE
export AWS_CONFIG_FILE="$work/.aws/emulator/9297/config" AWS_SHARED_CREDENTIALS_FILE="$work/.aws/emulator/9297/emulator_credentials"
export AWS_CA_BUNDLE="$work/.aws/emulator/9297/ca.pem"
export AWS_ENDPOINT_URL=https://127.0.0.1:9297
env -i PATH="$PATH" HOME="$work" EMULATOR_TELEMETRY=off aws-emulator --telemetry off >"$work/log" 2>&1 &
pid=$!
cleanup(){ kill "$pid" 2>/dev/null || true; wait "$pid" || true; rm -rf "$work"; }
trap cleanup EXIT
for i in {1..200}; do
 kill -0 "$pid" 2>/dev/null || { echo 'Emulator startup failed'; exit 1; }
 if [[ -s "$AWS_SHARED_CREDENTIALS_FILE" && -s "$AWS_CA_BUNDLE" ]];then break; fi
 sleep .1
done
test -s "$AWS_SHARED_CREDENTIALS_FILE"
"$@"
