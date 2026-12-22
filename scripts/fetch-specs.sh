#!/usr/bin/env bash
# Download the spec for every version in versions.json into one directory, as
# <version>.yaml. The release workflow runs this once and hands the same files to
# the test matrix and the release job, so what is tested is what is published.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

dest="${1:?usage: fetch-specs.sh <directory>}"
mkdir -p "$dest"

while IFS=$'\t' read -r version spec; do
  if [[ "$spec" =~ ^https?:// ]]; then
    curl -fsSL "$spec" -o "$dest/$version.yaml"
  else
    cp "$spec" "$dest/$version.yaml"
  fi
  echo "fetched $version: $(shasum -a 256 "$dest/$version.yaml" | cut -d' ' -f1)"
done < <(jq -r '.versions[] | [.version, .spec] | join("\t")' versions.json)
