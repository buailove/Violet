#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
out="$PWD/dist"
mkdir -p "$out"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export CGO_ENABLED=0 GOOS=android GOARCH=arm64 GOARM64=v8.0
export GOFLAGS='' GOTOOLCHAIN=local
pack() (
  cd "$1"
  sh -n install
  go build -trimpath -ldflags='-s -w' -o "$tmp/monitor" main.go
  hash=$(sha256sum "$tmp/monitor" | cut -d' ' -f1)
  if [[ "$1" == preview ]]; then
    grep -Fq "$hash" ../install || { echo "Preview hash mismatch. Build with Go 1.24.6 on Linux amd64." >&2; exit 1; }
  fi
  sed "s/HASH/$hash/" install > "$out/$2"
  gzip -cn -9 "$tmp/monitor" | base64 >> "$out/$2"
  sed '1,/^PAYLOAD$/d' "$out/$2" | base64 -d | gzip -dc | cmp "$tmp/monitor" -
)
pack preview Violet3.sh
pack . Violet31.sh
cp legacy/Violet{,21}.command "$out/"
(cd "$out"; grep -E "  (Violet(21)?\.command|Violet3(1)?\.sh)$" ../SHA256SUMS | sha256sum -c -)
