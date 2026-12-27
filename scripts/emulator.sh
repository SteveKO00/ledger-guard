#!/usr/bin/env bash
set -euo pipefail
# Linux amd64. Digest captured after detached signature verification.
dest="$PWD/.lab/emulator"
mkdir -p "$dest"
curl -fsSL --retry 2 https://downloads.aws.com/aws-emulator/packages/aws-emulator/LTS/aws-emulator_1.0.1406-1_amd64.deb -o "$dest/emulator.deb"
echo "769d6d4c12f4bb95897651630640e0d3dc5b0346b5e0b3c47952c0f8d8dece4f  $dest/emulator.deb" | sha256sum -c -
dpkg-deb -x "$dest/emulator.deb" "$dest"
