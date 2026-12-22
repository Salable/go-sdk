# Salable Go SDK

The official Go SDK for the [Salable](https://salable.app) API. It wraps the REST API for products, plans, subscriptions, and the rest of the Salable resources.

Module path: `github.com/salable/go-sdk`.

Requires **Go 1.26+**. The supported versions are **1.26** and **1.27**.

## Table of Contents

- [Getting Started](#getting-started)
  - [Installation](#installation)
  - [Initialisation](#initialisation)
  - [API versions](#api-versions)
  - [Options](#options)
- [CRUD Pattern](#crud-pattern)
- [Error Handling](#error-handling)
- [Query Parameters](#query-parameters)
- [Pagination](#pagination)
- [Contributing](#contributing)

## Getting Started

### Installation

```bash
go get github.com/salable/go-sdk
```

### Initialisation

Create one `Salable` client with your secret API key and reuse it. The default client calls `https://salable.app`, times out after 30 seconds, retries 429, 503, and 504, and sends a `salable-go/<version>` User-Agent.

```go
package main

import (
	"log"

	"github.com/salable/go-sdk"
)

func main() {
	client, err := salable.NewSalable("your-api-key")
	if err != nil {
		log.Fatal(err)
	}
	_ = client
}
```

Your API key is sent as a `Bearer` token on every request. Keep it out of source control.

### API versions

`salable.NewSalable(...)` is the client for API `v1`, and it always will be. It never moves to a newer version, so upgrading the module does not change which API version your code calls.

Each later API version is a separate constructor and client type. When `v2` is published it will be `salable.NewSalableV2(...)`:

```go
v1, err := salable.NewSalable("your-api-key")
v2, err := salable.NewSalableV2("your-api-key")
```

A client has its own version's request builders and models on `Api`, and sends that version on the `version` header of every request. The header always matches the types, so you cannot call one version of the API with another version's methods. Both clients can run side by side, so you can migrate call by call.

`v1` packages are `github.com/salable/go-sdk/sdk/api` and `github.com/salable/go-sdk/sdk/models`. Later versions get their own directory, for example `github.com/salable/go-sdk/sdk/v2/models`.

`salable.APIVersions()` lists the versions in the module you have installed. A client reports its own on `APIVersion`.

When an API version is deprecated, its constructor and client type carry a `// Deprecated:` comment naming the replacement and the date the version stops working. Editors and linters such as `staticcheck` flag it. A later major release removes it.

> **Two different version numbers.** Go puts a module's own major version in its import path, so a future major release of this SDK is `github.com/salable/go-sdk/v2`. That is the SDK's version and has nothing to do with the API version. The API version is the directory under `sdk/`. An import such as `github.com/salable/go-sdk/v2/sdk/v2/models` means SDK major 2, API v2, and `github.com/salable/go-sdk/v2/sdk/models` means SDK major 2, API v1.

### Options

Use options when you need another origin or your own HTTP client. A client passed to `WithHTTPClient` replaces the default timeout, retries, and User-Agent, so set those on that client if you still want them. It still sends the version header. The SDK does not change the client you pass.

```go
client, err := salable.NewSalable(
	"your-api-key",
	salable.WithBaseURL("https://salable.app"),
	salable.WithHTTPClient(&http.Client{Timeout: 10 * time.Second}),
)
```

## CRUD Pattern

Every resource uses the same request-builder pattern. Pass `nil` when you do not need query parameters or headers.

| Operation | Method | Example |
|-----------|--------|---------|
| List all  | `.Get(ctx, nil)` | `client.Api.Products().Get(ctx, nil)` |
| Get one   | `.ById(id).Get(ctx, nil)` | `client.Api.Products().ById(id).Get(ctx, nil)` |
| Create    | `.Post(ctx, body, nil)` | `client.Api.Products().Post(ctx, body, nil)` |
| Update    | `.ById(id).Put(ctx, body, nil)` | `client.Api.Products().ById(id).Put(ctx, body, nil)` |
| Delete    | `.ById(id).Delete(ctx, nil)` | `client.Api.Products().ById(id).Delete(ctx, nil)` |

Product import is `client.Api.Products().Import()`. The HTTP path remains `/api/products/import`.

## Error Handling

Non-2xx responses return an error. Statuses 400, 401, 403, 404, 405, 429, and 500 deserialize as `*models.ErrorResponseBody`. `ResponseStatusCode` is the HTTP status.

```go
package main

import (
	"context"
	"errors"
	"log"

	"github.com/salable/go-sdk"
	"github.com/salable/go-sdk/sdk/models"
)

func loadProduct(client *salable.Salable) error {
	product, err := client.Api.Products().ById("product-id").Get(context.Background(), nil)
	if err != nil {
		var body *models.ErrorResponseBody
		if errors.As(err, &body) {
			log.Printf("API error %d: %s", body.ResponseStatusCode, body.Error())
		}
		return err
	}
	_ = product
	return nil
}
```

| Status | Meaning |
|--------|---------|
| `400` | Bad request — check your request body |
| `401` | Unauthorised — check your API key |
| `403` | Forbidden — insufficient permissions |
| `404` | Resource not found |
| `429` | Rate limit exceeded. The default client retries this status. |
| `500` | Internal server error |

## Query Parameters

Query parameters use Kiota's `RequestConfiguration`. Types match the API: `Limit` is a `*string`, and `IncludeArchived` is a `*models.BooleanString` (`TRUE_BOOLEANSTRING` or `FALSE_BOOLEANSTRING`).

```go
package main

import (
	"context"
	"log"

	abstractions "github.com/microsoft/kiota-abstractions-go"
	"github.com/salable/go-sdk"
	"github.com/salable/go-sdk/sdk/api"
)

func listProducts(client *salable.Salable) error {
	limit := "20"
	after := "cursor-from-previous-page"
	products, err := client.Api.Products().Get(context.Background(), &abstractions.RequestConfiguration[api.ProductsRequestBuilderGetQueryParameters]{
		QueryParameters: &api.ProductsRequestBuilderGetQueryParameters{
			Limit: &limit,
			After: &after,
		},
	})
	if err != nil {
		return err
	}
	log.Printf("next cursor: %v", products.GetNextCursor())
	return nil
}
```

## Pagination

List responses include `nextCursor` and `previousCursor`. Pass the previous page's `nextCursor` as `After` to read the next page. Pass `previousCursor` as `Before` to read the previous page.

```go
page, err := client.Api.Products().Get(ctx, nil)
if err != nil {
	return err
}
if page.GetNextCursor() != nil {
	after := *page.GetNextCursor()
	next, err := client.Api.Products().Get(ctx, &abstractions.RequestConfiguration[api.ProductsRequestBuilderGetQueryParameters]{
		QueryParameters: &api.ProductsRequestBuilderGetQueryParameters{
			After: &after,
		},
	})
	if err != nil {
		return err
	}
	_ = next
}
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for how the client is generated and how API versions are added, deprecated, and removed.
