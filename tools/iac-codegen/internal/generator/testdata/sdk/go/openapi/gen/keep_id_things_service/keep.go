package keep_id_things_service

import (
	"context"
	"net/http"
)

type KeepIDThingEntry struct {
	Id   string
	Name string
	Note *string
}

type CreateKeepIDThingEntry struct {
	Name string
	Note *string
}

type UpdateKeepIDThingEntry struct {
	Id   *string
	Name string
	Note *string
}

type KeepIDThingSlot struct {
	Id   string
	Name string
}

type CreateKeepIDThingSlot struct {
	Name string
}

type UpdateKeepIDThingSlot struct {
	Id   *string
	Name string
}

type KeepIDThingRule struct {
	Id   string
	Name string
}

type CreateKeepIDThingRule struct {
	Name string
}

type UpdateKeepIDThingRule struct {
	Id   *string
	Name string
}

type KeepIDThingSettings struct {
	Rules []KeepIDThingRule
}

type CreateKeepIDThingSettings struct {
	Rules []CreateKeepIDThingRule
}

type UpdateKeepIDThingSettings struct {
	Rules []UpdateKeepIDThingRule
}

type KeepIDThingMember struct {
	Id   string
	Name string
}

type CreateKeepIDThingMember struct {
	Name string
}

type UpdateKeepIDThingMember struct {
	Id   *string
	Name string
}

type KeepIDThingGroup struct {
	Name    string
	Members []KeepIDThingMember
}

type CreateKeepIDThingGroup struct {
	Name    string
	Members []CreateKeepIDThingMember
}

type UpdateKeepIDThingGroup struct {
	Name    string
	Members []UpdateKeepIDThingMember
}

type KeepIDThing struct {
	Id       string
	Name     string
	Entries  []KeepIDThingEntry
	Slots    []KeepIDThingSlot
	Settings *KeepIDThingSettings
	Groups   []KeepIDThingGroup
}

type CreateKeepIDThingRequest struct {
	Name     string
	Entries  []CreateKeepIDThingEntry
	Slots    []CreateKeepIDThingSlot
	Settings *CreateKeepIDThingSettings
	Groups   []CreateKeepIDThingGroup
}

type UpdateKeepIDThingRequest struct {
	Name     *string
	Entries  []UpdateKeepIDThingEntry
	Slots    []UpdateKeepIDThingSlot
	Settings *UpdateKeepIDThingSettings
	Groups   []UpdateKeepIDThingGroup
}

type KeepIDThingsServiceAPIService struct{}

type ApiKeepIDThingsServiceCreateKeepIDThingRequest struct{}
type ApiKeepIDThingsServiceGetKeepIDThingRequest struct{}
type ApiKeepIDThingsServiceUpdateKeepIDThingRequest struct{}
type ApiKeepIDThingsServiceDeleteKeepIDThingRequest struct{}

func (*KeepIDThingsServiceAPIService) KeepIDThingsServiceCreateKeepIDThing(ctx context.Context) ApiKeepIDThingsServiceCreateKeepIDThingRequest {
	_ = ctx
	return ApiKeepIDThingsServiceCreateKeepIDThingRequest{}
}

func (*KeepIDThingsServiceAPIService) KeepIDThingsServiceGetKeepIDThing(ctx context.Context, id string) ApiKeepIDThingsServiceGetKeepIDThingRequest {
	_, _ = ctx, id
	return ApiKeepIDThingsServiceGetKeepIDThingRequest{}
}

func (*KeepIDThingsServiceAPIService) KeepIDThingsServiceUpdateKeepIDThing(ctx context.Context, id string) ApiKeepIDThingsServiceUpdateKeepIDThingRequest {
	_, _ = ctx, id
	return ApiKeepIDThingsServiceUpdateKeepIDThingRequest{}
}

func (*KeepIDThingsServiceAPIService) KeepIDThingsServiceDeleteKeepIDThing(ctx context.Context, id string) ApiKeepIDThingsServiceDeleteKeepIDThingRequest {
	_, _ = ctx, id
	return ApiKeepIDThingsServiceDeleteKeepIDThingRequest{}
}

func (r ApiKeepIDThingsServiceCreateKeepIDThingRequest) CreateKeepIDThingRequest(createKeepIDThingRequest CreateKeepIDThingRequest) ApiKeepIDThingsServiceCreateKeepIDThingRequest {
	_ = createKeepIDThingRequest
	return r
}

func (r ApiKeepIDThingsServiceUpdateKeepIDThingRequest) UpdateKeepIDThingRequest(updateKeepIDThingRequest UpdateKeepIDThingRequest) ApiKeepIDThingsServiceUpdateKeepIDThingRequest {
	_ = updateKeepIDThingRequest
	return r
}

func (r ApiKeepIDThingsServiceUpdateKeepIDThingRequest) UpdateMask(updateMask string) ApiKeepIDThingsServiceUpdateKeepIDThingRequest {
	_ = updateMask
	return r
}

func (ApiKeepIDThingsServiceCreateKeepIDThingRequest) Execute() (*KeepIDThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiKeepIDThingsServiceGetKeepIDThingRequest) Execute() (*KeepIDThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiKeepIDThingsServiceUpdateKeepIDThingRequest) Execute() (*KeepIDThing, *http.Response, error) {
	return nil, nil, nil
}

func (ApiKeepIDThingsServiceDeleteKeepIDThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, nil
}
