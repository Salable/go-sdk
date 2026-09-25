// Package salable is the official Go SDK for the Salable API.
//
// Construct one client with NewSalable and reuse it. Resource calls use the
// Kiota request builders exposed on Salable.Api.
package salable

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"time"

	"github.com/microsoft/kiota-abstractions-go/authentication"
	"github.com/microsoft/kiota-abstractions-go/serialization"
	khttp "github.com/microsoft/kiota-http-go"
	jsonserialization "github.com/microsoft/kiota-serialization-json-go"
	"github.com/salable/go-sdk/sdk"
	"github.com/salable/go-sdk/sdk/api"
)

const (
	// DefaultBaseURL is the production Salable API origin.
	DefaultBaseURL = "https://salable.app"

	// DefaultTimeout is applied when the caller does not pass WithHTTPClient.
	DefaultTimeout = 30 * time.Second

	productName = "salable-go"
)

func init() {
	registerJSONSerialization()
}

func registerJSONSerialization() {
	parseNodeFactory := jsonserialization.NewJsonParseNodeFactory()
	writerFactory := jsonserialization.NewJsonSerializationWriterFactory()

	serialization.DefaultParseNodeFactoryInstance.Lock()
	serialization.DefaultParseNodeFactoryInstance.ContentTypeAssociatedFactories["application/json"] = parseNodeFactory
	serialization.DefaultParseNodeFactoryInstance.Unlock()

	serialization.DefaultSerializationWriterFactoryInstance.Lock()
	serialization.DefaultSerializationWriterFactoryInstance.ContentTypeAssociatedFactories["application/json"] = writerFactory
	serialization.DefaultSerializationWriterFactoryInstance.Unlock()
}

// Salable is a reusable API client. Api is safe for concurrent use.
type Salable struct {
	// Api is the root request builder for the Salable REST API.
	Api *api.ApiRequestBuilder

	httpClient *http.Client
}

// Option configures a Salable client.
type Option func(*clientOptions) error

type clientOptions struct {
	baseURL      string
	httpClient   *http.Client
	roundTripper http.RoundTripper
}

// WithBaseURL sets the API origin. The default is DefaultBaseURL.
func WithBaseURL(baseURL string) Option {
	return func(options *clientOptions) error {
		parsed, err := url.Parse(baseURL)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
			return fmt.Errorf("salable: invalid base URL %q", baseURL)
		}
		options.baseURL = strings.TrimRight(baseURL, "/")
		return nil
	}
}

// WithHTTPClient uses the provided client for every request.
//
// A custom client replaces the default timeout, retry handler, and User-Agent
// middleware. Set those on the client you pass in when you need them.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(options *clientOptions) error {
		if httpClient == nil {
			return errors.New("salable: http client is nil")
		}
		options.httpClient = httpClient
		return nil
	}
}

// NewSalable returns a client that sends apiKey as a Bearer token.
// An empty apiKey is rejected. The client uses a 30 second timeout, retries
// 429, 503, and 504 responses, and sets a salable-go User-Agent unless
// WithHTTPClient replaces that pipeline.
func NewSalable(apiKey string, opts ...Option) (*Salable, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("salable: api key is required")
	}

	options := clientOptions{baseURL: DefaultBaseURL}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(&options); err != nil {
			return nil, err
		}
	}

	authProvider, err := authentication.NewApiKeyAuthenticationProvider(
		"Bearer "+apiKey,
		"Authorization",
		authentication.HEADER_KEYLOCATION,
	)
	if err != nil {
		return nil, err
	}

	httpClient := options.httpClient
	if httpClient == nil {
		httpClient, err = defaultHTTPClient(options.roundTripper)
		if err != nil {
			return nil, err
		}
	}

	adapter, err := khttp.NewNetHttpRequestAdapterWithParseNodeFactoryAndSerializationWriterFactoryAndHttpClient(
		authProvider,
		nil,
		nil,
		httpClient,
	)
	if err != nil {
		return nil, err
	}
	adapter.SetBaseUrl(options.baseURL)

	client := sdk.NewSalable(adapter)
	return &Salable{
		Api:        client.Api(),
		httpClient: httpClient,
	}, nil
}

// withRoundTripper replaces the transport under the default middleware.
// Tests use it so an httptest TLS server can terminate HTTPS.
func withRoundTripper(roundTripper http.RoundTripper) Option {
	return func(options *clientOptions) error {
		if roundTripper == nil {
			return errors.New("salable: round tripper is nil")
		}
		options.roundTripper = roundTripper
		return nil
	}
}

func defaultHTTPClient(roundTripper http.RoundTripper) (*http.Client, error) {
	userAgent := khttp.NewUserAgentHandlerOptions()
	userAgent.ProductName = productName
	userAgent.ProductVersion = Version()

	retry := &khttp.RetryHandlerOptions{
		MaxRetries:   3,
		DelaySeconds: 2,
		ShouldRetry: func(time.Duration, int, *http.Request, *http.Response) bool {
			return true
		},
	}

	middlewares, err := khttp.GetDefaultMiddlewaresWithOptions(userAgent, retry)
	if err != nil {
		return nil, err
	}

	client := khttp.GetDefaultClient(middlewares...)
	if roundTripper != nil {
		client.Transport = khttp.NewCustomTransportWithParentTransport(roundTripper, middlewares...)
	}
	client.Timeout = DefaultTimeout
	return client, nil
}

// Version reports the module version when the binary was built with one,
// and 0.0.0 for a local checkout.
func Version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "0.0.0"
	}
	return strings.TrimPrefix(info.Main.Version, "v")
}
