package salable

import (
	"github.com/microsoft/kiota-abstractions-go/authentication"
	khttp "github.com/microsoft/kiota-http-go"
	"github.com/salable/go-sdk/sdk"
)

type Salable struct {
	Api *sdk.ApiRequestBuilder
}

func NewSalable(apiKey string) (*Salable, error) {
	authProvider, err := authentication.NewApiKeyAuthenticationProvider(
		"Bearer "+apiKey,
		"Authorization",
		authentication.Header,
	)
	if err != nil {
		return nil, err
	}
	adapter, err := khttp.NewNetHttpRequestAdapter(authProvider)
	if err != nil {
		return nil, err
	}
	client := sdk.NewSalable(adapter)
	return &Salable{
		Api: client.GetApi(),
	}, nil
}
