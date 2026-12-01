#!/usr/bin/env bash
# Regenerate sdk/ from the pinned OpenAPI document.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

kiota="${KIOTA:-kiota}"

# spec, output directory, Go package path.
# v1 stays at sdk/ so existing imports keep working.
# v2 is generated only after specs/v2.yaml is checked in.
versions=(
  "specs/v1.yaml|sdk|github.com/salable/go-sdk/sdk"
  "specs/v2.yaml|versions/v2/sdk|github.com/salable/go-sdk/versions/v2/sdk"
)

for entry in "${versions[@]}"; do
  IFS='|' read -r spec output namespace <<<"$entry"
  if [[ ! -f "$spec" ]]; then
    echo "skip ${spec} (not published)"
    continue
  fi

  "$kiota" generate \
    --openapi "$spec" \
    --output "$output" \
    --language go \
    --class-name Salable \
    --namespace-name "$namespace" \
    --clean-output \
    --exclude-backward-compatible \
    --log-level error

  # The HTTP path stays /api/products/import. Kiota renames the navigator
  # because import is a Go keyword; publish it as Import.
  products_builder="${output}/api/products_request_builder.go"
  if [[ -f "$products_builder" ]]; then
    ruby -i -pe 'gsub("ImportEscaped", "Import")' "$products_builder"
  fi
done

gofmt -w salable.go versions/v2/salable.go sdk
if [[ -d versions/v2/sdk ]]; then
  gofmt -w versions/v2/sdk
fi
if [[ -f salable_test.go ]]; then
  gofmt -w salable_test.go
fi

go mod tidy
