#!/usr/bin/env bash
# Build gorps for the host OS. Output goes to ./dist.
set -euo pipefail

cd "$(dirname "$0")/.."

VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
OUT_DIR="dist"
mkdir -p "$OUT_DIR"

FYNE="$(command -v fyne || true)"
if [[ -z "$FYNE" ]]; then
  FYNE="${GOBIN:-$(go env GOPATH)/bin}/fyne"
fi
if [[ ! -x "$FYNE" ]]; then
  echo "fyne CLI not found. Install with: go install fyne.io/tools/cmd/fyne@latest" >&2
  exit 1
fi

LDFLAGS="-s -w -X main.version=${VERSION}"

go_build() {
  go build -trimpath -ldflags "$LDFLAGS" -o "$1" .
}

fyne_package() {
  "$FYNE" package -os "$1" --release \
    --app-version "${VERSION#v}" \
    --name gorps \
    --executable "$2"
}

package_darwin() {
  rm -rf gorps.app
  go_build ./gorps
  fyne_package darwin ./gorps
  rm -f ./gorps

  local out="${OUT_DIR}/gorps-darwin.zip"
  rm -f "$out"
  zip -qr "$out" gorps.app
  rm -rf gorps.app
  echo "$out"
}

package_linux() {
  rm -f gorps.tar.xz
  go_build ./gorps
  fyne_package linux ./gorps
  rm -f ./gorps

  local out="${OUT_DIR}/gorps-linux-amd64.tar.xz"
  mv gorps.tar.xz "$out"
  echo "$out"
}

package_windows() {
  go_build ./gorps.exe
  fyne_package windows ./gorps.exe

  local out="${OUT_DIR}/gorps-windows-amd64.exe"
  mv gorps.exe "$out"
  echo "$out"
}

echo "Building gorps ${VERSION}"
case "$(uname -s)" in
  Darwin) package_darwin ;;
  Linux)  package_linux ;;
  MINGW*|MSYS*|CYGWIN*) package_windows ;;
  *) echo "unsupported OS: $(uname -s)" >&2; exit 1 ;;
esac

ls -lh "$OUT_DIR"
