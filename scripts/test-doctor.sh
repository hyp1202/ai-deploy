#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/aideploy-doctor-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

cd "$ROOT"
go test ./...
go vet ./...
go build -trimpath -o "$TMP/ai-deploy" ./cmd/aideploy-doctor
for demo in vue-springboot-mysql react-node-mysql vue-springboot-mysql-redis; do
  "$TMP/ai-deploy" doctor -project "$ROOT/examples/$demo" -output "$TMP/$demo.json" -markdown "$TMP/$demo.md"
  jq -e '.schemaVersion == "1.0" and .level == "A" and .result == "COMPATIBLE"' "$TMP/$demo.json" >/dev/null
  test -s "$ROOT/examples/$demo/doctor-report.json"
  test -s "$ROOT/examples/$demo/doctor-report.md"
done
echo "Doctor 与三套任务书指定 Demo 报告全部通过"
