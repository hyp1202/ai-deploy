#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERSION="${1:-1.0.0}"
DIST="$ROOT/dist"
mkdir -p "$DIST"
find "$DIST" -maxdepth 1 -type f -name 'aideploy-doctor-*' -delete

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  os="${target%/*}"; arch="${target#*/}"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags='-s -w' -o "$DIST/ai-deploy-$VERSION-$os-$arch" "$ROOT/cmd/aideploy-doctor"
done
(cd "$DIST" && shasum -a 256 ai-deploy-* > checksums.txt)
echo "Release 产物已生成：$DIST"
