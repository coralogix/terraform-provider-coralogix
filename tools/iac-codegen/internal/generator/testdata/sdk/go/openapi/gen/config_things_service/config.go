package config_things_service

import (
	"context"
	"net/http"
)

type ConfigRemote struct {
	Id               *string
	Hash             *string
	Name             *string
	RawConfiguration *string
	Selector         *ConfigSelectorResponse
}

type ConfigRemoteCreate struct {
	Name             *string
	RawConfiguration *string
	Selector         *ConfigSelectorRequest
}

type ConfigSelectorRequest struct {
	Attributes map[string]string
}

type ConfigSelectorResponse struct {
	Attributes map[string]string
}

type ConfigThing struct {
	Id       string
	Name     *string
	Settings *string
	Template *string
	Version  *string
	Ratio    *float32
	Retries  *int32
	Scale    *float64
	Marker   *bool
	Remotes  []ConfigRemote
	Labels   []string
	Metadata map[string]string
}

type CreateConfigThingRequest struct {
	Name     *string
	Settings *string
	Template *string
	Ratio    *float32
	Retries  *int32
	Scale    *float64
	Marker   *bool
	Remotes  []ConfigRemoteCreate
	Labels   []string
	Metadata map[string]string
}

type ReplaceConfigThingRequest struct {
	Name     *string
	Settings *string
	Ratio    *float32
	Retries  *int32
	Scale    *float64
	Marker   *bool
	Remotes  []ConfigRemoteCreate
	Labels   []string
	Metadata map[string]string
}

type ConfigThingsServiceAPIService struct{}

type ApiConfigThingsServiceCreateConfigThingRequest struct{}
type ApiConfigThingsServiceGetConfigThingRequest struct{}
type ApiConfigThingsServiceReplaceConfigThingRequest struct{}
type ApiConfigThingsServiceDeleteConfigThingRequest struct{}

func (*ConfigThingsServiceAPIService) ConfigThingsServiceCreateConfigThing(ctx context.Context) ApiConfigThingsServiceCreateConfigThingRequest {
	_ = ctx
	return ApiConfigThingsServiceCreateConfigThingRequest{}
}

func (*ConfigThingsServiceAPIService) ConfigThingsServiceGetConfigThing(ctx context.Context, id string) ApiConfigThingsServiceGetConfigThingRequest {
	_, _ = ctx, id
	return ApiConfigThingsServiceGetConfigThingRequest{}
}

func (*ConfigThingsServiceAPIService) ConfigThingsServiceReplaceConfigThing(ctx context.Context, id string) ApiConfigThingsServiceReplaceConfigThingRequest {
	_, _ = ctx, id
	return ApiConfigThingsServiceReplaceConfigThingRequest{}
}

func (*ConfigThingsServiceAPIService) ConfigThingsServiceDeleteConfigThing(ctx context.Context, id string) ApiConfigThingsServiceDeleteConfigThingRequest {
	_, _ = ctx, id
	return ApiConfigThingsServiceDeleteConfigThingRequest{}
}

func (r ApiConfigThingsServiceCreateConfigThingRequest) CreateConfigThingRequest(createConfigThingRequest CreateConfigThingRequest) ApiConfigThingsServiceCreateConfigThingRequest {
	_ = createConfigThingRequest
	return r
}

func (r ApiConfigThingsServiceReplaceConfigThingRequest) ReplaceConfigThingRequest(replaceConfigThingRequest ReplaceConfigThingRequest) ApiConfigThingsServiceReplaceConfigThingRequest {
	_ = replaceConfigThingRequest
	return r
}

func (ApiConfigThingsServiceCreateConfigThingRequest) Execute() (*ConfigThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiConfigThingsServiceGetConfigThingRequest) Execute() (*ConfigThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiConfigThingsServiceReplaceConfigThingRequest) Execute() (*ConfigThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiConfigThingsServiceDeleteConfigThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, nil
}

// ValidateOnly sets the AIP-163 validate_only query parameter of the Create call.
func (r ApiConfigThingsServiceCreateConfigThingRequest) ValidateOnly(validateOnly bool) ApiConfigThingsServiceCreateConfigThingRequest {
	_ = validateOnly
	return r
}

// ValidateOnly sets the AIP-163 validate_only query parameter of the Replace call.
func (r ApiConfigThingsServiceReplaceConfigThingRequest) ValidateOnly(validateOnly bool) ApiConfigThingsServiceReplaceConfigThingRequest {
	_ = validateOnly
	return r
}
