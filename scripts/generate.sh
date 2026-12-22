#!/usr/bin/env bash
# Build one Kiota client per API version listed in versions.json, plus the
# constructors that select them. v1 is the plain client, salable.NewSalable(...),
# generated into ./sdk. Every later version is its own constructor,
# salable.NewSalableV2(...), generated into ./sdk/v2. That mapping is permanent:
# NewSalable never moves to a newer version. See CONTRIBUTING.md.
#
# Each entry's spec is a URL or a path relative to the repository root. To build a
# version from another spec without editing the map, set SALABLE_SPEC_<VERSION>,
# for example SALABLE_SPEC_V1=./openapi.yaml.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

kiota="${KIOTA:-kiota}"
map="versions.json"

# versions.json documents its own fields under "about" and "fields". Only the
# "versions" list is read.
list="$(mktemp)"
trap 'rm -f "$list"' EXIT
jq '.versions' "$map" > "$list"
module="github.com/salable/go-sdk"
out="sdk"
entry="versions_gen.go"

jq -e '
  type == "array" and length > 0
  and all(.[];
    (.version | type == "string" and test("^v[0-9]+$"))
    and (.spec | type == "string" and length > 0)
    and (.status == "active" or .status == "deprecated")
    and ((.sunset // "2000-01-01") | type == "string" and test("^[0-9]{4}-[0-9]{2}-[0-9]{2}$")))
  and ([.[].version] | length == (unique | length))
  and any(.[]; .status == "active")
' "$list" > /dev/null || {
  echo "generate: \"versions\" in $map must be a non-empty list of {version: \"vN\", spec, status: active|deprecated, sunset?: YYYY-MM-DD} with unique versions and at least one active" >&2
  exit 1
}

rm -rf "$out" specs "$entry"
mkdir -p specs

newest_active="$(jq -r '[.[] | select(.status == "active") | .version] | sort_by(ltrimstr("v") | tonumber) | last' "$list")"
newest_constructor="NewSalableV${newest_active#v}"
[[ "$newest_active" == "v1" ]] && newest_constructor="NewSalable"

plain="v1"
imports=""
clients=""
names=""
registry=""

# Oldest first, so v1 is written to ./sdk before later versions go beneath it.
while IFS=$'\t' read -r version spec status sunset; do
  upper="V${version#v}"
  override="SALABLE_SPEC_${upper}"
  spec="${!override:-$spec}"

  if [[ "$spec" =~ ^https?:// ]]; then
    curl -fsSL "$spec" -o "specs/$version.yaml"
    spec="specs/$version.yaml"
  fi
  [[ -f "$spec" ]] || { echo "generate: spec for $version not found at $spec" >&2; exit 1; }

  if [[ "$version" == "$plain" ]]; then
    dir="$out"
    type="Salable"
    sdk_alias="sdk"
    api_alias="api"
    imports+="	\"$module/sdk\"
	\"$module/sdk/api\"
"
  else
    dir="$out/$version"
    type="Salable$upper"
    sdk_alias="sdk$version"
    api_alias="api$version"
    imports+="	$sdk_alias \"$module/sdk/$version\"
	$api_alias \"$module/sdk/$version/api\"
"
  fi

  "$kiota" generate \
    --openapi "$spec" \
    --output "./$dir" \
    --language go \
    --class-name Salable \
    --namespace-name "$module/$dir" \
    --exclude-backward-compatible \
    --log-level error

  # Kiota names the builder for /api/products/import ImportEscaped because
  # import is a Go keyword. Publish it as Import.
  products_builder="$dir/api/products_request_builder.go"
  if [[ -f "$products_builder" ]]; then
    sed -i.bak 's/ImportEscaped/Import/g' "$products_builder"
    rm -f "$products_builder.bak"
  fi

  deprecated=""
  if [[ "$status" == "deprecated" ]]; then
    message="Salable API $version is deprecated"
    [[ -n "$sunset" ]] && message+=" and stops working after $sunset"
    message+=". Use $newest_constructor."
    deprecated="//
// Deprecated: $message
"
  fi

  names+="${names:+, }\"$version\""
  registry+="	{version: \"$version\", constructor: \"New$type\", build: func(apiKey string, opts ...Option) (builtClient, error) { return New$type(apiKey, opts...) }},
"
  clients+="
// $type is a reusable client for Salable API $version. Api is safe for concurrent use.
// Create one with New$type.
${deprecated}type $type struct {
	// Api is the root request builder for Salable API $version.
	Api *$api_alias.ApiRequestBuilder

	// APIVersion is the API version this client was built for, sent on the
	// version header of every request.
	APIVersion string

	httpClient *http.Client
}

// New$type returns a client for Salable API $version. Its request builders and
// models are the $version shapes, and every request sends version: $version.
// It sends apiKey as a Bearer token. An empty apiKey is rejected. The client
// uses a 30 second timeout, retries 429, 503, and 504 responses, and sets a
// salable-go User-Agent unless WithHTTPClient replaces that pipeline.
${deprecated}func New$type(apiKey string, opts ...Option) (*$type, error) {
	adapter, httpClient, err := newRuntime(apiKey, \"$version\", opts...)
	if err != nil {
		return nil, err
	}
	return &$type{
		Api:        $sdk_alias.NewSalable(adapter).Api(),
		APIVersion: \"$version\",
		httpClient: httpClient,
	}, nil
}

func (c *$type) apiVersion() string       { return c.APIVersion }
func (c *$type) transport() *http.Client { return c.httpClient }
"
done < <(jq -r 'sort_by(.version | ltrimstr("v") | tonumber) | .[] | [.version, .spec, .status, (.sunset // "")] | join("\t")' "$list")

cat > "$entry" <<GO
// Code generated by scripts/generate.sh from versions.json. DO NOT EDIT.

package salable

import (
	"net/http"

$imports)

// APIVersions lists the API versions this module was built with, oldest first.
func APIVersions() []string {
	return []string{$names}
}

// builtClients has one entry per version in versions.json. Tests use it to
// check every version without naming one.
var builtClients = []struct {
	version     string
	constructor string
	build       func(apiKey string, opts ...Option) (builtClient, error)
}{
$registry}
$clients
GO

gofmt -w salable.go "$entry" "$out"
if [[ -f salable_test.go ]]; then
  gofmt -w salable_test.go
fi

go mod tidy
