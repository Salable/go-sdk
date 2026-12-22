# Contributing

The supported Go versions are 1.26 and 1.27.

## API versions

`versions.json` lists the API versions this module ships. The PR and release workflows build exactly what it lists:

```json
{
  "about": "...",
  "fields": { "version": "...", "spec": "...", "status": "...", "sunset": "..." },
  "versions": [
    { "version": "v1", "spec": "https://salable.app/openapi.yaml", "status": "deprecated", "sunset": "2027-06-30" },
    { "version": "v2", "spec": "https://salable.app/openapi.v2.yaml", "status": "active" }
  ]
}
```

`about` and `fields` are documentation: they describe each property and when to change it, and the scripts ignore them. Only `versions` is read.

| Field | Meaning |
|-------|---------|
| `version` | `v` and a number. It is the value sent on the `version` header. `v1` is the plain constructor, `salable.NewSalable(...)`. Any other version has its own: `v2` gives `salable.NewSalableV2(...)`. |
| `spec` | URL of that version's OpenAPI description, or a path relative to the repository root. |
| `status` | `active` or `deprecated`. At least one entry must be active. |
| `sunset` | Optional `YYYY-MM-DD`. Quoted in the deprecation comment. |

To change what is published, edit this file, run `./scripts/generate.sh`, and commit the result. No hand-written file needs to change to add or deprecate a version.

`NewSalable` is `v1` permanently. Do not repoint it at a newer version: a module upgrade would then change which API version existing code calls, with no compile error where the shapes happen to match.

| Change | Edit | Commit type |
|--------|------|-------------|
| Add a version | Add an entry | `feat:` |
| Deprecate a version | Set `status` to `deprecated`, and `sunset` if there is a date | `feat:` |
| Remove a version | Delete the entry | `feat!:` |

Removing a version also means moving the hand-written tests and the README examples off it. `salable_test.go` is bound to `v1` through `NewSalable` and the `sdk/api` and `sdk/models` imports, and `go mod tidy` at the end of `generate.sh` fails until those imports are moved. Once `v1` is removed there is no `NewSalable` and nothing directly under `sdk/` except the later versions' directories.

## Generated client

Go modules install from the git tag, so the generated client is committed. Do not edit it by hand. `scripts/generate.sh` rebuilds all of it from `versions.json`:

- `sdk/`: the Kiota client for `v1`, at today's import paths.
- `sdk/v2/`, `sdk/v3/`, and so on: one Kiota client per later version.
- `versions_gen.go`: the `Salable` client and `NewSalable` for `v1`, the `SalableV2` client types and `NewSalableV2` constructors for later versions, and `APIVersions`.

Everything the versions share (authentication, retries, the User-Agent, the version header) is hand-written in `salable.go` and does not name a version. Changes that should survive regeneration belong there. Changes to the API surface belong in the published spec; the SDK generates from it unmodified.

The specs are not committed. `generate.sh` downloads each one into `specs/`, which git ignores, on every run. It needs [Kiota](https://github.com/microsoft/kiota) 1.40, `jq`, `curl`, and Go:

```bash
./scripts/generate.sh
go test ./...
go vet ./...
```

The script formats the tree and runs `go mod tidy`. Commit `sdk/` (including each `kiota-lock.json`), `versions_gen.go`, `go.mod`, and `go.sum` together.

`import` is a Go keyword, so Kiota names the `/api/products/import` navigator `ImportEscaped`. `scripts/generate.sh` renames that method to `Import` without changing the HTTP path.

## Checks

The PR workflow generates a client for each version in `versions.json` with Kiota 1.40.0, then checks formatting, vets, and tests on Go 1.26 and 1.27.

One test checks every built version without naming any: each has a constructor and sends its own `version` header.

## Commits and versions

Use conventional commits. `feat` and `fix` drive minor and patch releases. A breaking spec change uses `feat!:` or a `BREAKING CHANGE:` footer.

A push to `main` or `beta` runs the Release SDK workflow. The Salable API pipeline dispatches it when the published spec changes, and you can also run it by hand from the Actions tab. Every run downloads the spec for each version in `versions.json` once, runs the pull request checks on every supported Go version against those specs, then generates, tests, and releases from the same files. A dispatched run commits the regenerated client as `fix: openapi spec updated` so a patch version is cut. A push does the same only when the published spec has moved since the client was last committed. Either way the tag contains the client that was tested.

`v1.0.0` is released from `main`. A push to `main` tags the next stable version. The `beta` branch is the prerelease line. A breaking change is a major version, which in Go also changes the module path to `github.com/salable/go-sdk/v2`.

## Publishing

Go modules are published by the git tag: there is no registry upload. semantic-release commits the regenerated client, creates the tag, and writes `CHANGELOG.md`.
