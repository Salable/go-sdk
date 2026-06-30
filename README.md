# Salable Go SDK

The official Go SDK for the [Salable](https://salable.app) API. An easy, type-safe wrapper that makes it simple to manage products, plans, subscriptions, and more.

## Table of Contents

- [Getting Started](#getting-started)
  - [Installation](#installation)
  - [Initialisation](#initialisation)
- [CRUD Pattern](#crud-pattern)
- [Error Handling](#error-handling)
- [Query Parameters](#query-parameters)

---

## Getting Started

### Installation

```bash
go get github.com/salable/go-sdk
```

### Initialisation

Create a single `Salable` instance using your secret API key. All API calls are made through this instance.

```go
import "github.com/salable/go-sdk"

client, err := salable.NewSalable("your-api-key")
if err != nil {
    log.Fatal(err)
}
```

> Your API key is sent as a `Bearer` token on every request. Keep it secure and out of version control.

---

## CRUD Pattern

Every resource follows the same fluent interface pattern:

| Operation | Method | Example |
|-----------|--------|---------|
| List all  | `.Get(ctx, nil)` | `client.Api.Products().Get(ctx, nil)` |
| Get one   | `.ById(id).Get(ctx, nil)` | `client.Api.Products().ById(id).Get(ctx, nil)` |
| Create    | `.Post(ctx, body, nil)` | `client.Api.Products().Post(ctx, body, nil)` |
| Update    | `.ById(id).Put(ctx, body, nil)` | `client.Api.Products().ById(id).Put(ctx, body, nil)` |
| Delete    | `.ById(id).Delete(ctx, nil)` | `client.Api.Products().ById(id).Delete(ctx, nil)` |

---

## Error Handling

All methods return an error for non-2xx responses:

```go
product, err := client.Api.Products().ById("product-id").Get(ctx, nil)
if err != nil {
    log.Printf("API error: %v", err)
    return
}
```

Common HTTP status codes returned:

| Status | Meaning |
|--------|---------|
| `400` | Bad request — check your request body |
| `401` | Unauthorised — check your API key |
| `403` | Forbidden — insufficient permissions |
| `404` | Resource not found |
| `429` | Rate limit exceeded |
| `500` | Internal server error |

---

## Query Parameters

Query parameters are passed via a request configuration object:

```go
products, err := client.Api.Products().Get(ctx, &sdk.ProductsRequestBuilderGetRequestConfiguration{
    QueryParameters: &sdk.ProductsRequestBuilderGetQueryParameters{
        Limit: ptr("20"),
        After: ptr("cursor-from-previous-page"),
    },
})
```

Pagination uses cursor-based `after` / `before` values returned in list responses.
