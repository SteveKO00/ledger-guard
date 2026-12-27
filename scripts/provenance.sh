#!/usr/bin/env bash
# A local signing ceremony. The verification key is trusted only for this run.
set -euo pipefail
umask 077
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
manifest(){
 printf 'source=%s\nimage_config=%s\n' "$(git rev-parse HEAD)" "$(docker image inspect ledger-guard:lab --format '{{.Id}}')"
 sha256sum .lab/sbom.spdx.json
}
test -s .lab/sbom.spdx.json
manifest >"$work/build"
openssl genpkey -algorithm ED25519 -out "$work/key"
openssl pkey -in "$work/key" -pubout -out "$work/public"
openssl pkeyutl -sign -rawin -inkey "$work/key" -in "$work/build" -out "$work/signature"
verify(){
 openssl pkeyutl -verify -rawin -pubin -inkey "$work/public" -in "$1" -sigfile "$work/signature"
}
manifest >"$work/observed"
verify "$work/observed"
echo altered >>"$work/observed"
if verify "$work/observed" >/dev/null 2>&1;then exit 1;fi
echo 'Local attestation verified and altered manifest rejected'
