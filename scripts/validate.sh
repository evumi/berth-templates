#!/bin/sh
# Validate templates/*.yaml with Berth's own loader and installer.
#   scripts/validate.sh <path to a github.com/evumi/berth checkout> [template-id ...]
# With ids, the whole catalog is still loaded and built, but per-template checks run only for
# the named templates. The test file is added to the checkout's test package through a
# `go test -overlay` file, so the checkout is never written to and runs can overlap.
#   BERTH_TEMPLATES_DIR  templates directory (default: templates/ in this repository)
#   BERTH_DIST_DIR       keep the built catalog here (CI sets it to dist); default: a temp dir
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
berth=${1:?usage: scripts/validate.sh <berth checkout> [template-id ...]}
shift
berth=$(cd "$berth" && pwd)
pkg="$berth/internal/panel/templates"
test -f "$pkg/templates.go" || { echo "not a Berth checkout: $berth" >&2; exit 1; }
ids=$*
case $ids in *[!a-z0-9\ -]*) echo "template ids are lowercase letters, digits and dashes: $ids" >&2; exit 1 ;; esac
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM
tpldir=$(cd "${BERTH_TEMPLATES_DIR:-$root/templates}" && pwd)
dist=${BERTH_DIST_DIR:-$tmp/dist}
case $dist in /*) ;; *) dist="$PWD/$dist" ;; esac
(cd "$root" && go run ./cmd/build -templates "$tpldir" -o "$dist")
printf '{"Replace":{"%s/zz_external_catalog_test.go":"%s/validate/external_catalog_test.go"}}\n' "$pkg" "$root" >"$tmp/overlay.json"
cd "$berth"
BERTH_TEMPLATES_DIR="$tpldir" BERTH_CATALOG_JSON="$dist/catalog.json" BERTH_TEMPLATE_IDS="$ids" \
	go test -overlay "$tmp/overlay.json" -count=1 -run 'TestExternalCatalog' -v ./internal/panel/templates/
