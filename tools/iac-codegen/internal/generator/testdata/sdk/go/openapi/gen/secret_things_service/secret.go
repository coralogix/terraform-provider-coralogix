package secret_things_service

import (
	"context"
	"net/http"
)

type MessageField struct {
	FieldName *string
	Template  *string
}

type Message struct {
	Fields []MessageField
}

type Override struct {
	Label   *string
	Message *Message
}

type SecretThing struct {
	Id        *string
	Name      *string
	Overrides []Override
}

type CreateSecretThingRequest struct {
	Thing *SecretThing
}

type ReplaceSecretThingRequest struct {
	Thing *SecretThing
}

type CreateSecretThingResponse struct {
	Thing *SecretThing
}

type GetSecretThingResponse struct {
	Thing *SecretThing
}

type ReplaceSecretThingResponse struct {
	Thing *SecretThing
}

type SecretThingsServiceAPIService struct{}

// Created and Replaced list the bodies that the calls received. Stored is the thing that the last
// call stored; Get returns it, as the API returns every template on a read.
var (
	Created  []CreateSecretThingRequest
	Replaced []ReplaceSecretThingRequest
	Stored   *SecretThing
)

type ApiSecretThingsServiceCreateSecretThingRequest struct {
	body CreateSecretThingRequest
}
type ApiSecretThingsServiceGetThingRequest struct{}
type ApiSecretThingsServiceReplaceSecretThingRequest struct {
	body ReplaceSecretThingRequest
}
type ApiSecretThingsServiceDeleteSecretThingRequest struct{}

func (*SecretThingsServiceAPIService) SecretThingsServiceCreateSecretThing(ctx context.Context) ApiSecretThingsServiceCreateSecretThingRequest {
	_ = ctx
	return ApiSecretThingsServiceCreateSecretThingRequest{}
}

func (*SecretThingsServiceAPIService) SecretThingsServiceGetThing(ctx context.Context, id string) ApiSecretThingsServiceGetThingRequest {
	_, _ = ctx, id
	return ApiSecretThingsServiceGetThingRequest{}
}

func (*SecretThingsServiceAPIService) SecretThingsServiceReplaceSecretThing(ctx context.Context) ApiSecretThingsServiceReplaceSecretThingRequest {
	_ = ctx
	return ApiSecretThingsServiceReplaceSecretThingRequest{}
}

func (*SecretThingsServiceAPIService) SecretThingsServiceDeleteSecretThing(ctx context.Context, id string) ApiSecretThingsServiceDeleteSecretThingRequest {
	_, _ = ctx, id
	return ApiSecretThingsServiceDeleteSecretThingRequest{}
}

func (r ApiSecretThingsServiceCreateSecretThingRequest) CreateSecretThingRequest(createSecretThingRequest CreateSecretThingRequest) ApiSecretThingsServiceCreateSecretThingRequest {
	r.body = createSecretThingRequest
	return r
}

func (r ApiSecretThingsServiceReplaceSecretThingRequest) ReplaceSecretThingRequest(replaceSecretThingRequest ReplaceSecretThingRequest) ApiSecretThingsServiceReplaceSecretThingRequest {
	r.body = replaceSecretThingRequest
	return r
}

func (r ApiSecretThingsServiceCreateSecretThingRequest) Execute() (*CreateSecretThingResponse, *http.Response, error) {
	Created = append(Created, r.body)
	id := "thing-1"
	thing := *r.body.Thing
	thing.Id = &id
	Stored = &thing
	return &CreateSecretThingResponse{Thing: Stored}, nil, nil
}

func (ApiSecretThingsServiceGetThingRequest) Execute() (*GetSecretThingResponse, *http.Response, error) {
	return &GetSecretThingResponse{Thing: Stored}, nil, nil
}

func (r ApiSecretThingsServiceReplaceSecretThingRequest) Execute() (*ReplaceSecretThingResponse, *http.Response, error) {
	Replaced = append(Replaced, r.body)
	Stored = r.body.Thing
	return &ReplaceSecretThingResponse{Thing: Stored}, nil, nil
}

func (ApiSecretThingsServiceDeleteSecretThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, nil
}
