// Package v2 is the Salable API v2 client.
//
// NewSalable builds one HTTP adapter for the instance and speaks only v2.
// WithBaseURL and WithHTTPClient are the same options as the pinned client.
//
// The Kiota tree for this version is generated from specs/v2.yaml into
// versions/v2/sdk. That spec is not published yet, so this preview binds the
// pinned v1 generated client. The package path and constructor stay.
package v2

import (
	"net/http"

	"github.com/salable/go-sdk"
	"github.com/salable/go-sdk/sdk"
	"github.com/salable/go-sdk/sdk/api"
)

const (
	// APIVersion is the API generation this package speaks.
	APIVersion = "v2"

	// DefaultBaseURL is the production Salable API origin.
	DefaultBaseURL = salable.DefaultBaseURL

	// DefaultTimeout is applied when the caller does not pass WithHTTPClient.
	DefaultTimeout = salable.DefaultTimeout
)

// WithBaseURL sets the API origin. The default is DefaultBaseURL.
var WithBaseURL = salable.WithBaseURL

// WithHTTPClient uses the provided client for every request.
//
// A custom client replaces the default timeout, retry handler, and User-Agent.
var WithHTTPClient = salable.WithHTTPClient

// Salable is a reusable v2 API client. Api is safe for concurrent use.
type Salable struct {
	// Api is the root request builder for this API version.
	Api *api.ApiRequestBuilder

	// APIVersion is the API generation this client was built for.
	APIVersion string

	httpClient *http.Client
}

// NewSalable returns a v2 client that sends apiKey as a Bearer token.
// Each call builds its own request adapter. An empty apiKey is rejected.
func NewSalable(apiKey string, opts ...salable.Option) (*Salable, error) {
	adapter, httpClient, err := salable.NewRuntime(apiKey, opts...)
	if err != nil {
		return nil, err
	}
	// specs/v2.yaml is not published yet. sdk.NewSalable is the pinned v1
	// client. generate.sh replaces this import when versions/v2/sdk exists.
	client := sdk.NewSalable(adapter)
	return &Salable{
		Api:        client.Api(),
		APIVersion: APIVersion,
		httpClient: httpClient,
	}, nil
}

// HTTPClient returns the HTTP client used for every request.
func (s *Salable) HTTPClient() *http.Client {
	return s.httpClient
}
