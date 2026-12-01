package v2

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/salable/go-sdk"
)

func TestNewSalableRejectsEmptyAPIKey(t *testing.T) {
	client, err := NewSalable("  ")
	if err == nil || client != nil {
		t.Fatalf("NewSalable = (%v, %v), want an error", client, err)
	}
}

func TestV1AndV2ClientsAreSeparateInstances(t *testing.T) {
	var paths []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[],"hasMore":false,"nextCursor":"cursor-1","previousCursor":null}`)
	}))
	t.Cleanup(server.Close)

	pinned, err := salable.NewSalable("secret-key", salable.WithBaseURL(server.URL), salable.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	next, err := NewSalable("secret-key", WithBaseURL(server.URL), WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	if pinned.APIVersion != salable.PinnedAPIVersion {
		t.Fatalf("pinned version = %q", pinned.APIVersion)
	}
	if next.APIVersion != APIVersion {
		t.Fatalf("v2 version = %q", next.APIVersion)
	}
	if pinned.APIVersion == next.APIVersion {
		t.Fatal("v1 and v2 clients report the same API version")
	}
	if next.HTTPClient() == nil {
		t.Fatal("missing http client")
	}

	ctx := context.Background()
	if _, err = pinned.Api.Products().Get(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = next.Api.Products().Get(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 || paths[0] != "/api/products" || paths[1] != "/api/products" {
		t.Fatalf("paths = %v", paths)
	}
}
