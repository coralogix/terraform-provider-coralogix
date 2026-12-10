package null_things_service

import (
	"context"
	"net/http"
)

type NullPriority string

const (
	NULLPRIORITY_NULL_PRIORITY_UNSPECIFIED NullPriority = "NULL_PRIORITY_UNSPECIFIED"
	NULLPRIORITY_NULL_PRIORITY_HIGH        NullPriority = "NULL_PRIORITY_HIGH"
	NULLPRIORITY_NULL_PRIORITY_LOW         NullPriority = "NULL_PRIORITY_LOW"
)

type NullLimits struct {
	Max *int32
}

type NullTarget struct {
	Name *string
}

type NullThing struct {
	Id       string
	Title    *string
	Priority *NullPriority
	Limits   *NullLimits
	Targets  []NullTarget
}

type CreateNullThingRequest struct {
	Title    *string
	Priority *NullPriority
	Limits   *NullLimits
	Targets  []NullTarget
}

type ReplaceNullThingRequest struct {
	Title    *string
	Priority *NullPriority
	Limits   *NullLimits
	Targets  []NullTarget
}

type NullThingsServiceAPIService struct{}

type ApiNullThingsServiceCreateNullThingRequest struct {
	body CreateNullThingRequest
}
type ApiNullThingsServiceGetNullThingRequest struct{}
type ApiNullThingsServiceReplaceNullThingRequest struct {
	body ReplaceNullThingRequest
}
type ApiNullThingsServiceDeleteNullThingRequest struct{}

// Stored is what Get returns.
var Stored NullThing

func (*NullThingsServiceAPIService) NullThingsServiceCreateNullThing(ctx context.Context) ApiNullThingsServiceCreateNullThingRequest {
	_ = ctx
	return ApiNullThingsServiceCreateNullThingRequest{}
}

func (*NullThingsServiceAPIService) NullThingsServiceGetNullThing(ctx context.Context, id string) ApiNullThingsServiceGetNullThingRequest {
	_, _ = ctx, id
	return ApiNullThingsServiceGetNullThingRequest{}
}

func (*NullThingsServiceAPIService) NullThingsServiceReplaceNullThing(ctx context.Context, id string) ApiNullThingsServiceReplaceNullThingRequest {
	_, _ = ctx, id
	return ApiNullThingsServiceReplaceNullThingRequest{}
}

func (*NullThingsServiceAPIService) NullThingsServiceDeleteNullThing(ctx context.Context, id string) ApiNullThingsServiceDeleteNullThingRequest {
	_, _ = ctx, id
	return ApiNullThingsServiceDeleteNullThingRequest{}
}

func (r ApiNullThingsServiceCreateNullThingRequest) CreateNullThingRequest(createNullThingRequest CreateNullThingRequest) ApiNullThingsServiceCreateNullThingRequest {
	r.body = createNullThingRequest
	return r
}

func (r ApiNullThingsServiceReplaceNullThingRequest) ReplaceNullThingRequest(replaceNullThingRequest ReplaceNullThingRequest) ApiNullThingsServiceReplaceNullThingRequest {
	r.body = replaceNullThingRequest
	return r
}

func (r ApiNullThingsServiceCreateNullThingRequest) Execute() (*NullThing, *http.Response, error) {
	Stored = NullThing{Id: "thing-1", Title: r.body.Title, Limits: r.body.Limits, Targets: r.body.Targets}
	stored := Stored
	return &stored, nil, nil
}

func (ApiNullThingsServiceGetNullThingRequest) Execute() (*NullThing, *http.Response, error) {
	stored := Stored
	return &stored, nil, nil
}

func (r ApiNullThingsServiceReplaceNullThingRequest) Execute() (*NullThing, *http.Response, error) {
	Stored = NullThing{Id: "thing-1", Title: r.body.Title, Limits: r.body.Limits, Targets: r.body.Targets}
	stored := Stored
	return &stored, nil, nil
}

func (ApiNullThingsServiceDeleteNullThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return map[string]interface{}{}, nil, nil
}
