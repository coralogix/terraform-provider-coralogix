package validate_body_things_service

import (
	"context"
	"errors"
	"net/http"
)

type ValidateBodyThing struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Kind        *string `json:"kind,omitempty"`
}

// The request-level fields are properties of the body, as openapi-generator writes an optional
// property: a pointer with omitempty.
type CreateValidateBodyThingRequest struct {
	Name         string  `json:"name"`
	Description  *string `json:"description,omitempty"`
	Kind         *string `json:"kind,omitempty"`
	RequestId    *string `json:"requestId,omitempty"`
	ValidateOnly *bool   `json:"validateOnly,omitempty"`
}

type ReplaceValidateBodyThingRequest struct {
	Name         string  `json:"name"`
	Description  *string `json:"description,omitempty"`
	ValidateOnly *bool   `json:"validateOnly,omitempty"`
}

// Call is one request that the API received, with a copy of its body.
type Call struct {
	Op      string // "create" or "replace"
	ID      string
	Create  *CreateValidateBodyThingRequest
	Replace *ReplaceValidateBodyThingRequest
}

// ValidateOnly reports whether the body of the call has validateOnly=true.
func (c Call) ValidateOnly() bool {
	switch {
	case c.Create != nil:
		return c.Create.ValidateOnly != nil && *c.Create.ValidateOnly
	case c.Replace != nil:
		return c.Replace.ValidateOnly != nil && *c.Replace.ValidateOnly
	}
	return false
}

// Calls lists the requests that the API received. A request with validateOnly=true fails with
// Rejected when it is set, and stores nothing. Any other request returns Stored.
var (
	Calls    []Call
	Rejected error
	Stored   ValidateBodyThing
)

// ErrRejected is the error of a request that the API rejects.
var ErrRejected = errors.New("name is taken")

type ValidateBodyThingsServiceAPIService struct{}

type ApiValidateBodyThingsServiceCreateValidateBodyThingRequest struct{ call Call }
type ApiValidateBodyThingsServiceGetValidateBodyThingRequest struct{}
type ApiValidateBodyThingsServiceReplaceValidateBodyThingRequest struct{ call Call }
type ApiValidateBodyThingsServiceDeleteValidateBodyThingRequest struct{}

func (*ValidateBodyThingsServiceAPIService) ValidateBodyThingsServiceCreateValidateBodyThing(ctx context.Context) ApiValidateBodyThingsServiceCreateValidateBodyThingRequest {
	_ = ctx
	return ApiValidateBodyThingsServiceCreateValidateBodyThingRequest{call: Call{Op: "create"}}
}

func (*ValidateBodyThingsServiceAPIService) ValidateBodyThingsServiceGetValidateBodyThing(ctx context.Context, id string) ApiValidateBodyThingsServiceGetValidateBodyThingRequest {
	_, _ = ctx, id
	return ApiValidateBodyThingsServiceGetValidateBodyThingRequest{}
}

func (*ValidateBodyThingsServiceAPIService) ValidateBodyThingsServiceReplaceValidateBodyThing(ctx context.Context, id string) ApiValidateBodyThingsServiceReplaceValidateBodyThingRequest {
	_ = ctx
	return ApiValidateBodyThingsServiceReplaceValidateBodyThingRequest{call: Call{Op: "replace", ID: id}}
}

func (*ValidateBodyThingsServiceAPIService) ValidateBodyThingsServiceDeleteValidateBodyThing(ctx context.Context, id string) ApiValidateBodyThingsServiceDeleteValidateBodyThingRequest {
	_, _ = ctx, id
	return ApiValidateBodyThingsServiceDeleteValidateBodyThingRequest{}
}

func (r ApiValidateBodyThingsServiceCreateValidateBodyThingRequest) CreateValidateBodyThingRequest(createValidateBodyThingRequest CreateValidateBodyThingRequest) ApiValidateBodyThingsServiceCreateValidateBodyThingRequest {
	r.call.Create = &createValidateBodyThingRequest
	return r
}

func (r ApiValidateBodyThingsServiceReplaceValidateBodyThingRequest) ReplaceValidateBodyThingRequest(replaceValidateBodyThingRequest ReplaceValidateBodyThingRequest) ApiValidateBodyThingsServiceReplaceValidateBodyThingRequest {
	r.call.Replace = &replaceValidateBodyThingRequest
	return r
}

func execute(call Call) (*ValidateBodyThing, *http.Response, error) {
	Calls = append(Calls, call)
	if call.ValidateOnly() && Rejected != nil {
		return nil, &http.Response{StatusCode: http.StatusBadRequest}, Rejected
	}
	stored := Stored
	return &stored, nil, nil
}

func (r ApiValidateBodyThingsServiceCreateValidateBodyThingRequest) Execute() (*ValidateBodyThing, *http.Response, error) {
	return execute(r.call)
}

func (ApiValidateBodyThingsServiceGetValidateBodyThingRequest) Execute() (*ValidateBodyThing, *http.Response, error) {
	stored := Stored
	return &stored, nil, nil
}

func (r ApiValidateBodyThingsServiceReplaceValidateBodyThingRequest) Execute() (*ValidateBodyThing, *http.Response, error) {
	return execute(r.call)
}

func (ApiValidateBodyThingsServiceDeleteValidateBodyThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, nil
}
