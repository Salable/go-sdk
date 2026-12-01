# Contributing

The supported Go versions are 1.26 and 1.27.

## Generated client

Do not edit files under `sdk/` or `versions/v2/sdk/`. Kiota overwrites those trees. Changes that should survive regeneration belong in `salable.go`, `versions/v2/salable.go`, or in `specs/`.

`specs/v1.yaml` is the pinned v1 description. `NewSalable` is generated from that file into `sdk/`, which keeps today's import path. Generation reads the checked-in spec. A dispatched release downloads the published spec, prepares it into `specs/v1.yaml`, regenerates, and commits that result as `fix: openapi spec updated`. Breaking changes to `specs/v1.yaml` do not land in place. They become the next version. To refresh v1 locally:

```bash
curl -fsSL https://salable.app/openapi.yaml -o specs/v1.raw.yaml
SOURCE=specs/v1.raw.yaml OUT=specs/v1.yaml ruby scripts/prepare-openapi.rb
rm -f specs/v1.raw.yaml
```

`specs/v2.yaml` is added only after `https://salable.app/openapi.v2.yaml` is published. `scripts/generate.sh` writes it to `versions/v2/sdk` with the package path `github.com/salable/go-sdk/versions/v2/sdk`. Do not put that package at `github.com/salable/go-sdk/v2`. Go treats a `/v2` module suffix as a new major module.

`scripts/prepare-openapi.rb` is safe to run again. It names anonymous object schemas, types `limit` as an integer and `includeArchived` as a boolean, adds 403 and 404 error bodies, and adds discriminators where object unions already expose a unique `const` property.

Regenerate the client with [Kiota](https://github.com/microsoft/kiota) 1.35:

```bash
./scripts/generate.sh
```

The script formats the tree and runs `go mod tidy`. Commit `specs/v1.yaml`, `sdk/` (including `sdk/kiota-lock.json`), `go.mod`, and `go.sum` together. When v2 exists, commit `specs/v2.yaml` and `versions/v2/sdk/` in the same change.

`import` is a Go keyword, so Kiota names the `/api/products/import` navigator `ImportEscaped`. `scripts/generate.sh` renames that method to `Import` without changing the HTTP path.

## Commits and versions

Use conventional commits. `feat` and `fix` drive minor and patch releases. A breaking spec change uses `feat!:` or a `BREAKING CHANGE:` footer.

The first public releases are `v0.x`. Those versions can still change shape. `v1.0.0` is the compatibility promise, after the OpenAPI names have settled.

```bash
go test ./...
go vet ./...
```
