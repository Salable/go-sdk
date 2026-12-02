# Salable Go SDK

The official Go SDK for the [Salable](https://salable.app) API. It wraps the REST API for products, plans, subscriptions, and the rest of the Salable resources.

Module path: `github.com/salable/go-sdk`.

Supported Go versions: **1.26** and **1.27**.

Releases before `v1.0.0` are `v0.x`. Those versions can still change as the OpenAPI description settles. `v1.0.0` is the compatibility promise.

## Table of Contents

- [Getting Started](#getting-started)
  - [Installation](#installation)
  - [Initialisation](#initialisation)
- [CRUD Pattern](#crud-pattern)
- [Error Handling](#error-handling)
- [Query Parameters](#query-parameters)
- [Pagination](#pagination)

---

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

`NewSalable` is the only client. The default version is `v1`, the release pin, generated from the checked-in copy of `https://salable.app/openapi.yaml`. Every request sends that value on the `version` header, and the client reports it on `APIVersion`. Moving the pin is a new release.

Pass `WithAPIVersion` with the version string you want. The client sends that string on the `version` header of every request. The server answers with that version's routes, or falls back to v1 when the version is unknown or not yet live. The same call works for any later version identifier. No SDK change is required when a new version ships.

```go
client, err := salable.NewSalable(
	"your-api-key",
	salable.WithAPIVersion("version number"),
)
// e.g. v1, v2, v3, or any version the server supports
```

Before you switch, read the OpenAPI description for the version you are passing. v1 is published at `https://salable.app/openapi.yaml`. Later versions use the same host with a versioned filename, starting at `https://salable.app/openapi.v2.yaml`. Use the spec for the version you are on, or the one you are switching to, and confirm the routes and behaviour match what you need.

Use options when you need another origin or your own HTTP client. A client passed to `WithHTTPClient` replaces the default timeout, retries, and User-Agent, so set those on that client if you still want them.

```go
client, err := salable.NewSalable(
	"your-api-key",
	salable.WithBaseURL("https://salable.app"),
	salable.WithHTTPClient(&http.Client{Timeout: 10 * time.Second}),
)
```

---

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

---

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

---

## Query Parameters

Query parameters use Kiota's `RequestConfiguration`. `Limit` is an `*int32`. `IncludeArchived` is a `*bool`.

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
	limit := int32(20)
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

---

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
