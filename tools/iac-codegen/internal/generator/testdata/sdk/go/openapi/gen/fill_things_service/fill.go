package fill_things_service

import (
	"context"
	"net/http"
)

type FillThingRetention struct {
	Days *int32
}

type FillThingPlain struct {
	Label *string
}

type FillThingRule struct {
	Name      string
	Retention *FillThingRetention
}

type FillThingRuleInput struct {
	Name      string
	Retention *FillThingRetention
}

type FillThingAdvanced struct {
	Window FillThingRetention
}

type CreateFillThingAdvanced struct {
	Window *FillThingRetention
}

type UpdateFillThingAdvanced struct {
	Window *FillThingRetention
}

type FillThingSettings struct {
	Retention    FillThingRetention
	Tags         []string
	Modes        []string
	Plain        *FillThingPlain
	Advanced     *FillThingAdvanced
	AdvancedTwin *FillThingAdvanced // only the test of a component that two fields refer to has it
	Rules        []FillThingRule
}

type CreateFillThingSettings struct {
	Retention    *FillThingRetention
	Tags         []string
	Modes        []string
	Plain        *FillThingPlain
	Advanced     *CreateFillThingAdvanced
	AdvancedTwin *CreateFillThingAdvanced // only the test of a component that two fields refer to has it
	Rules        []FillThingRuleInput
}

type UpdateFillThingSettings struct {
	Retention    *FillThingRetention
	Tags         []string
	Modes        []string
	Plain        *FillThingPlain
	Advanced     *UpdateFillThingAdvanced
	AdvancedTwin *UpdateFillThingAdvanced // only the test of a component that two fields refer to has it
	Rules        []FillThingRuleInput
}

type FillThing struct {
	Id       string
	Name     string
	Settings FillThingSettings
}

type CreateFillThingRequest struct {
	Name     string
	Settings CreateFillThingSettings
}

type UpdateFillThingRequest struct {
	Name     *string
	Settings *UpdateFillThingSettings
}

type FillThingsServiceAPIService struct{}

type ApiFillThingsServiceCreateFillThingRequest struct{}
type ApiFillThingsServiceGetFillThingRequest struct{}
type ApiFillThingsServiceUpdateFillThingRequest struct{}
type ApiFillThingsServiceDeleteFillThingRequest struct{}

func (*FillThingsServiceAPIService) FillThingsServiceCreateFillThing(ctx context.Context) ApiFillThingsServiceCreateFillThingRequest {
	_ = ctx
	return ApiFillThingsServiceCreateFillThingRequest{}
}

func (*FillThingsServiceAPIService) FillThingsServiceGetFillThing(ctx context.Context, id string) ApiFillThingsServiceGetFillThingRequest {
	_, _ = ctx, id
	return ApiFillThingsServiceGetFillThingRequest{}
}

func (*FillThingsServiceAPIService) FillThingsServiceUpdateFillThing(ctx context.Context, id string) ApiFillThingsServiceUpdateFillThingRequest {
	_, _ = ctx, id
	return ApiFillThingsServiceUpdateFillThingRequest{}
}

func (*FillThingsServiceAPIService) FillThingsServiceDeleteFillThing(ctx context.Context, id string) ApiFillThingsServiceDeleteFillThingRequest {
	_, _ = ctx, id
	return ApiFillThingsServiceDeleteFillThingRequest{}
}

func (r ApiFillThingsServiceCreateFillThingRequest) CreateFillThingRequest(createFillThingRequest CreateFillThingRequest) ApiFillThingsServiceCreateFillThingRequest {
	_ = createFillThingRequest
	return r
}

func (r ApiFillThingsServiceUpdateFillThingRequest) UpdateFillThingRequest(updateFillThingRequest UpdateFillThingRequest) ApiFillThingsServiceUpdateFillThingRequest {
	_ = updateFillThingRequest
	return r
}

func (r ApiFillThingsServiceUpdateFillThingRequest) UpdateMask(updateMask string) ApiFillThingsServiceUpdateFillThingRequest {
	_ = updateMask
	return r
}

func (ApiFillThingsServiceCreateFillThingRequest) Execute() (*FillThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiFillThingsServiceGetFillThingRequest) Execute() (*FillThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiFillThingsServiceUpdateFillThingRequest) Execute() (*FillThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiFillThingsServiceDeleteFillThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, nil
}
