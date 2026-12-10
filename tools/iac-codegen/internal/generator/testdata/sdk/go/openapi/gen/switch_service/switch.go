package switch_service

import (
	"context"
	"net/http"
)

type SwitchConfig struct {
	Bucket   *string
	Disabled *bool
}

type SetConfigRequest struct {
	Bucket *string
}

type GetConfigResponse struct {
	Config *SwitchConfig
}

// APIError is an error answer of the fake API.
type APIError struct {
	Status int
	Text   string
}

func (e APIError) Error() string   { return e.Text }
func (e APIError) StatusCode() int { return e.Status }
func (e APIError) Body() []byte    { return []byte(e.Text) }

// Stored is the configuration of the fake API. Set replaces the bucket and, when SetEnables is on,
// also switches the archive on, a side effect that the resource must undo. Disable and Enable set
// Disabled, and DisableErr answers Disable. Calls lists the calls in order. Tests of the
// generated resource set and read them.
var (
	Stored     *SwitchConfig
	SetEnables bool
	DisableErr error
	Calls      []string
)

type SwitchServiceAPIService struct{}

type ApiSwitchServiceGetConfigRequest struct{}
type ApiSwitchServiceSetConfigRequest struct{ body SetConfigRequest }
type ApiSwitchServiceDisableRequest struct{}
type ApiSwitchServiceEnableRequest struct{}

func (*SwitchServiceAPIService) SwitchServiceGetConfig(ctx context.Context) ApiSwitchServiceGetConfigRequest {
	_ = ctx
	return ApiSwitchServiceGetConfigRequest{}
}

func (*SwitchServiceAPIService) SwitchServiceSetConfig(ctx context.Context) ApiSwitchServiceSetConfigRequest {
	_ = ctx
	return ApiSwitchServiceSetConfigRequest{}
}

func (*SwitchServiceAPIService) SwitchServiceDisable(ctx context.Context) ApiSwitchServiceDisableRequest {
	_ = ctx
	return ApiSwitchServiceDisableRequest{}
}

func (*SwitchServiceAPIService) SwitchServiceEnable(ctx context.Context) ApiSwitchServiceEnableRequest {
	_ = ctx
	return ApiSwitchServiceEnableRequest{}
}

func (r ApiSwitchServiceSetConfigRequest) SetConfigRequest(setConfigRequest SetConfigRequest) ApiSwitchServiceSetConfigRequest {
	r.body = setConfigRequest
	return r
}

func (ApiSwitchServiceGetConfigRequest) Execute() (*GetConfigResponse, *http.Response, error) {
	Calls = append(Calls, "get")
	if Stored == nil {
		return nil, nil, APIError{Status: http.StatusNotFound, Text: "Not Found"}
	}
	config := *Stored
	return &GetConfigResponse{Config: &config}, nil, nil
}

func (r ApiSwitchServiceSetConfigRequest) Execute() (map[string]interface{}, *http.Response, error) {
	Calls = append(Calls, "set")
	disabled := false
	if Stored != nil && Stored.Disabled != nil && !SetEnables {
		disabled = *Stored.Disabled
	}
	Stored = &SwitchConfig{Bucket: r.body.Bucket, Disabled: &disabled}
	return map[string]interface{}{}, nil, nil
}

func (ApiSwitchServiceDisableRequest) Execute() (map[string]interface{}, *http.Response, error) {
	Calls = append(Calls, "disable")
	if DisableErr != nil {
		return nil, nil, DisableErr
	}
	disabled := true
	Stored.Disabled = &disabled
	return map[string]interface{}{}, nil, nil
}

func (ApiSwitchServiceEnableRequest) Execute() (map[string]interface{}, *http.Response, error) {
	Calls = append(Calls, "enable")
	disabled := false
	Stored.Disabled = &disabled
	return map[string]interface{}{}, nil, nil
}
