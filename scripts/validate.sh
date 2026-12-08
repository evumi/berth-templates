#!/bin/sh
# Validate templates/*.yaml with Berth's own loader and installer.
#   scripts/validate.sh <path to a github.com/evumi/berth checkout>
# The test file is copied into the checkout for the run and removed afterwards; nothing else
# in the checkout changes.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
berth=${1:?usage: scripts/validate.sh <berth checkout>}
berth=$(cd "$berth" && pwd)
pkg="$berth/internal/panel/templates"
test -f "$pkg/templates.go" || { echo "not a Berth checkout: $berth" >&2; exit 1; }
dst="$pkg/zz_external_catalog_test.go"
test ! -e "$dst" || { echo "$dst already exists" >&2; exit 1; }
cp "$root/validate/external_catalog_test.go" "$dst"
trap 'rm -f "$dst"' EXIT INT TERM
(cd "$root" && go run ./cmd/build -o dist)
cd "$berth"
BERTH_TEMPLATES_DIR="$root/templates" BERTH_CATALOG_JSON="$root/dist/catalog.json" go test -count=1 -run 'TestExternalCatalog' -v ./internal/panel/templates/
