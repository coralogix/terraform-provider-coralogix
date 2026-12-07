package validate_things_service

import (
	"context"
	"errors"
	"net/http"
)

type ValidateThing struct {
	Id          string
	Name        string
	Description *string
	Kind        *string
}

type CreateValidateThingRequest struct {
	Name        string
	Description *string
	Kind        *string
}

type UpdateValidateThingRequest struct {
	Name        *string
	Description *string
}

// Call is one request that the API received.
type Call struct {
	Op           string // "create" or "update"
	ValidateOnly bool
	ID           string
	Mask         string
	Create       *CreateValidateThingRequest
	Update       *UpdateValidateThingRequest
}

// Calls lists the requests that the API received. A request with validate_only=true fails with
// Rejected when it is set, and stores nothing. Any other request returns Stored.
var (
	Calls    []Call
	Rejected error
	Stored   ValidateThing
)

// ErrRejected is the error of a request that the API rejects.
var ErrRejected = errors.New("name is taken")

type ValidateThingsServiceAPIService struct{}

type ApiValidateThingsServiceCreateValidateThingRequest struct{ call Call }
type ApiValidateThingsServiceGetValidateThingRequest struct{}
type ApiValidateThingsServiceUpdateValidateThingRequest struct{ call Call }
type ApiValidateThingsServiceDeleteValidateThingRequest struct{}

func (*ValidateThingsServiceAPIService) ValidateThingsServiceCreateValidateThing(ctx context.Context) ApiValidateThingsServiceCreateValidateThingRequest {
	_ = ctx
	return ApiValidateThingsServiceCreateValidateThingRequest{call: Call{Op: "create"}}
}

func (*ValidateThingsServiceAPIService) ValidateThingsServiceGetValidateThing(ctx context.Context, id string) ApiValidateThingsServiceGetValidateThingRequest {
	_, _ = ctx, id
	return ApiValidateThingsServiceGetValidateThingRequest{}
}

func (*ValidateThingsServiceAPIService) ValidateThingsServiceUpdateValidateThing(ctx context.Context, id string) ApiValidateThingsServiceUpdateValidateThingRequest {
	_ = ctx
	return ApiValidateThingsServiceUpdateValidateThingRequest{call: Call{Op: "update", ID: id}}
}

func (*ValidateThingsServiceAPIService) ValidateThingsServiceDeleteValidateThing(ctx context.Context, id string) ApiValidateThingsServiceDeleteValidateThingRequest {
	_, _ = ctx, id
	return ApiValidateThingsServiceDeleteValidateThingRequest{}
}

func (r ApiValidateThingsServiceCreateValidateThingRequest) CreateValidateThingRequest(createValidateThingRequest CreateValidateThingRequest) ApiValidateThingsServiceCreateValidateThingRequest {
	r.call.Create = &createValidateThingRequest
	return r
}

func (r ApiValidateThingsServiceCreateValidateThingRequest) ValidateOnly(validateOnly bool) ApiValidateThingsServiceCreateValidateThingRequest {
	r.call.ValidateOnly = validateOnly
	return r
}

func (r ApiValidateThingsServiceUpdateValidateThingRequest) UpdateValidateThingRequest(updateValidateThingRequest UpdateValidateThingRequest) ApiValidateThingsServiceUpdateValidateThingRequest {
	r.call.Update = &updateValidateThingRequest
	return r
}

func (r ApiValidateThingsServiceUpdateValidateThingRequest) UpdateMask(updateMask string) ApiValidateThingsServiceUpdateValidateThingRequest {
	r.call.Mask = updateMask
	return r
}

func (r ApiValidateThingsServiceUpdateValidateThingRequest) ValidateOnly(validateOnly bool) ApiValidateThingsServiceUpdateValidateThingRequest {
	r.call.ValidateOnly = validateOnly
	return r
}

func execute(call Call) (*ValidateThing, *http.Response, error) {
	Calls = append(Calls, call)
	if call.ValidateOnly && Rejected != nil {
		return nil, &http.Response{StatusCode: http.StatusBadRequest}, Rejected
	}
	stored := Stored
	return &stored, nil, nil
}

func (r ApiValidateThingsServiceCreateValidateThingRequest) Execute() (*ValidateThing, *http.Response, error) {
	return execute(r.call)
}

func (ApiValidateThingsServiceGetValidateThingRequest) Execute() (*ValidateThing, *http.Response, error) {
	stored := Stored
	return &stored, nil, nil
}

func (r ApiValidateThingsServiceUpdateValidateThingRequest) Execute() (*ValidateThing, *http.Response, error) {
	return execute(r.call)
}

func (ApiValidateThingsServiceDeleteValidateThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, nil
}
