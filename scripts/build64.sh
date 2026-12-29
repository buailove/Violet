#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../ota"
grep -q "^const releaseCode = 64$" update.go || { echo "Expected 6.4"; exit 1; }
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOTOOLCHAIN=local GOFLAGS=''
sh -n online
go test -short .
CGO_ENABLED=0 GOOS=android GOARCH=arm64 GOARM64=v8.0 go build -buildvcs=false -trimpath -ldflags='-s -w' -o "$tmp/monitor" .
hash=$(sha256sum "$tmp/monitor" | cut -d' ' -f1)
sed "s/HASH/$hash/" online > "$tmp/Violet64.sh"
gzip -cn -9 "$tmp/monitor" | base64 >> "$tmp/Violet64.sh"
sed '1,/^PAYLOAD$/d' "$tmp/Violet64.sh" | base64 -d | gzip -dc | cmp "$tmp/monitor" -
mkdir -p ../dist
cp "$tmp/Violet64.sh" ../dist/
sha256sum ../dist/Violet64.sh
