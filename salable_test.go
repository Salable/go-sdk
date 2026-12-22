package salable

import (
	"context"
	"encoding/json"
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

// testAPIVersion is the API version the hand-written tests below are bound to
// through NewSalable. TestEveryBuiltVersionSendsItsOwnHeader covers the rest.
const testAPIVersion = "v1"

func TestNewSalableReportsItsVersion(t *testing.T) {
	client, err := NewSalable("key")
	if err != nil {
		t.Fatal(err)
	}
	if client.APIVersion != testAPIVersion {
		t.Fatalf("APIVersion = %q, want %q", client.APIVersion, testAPIVersion)
	}
}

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
	if client.httpClient.Timeout != custom.Timeout {
		t.Fatalf("timeout = %s, want %s", client.httpClient.Timeout, custom.Timeout)
	}
	if custom.Transport != nil {
		t.Fatal("caller HTTP client was modified")
	}
}

func TestCustomHTTPClientStillSendsVersionHeader(t *testing.T) {
	var versionHeader string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		versionHeader = r.Header.Get("version")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[],"hasMore":false}`)
	}))
	t.Cleanup(server.Close)

	client, err := NewSalable("secret-key", WithBaseURL(server.URL), WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = client.Api.Products().Get(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if versionHeader != testAPIVersion {
		t.Fatalf("version header = %q, want %q", versionHeader, testAPIVersion)
	}
}

// Covers every version in versions.json without naming one, so adding or
// removing a version needs no change here.
func TestEveryBuiltVersionSendsItsOwnHeader(t *testing.T) {
	versions := APIVersions()
	if len(versions) == 0 {
		t.Fatal("APIVersions is empty")
	}
	if len(builtClients) != len(versions) {
		t.Fatalf("builtClients has %d entries, APIVersions has %d", len(builtClients), len(versions))
	}

	for i, built := range builtClients {
		if built.version != versions[i] {
			t.Fatalf("builtClients[%d] = %q, APIVersions[%d] = %q", i, built.version, i, versions[i])
		}
		// v1 is the plain constructor. Every later version has its own.
		want := "NewSalable"
		if built.version != "v1" {
			want = "NewSalableV" + strings.TrimPrefix(built.version, "v")
		}
		if built.constructor != want {
			t.Fatalf("constructor for %s = %q, want %q", built.version, built.constructor, want)
		}

		var versionHeader string
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			versionHeader = r.Header.Get("version")
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{}`)
		}))

		client, err := built.build("secret-key", WithBaseURL(server.URL), withRoundTripper(server.Client().Transport))
		if err != nil {
			server.Close()
			t.Fatal(err)
		}
		response, err := client.transport().Get(server.URL + "/api/products")
		if err != nil {
			server.Close()
			t.Fatal(err)
		}
		_ = response.Body.Close()
		server.Close()

		if client.apiVersion() != built.version {
			t.Fatalf("apiVersion() = %q, want %q", client.apiVersion(), built.version)
		}
		if versionHeader != built.version {
			t.Fatalf("version header = %q, want %q", versionHeader, built.version)
		}
	}
}

func TestProductsListAgainstTestServer(t *testing.T) {
	var (
		authHeader    string
		versionHeader string
		userAgent     string
		path          string
		rawQuery      string
	)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")
		versionHeader = r.Header.Get("version")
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

	limit := "20"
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
	if versionHeader != testAPIVersion {
		t.Fatalf("version header = %q, want %q", versionHeader, testAPIVersion)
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

func TestProductsCreateSendsJSONBody(t *testing.T) {
	var (
		contentType     string
		contentEncoding string
		body            string
	)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Get("Content-Type")
		contentEncoding = r.Header.Get("Content-Encoding")
		payload, _ := io.ReadAll(r.Body)
		body = string(payload)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"data":{"id":"prod_123","name":"Demo Product","isActive":true}}`)
	}))
	t.Cleanup(server.Close)

	client, err := NewSalable("secret-key", WithBaseURL(server.URL), withRoundTripper(server.Client().Transport))
	if err != nil {
		t.Fatal(err)
	}

	request := models.NewCreateProductRequestSchema()
	name := "Demo Product"
	active := true
	request.SetName(&name)
	request.SetIsActive(&active)

	created, err := client.Api.Products().Post(context.Background(), request, nil)
	if err != nil {
		t.Fatalf("create product: %v", err)
	}
	if created == nil || created.GetData() == nil || created.GetData().GetId() == nil || *created.GetData().GetId() != "prod_123" {
		t.Fatalf("created = %#v", created)
	}
	if !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("Content-Type = %q", contentType)
	}
	if contentEncoding != "" {
		t.Fatalf("Content-Encoding = %q, request body must not be compressed", contentEncoding)
	}
	if !json.Valid([]byte(body)) {
		t.Fatalf("request body is not valid JSON: %q", body)
	}
	if !strings.Contains(body, `"name":"Demo Product"`) || !strings.Contains(body, `"isActive":true`) {
		t.Fatalf("body = %s", body)
	}
}

func TestProductsCreateReadsJSONLabeledTextPlain(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"data":{"id":"prod_text","name":"Demo Product","isActive":true}}`)
	}))
	t.Cleanup(server.Close)

	client, err := NewSalable("secret-key", WithBaseURL(server.URL), withRoundTripper(server.Client().Transport))
	if err != nil {
		t.Fatal(err)
	}

	request := models.NewCreateProductRequestSchema()
	name := "Demo Product"
	active := true
	request.SetName(&name)
	request.SetIsActive(&active)

	created, err := client.Api.Products().Post(context.Background(), request, nil)
	if err != nil {
		t.Fatalf("create product: %v", err)
	}
	if created == nil || created.GetData() == nil || created.GetData().GetId() == nil || *created.GetData().GetId() != "prod_text" {
		t.Fatalf("created = %#v", created)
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

func TestShouldRetry(t *testing.T) {
	if !shouldRetry(0, 0, nil, nil) {
		t.Fatal("missing response should retry")
	}
	for _, status := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		if !shouldRetry(0, 0, nil, &http.Response{StatusCode: status}) {
			t.Fatalf("status %d should retry", status)
		}
	}
	for _, status := range []int{http.StatusOK, http.StatusCreated, http.StatusBadRequest, http.StatusNotFound} {
		if shouldRetry(0, 0, nil, &http.Response{StatusCode: status}) {
			t.Fatalf("status %d should not retry", status)
		}
	}
}
