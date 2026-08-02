#!/usr/bin/env sh
set -eu

VERSION="${1:-}"
if [ -z "$VERSION" ]; then
  echo "用法：$0 <version>" >&2
  exit 1
fi

case "$(uname -s)" in Linux) OS=linux ;; Darwin) OS=darwin ;; *) echo "暂不支持当前系统" >&2; exit 1 ;; esac
case "$(uname -m)" in x86_64|amd64) ARCH=amd64 ;; arm64|aarch64) ARCH=arm64 ;; *) echo "暂不支持当前架构" >&2; exit 1 ;; esac

BASE_URL="${AIDEPLOY_RELEASE_BASE_URL:-https://github.com/hyp1202/ai-deploy/releases/download/v${VERSION}}"
NAME="ai-deploy-${VERSION}-${OS}-${ARCH}"
DESTINATION="${AIDEPLOY_INSTALL_DIR:-${HOME}/.local/bin}"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/ai-deploy.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT HUP INT TERM

download() {
  if command -v curl >/dev/null 2>&1; then curl --fail --location --proto '=https' --tlsv1.2 --output "$2" "$1"
  elif command -v wget >/dev/null 2>&1; then wget --https-only --output-document="$2" "$1"
  else echo "需要 curl 或 wget" >&2; exit 1; fi
}

download "$BASE_URL/$NAME" "$TMP/$NAME"
download "$BASE_URL/checksums.txt" "$TMP/checksums.txt"
(cd "$TMP" && grep "  $NAME\$" checksums.txt | shasum -a 256 -c -)
mkdir -p "$DESTINATION"
install -m 0755 "$TMP/$NAME" "$DESTINATION/ai-deploy"
echo "已安装：$DESTINATION/ai-deploy（运行 ai-deploy doctor）"
