#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../v4"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOTOOLCHAIN=local GOFLAGS=''
sh -n install
go test .
CGO_ENABLED=0 GOOS=android GOARCH=arm64 GOARM64=v8.0 go build -trimpath -ldflags='-s -w' -o "$tmp/monitor" main.go
hash=$(sha256sum "$tmp/monitor" | cut -d' ' -f1)
sed "s/HASH/$hash/" install > "$tmp/Violet40.sh"
gzip -cn -9 "$tmp/monitor" | base64 >> "$tmp/Violet40.sh"
sed '1,/^PAYLOAD$/d' "$tmp/Violet40.sh" | base64 -d | gzip -dc | cmp "$tmp/monitor" -
mkdir -p ../dist
cp "$tmp/Violet40.sh" ../dist/
sha256sum ../dist/Violet40.sh
