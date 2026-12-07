package move_things_service

import (
	"context"
	"net/http"
)

type MoveThingConfig struct {
	Fields []string
	Mode   *string
}

type MoveThing struct {
	Id       string
	Name     string
	Settings []string
	Config   *MoveThingConfig
}

type CreateMoveThingRequest struct {
	Name     string
	Settings []string
	Config   *MoveThingConfig
}

type ReplaceMoveThingRequest struct {
	Id       string
	Name     string
	Settings []string
	Config   *MoveThingConfig
}

type UpdateMoveThingRequest struct {
	Name     *string
	Settings []string
	Config   *MoveThingConfig
}

type MoveThingsServiceAPIService struct{}

type ApiMoveThingsServiceCreateMoveThingRequest struct{}
type ApiMoveThingsServiceGetMoveThingRequest struct{}
type ApiMoveThingsServiceReplaceMoveThingRequest struct{}
type ApiMoveThingsServiceUpdateMoveThingRequest struct{}
type ApiMoveThingsServiceDeleteMoveThingRequest struct{}

func (*MoveThingsServiceAPIService) MoveThingsServiceCreateMoveThing(ctx context.Context) ApiMoveThingsServiceCreateMoveThingRequest {
	_ = ctx
	return ApiMoveThingsServiceCreateMoveThingRequest{}
}

func (*MoveThingsServiceAPIService) MoveThingsServiceGetMoveThing(ctx context.Context, id string) ApiMoveThingsServiceGetMoveThingRequest {
	_, _ = ctx, id
	return ApiMoveThingsServiceGetMoveThingRequest{}
}

func (*MoveThingsServiceAPIService) MoveThingsServiceReplaceMoveThing(ctx context.Context) ApiMoveThingsServiceReplaceMoveThingRequest {
	_ = ctx
	return ApiMoveThingsServiceReplaceMoveThingRequest{}
}

func (*MoveThingsServiceAPIService) MoveThingsServiceUpdateMoveThing(ctx context.Context, id string) ApiMoveThingsServiceUpdateMoveThingRequest {
	_, _ = ctx, id
	return ApiMoveThingsServiceUpdateMoveThingRequest{}
}

func (*MoveThingsServiceAPIService) MoveThingsServiceDeleteMoveThing(ctx context.Context, id string) ApiMoveThingsServiceDeleteMoveThingRequest {
	_, _ = ctx, id
	return ApiMoveThingsServiceDeleteMoveThingRequest{}
}

func (r ApiMoveThingsServiceCreateMoveThingRequest) CreateMoveThingRequest(createMoveThingRequest CreateMoveThingRequest) ApiMoveThingsServiceCreateMoveThingRequest {
	_ = createMoveThingRequest
	return r
}

func (r ApiMoveThingsServiceReplaceMoveThingRequest) ReplaceMoveThingRequest(replaceMoveThingRequest ReplaceMoveThingRequest) ApiMoveThingsServiceReplaceMoveThingRequest {
	_ = replaceMoveThingRequest
	return r
}

func (r ApiMoveThingsServiceUpdateMoveThingRequest) UpdateMoveThingRequest(updateMoveThingRequest UpdateMoveThingRequest) ApiMoveThingsServiceUpdateMoveThingRequest {
	_ = updateMoveThingRequest
	return r
}

func (r ApiMoveThingsServiceUpdateMoveThingRequest) UpdateMask(updateMask string) ApiMoveThingsServiceUpdateMoveThingRequest {
	_ = updateMask
	return r
}

func (ApiMoveThingsServiceCreateMoveThingRequest) Execute() (*MoveThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiMoveThingsServiceGetMoveThingRequest) Execute() (*MoveThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiMoveThingsServiceReplaceMoveThingRequest) Execute() (*MoveThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiMoveThingsServiceUpdateMoveThingRequest) Execute() (*MoveThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiMoveThingsServiceDeleteMoveThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, nil
}
