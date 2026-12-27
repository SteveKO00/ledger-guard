#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ "$AWS_ENDPOINT_URL" == https://127.0.0.1:9297 && "$AWS_EC2_METADATA_DISABLED" == true ]]
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export CHECKPOINT_DISABLE=1
cp infra/terraform/{main.tf,.terraform.lock.hcl} "$work/"
cd "$work"
terraform fmt -check
terraform init -no-color -input=false -lockfile=readonly
# Only registry initialization needs internet. Use an isolated emulator profile.
run(){
 env -i PATH="$PATH" HOME="$work" CHECKPOINT_DISABLE=1 AWS_REGION=us-east-1 \
 AWS_CONFIG_FILE="$AWS_CONFIG_FILE" AWS_SHARED_CREDENTIALS_FILE="$AWS_SHARED_CREDENTIALS_FILE" \
 AWS_ENDPOINT_URL="$AWS_ENDPOINT_URL" AWS_CA_BUNDLE="$AWS_CA_BUNDLE" AWS_EC2_METADATA_DISABLED=true \
 HTTP_PROXY=http://127.0.0.1:1 HTTPS_PROXY=http://127.0.0.1:1 NO_PROXY=127.0.0.1 \
 terraform "$@" >result.log 2>&1 || { grep -E '^Error:' result.log | cut -d: -f1-2 | head -5; return 1; }
}
run validate -no-color
run plan -no-color -input=false -out=apply.plan
run apply -no-color -input=false apply.plan
echo 'Local queue applied'
run plan -no-color -input=false -detailed-exitcode
echo 'No drift on second plan'
run destroy -no-color -input=false -auto-approve
echo 'Local queue removed'
