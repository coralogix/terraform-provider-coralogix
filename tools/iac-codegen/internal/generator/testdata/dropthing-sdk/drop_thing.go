package drop_things_service

import (
	"context"
	"net/http"
)

type DropMode string

const (
	DROPMODE_DROP_MODE_UNSPECIFIED DropMode = "DROP_MODE_UNSPECIFIED"
	DROPMODE_DROP_MODE_FAST        DropMode = "DROP_MODE_FAST"
	DROPMODE_DROP_MODE_SLOW        DropMode = "DROP_MODE_SLOW"
)

type DropItem struct {
	Name    *string
	Managed *bool
	Mode    *DropMode
}

type DropThing struct {
	Id    string
	Title *string
	Items []DropItem
}

type CreateDropThingRequest struct {
	Title *string
	Items []DropItem
}

type ReplaceDropThingRequest struct {
	Title *string
	Items []DropItem
}

type DropThingsServiceAPIService struct{}

type ApiDropThingsServiceCreateDropThingRequest struct {
	body CreateDropThingRequest
}
type ApiDropThingsServiceGetDropThingRequest struct{}
type ApiDropThingsServiceReplaceDropThingRequest struct {
	body ReplaceDropThingRequest
}
type ApiDropThingsServiceDeleteDropThingRequest struct{}

// Stored is what Get returns.
var Stored DropThing

func (*DropThingsServiceAPIService) DropThingsServiceCreateDropThing(ctx context.Context) ApiDropThingsServiceCreateDropThingRequest {
	_ = ctx
	return ApiDropThingsServiceCreateDropThingRequest{}
}

func (*DropThingsServiceAPIService) DropThingsServiceGetDropThing(ctx context.Context, id string) ApiDropThingsServiceGetDropThingRequest {
	_, _ = ctx, id
	return ApiDropThingsServiceGetDropThingRequest{}
}

func (*DropThingsServiceAPIService) DropThingsServiceReplaceDropThing(ctx context.Context, id string) ApiDropThingsServiceReplaceDropThingRequest {
	_, _ = ctx, id
	return ApiDropThingsServiceReplaceDropThingRequest{}
}

func (*DropThingsServiceAPIService) DropThingsServiceDeleteDropThing(ctx context.Context, id string) ApiDropThingsServiceDeleteDropThingRequest {
	_, _ = ctx, id
	return ApiDropThingsServiceDeleteDropThingRequest{}
}

func (r ApiDropThingsServiceCreateDropThingRequest) CreateDropThingRequest(createDropThingRequest CreateDropThingRequest) ApiDropThingsServiceCreateDropThingRequest {
	r.body = createDropThingRequest
	return r
}

func (r ApiDropThingsServiceReplaceDropThingRequest) ReplaceDropThingRequest(replaceDropThingRequest ReplaceDropThingRequest) ApiDropThingsServiceReplaceDropThingRequest {
	r.body = replaceDropThingRequest
	return r
}

func (r ApiDropThingsServiceCreateDropThingRequest) Execute() (*DropThing, *http.Response, error) {
	Stored = DropThing{Id: "thing-1", Title: r.body.Title, Items: r.body.Items}
	stored := Stored
	return &stored, nil, nil
}

func (ApiDropThingsServiceGetDropThingRequest) Execute() (*DropThing, *http.Response, error) {
	stored := Stored
	return &stored, nil, nil
}

func (r ApiDropThingsServiceReplaceDropThingRequest) Execute() (*DropThing, *http.Response, error) {
	Stored = DropThing{Id: "thing-1", Title: r.body.Title, Items: r.body.Items}
	stored := Stored
	return &stored, nil, nil
}

func (ApiDropThingsServiceDeleteDropThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return map[string]interface{}{}, nil, nil
}
