package clientset

import "example.com/iac-test-sdk/go/openapi/gen/secret_things_service"

// SecretThings returns the client of the secretthing fixture. The fake API keeps no client state.
func (c *ClientSet) SecretThings() *secret_things_service.SecretThingsServiceAPIService {
	return &secret_things_service.SecretThingsServiceAPIService{}
}
