#!/usr/bin/env bash
set -eu
mkdir -p "$1"
temp=$(mktemp -d)
trap 'rm -rf "$temp"' EXIT
while read -r name digest url;do
 curl -fsSL --retry 2 "$url" -o "$temp/tool"
 echo "$digest  $temp/tool" | sha256sum -c -
 tar xzf "$temp/tool" -C "$1" "$name"
done < scripts/tools.lock
