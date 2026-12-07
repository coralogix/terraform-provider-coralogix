package put_id_things_service

import (
	"context"
	"net/http"
)

type PutIDThingEntry struct {
	Id   string
	Name string
}

type CreatePutIDThingEntry struct {
	Name string
}

type ReplacePutIDThingEntry struct {
	Id   *string
	Name string
}

type PutIDThingSlot struct {
	Id   int64
	Name string
}

type CreatePutIDThingSlot struct {
	Name string
}

type ReplacePutIDThingSlot struct {
	Id   *int64
	Name string
}

type PutIDThingLane struct {
	Id   int32
	Name string
}

type CreatePutIDThingLane struct {
	Name string
}

type ReplacePutIDThingLane struct {
	Id   *int32
	Name string
}

type PutIDThing struct {
	Id      string
	Name    string
	Entries []PutIDThingEntry
	Slots   []PutIDThingSlot
	Lanes   []PutIDThingLane
}

type CreatePutIDThingRequest struct {
	Name    string
	Entries []CreatePutIDThingEntry
	Slots   []CreatePutIDThingSlot
	Lanes   []CreatePutIDThingLane
}

type ReplacePutIDThingRequest struct {
	Name    string
	Entries []ReplacePutIDThingEntry
	Slots   []ReplacePutIDThingSlot
	Lanes   []ReplacePutIDThingLane
}

type PutIDThingsServiceAPIService struct{}

type ApiPutIDThingsServiceCreatePutIDThingRequest struct{}
type ApiPutIDThingsServiceGetPutIDThingRequest struct{}
type ApiPutIDThingsServiceReplacePutIDThingRequest struct{}
type ApiPutIDThingsServiceDeletePutIDThingRequest struct{}

func (*PutIDThingsServiceAPIService) PutIDThingsServiceCreatePutIDThing(ctx context.Context) ApiPutIDThingsServiceCreatePutIDThingRequest {
	_ = ctx
	return ApiPutIDThingsServiceCreatePutIDThingRequest{}
}

func (*PutIDThingsServiceAPIService) PutIDThingsServiceGetPutIDThing(ctx context.Context, id string) ApiPutIDThingsServiceGetPutIDThingRequest {
	_, _ = ctx, id
	return ApiPutIDThingsServiceGetPutIDThingRequest{}
}

func (*PutIDThingsServiceAPIService) PutIDThingsServiceReplacePutIDThing(ctx context.Context, id string) ApiPutIDThingsServiceReplacePutIDThingRequest {
	_, _ = ctx, id
	return ApiPutIDThingsServiceReplacePutIDThingRequest{}
}

func (*PutIDThingsServiceAPIService) PutIDThingsServiceDeletePutIDThing(ctx context.Context, id string) ApiPutIDThingsServiceDeletePutIDThingRequest {
	_, _ = ctx, id
	return ApiPutIDThingsServiceDeletePutIDThingRequest{}
}

func (r ApiPutIDThingsServiceCreatePutIDThingRequest) CreatePutIDThingRequest(createPutIDThingRequest CreatePutIDThingRequest) ApiPutIDThingsServiceCreatePutIDThingRequest {
	_ = createPutIDThingRequest
	return r
}

func (r ApiPutIDThingsServiceReplacePutIDThingRequest) ReplacePutIDThingRequest(replacePutIDThingRequest ReplacePutIDThingRequest) ApiPutIDThingsServiceReplacePutIDThingRequest {
	_ = replacePutIDThingRequest
	return r
}

func (ApiPutIDThingsServiceCreatePutIDThingRequest) Execute() (*PutIDThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiPutIDThingsServiceGetPutIDThingRequest) Execute() (*PutIDThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiPutIDThingsServiceReplacePutIDThingRequest) Execute() (*PutIDThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiPutIDThingsServiceDeletePutIDThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, nil
}

// ValidateOnly sets the AIP-163 validate_only query parameter of the Create call.
func (r ApiPutIDThingsServiceCreatePutIDThingRequest) ValidateOnly(validateOnly bool) ApiPutIDThingsServiceCreatePutIDThingRequest {
	_ = validateOnly
	return r
}

// ValidateOnly sets the AIP-163 validate_only query parameter of the Replace call.
func (r ApiPutIDThingsServiceReplacePutIDThingRequest) ValidateOnly(validateOnly bool) ApiPutIDThingsServiceReplacePutIDThingRequest {
	_ = validateOnly
	return r
}
