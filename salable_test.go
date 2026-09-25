package salable

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	abstractions "github.com/microsoft/kiota-abstractions-go"
	"github.com/salable/go-sdk/sdk/api"
	"github.com/salable/go-sdk/sdk/models"
)

func TestNewSalableRejectsEmptyAPIKey(t *testing.T) {
	for _, apiKey := range []string{"", "   "} {
		client, err := NewSalable(apiKey)
		if err == nil || client != nil {
			t.Fatalf("NewSalable(%q) = (%v, %v), want an error", apiKey, client, err)
		}
	}
}

func TestNewSalableRejectsInvalidOptions(t *testing.T) {
	if _, err := NewSalable("key", WithBaseURL("not a url")); err == nil {
		t.Fatal("WithBaseURL accepted an invalid URL")
	}
	if _, err := NewSalable("key", WithHTTPClient(nil)); err == nil {
		t.Fatal("WithHTTPClient accepted a nil client")
	}
}

func TestDefaultClientHasTimeout(t *testing.T) {
	client, err := NewSalable("key")
	if err != nil {
		t.Fatal(err)
	}
	if client.httpClient.Timeout != DefaultTimeout {
		t.Fatalf("timeout = %s, want %s", client.httpClient.Timeout, DefaultTimeout)
	}
}

func TestWithHTTPClientUsesProvidedClient(t *testing.T) {
	custom := &http.Client{Timeout: 5 * time.Second}
	client, err := NewSalable("key", WithHTTPClient(custom))
	if err != nil {
		t.Fatal(err)
	}
	if client.httpClient != custom {
		t.Fatal("client did not keep the provided HTTP client")
	}
}

func TestProductsListAgainstTestServer(t *testing.T) {
	var (
		authHeader string
		userAgent  string
		path       string
		rawQuery   string
	)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")
		userAgent = r.Header.Get("User-Agent")
		path = r.URL.Path
		rawQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[],"hasMore":false,"nextCursor":"cursor-1","previousCursor":null}`)
	}))
	t.Cleanup(server.Close)

	client, err := NewSalable("secret-key", WithBaseURL(server.URL), withRoundTripper(server.Client().Transport))
	if err != nil {
		t.Fatal(err)
	}

	limit := int32(20)
	after := "cursor-from-previous-page"
	products, err := client.Api.Products().Get(context.Background(), &abstractions.RequestConfiguration[api.ProductsRequestBuilderGetQueryParameters]{
		QueryParameters: &api.ProductsRequestBuilderGetQueryParameters{
			Limit: &limit,
			After: &after,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if products == nil || products.GetNextCursor() == nil || *products.GetNextCursor() != "cursor-1" {
		t.Fatalf("next cursor = %v", products)
	}
	if authHeader != "Bearer secret-key" {
		t.Fatalf("Authorization = %q", authHeader)
	}
	if !strings.Contains(userAgent, "salable-go/") {
		t.Fatalf("User-Agent = %q", userAgent)
	}
	if path != "/api/products" {
		t.Fatalf("path = %q", path)
	}
	if !strings.Contains(rawQuery, "limit=20") || !strings.Contains(rawQuery, "after=cursor-from-previous-page") {
		t.Fatalf("query = %q", rawQuery)
	}
}

func TestAPIErrorIsErrorResponseBody(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"title":"Not found","detail":"missing product"}`)
	}))
	t.Cleanup(server.Close)

	client, err := NewSalable("secret-key", WithBaseURL(server.URL), withRoundTripper(server.Client().Transport))
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.Api.Products().ById("missing").Get(context.Background(), nil)
	var body *models.ErrorResponseBody
	if !errors.As(err, &body) {
		t.Fatalf("error = %T %v, want *models.ErrorResponseBody", err, err)
	}
	if body.ResponseStatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", body.ResponseStatusCode)
	}
}
