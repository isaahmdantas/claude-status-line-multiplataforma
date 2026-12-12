#!/usr/bin/env bash
# Gera os binários de todas as plataformas em ./dist (zip no Windows, tar.gz nos demais)
# e o arquivo checksums.txt (SHA-256).
#
# Uso: scripts/build.sh [versão]      ex.: scripts/build.sh v1.0.0
# Requer: Go 1.22+, tar e (zip ou Python). Funciona em Linux, macOS e Git Bash.
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${1:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
APP=claude-status-line
TARGETS="windows/amd64 windows/arm64 darwin/amd64 darwin/arm64 linux/amd64 linux/arm64"

rm -rf dist && mkdir -p dist
for target in $TARGETS; do
  os="${target%/*}"; arch="${target#*/}"
  bin="$APP"; [ "$os" = windows ] && bin="$APP.exe"
  stage="dist/.stage/${os}_${arch}"; mkdir -p "$stage"
  echo ">> $os/$arch"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "$stage/$bin" .
  cp README.md README.en.md LICENSE "$stage/" 2>/dev/null || true
  name="${APP}_${VERSION}_${os}_${arch}"
  if [ "$os" = windows ]; then
    if command -v zip >/dev/null; then
      (cd "$stage" && zip -q -r "../../$name.zip" .)
    else # fallback sem zip instalado (ex.: Git Bash no Windows)
      (cd "$stage" && python3 -m zipfile -c "../../$name.zip" * 2>/dev/null || python -m zipfile -c "../../$name.zip" *)
    fi
  else
    tar -C "$stage" -czf "dist/$name.tar.gz" .
  fi
done
rm -rf dist/.stage

cd dist
if command -v sha256sum >/dev/null; then sha256sum -- * > checksums.txt; else shasum -a 256 -- * > checksums.txt; fi
echo; cat checksums.txt
