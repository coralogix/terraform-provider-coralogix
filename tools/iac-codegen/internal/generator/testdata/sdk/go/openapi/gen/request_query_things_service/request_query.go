package request_query_things_service

import (
	"context"
	"errors"
	"net/http"
)

type RequestQueryThing struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

// The request-level fields are query parameters, so the bodies have only resource fields.
type CreateRequestQueryThingRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type UpdateRequestQueryThingRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// StatusError is an error that has an HTTP status, as the error of the real SDK has.
type StatusError struct{ Status int }

func (e StatusError) Error() string   { return http.StatusText(e.Status) }
func (e StatusError) StatusCode() int { return e.Status }

// Call is one request that the API received, with its query parameters.
type Call struct {
	Op           string // "create" or "update"
	RequestID    *string
	ValidateOnly bool
	ID           string
	Mask         string
	Create       *CreateRequestQueryThingRequest
	Update       *UpdateRequestQueryThingRequest
}

// Calls lists the requests that the API received. Each Create call that is no validate-only call
// first fails with the next status of CreateStatuses (0 is a call with no answer). Every other call
// returns Stored.
var (
	Calls          []Call
	CreateStatuses []int
	Stored         RequestQueryThing
	ErrTransient   = errors.New("transient")
)

type RequestQueryThingsServiceAPIService struct{}

type ApiRequestQueryThingsServiceCreateRequestQueryThingRequest struct{ call Call }
type ApiRequestQueryThingsServiceGetRequestQueryThingRequest struct{}
type ApiRequestQueryThingsServiceUpdateRequestQueryThingRequest struct{ call Call }
type ApiRequestQueryThingsServiceDeleteRequestQueryThingRequest struct{}

func (*RequestQueryThingsServiceAPIService) RequestQueryThingsServiceCreateRequestQueryThing(ctx context.Context) ApiRequestQueryThingsServiceCreateRequestQueryThingRequest {
	_ = ctx
	return ApiRequestQueryThingsServiceCreateRequestQueryThingRequest{call: Call{Op: "create"}}
}

func (*RequestQueryThingsServiceAPIService) RequestQueryThingsServiceGetRequestQueryThing(ctx context.Context, id string) ApiRequestQueryThingsServiceGetRequestQueryThingRequest {
	_, _ = ctx, id
	return ApiRequestQueryThingsServiceGetRequestQueryThingRequest{}
}

func (*RequestQueryThingsServiceAPIService) RequestQueryThingsServiceUpdateRequestQueryThing(ctx context.Context, id string) ApiRequestQueryThingsServiceUpdateRequestQueryThingRequest {
	_ = ctx
	return ApiRequestQueryThingsServiceUpdateRequestQueryThingRequest{call: Call{Op: "update", ID: id}}
}

func (*RequestQueryThingsServiceAPIService) RequestQueryThingsServiceDeleteRequestQueryThing(ctx context.Context, id string) ApiRequestQueryThingsServiceDeleteRequestQueryThingRequest {
	_, _ = ctx, id
	return ApiRequestQueryThingsServiceDeleteRequestQueryThingRequest{}
}

func (r ApiRequestQueryThingsServiceCreateRequestQueryThingRequest) CreateRequestQueryThingRequest(createRequestQueryThingRequest CreateRequestQueryThingRequest) ApiRequestQueryThingsServiceCreateRequestQueryThingRequest {
	r.call.Create = &createRequestQueryThingRequest
	return r
}

// RequestId is the setter that openapi-generator writes for the query parameter request_id.
func (r ApiRequestQueryThingsServiceCreateRequestQueryThingRequest) RequestId(requestId string) ApiRequestQueryThingsServiceCreateRequestQueryThingRequest {
	r.call.RequestID = &requestId
	return r
}

func (r ApiRequestQueryThingsServiceCreateRequestQueryThingRequest) ValidateOnly(validateOnly bool) ApiRequestQueryThingsServiceCreateRequestQueryThingRequest {
	r.call.ValidateOnly = validateOnly
	return r
}

func (r ApiRequestQueryThingsServiceUpdateRequestQueryThingRequest) UpdateRequestQueryThingRequest(updateRequestQueryThingRequest UpdateRequestQueryThingRequest) ApiRequestQueryThingsServiceUpdateRequestQueryThingRequest {
	r.call.Update = &updateRequestQueryThingRequest
	return r
}

func (r ApiRequestQueryThingsServiceUpdateRequestQueryThingRequest) UpdateMask(updateMask string) ApiRequestQueryThingsServiceUpdateRequestQueryThingRequest {
	r.call.Mask = updateMask
	return r
}

func (r ApiRequestQueryThingsServiceUpdateRequestQueryThingRequest) ValidateOnly(validateOnly bool) ApiRequestQueryThingsServiceUpdateRequestQueryThingRequest {
	r.call.ValidateOnly = validateOnly
	return r
}

func (r ApiRequestQueryThingsServiceCreateRequestQueryThingRequest) Execute() (*RequestQueryThing, *http.Response, error) {
	Calls = append(Calls, r.call)
	if !r.call.ValidateOnly && len(CreateStatuses) > 0 {
		status := CreateStatuses[0]
		CreateStatuses = CreateStatuses[1:]
		if status == 0 {
			return nil, nil, ErrTransient
		}
		return nil, &http.Response{StatusCode: status}, StatusError{Status: status}
	}
	stored := Stored
	return &stored, nil, nil
}

func (ApiRequestQueryThingsServiceGetRequestQueryThingRequest) Execute() (*RequestQueryThing, *http.Response, error) {
	stored := Stored
	return &stored, nil, nil
}

func (r ApiRequestQueryThingsServiceUpdateRequestQueryThingRequest) Execute() (*RequestQueryThing, *http.Response, error) {
	Calls = append(Calls, r.call)
	stored := Stored
	return &stored, nil, nil
}

func (ApiRequestQueryThingsServiceDeleteRequestQueryThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, nil
}
