#!/usr/bin/env bash
# Regenerate sdk/ from the checked-in v1 spec.
# The source is the copy of https://salable.app/openapi.yaml at specs/v1.yaml.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

kiota="${KIOTA:-kiota}"

"$kiota" generate \
  --openapi ./specs/v1.yaml \
  --output ./sdk \
  --language go \
  --class-name Salable \
  --namespace-name github.com/salable/go-sdk/sdk \
  --clean-output \
  --exclude-backward-compatible \
  --log-level error

# The HTTP path stays /api/products/import. Kiota renames the navigator
# because import is a Go keyword; publish it as Import.
products_builder="sdk/api/products_request_builder.go"
if [[ -f "$products_builder" ]]; then
  ruby -i -pe 'gsub("ImportEscaped", "Import")' "$products_builder"
fi

gofmt -w salable.go sdk
if [[ -f salable_test.go ]]; then
  gofmt -w salable_test.go
fi

go mod tidy
