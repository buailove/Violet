#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../ota"
grep -q "^const releaseCode = 62$" update.go || { echo "Expected 6.2"; exit 1; }
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOTOOLCHAIN=local GOFLAGS=''
sh -n online
go test -short .
CGO_ENABLED=0 GOOS=android GOARCH=arm64 GOARM64=v8.0 go build -buildvcs=false -trimpath -ldflags='-s -w' -o "$tmp/monitor" .
hash=$(sha256sum "$tmp/monitor" | cut -d' ' -f1)
sed "s/HASH/$hash/" online > "$tmp/Violet62.sh"
gzip -cn -9 "$tmp/monitor" | base64 >> "$tmp/Violet62.sh"
sed '1,/^PAYLOAD$/d' "$tmp/Violet62.sh" | base64 -d | gzip -dc | cmp "$tmp/monitor" -
mkdir -p ../dist
cp "$tmp/Violet62.sh" ../dist/
sha256sum ../dist/Violet62.sh
