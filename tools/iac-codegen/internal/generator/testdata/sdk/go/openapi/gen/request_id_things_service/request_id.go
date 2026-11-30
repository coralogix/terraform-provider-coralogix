package request_id_things_service

import (
	"context"
	"errors"
	"net/http"
)

type RequestIdThing struct {
	Id   *string
	Name *string
}

// The Create body has an idempotency key that Update does not have.
type CreateRequestIdThingBody struct {
	Name      *string
	RequestId *string
}

type UpdateRequestIdThingBody struct {
	Name *string
}

// StatusError is an error that has an HTTP status, as the error of the real SDK has.
type StatusError struct{ Status int }

func (e StatusError) Error() string   { return http.StatusText(e.Status) }
func (e StatusError) StatusCode() int { return e.Status }

type RequestIdThingsServiceAPIService struct{}

type ApiRequestIdThingsServiceCreateRequestIdThingRequest struct {
	body CreateRequestIdThingBody
}
type ApiRequestIdThingsServiceGetRequestIdThingRequest struct{}
type ApiRequestIdThingsServiceUpdateRequestIdThingRequest struct{ id string }
type ApiRequestIdThingsServiceDeleteRequestIdThingRequest struct{}

// Created lists the bodies that Create received. Each call first fails with the next status of
// CreateStatuses, and succeeds when the list is empty. Create returns Stored.
var (
	Created        []CreateRequestIdThingBody
	CreateStatuses []int
	Stored         RequestIdThing
	ErrTransient   = errors.New("transient")
)

func (*RequestIdThingsServiceAPIService) RequestIdThingsServiceCreateRequestIdThing(ctx context.Context) ApiRequestIdThingsServiceCreateRequestIdThingRequest {
	_ = ctx
	return ApiRequestIdThingsServiceCreateRequestIdThingRequest{}
}

func (*RequestIdThingsServiceAPIService) RequestIdThingsServiceGetRequestIdThing(ctx context.Context, id string) ApiRequestIdThingsServiceGetRequestIdThingRequest {
	_, _ = ctx, id
	return ApiRequestIdThingsServiceGetRequestIdThingRequest{}
}

func (*RequestIdThingsServiceAPIService) RequestIdThingsServiceUpdateRequestIdThing(ctx context.Context, id string) ApiRequestIdThingsServiceUpdateRequestIdThingRequest {
	_ = ctx
	return ApiRequestIdThingsServiceUpdateRequestIdThingRequest{id: id}
}

func (*RequestIdThingsServiceAPIService) RequestIdThingsServiceDeleteRequestIdThing(ctx context.Context, id string) ApiRequestIdThingsServiceDeleteRequestIdThingRequest {
	_, _ = ctx, id
	return ApiRequestIdThingsServiceDeleteRequestIdThingRequest{}
}

func (r ApiRequestIdThingsServiceCreateRequestIdThingRequest) CreateRequestIdThingBody(createRequestIdThingBody CreateRequestIdThingBody) ApiRequestIdThingsServiceCreateRequestIdThingRequest {
	r.body = createRequestIdThingBody
	return r
}

func (r ApiRequestIdThingsServiceUpdateRequestIdThingRequest) UpdateRequestIdThingBody(updateRequestIdThingBody UpdateRequestIdThingBody) ApiRequestIdThingsServiceUpdateRequestIdThingRequest {
	return r
}

func (r ApiRequestIdThingsServiceCreateRequestIdThingRequest) Execute() (*RequestIdThing, *http.Response, error) {
	Created = append(Created, r.body)
	if len(CreateStatuses) > 0 {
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

func (ApiRequestIdThingsServiceGetRequestIdThingRequest) Execute() (*RequestIdThing, *http.Response, error) {
	stored := Stored
	return &stored, nil, nil
}

func (r ApiRequestIdThingsServiceUpdateRequestIdThingRequest) Execute() (*RequestIdThing, *http.Response, error) {
	stored := Stored
	return &stored, nil, nil
}

func (ApiRequestIdThingsServiceDeleteRequestIdThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, nil
}
