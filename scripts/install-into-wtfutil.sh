#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
WTFUTIL_DIR="${1:-/Users/leonid/src/wtfutil}"

if [[ ! -d "$WTFUTIL_DIR" ]]; then
  echo "Error: wtfutil directory not found at $WTFUTIL_DIR" >&2
  exit 1
fi

echo "Syncing modules/macronx -> $WTFUTIL_DIR/modules/macronx"
mkdir -p "$WTFUTIL_DIR/modules/macronx"
cp "$REPO_DIR/modules/macronx/"*.go "$WTFUTIL_DIR/modules/macronx/"

if ! grep -q '"github.com/wtfutil/wtf/modules/macronx"' "$WTFUTIL_DIR/app/widget_maker.go"; then
  echo "Warning: macronx is not yet registered in $WTFUTIL_DIR/app/widget_maker.go" >&2
  exit 1
fi

echo "Running tests in $WTFUTIL_DIR/modules/macronx..."
(cd "$WTFUTIL_DIR" && go test ./modules/macronx/...)

echo "Installing wtfutil from $WTFUTIL_DIR..."
GOBIN="${GOBIN:-$(go env GOPATH)/bin}"
mkdir -p "$GOBIN"
(cd "$WTFUTIL_DIR" && GOBIN="$GOBIN" go install -ldflags="-s -w" .)
echo "Installed to $GOBIN/wtf"
