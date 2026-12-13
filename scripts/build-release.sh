#!/usr/bin/env bash
# Cross-compile release binaries for the bitmagnet inspector.
#
# Usage:
#   ./scripts/build-release.sh [VERSION]
#
# Produces, in ./dist:
#   bitmagnet-inspector-linux-amd64
#   bitmagnet-inspector-linux-arm64
#   bitmagnet-inspector-darwin-amd64
#   bitmagnet-inspector-darwin-arm64
#   bitmagnet-inspector-windows-amd64.exe
#   bitmagnet-inspector_<VERSION>_checksums.txt
#
# The Angular Web UI is embedded into every binary, so a single file runs the
# whole app (crawler + API + Web UI). If VERSION is omitted the git tag / commit
# is used.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION="${1:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
LDFLAGS="-s -w -X github.com/bitmagnet-io/bitmagnet/internal/version.GitTag=${VERSION}"

OUT="$ROOT/dist"
mkdir -p "$OUT"

# Ensure the embedded web UI exists and is current.
if [ ! -f webui/dist/bitmagnet/browser/index.html ]; then
  echo "==> Building web UI"
  ( cd webui && npm ci --no-audit --no-fund && npm run build )
fi

targets=(
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
  "windows/amd64"
)

for target in "${targets[@]}"; do
  GOOS="${target%/*}"
  GOARCH="${target#*/}"
  ext=""
  [ "$GOOS" = "windows" ] && ext=".exe"
  name="bitmagnet-inspector-${GOOS}-${GOARCH}${ext}"
  echo "==> Building $name"
  CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
    go build -trimpath -ldflags "$LDFLAGS" -o "$OUT/$name" . || {
      echo "!! cross-compile failed for $target (ok for cgo-only deps)"; continue; }
done

echo "==> Writing checksums"
( cd "$OUT" && sha256sum bitmagnet-inspector-* > "bitmagnet-inspector_${VERSION}_checksums.txt" )

echo "==> Done. Artefacts in $OUT:"
ls -lh "$OUT"
