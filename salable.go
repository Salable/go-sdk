// Package salable is the official Go SDK for the Salable API.
//
// Construct one client with NewSalable and reuse it. Resource calls use the
// Kiota request builders exposed on Salable.Api.
//
// NewSalable is the client for API v1, permanently. Each later API version has
// its own constructor and client type, for example NewSalableV2. A client
// carries its version's request builders and models and sends the same version
// on the version header of every request, so the two cannot disagree.
// APIVersions lists the versions in this module.
//
// This file holds what every version shares and names no version. The clients
// and constructors are generated into versions_gen.go from versions.json.
package salable

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"time"

	abstractions "github.com/microsoft/kiota-abstractions-go"
	"github.com/microsoft/kiota-abstractions-go/authentication"
	"github.com/microsoft/kiota-abstractions-go/serialization"
	khttp "github.com/microsoft/kiota-http-go"
	jsonserialization "github.com/microsoft/kiota-serialization-json-go"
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

// jsonFallbackParseNodeFactory reads a JSON body when a response is labeled
// text/plain. Kiota's text parser rejects objects, which surfaces as
// "text does not support structured data" on create and update calls.
type jsonFallbackParseNodeFactory struct{}

func (jsonFallbackParseNodeFactory) GetValidContentType() (string, error) {
	return "", errors.New("the factory supports multiple content types")
}

func (jsonFallbackParseNodeFactory) GetRootParseNode(contentType string, content []byte) (serialization.ParseNode, error) {
	mediaType := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	if mediaType == "text/plain" {
		if looksLikeJSON(content) {
			return jsonserialization.NewJsonParseNodeFactory().GetRootParseNode("application/json", content)
		}
		snippet := string(bytes.TrimSpace(content))
		if len(snippet) > 200 {
			snippet = snippet[:200]
		}
		return nil, fmt.Errorf("salable: server returned text/plain instead of JSON: %s", snippet)
	}
	return serialization.DefaultParseNodeFactoryInstance.GetRootParseNode(contentType, content)
}

func looksLikeJSON(content []byte) bool {
	trimmed := bytes.TrimSpace(content)
	return len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[')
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

// builtClient is what every generated client type has in common.
type builtClient interface {
	apiVersion() string
	transport() *http.Client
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
// middleware. Set those on the client you pass in when you need them. The
// version header is still sent, and the client you pass is not modified.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(options *clientOptions) error {
		if httpClient == nil {
			return errors.New("salable: http client is nil")
		}
		options.httpClient = httpClient
		return nil
	}
}

// newRuntime builds one request adapter for one client instance.
// The version header is set on that adapter's client after any caller-supplied
// HTTP client, so a custom client cannot drop it.
func newRuntime(apiKey string, apiVersion string, opts ...Option) (abstractions.RequestAdapter, *http.Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, nil, errors.New("salable: api key is required")
	}

	options, err := applyOptions(opts)
	if err != nil {
		return nil, nil, err
	}

	authProvider, err := authentication.NewApiKeyAuthenticationProvider(
		"Bearer "+apiKey,
		"Authorization",
		authentication.HEADER_KEYLOCATION,
	)
	if err != nil {
		return nil, nil, err
	}

	httpClient := options.httpClient
	if httpClient == nil {
		httpClient, err = defaultHTTPClient(options.roundTripper)
		if err != nil {
			return nil, nil, err
		}
	}
	httpClient = clientWithVersionHeader(httpClient, apiVersion)

	adapter, err := khttp.NewNetHttpRequestAdapterWithParseNodeFactoryAndSerializationWriterFactoryAndHttpClient(
		authProvider,
		jsonFallbackParseNodeFactory{},
		nil,
		httpClient,
	)
	if err != nil {
		return nil, nil, err
	}
	adapter.SetBaseUrl(options.baseURL)
	return adapter, httpClient, nil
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

// versionHeaderTransport sends the client's API version on every request.
type versionHeaderTransport struct {
	base    http.RoundTripper
	version string
}

func (t versionHeaderTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("version", t.version)
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req)
}

// clientWithVersionHeader returns a client that sends version without
// changing the caller's client.
func clientWithVersionHeader(client *http.Client, version string) *http.Client {
	clone := *client
	clone.Transport = versionHeaderTransport{base: client.Transport, version: version}
	return &clone
}

func applyOptions(opts []Option) (clientOptions, error) {
	options := clientOptions{
		baseURL: DefaultBaseURL,
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(&options); err != nil {
			return clientOptions{}, err
		}
	}
	return options, nil
}

func defaultHTTPClient(roundTripper http.RoundTripper) (*http.Client, error) {
	userAgent := khttp.NewUserAgentHandlerOptions()
	userAgent.ProductName = productName
	userAgent.ProductVersion = Version()

	retry := &khttp.RetryHandlerOptions{
		MaxRetries:   3,
		DelaySeconds: 2,
		ShouldRetry:  shouldRetry,
	}
	// Salable parses the raw body as JSON. Kiota's default middleware gzips it
	// and only retries when the server returns 415, which this API does not.
	compression := khttp.NewCompressionOptions(false)

	middlewares, err := khttp.GetDefaultMiddlewaresWithOptions(userAgent, retry, &compression)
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

// shouldRetry allows another attempt only when the server never answered or
// asked the client to wait. Successful writes and other client errors stay put.
func shouldRetry(_ time.Duration, _ int, _ *http.Request, resp *http.Response) bool {
	if resp == nil {
		return true
	}
	switch resp.StatusCode {
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return true
	default:
		return false
	}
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
