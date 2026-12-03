/**
 * (C) Copyright IBM Corp. 2026.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

/*
 * IBM OpenAPI SDK Code Generator Version: 3.117.3-3e91ab11-20261028-182643
 */

// Package appconfigurationv1 : Operations and models for the AppConfigurationV1 service
package appconfigurationv1

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	common "github.com/IBM/appconfiguration-go-admin-sdk/common"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/go-openapi/strfmt"
)

// AppConfigurationV1 : IBM Cloud App Configuration is a centralized feature management and configuration service for
// use with web and mobile applications, microservices, and distributed environments.
//
// API Version: 1.0
// See: https://cloud.ibm.com/docs/app-configuration
type AppConfigurationV1 struct {
	Service *core.BaseService
}

// DefaultServiceURL is the default URL to make service requests to.
const DefaultServiceURL = "https://us-south.apprapp.cloud.ibm.com/apprapp/feature/v1/instances/provide-here-your-appconfig-instance-uuid"

// DefaultServiceName is the default key used to find external configuration information.
const DefaultServiceName = "app_configuration"

const ParameterizedServiceURL = "https://{region}.apprapp.cloud.ibm.com/apprapp/feature/v1/instances/{guid}"

var defaultUrlVariables = map[string]string{
	"region": "us-south",
	"guid": "provide-here-your-appconfig-instance-uuid",
}

// AppConfigurationV1Options : Service options
type AppConfigurationV1Options struct {
	ServiceName   string
	URL           string
	Authenticator core.Authenticator
}

// NewAppConfigurationV1UsingExternalConfig : constructs an instance of AppConfigurationV1 with passed in options and external configuration.
func NewAppConfigurationV1UsingExternalConfig(options *AppConfigurationV1Options) (appConfiguration *AppConfigurationV1, err error) {
	if options.ServiceName == "" {
		options.ServiceName = DefaultServiceName
	}

	if options.Authenticator == nil {
		options.Authenticator, err = core.GetAuthenticatorFromEnvironment(options.ServiceName)
		if err != nil {
			err = core.SDKErrorf(err, "", "env-auth-error", common.GetComponentInfo())
			return
		}
	}

	appConfiguration, err = NewAppConfigurationV1(options)
	err = core.RepurposeSDKProblem(err, "new-client-error")
	if err != nil {
		return
	}

	err = appConfiguration.Service.ConfigureService(options.ServiceName)
	if err != nil {
		err = core.SDKErrorf(err, "", "client-config-error", common.GetComponentInfo())
		return
	}

	if options.URL != "" {
		err = appConfiguration.Service.SetServiceURL(options.URL)
		err = core.RepurposeSDKProblem(err, "url-set-error")
	}
	return
}

// NewAppConfigurationV1 : constructs an instance of AppConfigurationV1 with passed in options.
func NewAppConfigurationV1(options *AppConfigurationV1Options) (service *AppConfigurationV1, err error) {
	serviceOptions := &core.ServiceOptions{
		URL:           DefaultServiceURL,
		Authenticator: options.Authenticator,
	}

	baseService, err := core.NewBaseService(serviceOptions)
	if err != nil {
		err = core.SDKErrorf(err, "", "new-base-error", common.GetComponentInfo())
		return
	}

	if options.URL != "" {
		err = baseService.SetServiceURL(options.URL)
		if err != nil {
			err = core.SDKErrorf(err, "", "set-url-error", common.GetComponentInfo())
			return
		}
	}

	service = &AppConfigurationV1{
		Service: baseService,
	}

	return
}

// GetServiceURLForRegion returns the service URL to be used for the specified region
func GetServiceURLForRegion(region string) (string, error) {
	return "", core.SDKErrorf(nil, "service does not support regional URLs", "no-regional-support", common.GetComponentInfo())
}

// Clone makes a copy of "appConfiguration" suitable for processing requests.
func (appConfiguration *AppConfigurationV1) Clone() *AppConfigurationV1 {
	if core.IsNil(appConfiguration) {
		return nil
	}
	clone := *appConfiguration
	clone.Service = appConfiguration.Service.Clone()
	return &clone
}

// ConstructServiceURL constructs a service URL from the parameterized URL.
func ConstructServiceURL(providedUrlVariables map[string]string) (string, error) {
	return core.ConstructServiceURL(ParameterizedServiceURL, defaultUrlVariables, providedUrlVariables)
}

// SetServiceURL sets the service URL
func (appConfiguration *AppConfigurationV1) SetServiceURL(url string) error {
	err := appConfiguration.Service.SetServiceURL(url)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-set-error", common.GetComponentInfo())
	}
	return err
}

// GetServiceURL returns the service URL
func (appConfiguration *AppConfigurationV1) GetServiceURL() string {
	return appConfiguration.Service.GetServiceURL()
}

// SetDefaultHeaders sets HTTP headers to be sent in every request
func (appConfiguration *AppConfigurationV1) SetDefaultHeaders(headers http.Header) {
	appConfiguration.Service.SetDefaultHeaders(headers)
}

// SetEnableGzipCompression sets the service's EnableGzipCompression field
func (appConfiguration *AppConfigurationV1) SetEnableGzipCompression(enableGzip bool) {
	appConfiguration.Service.SetEnableGzipCompression(enableGzip)
}

// GetEnableGzipCompression returns the service's EnableGzipCompression field
func (appConfiguration *AppConfigurationV1) GetEnableGzipCompression() bool {
	return appConfiguration.Service.GetEnableGzipCompression()
}

// EnableRetries enables automatic retries for requests invoked for this service instance.
// If either parameter is specified as 0, then a default value is used instead.
func (appConfiguration *AppConfigurationV1) EnableRetries(maxRetries int, maxRetryInterval time.Duration) {
	appConfiguration.Service.EnableRetries(maxRetries, maxRetryInterval)
}

// DisableRetries disables automatic retries for requests invoked for this service instance.
func (appConfiguration *AppConfigurationV1) DisableRetries() {
	appConfiguration.Service.DisableRetries()
}

// ListEnvironments : Get list of Environments
// List all the environments in the App Configuration service instance.
func (appConfiguration *AppConfigurationV1) ListEnvironments(listEnvironmentsOptions *ListEnvironmentsOptions) (result *EnvironmentList, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListEnvironmentsWithContext(context.Background(), listEnvironmentsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListEnvironmentsWithContext is an alternate form of the ListEnvironments method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListEnvironmentsWithContext(ctx context.Context, listEnvironmentsOptions *ListEnvironmentsOptions) (result *EnvironmentList, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(listEnvironmentsOptions, "listEnvironmentsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListEnvironments")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listEnvironmentsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listEnvironmentsOptions.Expand != nil {
		builder.AddQuery("expand", fmt.Sprint(*listEnvironmentsOptions.Expand))
	}
	if listEnvironmentsOptions.Sort != nil {
		builder.AddQuery("sort", fmt.Sprint(*listEnvironmentsOptions.Sort))
	}
	if listEnvironmentsOptions.Tags != nil {
		builder.AddQuery("tags", fmt.Sprint(*listEnvironmentsOptions.Tags))
	}
	if listEnvironmentsOptions.Include != nil {
		builder.AddQuery("include", strings.Join(listEnvironmentsOptions.Include, ","))
	}
	if listEnvironmentsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listEnvironmentsOptions.Limit))
	}
	if listEnvironmentsOptions.Offset != nil {
		builder.AddQuery("offset", fmt.Sprint(*listEnvironmentsOptions.Offset))
	}
	if listEnvironmentsOptions.Search != nil {
		builder.AddQuery("search", fmt.Sprint(*listEnvironmentsOptions.Search))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_environments", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalEnvironmentList)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CreateEnvironment : Create Environment
// Create an environment.
func (appConfiguration *AppConfigurationV1) CreateEnvironment(createEnvironmentOptions *CreateEnvironmentOptions) (result *Environment, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.CreateEnvironmentWithContext(context.Background(), createEnvironmentOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateEnvironmentWithContext is an alternate form of the CreateEnvironment method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) CreateEnvironmentWithContext(ctx context.Context, createEnvironmentOptions *CreateEnvironmentOptions) (result *Environment, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createEnvironmentOptions, "createEnvironmentOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createEnvironmentOptions, "createEnvironmentOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "CreateEnvironment")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createEnvironmentOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createEnvironmentOptions.Name != nil {
		body["name"] = createEnvironmentOptions.Name
	}
	if createEnvironmentOptions.EnvironmentID != nil {
		body["environment_id"] = createEnvironmentOptions.EnvironmentID
	}
	if createEnvironmentOptions.Description != nil {
		body["description"] = createEnvironmentOptions.Description
	}
	if createEnvironmentOptions.Tags != nil {
		body["tags"] = createEnvironmentOptions.Tags
	}
	if createEnvironmentOptions.ColorCode != nil {
		body["color_code"] = createEnvironmentOptions.ColorCode
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_environment", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalEnvironment)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateEnvironment : Update Environment
// Update an environment.
func (appConfiguration *AppConfigurationV1) UpdateEnvironment(updateEnvironmentOptions *UpdateEnvironmentOptions) (result *Environment, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdateEnvironmentWithContext(context.Background(), updateEnvironmentOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateEnvironmentWithContext is an alternate form of the UpdateEnvironment method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdateEnvironmentWithContext(ctx context.Context, updateEnvironmentOptions *UpdateEnvironmentOptions) (result *Environment, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateEnvironmentOptions, "updateEnvironmentOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateEnvironmentOptions, "updateEnvironmentOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *updateEnvironmentOptions.EnvironmentID,
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdateEnvironment")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateEnvironmentOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateEnvironmentOptions.Name != nil {
		body["name"] = updateEnvironmentOptions.Name
	}
	if updateEnvironmentOptions.Description != nil {
		body["description"] = updateEnvironmentOptions.Description
	}
	if updateEnvironmentOptions.Tags != nil {
		body["tags"] = updateEnvironmentOptions.Tags
	}
	if updateEnvironmentOptions.ColorCode != nil {
		body["color_code"] = updateEnvironmentOptions.ColorCode
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_environment", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalEnvironment)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetEnvironment : Get Environment
// Retrieve the details of the environment.
func (appConfiguration *AppConfigurationV1) GetEnvironment(getEnvironmentOptions *GetEnvironmentOptions) (result *Environment, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.GetEnvironmentWithContext(context.Background(), getEnvironmentOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetEnvironmentWithContext is an alternate form of the GetEnvironment method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) GetEnvironmentWithContext(ctx context.Context, getEnvironmentOptions *GetEnvironmentOptions) (result *Environment, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getEnvironmentOptions, "getEnvironmentOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getEnvironmentOptions, "getEnvironmentOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *getEnvironmentOptions.EnvironmentID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "GetEnvironment")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getEnvironmentOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if getEnvironmentOptions.Expand != nil {
		builder.AddQuery("expand", fmt.Sprint(*getEnvironmentOptions.Expand))
	}
	if getEnvironmentOptions.Include != nil {
		builder.AddQuery("include", strings.Join(getEnvironmentOptions.Include, ","))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_environment", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalEnvironment)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteEnvironment : Delete Environment
// Delete an Environment.
func (appConfiguration *AppConfigurationV1) DeleteEnvironment(deleteEnvironmentOptions *DeleteEnvironmentOptions) (result *WorkflowApprovalInitiatedResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.DeleteEnvironmentWithContext(context.Background(), deleteEnvironmentOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteEnvironmentWithContext is an alternate form of the DeleteEnvironment method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) DeleteEnvironmentWithContext(ctx context.Context, deleteEnvironmentOptions *DeleteEnvironmentOptions) (result *WorkflowApprovalInitiatedResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteEnvironmentOptions, "deleteEnvironmentOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteEnvironmentOptions, "deleteEnvironmentOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *deleteEnvironmentOptions.EnvironmentID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "DeleteEnvironment")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteEnvironmentOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_environment", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkflowApprovalInitiatedResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListCollections : Get list of Collections
// List of all the collections in the App Configuration service instance.
func (appConfiguration *AppConfigurationV1) ListCollections(listCollectionsOptions *ListCollectionsOptions) (result *CollectionList, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListCollectionsWithContext(context.Background(), listCollectionsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListCollectionsWithContext is an alternate form of the ListCollections method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListCollectionsWithContext(ctx context.Context, listCollectionsOptions *ListCollectionsOptions) (result *CollectionList, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(listCollectionsOptions, "listCollectionsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/collections`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListCollections")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listCollectionsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listCollectionsOptions.Expand != nil {
		builder.AddQuery("expand", fmt.Sprint(*listCollectionsOptions.Expand))
	}
	if listCollectionsOptions.Sort != nil {
		builder.AddQuery("sort", fmt.Sprint(*listCollectionsOptions.Sort))
	}
	if listCollectionsOptions.Tags != nil {
		builder.AddQuery("tags", fmt.Sprint(*listCollectionsOptions.Tags))
	}
	if listCollectionsOptions.Features != nil {
		builder.AddQuery("features", strings.Join(listCollectionsOptions.Features, ","))
	}
	if listCollectionsOptions.Properties != nil {
		builder.AddQuery("properties", strings.Join(listCollectionsOptions.Properties, ","))
	}
	if listCollectionsOptions.Include != nil {
		builder.AddQuery("include", strings.Join(listCollectionsOptions.Include, ","))
	}
	if listCollectionsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listCollectionsOptions.Limit))
	}
	if listCollectionsOptions.Offset != nil {
		builder.AddQuery("offset", fmt.Sprint(*listCollectionsOptions.Offset))
	}
	if listCollectionsOptions.Search != nil {
		builder.AddQuery("search", fmt.Sprint(*listCollectionsOptions.Search))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_collections", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalCollectionList)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CreateCollection : Create Collection
// Create a collection.
func (appConfiguration *AppConfigurationV1) CreateCollection(createCollectionOptions *CreateCollectionOptions) (result *CollectionLite, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.CreateCollectionWithContext(context.Background(), createCollectionOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateCollectionWithContext is an alternate form of the CreateCollection method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) CreateCollectionWithContext(ctx context.Context, createCollectionOptions *CreateCollectionOptions) (result *CollectionLite, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createCollectionOptions, "createCollectionOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createCollectionOptions, "createCollectionOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/collections`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "CreateCollection")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createCollectionOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createCollectionOptions.Name != nil {
		body["name"] = createCollectionOptions.Name
	}
	if createCollectionOptions.CollectionID != nil {
		body["collection_id"] = createCollectionOptions.CollectionID
	}
	if createCollectionOptions.Description != nil {
		body["description"] = createCollectionOptions.Description
	}
	if createCollectionOptions.Tags != nil {
		body["tags"] = createCollectionOptions.Tags
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_collection", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalCollectionLite)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateCollection : Update Collection
// Update the collection name, tags and description. Collection Id cannot be updated.
func (appConfiguration *AppConfigurationV1) UpdateCollection(updateCollectionOptions *UpdateCollectionOptions) (result *CollectionLite, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdateCollectionWithContext(context.Background(), updateCollectionOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateCollectionWithContext is an alternate form of the UpdateCollection method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdateCollectionWithContext(ctx context.Context, updateCollectionOptions *UpdateCollectionOptions) (result *CollectionLite, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateCollectionOptions, "updateCollectionOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateCollectionOptions, "updateCollectionOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"collection_id": *updateCollectionOptions.CollectionID,
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/collections/{collection_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdateCollection")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateCollectionOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateCollectionOptions.Name != nil {
		body["name"] = updateCollectionOptions.Name
	}
	if updateCollectionOptions.Description != nil {
		body["description"] = updateCollectionOptions.Description
	}
	if updateCollectionOptions.Tags != nil {
		body["tags"] = updateCollectionOptions.Tags
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_collection", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalCollectionLite)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetCollection : Get Collection
// Retrieve the details of the collection.
func (appConfiguration *AppConfigurationV1) GetCollection(getCollectionOptions *GetCollectionOptions) (result *Collection, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.GetCollectionWithContext(context.Background(), getCollectionOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetCollectionWithContext is an alternate form of the GetCollection method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) GetCollectionWithContext(ctx context.Context, getCollectionOptions *GetCollectionOptions) (result *Collection, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getCollectionOptions, "getCollectionOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getCollectionOptions, "getCollectionOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"collection_id": *getCollectionOptions.CollectionID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/collections/{collection_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "GetCollection")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getCollectionOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if getCollectionOptions.Expand != nil {
		builder.AddQuery("expand", fmt.Sprint(*getCollectionOptions.Expand))
	}
	if getCollectionOptions.Include != nil {
		builder.AddQuery("include", strings.Join(getCollectionOptions.Include, ","))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_collection", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalCollection)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteCollection : Delete Collection
// Delete the collection.
func (appConfiguration *AppConfigurationV1) DeleteCollection(deleteCollectionOptions *DeleteCollectionOptions) (result *WorkflowApprovalInitiatedResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.DeleteCollectionWithContext(context.Background(), deleteCollectionOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteCollectionWithContext is an alternate form of the DeleteCollection method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) DeleteCollectionWithContext(ctx context.Context, deleteCollectionOptions *DeleteCollectionOptions) (result *WorkflowApprovalInitiatedResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteCollectionOptions, "deleteCollectionOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteCollectionOptions, "deleteCollectionOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"collection_id": *deleteCollectionOptions.CollectionID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/collections/{collection_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "DeleteCollection")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteCollectionOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_collection", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkflowApprovalInitiatedResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListFeatures : Get list of Features
// List all the feature flags in the specified environment.
func (appConfiguration *AppConfigurationV1) ListFeatures(listFeaturesOptions *ListFeaturesOptions) (result *FeaturesList, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListFeaturesWithContext(context.Background(), listFeaturesOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListFeaturesWithContext is an alternate form of the ListFeatures method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListFeaturesWithContext(ctx context.Context, listFeaturesOptions *ListFeaturesOptions) (result *FeaturesList, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(listFeaturesOptions, "listFeaturesOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(listFeaturesOptions, "listFeaturesOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *listFeaturesOptions.EnvironmentID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListFeatures")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listFeaturesOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listFeaturesOptions.Expand != nil {
		builder.AddQuery("expand", fmt.Sprint(*listFeaturesOptions.Expand))
	}
	if listFeaturesOptions.Sort != nil {
		builder.AddQuery("sort", fmt.Sprint(*listFeaturesOptions.Sort))
	}
	if listFeaturesOptions.Tags != nil {
		builder.AddQuery("tags", fmt.Sprint(*listFeaturesOptions.Tags))
	}
	if listFeaturesOptions.Collections != nil {
		builder.AddQuery("collections", strings.Join(listFeaturesOptions.Collections, ","))
	}
	if listFeaturesOptions.Segments != nil {
		builder.AddQuery("segments", strings.Join(listFeaturesOptions.Segments, ","))
	}
	if listFeaturesOptions.Include != nil {
		builder.AddQuery("include", strings.Join(listFeaturesOptions.Include, ","))
	}
	if listFeaturesOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listFeaturesOptions.Limit))
	}
	if listFeaturesOptions.Offset != nil {
		builder.AddQuery("offset", fmt.Sprint(*listFeaturesOptions.Offset))
	}
	if listFeaturesOptions.Search != nil {
		builder.AddQuery("search", fmt.Sprint(*listFeaturesOptions.Search))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_features", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalFeaturesList)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CreateFeature : Create Feature
// Create a feature flag.
func (appConfiguration *AppConfigurationV1) CreateFeature(createFeatureOptions *CreateFeatureOptions) (result *Feature, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.CreateFeatureWithContext(context.Background(), createFeatureOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateFeatureWithContext is an alternate form of the CreateFeature method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) CreateFeatureWithContext(ctx context.Context, createFeatureOptions *CreateFeatureOptions) (result *Feature, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createFeatureOptions, "createFeatureOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createFeatureOptions, "createFeatureOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *createFeatureOptions.EnvironmentID,
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "CreateFeature")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createFeatureOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createFeatureOptions.Name != nil {
		body["name"] = createFeatureOptions.Name
	}
	if createFeatureOptions.FeatureID != nil {
		body["feature_id"] = createFeatureOptions.FeatureID
	}
	if createFeatureOptions.Type != nil {
		body["type"] = createFeatureOptions.Type
	}
	if createFeatureOptions.EnabledValue != nil {
		body["enabled_value"] = createFeatureOptions.EnabledValue
	}
	if createFeatureOptions.DisabledValue != nil {
		body["disabled_value"] = createFeatureOptions.DisabledValue
	}
	if createFeatureOptions.Description != nil {
		body["description"] = createFeatureOptions.Description
	}
	if createFeatureOptions.Format != nil {
		body["format"] = createFeatureOptions.Format
	}
	if createFeatureOptions.Enabled != nil {
		body["enabled"] = createFeatureOptions.Enabled
	}
	if createFeatureOptions.RolloutPercentage != nil {
		body["rollout_percentage"] = createFeatureOptions.RolloutPercentage
	}
	if createFeatureOptions.RolloutType != nil {
		body["rollout_type"] = createFeatureOptions.RolloutType
	}
	if createFeatureOptions.RolloutConfiguration != nil {
		body["rollout_configuration"] = createFeatureOptions.RolloutConfiguration
	}
	if createFeatureOptions.Tags != nil {
		body["tags"] = createFeatureOptions.Tags
	}
	if createFeatureOptions.SegmentRules != nil {
		body["segment_rules"] = createFeatureOptions.SegmentRules
	}
	if createFeatureOptions.Collections != nil {
		body["collections"] = createFeatureOptions.Collections
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_feature", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalFeature)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateFeature : Update Feature
// Update a feature flag details.
func (appConfiguration *AppConfigurationV1) UpdateFeature(updateFeatureOptions *UpdateFeatureOptions) (result *Feature, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdateFeatureWithContext(context.Background(), updateFeatureOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateFeatureWithContext is an alternate form of the UpdateFeature method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdateFeatureWithContext(ctx context.Context, updateFeatureOptions *UpdateFeatureOptions) (result *Feature, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateFeatureOptions, "updateFeatureOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateFeatureOptions, "updateFeatureOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *updateFeatureOptions.EnvironmentID,
		"feature_id": *updateFeatureOptions.FeatureID,
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdateFeature")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateFeatureOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateFeatureOptions.Name != nil {
		body["name"] = updateFeatureOptions.Name
	}
	if updateFeatureOptions.Description != nil {
		body["description"] = updateFeatureOptions.Description
	}
	if updateFeatureOptions.EnabledValue != nil {
		body["enabled_value"] = updateFeatureOptions.EnabledValue
	}
	if updateFeatureOptions.DisabledValue != nil {
		body["disabled_value"] = updateFeatureOptions.DisabledValue
	}
	if updateFeatureOptions.Enabled != nil {
		body["enabled"] = updateFeatureOptions.Enabled
	}
	if updateFeatureOptions.RolloutPercentage != nil {
		body["rollout_percentage"] = updateFeatureOptions.RolloutPercentage
	}
	if updateFeatureOptions.RolloutType != nil {
		body["rollout_type"] = updateFeatureOptions.RolloutType
	}
	if updateFeatureOptions.RolloutConfiguration != nil {
		body["rollout_configuration"] = updateFeatureOptions.RolloutConfiguration
	}
	if updateFeatureOptions.Tags != nil {
		body["tags"] = updateFeatureOptions.Tags
	}
	if updateFeatureOptions.SegmentRules != nil {
		body["segment_rules"] = updateFeatureOptions.SegmentRules
	}
	if updateFeatureOptions.Collections != nil {
		body["collections"] = updateFeatureOptions.Collections
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_feature", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalFeature)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateFeatureValues : Update Feature Values
// Update the feature values. This method can be executed only by the `writer` role. This method allows the update of
// feature name, feature enabled_value, feature disabled_value, tags, description and feature segment rules, however
// this method does not allow toggling the feature flag and assigning feature to a collection.
func (appConfiguration *AppConfigurationV1) UpdateFeatureValues(updateFeatureValuesOptions *UpdateFeatureValuesOptions) (result *Feature, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdateFeatureValuesWithContext(context.Background(), updateFeatureValuesOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateFeatureValuesWithContext is an alternate form of the UpdateFeatureValues method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdateFeatureValuesWithContext(ctx context.Context, updateFeatureValuesOptions *UpdateFeatureValuesOptions) (result *Feature, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateFeatureValuesOptions, "updateFeatureValuesOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateFeatureValuesOptions, "updateFeatureValuesOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *updateFeatureValuesOptions.EnvironmentID,
		"feature_id": *updateFeatureValuesOptions.FeatureID,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdateFeatureValues")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateFeatureValuesOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateFeatureValuesOptions.Name != nil {
		body["name"] = updateFeatureValuesOptions.Name
	}
	if updateFeatureValuesOptions.Description != nil {
		body["description"] = updateFeatureValuesOptions.Description
	}
	if updateFeatureValuesOptions.Tags != nil {
		body["tags"] = updateFeatureValuesOptions.Tags
	}
	if updateFeatureValuesOptions.EnabledValue != nil {
		body["enabled_value"] = updateFeatureValuesOptions.EnabledValue
	}
	if updateFeatureValuesOptions.DisabledValue != nil {
		body["disabled_value"] = updateFeatureValuesOptions.DisabledValue
	}
	if updateFeatureValuesOptions.RolloutPercentage != nil {
		body["rollout_percentage"] = updateFeatureValuesOptions.RolloutPercentage
	}
	if updateFeatureValuesOptions.RolloutType != nil {
		body["rollout_type"] = updateFeatureValuesOptions.RolloutType
	}
	if updateFeatureValuesOptions.RolloutConfiguration != nil {
		body["rollout_configuration"] = updateFeatureValuesOptions.RolloutConfiguration
	}
	if updateFeatureValuesOptions.SegmentRules != nil {
		body["segment_rules"] = updateFeatureValuesOptions.SegmentRules
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_feature_values", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalFeature)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetFeature : Get Feature
// Retrieve details of a feature.
func (appConfiguration *AppConfigurationV1) GetFeature(getFeatureOptions *GetFeatureOptions) (result *Feature, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.GetFeatureWithContext(context.Background(), getFeatureOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetFeatureWithContext is an alternate form of the GetFeature method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) GetFeatureWithContext(ctx context.Context, getFeatureOptions *GetFeatureOptions) (result *Feature, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getFeatureOptions, "getFeatureOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getFeatureOptions, "getFeatureOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *getFeatureOptions.EnvironmentID,
		"feature_id": *getFeatureOptions.FeatureID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "GetFeature")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getFeatureOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if getFeatureOptions.Include != nil {
		builder.AddQuery("include", strings.Join(getFeatureOptions.Include, ","))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_feature", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalFeature)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteFeature : Delete Feature
// Delete a feature flag.
func (appConfiguration *AppConfigurationV1) DeleteFeature(deleteFeatureOptions *DeleteFeatureOptions) (result *WorkflowApprovalInitiatedResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.DeleteFeatureWithContext(context.Background(), deleteFeatureOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteFeatureWithContext is an alternate form of the DeleteFeature method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) DeleteFeatureWithContext(ctx context.Context, deleteFeatureOptions *DeleteFeatureOptions) (result *WorkflowApprovalInitiatedResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteFeatureOptions, "deleteFeatureOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteFeatureOptions, "deleteFeatureOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *deleteFeatureOptions.EnvironmentID,
		"feature_id": *deleteFeatureOptions.FeatureID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "DeleteFeature")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteFeatureOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_feature", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkflowApprovalInitiatedResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ToggleFeature : Toggle Feature
// Toggle a feature.
func (appConfiguration *AppConfigurationV1) ToggleFeature(toggleFeatureOptions *ToggleFeatureOptions) (result *Feature, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ToggleFeatureWithContext(context.Background(), toggleFeatureOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ToggleFeatureWithContext is an alternate form of the ToggleFeature method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ToggleFeatureWithContext(ctx context.Context, toggleFeatureOptions *ToggleFeatureOptions) (result *Feature, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(toggleFeatureOptions, "toggleFeatureOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(toggleFeatureOptions, "toggleFeatureOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *toggleFeatureOptions.EnvironmentID,
		"feature_id": *toggleFeatureOptions.FeatureID,
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}/toggle`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ToggleFeature")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range toggleFeatureOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if toggleFeatureOptions.Enabled != nil {
		body["enabled"] = toggleFeatureOptions.Enabled
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "toggle_feature", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalFeature)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// StopFeatureRollout : Stop Feature Rollout
// Stop an in-progress rollout for a feature flag that is in a Progressive rollout state. The rollout is halted at the
// specified rollout percentage, which becomes the fixed percentage at which the feature is served until the rollout is
// reconfigured. This operation is not applicable to features in Manual rollout mode.
func (appConfiguration *AppConfigurationV1) StopFeatureRollout(stopFeatureRolloutOptions *StopFeatureRolloutOptions) (result *Feature, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.StopFeatureRolloutWithContext(context.Background(), stopFeatureRolloutOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// StopFeatureRolloutWithContext is an alternate form of the StopFeatureRollout method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) StopFeatureRolloutWithContext(ctx context.Context, stopFeatureRolloutOptions *StopFeatureRolloutOptions) (result *Feature, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(stopFeatureRolloutOptions, "stopFeatureRolloutOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(stopFeatureRolloutOptions, "stopFeatureRolloutOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *stopFeatureRolloutOptions.EnvironmentID,
		"feature_id": *stopFeatureRolloutOptions.FeatureID,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}/rollout`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "StopFeatureRollout")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range stopFeatureRolloutOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if stopFeatureRolloutOptions.Action != nil {
		body["action"] = stopFeatureRolloutOptions.Action
	}
	if stopFeatureRolloutOptions.RolloutPercentage != nil {
		body["rollout_percentage"] = stopFeatureRolloutOptions.RolloutPercentage
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "stop_feature_rollout", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalFeature)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CreateFeatureRule : Create Feature Rule
// Create a rule for feature flag.
func (appConfiguration *AppConfigurationV1) CreateFeatureRule(createFeatureRuleOptions *CreateFeatureRuleOptions) (result *FeatureSegmentRuleWithRuleID, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.CreateFeatureRuleWithContext(context.Background(), createFeatureRuleOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateFeatureRuleWithContext is an alternate form of the CreateFeatureRule method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) CreateFeatureRuleWithContext(ctx context.Context, createFeatureRuleOptions *CreateFeatureRuleOptions) (result *FeatureSegmentRuleWithRuleID, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createFeatureRuleOptions, "createFeatureRuleOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createFeatureRuleOptions, "createFeatureRuleOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *createFeatureRuleOptions.EnvironmentID,
		"feature_id": *createFeatureRuleOptions.FeatureID,
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}/rules`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "CreateFeatureRule")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createFeatureRuleOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createFeatureRuleOptions.Rules != nil {
		body["rules"] = createFeatureRuleOptions.Rules
	}
	if createFeatureRuleOptions.Value != nil {
		body["value"] = createFeatureRuleOptions.Value
	}
	if createFeatureRuleOptions.RuleID != nil {
		body["rule_id"] = createFeatureRuleOptions.RuleID
	}
	if createFeatureRuleOptions.RuleName != nil {
		body["rule_name"] = createFeatureRuleOptions.RuleName
	}
	if createFeatureRuleOptions.RolloutPercentage != nil {
		body["rollout_percentage"] = createFeatureRuleOptions.RolloutPercentage
	}
	if createFeatureRuleOptions.RolloutType != nil {
		body["rollout_type"] = createFeatureRuleOptions.RolloutType
	}
	if createFeatureRuleOptions.RolloutConfiguration != nil {
		body["rollout_configuration"] = createFeatureRuleOptions.RolloutConfiguration
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_feature_rule", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalFeatureSegmentRuleWithRuleID)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListFeatureRules : Get All rules for feature
// Get all the rules for a feature flag in the specified environment.
func (appConfiguration *AppConfigurationV1) ListFeatureRules(listFeatureRulesOptions *ListFeatureRulesOptions) (result *FeatureSegmentRuleListWithRuleID, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListFeatureRulesWithContext(context.Background(), listFeatureRulesOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListFeatureRulesWithContext is an alternate form of the ListFeatureRules method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListFeatureRulesWithContext(ctx context.Context, listFeatureRulesOptions *ListFeatureRulesOptions) (result *FeatureSegmentRuleListWithRuleID, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(listFeatureRulesOptions, "listFeatureRulesOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(listFeatureRulesOptions, "listFeatureRulesOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *listFeatureRulesOptions.EnvironmentID,
		"feature_id": *listFeatureRulesOptions.FeatureID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}/rules`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListFeatureRules")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listFeatureRulesOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_feature_rules", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalFeatureSegmentRuleListWithRuleID)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetFeatureRule : Get rule for feature by rule id
// Get the rule by rule id for the feature flag in the specified environment.
func (appConfiguration *AppConfigurationV1) GetFeatureRule(getFeatureRuleOptions *GetFeatureRuleOptions) (result *FeatureSegmentRuleWithRuleID, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.GetFeatureRuleWithContext(context.Background(), getFeatureRuleOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetFeatureRuleWithContext is an alternate form of the GetFeatureRule method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) GetFeatureRuleWithContext(ctx context.Context, getFeatureRuleOptions *GetFeatureRuleOptions) (result *FeatureSegmentRuleWithRuleID, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getFeatureRuleOptions, "getFeatureRuleOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getFeatureRuleOptions, "getFeatureRuleOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *getFeatureRuleOptions.EnvironmentID,
		"feature_id": *getFeatureRuleOptions.FeatureID,
		"rule_id": *getFeatureRuleOptions.RuleID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}/rules/{rule_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "GetFeatureRule")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getFeatureRuleOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_feature_rule", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalFeatureSegmentRuleWithRuleID)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateFeatureRule : Update Feature rule
// Update Feature rule.
func (appConfiguration *AppConfigurationV1) UpdateFeatureRule(updateFeatureRuleOptions *UpdateFeatureRuleOptions) (result *FeatureSegmentRuleWithRuleID, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdateFeatureRuleWithContext(context.Background(), updateFeatureRuleOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateFeatureRuleWithContext is an alternate form of the UpdateFeatureRule method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdateFeatureRuleWithContext(ctx context.Context, updateFeatureRuleOptions *UpdateFeatureRuleOptions) (result *FeatureSegmentRuleWithRuleID, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateFeatureRuleOptions, "updateFeatureRuleOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateFeatureRuleOptions, "updateFeatureRuleOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *updateFeatureRuleOptions.EnvironmentID,
		"feature_id": *updateFeatureRuleOptions.FeatureID,
		"rule_id": *updateFeatureRuleOptions.RuleID,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}/rules/{rule_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdateFeatureRule")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateFeatureRuleOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateFeatureRuleOptions.Rules != nil {
		body["rules"] = updateFeatureRuleOptions.Rules
	}
	if updateFeatureRuleOptions.Value != nil {
		body["value"] = updateFeatureRuleOptions.Value
	}
	if updateFeatureRuleOptions.RuleName != nil {
		body["rule_name"] = updateFeatureRuleOptions.RuleName
	}
	if updateFeatureRuleOptions.RolloutPercentage != nil {
		body["rollout_percentage"] = updateFeatureRuleOptions.RolloutPercentage
	}
	if updateFeatureRuleOptions.RolloutType != nil {
		body["rollout_type"] = updateFeatureRuleOptions.RolloutType
	}
	if updateFeatureRuleOptions.RolloutConfiguration != nil {
		body["rollout_configuration"] = updateFeatureRuleOptions.RolloutConfiguration
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_feature_rule", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalFeatureSegmentRuleWithRuleID)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteFeatureRule : Delete Feature rule
// Delete a feature rule.
func (appConfiguration *AppConfigurationV1) DeleteFeatureRule(deleteFeatureRuleOptions *DeleteFeatureRuleOptions) (result *WorkflowApprovalInitiatedResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.DeleteFeatureRuleWithContext(context.Background(), deleteFeatureRuleOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteFeatureRuleWithContext is an alternate form of the DeleteFeatureRule method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) DeleteFeatureRuleWithContext(ctx context.Context, deleteFeatureRuleOptions *DeleteFeatureRuleOptions) (result *WorkflowApprovalInitiatedResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteFeatureRuleOptions, "deleteFeatureRuleOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteFeatureRuleOptions, "deleteFeatureRuleOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *deleteFeatureRuleOptions.EnvironmentID,
		"feature_id": *deleteFeatureRuleOptions.FeatureID,
		"rule_id": *deleteFeatureRuleOptions.RuleID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}/rules/{rule_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "DeleteFeatureRule")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteFeatureRuleOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_feature_rule", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkflowApprovalInitiatedResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// StopFeatureRuleRollout : Stop Feature Rule Rollout
// Stop an in-progress rollout for a specific rule of a feature flag that is in a Progressive rollout state. The rollout
// for the rule is halted at the specified rollout percentage, which becomes the fixed percentage at which the rule is
// evaluated until the rollout is reconfigured. This operation is not applicable to rules that are in Manual rollout
// mode.
func (appConfiguration *AppConfigurationV1) StopFeatureRuleRollout(stopFeatureRuleRolloutOptions *StopFeatureRuleRolloutOptions) (result *FeatureSegmentRuleWithRuleID, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.StopFeatureRuleRolloutWithContext(context.Background(), stopFeatureRuleRolloutOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// StopFeatureRuleRolloutWithContext is an alternate form of the StopFeatureRuleRollout method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) StopFeatureRuleRolloutWithContext(ctx context.Context, stopFeatureRuleRolloutOptions *StopFeatureRuleRolloutOptions) (result *FeatureSegmentRuleWithRuleID, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(stopFeatureRuleRolloutOptions, "stopFeatureRuleRolloutOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(stopFeatureRuleRolloutOptions, "stopFeatureRuleRolloutOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *stopFeatureRuleRolloutOptions.EnvironmentID,
		"feature_id": *stopFeatureRuleRolloutOptions.FeatureID,
		"rule_id": *stopFeatureRuleRolloutOptions.RuleID,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}/rules/{rule_id}/rollout`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "StopFeatureRuleRollout")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range stopFeatureRuleRolloutOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if stopFeatureRuleRolloutOptions.Action != nil {
		body["action"] = stopFeatureRuleRolloutOptions.Action
	}
	if stopFeatureRuleRolloutOptions.RolloutPercentage != nil {
		body["rollout_percentage"] = stopFeatureRuleRolloutOptions.RolloutPercentage
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "stop_feature_rule_rollout", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalFeatureSegmentRuleWithRuleID)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateFeatureRuleOrder : Update Feature rule order
// Update Feature rule order.
func (appConfiguration *AppConfigurationV1) UpdateFeatureRuleOrder(updateFeatureRuleOrderOptions *UpdateFeatureRuleOrderOptions) (result *string, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdateFeatureRuleOrderWithContext(context.Background(), updateFeatureRuleOrderOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateFeatureRuleOrderWithContext is an alternate form of the UpdateFeatureRuleOrder method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdateFeatureRuleOrderWithContext(ctx context.Context, updateFeatureRuleOrderOptions *UpdateFeatureRuleOrderOptions) (result *string, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateFeatureRuleOrderOptions, "updateFeatureRuleOrderOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateFeatureRuleOrderOptions, "updateFeatureRuleOrderOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *updateFeatureRuleOrderOptions.EnvironmentID,
		"feature_id": *updateFeatureRuleOrderOptions.FeatureID,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}/rules_order`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdateFeatureRuleOrder")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateFeatureRuleOrderOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	_, err = builder.SetBodyContentJSON(updateFeatureRuleOrderOptions.UpdateFeatureRuleOrder)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = appConfiguration.Service.Request(request, &result)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_feature_rule_order", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}

// ListProperties : Get list of Properties
// List all the properties in the specified environment.
func (appConfiguration *AppConfigurationV1) ListProperties(listPropertiesOptions *ListPropertiesOptions) (result *PropertiesList, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListPropertiesWithContext(context.Background(), listPropertiesOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListPropertiesWithContext is an alternate form of the ListProperties method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListPropertiesWithContext(ctx context.Context, listPropertiesOptions *ListPropertiesOptions) (result *PropertiesList, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(listPropertiesOptions, "listPropertiesOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(listPropertiesOptions, "listPropertiesOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *listPropertiesOptions.EnvironmentID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/properties`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListProperties")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listPropertiesOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listPropertiesOptions.Expand != nil {
		builder.AddQuery("expand", fmt.Sprint(*listPropertiesOptions.Expand))
	}
	if listPropertiesOptions.Sort != nil {
		builder.AddQuery("sort", fmt.Sprint(*listPropertiesOptions.Sort))
	}
	if listPropertiesOptions.Tags != nil {
		builder.AddQuery("tags", fmt.Sprint(*listPropertiesOptions.Tags))
	}
	if listPropertiesOptions.Collections != nil {
		builder.AddQuery("collections", strings.Join(listPropertiesOptions.Collections, ","))
	}
	if listPropertiesOptions.Segments != nil {
		builder.AddQuery("segments", strings.Join(listPropertiesOptions.Segments, ","))
	}
	if listPropertiesOptions.Include != nil {
		builder.AddQuery("include", strings.Join(listPropertiesOptions.Include, ","))
	}
	if listPropertiesOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listPropertiesOptions.Limit))
	}
	if listPropertiesOptions.Offset != nil {
		builder.AddQuery("offset", fmt.Sprint(*listPropertiesOptions.Offset))
	}
	if listPropertiesOptions.Search != nil {
		builder.AddQuery("search", fmt.Sprint(*listPropertiesOptions.Search))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_properties", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalPropertiesList)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CreateProperty : Create Property
// Create a Property.
func (appConfiguration *AppConfigurationV1) CreateProperty(createPropertyOptions *CreatePropertyOptions) (result *Property, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.CreatePropertyWithContext(context.Background(), createPropertyOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreatePropertyWithContext is an alternate form of the CreateProperty method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) CreatePropertyWithContext(ctx context.Context, createPropertyOptions *CreatePropertyOptions) (result *Property, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createPropertyOptions, "createPropertyOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createPropertyOptions, "createPropertyOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *createPropertyOptions.EnvironmentID,
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/properties`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "CreateProperty")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createPropertyOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createPropertyOptions.Name != nil {
		body["name"] = createPropertyOptions.Name
	}
	if createPropertyOptions.PropertyID != nil {
		body["property_id"] = createPropertyOptions.PropertyID
	}
	if createPropertyOptions.Type != nil {
		body["type"] = createPropertyOptions.Type
	}
	if createPropertyOptions.Value != nil {
		body["value"] = createPropertyOptions.Value
	}
	if createPropertyOptions.Description != nil {
		body["description"] = createPropertyOptions.Description
	}
	if createPropertyOptions.Format != nil {
		body["format"] = createPropertyOptions.Format
	}
	if createPropertyOptions.Tags != nil {
		body["tags"] = createPropertyOptions.Tags
	}
	if createPropertyOptions.SegmentRules != nil {
		body["segment_rules"] = createPropertyOptions.SegmentRules
	}
	if createPropertyOptions.Collections != nil {
		body["collections"] = createPropertyOptions.Collections
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_property", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalProperty)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateProperty : Update Property
// Update a Property.
func (appConfiguration *AppConfigurationV1) UpdateProperty(updatePropertyOptions *UpdatePropertyOptions) (result *Property, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdatePropertyWithContext(context.Background(), updatePropertyOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdatePropertyWithContext is an alternate form of the UpdateProperty method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdatePropertyWithContext(ctx context.Context, updatePropertyOptions *UpdatePropertyOptions) (result *Property, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updatePropertyOptions, "updatePropertyOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updatePropertyOptions, "updatePropertyOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *updatePropertyOptions.EnvironmentID,
		"property_id": *updatePropertyOptions.PropertyID,
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/properties/{property_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdateProperty")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updatePropertyOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updatePropertyOptions.Name != nil {
		body["name"] = updatePropertyOptions.Name
	}
	if updatePropertyOptions.Description != nil {
		body["description"] = updatePropertyOptions.Description
	}
	if updatePropertyOptions.Value != nil {
		body["value"] = updatePropertyOptions.Value
	}
	if updatePropertyOptions.Tags != nil {
		body["tags"] = updatePropertyOptions.Tags
	}
	if updatePropertyOptions.SegmentRules != nil {
		body["segment_rules"] = updatePropertyOptions.SegmentRules
	}
	if updatePropertyOptions.Collections != nil {
		body["collections"] = updatePropertyOptions.Collections
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_property", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalProperty)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdatePropertyValues : Update Property values
// Update the property values. This method can be executed by the `writer` role. Property value and targeting rules can
// be updated, however this method does not allow assigning property to a collection.
func (appConfiguration *AppConfigurationV1) UpdatePropertyValues(updatePropertyValuesOptions *UpdatePropertyValuesOptions) (result *Property, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdatePropertyValuesWithContext(context.Background(), updatePropertyValuesOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdatePropertyValuesWithContext is an alternate form of the UpdatePropertyValues method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdatePropertyValuesWithContext(ctx context.Context, updatePropertyValuesOptions *UpdatePropertyValuesOptions) (result *Property, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updatePropertyValuesOptions, "updatePropertyValuesOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updatePropertyValuesOptions, "updatePropertyValuesOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *updatePropertyValuesOptions.EnvironmentID,
		"property_id": *updatePropertyValuesOptions.PropertyID,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/properties/{property_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdatePropertyValues")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updatePropertyValuesOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updatePropertyValuesOptions.Name != nil {
		body["name"] = updatePropertyValuesOptions.Name
	}
	if updatePropertyValuesOptions.Description != nil {
		body["description"] = updatePropertyValuesOptions.Description
	}
	if updatePropertyValuesOptions.Tags != nil {
		body["tags"] = updatePropertyValuesOptions.Tags
	}
	if updatePropertyValuesOptions.Value != nil {
		body["value"] = updatePropertyValuesOptions.Value
	}
	if updatePropertyValuesOptions.SegmentRules != nil {
		body["segment_rules"] = updatePropertyValuesOptions.SegmentRules
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_property_values", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalProperty)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetProperty : Get Property
// Retrieve details of a property.
func (appConfiguration *AppConfigurationV1) GetProperty(getPropertyOptions *GetPropertyOptions) (result *Property, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.GetPropertyWithContext(context.Background(), getPropertyOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetPropertyWithContext is an alternate form of the GetProperty method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) GetPropertyWithContext(ctx context.Context, getPropertyOptions *GetPropertyOptions) (result *Property, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getPropertyOptions, "getPropertyOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getPropertyOptions, "getPropertyOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *getPropertyOptions.EnvironmentID,
		"property_id": *getPropertyOptions.PropertyID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/properties/{property_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "GetProperty")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getPropertyOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if getPropertyOptions.Include != nil {
		builder.AddQuery("include", strings.Join(getPropertyOptions.Include, ","))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_property", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalProperty)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteProperty : Delete Property
// Delete a Property.
func (appConfiguration *AppConfigurationV1) DeleteProperty(deletePropertyOptions *DeletePropertyOptions) (result *WorkflowApprovalInitiatedResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.DeletePropertyWithContext(context.Background(), deletePropertyOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeletePropertyWithContext is an alternate form of the DeleteProperty method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) DeletePropertyWithContext(ctx context.Context, deletePropertyOptions *DeletePropertyOptions) (result *WorkflowApprovalInitiatedResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deletePropertyOptions, "deletePropertyOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deletePropertyOptions, "deletePropertyOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *deletePropertyOptions.EnvironmentID,
		"property_id": *deletePropertyOptions.PropertyID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/properties/{property_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "DeleteProperty")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deletePropertyOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_property", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkflowApprovalInitiatedResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListSegments : Get list of Segments
// List all the segments.
func (appConfiguration *AppConfigurationV1) ListSegments(listSegmentsOptions *ListSegmentsOptions) (result *SegmentsList, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListSegmentsWithContext(context.Background(), listSegmentsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListSegmentsWithContext is an alternate form of the ListSegments method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListSegmentsWithContext(ctx context.Context, listSegmentsOptions *ListSegmentsOptions) (result *SegmentsList, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(listSegmentsOptions, "listSegmentsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/segments`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListSegments")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listSegmentsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listSegmentsOptions.Expand != nil {
		builder.AddQuery("expand", fmt.Sprint(*listSegmentsOptions.Expand))
	}
	if listSegmentsOptions.Sort != nil {
		builder.AddQuery("sort", fmt.Sprint(*listSegmentsOptions.Sort))
	}
	if listSegmentsOptions.Tags != nil {
		builder.AddQuery("tags", fmt.Sprint(*listSegmentsOptions.Tags))
	}
	if listSegmentsOptions.Include != nil {
		builder.AddQuery("include", strings.Join(listSegmentsOptions.Include, ","))
	}
	if listSegmentsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listSegmentsOptions.Limit))
	}
	if listSegmentsOptions.Offset != nil {
		builder.AddQuery("offset", fmt.Sprint(*listSegmentsOptions.Offset))
	}
	if listSegmentsOptions.Search != nil {
		builder.AddQuery("search", fmt.Sprint(*listSegmentsOptions.Search))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_segments", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalSegmentsList)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CreateSegment : Create Segment
// Create a segment.
func (appConfiguration *AppConfigurationV1) CreateSegment(createSegmentOptions *CreateSegmentOptions) (result *Segment, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.CreateSegmentWithContext(context.Background(), createSegmentOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateSegmentWithContext is an alternate form of the CreateSegment method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) CreateSegmentWithContext(ctx context.Context, createSegmentOptions *CreateSegmentOptions) (result *Segment, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createSegmentOptions, "createSegmentOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createSegmentOptions, "createSegmentOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/segments`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "CreateSegment")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createSegmentOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createSegmentOptions.Name != nil {
		body["name"] = createSegmentOptions.Name
	}
	if createSegmentOptions.SegmentID != nil {
		body["segment_id"] = createSegmentOptions.SegmentID
	}
	if createSegmentOptions.Rules != nil {
		body["rules"] = createSegmentOptions.Rules
	}
	if createSegmentOptions.Description != nil {
		body["description"] = createSegmentOptions.Description
	}
	if createSegmentOptions.Tags != nil {
		body["tags"] = createSegmentOptions.Tags
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_segment", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalSegment)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateSegment : Update Segment
// Update the segment properties.
func (appConfiguration *AppConfigurationV1) UpdateSegment(updateSegmentOptions *UpdateSegmentOptions) (result *Segment, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdateSegmentWithContext(context.Background(), updateSegmentOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateSegmentWithContext is an alternate form of the UpdateSegment method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdateSegmentWithContext(ctx context.Context, updateSegmentOptions *UpdateSegmentOptions) (result *Segment, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateSegmentOptions, "updateSegmentOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateSegmentOptions, "updateSegmentOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"segment_id": *updateSegmentOptions.SegmentID,
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/segments/{segment_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdateSegment")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateSegmentOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateSegmentOptions.Name != nil {
		body["name"] = updateSegmentOptions.Name
	}
	if updateSegmentOptions.Description != nil {
		body["description"] = updateSegmentOptions.Description
	}
	if updateSegmentOptions.Tags != nil {
		body["tags"] = updateSegmentOptions.Tags
	}
	if updateSegmentOptions.Rules != nil {
		body["rules"] = updateSegmentOptions.Rules
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_segment", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalSegment)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetSegment : Get Segment
// Retrieve details of a segment.
func (appConfiguration *AppConfigurationV1) GetSegment(getSegmentOptions *GetSegmentOptions) (result *Segment, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.GetSegmentWithContext(context.Background(), getSegmentOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetSegmentWithContext is an alternate form of the GetSegment method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) GetSegmentWithContext(ctx context.Context, getSegmentOptions *GetSegmentOptions) (result *Segment, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getSegmentOptions, "getSegmentOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getSegmentOptions, "getSegmentOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"segment_id": *getSegmentOptions.SegmentID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/segments/{segment_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "GetSegment")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getSegmentOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if getSegmentOptions.Include != nil {
		builder.AddQuery("include", strings.Join(getSegmentOptions.Include, ","))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_segment", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalSegment)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteSegment : Delete Segment
// Delete a segment.
func (appConfiguration *AppConfigurationV1) DeleteSegment(deleteSegmentOptions *DeleteSegmentOptions) (result *WorkflowApprovalInitiatedResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.DeleteSegmentWithContext(context.Background(), deleteSegmentOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteSegmentWithContext is an alternate form of the DeleteSegment method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) DeleteSegmentWithContext(ctx context.Context, deleteSegmentOptions *DeleteSegmentOptions) (result *WorkflowApprovalInitiatedResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteSegmentOptions, "deleteSegmentOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteSegmentOptions, "deleteSegmentOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"segment_id": *deleteSegmentOptions.SegmentID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/segments/{segment_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "DeleteSegment")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteSegmentOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_segment", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkflowApprovalInitiatedResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListGitconfigs : Get list of Git configs
// List all the Git configs.
func (appConfiguration *AppConfigurationV1) ListGitconfigs(listGitconfigsOptions *ListGitconfigsOptions) (result *GitConfigList, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListGitconfigsWithContext(context.Background(), listGitconfigsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListGitconfigsWithContext is an alternate form of the ListGitconfigs method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListGitconfigsWithContext(ctx context.Context, listGitconfigsOptions *ListGitconfigsOptions) (result *GitConfigList, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(listGitconfigsOptions, "listGitconfigsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/gitconfigs`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListGitconfigs")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listGitconfigsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listGitconfigsOptions.Sort != nil {
		builder.AddQuery("sort", fmt.Sprint(*listGitconfigsOptions.Sort))
	}
	if listGitconfigsOptions.CollectionID != nil {
		builder.AddQuery("collection_id", fmt.Sprint(*listGitconfigsOptions.CollectionID))
	}
	if listGitconfigsOptions.EnvironmentID != nil {
		builder.AddQuery("environment_id", fmt.Sprint(*listGitconfigsOptions.EnvironmentID))
	}
	if listGitconfigsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listGitconfigsOptions.Limit))
	}
	if listGitconfigsOptions.Offset != nil {
		builder.AddQuery("offset", fmt.Sprint(*listGitconfigsOptions.Offset))
	}
	if listGitconfigsOptions.Search != nil {
		builder.AddQuery("search", fmt.Sprint(*listGitconfigsOptions.Search))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_gitconfigs", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalGitConfigList)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CreateGitconfig : Create Git config
// Create a Git config.
func (appConfiguration *AppConfigurationV1) CreateGitconfig(createGitconfigOptions *CreateGitconfigOptions) (result *CreateGitConfigResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.CreateGitconfigWithContext(context.Background(), createGitconfigOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateGitconfigWithContext is an alternate form of the CreateGitconfig method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) CreateGitconfigWithContext(ctx context.Context, createGitconfigOptions *CreateGitconfigOptions) (result *CreateGitConfigResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createGitconfigOptions, "createGitconfigOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createGitconfigOptions, "createGitconfigOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/gitconfigs`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "CreateGitconfig")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createGitconfigOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createGitconfigOptions.GitConfigName != nil {
		body["git_config_name"] = createGitconfigOptions.GitConfigName
	}
	if createGitconfigOptions.GitConfigID != nil {
		body["git_config_id"] = createGitconfigOptions.GitConfigID
	}
	if createGitconfigOptions.CollectionID != nil {
		body["collection_id"] = createGitconfigOptions.CollectionID
	}
	if createGitconfigOptions.EnvironmentID != nil {
		body["environment_id"] = createGitconfigOptions.EnvironmentID
	}
	if createGitconfigOptions.GitURL != nil {
		body["git_url"] = createGitconfigOptions.GitURL
	}
	if createGitconfigOptions.GitBranch != nil {
		body["git_branch"] = createGitconfigOptions.GitBranch
	}
	if createGitconfigOptions.GitFilePath != nil {
		body["git_file_path"] = createGitconfigOptions.GitFilePath
	}
	if createGitconfigOptions.GitToken != nil {
		body["git_token"] = createGitconfigOptions.GitToken
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_gitconfig", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalCreateGitConfigResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateGitconfig : Update Git Config
// Update the gitconfig properties.
func (appConfiguration *AppConfigurationV1) UpdateGitconfig(updateGitconfigOptions *UpdateGitconfigOptions) (result *GitConfig, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdateGitconfigWithContext(context.Background(), updateGitconfigOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateGitconfigWithContext is an alternate form of the UpdateGitconfig method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdateGitconfigWithContext(ctx context.Context, updateGitconfigOptions *UpdateGitconfigOptions) (result *GitConfig, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateGitconfigOptions, "updateGitconfigOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateGitconfigOptions, "updateGitconfigOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"git_config_id": *updateGitconfigOptions.GitConfigID,
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/gitconfigs/{git_config_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdateGitconfig")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateGitconfigOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateGitconfigOptions.GitConfigName != nil {
		body["git_config_name"] = updateGitconfigOptions.GitConfigName
	}
	if updateGitconfigOptions.CollectionID != nil {
		body["collection_id"] = updateGitconfigOptions.CollectionID
	}
	if updateGitconfigOptions.EnvironmentID != nil {
		body["environment_id"] = updateGitconfigOptions.EnvironmentID
	}
	if updateGitconfigOptions.GitURL != nil {
		body["git_url"] = updateGitconfigOptions.GitURL
	}
	if updateGitconfigOptions.GitBranch != nil {
		body["git_branch"] = updateGitconfigOptions.GitBranch
	}
	if updateGitconfigOptions.GitFilePath != nil {
		body["git_file_path"] = updateGitconfigOptions.GitFilePath
	}
	if updateGitconfigOptions.GitToken != nil {
		body["git_token"] = updateGitconfigOptions.GitToken
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_gitconfig", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalGitConfig)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetGitconfig : Get Git Config
// Retrieve details of a gitconfig.
func (appConfiguration *AppConfigurationV1) GetGitconfig(getGitconfigOptions *GetGitconfigOptions) (result *GitConfig, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.GetGitconfigWithContext(context.Background(), getGitconfigOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetGitconfigWithContext is an alternate form of the GetGitconfig method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) GetGitconfigWithContext(ctx context.Context, getGitconfigOptions *GetGitconfigOptions) (result *GitConfig, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getGitconfigOptions, "getGitconfigOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getGitconfigOptions, "getGitconfigOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"git_config_id": *getGitconfigOptions.GitConfigID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/gitconfigs/{git_config_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "GetGitconfig")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getGitconfigOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_gitconfig", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalGitConfig)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteGitconfig : Delete Git Config
// Delete a gitconfig.
func (appConfiguration *AppConfigurationV1) DeleteGitconfig(deleteGitconfigOptions *DeleteGitconfigOptions) (response *core.DetailedResponse, err error) {
	response, err = appConfiguration.DeleteGitconfigWithContext(context.Background(), deleteGitconfigOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteGitconfigWithContext is an alternate form of the DeleteGitconfig method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) DeleteGitconfigWithContext(ctx context.Context, deleteGitconfigOptions *DeleteGitconfigOptions) (response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteGitconfigOptions, "deleteGitconfigOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteGitconfigOptions, "deleteGitconfigOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"git_config_id": *deleteGitconfigOptions.GitConfigID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/gitconfigs/{git_config_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "DeleteGitconfig")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteGitconfigOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = appConfiguration.Service.Request(request, nil)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_gitconfig", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}

// PromoteGitconfig : Promote configuration
// Promote configuration, this api will write or update your chosen configuration to the GitHub based on the git url,
// file path and branch data. In simple words this api will create or updates the bootstrap json file.
// Deprecated: this method is deprecated and may be removed in a future release.
func (appConfiguration *AppConfigurationV1) PromoteGitconfig(promoteGitconfigOptions *PromoteGitconfigOptions) (result *GitConfigPromote, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.PromoteGitconfigWithContext(context.Background(), promoteGitconfigOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// PromoteGitconfigWithContext is an alternate form of the PromoteGitconfig method which supports a Context parameter
// Deprecated: this method is deprecated and may be removed in a future release.
func (appConfiguration *AppConfigurationV1) PromoteGitconfigWithContext(ctx context.Context, promoteGitconfigOptions *PromoteGitconfigOptions) (result *GitConfigPromote, response *core.DetailedResponse, err error) {
	core.GetLogger().Warn("A deprecated operation has been invoked: PromoteGitconfig")
	err = core.ValidateNotNil(promoteGitconfigOptions, "promoteGitconfigOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(promoteGitconfigOptions, "promoteGitconfigOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"git_config_id": *promoteGitconfigOptions.GitConfigID,
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/gitconfigs/{git_config_id}/promote`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "PromoteGitconfig")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range promoteGitconfigOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "promote_gitconfig", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalGitConfigPromote)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// RestoreGitconfig : Restore configuration
// Restore configuration, this api will write or update your chosen configuration from the GitHub to App configuration
// instance. The api will read the contents in the json file that was created using promote API and recreate or updates
// the App configuration instance with the file contents like properties, features and segments.
// Deprecated: this method is deprecated and may be removed in a future release.
func (appConfiguration *AppConfigurationV1) RestoreGitconfig(restoreGitconfigOptions *RestoreGitconfigOptions) (result *GitConfigRestore, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.RestoreGitconfigWithContext(context.Background(), restoreGitconfigOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// RestoreGitconfigWithContext is an alternate form of the RestoreGitconfig method which supports a Context parameter
// Deprecated: this method is deprecated and may be removed in a future release.
func (appConfiguration *AppConfigurationV1) RestoreGitconfigWithContext(ctx context.Context, restoreGitconfigOptions *RestoreGitconfigOptions) (result *GitConfigRestore, response *core.DetailedResponse, err error) {
	core.GetLogger().Warn("A deprecated operation has been invoked: RestoreGitconfig")
	err = core.ValidateNotNil(restoreGitconfigOptions, "restoreGitconfigOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(restoreGitconfigOptions, "restoreGitconfigOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"git_config_id": *restoreGitconfigOptions.GitConfigID,
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/gitconfigs/{git_config_id}/restore`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "RestoreGitconfig")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range restoreGitconfigOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "restore_gitconfig", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalGitConfigRestore)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListIntegrations : Get list of integrations
// List all the integrations.
func (appConfiguration *AppConfigurationV1) ListIntegrations(listIntegrationsOptions *ListIntegrationsOptions) (result *IntegrationList, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListIntegrationsWithContext(context.Background(), listIntegrationsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListIntegrationsWithContext is an alternate form of the ListIntegrations method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListIntegrationsWithContext(ctx context.Context, listIntegrationsOptions *ListIntegrationsOptions) (result *IntegrationList, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(listIntegrationsOptions, "listIntegrationsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/integrations`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListIntegrations")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listIntegrationsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listIntegrationsOptions.Expand != nil {
		builder.AddQuery("expand", fmt.Sprint(*listIntegrationsOptions.Expand))
	}
	if listIntegrationsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listIntegrationsOptions.Limit))
	}
	if listIntegrationsOptions.Offset != nil {
		builder.AddQuery("offset", fmt.Sprint(*listIntegrationsOptions.Offset))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_integrations", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalIntegrationList)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CreateIntegration : Create integration
// Create an integration with App Configuration service instance.
func (appConfiguration *AppConfigurationV1) CreateIntegration(createIntegrationOptions *CreateIntegrationOptions) (result *Integration, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.CreateIntegrationWithContext(context.Background(), createIntegrationOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateIntegrationWithContext is an alternate form of the CreateIntegration method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) CreateIntegrationWithContext(ctx context.Context, createIntegrationOptions *CreateIntegrationOptions) (result *Integration, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createIntegrationOptions, "createIntegrationOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createIntegrationOptions, "createIntegrationOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/integrations`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "CreateIntegration")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createIntegrationOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createIntegrationOptions.IntegrationID != nil {
		body["integration_id"] = createIntegrationOptions.IntegrationID
	}
	if createIntegrationOptions.IntegrationType != nil {
		body["integration_type"] = createIntegrationOptions.IntegrationType
	}
	if createIntegrationOptions.Metadata != nil {
		body["metadata"] = createIntegrationOptions.Metadata
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_integration", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalIntegration)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetIntegration : Get integration
// Retrieve the details of the integration.
func (appConfiguration *AppConfigurationV1) GetIntegration(getIntegrationOptions *GetIntegrationOptions) (result *Integration, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.GetIntegrationWithContext(context.Background(), getIntegrationOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetIntegrationWithContext is an alternate form of the GetIntegration method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) GetIntegrationWithContext(ctx context.Context, getIntegrationOptions *GetIntegrationOptions) (result *Integration, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getIntegrationOptions, "getIntegrationOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getIntegrationOptions, "getIntegrationOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"integration_id": *getIntegrationOptions.IntegrationID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/integrations/{integration_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "GetIntegration")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getIntegrationOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_integration", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalIntegration)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteIntegration : Delete integration
// Delete an integration.
func (appConfiguration *AppConfigurationV1) DeleteIntegration(deleteIntegrationOptions *DeleteIntegrationOptions) (response *core.DetailedResponse, err error) {
	response, err = appConfiguration.DeleteIntegrationWithContext(context.Background(), deleteIntegrationOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteIntegrationWithContext is an alternate form of the DeleteIntegration method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) DeleteIntegrationWithContext(ctx context.Context, deleteIntegrationOptions *DeleteIntegrationOptions) (response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteIntegrationOptions, "deleteIntegrationOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteIntegrationOptions, "deleteIntegrationOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"integration_id": *deleteIntegrationOptions.IntegrationID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/integrations/{integration_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "DeleteIntegration")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteIntegrationOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = appConfiguration.Service.Request(request, nil)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_integration", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}

// ListOriginconfigs : Get list of Origin Configs
// List all the Origin Configs.
func (appConfiguration *AppConfigurationV1) ListOriginconfigs(listOriginconfigsOptions *ListOriginconfigsOptions) (result *OriginConfigList, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListOriginconfigsWithContext(context.Background(), listOriginconfigsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListOriginconfigsWithContext is an alternate form of the ListOriginconfigs method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListOriginconfigsWithContext(ctx context.Context, listOriginconfigsOptions *ListOriginconfigsOptions) (result *OriginConfigList, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(listOriginconfigsOptions, "listOriginconfigsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/originconfigs`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListOriginconfigs")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listOriginconfigsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_originconfigs", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalOriginConfigList)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateOriginconfigs : Update Origin Configs
// Update the Origin Configs.
func (appConfiguration *AppConfigurationV1) UpdateOriginconfigs(updateOriginconfigsOptions *UpdateOriginconfigsOptions) (result *OriginConfigList, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdateOriginconfigsWithContext(context.Background(), updateOriginconfigsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateOriginconfigsWithContext is an alternate form of the UpdateOriginconfigs method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdateOriginconfigsWithContext(ctx context.Context, updateOriginconfigsOptions *UpdateOriginconfigsOptions) (result *OriginConfigList, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateOriginconfigsOptions, "updateOriginconfigsOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateOriginconfigsOptions, "updateOriginconfigsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/originconfigs`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdateOriginconfigs")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateOriginconfigsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateOriginconfigsOptions.AllowedOrigins != nil {
		body["allowed_origins"] = updateOriginconfigsOptions.AllowedOrigins
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_originconfigs", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalOriginConfigList)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListWorkflowConfigs : List Workflow Config
// List workflow configs.
func (appConfiguration *AppConfigurationV1) ListWorkflowConfigs(listWorkflowConfigsOptions *ListWorkflowConfigsOptions) (result *WorkflowConfigsList, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListWorkflowConfigsWithContext(context.Background(), listWorkflowConfigsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListWorkflowConfigsWithContext is an alternate form of the ListWorkflowConfigs method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListWorkflowConfigsWithContext(ctx context.Context, listWorkflowConfigsOptions *ListWorkflowConfigsOptions) (result *WorkflowConfigsList, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(listWorkflowConfigsOptions, "listWorkflowConfigsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/workflow/configs`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListWorkflowConfigs")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listWorkflowConfigsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listWorkflowConfigsOptions.Sort != nil {
		builder.AddQuery("sort", fmt.Sprint(*listWorkflowConfigsOptions.Sort))
	}
	if listWorkflowConfigsOptions.Search != nil {
		builder.AddQuery("search", fmt.Sprint(*listWorkflowConfigsOptions.Search))
	}
	if listWorkflowConfigsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listWorkflowConfigsOptions.Limit))
	}
	if listWorkflowConfigsOptions.Offset != nil {
		builder.AddQuery("offset", fmt.Sprint(*listWorkflowConfigsOptions.Offset))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_workflow_configs", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkflowConfigsList)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CreateWorkflowConfigs : Create Approval Workflow config
// Create a Approval Workflow.
func (appConfiguration *AppConfigurationV1) CreateWorkflowConfigs(createWorkflowConfigsOptions *CreateWorkflowConfigsOptions) (result *WorkflowConfigResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.CreateWorkflowConfigsWithContext(context.Background(), createWorkflowConfigsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateWorkflowConfigsWithContext is an alternate form of the CreateWorkflowConfigs method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) CreateWorkflowConfigsWithContext(ctx context.Context, createWorkflowConfigsOptions *CreateWorkflowConfigsOptions) (result *WorkflowConfigResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createWorkflowConfigsOptions, "createWorkflowConfigsOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createWorkflowConfigsOptions, "createWorkflowConfigsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/workflow/configs`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "CreateWorkflowConfigs")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createWorkflowConfigsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createWorkflowConfigsOptions.Name != nil {
		body["name"] = createWorkflowConfigsOptions.Name
	}
	if createWorkflowConfigsOptions.WorkflowID != nil {
		body["workflow_id"] = createWorkflowConfigsOptions.WorkflowID
	}
	if createWorkflowConfigsOptions.Enabled != nil {
		body["enabled"] = createWorkflowConfigsOptions.Enabled
	}
	if createWorkflowConfigsOptions.Provider != nil {
		body["provider"] = createWorkflowConfigsOptions.Provider
	}
	if createWorkflowConfigsOptions.Scope != nil {
		body["scope"] = createWorkflowConfigsOptions.Scope
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_workflow_configs", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkflowConfigResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetWorkflowConfig : get single Approval Workflow Config
// get single approval workflow configs.
func (appConfiguration *AppConfigurationV1) GetWorkflowConfig(getWorkflowConfigOptions *GetWorkflowConfigOptions) (result *WorkflowConfigResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.GetWorkflowConfigWithContext(context.Background(), getWorkflowConfigOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetWorkflowConfigWithContext is an alternate form of the GetWorkflowConfig method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) GetWorkflowConfigWithContext(ctx context.Context, getWorkflowConfigOptions *GetWorkflowConfigOptions) (result *WorkflowConfigResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getWorkflowConfigOptions, "getWorkflowConfigOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getWorkflowConfigOptions, "getWorkflowConfigOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"workflow_config_id": *getWorkflowConfigOptions.WorkflowConfigID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/workflow/configs/{workflow_config_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "GetWorkflowConfig")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getWorkflowConfigOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_workflow_config", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkflowConfigResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateWorkflowConfigs : Update Approval Workflow config
// Update a Approval Workflow.
func (appConfiguration *AppConfigurationV1) UpdateWorkflowConfigs(updateWorkflowConfigsOptions *UpdateWorkflowConfigsOptions) (result *WorkflowConfigResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdateWorkflowConfigsWithContext(context.Background(), updateWorkflowConfigsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateWorkflowConfigsWithContext is an alternate form of the UpdateWorkflowConfigs method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdateWorkflowConfigsWithContext(ctx context.Context, updateWorkflowConfigsOptions *UpdateWorkflowConfigsOptions) (result *WorkflowConfigResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateWorkflowConfigsOptions, "updateWorkflowConfigsOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateWorkflowConfigsOptions, "updateWorkflowConfigsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"workflow_config_id": *updateWorkflowConfigsOptions.WorkflowConfigID,
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/workflow/configs/{workflow_config_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdateWorkflowConfigs")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateWorkflowConfigsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateWorkflowConfigsOptions.Name != nil {
		body["name"] = updateWorkflowConfigsOptions.Name
	}
	if updateWorkflowConfigsOptions.WorkflowID != nil {
		body["workflow_id"] = updateWorkflowConfigsOptions.WorkflowID
	}
	if updateWorkflowConfigsOptions.Enabled != nil {
		body["enabled"] = updateWorkflowConfigsOptions.Enabled
	}
	if updateWorkflowConfigsOptions.Provider != nil {
		body["provider"] = updateWorkflowConfigsOptions.Provider
	}
	if updateWorkflowConfigsOptions.Scope != nil {
		body["scope"] = updateWorkflowConfigsOptions.Scope
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_workflow_configs", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkflowConfigResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteWorkflowConfigs : Delete Approval Workflow config
// Delete a Approval Workflow config.
func (appConfiguration *AppConfigurationV1) DeleteWorkflowConfigs(deleteWorkflowConfigsOptions *DeleteWorkflowConfigsOptions) (response *core.DetailedResponse, err error) {
	response, err = appConfiguration.DeleteWorkflowConfigsWithContext(context.Background(), deleteWorkflowConfigsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteWorkflowConfigsWithContext is an alternate form of the DeleteWorkflowConfigs method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) DeleteWorkflowConfigsWithContext(ctx context.Context, deleteWorkflowConfigsOptions *DeleteWorkflowConfigsOptions) (response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteWorkflowConfigsOptions, "deleteWorkflowConfigsOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteWorkflowConfigsOptions, "deleteWorkflowConfigsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"workflow_config_id": *deleteWorkflowConfigsOptions.WorkflowConfigID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/workflow/configs/{workflow_config_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "DeleteWorkflowConfigs")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteWorkflowConfigsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = appConfiguration.Service.Request(request, nil)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_workflow_configs", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}

// ToggleWorkflowConfig : Toggle Approval Workflow config
// Toggle a Approval Workflow.
func (appConfiguration *AppConfigurationV1) ToggleWorkflowConfig(toggleWorkflowConfigOptions *ToggleWorkflowConfigOptions) (result *WorkflowConfigResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ToggleWorkflowConfigWithContext(context.Background(), toggleWorkflowConfigOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ToggleWorkflowConfigWithContext is an alternate form of the ToggleWorkflowConfig method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ToggleWorkflowConfigWithContext(ctx context.Context, toggleWorkflowConfigOptions *ToggleWorkflowConfigOptions) (result *WorkflowConfigResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(toggleWorkflowConfigOptions, "toggleWorkflowConfigOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(toggleWorkflowConfigOptions, "toggleWorkflowConfigOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"workflow_config_id": *toggleWorkflowConfigOptions.WorkflowConfigID,
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/workflow/configs/{workflow_config_id}/toggle`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ToggleWorkflowConfig")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range toggleWorkflowConfigOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if toggleWorkflowConfigOptions.Enabled != nil {
		body["enabled"] = toggleWorkflowConfigOptions.Enabled
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "toggle_workflow_config", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkflowConfigResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// TestWorkflowConfig : Test an Approval Workflow config
// Test a Workflow.
func (appConfiguration *AppConfigurationV1) TestWorkflowConfig(testWorkflowConfigOptions *TestWorkflowConfigOptions) (result *WorkflowProviderValidationResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.TestWorkflowConfigWithContext(context.Background(), testWorkflowConfigOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// TestWorkflowConfigWithContext is an alternate form of the TestWorkflowConfig method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) TestWorkflowConfigWithContext(ctx context.Context, testWorkflowConfigOptions *TestWorkflowConfigOptions) (result *WorkflowProviderValidationResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(testWorkflowConfigOptions, "testWorkflowConfigOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(testWorkflowConfigOptions, "testWorkflowConfigOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"workflow_config_id": *testWorkflowConfigOptions.WorkflowConfigID,
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/workflow/configs/{workflow_config_id}/test`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "TestWorkflowConfig")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range testWorkflowConfigOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "test_workflow_config", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkflowProviderValidationResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ImportConfig : Import instance configuration
// Import configuration to the instance.
func (appConfiguration *AppConfigurationV1) ImportConfig(importConfigOptions *ImportConfigOptions) (result *InstanceConfigAcceptedResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ImportConfigWithContext(context.Background(), importConfigOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ImportConfigWithContext is an alternate form of the ImportConfig method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ImportConfigWithContext(ctx context.Context, importConfigOptions *ImportConfigOptions) (result *InstanceConfigAcceptedResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(importConfigOptions, "importConfigOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(importConfigOptions, "importConfigOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/config`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ImportConfig")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range importConfigOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	if importConfigOptions.Clean != nil {
		builder.AddQuery("clean", fmt.Sprint(*importConfigOptions.Clean))
	}

	body := make(map[string]interface{})
	if importConfigOptions.Environments != nil {
		body["environments"] = importConfigOptions.Environments
	}
	if importConfigOptions.Collections != nil {
		body["collections"] = importConfigOptions.Collections
	}
	if importConfigOptions.Segments != nil {
		body["segments"] = importConfigOptions.Segments
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "import_config", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalInstanceConfigAcceptedResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListInstanceConfig : Export instance configuration
// Get the instance configuration.
func (appConfiguration *AppConfigurationV1) ListInstanceConfig(listInstanceConfigOptions *ListInstanceConfigOptions) (result *ImportConfig, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListInstanceConfigWithContext(context.Background(), listInstanceConfigOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListInstanceConfigWithContext is an alternate form of the ListInstanceConfig method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListInstanceConfigWithContext(ctx context.Context, listInstanceConfigOptions *ListInstanceConfigOptions) (result *ImportConfig, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(listInstanceConfigOptions, "listInstanceConfigOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/config`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListInstanceConfig")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listInstanceConfigOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_instance_config", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalImportConfig)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// PromoteRestoreConfig : Promote or Restore snapshot configuration
// This api will either promote or restore your chosen configuration from or to the GitHub based on the git url, file
// path and branch data.
func (appConfiguration *AppConfigurationV1) PromoteRestoreConfig(promoteRestoreConfigOptions *PromoteRestoreConfigOptions) (result ConfigActionIntf, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.PromoteRestoreConfigWithContext(context.Background(), promoteRestoreConfigOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// PromoteRestoreConfigWithContext is an alternate form of the PromoteRestoreConfig method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) PromoteRestoreConfigWithContext(ctx context.Context, promoteRestoreConfigOptions *PromoteRestoreConfigOptions) (result ConfigActionIntf, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(promoteRestoreConfigOptions, "promoteRestoreConfigOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(promoteRestoreConfigOptions, "promoteRestoreConfigOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/config`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "PromoteRestoreConfig")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range promoteRestoreConfigOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	builder.AddQuery("git_config_id", fmt.Sprint(*promoteRestoreConfigOptions.GitConfigID))
	builder.AddQuery("action", fmt.Sprint(*promoteRestoreConfigOptions.Action))

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "promote_restore_config", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalConfigAction)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// InstanceConfigStatus : Get status of instance configuration import/export
// Get the status of instance configuration operation.
func (appConfiguration *AppConfigurationV1) InstanceConfigStatus(instanceConfigStatusOptions *InstanceConfigStatusOptions) (result *InstanceConfigStatusResponse, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.InstanceConfigStatusWithContext(context.Background(), instanceConfigStatusOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// InstanceConfigStatusWithContext is an alternate form of the InstanceConfigStatus method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) InstanceConfigStatusWithContext(ctx context.Context, instanceConfigStatusOptions *InstanceConfigStatusOptions) (result *InstanceConfigStatusResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(instanceConfigStatusOptions, "instanceConfigStatusOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(instanceConfigStatusOptions, "instanceConfigStatusOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"reference_id": *instanceConfigStatusOptions.ReferenceID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/config/status/{reference_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "InstanceConfigStatus")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range instanceConfigStatusOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	builder.AddQuery("action", fmt.Sprint(*instanceConfigStatusOptions.Action))

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "instance_config_status", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalInstanceConfigStatusResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListGuardedRollouts : List Guarded Rollouts
// List all the guarded rollouts for the specified feature flag in the given environment.
func (appConfiguration *AppConfigurationV1) ListGuardedRollouts(listGuardedRolloutsOptions *ListGuardedRolloutsOptions) (result *GuardedRolloutsList, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListGuardedRolloutsWithContext(context.Background(), listGuardedRolloutsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListGuardedRolloutsWithContext is an alternate form of the ListGuardedRollouts method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListGuardedRolloutsWithContext(ctx context.Context, listGuardedRolloutsOptions *ListGuardedRolloutsOptions) (result *GuardedRolloutsList, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(listGuardedRolloutsOptions, "listGuardedRolloutsOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(listGuardedRolloutsOptions, "listGuardedRolloutsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *listGuardedRolloutsOptions.EnvironmentID,
		"feature_id": *listGuardedRolloutsOptions.FeatureID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}/guarded-rollouts`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListGuardedRollouts")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listGuardedRolloutsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listGuardedRolloutsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listGuardedRolloutsOptions.Limit))
	}
	if listGuardedRolloutsOptions.Offset != nil {
		builder.AddQuery("offset", fmt.Sprint(*listGuardedRolloutsOptions.Offset))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_guarded_rollouts", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalGuardedRolloutsList)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetGuardedRollout : Get Guarded Rollout
// Get the details of a specific guarded rollout for a feature flag.
func (appConfiguration *AppConfigurationV1) GetGuardedRollout(getGuardedRolloutOptions *GetGuardedRolloutOptions) (result *GuardedRolloutDetail, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.GetGuardedRolloutWithContext(context.Background(), getGuardedRolloutOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetGuardedRolloutWithContext is an alternate form of the GetGuardedRollout method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) GetGuardedRolloutWithContext(ctx context.Context, getGuardedRolloutOptions *GetGuardedRolloutOptions) (result *GuardedRolloutDetail, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getGuardedRolloutOptions, "getGuardedRolloutOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getGuardedRolloutOptions, "getGuardedRolloutOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *getGuardedRolloutOptions.EnvironmentID,
		"feature_id": *getGuardedRolloutOptions.FeatureID,
		"rollout_id": *getGuardedRolloutOptions.RolloutID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}/guarded-rollouts/{rollout_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "GetGuardedRollout")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getGuardedRolloutOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_guarded_rollout", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalGuardedRolloutDetail)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetGuardedRolloutMetric : Get Guarded Rollout Metric
// Get the metric details and statistical results for a specific metric of a guarded rollout.
func (appConfiguration *AppConfigurationV1) GetGuardedRolloutMetric(getGuardedRolloutMetricOptions *GetGuardedRolloutMetricOptions) (result *GuardedRolloutMetricDetail, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.GetGuardedRolloutMetricWithContext(context.Background(), getGuardedRolloutMetricOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetGuardedRolloutMetricWithContext is an alternate form of the GetGuardedRolloutMetric method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) GetGuardedRolloutMetricWithContext(ctx context.Context, getGuardedRolloutMetricOptions *GetGuardedRolloutMetricOptions) (result *GuardedRolloutMetricDetail, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getGuardedRolloutMetricOptions, "getGuardedRolloutMetricOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getGuardedRolloutMetricOptions, "getGuardedRolloutMetricOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"environment_id": *getGuardedRolloutMetricOptions.EnvironmentID,
		"feature_id": *getGuardedRolloutMetricOptions.FeatureID,
		"rollout_id": *getGuardedRolloutMetricOptions.RolloutID,
		"metric_id": *getGuardedRolloutMetricOptions.MetricID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/environments/{environment_id}/features/{feature_id}/guarded-rollouts/{rollout_id}/metrics/{metric_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "GetGuardedRolloutMetric")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getGuardedRolloutMetricOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_guarded_rollout_metric", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalGuardedRolloutMetricDetail)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListMetrics : Get list of Metrics
// List all the metrics in the App Configuration service instance.
func (appConfiguration *AppConfigurationV1) ListMetrics(listMetricsOptions *ListMetricsOptions) (result *MetricsList, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.ListMetricsWithContext(context.Background(), listMetricsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListMetricsWithContext is an alternate form of the ListMetrics method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) ListMetricsWithContext(ctx context.Context, listMetricsOptions *ListMetricsOptions) (result *MetricsList, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(listMetricsOptions, "listMetricsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/metrics`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "ListMetrics")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listMetricsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listMetricsOptions.Expand != nil {
		builder.AddQuery("expand", fmt.Sprint(*listMetricsOptions.Expand))
	}
	if listMetricsOptions.Include != nil {
		builder.AddQuery("include", strings.Join(listMetricsOptions.Include, ","))
	}
	if listMetricsOptions.Search != nil {
		builder.AddQuery("search", fmt.Sprint(*listMetricsOptions.Search))
	}
	if listMetricsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listMetricsOptions.Limit))
	}
	if listMetricsOptions.Offset != nil {
		builder.AddQuery("offset", fmt.Sprint(*listMetricsOptions.Offset))
	}
	if listMetricsOptions.Sort != nil {
		builder.AddQuery("sort", fmt.Sprint(*listMetricsOptions.Sort))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_metrics", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalMetricsList)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CreateMetric : Create Metric
// Create a metric in the App Configuration service instance.
func (appConfiguration *AppConfigurationV1) CreateMetric(createMetricOptions *CreateMetricOptions) (result *Metric, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.CreateMetricWithContext(context.Background(), createMetricOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateMetricWithContext is an alternate form of the CreateMetric method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) CreateMetricWithContext(ctx context.Context, createMetricOptions *CreateMetricOptions) (result *Metric, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createMetricOptions, "createMetricOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createMetricOptions, "createMetricOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/metrics`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "CreateMetric")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createMetricOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createMetricOptions.MetricID != nil {
		body["metric_id"] = createMetricOptions.MetricID
	}
	if createMetricOptions.MetricName != nil {
		body["metric_name"] = createMetricOptions.MetricName
	}
	if createMetricOptions.MetricType != nil {
		body["metric_type"] = createMetricOptions.MetricType
	}
	if createMetricOptions.EventType != nil {
		body["event_type"] = createMetricOptions.EventType
	}
	if createMetricOptions.EventKey != nil {
		body["event_key"] = createMetricOptions.EventKey
	}
	if createMetricOptions.Direction != nil {
		body["direction"] = createMetricOptions.Direction
	}
	if createMetricOptions.Description != nil {
		body["description"] = createMetricOptions.Description
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_metric", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalMetric)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetMetric : Get Metric
// Get the details of a specific metric.
func (appConfiguration *AppConfigurationV1) GetMetric(getMetricOptions *GetMetricOptions) (result *MetricDetail, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.GetMetricWithContext(context.Background(), getMetricOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetMetricWithContext is an alternate form of the GetMetric method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) GetMetricWithContext(ctx context.Context, getMetricOptions *GetMetricOptions) (result *MetricDetail, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getMetricOptions, "getMetricOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getMetricOptions, "getMetricOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"metric_id": *getMetricOptions.MetricID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/metrics/{metric_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "GetMetric")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getMetricOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if getMetricOptions.Include != nil {
		builder.AddQuery("include", strings.Join(getMetricOptions.Include, ","))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_metric", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalMetricDetail)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateMetric : Update Metric
// Update a metric.
func (appConfiguration *AppConfigurationV1) UpdateMetric(updateMetricOptions *UpdateMetricOptions) (result *Metric, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.UpdateMetricWithContext(context.Background(), updateMetricOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateMetricWithContext is an alternate form of the UpdateMetric method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) UpdateMetricWithContext(ctx context.Context, updateMetricOptions *UpdateMetricOptions) (result *Metric, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateMetricOptions, "updateMetricOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateMetricOptions, "updateMetricOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"metric_id": *updateMetricOptions.MetricID,
	}

	builder := core.NewRequestBuilder(core.PUT)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/metrics/{metric_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "UpdateMetric")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateMetricOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateMetricOptions.MetricName != nil {
		body["metric_name"] = updateMetricOptions.MetricName
	}
	if updateMetricOptions.Description != nil {
		body["description"] = updateMetricOptions.Description
	}
	if updateMetricOptions.EventKey != nil {
		body["event_key"] = updateMetricOptions.EventKey
	}
	if updateMetricOptions.Direction != nil {
		body["direction"] = updateMetricOptions.Direction
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_metric", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalMetric)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteMetric : Delete Metric
// Delete a metric from the App Configuration service instance.
func (appConfiguration *AppConfigurationV1) DeleteMetric(deleteMetricOptions *DeleteMetricOptions) (response *core.DetailedResponse, err error) {
	response, err = appConfiguration.DeleteMetricWithContext(context.Background(), deleteMetricOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteMetricWithContext is an alternate form of the DeleteMetric method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) DeleteMetricWithContext(ctx context.Context, deleteMetricOptions *DeleteMetricOptions) (response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteMetricOptions, "deleteMetricOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteMetricOptions, "deleteMetricOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"metric_id": *deleteMetricOptions.MetricID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/metrics/{metric_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "DeleteMetric")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteMetricOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = appConfiguration.Service.Request(request, nil)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_metric", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}

// SetMetricFavorite : Set Metric Favorite Status
// Mark or unmark a metric as favorite.
func (appConfiguration *AppConfigurationV1) SetMetricFavorite(setMetricFavoriteOptions *SetMetricFavoriteOptions) (result *Metric, response *core.DetailedResponse, err error) {
	result, response, err = appConfiguration.SetMetricFavoriteWithContext(context.Background(), setMetricFavoriteOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// SetMetricFavoriteWithContext is an alternate form of the SetMetricFavorite method which supports a Context parameter
func (appConfiguration *AppConfigurationV1) SetMetricFavoriteWithContext(ctx context.Context, setMetricFavoriteOptions *SetMetricFavoriteOptions) (result *Metric, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(setMetricFavoriteOptions, "setMetricFavoriteOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(setMetricFavoriteOptions, "setMetricFavoriteOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"metric_id": *setMetricFavoriteOptions.MetricID,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = appConfiguration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(appConfiguration.Service.Options.URL, `/metrics/{metric_id}/favorite`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("app_configuration", "V1", "SetMetricFavorite")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range setMetricFavoriteOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if setMetricFavoriteOptions.IsFavorite != nil {
		body["is_favorite"] = setMetricFavoriteOptions.IsFavorite
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = appConfiguration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "set_metric_favorite", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalMetric)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}
func getServiceComponentInfo() *core.ProblemComponent {
	return core.NewProblemComponent(DefaultServiceName, "1.0")
}

// Collection : Details of the collection.
type Collection struct {
	// Collection name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Collection Id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	CollectionID *string `json:"collection_id" validate:"required"`

	// Collection description.
	Description *string `json:"description,omitempty"`

	// Tags associated with the collection, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Creation time of the collection.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Last updated time of the collection data.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// Collection URL.
	Href *string `json:"href,omitempty"`

	// List of Features associated with the collection.
	Features []FeatureOutput `json:"features,omitempty"`

	// List of properties associated with the collection.
	Properties []PropertyOutput `json:"properties,omitempty"`

	// List of snapshots associated with the collection.
	Snapshots []SnapshotOutput `json:"snapshots,omitempty"`

	// Number of features associated with the collection.
	FeaturesCount *int64 `json:"features_count,omitempty"`

	// Number of properties associated with the collection.
	PropertiesCount *int64 `json:"properties_count,omitempty"`

	// Number of snapshot associated with the collection.
	SnapshotCount *int64 `json:"snapshot_count,omitempty"`

	// Workflow approval information attached to a resource when it's under approval. This field is only present when
	// workflow is enabled and the resource has an active change request.
	WorkflowApproval *WorkflowApprovalInfo `json:"workflow_approval,omitempty"`
}

// NewCollection : Instantiate Collection (Generic Model Constructor)
func (*AppConfigurationV1) NewCollection(name string, collectionID string) (_model *Collection, err error) {
	_model = &Collection{
		Name: core.StringPtr(name),
		CollectionID: core.StringPtr(collectionID),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalCollection unmarshals an instance of Collection from the specified map of raw messages.
func UnmarshalCollection(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Collection)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "collection_id", &obj.CollectionID)
	if err != nil {
		err = core.SDKErrorf(err, "", "collection_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "tags", &obj.Tags)
	if err != nil {
		err = core.SDKErrorf(err, "", "tags-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "features", &obj.Features, UnmarshalFeatureOutput)
	if err != nil {
		err = core.SDKErrorf(err, "", "features-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "properties", &obj.Properties, UnmarshalPropertyOutput)
	if err != nil {
		err = core.SDKErrorf(err, "", "properties-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "snapshots", &obj.Snapshots, UnmarshalSnapshotOutput)
	if err != nil {
		err = core.SDKErrorf(err, "", "snapshots-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "features_count", &obj.FeaturesCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "features_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "properties_count", &obj.PropertiesCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "properties_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "snapshot_count", &obj.SnapshotCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "snapshot_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "workflow_approval", &obj.WorkflowApproval, UnmarshalWorkflowApprovalInfo)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_approval-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// CollectionList : List of all Collections.
type CollectionList struct {
	// Array of collections.
	Collections []Collection `json:"collections" validate:"required"`

	// The number of records that are retrieved in a list.
	Limit *int64 `json:"limit" validate:"required"`

	// The number of records that are skipped in a list.
	Offset *int64 `json:"offset" validate:"required"`

	// The total number of records.
	TotalCount *int64 `json:"total_count" validate:"required"`

	// URL to navigate to the first page of records.
	First *PaginatedListFirst `json:"first" validate:"required"`

	// URL to navigate to the previous list of records.
	Previous *PaginatedListPrevious `json:"previous,omitempty"`

	// URL to navigate to the next list of records.
	Next *PaginatedListNext `json:"next,omitempty"`

	// URL to navigate to the last page of records.
	Last *PaginatedListLast `json:"last" validate:"required"`
}

// UnmarshalCollectionList unmarshals an instance of CollectionList from the specified map of raw messages.
func UnmarshalCollectionList(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(CollectionList)
	err = core.UnmarshalModel(m, "collections", &obj.Collections, UnmarshalCollection)
	if err != nil {
		err = core.SDKErrorf(err, "", "collections-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "offset", &obj.Offset)
	if err != nil {
		err = core.SDKErrorf(err, "", "offset-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_count", &obj.TotalCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPaginatedListFirst)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "previous", &obj.Previous, UnmarshalPaginatedListPrevious)
	if err != nil {
		err = core.SDKErrorf(err, "", "previous-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPaginatedListNext)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "last", &obj.Last, UnmarshalPaginatedListLast)
	if err != nil {
		err = core.SDKErrorf(err, "", "last-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *CollectionList) GetNextOffset() (*int64, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	offset, err := core.GetQueryParam(resp.Next.Href, "offset")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if offset == nil {
		return nil, nil
	}
	var offsetValue int64
	offsetValue, err = strconv.ParseInt(*offset, 10, 64)
	if err != nil {
		err = core.SDKErrorf(err, "", "parse-int-query-error", common.GetComponentInfo())
		return nil, err
	}
	return core.Int64Ptr(offsetValue), nil
}

// CollectionLite : Details of the collection.
type CollectionLite struct {
	// Collection name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Collection Id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	CollectionID *string `json:"collection_id" validate:"required"`

	// Collection description.
	Description *string `json:"description,omitempty"`

	// Tags associated with the collection, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Creation time of the collection.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Last updated time of the collection data.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// Collection URL.
	Href *string `json:"href,omitempty"`
}

// UnmarshalCollectionLite unmarshals an instance of CollectionLite from the specified map of raw messages.
func UnmarshalCollectionLite(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(CollectionLite)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "collection_id", &obj.CollectionID)
	if err != nil {
		err = core.SDKErrorf(err, "", "collection_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "tags", &obj.Tags)
	if err != nil {
		err = core.SDKErrorf(err, "", "tags-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// CollectionRef : CollectionRef struct
type CollectionRef struct {
	// Collection id.
	CollectionID *string `json:"collection_id" validate:"required"`

	// Name of the collection.
	Name *string `json:"name,omitempty"`
}

// NewCollectionRef : Instantiate CollectionRef (Generic Model Constructor)
func (*AppConfigurationV1) NewCollectionRef(collectionID string) (_model *CollectionRef, err error) {
	_model = &CollectionRef{
		CollectionID: core.StringPtr(collectionID),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalCollectionRef unmarshals an instance of CollectionRef from the specified map of raw messages.
func UnmarshalCollectionRef(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(CollectionRef)
	err = core.UnmarshalPrimitive(m, "collection_id", &obj.CollectionID)
	if err != nil {
		err = core.SDKErrorf(err, "", "collection_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// CollectionUpdateRef : CollectionUpdateRef struct
type CollectionUpdateRef struct {
	// Collection id.
	CollectionID *string `json:"collection_id" validate:"required"`

	// Remove the association with the given collection_id if deleted is `true`.
	Deleted *bool `json:"deleted,omitempty"`
}

// NewCollectionUpdateRef : Instantiate CollectionUpdateRef (Generic Model Constructor)
func (*AppConfigurationV1) NewCollectionUpdateRef(collectionID string) (_model *CollectionUpdateRef, err error) {
	_model = &CollectionUpdateRef{
		CollectionID: core.StringPtr(collectionID),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalCollectionUpdateRef unmarshals an instance of CollectionUpdateRef from the specified map of raw messages.
func UnmarshalCollectionUpdateRef(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(CollectionUpdateRef)
	err = core.UnmarshalPrimitive(m, "collection_id", &obj.CollectionID)
	if err != nil {
		err = core.SDKErrorf(err, "", "collection_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "deleted", &obj.Deleted)
	if err != nil {
		err = core.SDKErrorf(err, "", "deleted-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ConfigAction : ConfigAction struct
// Models which "extend" this model:
// - ConfigActionGitConfigPromote
// - ConfigActionGitConfigRestore
type ConfigAction struct {
	// Git commit id will be given as part of the response upon successful git operation.
	GitCommitID *string `json:"git_commit_id,omitempty"`

	// Git commit message.
	GitCommitMessage *string `json:"git_commit_message,omitempty"`

	// Latest time when the snapshot was synced to git.
	LastSyncTime *strfmt.DateTime `json:"last_sync_time,omitempty"`

	// The environments array will contain the environment data and it will also contains properties array and features
	// array that belongs to that environment.
	Environments []ImportEnvironmentSchema `json:"environments,omitempty"`

	// Segments that belongs to the features or properties.
	Segments []ImportSegmentSchema `json:"segments,omitempty"`
}
func (*ConfigAction) isaConfigAction() bool {
	return true
}

type ConfigActionIntf interface {
	isaConfigAction() bool
}

// UnmarshalConfigAction unmarshals an instance of ConfigAction from the specified map of raw messages.
func UnmarshalConfigAction(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ConfigAction)
	err = core.UnmarshalPrimitive(m, "git_commit_id", &obj.GitCommitID)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_commit_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "git_commit_message", &obj.GitCommitMessage)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_commit_message-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "last_sync_time", &obj.LastSyncTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "last_sync_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "environments", &obj.Environments, UnmarshalImportEnvironmentSchema)
	if err != nil {
		err = core.SDKErrorf(err, "", "environments-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "segments", &obj.Segments, UnmarshalImportSegmentSchema)
	if err != nil {
		err = core.SDKErrorf(err, "", "segments-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// CreateCollectionOptions : The CreateCollection options.
type CreateCollectionOptions struct {
	// Collection name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Collection Id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	CollectionID *string `json:"collection_id" validate:"required"`

	// Collection description.
	Description *string `json:"description,omitempty"`

	// Tags associated with the collection, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewCreateCollectionOptions : Instantiate CreateCollectionOptions
func (*AppConfigurationV1) NewCreateCollectionOptions(name string, collectionID string) *CreateCollectionOptions {
	return &CreateCollectionOptions{
		Name: core.StringPtr(name),
		CollectionID: core.StringPtr(collectionID),
	}
}

// SetName : Allow user to set Name
func (_options *CreateCollectionOptions) SetName(name string) *CreateCollectionOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetCollectionID : Allow user to set CollectionID
func (_options *CreateCollectionOptions) SetCollectionID(collectionID string) *CreateCollectionOptions {
	_options.CollectionID = core.StringPtr(collectionID)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *CreateCollectionOptions) SetDescription(description string) *CreateCollectionOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *CreateCollectionOptions) SetTags(tags string) *CreateCollectionOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateCollectionOptions) SetHeaders(param map[string]string) *CreateCollectionOptions {
	options.Headers = param
	return options
}

// CreateEnvironmentOptions : The CreateEnvironment options.
type CreateEnvironmentOptions struct {
	// Environment name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Environment id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	EnvironmentID *string `json:"environment_id" validate:"required"`

	// Environment description.
	Description *string `json:"description,omitempty"`

	// Tags associated with the environment, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Color code to distinguish the environment. The Hex code for the color. For example `#FF0000` for `red`.
	ColorCode *string `json:"color_code,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewCreateEnvironmentOptions : Instantiate CreateEnvironmentOptions
func (*AppConfigurationV1) NewCreateEnvironmentOptions(name string, environmentID string) *CreateEnvironmentOptions {
	return &CreateEnvironmentOptions{
		Name: core.StringPtr(name),
		EnvironmentID: core.StringPtr(environmentID),
	}
}

// SetName : Allow user to set Name
func (_options *CreateEnvironmentOptions) SetName(name string) *CreateEnvironmentOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *CreateEnvironmentOptions) SetEnvironmentID(environmentID string) *CreateEnvironmentOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *CreateEnvironmentOptions) SetDescription(description string) *CreateEnvironmentOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *CreateEnvironmentOptions) SetTags(tags string) *CreateEnvironmentOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetColorCode : Allow user to set ColorCode
func (_options *CreateEnvironmentOptions) SetColorCode(colorCode string) *CreateEnvironmentOptions {
	_options.ColorCode = core.StringPtr(colorCode)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateEnvironmentOptions) SetHeaders(param map[string]string) *CreateEnvironmentOptions {
	options.Headers = param
	return options
}

// CreateFeatureOptions : The CreateFeature options.
type CreateFeatureOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Feature id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	FeatureID *string `json:"feature_id" validate:"required"`

	// Type of the feature (BOOLEAN, STRING, NUMERIC). If `type` is `STRING`, then `format` attribute is required.
	Type *string `json:"type" validate:"required"`

	// Value of the feature when it is enabled. The value can be Boolean, Numeric, String - TEXT, String - JSON, String -
	// YAML value as per the `type` and `format` attributes.
	EnabledValue interface{} `json:"enabled_value" validate:"required"`

	// Value of the feature when it is disabled. The value can be Boolean, Numeric, String - TEXT, String - JSON, String -
	// YAML value as per the `type` and `format` attributes.
	DisabledValue interface{} `json:"disabled_value" validate:"required"`

	// Feature description.
	Description *string `json:"description,omitempty"`

	// Format of the feature (TEXT, JSON, YAML) and it is a required attribute when `type` is `STRING`. It is not required
	// for `BOOLEAN` and `NUMERIC` types. This property is populated in the response body of `POST, PUT and GET` calls if
	// the type `STRING` is used and not populated for `BOOLEAN` and `NUMERIC` types.
	Format *string `json:"format,omitempty"`

	// The state of the feature flag.
	Enabled *bool `json:"enabled,omitempty"`

	// Rollout percentage associated with feature flag. Supported only for Lite and Enterprise plans.
	RolloutPercentage *int64 `json:"rollout_percentage,omitempty"`

	// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
	// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
	RolloutType *string `json:"rollout_type,omitempty"`

	// Configuration that controls the rollout behaviour for a Progressive or Guarded rollout type.
	RolloutConfiguration *RolloutConfiguration `json:"rollout_configuration,omitempty"`

	// Tags associated with the feature, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// DEPRECATED: This field is deprecated and will be removed. Use rules api to manage rules. This used to Specify the
	// targeting rules that is used to set different feature flag values for different segments.
	// Deprecated: this field is deprecated and may be removed in a future release.
	SegmentRules []FeatureSegmentRule `json:"segment_rules,omitempty"`

	// List of collection id representing the collections that are associated with the specified feature flag.
	Collections []CollectionRef `json:"collections,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the CreateFeatureOptions.Type property.
// Type of the feature (BOOLEAN, STRING, NUMERIC). If `type` is `STRING`, then `format` attribute is required.
const (
	CreateFeatureOptions_Type_Boolean = "BOOLEAN"
	CreateFeatureOptions_Type_Numeric = "NUMERIC"
	CreateFeatureOptions_Type_String = "STRING"
)

// Constants associated with the CreateFeatureOptions.Format property.
// Format of the feature (TEXT, JSON, YAML) and it is a required attribute when `type` is `STRING`. It is not required
// for `BOOLEAN` and `NUMERIC` types. This property is populated in the response body of `POST, PUT and GET` calls if
// the type `STRING` is used and not populated for `BOOLEAN` and `NUMERIC` types.
const (
	CreateFeatureOptions_Format_JSON = "JSON"
	CreateFeatureOptions_Format_Text = "TEXT"
	CreateFeatureOptions_Format_Yaml = "YAML"
)

// Constants associated with the CreateFeatureOptions.RolloutType property.
// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
const (
	CreateFeatureOptions_RolloutType_Guarded = "GUARDED"
	CreateFeatureOptions_RolloutType_Manual = "MANUAL"
	CreateFeatureOptions_RolloutType_Progressive = "PROGRESSIVE"
)

// NewCreateFeatureOptions : Instantiate CreateFeatureOptions
func (*AppConfigurationV1) NewCreateFeatureOptions(environmentID string, name string, featureID string, typeVar string, enabledValue interface{}, disabledValue interface{}) *CreateFeatureOptions {
	return &CreateFeatureOptions{
		EnvironmentID: core.StringPtr(environmentID),
		Name: core.StringPtr(name),
		FeatureID: core.StringPtr(featureID),
		Type: core.StringPtr(typeVar),
		EnabledValue: enabledValue,
		DisabledValue: disabledValue,
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *CreateFeatureOptions) SetEnvironmentID(environmentID string) *CreateFeatureOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetName : Allow user to set Name
func (_options *CreateFeatureOptions) SetName(name string) *CreateFeatureOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *CreateFeatureOptions) SetFeatureID(featureID string) *CreateFeatureOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetType : Allow user to set Type
func (_options *CreateFeatureOptions) SetType(typeVar string) *CreateFeatureOptions {
	_options.Type = core.StringPtr(typeVar)
	return _options
}

// SetEnabledValue : Allow user to set EnabledValue
func (_options *CreateFeatureOptions) SetEnabledValue(enabledValue interface{}) *CreateFeatureOptions {
	_options.EnabledValue = enabledValue
	return _options
}

// SetDisabledValue : Allow user to set DisabledValue
func (_options *CreateFeatureOptions) SetDisabledValue(disabledValue interface{}) *CreateFeatureOptions {
	_options.DisabledValue = disabledValue
	return _options
}

// SetDescription : Allow user to set Description
func (_options *CreateFeatureOptions) SetDescription(description string) *CreateFeatureOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetFormat : Allow user to set Format
func (_options *CreateFeatureOptions) SetFormat(format string) *CreateFeatureOptions {
	_options.Format = core.StringPtr(format)
	return _options
}

// SetEnabled : Allow user to set Enabled
func (_options *CreateFeatureOptions) SetEnabled(enabled bool) *CreateFeatureOptions {
	_options.Enabled = core.BoolPtr(enabled)
	return _options
}

// SetRolloutPercentage : Allow user to set RolloutPercentage
func (_options *CreateFeatureOptions) SetRolloutPercentage(rolloutPercentage int64) *CreateFeatureOptions {
	_options.RolloutPercentage = core.Int64Ptr(rolloutPercentage)
	return _options
}

// SetRolloutType : Allow user to set RolloutType
func (_options *CreateFeatureOptions) SetRolloutType(rolloutType string) *CreateFeatureOptions {
	_options.RolloutType = core.StringPtr(rolloutType)
	return _options
}

// SetRolloutConfiguration : Allow user to set RolloutConfiguration
func (_options *CreateFeatureOptions) SetRolloutConfiguration(rolloutConfiguration *RolloutConfiguration) *CreateFeatureOptions {
	_options.RolloutConfiguration = rolloutConfiguration
	return _options
}

// SetTags : Allow user to set Tags
func (_options *CreateFeatureOptions) SetTags(tags string) *CreateFeatureOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetSegmentRules : Allow user to set SegmentRules
// Deprecated: this method is deprecated and may be removed in a future release.
func (_options *CreateFeatureOptions) SetSegmentRules(segmentRules []FeatureSegmentRule) *CreateFeatureOptions {
	_options.SegmentRules = segmentRules
	return _options
}

// SetCollections : Allow user to set Collections
func (_options *CreateFeatureOptions) SetCollections(collections []CollectionRef) *CreateFeatureOptions {
	_options.Collections = collections
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateFeatureOptions) SetHeaders(param map[string]string) *CreateFeatureOptions {
	options.Headers = param
	return options
}

// CreateFeatureRuleOptions : The CreateFeatureRule options.
type CreateFeatureRuleOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// The list of targeted segments.
	Rules []TargetSegments `json:"rules" validate:"required"`

	// Value to be used for evaluation for this rule. The value can be Boolean, SecretRef, String - TEXT , String - JSON ,
	// String - YAML or a Numeric value as per the `type` and `format` attributes.
	Value interface{} `json:"value" validate:"required"`

	// Rule id is an identifier used for identifying the rule.
	RuleID *string `json:"rule_id" validate:"required"`

	// Name assigned to a particular rule.
	RuleName *string `json:"rule_name,omitempty"`

	// Rollout percentage associated with feature flag. Supported only for Lite and Enterprise plans.
	RolloutPercentage *int64 `json:"rollout_percentage,omitempty"`

	// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
	// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
	RolloutType *string `json:"rollout_type,omitempty"`

	// Configuration that controls the rollout behaviour for a Progressive or Guarded rollout type.
	RolloutConfiguration *RolloutConfiguration `json:"rollout_configuration,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the CreateFeatureRuleOptions.RolloutType property.
// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
const (
	CreateFeatureRuleOptions_RolloutType_Guarded = "GUARDED"
	CreateFeatureRuleOptions_RolloutType_Manual = "MANUAL"
	CreateFeatureRuleOptions_RolloutType_Progressive = "PROGRESSIVE"
)

// NewCreateFeatureRuleOptions : Instantiate CreateFeatureRuleOptions
func (*AppConfigurationV1) NewCreateFeatureRuleOptions(environmentID string, featureID string, rules []TargetSegments, value interface{}, ruleID string) *CreateFeatureRuleOptions {
	return &CreateFeatureRuleOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
		Rules: rules,
		Value: value,
		RuleID: core.StringPtr(ruleID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *CreateFeatureRuleOptions) SetEnvironmentID(environmentID string) *CreateFeatureRuleOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *CreateFeatureRuleOptions) SetFeatureID(featureID string) *CreateFeatureRuleOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetRules : Allow user to set Rules
func (_options *CreateFeatureRuleOptions) SetRules(rules []TargetSegments) *CreateFeatureRuleOptions {
	_options.Rules = rules
	return _options
}

// SetValue : Allow user to set Value
func (_options *CreateFeatureRuleOptions) SetValue(value interface{}) *CreateFeatureRuleOptions {
	_options.Value = value
	return _options
}

// SetRuleID : Allow user to set RuleID
func (_options *CreateFeatureRuleOptions) SetRuleID(ruleID string) *CreateFeatureRuleOptions {
	_options.RuleID = core.StringPtr(ruleID)
	return _options
}

// SetRuleName : Allow user to set RuleName
func (_options *CreateFeatureRuleOptions) SetRuleName(ruleName string) *CreateFeatureRuleOptions {
	_options.RuleName = core.StringPtr(ruleName)
	return _options
}

// SetRolloutPercentage : Allow user to set RolloutPercentage
func (_options *CreateFeatureRuleOptions) SetRolloutPercentage(rolloutPercentage int64) *CreateFeatureRuleOptions {
	_options.RolloutPercentage = core.Int64Ptr(rolloutPercentage)
	return _options
}

// SetRolloutType : Allow user to set RolloutType
func (_options *CreateFeatureRuleOptions) SetRolloutType(rolloutType string) *CreateFeatureRuleOptions {
	_options.RolloutType = core.StringPtr(rolloutType)
	return _options
}

// SetRolloutConfiguration : Allow user to set RolloutConfiguration
func (_options *CreateFeatureRuleOptions) SetRolloutConfiguration(rolloutConfiguration *RolloutConfiguration) *CreateFeatureRuleOptions {
	_options.RolloutConfiguration = rolloutConfiguration
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateFeatureRuleOptions) SetHeaders(param map[string]string) *CreateFeatureRuleOptions {
	options.Headers = param
	return options
}

// CreateGitConfigResponse : Details of the created Git config.
type CreateGitConfigResponse struct {
	// Git config name.
	GitConfigName *string `json:"git_config_name" validate:"required"`

	// Git config Id.
	GitConfigID *string `json:"git_config_id" validate:"required"`

	// Collection Id.
	CollectionID *string `json:"collection_id" validate:"required"`

	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required"`

	// Git url which will be used to connect to the github account.
	GitURL *string `json:"git_url" validate:"required"`

	// Branch name to which you need to write or update the configuration.
	GitBranch *string `json:"git_branch" validate:"required"`

	// Git file path, this is a path where your configuration file will be written.
	GitFilePath *string `json:"git_file_path" validate:"required"`

	// Creation time of the git config.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Last modified time of the git config data.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// Git config URL.
	Href *string `json:"href,omitempty"`
}

// UnmarshalCreateGitConfigResponse unmarshals an instance of CreateGitConfigResponse from the specified map of raw messages.
func UnmarshalCreateGitConfigResponse(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(CreateGitConfigResponse)
	err = core.UnmarshalPrimitive(m, "git_config_name", &obj.GitConfigName)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_config_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "git_config_id", &obj.GitConfigID)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_config_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "collection_id", &obj.CollectionID)
	if err != nil {
		err = core.SDKErrorf(err, "", "collection_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "environment_id", &obj.EnvironmentID)
	if err != nil {
		err = core.SDKErrorf(err, "", "environment_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "git_url", &obj.GitURL)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_url-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "git_branch", &obj.GitBranch)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_branch-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "git_file_path", &obj.GitFilePath)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_file_path-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// CreateGitconfigOptions : The CreateGitconfig options.
type CreateGitconfigOptions struct {
	// Git config name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	GitConfigName *string `json:"git_config_name" validate:"required"`

	// Git config id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	GitConfigID *string `json:"git_config_id" validate:"required"`

	// Collection Id.
	CollectionID *string `json:"collection_id" validate:"required"`

	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required"`

	// Git url which will be used to connect to the github account. The url must be formed in this format,
	// https://api.github.com/repos/{owner}/{repo_name} for the personal git account. If you are using the organization
	// account then url must be in this format https://github.{organization_name}.com/api/v3/repos/{owner}/{repo_name} .
	// Note do not provide /(slash) in the beginning or at the end of the url.
	GitURL *string `json:"git_url" validate:"required"`

	// Branch name to which you need to write or update the configuration. Just provide the branch name, do not provide any
	// /(slashes) in the beginning or at the end of the branch name. Note make sure branch exists in your repository.
	GitBranch *string `json:"git_branch" validate:"required"`

	// Git file path, this is a path where your configuration file will be written. The path must contain the file name
	// with `json` extension. We only create or update `json` extension file. Note do not provide any /(slashes) in the
	// beginning or at the end of the file path.
	GitFilePath *string `json:"git_file_path" validate:"required"`

	// Git token, this needs to be provided with enough permission to write and update the file.
	GitToken *string `json:"git_token" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewCreateGitconfigOptions : Instantiate CreateGitconfigOptions
func (*AppConfigurationV1) NewCreateGitconfigOptions(gitConfigName string, gitConfigID string, collectionID string, environmentID string, gitURL string, gitBranch string, gitFilePath string, gitToken string) *CreateGitconfigOptions {
	return &CreateGitconfigOptions{
		GitConfigName: core.StringPtr(gitConfigName),
		GitConfigID: core.StringPtr(gitConfigID),
		CollectionID: core.StringPtr(collectionID),
		EnvironmentID: core.StringPtr(environmentID),
		GitURL: core.StringPtr(gitURL),
		GitBranch: core.StringPtr(gitBranch),
		GitFilePath: core.StringPtr(gitFilePath),
		GitToken: core.StringPtr(gitToken),
	}
}

// SetGitConfigName : Allow user to set GitConfigName
func (_options *CreateGitconfigOptions) SetGitConfigName(gitConfigName string) *CreateGitconfigOptions {
	_options.GitConfigName = core.StringPtr(gitConfigName)
	return _options
}

// SetGitConfigID : Allow user to set GitConfigID
func (_options *CreateGitconfigOptions) SetGitConfigID(gitConfigID string) *CreateGitconfigOptions {
	_options.GitConfigID = core.StringPtr(gitConfigID)
	return _options
}

// SetCollectionID : Allow user to set CollectionID
func (_options *CreateGitconfigOptions) SetCollectionID(collectionID string) *CreateGitconfigOptions {
	_options.CollectionID = core.StringPtr(collectionID)
	return _options
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *CreateGitconfigOptions) SetEnvironmentID(environmentID string) *CreateGitconfigOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetGitURL : Allow user to set GitURL
func (_options *CreateGitconfigOptions) SetGitURL(gitURL string) *CreateGitconfigOptions {
	_options.GitURL = core.StringPtr(gitURL)
	return _options
}

// SetGitBranch : Allow user to set GitBranch
func (_options *CreateGitconfigOptions) SetGitBranch(gitBranch string) *CreateGitconfigOptions {
	_options.GitBranch = core.StringPtr(gitBranch)
	return _options
}

// SetGitFilePath : Allow user to set GitFilePath
func (_options *CreateGitconfigOptions) SetGitFilePath(gitFilePath string) *CreateGitconfigOptions {
	_options.GitFilePath = core.StringPtr(gitFilePath)
	return _options
}

// SetGitToken : Allow user to set GitToken
func (_options *CreateGitconfigOptions) SetGitToken(gitToken string) *CreateGitconfigOptions {
	_options.GitToken = core.StringPtr(gitToken)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateGitconfigOptions) SetHeaders(param map[string]string) *CreateGitconfigOptions {
	options.Headers = param
	return options
}

// CreateIntegrationMetadata : CreateIntegrationMetadata struct
// Models which "extend" this model:
// - CreateIntegrationMetadataCreateEnIntegrationMetadata
// - CreateIntegrationMetadataCreateKmsIntegrationMetadata
type CreateIntegrationMetadata struct {
	// The CRN of the Event Notifications service instance.
	EventNotificationsInstanceCrn *string `json:"event_notifications_instance_crn,omitempty"`

	// The URL endpoint of the Event Notifications service instance.
	EventNotificationsEndpoint *string `json:"event_notifications_endpoint,omitempty"`

	// Source name. This name will be shown in your Event Notification instance sources page.
	EventNotificationsSourceName *string `json:"event_notifications_source_name,omitempty"`

	// Source description. This description will be shown in your Event Notification instance sources page under above
	// source name.
	EventNotificationsSourceDescription *string `json:"event_notifications_source_description,omitempty"`

	// The CRN of the Key Protect service instance.
	KmsInstanceCrn *string `json:"kms_instance_crn,omitempty"`

	// The URL endpoint of Key Protect instance. Deprecated - this field is ignored. The endpoint is automatically
	// discovered from the kms_instance_crn.
	// Deprecated: this field is deprecated and may be removed in a future release.
	KmsEndpoint *string `json:"kms_endpoint,omitempty"`

	// The rootkey id of Key Protect instance.
	RootKeyID *string `json:"root_key_id,omitempty"`
}
func (*CreateIntegrationMetadata) isaCreateIntegrationMetadata() bool {
	return true
}

type CreateIntegrationMetadataIntf interface {
	isaCreateIntegrationMetadata() bool
}

// UnmarshalCreateIntegrationMetadata unmarshals an instance of CreateIntegrationMetadata from the specified map of raw messages.
func UnmarshalCreateIntegrationMetadata(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(CreateIntegrationMetadata)
	err = core.UnmarshalPrimitive(m, "event_notifications_instance_crn", &obj.EventNotificationsInstanceCrn)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_instance_crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_notifications_endpoint", &obj.EventNotificationsEndpoint)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_endpoint-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_notifications_source_name", &obj.EventNotificationsSourceName)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_source_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_notifications_source_description", &obj.EventNotificationsSourceDescription)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_source_description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "kms_instance_crn", &obj.KmsInstanceCrn)
	if err != nil {
		err = core.SDKErrorf(err, "", "kms_instance_crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "kms_endpoint", &obj.KmsEndpoint)
	if err != nil {
		err = core.SDKErrorf(err, "", "kms_endpoint-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "root_key_id", &obj.RootKeyID)
	if err != nil {
		err = core.SDKErrorf(err, "", "root_key_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// CreateIntegrationOptions : The CreateIntegration options.
type CreateIntegrationOptions struct {
	// Integration id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	IntegrationID *string `json:"integration_id" validate:"required"`

	// Integration type.
	IntegrationType *string `json:"integration_type" validate:"required"`

	Metadata CreateIntegrationMetadataIntf `json:"metadata" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the CreateIntegrationOptions.IntegrationType property.
// Integration type.
const (
	CreateIntegrationOptions_IntegrationType_EventNotifications = "EVENT_NOTIFICATIONS"
	CreateIntegrationOptions_IntegrationType_Kms = "KMS"
)

// NewCreateIntegrationOptions : Instantiate CreateIntegrationOptions
func (*AppConfigurationV1) NewCreateIntegrationOptions(integrationID string, integrationType string, metadata CreateIntegrationMetadataIntf) *CreateIntegrationOptions {
	return &CreateIntegrationOptions{
		IntegrationID: core.StringPtr(integrationID),
		IntegrationType: core.StringPtr(integrationType),
		Metadata: metadata,
	}
}

// SetIntegrationID : Allow user to set IntegrationID
func (_options *CreateIntegrationOptions) SetIntegrationID(integrationID string) *CreateIntegrationOptions {
	_options.IntegrationID = core.StringPtr(integrationID)
	return _options
}

// SetIntegrationType : Allow user to set IntegrationType
func (_options *CreateIntegrationOptions) SetIntegrationType(integrationType string) *CreateIntegrationOptions {
	_options.IntegrationType = core.StringPtr(integrationType)
	return _options
}

// SetMetadata : Allow user to set Metadata
func (_options *CreateIntegrationOptions) SetMetadata(metadata CreateIntegrationMetadataIntf) *CreateIntegrationOptions {
	_options.Metadata = metadata
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateIntegrationOptions) SetHeaders(param map[string]string) *CreateIntegrationOptions {
	options.Headers = param
	return options
}

// CreateMetricOptions : The CreateMetric options.
type CreateMetricOptions struct {
	// Metric ID. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	MetricID *string `json:"metric_id" validate:"required"`

	// Metric name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	MetricName *string `json:"metric_name" validate:"required"`

	// The type of metric.
	MetricType *string `json:"metric_type" validate:"required"`

	// The type of event.
	EventType *string `json:"event_type" validate:"required"`

	// The event key used to record metric data.
	EventKey *string `json:"event_key" validate:"required"`

	// Whether a higher or lower metric value indicates improvement.
	Direction *string `json:"direction" validate:"required"`

	// Metric description.
	Description *string `json:"description,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the CreateMetricOptions.MetricType property.
// The type of metric.
const (
	CreateMetricOptions_MetricType_Binary = "BINARY"
	CreateMetricOptions_MetricType_Count = "COUNT"
	CreateMetricOptions_MetricType_Numeric = "NUMERIC"
)

// Constants associated with the CreateMetricOptions.EventType property.
// The type of event.
const (
	CreateMetricOptions_EventType_Click = "CLICK"
	CreateMetricOptions_EventType_Custom = "CUSTOM"
	CreateMetricOptions_EventType_PageView = "PAGE_VIEW"
)

// Constants associated with the CreateMetricOptions.Direction property.
// Whether a higher or lower metric value indicates improvement.
const (
	CreateMetricOptions_Direction_Higher = "HIGHER"
	CreateMetricOptions_Direction_Lower = "LOWER"
)

// NewCreateMetricOptions : Instantiate CreateMetricOptions
func (*AppConfigurationV1) NewCreateMetricOptions(metricID string, metricName string, metricType string, eventType string, eventKey string, direction string) *CreateMetricOptions {
	return &CreateMetricOptions{
		MetricID: core.StringPtr(metricID),
		MetricName: core.StringPtr(metricName),
		MetricType: core.StringPtr(metricType),
		EventType: core.StringPtr(eventType),
		EventKey: core.StringPtr(eventKey),
		Direction: core.StringPtr(direction),
	}
}

// SetMetricID : Allow user to set MetricID
func (_options *CreateMetricOptions) SetMetricID(metricID string) *CreateMetricOptions {
	_options.MetricID = core.StringPtr(metricID)
	return _options
}

// SetMetricName : Allow user to set MetricName
func (_options *CreateMetricOptions) SetMetricName(metricName string) *CreateMetricOptions {
	_options.MetricName = core.StringPtr(metricName)
	return _options
}

// SetMetricType : Allow user to set MetricType
func (_options *CreateMetricOptions) SetMetricType(metricType string) *CreateMetricOptions {
	_options.MetricType = core.StringPtr(metricType)
	return _options
}

// SetEventType : Allow user to set EventType
func (_options *CreateMetricOptions) SetEventType(eventType string) *CreateMetricOptions {
	_options.EventType = core.StringPtr(eventType)
	return _options
}

// SetEventKey : Allow user to set EventKey
func (_options *CreateMetricOptions) SetEventKey(eventKey string) *CreateMetricOptions {
	_options.EventKey = core.StringPtr(eventKey)
	return _options
}

// SetDirection : Allow user to set Direction
func (_options *CreateMetricOptions) SetDirection(direction string) *CreateMetricOptions {
	_options.Direction = core.StringPtr(direction)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *CreateMetricOptions) SetDescription(description string) *CreateMetricOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateMetricOptions) SetHeaders(param map[string]string) *CreateMetricOptions {
	options.Headers = param
	return options
}

// CreatePropertyOptions : The CreateProperty options.
type CreatePropertyOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Property name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Property id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	PropertyID *string `json:"property_id" validate:"required"`

	// Type of the property (BOOLEAN, STRING, NUMERIC, SECRETREF). If `type` is `STRING`, then `format` attribute is
	// required.
	Type *string `json:"type" validate:"required"`

	// Value of the Property. The value can be Boolean, Numeric, SecretRef, String - TEXT, String - JSON, String - YAML as
	// per the `type` and `format` attributes.
	Value interface{} `json:"value" validate:"required"`

	// Property description.
	Description *string `json:"description,omitempty"`

	// Format of the property (TEXT, JSON, YAML) and it is a required attribute when `type` is `STRING`. It is not required
	// for `BOOLEAN`, `NUMERIC` or `SECRETREF` types. This attribute is populated in the response body of `POST, PUT and
	// GET` calls if the type `STRING` is used and not populated for `BOOLEAN`, `NUMERIC` and `SECRETREF` types.
	Format *string `json:"format,omitempty"`

	// Tags associated with the property, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Specify the targeting rules that is used to set different property values for different segments.
	SegmentRules []SegmentRule `json:"segment_rules,omitempty"`

	// List of collection id representing the collections that are associated with the specified property.
	Collections []CollectionRef `json:"collections,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the CreatePropertyOptions.Type property.
// Type of the property (BOOLEAN, STRING, NUMERIC, SECRETREF). If `type` is `STRING`, then `format` attribute is
// required.
const (
	CreatePropertyOptions_Type_Boolean = "BOOLEAN"
	CreatePropertyOptions_Type_Numeric = "NUMERIC"
	CreatePropertyOptions_Type_Secretref = "SECRETREF"
	CreatePropertyOptions_Type_String = "STRING"
)

// Constants associated with the CreatePropertyOptions.Format property.
// Format of the property (TEXT, JSON, YAML) and it is a required attribute when `type` is `STRING`. It is not required
// for `BOOLEAN`, `NUMERIC` or `SECRETREF` types. This attribute is populated in the response body of `POST, PUT and
// GET` calls if the type `STRING` is used and not populated for `BOOLEAN`, `NUMERIC` and `SECRETREF` types.
const (
	CreatePropertyOptions_Format_JSON = "JSON"
	CreatePropertyOptions_Format_Text = "TEXT"
	CreatePropertyOptions_Format_Yaml = "YAML"
)

// NewCreatePropertyOptions : Instantiate CreatePropertyOptions
func (*AppConfigurationV1) NewCreatePropertyOptions(environmentID string, name string, propertyID string, typeVar string, value interface{}) *CreatePropertyOptions {
	return &CreatePropertyOptions{
		EnvironmentID: core.StringPtr(environmentID),
		Name: core.StringPtr(name),
		PropertyID: core.StringPtr(propertyID),
		Type: core.StringPtr(typeVar),
		Value: value,
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *CreatePropertyOptions) SetEnvironmentID(environmentID string) *CreatePropertyOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetName : Allow user to set Name
func (_options *CreatePropertyOptions) SetName(name string) *CreatePropertyOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetPropertyID : Allow user to set PropertyID
func (_options *CreatePropertyOptions) SetPropertyID(propertyID string) *CreatePropertyOptions {
	_options.PropertyID = core.StringPtr(propertyID)
	return _options
}

// SetType : Allow user to set Type
func (_options *CreatePropertyOptions) SetType(typeVar string) *CreatePropertyOptions {
	_options.Type = core.StringPtr(typeVar)
	return _options
}

// SetValue : Allow user to set Value
func (_options *CreatePropertyOptions) SetValue(value interface{}) *CreatePropertyOptions {
	_options.Value = value
	return _options
}

// SetDescription : Allow user to set Description
func (_options *CreatePropertyOptions) SetDescription(description string) *CreatePropertyOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetFormat : Allow user to set Format
func (_options *CreatePropertyOptions) SetFormat(format string) *CreatePropertyOptions {
	_options.Format = core.StringPtr(format)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *CreatePropertyOptions) SetTags(tags string) *CreatePropertyOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetSegmentRules : Allow user to set SegmentRules
func (_options *CreatePropertyOptions) SetSegmentRules(segmentRules []SegmentRule) *CreatePropertyOptions {
	_options.SegmentRules = segmentRules
	return _options
}

// SetCollections : Allow user to set Collections
func (_options *CreatePropertyOptions) SetCollections(collections []CollectionRef) *CreatePropertyOptions {
	_options.Collections = collections
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreatePropertyOptions) SetHeaders(param map[string]string) *CreatePropertyOptions {
	options.Headers = param
	return options
}

// CreateSegmentOptions : The CreateSegment options.
type CreateSegmentOptions struct {
	// Segment name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Segment id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	SegmentID *string `json:"segment_id" validate:"required"`

	// List of rules that determine if the entity belongs to the segment during feature / property evaluation. An entity is
	// identified by an unique identifier and the attributes that it defines. Any feature flag and property value
	// evaluation is performed in the context of an entity when it is targeted to segments.
	Rules []Rule `json:"rules" validate:"required"`

	// Segment description.
	Description *string `json:"description,omitempty"`

	// Tags associated with the segments, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewCreateSegmentOptions : Instantiate CreateSegmentOptions
func (*AppConfigurationV1) NewCreateSegmentOptions(name string, segmentID string, rules []Rule) *CreateSegmentOptions {
	return &CreateSegmentOptions{
		Name: core.StringPtr(name),
		SegmentID: core.StringPtr(segmentID),
		Rules: rules,
	}
}

// SetName : Allow user to set Name
func (_options *CreateSegmentOptions) SetName(name string) *CreateSegmentOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetSegmentID : Allow user to set SegmentID
func (_options *CreateSegmentOptions) SetSegmentID(segmentID string) *CreateSegmentOptions {
	_options.SegmentID = core.StringPtr(segmentID)
	return _options
}

// SetRules : Allow user to set Rules
func (_options *CreateSegmentOptions) SetRules(rules []Rule) *CreateSegmentOptions {
	_options.Rules = rules
	return _options
}

// SetDescription : Allow user to set Description
func (_options *CreateSegmentOptions) SetDescription(description string) *CreateSegmentOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *CreateSegmentOptions) SetTags(tags string) *CreateSegmentOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateSegmentOptions) SetHeaders(param map[string]string) *CreateSegmentOptions {
	options.Headers = param
	return options
}

// CreateWorkflowConfigsOptions : The CreateWorkflowConfigs options.
type CreateWorkflowConfigsOptions struct {
	// Name of the workflow configuration.
	Name *string `json:"name" validate:"required"`

	// Unique identifier for the workflow configuration.
	WorkflowID *string `json:"workflow_id" validate:"required"`

	// Whether the workflow is enabled.
	Enabled *bool `json:"enabled" validate:"required"`

	// Provider configuration for a workflow.
	Provider *WorkflowProvider `json:"provider" validate:"required"`

	// Scope configuration for the workflow. At least one of collections, segments, or environments must be specified.
	Scope *WorkflowScope `json:"scope" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewCreateWorkflowConfigsOptions : Instantiate CreateWorkflowConfigsOptions
func (*AppConfigurationV1) NewCreateWorkflowConfigsOptions(name string, workflowID string, enabled bool, provider *WorkflowProvider, scope *WorkflowScope) *CreateWorkflowConfigsOptions {
	return &CreateWorkflowConfigsOptions{
		Name: core.StringPtr(name),
		WorkflowID: core.StringPtr(workflowID),
		Enabled: core.BoolPtr(enabled),
		Provider: provider,
		Scope: scope,
	}
}

// SetName : Allow user to set Name
func (_options *CreateWorkflowConfigsOptions) SetName(name string) *CreateWorkflowConfigsOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetWorkflowID : Allow user to set WorkflowID
func (_options *CreateWorkflowConfigsOptions) SetWorkflowID(workflowID string) *CreateWorkflowConfigsOptions {
	_options.WorkflowID = core.StringPtr(workflowID)
	return _options
}

// SetEnabled : Allow user to set Enabled
func (_options *CreateWorkflowConfigsOptions) SetEnabled(enabled bool) *CreateWorkflowConfigsOptions {
	_options.Enabled = core.BoolPtr(enabled)
	return _options
}

// SetProvider : Allow user to set Provider
func (_options *CreateWorkflowConfigsOptions) SetProvider(provider *WorkflowProvider) *CreateWorkflowConfigsOptions {
	_options.Provider = provider
	return _options
}

// SetScope : Allow user to set Scope
func (_options *CreateWorkflowConfigsOptions) SetScope(scope *WorkflowScope) *CreateWorkflowConfigsOptions {
	_options.Scope = scope
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateWorkflowConfigsOptions) SetHeaders(param map[string]string) *CreateWorkflowConfigsOptions {
	options.Headers = param
	return options
}

// DeleteCollectionOptions : The DeleteCollection options.
type DeleteCollectionOptions struct {
	// Collection Id of the collection.
	CollectionID *string `json:"collection_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteCollectionOptions : Instantiate DeleteCollectionOptions
func (*AppConfigurationV1) NewDeleteCollectionOptions(collectionID string) *DeleteCollectionOptions {
	return &DeleteCollectionOptions{
		CollectionID: core.StringPtr(collectionID),
	}
}

// SetCollectionID : Allow user to set CollectionID
func (_options *DeleteCollectionOptions) SetCollectionID(collectionID string) *DeleteCollectionOptions {
	_options.CollectionID = core.StringPtr(collectionID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteCollectionOptions) SetHeaders(param map[string]string) *DeleteCollectionOptions {
	options.Headers = param
	return options
}

// DeleteEnvironmentOptions : The DeleteEnvironment options.
type DeleteEnvironmentOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteEnvironmentOptions : Instantiate DeleteEnvironmentOptions
func (*AppConfigurationV1) NewDeleteEnvironmentOptions(environmentID string) *DeleteEnvironmentOptions {
	return &DeleteEnvironmentOptions{
		EnvironmentID: core.StringPtr(environmentID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *DeleteEnvironmentOptions) SetEnvironmentID(environmentID string) *DeleteEnvironmentOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteEnvironmentOptions) SetHeaders(param map[string]string) *DeleteEnvironmentOptions {
	options.Headers = param
	return options
}

// DeleteFeatureOptions : The DeleteFeature options.
type DeleteFeatureOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteFeatureOptions : Instantiate DeleteFeatureOptions
func (*AppConfigurationV1) NewDeleteFeatureOptions(environmentID string, featureID string) *DeleteFeatureOptions {
	return &DeleteFeatureOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *DeleteFeatureOptions) SetEnvironmentID(environmentID string) *DeleteFeatureOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *DeleteFeatureOptions) SetFeatureID(featureID string) *DeleteFeatureOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteFeatureOptions) SetHeaders(param map[string]string) *DeleteFeatureOptions {
	options.Headers = param
	return options
}

// DeleteFeatureRuleOptions : The DeleteFeatureRule options.
type DeleteFeatureRuleOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// rule id.
	RuleID *string `json:"rule_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteFeatureRuleOptions : Instantiate DeleteFeatureRuleOptions
func (*AppConfigurationV1) NewDeleteFeatureRuleOptions(environmentID string, featureID string, ruleID string) *DeleteFeatureRuleOptions {
	return &DeleteFeatureRuleOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
		RuleID: core.StringPtr(ruleID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *DeleteFeatureRuleOptions) SetEnvironmentID(environmentID string) *DeleteFeatureRuleOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *DeleteFeatureRuleOptions) SetFeatureID(featureID string) *DeleteFeatureRuleOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetRuleID : Allow user to set RuleID
func (_options *DeleteFeatureRuleOptions) SetRuleID(ruleID string) *DeleteFeatureRuleOptions {
	_options.RuleID = core.StringPtr(ruleID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteFeatureRuleOptions) SetHeaders(param map[string]string) *DeleteFeatureRuleOptions {
	options.Headers = param
	return options
}

// DeleteGitconfigOptions : The DeleteGitconfig options.
type DeleteGitconfigOptions struct {
	// Git Config Id.
	GitConfigID *string `json:"git_config_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteGitconfigOptions : Instantiate DeleteGitconfigOptions
func (*AppConfigurationV1) NewDeleteGitconfigOptions(gitConfigID string) *DeleteGitconfigOptions {
	return &DeleteGitconfigOptions{
		GitConfigID: core.StringPtr(gitConfigID),
	}
}

// SetGitConfigID : Allow user to set GitConfigID
func (_options *DeleteGitconfigOptions) SetGitConfigID(gitConfigID string) *DeleteGitconfigOptions {
	_options.GitConfigID = core.StringPtr(gitConfigID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteGitconfigOptions) SetHeaders(param map[string]string) *DeleteGitconfigOptions {
	options.Headers = param
	return options
}

// DeleteIntegrationOptions : The DeleteIntegration options.
type DeleteIntegrationOptions struct {
	// Integration Id of the integration.
	IntegrationID *string `json:"integration_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteIntegrationOptions : Instantiate DeleteIntegrationOptions
func (*AppConfigurationV1) NewDeleteIntegrationOptions(integrationID string) *DeleteIntegrationOptions {
	return &DeleteIntegrationOptions{
		IntegrationID: core.StringPtr(integrationID),
	}
}

// SetIntegrationID : Allow user to set IntegrationID
func (_options *DeleteIntegrationOptions) SetIntegrationID(integrationID string) *DeleteIntegrationOptions {
	_options.IntegrationID = core.StringPtr(integrationID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteIntegrationOptions) SetHeaders(param map[string]string) *DeleteIntegrationOptions {
	options.Headers = param
	return options
}

// DeleteMetricOptions : The DeleteMetric options.
type DeleteMetricOptions struct {
	// Metric ID.
	MetricID *string `json:"metric_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteMetricOptions : Instantiate DeleteMetricOptions
func (*AppConfigurationV1) NewDeleteMetricOptions(metricID string) *DeleteMetricOptions {
	return &DeleteMetricOptions{
		MetricID: core.StringPtr(metricID),
	}
}

// SetMetricID : Allow user to set MetricID
func (_options *DeleteMetricOptions) SetMetricID(metricID string) *DeleteMetricOptions {
	_options.MetricID = core.StringPtr(metricID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteMetricOptions) SetHeaders(param map[string]string) *DeleteMetricOptions {
	options.Headers = param
	return options
}

// DeletePropertyOptions : The DeleteProperty options.
type DeletePropertyOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Property Id.
	PropertyID *string `json:"property_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeletePropertyOptions : Instantiate DeletePropertyOptions
func (*AppConfigurationV1) NewDeletePropertyOptions(environmentID string, propertyID string) *DeletePropertyOptions {
	return &DeletePropertyOptions{
		EnvironmentID: core.StringPtr(environmentID),
		PropertyID: core.StringPtr(propertyID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *DeletePropertyOptions) SetEnvironmentID(environmentID string) *DeletePropertyOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetPropertyID : Allow user to set PropertyID
func (_options *DeletePropertyOptions) SetPropertyID(propertyID string) *DeletePropertyOptions {
	_options.PropertyID = core.StringPtr(propertyID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeletePropertyOptions) SetHeaders(param map[string]string) *DeletePropertyOptions {
	options.Headers = param
	return options
}

// DeleteSegmentOptions : The DeleteSegment options.
type DeleteSegmentOptions struct {
	// Segment Id.
	SegmentID *string `json:"segment_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteSegmentOptions : Instantiate DeleteSegmentOptions
func (*AppConfigurationV1) NewDeleteSegmentOptions(segmentID string) *DeleteSegmentOptions {
	return &DeleteSegmentOptions{
		SegmentID: core.StringPtr(segmentID),
	}
}

// SetSegmentID : Allow user to set SegmentID
func (_options *DeleteSegmentOptions) SetSegmentID(segmentID string) *DeleteSegmentOptions {
	_options.SegmentID = core.StringPtr(segmentID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteSegmentOptions) SetHeaders(param map[string]string) *DeleteSegmentOptions {
	options.Headers = param
	return options
}

// DeleteWorkflowConfigsOptions : The DeleteWorkflowConfigs options.
type DeleteWorkflowConfigsOptions struct {
	// id of workflow configuration.
	WorkflowConfigID *string `json:"workflow_config_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteWorkflowConfigsOptions : Instantiate DeleteWorkflowConfigsOptions
func (*AppConfigurationV1) NewDeleteWorkflowConfigsOptions(workflowConfigID string) *DeleteWorkflowConfigsOptions {
	return &DeleteWorkflowConfigsOptions{
		WorkflowConfigID: core.StringPtr(workflowConfigID),
	}
}

// SetWorkflowConfigID : Allow user to set WorkflowConfigID
func (_options *DeleteWorkflowConfigsOptions) SetWorkflowConfigID(workflowConfigID string) *DeleteWorkflowConfigsOptions {
	_options.WorkflowConfigID = core.StringPtr(workflowConfigID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteWorkflowConfigsOptions) SetHeaders(param map[string]string) *DeleteWorkflowConfigsOptions {
	options.Headers = param
	return options
}

// Environment : Details of the environment.
type Environment struct {
	// Environment name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Environment id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	EnvironmentID *string `json:"environment_id" validate:"required"`

	// Environment description.
	Description *string `json:"description,omitempty"`

	// Tags associated with the environment, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Color code to distinguish the environment. The Hex code for the color. For example `#FF0000` for `red`.
	ColorCode *string `json:"color_code,omitempty"`

	// Creation time of the environment.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Last modified time of the environment data.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// Environment URL.
	Href *string `json:"href,omitempty"`

	// List of Features associated with the environment.
	Features []FeatureOutput `json:"features,omitempty"`

	// List of properties associated with the environment.
	Properties []PropertyOutput `json:"properties,omitempty"`

	// List of snapshots associated with the environment.
	Snapshots []SnapshotOutput `json:"snapshots,omitempty"`

	// Workflow approval information attached to a resource when it's under approval. This field is only present when
	// workflow is enabled and the resource has an active change request.
	WorkflowApproval *WorkflowApprovalInfo `json:"workflow_approval,omitempty"`
}

// NewEnvironment : Instantiate Environment (Generic Model Constructor)
func (*AppConfigurationV1) NewEnvironment(name string, environmentID string) (_model *Environment, err error) {
	_model = &Environment{
		Name: core.StringPtr(name),
		EnvironmentID: core.StringPtr(environmentID),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalEnvironment unmarshals an instance of Environment from the specified map of raw messages.
func UnmarshalEnvironment(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Environment)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "environment_id", &obj.EnvironmentID)
	if err != nil {
		err = core.SDKErrorf(err, "", "environment_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "tags", &obj.Tags)
	if err != nil {
		err = core.SDKErrorf(err, "", "tags-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "color_code", &obj.ColorCode)
	if err != nil {
		err = core.SDKErrorf(err, "", "color_code-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "features", &obj.Features, UnmarshalFeatureOutput)
	if err != nil {
		err = core.SDKErrorf(err, "", "features-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "properties", &obj.Properties, UnmarshalPropertyOutput)
	if err != nil {
		err = core.SDKErrorf(err, "", "properties-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "snapshots", &obj.Snapshots, UnmarshalSnapshotOutput)
	if err != nil {
		err = core.SDKErrorf(err, "", "snapshots-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "workflow_approval", &obj.WorkflowApproval, UnmarshalWorkflowApprovalInfo)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_approval-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// EnvironmentList : List of all environments.
type EnvironmentList struct {
	// Array of environments.
	Environments []Environment `json:"environments" validate:"required"`

	// The number of records that are retrieved in a list.
	Limit *int64 `json:"limit" validate:"required"`

	// The number of records that are skipped in a list.
	Offset *int64 `json:"offset" validate:"required"`

	// The total number of records.
	TotalCount *int64 `json:"total_count" validate:"required"`

	// URL to navigate to the first page of records.
	First *PaginatedListFirst `json:"first" validate:"required"`

	// URL to navigate to the previous list of records.
	Previous *PaginatedListPrevious `json:"previous,omitempty"`

	// URL to navigate to the next list of records.
	Next *PaginatedListNext `json:"next,omitempty"`

	// URL to navigate to the last page of records.
	Last *PaginatedListLast `json:"last" validate:"required"`
}

// UnmarshalEnvironmentList unmarshals an instance of EnvironmentList from the specified map of raw messages.
func UnmarshalEnvironmentList(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(EnvironmentList)
	err = core.UnmarshalModel(m, "environments", &obj.Environments, UnmarshalEnvironment)
	if err != nil {
		err = core.SDKErrorf(err, "", "environments-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "offset", &obj.Offset)
	if err != nil {
		err = core.SDKErrorf(err, "", "offset-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_count", &obj.TotalCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPaginatedListFirst)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "previous", &obj.Previous, UnmarshalPaginatedListPrevious)
	if err != nil {
		err = core.SDKErrorf(err, "", "previous-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPaginatedListNext)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "last", &obj.Last, UnmarshalPaginatedListLast)
	if err != nil {
		err = core.SDKErrorf(err, "", "last-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *EnvironmentList) GetNextOffset() (*int64, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	offset, err := core.GetQueryParam(resp.Next.Href, "offset")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if offset == nil {
		return nil, nil
	}
	var offsetValue int64
	offsetValue, err = strconv.ParseInt(*offset, 10, 64)
	if err != nil {
		err = core.SDKErrorf(err, "", "parse-int-query-error", common.GetComponentInfo())
		return nil, err
	}
	return core.Int64Ptr(offsetValue), nil
}

// Feature : Details of the feature.
type Feature struct {
	// Feature name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Feature id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	FeatureID *string `json:"feature_id" validate:"required"`

	// Feature description.
	Description *string `json:"description,omitempty"`

	// Type of the feature (BOOLEAN, STRING, NUMERIC). If `type` is `STRING`, then `format` attribute is required.
	Type *string `json:"type" validate:"required"`

	// Format of the feature (TEXT, JSON, YAML) and it is a required attribute when `type` is `STRING`. It is not required
	// for `BOOLEAN` and `NUMERIC` types. This property is populated in the response body of `POST, PUT and GET` calls if
	// the type `STRING` is used and not populated for `BOOLEAN` and `NUMERIC` types.
	Format *string `json:"format,omitempty"`

	// Value of the feature when it is enabled. The value can be Boolean, Numeric, String - TEXT, String - JSON, String -
	// YAML value as per the `type` and `format` attributes.
	EnabledValue interface{} `json:"enabled_value" validate:"required"`

	// Value of the feature when it is disabled. The value can be Boolean, Numeric, String - TEXT, String - JSON, String -
	// YAML value as per the `type` and `format` attributes.
	DisabledValue interface{} `json:"disabled_value" validate:"required"`

	// The state of the feature flag.
	Enabled *bool `json:"enabled,omitempty"`

	// Rollout percentage associated with feature flag. Supported only for Lite and Enterprise plans.
	RolloutPercentage *int64 `json:"rollout_percentage,omitempty"`

	// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
	// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
	RolloutType *string `json:"rollout_type,omitempty"`

	// Configuration that controls the rollout behaviour for a Progressive or Guarded rollout type.
	RolloutConfiguration *RolloutConfiguration `json:"rollout_configuration,omitempty"`

	// Tags associated with the feature, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Specify the targeting rules that is used to set different feature flag values for different segments.
	SegmentRules []FeatureSegmentRule `json:"segment_rules,omitempty"`

	// Denotes if the targeting rules are specified for the feature flag.
	SegmentExists *bool `json:"segment_exists,omitempty"`

	// The number of targeting rules (segment_rules) configured for the feature flag.
	SegmentCount *int64 `json:"segment_count,omitempty"`

	// Identifies which rule of the feature flag is currently under a Progressive rollout. Only one rule among set-of-rules
	// can be under rollout at a time.
	RolloutRule *RolloutRule `json:"rollout_rule,omitempty"`

	// List of collection id representing the collections that are associated with the specified feature flag.
	Collections []CollectionRef `json:"collections,omitempty"`

	// Creation time of the feature flag.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Last modified time of the feature flag data.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// The last occurrence of the feature flag value evaluation.
	EvaluationTime *strfmt.DateTime `json:"evaluation_time,omitempty"`

	// Feature flag URL.
	Href *string `json:"href,omitempty"`

	// Workflow approval information attached to a resource when it's under approval. This field is only present when
	// workflow is enabled and the resource has an active change request.
	WorkflowApproval *WorkflowApprovalInfo `json:"workflow_approval,omitempty"`
}

// Constants associated with the Feature.Type property.
// Type of the feature (BOOLEAN, STRING, NUMERIC). If `type` is `STRING`, then `format` attribute is required.
const (
	Feature_Type_Boolean = "BOOLEAN"
	Feature_Type_Numeric = "NUMERIC"
	Feature_Type_String = "STRING"
)

// Constants associated with the Feature.Format property.
// Format of the feature (TEXT, JSON, YAML) and it is a required attribute when `type` is `STRING`. It is not required
// for `BOOLEAN` and `NUMERIC` types. This property is populated in the response body of `POST, PUT and GET` calls if
// the type `STRING` is used and not populated for `BOOLEAN` and `NUMERIC` types.
const (
	Feature_Format_JSON = "JSON"
	Feature_Format_Text = "TEXT"
	Feature_Format_Yaml = "YAML"
)

// Constants associated with the Feature.RolloutType property.
// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
const (
	Feature_RolloutType_Guarded = "GUARDED"
	Feature_RolloutType_Manual = "MANUAL"
	Feature_RolloutType_Progressive = "PROGRESSIVE"
)

// UnmarshalFeature unmarshals an instance of Feature from the specified map of raw messages.
func UnmarshalFeature(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Feature)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "feature_id", &obj.FeatureID)
	if err != nil {
		err = core.SDKErrorf(err, "", "feature_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "type", &obj.Type)
	if err != nil {
		err = core.SDKErrorf(err, "", "type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "format", &obj.Format)
	if err != nil {
		err = core.SDKErrorf(err, "", "format-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "enabled_value", &obj.EnabledValue)
	if err != nil {
		err = core.SDKErrorf(err, "", "enabled_value-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "disabled_value", &obj.DisabledValue)
	if err != nil {
		err = core.SDKErrorf(err, "", "disabled_value-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "enabled", &obj.Enabled)
	if err != nil {
		err = core.SDKErrorf(err, "", "enabled-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rollout_percentage", &obj.RolloutPercentage)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_percentage-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rollout_type", &obj.RolloutType)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "rollout_configuration", &obj.RolloutConfiguration, UnmarshalRolloutConfiguration)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_configuration-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "tags", &obj.Tags)
	if err != nil {
		err = core.SDKErrorf(err, "", "tags-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "segment_rules", &obj.SegmentRules, UnmarshalFeatureSegmentRule)
	if err != nil {
		err = core.SDKErrorf(err, "", "segment_rules-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "segment_exists", &obj.SegmentExists)
	if err != nil {
		err = core.SDKErrorf(err, "", "segment_exists-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "segment_count", &obj.SegmentCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "segment_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "rollout_rule", &obj.RolloutRule, UnmarshalRolloutRule)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_rule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "collections", &obj.Collections, UnmarshalCollectionRef)
	if err != nil {
		err = core.SDKErrorf(err, "", "collections-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "evaluation_time", &obj.EvaluationTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "evaluation_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "workflow_approval", &obj.WorkflowApproval, UnmarshalWorkflowApprovalInfo)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_approval-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// FeatureOutput : Feature object.
type FeatureOutput struct {
	// Feature id.
	FeatureID *string `json:"feature_id" validate:"required"`

	// Feature name.
	Name *string `json:"name" validate:"required"`
}

// NewFeatureOutput : Instantiate FeatureOutput (Generic Model Constructor)
func (*AppConfigurationV1) NewFeatureOutput(featureID string, name string) (_model *FeatureOutput, err error) {
	_model = &FeatureOutput{
		FeatureID: core.StringPtr(featureID),
		Name: core.StringPtr(name),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalFeatureOutput unmarshals an instance of FeatureOutput from the specified map of raw messages.
func UnmarshalFeatureOutput(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(FeatureOutput)
	err = core.UnmarshalPrimitive(m, "feature_id", &obj.FeatureID)
	if err != nil {
		err = core.SDKErrorf(err, "", "feature_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// FeatureSegmentRule : FeatureSegmentRule struct
type FeatureSegmentRule struct {
	// The list of targeted segments.
	Rules []TargetSegments `json:"rules" validate:"required"`

	// Value to be used for evaluation for this rule. The value can be Boolean, SecretRef, String - TEXT , String - JSON ,
	// String - YAML or a Numeric value as per the `type` and `format` attributes.
	Value interface{} `json:"value" validate:"required"`

	// Order of the rule, used during evaluation. The evaluation is performed in the order defined and the value associated
	// with the first matching rule is used for evaluation.
	Order *int64 `json:"order" validate:"required"`

	// Rollout percentage associated with feature flag. Supported only for Lite and Enterprise plans.
	RolloutPercentage *int64 `json:"rollout_percentage,omitempty"`

	// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
	// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
	RolloutType *string `json:"rollout_type,omitempty"`

	// Configuration that controls the rollout behaviour for a Progressive or Guarded rollout type.
	RolloutConfiguration *RolloutConfiguration `json:"rollout_configuration,omitempty"`

	// Rule id is an identifier used for identifying the rule.
	RuleID *string `json:"rule_id,omitempty"`

	// Name assigned to a particular rule.
	RuleName *string `json:"rule_name,omitempty"`
}

// Constants associated with the FeatureSegmentRule.RolloutType property.
// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
const (
	FeatureSegmentRule_RolloutType_Guarded = "GUARDED"
	FeatureSegmentRule_RolloutType_Manual = "MANUAL"
	FeatureSegmentRule_RolloutType_Progressive = "PROGRESSIVE"
)

// NewFeatureSegmentRule : Instantiate FeatureSegmentRule (Generic Model Constructor)
func (*AppConfigurationV1) NewFeatureSegmentRule(rules []TargetSegments, value interface{}, order int64) (_model *FeatureSegmentRule, err error) {
	_model = &FeatureSegmentRule{
		Rules: rules,
		Value: value,
		Order: core.Int64Ptr(order),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalFeatureSegmentRule unmarshals an instance of FeatureSegmentRule from the specified map of raw messages.
func UnmarshalFeatureSegmentRule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(FeatureSegmentRule)
	err = core.UnmarshalModel(m, "rules", &obj.Rules, UnmarshalTargetSegments)
	if err != nil {
		err = core.SDKErrorf(err, "", "rules-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "value", &obj.Value)
	if err != nil {
		err = core.SDKErrorf(err, "", "value-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "order", &obj.Order)
	if err != nil {
		err = core.SDKErrorf(err, "", "order-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rollout_percentage", &obj.RolloutPercentage)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_percentage-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rollout_type", &obj.RolloutType)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "rollout_configuration", &obj.RolloutConfiguration, UnmarshalRolloutConfiguration)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_configuration-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rule_id", &obj.RuleID)
	if err != nil {
		err = core.SDKErrorf(err, "", "rule_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rule_name", &obj.RuleName)
	if err != nil {
		err = core.SDKErrorf(err, "", "rule_name-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// FeatureSegmentRuleListWithRuleID : FeatureSegmentRuleListWithRuleID struct
type FeatureSegmentRuleListWithRuleID struct {
	// Array of Segment Rules.
	SegmentRules []FeatureSegmentRuleWithRuleID `json:"segment_rules" validate:"required"`

	// The number of records that are retrieved in a list.
	Limit *int64 `json:"limit" validate:"required"`

	// The number of records that are skipped in a list.
	Offset *int64 `json:"offset" validate:"required"`

	// The total number of records.
	TotalCount *int64 `json:"total_count" validate:"required"`

	// URL to navigate to the first page of records.
	First *PaginatedListFirst `json:"first" validate:"required"`

	// URL to navigate to the previous list of records.
	Previous *PaginatedListPrevious `json:"previous,omitempty"`

	// URL to navigate to the next list of records.
	Next *PaginatedListNext `json:"next,omitempty"`

	// URL to navigate to the last page of records.
	Last *PaginatedListLast `json:"last" validate:"required"`
}

// UnmarshalFeatureSegmentRuleListWithRuleID unmarshals an instance of FeatureSegmentRuleListWithRuleID from the specified map of raw messages.
func UnmarshalFeatureSegmentRuleListWithRuleID(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(FeatureSegmentRuleListWithRuleID)
	err = core.UnmarshalModel(m, "segment_rules", &obj.SegmentRules, UnmarshalFeatureSegmentRuleWithRuleID)
	if err != nil {
		err = core.SDKErrorf(err, "", "segment_rules-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "offset", &obj.Offset)
	if err != nil {
		err = core.SDKErrorf(err, "", "offset-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_count", &obj.TotalCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPaginatedListFirst)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "previous", &obj.Previous, UnmarshalPaginatedListPrevious)
	if err != nil {
		err = core.SDKErrorf(err, "", "previous-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPaginatedListNext)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "last", &obj.Last, UnmarshalPaginatedListLast)
	if err != nil {
		err = core.SDKErrorf(err, "", "last-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// FeatureSegmentRuleWithRuleID : FeatureSegmentRuleWithRuleID struct
type FeatureSegmentRuleWithRuleID struct {
	// The list of targeted segments.
	Rules []TargetSegments `json:"rules" validate:"required"`

	// Value to be used for evaluation for this rule. The value can be Boolean, SecretRef, String - TEXT , String - JSON ,
	// String - YAML or a Numeric value as per the `type` and `format` attributes.
	Value interface{} `json:"value" validate:"required"`

	// Rule id is an identifier used for identifying the rule.
	RuleID *string `json:"rule_id" validate:"required"`

	// Name assigned to a particular rule.
	RuleName *string `json:"rule_name,omitempty"`

	// Rollout percentage associated with feature flag. Supported only for Lite and Enterprise plans.
	RolloutPercentage *int64 `json:"rollout_percentage,omitempty"`

	// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
	// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
	RolloutType *string `json:"rollout_type,omitempty"`

	// Configuration that controls the rollout behaviour for a Progressive or Guarded rollout type.
	RolloutConfiguration *RolloutConfiguration `json:"rollout_configuration,omitempty"`

	// Order of the rule, used during evaluation. The evaluation is performed in the order defined and the value associated
	// with the first matching rule is used for evaluation.
	Order *int64 `json:"order,omitempty"`

	// Feature flag rule URL.
	Href *string `json:"href,omitempty"`
}

// Constants associated with the FeatureSegmentRuleWithRuleID.RolloutType property.
// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
const (
	FeatureSegmentRuleWithRuleID_RolloutType_Guarded = "GUARDED"
	FeatureSegmentRuleWithRuleID_RolloutType_Manual = "MANUAL"
	FeatureSegmentRuleWithRuleID_RolloutType_Progressive = "PROGRESSIVE"
)

// UnmarshalFeatureSegmentRuleWithRuleID unmarshals an instance of FeatureSegmentRuleWithRuleID from the specified map of raw messages.
func UnmarshalFeatureSegmentRuleWithRuleID(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(FeatureSegmentRuleWithRuleID)
	err = core.UnmarshalModel(m, "rules", &obj.Rules, UnmarshalTargetSegments)
	if err != nil {
		err = core.SDKErrorf(err, "", "rules-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "value", &obj.Value)
	if err != nil {
		err = core.SDKErrorf(err, "", "value-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rule_id", &obj.RuleID)
	if err != nil {
		err = core.SDKErrorf(err, "", "rule_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rule_name", &obj.RuleName)
	if err != nil {
		err = core.SDKErrorf(err, "", "rule_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rollout_percentage", &obj.RolloutPercentage)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_percentage-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rollout_type", &obj.RolloutType)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "rollout_configuration", &obj.RolloutConfiguration, UnmarshalRolloutConfiguration)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_configuration-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "order", &obj.Order)
	if err != nil {
		err = core.SDKErrorf(err, "", "order-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// FeaturesList : List of all features.
type FeaturesList struct {
	// Array of Features.
	Features []Feature `json:"features" validate:"required"`

	// The number of records that are retrieved in a list.
	Limit *int64 `json:"limit" validate:"required"`

	// The number of records that are skipped in a list.
	Offset *int64 `json:"offset" validate:"required"`

	// The total number of records.
	TotalCount *int64 `json:"total_count" validate:"required"`

	// URL to navigate to the first page of records.
	First *PaginatedListFirst `json:"first" validate:"required"`

	// URL to navigate to the previous list of records.
	Previous *PaginatedListPrevious `json:"previous,omitempty"`

	// URL to navigate to the next list of records.
	Next *PaginatedListNext `json:"next,omitempty"`

	// URL to navigate to the last page of records.
	Last *PaginatedListLast `json:"last" validate:"required"`
}

// UnmarshalFeaturesList unmarshals an instance of FeaturesList from the specified map of raw messages.
func UnmarshalFeaturesList(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(FeaturesList)
	err = core.UnmarshalModel(m, "features", &obj.Features, UnmarshalFeature)
	if err != nil {
		err = core.SDKErrorf(err, "", "features-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "offset", &obj.Offset)
	if err != nil {
		err = core.SDKErrorf(err, "", "offset-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_count", &obj.TotalCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPaginatedListFirst)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "previous", &obj.Previous, UnmarshalPaginatedListPrevious)
	if err != nil {
		err = core.SDKErrorf(err, "", "previous-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPaginatedListNext)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "last", &obj.Last, UnmarshalPaginatedListLast)
	if err != nil {
		err = core.SDKErrorf(err, "", "last-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *FeaturesList) GetNextOffset() (*int64, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	offset, err := core.GetQueryParam(resp.Next.Href, "offset")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if offset == nil {
		return nil, nil
	}
	var offsetValue int64
	offsetValue, err = strconv.ParseInt(*offset, 10, 64)
	if err != nil {
		err = core.SDKErrorf(err, "", "parse-int-query-error", common.GetComponentInfo())
		return nil, err
	}
	return core.Int64Ptr(offsetValue), nil
}

// GetCollectionOptions : The GetCollection options.
type GetCollectionOptions struct {
	// Collection Id of the collection.
	CollectionID *string `json:"collection_id" validate:"required,ne="`

	// If set to `true`, returns expanded view of the resource details.
	Expand *bool `json:"expand,omitempty"`

	// Include feature, property, snapshots details in the response.
	Include []string `json:"include,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the GetCollectionOptions.Include property.
const (
	GetCollectionOptions_Include_Features = "features"
	GetCollectionOptions_Include_Properties = "properties"
	GetCollectionOptions_Include_Snapshots = "snapshots"
	GetCollectionOptions_Include_WorkflowApproval = "workflow_approval"
)

// NewGetCollectionOptions : Instantiate GetCollectionOptions
func (*AppConfigurationV1) NewGetCollectionOptions(collectionID string) *GetCollectionOptions {
	return &GetCollectionOptions{
		CollectionID: core.StringPtr(collectionID),
	}
}

// SetCollectionID : Allow user to set CollectionID
func (_options *GetCollectionOptions) SetCollectionID(collectionID string) *GetCollectionOptions {
	_options.CollectionID = core.StringPtr(collectionID)
	return _options
}

// SetExpand : Allow user to set Expand
func (_options *GetCollectionOptions) SetExpand(expand bool) *GetCollectionOptions {
	_options.Expand = core.BoolPtr(expand)
	return _options
}

// SetInclude : Allow user to set Include
func (_options *GetCollectionOptions) SetInclude(include []string) *GetCollectionOptions {
	_options.Include = include
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetCollectionOptions) SetHeaders(param map[string]string) *GetCollectionOptions {
	options.Headers = param
	return options
}

// GetEnvironmentOptions : The GetEnvironment options.
type GetEnvironmentOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// If set to `true`, returns expanded view of the resource details.
	Expand *bool `json:"expand,omitempty"`

	// Include feature, property, snapshots details in the response.
	Include []string `json:"include,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the GetEnvironmentOptions.Include property.
const (
	GetEnvironmentOptions_Include_Features = "features"
	GetEnvironmentOptions_Include_Properties = "properties"
	GetEnvironmentOptions_Include_Snapshots = "snapshots"
	GetEnvironmentOptions_Include_WorkflowApproval = "workflow_approval"
)

// NewGetEnvironmentOptions : Instantiate GetEnvironmentOptions
func (*AppConfigurationV1) NewGetEnvironmentOptions(environmentID string) *GetEnvironmentOptions {
	return &GetEnvironmentOptions{
		EnvironmentID: core.StringPtr(environmentID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *GetEnvironmentOptions) SetEnvironmentID(environmentID string) *GetEnvironmentOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetExpand : Allow user to set Expand
func (_options *GetEnvironmentOptions) SetExpand(expand bool) *GetEnvironmentOptions {
	_options.Expand = core.BoolPtr(expand)
	return _options
}

// SetInclude : Allow user to set Include
func (_options *GetEnvironmentOptions) SetInclude(include []string) *GetEnvironmentOptions {
	_options.Include = include
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetEnvironmentOptions) SetHeaders(param map[string]string) *GetEnvironmentOptions {
	options.Headers = param
	return options
}

// GetFeatureOptions : The GetFeature options.
type GetFeatureOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// Include the associated collections or targeting rules or change request details in the response.
	Include []string `json:"include,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the GetFeatureOptions.Include property.
const (
	GetFeatureOptions_Include_Collections = "collections"
	GetFeatureOptions_Include_Rules = "rules"
	GetFeatureOptions_Include_WorkflowApproval = "workflow_approval"
)

// NewGetFeatureOptions : Instantiate GetFeatureOptions
func (*AppConfigurationV1) NewGetFeatureOptions(environmentID string, featureID string) *GetFeatureOptions {
	return &GetFeatureOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *GetFeatureOptions) SetEnvironmentID(environmentID string) *GetFeatureOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *GetFeatureOptions) SetFeatureID(featureID string) *GetFeatureOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetInclude : Allow user to set Include
func (_options *GetFeatureOptions) SetInclude(include []string) *GetFeatureOptions {
	_options.Include = include
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetFeatureOptions) SetHeaders(param map[string]string) *GetFeatureOptions {
	options.Headers = param
	return options
}

// GetFeatureRuleOptions : The GetFeatureRule options.
type GetFeatureRuleOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// rule id.
	RuleID *string `json:"rule_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetFeatureRuleOptions : Instantiate GetFeatureRuleOptions
func (*AppConfigurationV1) NewGetFeatureRuleOptions(environmentID string, featureID string, ruleID string) *GetFeatureRuleOptions {
	return &GetFeatureRuleOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
		RuleID: core.StringPtr(ruleID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *GetFeatureRuleOptions) SetEnvironmentID(environmentID string) *GetFeatureRuleOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *GetFeatureRuleOptions) SetFeatureID(featureID string) *GetFeatureRuleOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetRuleID : Allow user to set RuleID
func (_options *GetFeatureRuleOptions) SetRuleID(ruleID string) *GetFeatureRuleOptions {
	_options.RuleID = core.StringPtr(ruleID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetFeatureRuleOptions) SetHeaders(param map[string]string) *GetFeatureRuleOptions {
	options.Headers = param
	return options
}

// GetGitconfigOptions : The GetGitconfig options.
type GetGitconfigOptions struct {
	// Git Config Id.
	GitConfigID *string `json:"git_config_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetGitconfigOptions : Instantiate GetGitconfigOptions
func (*AppConfigurationV1) NewGetGitconfigOptions(gitConfigID string) *GetGitconfigOptions {
	return &GetGitconfigOptions{
		GitConfigID: core.StringPtr(gitConfigID),
	}
}

// SetGitConfigID : Allow user to set GitConfigID
func (_options *GetGitconfigOptions) SetGitConfigID(gitConfigID string) *GetGitconfigOptions {
	_options.GitConfigID = core.StringPtr(gitConfigID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetGitconfigOptions) SetHeaders(param map[string]string) *GetGitconfigOptions {
	options.Headers = param
	return options
}

// GetGuardedRolloutMetricOptions : The GetGuardedRolloutMetric options.
type GetGuardedRolloutMetricOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// Guarded rollout Id.
	RolloutID *string `json:"rollout_id" validate:"required,ne="`

	// Metric ID.
	MetricID *string `json:"metric_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetGuardedRolloutMetricOptions : Instantiate GetGuardedRolloutMetricOptions
func (*AppConfigurationV1) NewGetGuardedRolloutMetricOptions(environmentID string, featureID string, rolloutID string, metricID string) *GetGuardedRolloutMetricOptions {
	return &GetGuardedRolloutMetricOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
		RolloutID: core.StringPtr(rolloutID),
		MetricID: core.StringPtr(metricID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *GetGuardedRolloutMetricOptions) SetEnvironmentID(environmentID string) *GetGuardedRolloutMetricOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *GetGuardedRolloutMetricOptions) SetFeatureID(featureID string) *GetGuardedRolloutMetricOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetRolloutID : Allow user to set RolloutID
func (_options *GetGuardedRolloutMetricOptions) SetRolloutID(rolloutID string) *GetGuardedRolloutMetricOptions {
	_options.RolloutID = core.StringPtr(rolloutID)
	return _options
}

// SetMetricID : Allow user to set MetricID
func (_options *GetGuardedRolloutMetricOptions) SetMetricID(metricID string) *GetGuardedRolloutMetricOptions {
	_options.MetricID = core.StringPtr(metricID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetGuardedRolloutMetricOptions) SetHeaders(param map[string]string) *GetGuardedRolloutMetricOptions {
	options.Headers = param
	return options
}

// GetGuardedRolloutOptions : The GetGuardedRollout options.
type GetGuardedRolloutOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// Guarded rollout Id.
	RolloutID *string `json:"rollout_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetGuardedRolloutOptions : Instantiate GetGuardedRolloutOptions
func (*AppConfigurationV1) NewGetGuardedRolloutOptions(environmentID string, featureID string, rolloutID string) *GetGuardedRolloutOptions {
	return &GetGuardedRolloutOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
		RolloutID: core.StringPtr(rolloutID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *GetGuardedRolloutOptions) SetEnvironmentID(environmentID string) *GetGuardedRolloutOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *GetGuardedRolloutOptions) SetFeatureID(featureID string) *GetGuardedRolloutOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetRolloutID : Allow user to set RolloutID
func (_options *GetGuardedRolloutOptions) SetRolloutID(rolloutID string) *GetGuardedRolloutOptions {
	_options.RolloutID = core.StringPtr(rolloutID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetGuardedRolloutOptions) SetHeaders(param map[string]string) *GetGuardedRolloutOptions {
	options.Headers = param
	return options
}

// GetIntegrationOptions : The GetIntegration options.
type GetIntegrationOptions struct {
	// Integration Id of the integration.
	IntegrationID *string `json:"integration_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetIntegrationOptions : Instantiate GetIntegrationOptions
func (*AppConfigurationV1) NewGetIntegrationOptions(integrationID string) *GetIntegrationOptions {
	return &GetIntegrationOptions{
		IntegrationID: core.StringPtr(integrationID),
	}
}

// SetIntegrationID : Allow user to set IntegrationID
func (_options *GetIntegrationOptions) SetIntegrationID(integrationID string) *GetIntegrationOptions {
	_options.IntegrationID = core.StringPtr(integrationID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetIntegrationOptions) SetHeaders(param map[string]string) *GetIntegrationOptions {
	options.Headers = param
	return options
}

// GetMetricOptions : The GetMetric options.
type GetMetricOptions struct {
	// Metric ID.
	MetricID *string `json:"metric_id" validate:"required,ne="`

	// Include experiments and/or guarded rollouts details in the response.
	Include []string `json:"include,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the GetMetricOptions.Include property.
const (
	GetMetricOptions_Include_Experiments = "experiments"
	GetMetricOptions_Include_GuardedRollouts = "guarded_rollouts"
)

// NewGetMetricOptions : Instantiate GetMetricOptions
func (*AppConfigurationV1) NewGetMetricOptions(metricID string) *GetMetricOptions {
	return &GetMetricOptions{
		MetricID: core.StringPtr(metricID),
	}
}

// SetMetricID : Allow user to set MetricID
func (_options *GetMetricOptions) SetMetricID(metricID string) *GetMetricOptions {
	_options.MetricID = core.StringPtr(metricID)
	return _options
}

// SetInclude : Allow user to set Include
func (_options *GetMetricOptions) SetInclude(include []string) *GetMetricOptions {
	_options.Include = include
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetMetricOptions) SetHeaders(param map[string]string) *GetMetricOptions {
	options.Headers = param
	return options
}

// GetPropertyOptions : The GetProperty options.
type GetPropertyOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Property Id.
	PropertyID *string `json:"property_id" validate:"required,ne="`

	// Include the associated collections or targeting rules details in the response.
	Include []string `json:"include,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the GetPropertyOptions.Include property.
const (
	GetPropertyOptions_Include_Collections = "collections"
	GetPropertyOptions_Include_Rules = "rules"
	GetPropertyOptions_Include_WorkflowApproval = "workflow_approval"
)

// NewGetPropertyOptions : Instantiate GetPropertyOptions
func (*AppConfigurationV1) NewGetPropertyOptions(environmentID string, propertyID string) *GetPropertyOptions {
	return &GetPropertyOptions{
		EnvironmentID: core.StringPtr(environmentID),
		PropertyID: core.StringPtr(propertyID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *GetPropertyOptions) SetEnvironmentID(environmentID string) *GetPropertyOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetPropertyID : Allow user to set PropertyID
func (_options *GetPropertyOptions) SetPropertyID(propertyID string) *GetPropertyOptions {
	_options.PropertyID = core.StringPtr(propertyID)
	return _options
}

// SetInclude : Allow user to set Include
func (_options *GetPropertyOptions) SetInclude(include []string) *GetPropertyOptions {
	_options.Include = include
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetPropertyOptions) SetHeaders(param map[string]string) *GetPropertyOptions {
	options.Headers = param
	return options
}

// GetSegmentOptions : The GetSegment options.
type GetSegmentOptions struct {
	// Segment Id.
	SegmentID *string `json:"segment_id" validate:"required,ne="`

	// Include feature and property details in the response.
	Include []string `json:"include,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the GetSegmentOptions.Include property.
const (
	GetSegmentOptions_Include_Features = "features"
	GetSegmentOptions_Include_Properties = "properties"
	GetSegmentOptions_Include_WorkflowApproval = "workflow_approval"
)

// NewGetSegmentOptions : Instantiate GetSegmentOptions
func (*AppConfigurationV1) NewGetSegmentOptions(segmentID string) *GetSegmentOptions {
	return &GetSegmentOptions{
		SegmentID: core.StringPtr(segmentID),
	}
}

// SetSegmentID : Allow user to set SegmentID
func (_options *GetSegmentOptions) SetSegmentID(segmentID string) *GetSegmentOptions {
	_options.SegmentID = core.StringPtr(segmentID)
	return _options
}

// SetInclude : Allow user to set Include
func (_options *GetSegmentOptions) SetInclude(include []string) *GetSegmentOptions {
	_options.Include = include
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetSegmentOptions) SetHeaders(param map[string]string) *GetSegmentOptions {
	options.Headers = param
	return options
}

// GetWorkflowConfigOptions : The GetWorkflowConfig options.
type GetWorkflowConfigOptions struct {
	// id of workflow configuration.
	WorkflowConfigID *string `json:"workflow_config_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetWorkflowConfigOptions : Instantiate GetWorkflowConfigOptions
func (*AppConfigurationV1) NewGetWorkflowConfigOptions(workflowConfigID string) *GetWorkflowConfigOptions {
	return &GetWorkflowConfigOptions{
		WorkflowConfigID: core.StringPtr(workflowConfigID),
	}
}

// SetWorkflowConfigID : Allow user to set WorkflowConfigID
func (_options *GetWorkflowConfigOptions) SetWorkflowConfigID(workflowConfigID string) *GetWorkflowConfigOptions {
	_options.WorkflowConfigID = core.StringPtr(workflowConfigID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetWorkflowConfigOptions) SetHeaders(param map[string]string) *GetWorkflowConfigOptions {
	options.Headers = param
	return options
}

// GitConfig : Details of the Git Config.
type GitConfig struct {
	// Git config name.
	GitConfigName *string `json:"git_config_name" validate:"required"`

	// Git config id.
	GitConfigID *string `json:"git_config_id" validate:"required"`

	// Details of the collection.
	Collection *GitConfigCollection `json:"collection" validate:"required"`

	// Details of the environment.
	Environment *GitConfigEnvironment `json:"environment" validate:"required"`

	// Git url which will be used to connect to the github account.
	GitURL *string `json:"git_url" validate:"required"`

	// Branch name to which you need to write or update the configuration.
	GitBranch *string `json:"git_branch" validate:"required"`

	// Git file path, this is a path where your configuration file will be written.
	GitFilePath *string `json:"git_file_path" validate:"required"`

	// Latest time when the snapshot was synced to git.
	LastSyncTime *strfmt.DateTime `json:"last_sync_time,omitempty"`

	// Creation time of the git config.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Last modified time of the git config data.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// Git config URL.
	Href *string `json:"href,omitempty"`
}

// UnmarshalGitConfig unmarshals an instance of GitConfig from the specified map of raw messages.
func UnmarshalGitConfig(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GitConfig)
	err = core.UnmarshalPrimitive(m, "git_config_name", &obj.GitConfigName)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_config_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "git_config_id", &obj.GitConfigID)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_config_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "collection", &obj.Collection, UnmarshalGitConfigCollection)
	if err != nil {
		err = core.SDKErrorf(err, "", "collection-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "environment", &obj.Environment, UnmarshalGitConfigEnvironment)
	if err != nil {
		err = core.SDKErrorf(err, "", "environment-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "git_url", &obj.GitURL)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_url-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "git_branch", &obj.GitBranch)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_branch-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "git_file_path", &obj.GitFilePath)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_file_path-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "last_sync_time", &obj.LastSyncTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "last_sync_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GitConfigCollection : Details of the collection.
type GitConfigCollection struct {
	// Collection name.
	Name *string `json:"name,omitempty"`

	// Collection Id.
	CollectionID *string `json:"collection_id,omitempty"`
}

// UnmarshalGitConfigCollection unmarshals an instance of GitConfigCollection from the specified map of raw messages.
func UnmarshalGitConfigCollection(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GitConfigCollection)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "collection_id", &obj.CollectionID)
	if err != nil {
		err = core.SDKErrorf(err, "", "collection_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GitConfigEnvironment : Details of the environment.
type GitConfigEnvironment struct {
	// Environment name.
	Name *string `json:"name,omitempty"`

	// Environment Id.
	EnvironmentID *string `json:"environment_id,omitempty"`

	// Environment color code.
	ColorCode *string `json:"color_code,omitempty"`
}

// UnmarshalGitConfigEnvironment unmarshals an instance of GitConfigEnvironment from the specified map of raw messages.
func UnmarshalGitConfigEnvironment(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GitConfigEnvironment)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "environment_id", &obj.EnvironmentID)
	if err != nil {
		err = core.SDKErrorf(err, "", "environment_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "color_code", &obj.ColorCode)
	if err != nil {
		err = core.SDKErrorf(err, "", "color_code-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GitConfigList : List of all Git Configs.
type GitConfigList struct {
	// Array of Git Configs.
	GitConfig []GitConfig `json:"git_config" validate:"required"`

	// The number of records that are retrieved in a list.
	Limit *int64 `json:"limit" validate:"required"`

	// The number of records that are skipped in a list.
	Offset *int64 `json:"offset" validate:"required"`

	// The total number of records.
	TotalCount *int64 `json:"total_count" validate:"required"`

	// URL to navigate to the first page of records.
	First *PaginatedListFirst `json:"first" validate:"required"`

	// URL to navigate to the previous list of records.
	Previous *PaginatedListPrevious `json:"previous,omitempty"`

	// URL to navigate to the next list of records.
	Next *PaginatedListNext `json:"next,omitempty"`

	// URL to navigate to the last page of records.
	Last *PaginatedListLast `json:"last" validate:"required"`
}

// UnmarshalGitConfigList unmarshals an instance of GitConfigList from the specified map of raw messages.
func UnmarshalGitConfigList(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GitConfigList)
	err = core.UnmarshalModel(m, "git_config", &obj.GitConfig, UnmarshalGitConfig)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_config-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "offset", &obj.Offset)
	if err != nil {
		err = core.SDKErrorf(err, "", "offset-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_count", &obj.TotalCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPaginatedListFirst)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "previous", &obj.Previous, UnmarshalPaginatedListPrevious)
	if err != nil {
		err = core.SDKErrorf(err, "", "previous-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPaginatedListNext)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "last", &obj.Last, UnmarshalPaginatedListLast)
	if err != nil {
		err = core.SDKErrorf(err, "", "last-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *GitConfigList) GetNextOffset() (*int64, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	offset, err := core.GetQueryParam(resp.Next.Href, "offset")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if offset == nil {
		return nil, nil
	}
	var offsetValue int64
	offsetValue, err = strconv.ParseInt(*offset, 10, 64)
	if err != nil {
		err = core.SDKErrorf(err, "", "parse-int-query-error", common.GetComponentInfo())
		return nil, err
	}
	return core.Int64Ptr(offsetValue), nil
}

// GitConfigPromote : Details of the promote operation.
type GitConfigPromote struct {
	// Git commit id will be given as part of the response upon successful git operation.
	GitCommitID *string `json:"git_commit_id" validate:"required"`

	// Git commit message.
	GitCommitMessage *string `json:"git_commit_message" validate:"required"`

	// Latest time when the snapshot was synced to git.
	LastSyncTime *strfmt.DateTime `json:"last_sync_time,omitempty"`
}

// UnmarshalGitConfigPromote unmarshals an instance of GitConfigPromote from the specified map of raw messages.
func UnmarshalGitConfigPromote(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GitConfigPromote)
	err = core.UnmarshalPrimitive(m, "git_commit_id", &obj.GitCommitID)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_commit_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "git_commit_message", &obj.GitCommitMessage)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_commit_message-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "last_sync_time", &obj.LastSyncTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "last_sync_time-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GitConfigRestore : Details of the restore operation.
type GitConfigRestore struct {
	// The environments array will contain the environment data and it will also contains properties array and features
	// array that belongs to that environment.
	Environments []ImportEnvironmentSchema `json:"environments" validate:"required"`

	// Segments that belongs to the features or properties.
	Segments []ImportSegmentSchema `json:"segments" validate:"required"`
}

// UnmarshalGitConfigRestore unmarshals an instance of GitConfigRestore from the specified map of raw messages.
func UnmarshalGitConfigRestore(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GitConfigRestore)
	err = core.UnmarshalModel(m, "environments", &obj.Environments, UnmarshalImportEnvironmentSchema)
	if err != nil {
		err = core.SDKErrorf(err, "", "environments-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "segments", &obj.Segments, UnmarshalImportSegmentSchema)
	if err != nil {
		err = core.SDKErrorf(err, "", "segments-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GuardedRollout : Details of a single guarded rollout.
type GuardedRollout struct {
	// The unique identifier of the guarded rollout.
	RolloutID *string `json:"rollout_id" validate:"required"`

	// The rule identifier associated with this guarded rollout. Null if the rollout applies at the feature level.
	RuleID *string `json:"rule_id,omitempty"`

	// The date and time the guarded rollout was started.
	StartTime *strfmt.DateTime `json:"start_time" validate:"required"`

	// The date and time the guarded rollout completed. Null if the rollout is still in progress.
	EndTime *strfmt.DateTime `json:"end_time,omitempty"`

	// The current status of the guarded rollout.
	Status *string `json:"status" validate:"required"`
}

// Constants associated with the GuardedRollout.Status property.
// The current status of the guarded rollout.
const (
	GuardedRollout_Status_Completed = "COMPLETED"
	GuardedRollout_Status_InProgress = "IN_PROGRESS"
	GuardedRollout_Status_Paused = "PAUSED"
	GuardedRollout_Status_RolledBack = "ROLLED_BACK"
	GuardedRollout_Status_Stopped = "STOPPED"
)

// UnmarshalGuardedRollout unmarshals an instance of GuardedRollout from the specified map of raw messages.
func UnmarshalGuardedRollout(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GuardedRollout)
	err = core.UnmarshalPrimitive(m, "rollout_id", &obj.RolloutID)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rule_id", &obj.RuleID)
	if err != nil {
		err = core.SDKErrorf(err, "", "rule_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "start_time", &obj.StartTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "start_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "end_time", &obj.EndTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "end_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GuardedRolloutDetail : Full details of a guarded rollout including phases, metrics and feature snapshot.
type GuardedRolloutDetail struct {
	// The unique identifier of the guarded rollout.
	RolloutID *string `json:"rollout_id" validate:"required"`

	// The rule identifier associated with this guarded rollout.
	RuleID *string `json:"rule_id,omitempty"`

	Rule *FeatureSegmentRule `json:"rule,omitempty"`

	// The date and time the guarded rollout was started.
	StartTime *strfmt.DateTime `json:"start_time" validate:"required"`

	// The date and time the guarded rollout completed. Null if still in progress.
	EndTime *strfmt.DateTime `json:"end_time,omitempty"`

	// The current status of the guarded rollout.
	Status *string `json:"status" validate:"required"`

	// A human-readable description of the rollout outcome.
	Description *string `json:"description,omitempty"`

	// The index of the current or last active phase.
	CurrentPhaseIndex *int64 `json:"current_phase_index,omitempty"`

	// Ordered list of rollout phases.
	Phases []GuardedRolloutPhase `json:"phases" validate:"required"`

	// Snapshot of feature flag values at the time of the guarded rollout.
	FeatureSnapshot *GuardedRolloutFeatureSnapshot `json:"feature_snapshot,omitempty"`

	// Metrics monitored during the guarded rollout.
	Metrics []GuardedRolloutMetric `json:"metrics,omitempty"`
}

// Constants associated with the GuardedRolloutDetail.Status property.
// The current status of the guarded rollout.
const (
	GuardedRolloutDetail_Status_Completed = "COMPLETED"
	GuardedRolloutDetail_Status_InProgress = "IN_PROGRESS"
	GuardedRolloutDetail_Status_Paused = "PAUSED"
	GuardedRolloutDetail_Status_RolledBack = "ROLLED_BACK"
	GuardedRolloutDetail_Status_Stopped = "STOPPED"
)

// UnmarshalGuardedRolloutDetail unmarshals an instance of GuardedRolloutDetail from the specified map of raw messages.
func UnmarshalGuardedRolloutDetail(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GuardedRolloutDetail)
	err = core.UnmarshalPrimitive(m, "rollout_id", &obj.RolloutID)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rule_id", &obj.RuleID)
	if err != nil {
		err = core.SDKErrorf(err, "", "rule_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "rule", &obj.Rule, UnmarshalFeatureSegmentRule)
	if err != nil {
		err = core.SDKErrorf(err, "", "rule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "start_time", &obj.StartTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "start_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "end_time", &obj.EndTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "end_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "current_phase_index", &obj.CurrentPhaseIndex)
	if err != nil {
		err = core.SDKErrorf(err, "", "current_phase_index-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "phases", &obj.Phases, UnmarshalGuardedRolloutPhase)
	if err != nil {
		err = core.SDKErrorf(err, "", "phases-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "feature_snapshot", &obj.FeatureSnapshot, UnmarshalGuardedRolloutFeatureSnapshot)
	if err != nil {
		err = core.SDKErrorf(err, "", "feature_snapshot-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "metrics", &obj.Metrics, UnmarshalGuardedRolloutMetric)
	if err != nil {
		err = core.SDKErrorf(err, "", "metrics-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GuardedRolloutFeatureSnapshot : Snapshot of feature flag values at the time of the guarded rollout.
type GuardedRolloutFeatureSnapshot struct {
	// List of collection id representing the collections that are associated with the specified feature flag.
	Collections []CollectionRef `json:"collections,omitempty"`

	// The value served when the feature flag is enabled.
	EnabledValue interface{} `json:"enabled_value,omitempty"`

	// The value served when the feature flag is disabled.
	DisabledValue interface{} `json:"disabled_value,omitempty"`
}

// UnmarshalGuardedRolloutFeatureSnapshot unmarshals an instance of GuardedRolloutFeatureSnapshot from the specified map of raw messages.
func UnmarshalGuardedRolloutFeatureSnapshot(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GuardedRolloutFeatureSnapshot)
	err = core.UnmarshalModel(m, "collections", &obj.Collections, UnmarshalCollectionRef)
	if err != nil {
		err = core.SDKErrorf(err, "", "collections-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "enabled_value", &obj.EnabledValue)
	if err != nil {
		err = core.SDKErrorf(err, "", "enabled_value-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "disabled_value", &obj.DisabledValue)
	if err != nil {
		err = core.SDKErrorf(err, "", "disabled_value-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GuardedRolloutMetric : A metric monitored during a guarded rollout.
type GuardedRolloutMetric struct {
	// The unique identifier of the metric.
	MetricID *string `json:"metric_id" validate:"required"`

	// The display name of the metric.
	MetricName *string `json:"metric_name" validate:"required"`

	// A description of what the metric tracks.
	Description *string `json:"description,omitempty"`

	// The event key used to record metric data.
	EventKey *string `json:"event_key" validate:"required"`

	// The type of metric.
	MetricType *string `json:"metric_type" validate:"required"`

	// Whether a higher or lower metric value indicates improvement.
	Direction *string `json:"direction" validate:"required"`

	// Whether a regression in this metric triggers an automatic rollback.
	AutoRollback *bool `json:"auto_rollback" validate:"required"`

	// The status of the guarded rollout metric.
	Status *string `json:"status" validate:"required"`

	// The sub-status indicating the specific state of the guarded rollout metric.
	SubStatus *string `json:"sub_status,omitempty"`

	// The time a regression was last detected for this metric.
	LastRegressionDetectedTime *strfmt.DateTime `json:"last_regression_detected_time,omitempty"`

	// The time a regression was last dismissed for this metric.
	LastRegressionDismissedTime *strfmt.DateTime `json:"last_regression_dismissed_time,omitempty"`

	// The time the most recent event was received for this metric.
	LastEventReceivedTime *strfmt.DateTime `json:"last_event_received_time,omitempty"`
}

// Constants associated with the GuardedRolloutMetric.MetricType property.
// The type of metric.
const (
	GuardedRolloutMetric_MetricType_Binary = "BINARY"
	GuardedRolloutMetric_MetricType_Count = "COUNT"
	GuardedRolloutMetric_MetricType_Numeric = "NUMERIC"
)

// Constants associated with the GuardedRolloutMetric.Direction property.
// Whether a higher or lower metric value indicates improvement.
const (
	GuardedRolloutMetric_Direction_Higher = "HIGHER"
	GuardedRolloutMetric_Direction_Lower = "LOWER"
)

// Constants associated with the GuardedRolloutMetric.Status property.
// The status of the guarded rollout metric.
const (
	GuardedRolloutMetric_Status_Healthy = "HEALTHY"
	GuardedRolloutMetric_Status_InconclusiveHealthy = "INCONCLUSIVE_HEALTHY"
	GuardedRolloutMetric_Status_InconclusiveWorse = "INCONCLUSIVE_WORSE"
	GuardedRolloutMetric_Status_InsufficientData = "INSUFFICIENT_DATA"
	GuardedRolloutMetric_Status_NoEvents = "NO_EVENTS"
	GuardedRolloutMetric_Status_Regressed = "REGRESSED"
)

// Constants associated with the GuardedRolloutMetric.SubStatus property.
// The sub-status indicating the specific state of the guarded rollout metric.
const (
	GuardedRolloutMetric_SubStatus_PauseAuto = "PAUSE_AUTO"
	GuardedRolloutMetric_SubStatus_PauseContinue = "PAUSE_CONTINUE"
	GuardedRolloutMetric_SubStatus_PauseFinalStage = "PAUSE_FINAL_STAGE"
	GuardedRolloutMetric_SubStatus_PauseSampleCollection = "PAUSE_SAMPLE_COLLECTION"
	GuardedRolloutMetric_SubStatus_PhaseExtend = "PHASE_EXTEND"
	GuardedRolloutMetric_SubStatus_Rollback = "ROLLBACK"
)

// UnmarshalGuardedRolloutMetric unmarshals an instance of GuardedRolloutMetric from the specified map of raw messages.
func UnmarshalGuardedRolloutMetric(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GuardedRolloutMetric)
	err = core.UnmarshalPrimitive(m, "metric_id", &obj.MetricID)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "metric_name", &obj.MetricName)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_key", &obj.EventKey)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_key-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "metric_type", &obj.MetricType)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "direction", &obj.Direction)
	if err != nil {
		err = core.SDKErrorf(err, "", "direction-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "auto_rollback", &obj.AutoRollback)
	if err != nil {
		err = core.SDKErrorf(err, "", "auto_rollback-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "sub_status", &obj.SubStatus)
	if err != nil {
		err = core.SDKErrorf(err, "", "sub_status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "last_regression_detected_time", &obj.LastRegressionDetectedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "last_regression_detected_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "last_regression_dismissed_time", &obj.LastRegressionDismissedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "last_regression_dismissed_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "last_event_received_time", &obj.LastEventReceivedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "last_event_received_time-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GuardedRolloutMetricDetail : Metric status and statistical results for a specific metric of a guarded rollout.
type GuardedRolloutMetricDetail struct {
	// The unique identifier of the guarded rollout.
	RolloutID *string `json:"rollout_id" validate:"required"`

	// The unique identifier of the metric.
	MetricID *string `json:"metric_id" validate:"required"`

	// The status of the guarded rollout metric.
	Status *string `json:"status" validate:"required"`

	// The sub-status indicating the specific state of the guarded rollout metric.
	SubStatus *string `json:"sub_status,omitempty"`

	// Time-series statistical results for this metric.
	Result []GuardedRolloutMetricResult `json:"result,omitempty"`
}

// Constants associated with the GuardedRolloutMetricDetail.Status property.
// The status of the guarded rollout metric.
const (
	GuardedRolloutMetricDetail_Status_Healthy = "HEALTHY"
	GuardedRolloutMetricDetail_Status_InconclusiveHealthy = "INCONCLUSIVE_HEALTHY"
	GuardedRolloutMetricDetail_Status_InconclusiveWorse = "INCONCLUSIVE_WORSE"
	GuardedRolloutMetricDetail_Status_InsufficientData = "INSUFFICIENT_DATA"
	GuardedRolloutMetricDetail_Status_NoEvents = "NO_EVENTS"
	GuardedRolloutMetricDetail_Status_Regressed = "REGRESSED"
)

// Constants associated with the GuardedRolloutMetricDetail.SubStatus property.
// The sub-status indicating the specific state of the guarded rollout metric.
const (
	GuardedRolloutMetricDetail_SubStatus_PauseAuto = "PAUSE_AUTO"
	GuardedRolloutMetricDetail_SubStatus_PauseContinue = "PAUSE_CONTINUE"
	GuardedRolloutMetricDetail_SubStatus_PauseFinalStage = "PAUSE_FINAL_STAGE"
	GuardedRolloutMetricDetail_SubStatus_PauseSampleCollection = "PAUSE_SAMPLE_COLLECTION"
	GuardedRolloutMetricDetail_SubStatus_PhaseExtend = "PHASE_EXTEND"
	GuardedRolloutMetricDetail_SubStatus_Rollback = "ROLLBACK"
)

// UnmarshalGuardedRolloutMetricDetail unmarshals an instance of GuardedRolloutMetricDetail from the specified map of raw messages.
func UnmarshalGuardedRolloutMetricDetail(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GuardedRolloutMetricDetail)
	err = core.UnmarshalPrimitive(m, "rollout_id", &obj.RolloutID)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "metric_id", &obj.MetricID)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "sub_status", &obj.SubStatus)
	if err != nil {
		err = core.SDKErrorf(err, "", "sub_status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "result", &obj.Result, UnmarshalGuardedRolloutMetricResult)
	if err != nil {
		err = core.SDKErrorf(err, "", "result-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GuardedRolloutMetricResult : A single time-series data point of metric statistics for a guarded rollout.
type GuardedRolloutMetricResult struct {
	// The time at which this result was computed.
	Timestamp *strfmt.DateTime `json:"timestamp" validate:"required"`

	// Statistical estimates for a metric variant (original, target, or difference).
	Difference *GuardedRolloutMetricStats `json:"difference,omitempty"`

	// Statistical estimates for a metric variant (original, target, or difference).
	Original *GuardedRolloutMetricStats `json:"original,omitempty"`

	// Statistical estimates for a metric variant (original, target, or difference).
	Target *GuardedRolloutMetricStats `json:"target,omitempty"`
}

// UnmarshalGuardedRolloutMetricResult unmarshals an instance of GuardedRolloutMetricResult from the specified map of raw messages.
func UnmarshalGuardedRolloutMetricResult(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GuardedRolloutMetricResult)
	err = core.UnmarshalPrimitive(m, "timestamp", &obj.Timestamp)
	if err != nil {
		err = core.SDKErrorf(err, "", "timestamp-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "difference", &obj.Difference, UnmarshalGuardedRolloutMetricStats)
	if err != nil {
		err = core.SDKErrorf(err, "", "difference-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "original", &obj.Original, UnmarshalGuardedRolloutMetricStats)
	if err != nil {
		err = core.SDKErrorf(err, "", "original-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "target", &obj.Target, UnmarshalGuardedRolloutMetricStats)
	if err != nil {
		err = core.SDKErrorf(err, "", "target-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GuardedRolloutMetricStats : Statistical estimates for a metric variant (original, target, or difference).
type GuardedRolloutMetricStats struct {
	// The point estimate.
	Estimate *float64 `json:"estimate,omitempty"`

	// The lower bound of the confidence interval.
	Lower *float64 `json:"lower,omitempty"`

	// The upper bound of the confidence interval.
	Upper *float64 `json:"upper,omitempty"`

	// The number of exposures recorded. Present on original and target only.
	Exposures *int64 `json:"exposures,omitempty"`

	// The number of conversions recorded. Present on original and target only.
	Conversions *int64 `json:"conversions,omitempty"`
}

// UnmarshalGuardedRolloutMetricStats unmarshals an instance of GuardedRolloutMetricStats from the specified map of raw messages.
func UnmarshalGuardedRolloutMetricStats(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GuardedRolloutMetricStats)
	err = core.UnmarshalPrimitive(m, "estimate", &obj.Estimate)
	if err != nil {
		err = core.SDKErrorf(err, "", "estimate-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "lower", &obj.Lower)
	if err != nil {
		err = core.SDKErrorf(err, "", "lower-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "upper", &obj.Upper)
	if err != nil {
		err = core.SDKErrorf(err, "", "upper-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "exposures", &obj.Exposures)
	if err != nil {
		err = core.SDKErrorf(err, "", "exposures-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "conversions", &obj.Conversions)
	if err != nil {
		err = core.SDKErrorf(err, "", "conversions-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GuardedRolloutPhase : A single phase in a guarded rollout.
type GuardedRolloutPhase struct {
	// Zero-based index of the phase.
	PhaseIndex *int64 `json:"phase_index" validate:"required"`

	// The rollout percentage for this phase.
	Percentage *int64 `json:"percentage" validate:"required"`

	// The duration this phase runs before advancing. Not present for the final phase.
	Duration *int64 `json:"duration,omitempty"`

	// The unit of the duration value.
	DurationType *string `json:"duration_type,omitempty"`

	// Whether this phase has been extended beyond its original duration.
	Extended *bool `json:"extended,omitempty"`
}

// Constants associated with the GuardedRolloutPhase.DurationType property.
// The unit of the duration value.
const (
	GuardedRolloutPhase_DurationType_Days = "days"
	GuardedRolloutPhase_DurationType_Hours = "hours"
	GuardedRolloutPhase_DurationType_Minutes = "minutes"
)

// UnmarshalGuardedRolloutPhase unmarshals an instance of GuardedRolloutPhase from the specified map of raw messages.
func UnmarshalGuardedRolloutPhase(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GuardedRolloutPhase)
	err = core.UnmarshalPrimitive(m, "phase_index", &obj.PhaseIndex)
	if err != nil {
		err = core.SDKErrorf(err, "", "phase_index-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "percentage", &obj.Percentage)
	if err != nil {
		err = core.SDKErrorf(err, "", "percentage-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "duration", &obj.Duration)
	if err != nil {
		err = core.SDKErrorf(err, "", "duration-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "duration_type", &obj.DurationType)
	if err != nil {
		err = core.SDKErrorf(err, "", "duration_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "extended", &obj.Extended)
	if err != nil {
		err = core.SDKErrorf(err, "", "extended-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GuardedRolloutsList : List of all guarded rollouts for a feature flag.
type GuardedRolloutsList struct {
	// Array of guarded rollouts.
	GuardedRollouts []GuardedRollout `json:"guarded_rollouts" validate:"required"`

	// The number of records that are retrieved in a list.
	Limit *int64 `json:"limit" validate:"required"`

	// The number of records that are skipped in a list.
	Offset *int64 `json:"offset" validate:"required"`

	// The total number of records.
	TotalCount *int64 `json:"total_count" validate:"required"`

	// URL to navigate to the first page of records.
	First *PaginatedListFirst `json:"first" validate:"required"`

	// URL to navigate to the previous list of records.
	Previous *PaginatedListPrevious `json:"previous,omitempty"`

	// URL to navigate to the next list of records.
	Next *PaginatedListNext `json:"next,omitempty"`

	// URL to navigate to the last page of records.
	Last *PaginatedListLast `json:"last" validate:"required"`
}

// UnmarshalGuardedRolloutsList unmarshals an instance of GuardedRolloutsList from the specified map of raw messages.
func UnmarshalGuardedRolloutsList(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(GuardedRolloutsList)
	err = core.UnmarshalModel(m, "guarded_rollouts", &obj.GuardedRollouts, UnmarshalGuardedRollout)
	if err != nil {
		err = core.SDKErrorf(err, "", "guarded_rollouts-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "offset", &obj.Offset)
	if err != nil {
		err = core.SDKErrorf(err, "", "offset-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_count", &obj.TotalCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPaginatedListFirst)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "previous", &obj.Previous, UnmarshalPaginatedListPrevious)
	if err != nil {
		err = core.SDKErrorf(err, "", "previous-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPaginatedListNext)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "last", &obj.Last, UnmarshalPaginatedListLast)
	if err != nil {
		err = core.SDKErrorf(err, "", "last-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *GuardedRolloutsList) GetNextOffset() (*int64, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	offset, err := core.GetQueryParam(resp.Next.Href, "offset")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if offset == nil {
		return nil, nil
	}
	var offsetValue int64
	offsetValue, err = strconv.ParseInt(*offset, 10, 64)
	if err != nil {
		err = core.SDKErrorf(err, "", "parse-int-query-error", common.GetComponentInfo())
		return nil, err
	}
	return core.Int64Ptr(offsetValue), nil
}

// ImportCollectionSchema : Collection to be created.
type ImportCollectionSchema struct {
	// Collection id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	CollectionID *string `json:"collection_id" validate:"required"`

	// Collection name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Description of the collection.
	Description *string `json:"description,omitempty"`

	// Tags associated with the collection, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`
}

// NewImportCollectionSchema : Instantiate ImportCollectionSchema (Generic Model Constructor)
func (*AppConfigurationV1) NewImportCollectionSchema(collectionID string, name string) (_model *ImportCollectionSchema, err error) {
	_model = &ImportCollectionSchema{
		CollectionID: core.StringPtr(collectionID),
		Name: core.StringPtr(name),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalImportCollectionSchema unmarshals an instance of ImportCollectionSchema from the specified map of raw messages.
func UnmarshalImportCollectionSchema(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ImportCollectionSchema)
	err = core.UnmarshalPrimitive(m, "collection_id", &obj.CollectionID)
	if err != nil {
		err = core.SDKErrorf(err, "", "collection_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "tags", &obj.Tags)
	if err != nil {
		err = core.SDKErrorf(err, "", "tags-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ImportConfig : Full instance configuration.
type ImportConfig struct {
	// Array will contain features and properties per environment.
	Environments []ImportEnvironmentSchema `json:"environments,omitempty"`

	// Array will contain collections details.
	Collections []ImportCollectionSchema `json:"collections,omitempty"`

	// Array will contain segments details.
	Segments []ImportSegmentSchema `json:"segments,omitempty"`
}

// UnmarshalImportConfig unmarshals an instance of ImportConfig from the specified map of raw messages.
func UnmarshalImportConfig(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ImportConfig)
	err = core.UnmarshalModel(m, "environments", &obj.Environments, UnmarshalImportEnvironmentSchema)
	if err != nil {
		err = core.SDKErrorf(err, "", "environments-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "collections", &obj.Collections, UnmarshalImportCollectionSchema)
	if err != nil {
		err = core.SDKErrorf(err, "", "collections-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "segments", &obj.Segments, UnmarshalImportSegmentSchema)
	if err != nil {
		err = core.SDKErrorf(err, "", "segments-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ImportConfigOptions : The ImportConfig options.
type ImportConfigOptions struct {
	// Array will contain features and properties per environment.
	Environments []ImportEnvironmentSchema `json:"environments,omitempty"`

	// Array will contain collections details.
	Collections []ImportCollectionSchema `json:"collections,omitempty"`

	// Array will contain segments details.
	Segments []ImportSegmentSchema `json:"segments,omitempty"`

	// Full instance import requires query parameter `clean=true` to perform wiping of the existing data.
	Clean *string `json:"clean,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewImportConfigOptions : Instantiate ImportConfigOptions
func (*AppConfigurationV1) NewImportConfigOptions() *ImportConfigOptions {
	return &ImportConfigOptions{}
}

// SetEnvironments : Allow user to set Environments
func (_options *ImportConfigOptions) SetEnvironments(environments []ImportEnvironmentSchema) *ImportConfigOptions {
	_options.Environments = environments
	return _options
}

// SetCollections : Allow user to set Collections
func (_options *ImportConfigOptions) SetCollections(collections []ImportCollectionSchema) *ImportConfigOptions {
	_options.Collections = collections
	return _options
}

// SetSegments : Allow user to set Segments
func (_options *ImportConfigOptions) SetSegments(segments []ImportSegmentSchema) *ImportConfigOptions {
	_options.Segments = segments
	return _options
}

// SetClean : Allow user to set Clean
func (_options *ImportConfigOptions) SetClean(clean string) *ImportConfigOptions {
	_options.Clean = core.StringPtr(clean)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ImportConfigOptions) SetHeaders(param map[string]string) *ImportConfigOptions {
	options.Headers = param
	return options
}

// ImportEnvironmentSchema : Environment attributes to import.
type ImportEnvironmentSchema struct {
	// Environment name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Environment Id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	EnvironmentID *string `json:"environment_id" validate:"required"`

	// Environment description.
	Description *string `json:"description,omitempty"`

	// Tags associated with the environment, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Color code to distinguish the environment. The Hex code for the color. For example `#FF0000` for `red`.
	ColorCode *string `json:"color_code,omitempty"`

	// Array will contain features per environment.
	Features []ImportFeatureRequestBody `json:"features,omitempty"`

	// Array will contain properties per environment.
	Properties []ImportPropertyRequestBody `json:"properties,omitempty"`
}

// NewImportEnvironmentSchema : Instantiate ImportEnvironmentSchema (Generic Model Constructor)
func (*AppConfigurationV1) NewImportEnvironmentSchema(name string, environmentID string) (_model *ImportEnvironmentSchema, err error) {
	_model = &ImportEnvironmentSchema{
		Name: core.StringPtr(name),
		EnvironmentID: core.StringPtr(environmentID),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalImportEnvironmentSchema unmarshals an instance of ImportEnvironmentSchema from the specified map of raw messages.
func UnmarshalImportEnvironmentSchema(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ImportEnvironmentSchema)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "environment_id", &obj.EnvironmentID)
	if err != nil {
		err = core.SDKErrorf(err, "", "environment_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "tags", &obj.Tags)
	if err != nil {
		err = core.SDKErrorf(err, "", "tags-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "color_code", &obj.ColorCode)
	if err != nil {
		err = core.SDKErrorf(err, "", "color_code-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "features", &obj.Features, UnmarshalImportFeatureRequestBody)
	if err != nil {
		err = core.SDKErrorf(err, "", "features-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "properties", &obj.Properties, UnmarshalImportPropertyRequestBody)
	if err != nil {
		err = core.SDKErrorf(err, "", "properties-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ImportFeatureRequestBody : Requset Body of the feature.
type ImportFeatureRequestBody struct {
	// Feature name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Feature id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	FeatureID *string `json:"feature_id" validate:"required"`

	// Feature description.
	Description *string `json:"description,omitempty"`

	// Type of the feature (BOOLEAN, STRING, NUMERIC). If `type` is `STRING`, then `format` attribute is required.
	Type *string `json:"type" validate:"required"`

	// Format of the feature (TEXT, JSON, YAML) and it is a required attribute when `type` is `STRING`. It is not required
	// for `BOOLEAN` and `NUMERIC` types. This property is populated in the response body of `POST, PUT and GET` calls if
	// the type `STRING` is used and not populated for `BOOLEAN` and `NUMERIC` types.
	Format *string `json:"format,omitempty"`

	// Value of the feature when it is enabled. The value can be Boolean, Numeric, String - TEXT, String - JSON, String -
	// YAML value as per the `type` and `format` attributes.
	EnabledValue interface{} `json:"enabled_value" validate:"required"`

	// Value of the feature when it is disabled. The value can be Boolean, Numeric, String - TEXT, String - JSON, String -
	// YAML value as per the `type` and `format` attributes.
	DisabledValue interface{} `json:"disabled_value" validate:"required"`

	// The state of the feature flag.
	Enabled *bool `json:"enabled,omitempty"`

	// Rollout percentage associated with feature flag. Supported only for Lite and Enterprise plans.
	RolloutPercentage *int64 `json:"rollout_percentage,omitempty"`

	// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
	// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
	RolloutType *string `json:"rollout_type,omitempty"`

	// Configuration that controls the rollout behaviour for a Progressive or Guarded rollout type.
	RolloutConfiguration *RolloutConfiguration `json:"rollout_configuration,omitempty"`

	// Tags associated with the feature, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Specify the targeting rules that is used to set different feature flag values for different segments.
	SegmentRules []FeatureSegmentRule `json:"segment_rules,omitempty"`

	// List of collection id representing the collections that are associated with the specified feature flag.
	Collections []CollectionRef `json:"collections,omitempty"`
}

// Constants associated with the ImportFeatureRequestBody.Type property.
// Type of the feature (BOOLEAN, STRING, NUMERIC). If `type` is `STRING`, then `format` attribute is required.
const (
	ImportFeatureRequestBody_Type_Boolean = "BOOLEAN"
	ImportFeatureRequestBody_Type_Numeric = "NUMERIC"
	ImportFeatureRequestBody_Type_String = "STRING"
)

// Constants associated with the ImportFeatureRequestBody.Format property.
// Format of the feature (TEXT, JSON, YAML) and it is a required attribute when `type` is `STRING`. It is not required
// for `BOOLEAN` and `NUMERIC` types. This property is populated in the response body of `POST, PUT and GET` calls if
// the type `STRING` is used and not populated for `BOOLEAN` and `NUMERIC` types.
const (
	ImportFeatureRequestBody_Format_JSON = "JSON"
	ImportFeatureRequestBody_Format_Text = "TEXT"
	ImportFeatureRequestBody_Format_Yaml = "YAML"
)

// Constants associated with the ImportFeatureRequestBody.RolloutType property.
// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
const (
	ImportFeatureRequestBody_RolloutType_Guarded = "GUARDED"
	ImportFeatureRequestBody_RolloutType_Manual = "MANUAL"
	ImportFeatureRequestBody_RolloutType_Progressive = "PROGRESSIVE"
)

// NewImportFeatureRequestBody : Instantiate ImportFeatureRequestBody (Generic Model Constructor)
func (*AppConfigurationV1) NewImportFeatureRequestBody(name string, featureID string, typeVar string, enabledValue interface{}, disabledValue interface{}) (_model *ImportFeatureRequestBody, err error) {
	_model = &ImportFeatureRequestBody{
		Name: core.StringPtr(name),
		FeatureID: core.StringPtr(featureID),
		Type: core.StringPtr(typeVar),
		EnabledValue: enabledValue,
		DisabledValue: disabledValue,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalImportFeatureRequestBody unmarshals an instance of ImportFeatureRequestBody from the specified map of raw messages.
func UnmarshalImportFeatureRequestBody(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ImportFeatureRequestBody)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "feature_id", &obj.FeatureID)
	if err != nil {
		err = core.SDKErrorf(err, "", "feature_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "type", &obj.Type)
	if err != nil {
		err = core.SDKErrorf(err, "", "type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "format", &obj.Format)
	if err != nil {
		err = core.SDKErrorf(err, "", "format-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "enabled_value", &obj.EnabledValue)
	if err != nil {
		err = core.SDKErrorf(err, "", "enabled_value-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "disabled_value", &obj.DisabledValue)
	if err != nil {
		err = core.SDKErrorf(err, "", "disabled_value-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "enabled", &obj.Enabled)
	if err != nil {
		err = core.SDKErrorf(err, "", "enabled-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rollout_percentage", &obj.RolloutPercentage)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_percentage-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rollout_type", &obj.RolloutType)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "rollout_configuration", &obj.RolloutConfiguration, UnmarshalRolloutConfiguration)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_configuration-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "tags", &obj.Tags)
	if err != nil {
		err = core.SDKErrorf(err, "", "tags-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "segment_rules", &obj.SegmentRules, UnmarshalFeatureSegmentRule)
	if err != nil {
		err = core.SDKErrorf(err, "", "segment_rules-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "collections", &obj.Collections, UnmarshalCollectionRef)
	if err != nil {
		err = core.SDKErrorf(err, "", "collections-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ImportPropertyRequestBody : Details of the property.
type ImportPropertyRequestBody struct {
	// Property name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Property id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	PropertyID *string `json:"property_id" validate:"required"`

	// Property description.
	Description *string `json:"description,omitempty"`

	// Type of the property (BOOLEAN, STRING, NUMERIC, SECRETREF). If `type` is `STRING`, then `format` attribute is
	// required.
	Type *string `json:"type" validate:"required"`

	// Format of the property (TEXT, JSON, YAML) and it is a required attribute when `type` is `STRING`. It is not required
	// for `BOOLEAN`, `NUMERIC` or `SECRETREF` types. This attribute is populated in the response body of `POST, PUT and
	// GET` calls if the type `STRING` is used and not populated for `BOOLEAN`, `NUMERIC` and `SECRETREF` types.
	Format *string `json:"format,omitempty"`

	// Value of the Property. The value can be Boolean, Numeric, SecretRef, String - TEXT, String - JSON, String - YAML as
	// per the `type` and `format` attributes.
	Value interface{} `json:"value" validate:"required"`

	// Tags associated with the property, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Specify the targeting rules that is used to set different property values for different segments.
	SegmentRules []SegmentRule `json:"segment_rules,omitempty"`

	// List of collection id representing the collections that are associated with the specified property.
	Collections []CollectionRef `json:"collections,omitempty"`
}

// Constants associated with the ImportPropertyRequestBody.Type property.
// Type of the property (BOOLEAN, STRING, NUMERIC, SECRETREF). If `type` is `STRING`, then `format` attribute is
// required.
const (
	ImportPropertyRequestBody_Type_Boolean = "BOOLEAN"
	ImportPropertyRequestBody_Type_Numeric = "NUMERIC"
	ImportPropertyRequestBody_Type_Secretref = "SECRETREF"
	ImportPropertyRequestBody_Type_String = "STRING"
)

// Constants associated with the ImportPropertyRequestBody.Format property.
// Format of the property (TEXT, JSON, YAML) and it is a required attribute when `type` is `STRING`. It is not required
// for `BOOLEAN`, `NUMERIC` or `SECRETREF` types. This attribute is populated in the response body of `POST, PUT and
// GET` calls if the type `STRING` is used and not populated for `BOOLEAN`, `NUMERIC` and `SECRETREF` types.
const (
	ImportPropertyRequestBody_Format_JSON = "JSON"
	ImportPropertyRequestBody_Format_Text = "TEXT"
	ImportPropertyRequestBody_Format_Yaml = "YAML"
)

// NewImportPropertyRequestBody : Instantiate ImportPropertyRequestBody (Generic Model Constructor)
func (*AppConfigurationV1) NewImportPropertyRequestBody(name string, propertyID string, typeVar string, value interface{}) (_model *ImportPropertyRequestBody, err error) {
	_model = &ImportPropertyRequestBody{
		Name: core.StringPtr(name),
		PropertyID: core.StringPtr(propertyID),
		Type: core.StringPtr(typeVar),
		Value: value,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalImportPropertyRequestBody unmarshals an instance of ImportPropertyRequestBody from the specified map of raw messages.
func UnmarshalImportPropertyRequestBody(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ImportPropertyRequestBody)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "property_id", &obj.PropertyID)
	if err != nil {
		err = core.SDKErrorf(err, "", "property_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "type", &obj.Type)
	if err != nil {
		err = core.SDKErrorf(err, "", "type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "format", &obj.Format)
	if err != nil {
		err = core.SDKErrorf(err, "", "format-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "value", &obj.Value)
	if err != nil {
		err = core.SDKErrorf(err, "", "value-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "tags", &obj.Tags)
	if err != nil {
		err = core.SDKErrorf(err, "", "tags-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "segment_rules", &obj.SegmentRules, UnmarshalSegmentRule)
	if err != nil {
		err = core.SDKErrorf(err, "", "segment_rules-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "collections", &obj.Collections, UnmarshalCollectionRef)
	if err != nil {
		err = core.SDKErrorf(err, "", "collections-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ImportSegmentSchema : Details of the segment.
type ImportSegmentSchema struct {
	// Segment name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Segment id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	SegmentID *string `json:"segment_id" validate:"required"`

	// Segment description.
	Description *string `json:"description,omitempty"`

	// Tags associated with the segments, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// List of rules that determine if the entity belongs to the segment during feature / property evaluation. An entity is
	// identified by an unique identifier and the attributes that it defines. Any feature flag and property value
	// evaluation is performed in the context of an entity when it is targeted to segments.
	Rules []Rule `json:"rules" validate:"required"`
}

// NewImportSegmentSchema : Instantiate ImportSegmentSchema (Generic Model Constructor)
func (*AppConfigurationV1) NewImportSegmentSchema(name string, segmentID string, rules []Rule) (_model *ImportSegmentSchema, err error) {
	_model = &ImportSegmentSchema{
		Name: core.StringPtr(name),
		SegmentID: core.StringPtr(segmentID),
		Rules: rules,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalImportSegmentSchema unmarshals an instance of ImportSegmentSchema from the specified map of raw messages.
func UnmarshalImportSegmentSchema(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ImportSegmentSchema)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "segment_id", &obj.SegmentID)
	if err != nil {
		err = core.SDKErrorf(err, "", "segment_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "tags", &obj.Tags)
	if err != nil {
		err = core.SDKErrorf(err, "", "tags-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "rules", &obj.Rules, UnmarshalRule)
	if err != nil {
		err = core.SDKErrorf(err, "", "rules-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// InstanceConfigAcceptedResponse : Config import & export operation status accepted response.
type InstanceConfigAcceptedResponse struct {
	// The message describing the request status.
	Message *string `json:"message" validate:"required"`

	// Reference id to check status of import/export operation.
	ReferenceID *string `json:"referenceId" validate:"required"`
}

// UnmarshalInstanceConfigAcceptedResponse unmarshals an instance of InstanceConfigAcceptedResponse from the specified map of raw messages.
func UnmarshalInstanceConfigAcceptedResponse(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(InstanceConfigAcceptedResponse)
	err = core.UnmarshalPrimitive(m, "message", &obj.Message)
	if err != nil {
		err = core.SDKErrorf(err, "", "message-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "referenceId", &obj.ReferenceID)
	if err != nil {
		err = core.SDKErrorf(err, "", "referenceId-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// InstanceConfigStatusOptions : The InstanceConfigStatus options.
type InstanceConfigStatusOptions struct {
	// AppConfiguration config status reference id.
	ReferenceID *string `json:"reference_id" validate:"required,ne="`

	// The type of config status that is to be fetched.
	Action *string `json:"action" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the InstanceConfigStatusOptions.Action property.
// The type of config status that is to be fetched.
const (
	InstanceConfigStatusOptions_Action_Export = "export"
	InstanceConfigStatusOptions_Action_Import = "import"
)

// NewInstanceConfigStatusOptions : Instantiate InstanceConfigStatusOptions
func (*AppConfigurationV1) NewInstanceConfigStatusOptions(referenceID string, action string) *InstanceConfigStatusOptions {
	return &InstanceConfigStatusOptions{
		ReferenceID: core.StringPtr(referenceID),
		Action: core.StringPtr(action),
	}
}

// SetReferenceID : Allow user to set ReferenceID
func (_options *InstanceConfigStatusOptions) SetReferenceID(referenceID string) *InstanceConfigStatusOptions {
	_options.ReferenceID = core.StringPtr(referenceID)
	return _options
}

// SetAction : Allow user to set Action
func (_options *InstanceConfigStatusOptions) SetAction(action string) *InstanceConfigStatusOptions {
	_options.Action = core.StringPtr(action)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *InstanceConfigStatusOptions) SetHeaders(param map[string]string) *InstanceConfigStatusOptions {
	options.Headers = param
	return options
}

// InstanceConfigStatusResponse : Config import & export operation status.
type InstanceConfigStatusResponse struct {
	// Type of instance config operation(import/export).
	Action *string `json:"action" validate:"required"`

	// Accumulated errors during the operation.
	Errors map[string]interface{} `json:"errors" validate:"required"`

	// Message describing operation status.
	Message *string `json:"message" validate:"required"`

	// Status of the operation.
	Status *string `json:"status" validate:"required"`

	// Latest time at which import/export status updated.
	LastUpdated *strfmt.DateTime `json:"last_updated" validate:"required"`

	// Time when import/export operation triggered.
	TriggeredTime *strfmt.DateTime `json:"triggered_time" validate:"required"`
}

// Constants associated with the InstanceConfigStatusResponse.Action property.
// Type of instance config operation(import/export).
const (
	InstanceConfigStatusResponse_Action_Export = "export"
	InstanceConfigStatusResponse_Action_Import = "import"
)

// Constants associated with the InstanceConfigStatusResponse.Status property.
// Status of the operation.
const (
	InstanceConfigStatusResponse_Status_Completed = "completed"
	InstanceConfigStatusResponse_Status_Failed = "failed"
	InstanceConfigStatusResponse_Status_Inprogress = "inprogress"
)

// UnmarshalInstanceConfigStatusResponse unmarshals an instance of InstanceConfigStatusResponse from the specified map of raw messages.
func UnmarshalInstanceConfigStatusResponse(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(InstanceConfigStatusResponse)
	err = core.UnmarshalPrimitive(m, "action", &obj.Action)
	if err != nil {
		err = core.SDKErrorf(err, "", "action-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "errors", &obj.Errors)
	if err != nil {
		err = core.SDKErrorf(err, "", "errors-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "message", &obj.Message)
	if err != nil {
		err = core.SDKErrorf(err, "", "message-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "last_updated", &obj.LastUpdated)
	if err != nil {
		err = core.SDKErrorf(err, "", "last_updated-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "triggered_time", &obj.TriggeredTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "triggered_time-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Integration : Details of the integration.
type Integration struct {
	// Integration id.
	IntegrationID *string `json:"integration_id" validate:"required"`

	// Integration type.
	IntegrationType *string `json:"integration_type" validate:"required"`

	Metadata IntegrationMetadataIntf `json:"metadata" validate:"required"`

	// Creation time of the integration.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Last updated time of the integration.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// Integration URL.
	Href *string `json:"href,omitempty"`
}

// UnmarshalIntegration unmarshals an instance of Integration from the specified map of raw messages.
func UnmarshalIntegration(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Integration)
	err = core.UnmarshalPrimitive(m, "integration_id", &obj.IntegrationID)
	if err != nil {
		err = core.SDKErrorf(err, "", "integration_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "integration_type", &obj.IntegrationType)
	if err != nil {
		err = core.SDKErrorf(err, "", "integration_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "metadata", &obj.Metadata, UnmarshalIntegrationMetadata)
	if err != nil {
		err = core.SDKErrorf(err, "", "metadata-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// IntegrationList : List of all integrations.
type IntegrationList struct {
	// Array of integrations.
	Integrations []Integration `json:"integrations" validate:"required"`

	// The number of records that are retrieved in a list.
	Limit *int64 `json:"limit" validate:"required"`

	// The number of records that are skipped in a list.
	Offset *int64 `json:"offset" validate:"required"`

	// The total number of records.
	TotalCount *int64 `json:"total_count" validate:"required"`

	// URL to navigate to the first page of records.
	First *PaginatedListFirst `json:"first" validate:"required"`

	// URL to navigate to the previous list of records.
	Previous *PaginatedListPrevious `json:"previous,omitempty"`

	// URL to navigate to the next list of records.
	Next *PaginatedListNext `json:"next,omitempty"`

	// URL to navigate to the last page of records.
	Last *PaginatedListLast `json:"last" validate:"required"`
}

// UnmarshalIntegrationList unmarshals an instance of IntegrationList from the specified map of raw messages.
func UnmarshalIntegrationList(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(IntegrationList)
	err = core.UnmarshalModel(m, "integrations", &obj.Integrations, UnmarshalIntegration)
	if err != nil {
		err = core.SDKErrorf(err, "", "integrations-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "offset", &obj.Offset)
	if err != nil {
		err = core.SDKErrorf(err, "", "offset-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_count", &obj.TotalCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPaginatedListFirst)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "previous", &obj.Previous, UnmarshalPaginatedListPrevious)
	if err != nil {
		err = core.SDKErrorf(err, "", "previous-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPaginatedListNext)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "last", &obj.Last, UnmarshalPaginatedListLast)
	if err != nil {
		err = core.SDKErrorf(err, "", "last-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *IntegrationList) GetNextOffset() (*int64, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	offset, err := core.GetQueryParam(resp.Next.Href, "offset")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if offset == nil {
		return nil, nil
	}
	var offsetValue int64
	offsetValue, err = strconv.ParseInt(*offset, 10, 64)
	if err != nil {
		err = core.SDKErrorf(err, "", "parse-int-query-error", common.GetComponentInfo())
		return nil, err
	}
	return core.Int64Ptr(offsetValue), nil
}

// IntegrationMetadata : IntegrationMetadata struct
// Models which "extend" this model:
// - IntegrationMetadataMetadataEnIntegration
// - IntegrationMetadataMetadataKmsIntegration
type IntegrationMetadata struct {
	// Event Notifications source id.
	EventNotificationsSourceID *string `json:"event_notifications_source_id,omitempty"`

	// Event Notifications URL endpoint.
	EventNotificationsEndpoint *string `json:"event_notifications_endpoint,omitempty"`

	// Event Notifications instance CRN.
	EventNotificationsInstanceCrn *string `json:"event_notifications_instance_crn,omitempty"`

	// Key Protect instance root key id.
	RootKeyID *string `json:"root_key_id,omitempty"`

	// Key Protect URL endpoint.
	KmsEndpoint *string `json:"kms_endpoint,omitempty"`

	// Key Protect instance CRN.
	KmsInstanceCrn *string `json:"kms_instance_crn,omitempty"`

	// Key Protect instance root key status.
	KeyStatus *string `json:"key_status,omitempty"`

	// For service name "kms" the schema type is "BYOK".
	KmsSchemeType *string `json:"kms_scheme_type,omitempty"`
}

// Constants associated with the IntegrationMetadata.KeyStatus property.
// Key Protect instance root key status.
const (
	IntegrationMetadata_KeyStatus_NonUsableDelete = "NON_USABLE_DELETE"
	IntegrationMetadata_KeyStatus_NonUsableDisable = "NON_USABLE_DISABLE"
	IntegrationMetadata_KeyStatus_Usable = "USABLE"
)
func (*IntegrationMetadata) isaIntegrationMetadata() bool {
	return true
}

type IntegrationMetadataIntf interface {
	isaIntegrationMetadata() bool
}

// UnmarshalIntegrationMetadata unmarshals an instance of IntegrationMetadata from the specified map of raw messages.
func UnmarshalIntegrationMetadata(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(IntegrationMetadata)
	err = core.UnmarshalPrimitive(m, "event_notifications_source_id", &obj.EventNotificationsSourceID)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_source_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_notifications_endpoint", &obj.EventNotificationsEndpoint)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_endpoint-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_notifications_instance_crn", &obj.EventNotificationsInstanceCrn)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_instance_crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "root_key_id", &obj.RootKeyID)
	if err != nil {
		err = core.SDKErrorf(err, "", "root_key_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "kms_endpoint", &obj.KmsEndpoint)
	if err != nil {
		err = core.SDKErrorf(err, "", "kms_endpoint-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "kms_instance_crn", &obj.KmsInstanceCrn)
	if err != nil {
		err = core.SDKErrorf(err, "", "kms_instance_crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "key_status", &obj.KeyStatus)
	if err != nil {
		err = core.SDKErrorf(err, "", "key_status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "kms_scheme_type", &obj.KmsSchemeType)
	if err != nil {
		err = core.SDKErrorf(err, "", "kms_scheme_type-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ListCollectionsOptions : The ListCollections options.
type ListCollectionsOptions struct {
	// If set to `true`, returns expanded view of the resource details.
	Expand *bool `json:"expand,omitempty"`

	// Sort the collection details based on the specified attribute. By default, items are sorted by name.
	Sort *string `json:"sort,omitempty"`

	// Filter the resources to be returned based on the associated tags. Specify the parameter as a list of comma separated
	// tags. Returns resources associated with any of the specified tags.
	Tags *string `json:"tags,omitempty"`

	// Filter collections by a list of comma separated features.
	Features []string `json:"features,omitempty"`

	// Filter collections by a list of comma separated properties.
	Properties []string `json:"properties,omitempty"`

	// Include feature, property, snapshots details in the response.
	Include []string `json:"include,omitempty"`

	// The number of records to retrieve. By default, the list operation return the first 10 records. To retrieve different
	// set of records, use `limit` with `offset` to page through the available records.
	Limit *int64 `json:"limit,omitempty"`

	// The number of records to skip. By specifying `offset`, you retrieve a subset of items that starts with the `offset`
	// value. Use `offset` with `limit` to page through the available records.
	Offset *int64 `json:"offset,omitempty"`

	// Searches for the provided keyword and returns the appropriate row with that value. Here the search happens on the
	// '[Name OR Tag]' of the entity.
	Search *string `json:"search,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListCollectionsOptions.Sort property.
// Sort the collection details based on the specified attribute. By default, items are sorted by name.
const (
	ListCollectionsOptions_Sort_CreatedTime = "created_time"
	ListCollectionsOptions_Sort_ID = "id"
	ListCollectionsOptions_Sort_Name = "name"
	ListCollectionsOptions_Sort_UpdatedTime = "updated_time"
)

// Constants associated with the ListCollectionsOptions.Include property.
const (
	ListCollectionsOptions_Include_Features = "features"
	ListCollectionsOptions_Include_Properties = "properties"
	ListCollectionsOptions_Include_Snapshots = "snapshots"
	ListCollectionsOptions_Include_WorkflowApproval = "workflow_approval"
)

// NewListCollectionsOptions : Instantiate ListCollectionsOptions
func (*AppConfigurationV1) NewListCollectionsOptions() *ListCollectionsOptions {
	return &ListCollectionsOptions{}
}

// SetExpand : Allow user to set Expand
func (_options *ListCollectionsOptions) SetExpand(expand bool) *ListCollectionsOptions {
	_options.Expand = core.BoolPtr(expand)
	return _options
}

// SetSort : Allow user to set Sort
func (_options *ListCollectionsOptions) SetSort(sort string) *ListCollectionsOptions {
	_options.Sort = core.StringPtr(sort)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *ListCollectionsOptions) SetTags(tags string) *ListCollectionsOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetFeatures : Allow user to set Features
func (_options *ListCollectionsOptions) SetFeatures(features []string) *ListCollectionsOptions {
	_options.Features = features
	return _options
}

// SetProperties : Allow user to set Properties
func (_options *ListCollectionsOptions) SetProperties(properties []string) *ListCollectionsOptions {
	_options.Properties = properties
	return _options
}

// SetInclude : Allow user to set Include
func (_options *ListCollectionsOptions) SetInclude(include []string) *ListCollectionsOptions {
	_options.Include = include
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListCollectionsOptions) SetLimit(limit int64) *ListCollectionsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetOffset : Allow user to set Offset
func (_options *ListCollectionsOptions) SetOffset(offset int64) *ListCollectionsOptions {
	_options.Offset = core.Int64Ptr(offset)
	return _options
}

// SetSearch : Allow user to set Search
func (_options *ListCollectionsOptions) SetSearch(search string) *ListCollectionsOptions {
	_options.Search = core.StringPtr(search)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListCollectionsOptions) SetHeaders(param map[string]string) *ListCollectionsOptions {
	options.Headers = param
	return options
}

// ListEnvironmentsOptions : The ListEnvironments options.
type ListEnvironmentsOptions struct {
	// If set to `true`, returns expanded view of the resource details.
	Expand *bool `json:"expand,omitempty"`

	// Sort the environment details based on the specified attribute. By default, items are sorted by name.
	Sort *string `json:"sort,omitempty"`

	// Filter the resources to be returned based on the associated tags. Specify the parameter as a list of comma separated
	// tags. Returns resources associated with any of the specified tags.
	Tags *string `json:"tags,omitempty"`

	// Include feature, property, snapshots details in the response.
	Include []string `json:"include,omitempty"`

	// The number of records to retrieve. By default, the list operation return the first 10 records. To retrieve different
	// set of records, use `limit` with `offset` to page through the available records.
	Limit *int64 `json:"limit,omitempty"`

	// The number of records to skip. By specifying `offset`, you retrieve a subset of items that starts with the `offset`
	// value. Use `offset` with `limit` to page through the available records.
	Offset *int64 `json:"offset,omitempty"`

	// Searches for the provided keyword and returns the appropriate row with that value. Here the search happens on the
	// '[Name OR Tag]' of the entity.
	Search *string `json:"search,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListEnvironmentsOptions.Sort property.
// Sort the environment details based on the specified attribute. By default, items are sorted by name.
const (
	ListEnvironmentsOptions_Sort_CreatedTime = "created_time"
	ListEnvironmentsOptions_Sort_ID = "id"
	ListEnvironmentsOptions_Sort_Name = "name"
	ListEnvironmentsOptions_Sort_UpdatedTime = "updated_time"
)

// Constants associated with the ListEnvironmentsOptions.Include property.
const (
	ListEnvironmentsOptions_Include_Features = "features"
	ListEnvironmentsOptions_Include_Properties = "properties"
	ListEnvironmentsOptions_Include_Snapshots = "snapshots"
	ListEnvironmentsOptions_Include_WorkflowApproval = "workflow_approval"
)

// NewListEnvironmentsOptions : Instantiate ListEnvironmentsOptions
func (*AppConfigurationV1) NewListEnvironmentsOptions() *ListEnvironmentsOptions {
	return &ListEnvironmentsOptions{}
}

// SetExpand : Allow user to set Expand
func (_options *ListEnvironmentsOptions) SetExpand(expand bool) *ListEnvironmentsOptions {
	_options.Expand = core.BoolPtr(expand)
	return _options
}

// SetSort : Allow user to set Sort
func (_options *ListEnvironmentsOptions) SetSort(sort string) *ListEnvironmentsOptions {
	_options.Sort = core.StringPtr(sort)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *ListEnvironmentsOptions) SetTags(tags string) *ListEnvironmentsOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetInclude : Allow user to set Include
func (_options *ListEnvironmentsOptions) SetInclude(include []string) *ListEnvironmentsOptions {
	_options.Include = include
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListEnvironmentsOptions) SetLimit(limit int64) *ListEnvironmentsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetOffset : Allow user to set Offset
func (_options *ListEnvironmentsOptions) SetOffset(offset int64) *ListEnvironmentsOptions {
	_options.Offset = core.Int64Ptr(offset)
	return _options
}

// SetSearch : Allow user to set Search
func (_options *ListEnvironmentsOptions) SetSearch(search string) *ListEnvironmentsOptions {
	_options.Search = core.StringPtr(search)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListEnvironmentsOptions) SetHeaders(param map[string]string) *ListEnvironmentsOptions {
	options.Headers = param
	return options
}

// ListFeatureRulesOptions : The ListFeatureRules options.
type ListFeatureRulesOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewListFeatureRulesOptions : Instantiate ListFeatureRulesOptions
func (*AppConfigurationV1) NewListFeatureRulesOptions(environmentID string, featureID string) *ListFeatureRulesOptions {
	return &ListFeatureRulesOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *ListFeatureRulesOptions) SetEnvironmentID(environmentID string) *ListFeatureRulesOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *ListFeatureRulesOptions) SetFeatureID(featureID string) *ListFeatureRulesOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListFeatureRulesOptions) SetHeaders(param map[string]string) *ListFeatureRulesOptions {
	options.Headers = param
	return options
}

// ListFeaturesOptions : The ListFeatures options.
type ListFeaturesOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// If set to `true`, returns expanded view of the resource details.
	Expand *bool `json:"expand,omitempty"`

	// Sort the feature details based on the specified attribute. By default, items are sorted by name.
	Sort *string `json:"sort,omitempty"`

	// Filter the resources to be returned based on the associated tags. Specify the parameter as a list of comma separated
	// tags. Returns resources associated with any of the specified tags.
	Tags *string `json:"tags,omitempty"`

	// Filter features by a list of comma separated collections.
	Collections []string `json:"collections,omitempty"`

	// Filter features by a list of comma separated segments.
	Segments []string `json:"segments,omitempty"`

	// Include the associated collections or targeting rules or change request details in the response.
	Include []string `json:"include,omitempty"`

	// The number of records to retrieve. By default, the list operation return the first 10 records. To retrieve different
	// set of records, use `limit` with `offset` to page through the available records.
	Limit *int64 `json:"limit,omitempty"`

	// The number of records to skip. By specifying `offset`, you retrieve a subset of items that starts with the `offset`
	// value. Use `offset` with `limit` to page through the available records.
	Offset *int64 `json:"offset,omitempty"`

	// Searches for the provided keyword and returns the appropriate row with that value. Here the search happens on the
	// '[Name OR Tag]' of the entity.
	Search *string `json:"search,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListFeaturesOptions.Sort property.
// Sort the feature details based on the specified attribute. By default, items are sorted by name.
const (
	ListFeaturesOptions_Sort_CreatedTime = "created_time"
	ListFeaturesOptions_Sort_ID = "id"
	ListFeaturesOptions_Sort_Name = "name"
	ListFeaturesOptions_Sort_UpdatedTime = "updated_time"
)

// Constants associated with the ListFeaturesOptions.Include property.
const (
	ListFeaturesOptions_Include_Collections = "collections"
	ListFeaturesOptions_Include_Rules = "rules"
	ListFeaturesOptions_Include_WorkflowApproval = "workflow_approval"
)

// NewListFeaturesOptions : Instantiate ListFeaturesOptions
func (*AppConfigurationV1) NewListFeaturesOptions(environmentID string) *ListFeaturesOptions {
	return &ListFeaturesOptions{
		EnvironmentID: core.StringPtr(environmentID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *ListFeaturesOptions) SetEnvironmentID(environmentID string) *ListFeaturesOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetExpand : Allow user to set Expand
func (_options *ListFeaturesOptions) SetExpand(expand bool) *ListFeaturesOptions {
	_options.Expand = core.BoolPtr(expand)
	return _options
}

// SetSort : Allow user to set Sort
func (_options *ListFeaturesOptions) SetSort(sort string) *ListFeaturesOptions {
	_options.Sort = core.StringPtr(sort)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *ListFeaturesOptions) SetTags(tags string) *ListFeaturesOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetCollections : Allow user to set Collections
func (_options *ListFeaturesOptions) SetCollections(collections []string) *ListFeaturesOptions {
	_options.Collections = collections
	return _options
}

// SetSegments : Allow user to set Segments
func (_options *ListFeaturesOptions) SetSegments(segments []string) *ListFeaturesOptions {
	_options.Segments = segments
	return _options
}

// SetInclude : Allow user to set Include
func (_options *ListFeaturesOptions) SetInclude(include []string) *ListFeaturesOptions {
	_options.Include = include
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListFeaturesOptions) SetLimit(limit int64) *ListFeaturesOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetOffset : Allow user to set Offset
func (_options *ListFeaturesOptions) SetOffset(offset int64) *ListFeaturesOptions {
	_options.Offset = core.Int64Ptr(offset)
	return _options
}

// SetSearch : Allow user to set Search
func (_options *ListFeaturesOptions) SetSearch(search string) *ListFeaturesOptions {
	_options.Search = core.StringPtr(search)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListFeaturesOptions) SetHeaders(param map[string]string) *ListFeaturesOptions {
	options.Headers = param
	return options
}

// ListGitconfigsOptions : The ListGitconfigs options.
type ListGitconfigsOptions struct {
	// Sort the git configurations details based on the specified attribute. By default, items are sorted by name.
	Sort *string `json:"sort,omitempty"`

	// Filters the response based on the specified collection_id.
	CollectionID *string `json:"collection_id,omitempty"`

	// Filters the response based on the specified environment_id.
	EnvironmentID *string `json:"environment_id,omitempty"`

	// The number of records to retrieve. By default, the list operation return the first 10 records. To retrieve different
	// set of records, use `limit` with `offset` to page through the available records.
	Limit *int64 `json:"limit,omitempty"`

	// The number of records to skip. By specifying `offset`, you retrieve a subset of items that starts with the `offset`
	// value. Use `offset` with `limit` to page through the available records.
	Offset *int64 `json:"offset,omitempty"`

	// Searches for the provided keyword and returns the appropriate row with that value. Here the search happens on the
	// '[Name]' of the entity.
	Search *string `json:"search,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListGitconfigsOptions.Sort property.
// Sort the git configurations details based on the specified attribute. By default, items are sorted by name.
const (
	ListGitconfigsOptions_Sort_CreatedTime = "created_time"
	ListGitconfigsOptions_Sort_ID = "id"
	ListGitconfigsOptions_Sort_Name = "name"
	ListGitconfigsOptions_Sort_UpdatedTime = "updated_time"
)

// NewListGitconfigsOptions : Instantiate ListGitconfigsOptions
func (*AppConfigurationV1) NewListGitconfigsOptions() *ListGitconfigsOptions {
	return &ListGitconfigsOptions{}
}

// SetSort : Allow user to set Sort
func (_options *ListGitconfigsOptions) SetSort(sort string) *ListGitconfigsOptions {
	_options.Sort = core.StringPtr(sort)
	return _options
}

// SetCollectionID : Allow user to set CollectionID
func (_options *ListGitconfigsOptions) SetCollectionID(collectionID string) *ListGitconfigsOptions {
	_options.CollectionID = core.StringPtr(collectionID)
	return _options
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *ListGitconfigsOptions) SetEnvironmentID(environmentID string) *ListGitconfigsOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListGitconfigsOptions) SetLimit(limit int64) *ListGitconfigsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetOffset : Allow user to set Offset
func (_options *ListGitconfigsOptions) SetOffset(offset int64) *ListGitconfigsOptions {
	_options.Offset = core.Int64Ptr(offset)
	return _options
}

// SetSearch : Allow user to set Search
func (_options *ListGitconfigsOptions) SetSearch(search string) *ListGitconfigsOptions {
	_options.Search = core.StringPtr(search)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListGitconfigsOptions) SetHeaders(param map[string]string) *ListGitconfigsOptions {
	options.Headers = param
	return options
}

// ListGuardedRolloutsOptions : The ListGuardedRollouts options.
type ListGuardedRolloutsOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// The number of records to retrieve. By default, the list operation return the first 10 records. To retrieve different
	// set of records, use `limit` with `offset` to page through the available records.
	Limit *int64 `json:"limit,omitempty"`

	// The number of records to skip. By specifying `offset`, you retrieve a subset of items that starts with the `offset`
	// value. Use `offset` with `limit` to page through the available records.
	Offset *int64 `json:"offset,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewListGuardedRolloutsOptions : Instantiate ListGuardedRolloutsOptions
func (*AppConfigurationV1) NewListGuardedRolloutsOptions(environmentID string, featureID string) *ListGuardedRolloutsOptions {
	return &ListGuardedRolloutsOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *ListGuardedRolloutsOptions) SetEnvironmentID(environmentID string) *ListGuardedRolloutsOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *ListGuardedRolloutsOptions) SetFeatureID(featureID string) *ListGuardedRolloutsOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListGuardedRolloutsOptions) SetLimit(limit int64) *ListGuardedRolloutsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetOffset : Allow user to set Offset
func (_options *ListGuardedRolloutsOptions) SetOffset(offset int64) *ListGuardedRolloutsOptions {
	_options.Offset = core.Int64Ptr(offset)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListGuardedRolloutsOptions) SetHeaders(param map[string]string) *ListGuardedRolloutsOptions {
	options.Headers = param
	return options
}

// ListInstanceConfigOptions : The ListInstanceConfig options.
type ListInstanceConfigOptions struct {

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewListInstanceConfigOptions : Instantiate ListInstanceConfigOptions
func (*AppConfigurationV1) NewListInstanceConfigOptions() *ListInstanceConfigOptions {
	return &ListInstanceConfigOptions{}
}

// SetHeaders : Allow user to set Headers
func (options *ListInstanceConfigOptions) SetHeaders(param map[string]string) *ListInstanceConfigOptions {
	options.Headers = param
	return options
}

// ListIntegrationsOptions : The ListIntegrations options.
type ListIntegrationsOptions struct {
	// If set to `true`, returns expanded view of the resource details.
	Expand *bool `json:"expand,omitempty"`

	// The number of records to retrieve. By default, the list operation return the first 10 records. To retrieve different
	// set of records, use `limit` with `offset` to page through the available records.
	Limit *int64 `json:"limit,omitempty"`

	// The number of records to skip. By specifying `offset`, you retrieve a subset of items that starts with the `offset`
	// value. Use `offset` with `limit` to page through the available records.
	Offset *int64 `json:"offset,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewListIntegrationsOptions : Instantiate ListIntegrationsOptions
func (*AppConfigurationV1) NewListIntegrationsOptions() *ListIntegrationsOptions {
	return &ListIntegrationsOptions{}
}

// SetExpand : Allow user to set Expand
func (_options *ListIntegrationsOptions) SetExpand(expand bool) *ListIntegrationsOptions {
	_options.Expand = core.BoolPtr(expand)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListIntegrationsOptions) SetLimit(limit int64) *ListIntegrationsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetOffset : Allow user to set Offset
func (_options *ListIntegrationsOptions) SetOffset(offset int64) *ListIntegrationsOptions {
	_options.Offset = core.Int64Ptr(offset)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListIntegrationsOptions) SetHeaders(param map[string]string) *ListIntegrationsOptions {
	options.Headers = param
	return options
}

// ListMetricsOptions : The ListMetrics options.
type ListMetricsOptions struct {
	// If set to `true`, returns expanded view of the resource details.
	Expand *bool `json:"expand,omitempty"`

	// Include experiments and/or guarded rollouts details in the response.
	Include []string `json:"include,omitempty"`

	// Searches for the provided keyword and returns the appropriate row with that value. Here the search happens on the
	// '[Name]' of the entity.
	Search *string `json:"search,omitempty"`

	// The number of records to retrieve. By default, the list operation return the first 10 records. To retrieve different
	// set of records, use `limit` with `offset` to page through the available records.
	Limit *int64 `json:"limit,omitempty"`

	// The number of records to skip. By specifying `offset`, you retrieve a subset of items that starts with the `offset`
	// value. Use `offset` with `limit` to page through the available records.
	Offset *int64 `json:"offset,omitempty"`

	// Sort the metric details based on the specified attribute. By default, items are sorted by favorite & name.
	Sort *string `json:"sort,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListMetricsOptions.Include property.
const (
	ListMetricsOptions_Include_Experiments = "experiments"
	ListMetricsOptions_Include_GuardedRollouts = "guarded_rollouts"
)

// Constants associated with the ListMetricsOptions.Sort property.
// Sort the metric details based on the specified attribute. By default, items are sorted by favorite & name.
const (
	ListMetricsOptions_Sort_CreatedTime = "created_time"
	ListMetricsOptions_Sort_MetricID = "metric_id"
	ListMetricsOptions_Sort_MetricName = "metric_name"
	ListMetricsOptions_Sort_UpdatedTime = "updated_time"
)

// NewListMetricsOptions : Instantiate ListMetricsOptions
func (*AppConfigurationV1) NewListMetricsOptions() *ListMetricsOptions {
	return &ListMetricsOptions{}
}

// SetExpand : Allow user to set Expand
func (_options *ListMetricsOptions) SetExpand(expand bool) *ListMetricsOptions {
	_options.Expand = core.BoolPtr(expand)
	return _options
}

// SetInclude : Allow user to set Include
func (_options *ListMetricsOptions) SetInclude(include []string) *ListMetricsOptions {
	_options.Include = include
	return _options
}

// SetSearch : Allow user to set Search
func (_options *ListMetricsOptions) SetSearch(search string) *ListMetricsOptions {
	_options.Search = core.StringPtr(search)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListMetricsOptions) SetLimit(limit int64) *ListMetricsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetOffset : Allow user to set Offset
func (_options *ListMetricsOptions) SetOffset(offset int64) *ListMetricsOptions {
	_options.Offset = core.Int64Ptr(offset)
	return _options
}

// SetSort : Allow user to set Sort
func (_options *ListMetricsOptions) SetSort(sort string) *ListMetricsOptions {
	_options.Sort = core.StringPtr(sort)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListMetricsOptions) SetHeaders(param map[string]string) *ListMetricsOptions {
	options.Headers = param
	return options
}

// ListOriginconfigsOptions : The ListOriginconfigs options.
type ListOriginconfigsOptions struct {

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewListOriginconfigsOptions : Instantiate ListOriginconfigsOptions
func (*AppConfigurationV1) NewListOriginconfigsOptions() *ListOriginconfigsOptions {
	return &ListOriginconfigsOptions{}
}

// SetHeaders : Allow user to set Headers
func (options *ListOriginconfigsOptions) SetHeaders(param map[string]string) *ListOriginconfigsOptions {
	options.Headers = param
	return options
}

// ListPropertiesOptions : The ListProperties options.
type ListPropertiesOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// If set to `true`, returns expanded view of the resource details.
	Expand *bool `json:"expand,omitempty"`

	// Sort the property details based on the specified attribute. By default, items are sorted by name.
	Sort *string `json:"sort,omitempty"`

	// Filter the resources to be returned based on the associated tags. Specify the parameter as a list of comma separated
	// tags. Returns resources associated with any of the specified tags.
	Tags *string `json:"tags,omitempty"`

	// Filter properties by a list of comma separated collections.
	Collections []string `json:"collections,omitempty"`

	// Filter properties by a list of comma separated segments.
	Segments []string `json:"segments,omitempty"`

	// Include the associated collections or targeting rules details in the response.
	Include []string `json:"include,omitempty"`

	// The number of records to retrieve. By default, the list operation return the first 10 records. To retrieve different
	// set of records, use `limit` with `offset` to page through the available records.
	Limit *int64 `json:"limit,omitempty"`

	// The number of records to skip. By specifying `offset`, you retrieve a subset of items that starts with the `offset`
	// value. Use `offset` with `limit` to page through the available records.
	Offset *int64 `json:"offset,omitempty"`

	// Searches for the provided keyword and returns the appropriate row with that value. Here the search happens on the
	// '[Name OR Tag]' of the entity.
	Search *string `json:"search,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListPropertiesOptions.Sort property.
// Sort the property details based on the specified attribute. By default, items are sorted by name.
const (
	ListPropertiesOptions_Sort_CreatedTime = "created_time"
	ListPropertiesOptions_Sort_ID = "id"
	ListPropertiesOptions_Sort_Name = "name"
	ListPropertiesOptions_Sort_UpdatedTime = "updated_time"
)

// Constants associated with the ListPropertiesOptions.Include property.
const (
	ListPropertiesOptions_Include_Collections = "collections"
	ListPropertiesOptions_Include_Rules = "rules"
	ListPropertiesOptions_Include_WorkflowApproval = "workflow_approval"
)

// NewListPropertiesOptions : Instantiate ListPropertiesOptions
func (*AppConfigurationV1) NewListPropertiesOptions(environmentID string) *ListPropertiesOptions {
	return &ListPropertiesOptions{
		EnvironmentID: core.StringPtr(environmentID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *ListPropertiesOptions) SetEnvironmentID(environmentID string) *ListPropertiesOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetExpand : Allow user to set Expand
func (_options *ListPropertiesOptions) SetExpand(expand bool) *ListPropertiesOptions {
	_options.Expand = core.BoolPtr(expand)
	return _options
}

// SetSort : Allow user to set Sort
func (_options *ListPropertiesOptions) SetSort(sort string) *ListPropertiesOptions {
	_options.Sort = core.StringPtr(sort)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *ListPropertiesOptions) SetTags(tags string) *ListPropertiesOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetCollections : Allow user to set Collections
func (_options *ListPropertiesOptions) SetCollections(collections []string) *ListPropertiesOptions {
	_options.Collections = collections
	return _options
}

// SetSegments : Allow user to set Segments
func (_options *ListPropertiesOptions) SetSegments(segments []string) *ListPropertiesOptions {
	_options.Segments = segments
	return _options
}

// SetInclude : Allow user to set Include
func (_options *ListPropertiesOptions) SetInclude(include []string) *ListPropertiesOptions {
	_options.Include = include
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListPropertiesOptions) SetLimit(limit int64) *ListPropertiesOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetOffset : Allow user to set Offset
func (_options *ListPropertiesOptions) SetOffset(offset int64) *ListPropertiesOptions {
	_options.Offset = core.Int64Ptr(offset)
	return _options
}

// SetSearch : Allow user to set Search
func (_options *ListPropertiesOptions) SetSearch(search string) *ListPropertiesOptions {
	_options.Search = core.StringPtr(search)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListPropertiesOptions) SetHeaders(param map[string]string) *ListPropertiesOptions {
	options.Headers = param
	return options
}

// ListSegmentsOptions : The ListSegments options.
type ListSegmentsOptions struct {
	// If set to `true`, returns expanded view of the resource details.
	Expand *bool `json:"expand,omitempty"`

	// Sort the segment details based on the specified attribute. By default, items are sorted by name.
	Sort *string `json:"sort,omitempty"`

	// Filter the resources to be returned based on the associated tags. Specify the parameter as a list of comma separated
	// tags. Returns resources associated with any of the specified tags.
	Tags *string `json:"tags,omitempty"`

	// Segment details to include the associated rules in the response.
	Include []string `json:"include,omitempty"`

	// The number of records to retrieve. By default, the list operation return the first 10 records. To retrieve different
	// set of records, use `limit` with `offset` to page through the available records.
	Limit *int64 `json:"limit,omitempty"`

	// The number of records to skip. By specifying `offset`, you retrieve a subset of items that starts with the `offset`
	// value. Use `offset` with `limit` to page through the available records.
	Offset *int64 `json:"offset,omitempty"`

	// Searches for the provided keyword and returns the appropriate row with that value. Here the search happens on the
	// '[Name OR Tag]' of the entity.
	Search *string `json:"search,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListSegmentsOptions.Sort property.
// Sort the segment details based on the specified attribute. By default, items are sorted by name.
const (
	ListSegmentsOptions_Sort_CreatedTime = "created_time"
	ListSegmentsOptions_Sort_ID = "id"
	ListSegmentsOptions_Sort_Name = "name"
	ListSegmentsOptions_Sort_UpdatedTime = "updated_time"
)

// Constants associated with the ListSegmentsOptions.Include property.
const (
	ListSegmentsOptions_Include_Rules = "rules"
	ListSegmentsOptions_Include_WorkflowApproval = "workflow_approval"
)

// NewListSegmentsOptions : Instantiate ListSegmentsOptions
func (*AppConfigurationV1) NewListSegmentsOptions() *ListSegmentsOptions {
	return &ListSegmentsOptions{}
}

// SetExpand : Allow user to set Expand
func (_options *ListSegmentsOptions) SetExpand(expand bool) *ListSegmentsOptions {
	_options.Expand = core.BoolPtr(expand)
	return _options
}

// SetSort : Allow user to set Sort
func (_options *ListSegmentsOptions) SetSort(sort string) *ListSegmentsOptions {
	_options.Sort = core.StringPtr(sort)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *ListSegmentsOptions) SetTags(tags string) *ListSegmentsOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetInclude : Allow user to set Include
func (_options *ListSegmentsOptions) SetInclude(include []string) *ListSegmentsOptions {
	_options.Include = include
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListSegmentsOptions) SetLimit(limit int64) *ListSegmentsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetOffset : Allow user to set Offset
func (_options *ListSegmentsOptions) SetOffset(offset int64) *ListSegmentsOptions {
	_options.Offset = core.Int64Ptr(offset)
	return _options
}

// SetSearch : Allow user to set Search
func (_options *ListSegmentsOptions) SetSearch(search string) *ListSegmentsOptions {
	_options.Search = core.StringPtr(search)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListSegmentsOptions) SetHeaders(param map[string]string) *ListSegmentsOptions {
	options.Headers = param
	return options
}

// ListWorkflowConfigsOptions : The ListWorkflowConfigs options.
type ListWorkflowConfigsOptions struct {
	// Sort the workflow config details based on the specified attribute. By default, items are sorted by name.
	Sort *string `json:"sort,omitempty"`

	// Searches for the provided keyword and returns the appropriate row with that value. Here the search happens on the
	// '[Name]' of the entity.
	Search *string `json:"search,omitempty"`

	// The number of records to retrieve. By default, the list operation return the first 10 records. To retrieve different
	// set of records, use `limit` with `offset` to page through the available records.
	Limit *int64 `json:"limit,omitempty"`

	// The number of records to skip. By specifying `offset`, you retrieve a subset of items that starts with the `offset`
	// value. Use `offset` with `limit` to page through the available records.
	Offset *int64 `json:"offset,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListWorkflowConfigsOptions.Sort property.
// Sort the workflow config details based on the specified attribute. By default, items are sorted by name.
const (
	ListWorkflowConfigsOptions_Sort_CreatedTime = "created_time"
	ListWorkflowConfigsOptions_Sort_Name = "name"
	ListWorkflowConfigsOptions_Sort_UpdatedTime = "updated_time"
	ListWorkflowConfigsOptions_Sort_WorkflowID = "workflow_id"
)

// NewListWorkflowConfigsOptions : Instantiate ListWorkflowConfigsOptions
func (*AppConfigurationV1) NewListWorkflowConfigsOptions() *ListWorkflowConfigsOptions {
	return &ListWorkflowConfigsOptions{}
}

// SetSort : Allow user to set Sort
func (_options *ListWorkflowConfigsOptions) SetSort(sort string) *ListWorkflowConfigsOptions {
	_options.Sort = core.StringPtr(sort)
	return _options
}

// SetSearch : Allow user to set Search
func (_options *ListWorkflowConfigsOptions) SetSearch(search string) *ListWorkflowConfigsOptions {
	_options.Search = core.StringPtr(search)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListWorkflowConfigsOptions) SetLimit(limit int64) *ListWorkflowConfigsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetOffset : Allow user to set Offset
func (_options *ListWorkflowConfigsOptions) SetOffset(offset int64) *ListWorkflowConfigsOptions {
	_options.Offset = core.Int64Ptr(offset)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListWorkflowConfigsOptions) SetHeaders(param map[string]string) *ListWorkflowConfigsOptions {
	options.Headers = param
	return options
}

// Metric : Metric details.
type Metric struct {
	// Metric ID.
	MetricID *string `json:"metric_id" validate:"required"`

	// Metric name.
	MetricName *string `json:"metric_name" validate:"required"`

	// Metric description.
	Description *string `json:"description" validate:"required"`

	// The type of event.
	EventType *string `json:"event_type" validate:"required"`

	// The type of metric.
	MetricType *string `json:"metric_type" validate:"required"`

	// The event key used to record metric data.
	EventKey *string `json:"event_key" validate:"required"`

	// Whether a higher or lower metric value indicates improvement.
	Direction *string `json:"direction" validate:"required"`

	// Whether the metric is marked as favorite.
	IsFavorite *bool `json:"is_favorite" validate:"required"`

	// Creation time of the metric.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Last modified time of the metric.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// The URL of the metric.
	Href *string `json:"href,omitempty"`
}

// Constants associated with the Metric.EventType property.
// The type of event.
const (
	Metric_EventType_Click = "CLICK"
	Metric_EventType_Custom = "CUSTOM"
	Metric_EventType_PageView = "PAGE_VIEW"
)

// Constants associated with the Metric.MetricType property.
// The type of metric.
const (
	Metric_MetricType_Binary = "BINARY"
	Metric_MetricType_Count = "COUNT"
	Metric_MetricType_Numeric = "NUMERIC"
)

// Constants associated with the Metric.Direction property.
// Whether a higher or lower metric value indicates improvement.
const (
	Metric_Direction_Higher = "HIGHER"
	Metric_Direction_Lower = "LOWER"
)

// UnmarshalMetric unmarshals an instance of Metric from the specified map of raw messages.
func UnmarshalMetric(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Metric)
	err = core.UnmarshalPrimitive(m, "metric_id", &obj.MetricID)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "metric_name", &obj.MetricName)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_type", &obj.EventType)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "metric_type", &obj.MetricType)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_key", &obj.EventKey)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_key-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "direction", &obj.Direction)
	if err != nil {
		err = core.SDKErrorf(err, "", "direction-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "is_favorite", &obj.IsFavorite)
	if err != nil {
		err = core.SDKErrorf(err, "", "is_favorite-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// MetricDetail : Detailed representation of a metric.
type MetricDetail struct {
	// Metric ID.
	MetricID *string `json:"metric_id" validate:"required"`

	// Metric name.
	MetricName *string `json:"metric_name" validate:"required"`

	// Metric description.
	Description *string `json:"description" validate:"required"`

	// The type of event.
	EventType *string `json:"event_type,omitempty"`

	// The type of metric.
	MetricType *string `json:"metric_type,omitempty"`

	// The event key used to record metric data.
	EventKey *string `json:"event_key,omitempty"`

	// Whether a higher or lower metric value indicates improvement.
	Direction *string `json:"direction,omitempty"`

	// Whether the metric is marked as favorite.
	IsFavorite *bool `json:"is_favorite,omitempty"`

	// List of experiments that use this metric. Appears only when `include=experiments` is specified.
	Experiments []MetricExperiment `json:"experiments,omitempty"`

	// Total count of experiments that use this metric. Appears only when `include=experiments` is specified.
	ExperimentsCount *int64 `json:"experiments_count,omitempty"`

	// List of guarded rollouts that use this metric. Appears only when `include=guarded_rollouts` is specified.
	GuardedRollouts []MetricGuardedRollout `json:"guarded_rollouts,omitempty"`

	// Total count of guarded rollouts that use this metric. Appears only when `include=guarded_rollouts` is specified.
	GuardedRolloutsCount *int64 `json:"guarded_rollouts_count,omitempty"`

	// Creation time of the metric.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Last modified time of the metric.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// The time the most recent event was received for this metric. Appears only when an event has been recorded.
	LastEventReceivedTime *strfmt.DateTime `json:"last_event_received_time,omitempty"`

	// The URL of the metric.
	Href *string `json:"href,omitempty"`
}

// Constants associated with the MetricDetail.EventType property.
// The type of event.
const (
	MetricDetail_EventType_Click = "CLICK"
	MetricDetail_EventType_Custom = "CUSTOM"
	MetricDetail_EventType_PageView = "PAGE_VIEW"
)

// Constants associated with the MetricDetail.MetricType property.
// The type of metric.
const (
	MetricDetail_MetricType_Binary = "BINARY"
	MetricDetail_MetricType_Count = "COUNT"
	MetricDetail_MetricType_Numeric = "NUMERIC"
)

// Constants associated with the MetricDetail.Direction property.
// Whether a higher or lower metric value indicates improvement.
const (
	MetricDetail_Direction_Higher = "HIGHER"
	MetricDetail_Direction_Lower = "LOWER"
)

// UnmarshalMetricDetail unmarshals an instance of MetricDetail from the specified map of raw messages.
func UnmarshalMetricDetail(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(MetricDetail)
	err = core.UnmarshalPrimitive(m, "metric_id", &obj.MetricID)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "metric_name", &obj.MetricName)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_type", &obj.EventType)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "metric_type", &obj.MetricType)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_key", &obj.EventKey)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_key-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "direction", &obj.Direction)
	if err != nil {
		err = core.SDKErrorf(err, "", "direction-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "is_favorite", &obj.IsFavorite)
	if err != nil {
		err = core.SDKErrorf(err, "", "is_favorite-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "experiments", &obj.Experiments, UnmarshalMetricExperiment)
	if err != nil {
		err = core.SDKErrorf(err, "", "experiments-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "experiments_count", &obj.ExperimentsCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "experiments_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "guarded_rollouts", &obj.GuardedRollouts, UnmarshalMetricGuardedRollout)
	if err != nil {
		err = core.SDKErrorf(err, "", "guarded_rollouts-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "guarded_rollouts_count", &obj.GuardedRolloutsCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "guarded_rollouts_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "last_event_received_time", &obj.LastEventReceivedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "last_event_received_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// MetricExperiment : An experiment referencing the metric.
type MetricExperiment struct {
	// The unique identifier of the experiment.
	ExperimentID *string `json:"experiment_id" validate:"required"`

	// The name of the experiment.
	Name *string `json:"name" validate:"required"`

	// The status of the experiment.
	ExperimentStatus *string `json:"experiment_status" validate:"required"`
}

// Constants associated with the MetricExperiment.ExperimentStatus property.
// The status of the experiment.
const (
	MetricExperiment_ExperimentStatus_Running = "RUNNING"
	MetricExperiment_ExperimentStatus_Stopped = "STOPPED"
)

// UnmarshalMetricExperiment unmarshals an instance of MetricExperiment from the specified map of raw messages.
func UnmarshalMetricExperiment(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(MetricExperiment)
	err = core.UnmarshalPrimitive(m, "experiment_id", &obj.ExperimentID)
	if err != nil {
		err = core.SDKErrorf(err, "", "experiment_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "experiment_status", &obj.ExperimentStatus)
	if err != nil {
		err = core.SDKErrorf(err, "", "experiment_status-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// MetricGuardedRollout : A guarded rollout referencing the metric.
type MetricGuardedRollout struct {
	// The unique identifier of the guarded rollout.
	RolloutID *string `json:"rollout_id" validate:"required"`

	// The current status of the guarded rollout.
	RolloutStatus *string `json:"rollout_status" validate:"required"`

	// The unique identifier of the feature flag.
	FeatureID *string `json:"feature_id" validate:"required"`

	// The name of the feature flag.
	FeatureName *string `json:"feature_name" validate:"required"`

	// The unique identifier of the environment.
	EnvironmentID *string `json:"environment_id" validate:"required"`

	// The name of the environment.
	EnvironmentName *string `json:"environment_name" validate:"required"`
}

// Constants associated with the MetricGuardedRollout.RolloutStatus property.
// The current status of the guarded rollout.
const (
	MetricGuardedRollout_RolloutStatus_Completed = "COMPLETED"
	MetricGuardedRollout_RolloutStatus_InProgress = "IN_PROGRESS"
	MetricGuardedRollout_RolloutStatus_Paused = "PAUSED"
	MetricGuardedRollout_RolloutStatus_RolledBack = "ROLLED_BACK"
	MetricGuardedRollout_RolloutStatus_Stopped = "STOPPED"
)

// UnmarshalMetricGuardedRollout unmarshals an instance of MetricGuardedRollout from the specified map of raw messages.
func UnmarshalMetricGuardedRollout(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(MetricGuardedRollout)
	err = core.UnmarshalPrimitive(m, "rollout_id", &obj.RolloutID)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rollout_status", &obj.RolloutStatus)
	if err != nil {
		err = core.SDKErrorf(err, "", "rollout_status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "feature_id", &obj.FeatureID)
	if err != nil {
		err = core.SDKErrorf(err, "", "feature_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "feature_name", &obj.FeatureName)
	if err != nil {
		err = core.SDKErrorf(err, "", "feature_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "environment_id", &obj.EnvironmentID)
	if err != nil {
		err = core.SDKErrorf(err, "", "environment_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "environment_name", &obj.EnvironmentName)
	if err != nil {
		err = core.SDKErrorf(err, "", "environment_name-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// MetricsList : List of metrics.
type MetricsList struct {
	// Array of metrics.
	Metrics []MetricDetail `json:"metrics" validate:"required"`

	// The number of records that are retrieved in a list.
	Limit *int64 `json:"limit" validate:"required"`

	// The number of records that are skipped in a list.
	Offset *int64 `json:"offset" validate:"required"`

	// The total number of records.
	TotalCount *int64 `json:"total_count" validate:"required"`

	// URL to navigate to the first page of records.
	First *PaginatedListFirst `json:"first" validate:"required"`

	// URL to navigate to the previous list of records.
	Previous *PaginatedListPrevious `json:"previous,omitempty"`

	// URL to navigate to the next list of records.
	Next *PaginatedListNext `json:"next,omitempty"`

	// URL to navigate to the last page of records.
	Last *PaginatedListLast `json:"last" validate:"required"`
}

// UnmarshalMetricsList unmarshals an instance of MetricsList from the specified map of raw messages.
func UnmarshalMetricsList(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(MetricsList)
	err = core.UnmarshalModel(m, "metrics", &obj.Metrics, UnmarshalMetricDetail)
	if err != nil {
		err = core.SDKErrorf(err, "", "metrics-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "offset", &obj.Offset)
	if err != nil {
		err = core.SDKErrorf(err, "", "offset-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_count", &obj.TotalCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPaginatedListFirst)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "previous", &obj.Previous, UnmarshalPaginatedListPrevious)
	if err != nil {
		err = core.SDKErrorf(err, "", "previous-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPaginatedListNext)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "last", &obj.Last, UnmarshalPaginatedListLast)
	if err != nil {
		err = core.SDKErrorf(err, "", "last-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *MetricsList) GetNextOffset() (*int64, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	offset, err := core.GetQueryParam(resp.Next.Href, "offset")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if offset == nil {
		return nil, nil
	}
	var offsetValue int64
	offsetValue, err = strconv.ParseInt(*offset, 10, 64)
	if err != nil {
		err = core.SDKErrorf(err, "", "parse-int-query-error", common.GetComponentInfo())
		return nil, err
	}
	return core.Int64Ptr(offsetValue), nil
}

// OriginConfigList : List of all origin configs.
type OriginConfigList struct {
	// List of allowed origins. Specify the parameter as a list of comma separated origins.
	AllowedOrigins []string `json:"allowed_origins" validate:"required"`

	// Creation time of the origin configs.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Last modified time of the origin configs.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// Origin Config URL.
	Href *string `json:"href,omitempty"`
}

// UnmarshalOriginConfigList unmarshals an instance of OriginConfigList from the specified map of raw messages.
func UnmarshalOriginConfigList(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(OriginConfigList)
	err = core.UnmarshalPrimitive(m, "allowed_origins", &obj.AllowedOrigins)
	if err != nil {
		err = core.SDKErrorf(err, "", "allowed_origins-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// PaginatedListFirst : URL to navigate to the first page of records.
type PaginatedListFirst struct {
	// URL to the page.
	Href *string `json:"href" validate:"required"`
}

// UnmarshalPaginatedListFirst unmarshals an instance of PaginatedListFirst from the specified map of raw messages.
func UnmarshalPaginatedListFirst(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(PaginatedListFirst)
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// PaginatedListLast : URL to navigate to the last page of records.
type PaginatedListLast struct {
	// URL to the page.
	Href *string `json:"href" validate:"required"`
}

// UnmarshalPaginatedListLast unmarshals an instance of PaginatedListLast from the specified map of raw messages.
func UnmarshalPaginatedListLast(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(PaginatedListLast)
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// PaginatedListNext : URL to navigate to the next list of records.
type PaginatedListNext struct {
	// URL to the page.
	Href *string `json:"href" validate:"required"`
}

// UnmarshalPaginatedListNext unmarshals an instance of PaginatedListNext from the specified map of raw messages.
func UnmarshalPaginatedListNext(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(PaginatedListNext)
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// PaginatedListPrevious : URL to navigate to the previous list of records.
type PaginatedListPrevious struct {
	// URL to the page.
	Href *string `json:"href" validate:"required"`
}

// UnmarshalPaginatedListPrevious unmarshals an instance of PaginatedListPrevious from the specified map of raw messages.
func UnmarshalPaginatedListPrevious(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(PaginatedListPrevious)
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// PromoteGitconfigOptions : The PromoteGitconfig options.
type PromoteGitconfigOptions struct {
	// Git Config Id.
	GitConfigID *string `json:"git_config_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewPromoteGitconfigOptions : Instantiate PromoteGitconfigOptions
func (*AppConfigurationV1) NewPromoteGitconfigOptions(gitConfigID string) *PromoteGitconfigOptions {
	return &PromoteGitconfigOptions{
		GitConfigID: core.StringPtr(gitConfigID),
	}
}

// SetGitConfigID : Allow user to set GitConfigID
func (_options *PromoteGitconfigOptions) SetGitConfigID(gitConfigID string) *PromoteGitconfigOptions {
	_options.GitConfigID = core.StringPtr(gitConfigID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *PromoteGitconfigOptions) SetHeaders(param map[string]string) *PromoteGitconfigOptions {
	options.Headers = param
	return options
}

// PromoteRestoreConfigOptions : The PromoteRestoreConfig options.
type PromoteRestoreConfigOptions struct {
	// Git Config Id.
	GitConfigID *string `json:"git_config_id" validate:"required"`

	// Promote configuration to Git or Restore configuration from Git.
	Action *string `json:"action" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the PromoteRestoreConfigOptions.Action property.
// Promote configuration to Git or Restore configuration from Git.
const (
	PromoteRestoreConfigOptions_Action_Promote = "promote"
	PromoteRestoreConfigOptions_Action_Restore = "restore"
)

// NewPromoteRestoreConfigOptions : Instantiate PromoteRestoreConfigOptions
func (*AppConfigurationV1) NewPromoteRestoreConfigOptions(gitConfigID string, action string) *PromoteRestoreConfigOptions {
	return &PromoteRestoreConfigOptions{
		GitConfigID: core.StringPtr(gitConfigID),
		Action: core.StringPtr(action),
	}
}

// SetGitConfigID : Allow user to set GitConfigID
func (_options *PromoteRestoreConfigOptions) SetGitConfigID(gitConfigID string) *PromoteRestoreConfigOptions {
	_options.GitConfigID = core.StringPtr(gitConfigID)
	return _options
}

// SetAction : Allow user to set Action
func (_options *PromoteRestoreConfigOptions) SetAction(action string) *PromoteRestoreConfigOptions {
	_options.Action = core.StringPtr(action)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *PromoteRestoreConfigOptions) SetHeaders(param map[string]string) *PromoteRestoreConfigOptions {
	options.Headers = param
	return options
}

// PropertiesList : List of all properties.
type PropertiesList struct {
	// Array of properties.
	Properties []Property `json:"properties" validate:"required"`

	// The number of records that are retrieved in a list.
	Limit *int64 `json:"limit" validate:"required"`

	// The number of records that are skipped in a list.
	Offset *int64 `json:"offset" validate:"required"`

	// The total number of records.
	TotalCount *int64 `json:"total_count" validate:"required"`

	// URL to navigate to the first page of records.
	First *PaginatedListFirst `json:"first" validate:"required"`

	// URL to navigate to the previous list of records.
	Previous *PaginatedListPrevious `json:"previous,omitempty"`

	// URL to navigate to the next list of records.
	Next *PaginatedListNext `json:"next,omitempty"`

	// URL to navigate to the last page of records.
	Last *PaginatedListLast `json:"last" validate:"required"`
}

// UnmarshalPropertiesList unmarshals an instance of PropertiesList from the specified map of raw messages.
func UnmarshalPropertiesList(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(PropertiesList)
	err = core.UnmarshalModel(m, "properties", &obj.Properties, UnmarshalProperty)
	if err != nil {
		err = core.SDKErrorf(err, "", "properties-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "offset", &obj.Offset)
	if err != nil {
		err = core.SDKErrorf(err, "", "offset-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_count", &obj.TotalCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPaginatedListFirst)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "previous", &obj.Previous, UnmarshalPaginatedListPrevious)
	if err != nil {
		err = core.SDKErrorf(err, "", "previous-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPaginatedListNext)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "last", &obj.Last, UnmarshalPaginatedListLast)
	if err != nil {
		err = core.SDKErrorf(err, "", "last-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *PropertiesList) GetNextOffset() (*int64, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	offset, err := core.GetQueryParam(resp.Next.Href, "offset")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if offset == nil {
		return nil, nil
	}
	var offsetValue int64
	offsetValue, err = strconv.ParseInt(*offset, 10, 64)
	if err != nil {
		err = core.SDKErrorf(err, "", "parse-int-query-error", common.GetComponentInfo())
		return nil, err
	}
	return core.Int64Ptr(offsetValue), nil
}

// Property : Details of the property.
type Property struct {
	// Property name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Property id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	PropertyID *string `json:"property_id" validate:"required"`

	// Property description.
	Description *string `json:"description,omitempty"`

	// Type of the property (BOOLEAN, STRING, NUMERIC, SECRETREF). If `type` is `STRING`, then `format` attribute is
	// required.
	Type *string `json:"type" validate:"required"`

	// Format of the property (TEXT, JSON, YAML) and it is a required attribute when `type` is `STRING`. It is not required
	// for `BOOLEAN`, `NUMERIC` or `SECRETREF` types. This attribute is populated in the response body of `POST, PUT and
	// GET` calls if the type `STRING` is used and not populated for `BOOLEAN`, `NUMERIC` and `SECRETREF` types.
	Format *string `json:"format,omitempty"`

	// Value of the Property. The value can be Boolean, Numeric, SecretRef, String - TEXT, String - JSON, String - YAML as
	// per the `type` and `format` attributes.
	Value interface{} `json:"value" validate:"required"`

	// Tags associated with the property, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Specify the targeting rules that is used to set different property values for different segments.
	SegmentRules []SegmentRule `json:"segment_rules,omitempty"`

	// Denotes if the targeting rules are specified for the property.
	SegmentExists *bool `json:"segment_exists,omitempty"`

	// List of collection id representing the collections that are associated with the specified property.
	Collections []CollectionRef `json:"collections,omitempty"`

	// Creation time of the property.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Last modified time of the property data.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// The last occurrence of the property value evaluation.
	EvaluationTime *strfmt.DateTime `json:"evaluation_time,omitempty"`

	// Property URL.
	Href *string `json:"href,omitempty"`

	// Workflow approval information attached to a resource when it's under approval. This field is only present when
	// workflow is enabled and the resource has an active change request.
	WorkflowApproval *WorkflowApprovalInfo `json:"workflow_approval,omitempty"`
}

// Constants associated with the Property.Type property.
// Type of the property (BOOLEAN, STRING, NUMERIC, SECRETREF). If `type` is `STRING`, then `format` attribute is
// required.
const (
	Property_Type_Boolean = "BOOLEAN"
	Property_Type_Numeric = "NUMERIC"
	Property_Type_Secretref = "SECRETREF"
	Property_Type_String = "STRING"
)

// Constants associated with the Property.Format property.
// Format of the property (TEXT, JSON, YAML) and it is a required attribute when `type` is `STRING`. It is not required
// for `BOOLEAN`, `NUMERIC` or `SECRETREF` types. This attribute is populated in the response body of `POST, PUT and
// GET` calls if the type `STRING` is used and not populated for `BOOLEAN`, `NUMERIC` and `SECRETREF` types.
const (
	Property_Format_JSON = "JSON"
	Property_Format_Text = "TEXT"
	Property_Format_Yaml = "YAML"
)

// NewProperty : Instantiate Property (Generic Model Constructor)
func (*AppConfigurationV1) NewProperty(name string, propertyID string, typeVar string, value interface{}) (_model *Property, err error) {
	_model = &Property{
		Name: core.StringPtr(name),
		PropertyID: core.StringPtr(propertyID),
		Type: core.StringPtr(typeVar),
		Value: value,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalProperty unmarshals an instance of Property from the specified map of raw messages.
func UnmarshalProperty(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Property)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "property_id", &obj.PropertyID)
	if err != nil {
		err = core.SDKErrorf(err, "", "property_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "type", &obj.Type)
	if err != nil {
		err = core.SDKErrorf(err, "", "type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "format", &obj.Format)
	if err != nil {
		err = core.SDKErrorf(err, "", "format-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "value", &obj.Value)
	if err != nil {
		err = core.SDKErrorf(err, "", "value-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "tags", &obj.Tags)
	if err != nil {
		err = core.SDKErrorf(err, "", "tags-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "segment_rules", &obj.SegmentRules, UnmarshalSegmentRule)
	if err != nil {
		err = core.SDKErrorf(err, "", "segment_rules-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "segment_exists", &obj.SegmentExists)
	if err != nil {
		err = core.SDKErrorf(err, "", "segment_exists-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "collections", &obj.Collections, UnmarshalCollectionRef)
	if err != nil {
		err = core.SDKErrorf(err, "", "collections-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "evaluation_time", &obj.EvaluationTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "evaluation_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "workflow_approval", &obj.WorkflowApproval, UnmarshalWorkflowApprovalInfo)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_approval-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// PropertyOutput : Property object.
type PropertyOutput struct {
	// Property id.
	PropertyID *string `json:"property_id" validate:"required"`

	// Property name.
	Name *string `json:"name" validate:"required"`
}

// NewPropertyOutput : Instantiate PropertyOutput (Generic Model Constructor)
func (*AppConfigurationV1) NewPropertyOutput(propertyID string, name string) (_model *PropertyOutput, err error) {
	_model = &PropertyOutput{
		PropertyID: core.StringPtr(propertyID),
		Name: core.StringPtr(name),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalPropertyOutput unmarshals an instance of PropertyOutput from the specified map of raw messages.
func UnmarshalPropertyOutput(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(PropertyOutput)
	err = core.UnmarshalPrimitive(m, "property_id", &obj.PropertyID)
	if err != nil {
		err = core.SDKErrorf(err, "", "property_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ReorderFeatureRules : ReorderFeatureRules struct
// Models which "extend" this model:
// - ReorderFeatureRulesReoderFeatureRulesByMove
// - ReorderFeatureRulesBySwap
type ReorderFeatureRules struct {
	// Rules can be re-ordered either by `swap` or `move`.
	Action *string `json:"action,omitempty"`

	// Rule id which the user want to move.
	RuleID *string `json:"rule_id,omitempty"`

	// specify the target order that the rule must be moved.
	Order *int64 `json:"order,omitempty"`

	// Rule id which the user want to swap.
	SourceRuleID *string `json:"source_rule_id,omitempty"`

	// Rule id which the user want to swap.
	TargetRuleID *string `json:"target_rule_id,omitempty"`
}
func (*ReorderFeatureRules) isaReorderFeatureRules() bool {
	return true
}

type ReorderFeatureRulesIntf interface {
	isaReorderFeatureRules() bool
}

// UnmarshalReorderFeatureRules unmarshals an instance of ReorderFeatureRules from the specified map of raw messages.
func UnmarshalReorderFeatureRules(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ReorderFeatureRules)
	err = core.UnmarshalPrimitive(m, "action", &obj.Action)
	if err != nil {
		err = core.SDKErrorf(err, "", "action-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rule_id", &obj.RuleID)
	if err != nil {
		err = core.SDKErrorf(err, "", "rule_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "order", &obj.Order)
	if err != nil {
		err = core.SDKErrorf(err, "", "order-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "source_rule_id", &obj.SourceRuleID)
	if err != nil {
		err = core.SDKErrorf(err, "", "source_rule_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "target_rule_id", &obj.TargetRuleID)
	if err != nil {
		err = core.SDKErrorf(err, "", "target_rule_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RestoreGitconfigOptions : The RestoreGitconfig options.
type RestoreGitconfigOptions struct {
	// Git Config Id.
	GitConfigID *string `json:"git_config_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewRestoreGitconfigOptions : Instantiate RestoreGitconfigOptions
func (*AppConfigurationV1) NewRestoreGitconfigOptions(gitConfigID string) *RestoreGitconfigOptions {
	return &RestoreGitconfigOptions{
		GitConfigID: core.StringPtr(gitConfigID),
	}
}

// SetGitConfigID : Allow user to set GitConfigID
func (_options *RestoreGitconfigOptions) SetGitConfigID(gitConfigID string) *RestoreGitconfigOptions {
	_options.GitConfigID = core.StringPtr(gitConfigID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *RestoreGitconfigOptions) SetHeaders(param map[string]string) *RestoreGitconfigOptions {
	options.Headers = param
	return options
}

// RolloutConfiguration : Configuration that controls the rollout behaviour for a Progressive or Guarded rollout type.
type RolloutConfiguration struct {
	// A predefined duration preset that sets the overall pace of the rollout. Use `CUSTOM` to define phases manually with
	// explicit `duration` and `duration_type` values on each phase.
	DurationPreset *string `json:"duration_preset" validate:"required"`

	// The UTC date and time at which the rollout should start, in ISO 8601 format.
	StartAt *strfmt.DateTime `json:"start_at,omitempty"`

	// The ordered list of rollout phases. Each phase defines a target percentage and a wait duration before the next phase
	// begins.
	Phases []RolloutPhase `json:"phases" validate:"required"`

	// The current execution status of a rollout. `QUEUED` is the default state when a rollout is configured but not yet
	// started. `RUNNING` indicates the rollout is actively progressing through its phases. `STOPPED` indicates the rollout
	// was manually halted.
	Status *string `json:"status,omitempty"`

	// The metrics monitored during the rollout. Applicable only when `rollout_type` is `GUARDED`; not applicable to
	// `PROGRESSIVE` rollouts. Each `metric_id` must be unique.
	Metrics []RolloutMetric `json:"metrics,omitempty"`
}

// Constants associated with the RolloutConfiguration.DurationPreset property.
// A predefined duration preset that sets the overall pace of the rollout. Use `CUSTOM` to define phases manually with
// explicit `duration` and `duration_type` values on each phase.
const (
	RolloutConfiguration_DurationPreset_Custom = "CUSTOM"
)

// Constants associated with the RolloutConfiguration.Status property.
// The current execution status of a rollout. `QUEUED` is the default state when a rollout is configured but not yet
// started. `RUNNING` indicates the rollout is actively progressing through its phases. `STOPPED` indicates the rollout
// was manually halted.
const (
	RolloutConfiguration_Status_Queued = "QUEUED"
	RolloutConfiguration_Status_Running = "RUNNING"
	RolloutConfiguration_Status_Stopped = "STOPPED"
)

// NewRolloutConfiguration : Instantiate RolloutConfiguration (Generic Model Constructor)
func (*AppConfigurationV1) NewRolloutConfiguration(durationPreset string, phases []RolloutPhase) (_model *RolloutConfiguration, err error) {
	_model = &RolloutConfiguration{
		DurationPreset: core.StringPtr(durationPreset),
		Phases: phases,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalRolloutConfiguration unmarshals an instance of RolloutConfiguration from the specified map of raw messages.
func UnmarshalRolloutConfiguration(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RolloutConfiguration)
	err = core.UnmarshalPrimitive(m, "duration_preset", &obj.DurationPreset)
	if err != nil {
		err = core.SDKErrorf(err, "", "duration_preset-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "start_at", &obj.StartAt)
	if err != nil {
		err = core.SDKErrorf(err, "", "start_at-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "phases", &obj.Phases, UnmarshalRolloutPhase)
	if err != nil {
		err = core.SDKErrorf(err, "", "phases-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "metrics", &obj.Metrics, UnmarshalRolloutMetric)
	if err != nil {
		err = core.SDKErrorf(err, "", "metrics-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RolloutMetric : A metric linked to a Guarded rollout.
type RolloutMetric struct {
	// The unique identifier of the metric.
	MetricID *string `json:"metric_id" validate:"required"`

	// Whether a regression in this metric triggers an automatic rollback.
	AutoRollback *bool `json:"auto_rollback,omitempty"`

	// The display name of the metric.
	MetricName *string `json:"metric_name,omitempty"`

	// Whether a higher or lower metric value indicates improvement.
	Direction *string `json:"direction,omitempty"`

	// The type of metric.
	MetricType *string `json:"metric_type,omitempty"`
}

// Constants associated with the RolloutMetric.Direction property.
// Whether a higher or lower metric value indicates improvement.
const (
	RolloutMetric_Direction_Higher = "HIGHER"
	RolloutMetric_Direction_Lower = "LOWER"
)

// NewRolloutMetric : Instantiate RolloutMetric (Generic Model Constructor)
func (*AppConfigurationV1) NewRolloutMetric(metricID string) (_model *RolloutMetric, err error) {
	_model = &RolloutMetric{
		MetricID: core.StringPtr(metricID),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalRolloutMetric unmarshals an instance of RolloutMetric from the specified map of raw messages.
func UnmarshalRolloutMetric(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RolloutMetric)
	err = core.UnmarshalPrimitive(m, "metric_id", &obj.MetricID)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "auto_rollback", &obj.AutoRollback)
	if err != nil {
		err = core.SDKErrorf(err, "", "auto_rollback-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "metric_name", &obj.MetricName)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "direction", &obj.Direction)
	if err != nil {
		err = core.SDKErrorf(err, "", "direction-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "metric_type", &obj.MetricType)
	if err != nil {
		err = core.SDKErrorf(err, "", "metric_type-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RolloutPhase : Defines a single phase in a Progressive rollout.
type RolloutPhase struct {
	// The rollout percentage target for this phase. Must be an integer between 0 and 100 (inclusive).
	Percentage *int64 `json:"percentage" validate:"required"`

	// The length of time to wait before advancing to the next phase.
	Duration *int64 `json:"duration,omitempty"`

	// The unit of time for the `duration` field.
	DurationType *string `json:"duration_type,omitempty"`
}

// Constants associated with the RolloutPhase.DurationType property.
// The unit of time for the `duration` field.
const (
	RolloutPhase_DurationType_Days = "days"
	RolloutPhase_DurationType_Hours = "hours"
	RolloutPhase_DurationType_Minutes = "minutes"
)

// NewRolloutPhase : Instantiate RolloutPhase (Generic Model Constructor)
func (*AppConfigurationV1) NewRolloutPhase(percentage int64) (_model *RolloutPhase, err error) {
	_model = &RolloutPhase{
		Percentage: core.Int64Ptr(percentage),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalRolloutPhase unmarshals an instance of RolloutPhase from the specified map of raw messages.
func UnmarshalRolloutPhase(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RolloutPhase)
	err = core.UnmarshalPrimitive(m, "percentage", &obj.Percentage)
	if err != nil {
		err = core.SDKErrorf(err, "", "percentage-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "duration", &obj.Duration)
	if err != nil {
		err = core.SDKErrorf(err, "", "duration-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "duration_type", &obj.DurationType)
	if err != nil {
		err = core.SDKErrorf(err, "", "duration_type-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RolloutRule : Identifies which rule of the feature flag is currently under a Progressive rollout. Only one rule among set-of-rules
// can be under rollout at a time.
type RolloutRule struct {
	// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
	// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
	Type *string `json:"type" validate:"required"`

	// The identifier of the rule that is currently under rollout.
	RuleID *string `json:"rule_id" validate:"required"`
}

// Constants associated with the RolloutRule.Type property.
// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
const (
	RolloutRule_Type_Guarded = "GUARDED"
	RolloutRule_Type_Manual = "MANUAL"
	RolloutRule_Type_Progressive = "PROGRESSIVE"
)

// UnmarshalRolloutRule unmarshals an instance of RolloutRule from the specified map of raw messages.
func UnmarshalRolloutRule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RolloutRule)
	err = core.UnmarshalPrimitive(m, "type", &obj.Type)
	if err != nil {
		err = core.SDKErrorf(err, "", "type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rule_id", &obj.RuleID)
	if err != nil {
		err = core.SDKErrorf(err, "", "rule_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Rule : Rule is used to determine if the entity belongs to the segment during feature / property evaluation.
type Rule struct {
	// Attribute name.
	AttributeName *string `json:"attribute_name" validate:"required"`

	// Operator to be used for the evaluation if the entity belongs to the segment.
	Operator *string `json:"operator" validate:"required"`

	// List of values. Entities matching any of the given values will be considered to belong to the segment.
	Values []string `json:"values" validate:"required"`
}

// Constants associated with the Rule.Operator property.
// Operator to be used for the evaluation if the entity belongs to the segment.
const (
	Rule_Operator_Contains = "contains"
	Rule_Operator_Endswith = "endsWith"
	Rule_Operator_Greaterthan = "greaterThan"
	Rule_Operator_Greaterthanequals = "greaterThanEquals"
	Rule_Operator_Is = "is"
	Rule_Operator_Isnot = "isNot"
	Rule_Operator_Lesserthan = "lesserThan"
	Rule_Operator_Lesserthanequals = "lesserThanEquals"
	Rule_Operator_Notcontains = "notContains"
	Rule_Operator_Notendswith = "notEndsWith"
	Rule_Operator_Notstartswith = "notStartsWith"
	Rule_Operator_Startswith = "startsWith"
)

// NewRule : Instantiate Rule (Generic Model Constructor)
func (*AppConfigurationV1) NewRule(attributeName string, operator string, values []string) (_model *Rule, err error) {
	_model = &Rule{
		AttributeName: core.StringPtr(attributeName),
		Operator: core.StringPtr(operator),
		Values: values,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalRule unmarshals an instance of Rule from the specified map of raw messages.
func UnmarshalRule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Rule)
	err = core.UnmarshalPrimitive(m, "attribute_name", &obj.AttributeName)
	if err != nil {
		err = core.SDKErrorf(err, "", "attribute_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "operator", &obj.Operator)
	if err != nil {
		err = core.SDKErrorf(err, "", "operator-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "values", &obj.Values)
	if err != nil {
		err = core.SDKErrorf(err, "", "values-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Segment : Details of the segment.
type Segment struct {
	// Segment name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name" validate:"required"`

	// Segment id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	SegmentID *string `json:"segment_id" validate:"required"`

	// Segment description.
	Description *string `json:"description,omitempty"`

	// Tags associated with the segments, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// List of rules that determine if the entity belongs to the segment during feature / property evaluation. An entity is
	// identified by an unique identifier and the attributes that it defines. Any feature flag and property value
	// evaluation is performed in the context of an entity when it is targeted to segments.
	Rules []Rule `json:"rules" validate:"required"`

	// Creation time of the segment.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Last modified time of the segment data.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// Segment URL.
	Href *string `json:"href,omitempty"`

	// List of Features associated with the segment.
	Features []FeatureOutput `json:"features,omitempty"`

	// List of properties associated with the segment.
	Properties []PropertyOutput `json:"properties,omitempty"`

	// Workflow approval information attached to a resource when it's under approval. This field is only present when
	// workflow is enabled and the resource has an active change request.
	WorkflowApproval *WorkflowApprovalInfo `json:"workflow_approval,omitempty"`
}

// NewSegment : Instantiate Segment (Generic Model Constructor)
func (*AppConfigurationV1) NewSegment(name string, segmentID string, rules []Rule) (_model *Segment, err error) {
	_model = &Segment{
		Name: core.StringPtr(name),
		SegmentID: core.StringPtr(segmentID),
		Rules: rules,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalSegment unmarshals an instance of Segment from the specified map of raw messages.
func UnmarshalSegment(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Segment)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "segment_id", &obj.SegmentID)
	if err != nil {
		err = core.SDKErrorf(err, "", "segment_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "tags", &obj.Tags)
	if err != nil {
		err = core.SDKErrorf(err, "", "tags-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "rules", &obj.Rules, UnmarshalRule)
	if err != nil {
		err = core.SDKErrorf(err, "", "rules-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "features", &obj.Features, UnmarshalFeatureOutput)
	if err != nil {
		err = core.SDKErrorf(err, "", "features-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "properties", &obj.Properties, UnmarshalPropertyOutput)
	if err != nil {
		err = core.SDKErrorf(err, "", "properties-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "workflow_approval", &obj.WorkflowApproval, UnmarshalWorkflowApprovalInfo)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_approval-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// SegmentRule : SegmentRule struct
type SegmentRule struct {
	// The list of targeted segments.
	Rules []TargetSegments `json:"rules" validate:"required"`

	// Value to be used for evaluation for this rule. The value can be Boolean, SecretRef, String - TEXT , String - JSON ,
	// String - YAML or a Numeric value as per the `type` and `format` attributes.
	Value interface{} `json:"value" validate:"required"`

	// Order of the rule, used during evaluation. The evaluation is performed in the order defined and the value associated
	// with the first matching rule is used for evaluation.
	Order *int64 `json:"order" validate:"required"`
}

// NewSegmentRule : Instantiate SegmentRule (Generic Model Constructor)
func (*AppConfigurationV1) NewSegmentRule(rules []TargetSegments, value interface{}, order int64) (_model *SegmentRule, err error) {
	_model = &SegmentRule{
		Rules: rules,
		Value: value,
		Order: core.Int64Ptr(order),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalSegmentRule unmarshals an instance of SegmentRule from the specified map of raw messages.
func UnmarshalSegmentRule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(SegmentRule)
	err = core.UnmarshalModel(m, "rules", &obj.Rules, UnmarshalTargetSegments)
	if err != nil {
		err = core.SDKErrorf(err, "", "rules-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "value", &obj.Value)
	if err != nil {
		err = core.SDKErrorf(err, "", "value-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "order", &obj.Order)
	if err != nil {
		err = core.SDKErrorf(err, "", "order-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// SegmentsList : List of all segments.
type SegmentsList struct {
	// Array of Segments.
	Segments []Segment `json:"segments" validate:"required"`

	// The number of records that are retrieved in a list.
	Limit *int64 `json:"limit" validate:"required"`

	// The number of records that are skipped in a list.
	Offset *int64 `json:"offset" validate:"required"`

	// The total number of records.
	TotalCount *int64 `json:"total_count" validate:"required"`

	// URL to navigate to the first page of records.
	First *PaginatedListFirst `json:"first" validate:"required"`

	// URL to navigate to the previous list of records.
	Previous *PaginatedListPrevious `json:"previous,omitempty"`

	// URL to navigate to the next list of records.
	Next *PaginatedListNext `json:"next,omitempty"`

	// URL to navigate to the last page of records.
	Last *PaginatedListLast `json:"last" validate:"required"`
}

// UnmarshalSegmentsList unmarshals an instance of SegmentsList from the specified map of raw messages.
func UnmarshalSegmentsList(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(SegmentsList)
	err = core.UnmarshalModel(m, "segments", &obj.Segments, UnmarshalSegment)
	if err != nil {
		err = core.SDKErrorf(err, "", "segments-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "offset", &obj.Offset)
	if err != nil {
		err = core.SDKErrorf(err, "", "offset-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_count", &obj.TotalCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPaginatedListFirst)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "previous", &obj.Previous, UnmarshalPaginatedListPrevious)
	if err != nil {
		err = core.SDKErrorf(err, "", "previous-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPaginatedListNext)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "last", &obj.Last, UnmarshalPaginatedListLast)
	if err != nil {
		err = core.SDKErrorf(err, "", "last-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *SegmentsList) GetNextOffset() (*int64, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	offset, err := core.GetQueryParam(resp.Next.Href, "offset")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if offset == nil {
		return nil, nil
	}
	var offsetValue int64
	offsetValue, err = strconv.ParseInt(*offset, 10, 64)
	if err != nil {
		err = core.SDKErrorf(err, "", "parse-int-query-error", common.GetComponentInfo())
		return nil, err
	}
	return core.Int64Ptr(offsetValue), nil
}

// SetMetricFavoriteOptions : The SetMetricFavorite options.
type SetMetricFavoriteOptions struct {
	// Metric ID.
	MetricID *string `json:"metric_id" validate:"required,ne="`

	// Whether the metric is marked as favorite.
	IsFavorite *bool `json:"is_favorite" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewSetMetricFavoriteOptions : Instantiate SetMetricFavoriteOptions
func (*AppConfigurationV1) NewSetMetricFavoriteOptions(metricID string, isFavorite bool) *SetMetricFavoriteOptions {
	return &SetMetricFavoriteOptions{
		MetricID: core.StringPtr(metricID),
		IsFavorite: core.BoolPtr(isFavorite),
	}
}

// SetMetricID : Allow user to set MetricID
func (_options *SetMetricFavoriteOptions) SetMetricID(metricID string) *SetMetricFavoriteOptions {
	_options.MetricID = core.StringPtr(metricID)
	return _options
}

// SetIsFavorite : Allow user to set IsFavorite
func (_options *SetMetricFavoriteOptions) SetIsFavorite(isFavorite bool) *SetMetricFavoriteOptions {
	_options.IsFavorite = core.BoolPtr(isFavorite)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *SetMetricFavoriteOptions) SetHeaders(param map[string]string) *SetMetricFavoriteOptions {
	options.Headers = param
	return options
}

// SnapshotOutput : Snapshot object.
type SnapshotOutput struct {
	// Git Config id.
	GitConfigID *string `json:"git_config_id" validate:"required"`

	// Git Config name.
	Name *string `json:"name" validate:"required"`
}

// NewSnapshotOutput : Instantiate SnapshotOutput (Generic Model Constructor)
func (*AppConfigurationV1) NewSnapshotOutput(gitConfigID string, name string) (_model *SnapshotOutput, err error) {
	_model = &SnapshotOutput{
		GitConfigID: core.StringPtr(gitConfigID),
		Name: core.StringPtr(name),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalSnapshotOutput unmarshals an instance of SnapshotOutput from the specified map of raw messages.
func UnmarshalSnapshotOutput(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(SnapshotOutput)
	err = core.UnmarshalPrimitive(m, "git_config_id", &obj.GitConfigID)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_config_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// StopFeatureRolloutOptions : The StopFeatureRollout options.
type StopFeatureRolloutOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// The rollout control action to perform. `stop` is supported for both Progressive and Guarded rollouts. `continue`,
	// `rollout` and `rollback` are supported only for Guarded rollouts.
	Action *string `json:"action" validate:"required"`

	// The percentage at which the rollout should be stopped. Required only when `action` is `stop`; not applicable to the
	// `continue`, `rollout` and `rollback` actions. Must be an integer between 0 and 100 (inclusive).
	RolloutPercentage *int64 `json:"rollout_percentage,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the StopFeatureRolloutOptions.Action property.
// The rollout control action to perform. `stop` is supported for both Progressive and Guarded rollouts. `continue`,
// `rollout` and `rollback` are supported only for Guarded rollouts.
const (
	StopFeatureRolloutOptions_Action_Continue = "continue"
	StopFeatureRolloutOptions_Action_Rollback = "rollback"
	StopFeatureRolloutOptions_Action_Rollout = "rollout"
	StopFeatureRolloutOptions_Action_Stop = "stop"
)

// NewStopFeatureRolloutOptions : Instantiate StopFeatureRolloutOptions
func (*AppConfigurationV1) NewStopFeatureRolloutOptions(environmentID string, featureID string, action string) *StopFeatureRolloutOptions {
	return &StopFeatureRolloutOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
		Action: core.StringPtr(action),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *StopFeatureRolloutOptions) SetEnvironmentID(environmentID string) *StopFeatureRolloutOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *StopFeatureRolloutOptions) SetFeatureID(featureID string) *StopFeatureRolloutOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetAction : Allow user to set Action
func (_options *StopFeatureRolloutOptions) SetAction(action string) *StopFeatureRolloutOptions {
	_options.Action = core.StringPtr(action)
	return _options
}

// SetRolloutPercentage : Allow user to set RolloutPercentage
func (_options *StopFeatureRolloutOptions) SetRolloutPercentage(rolloutPercentage int64) *StopFeatureRolloutOptions {
	_options.RolloutPercentage = core.Int64Ptr(rolloutPercentage)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *StopFeatureRolloutOptions) SetHeaders(param map[string]string) *StopFeatureRolloutOptions {
	options.Headers = param
	return options
}

// StopFeatureRuleRolloutOptions : The StopFeatureRuleRollout options.
type StopFeatureRuleRolloutOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// rule id.
	RuleID *string `json:"rule_id" validate:"required,ne="`

	// The rollout control action to perform. `stop` is supported for both Progressive and Guarded rollouts. `continue`,
	// `rollout` and `rollback` are supported only for Guarded rollouts.
	Action *string `json:"action" validate:"required"`

	// The percentage at which the rollout should be stopped. Required only when `action` is `stop`; not applicable to the
	// `continue`, `rollout` and `rollback` actions. Must be an integer between 0 and 100 (inclusive).
	RolloutPercentage *int64 `json:"rollout_percentage,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the StopFeatureRuleRolloutOptions.Action property.
// The rollout control action to perform. `stop` is supported for both Progressive and Guarded rollouts. `continue`,
// `rollout` and `rollback` are supported only for Guarded rollouts.
const (
	StopFeatureRuleRolloutOptions_Action_Continue = "continue"
	StopFeatureRuleRolloutOptions_Action_Rollback = "rollback"
	StopFeatureRuleRolloutOptions_Action_Rollout = "rollout"
	StopFeatureRuleRolloutOptions_Action_Stop = "stop"
)

// NewStopFeatureRuleRolloutOptions : Instantiate StopFeatureRuleRolloutOptions
func (*AppConfigurationV1) NewStopFeatureRuleRolloutOptions(environmentID string, featureID string, ruleID string, action string) *StopFeatureRuleRolloutOptions {
	return &StopFeatureRuleRolloutOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
		RuleID: core.StringPtr(ruleID),
		Action: core.StringPtr(action),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *StopFeatureRuleRolloutOptions) SetEnvironmentID(environmentID string) *StopFeatureRuleRolloutOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *StopFeatureRuleRolloutOptions) SetFeatureID(featureID string) *StopFeatureRuleRolloutOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetRuleID : Allow user to set RuleID
func (_options *StopFeatureRuleRolloutOptions) SetRuleID(ruleID string) *StopFeatureRuleRolloutOptions {
	_options.RuleID = core.StringPtr(ruleID)
	return _options
}

// SetAction : Allow user to set Action
func (_options *StopFeatureRuleRolloutOptions) SetAction(action string) *StopFeatureRuleRolloutOptions {
	_options.Action = core.StringPtr(action)
	return _options
}

// SetRolloutPercentage : Allow user to set RolloutPercentage
func (_options *StopFeatureRuleRolloutOptions) SetRolloutPercentage(rolloutPercentage int64) *StopFeatureRuleRolloutOptions {
	_options.RolloutPercentage = core.Int64Ptr(rolloutPercentage)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *StopFeatureRuleRolloutOptions) SetHeaders(param map[string]string) *StopFeatureRuleRolloutOptions {
	options.Headers = param
	return options
}

// TargetSegments : TargetSegments struct
type TargetSegments struct {
	// List of segment ids that are used for targeting using the rule.
	Segments []string `json:"segments" validate:"required"`
}

// NewTargetSegments : Instantiate TargetSegments (Generic Model Constructor)
func (*AppConfigurationV1) NewTargetSegments(segments []string) (_model *TargetSegments, err error) {
	_model = &TargetSegments{
		Segments: segments,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalTargetSegments unmarshals an instance of TargetSegments from the specified map of raw messages.
func UnmarshalTargetSegments(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(TargetSegments)
	err = core.UnmarshalPrimitive(m, "segments", &obj.Segments)
	if err != nil {
		err = core.SDKErrorf(err, "", "segments-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// TestWorkflowConfigOptions : The TestWorkflowConfig options.
type TestWorkflowConfigOptions struct {
	// id of workflow configuration.
	WorkflowConfigID *string `json:"workflow_config_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewTestWorkflowConfigOptions : Instantiate TestWorkflowConfigOptions
func (*AppConfigurationV1) NewTestWorkflowConfigOptions(workflowConfigID string) *TestWorkflowConfigOptions {
	return &TestWorkflowConfigOptions{
		WorkflowConfigID: core.StringPtr(workflowConfigID),
	}
}

// SetWorkflowConfigID : Allow user to set WorkflowConfigID
func (_options *TestWorkflowConfigOptions) SetWorkflowConfigID(workflowConfigID string) *TestWorkflowConfigOptions {
	_options.WorkflowConfigID = core.StringPtr(workflowConfigID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *TestWorkflowConfigOptions) SetHeaders(param map[string]string) *TestWorkflowConfigOptions {
	options.Headers = param
	return options
}

// ToggleFeatureOptions : The ToggleFeature options.
type ToggleFeatureOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// The state of the feature flag.
	Enabled *bool `json:"enabled" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewToggleFeatureOptions : Instantiate ToggleFeatureOptions
func (*AppConfigurationV1) NewToggleFeatureOptions(environmentID string, featureID string, enabled bool) *ToggleFeatureOptions {
	return &ToggleFeatureOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
		Enabled: core.BoolPtr(enabled),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *ToggleFeatureOptions) SetEnvironmentID(environmentID string) *ToggleFeatureOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *ToggleFeatureOptions) SetFeatureID(featureID string) *ToggleFeatureOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetEnabled : Allow user to set Enabled
func (_options *ToggleFeatureOptions) SetEnabled(enabled bool) *ToggleFeatureOptions {
	_options.Enabled = core.BoolPtr(enabled)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ToggleFeatureOptions) SetHeaders(param map[string]string) *ToggleFeatureOptions {
	options.Headers = param
	return options
}

// ToggleWorkflowConfigOptions : The ToggleWorkflowConfig options.
type ToggleWorkflowConfigOptions struct {
	// id of workflow configuration.
	WorkflowConfigID *string `json:"workflow_config_id" validate:"required,ne="`

	// The state of the approval workflow.
	Enabled *bool `json:"enabled" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewToggleWorkflowConfigOptions : Instantiate ToggleWorkflowConfigOptions
func (*AppConfigurationV1) NewToggleWorkflowConfigOptions(workflowConfigID string, enabled bool) *ToggleWorkflowConfigOptions {
	return &ToggleWorkflowConfigOptions{
		WorkflowConfigID: core.StringPtr(workflowConfigID),
		Enabled: core.BoolPtr(enabled),
	}
}

// SetWorkflowConfigID : Allow user to set WorkflowConfigID
func (_options *ToggleWorkflowConfigOptions) SetWorkflowConfigID(workflowConfigID string) *ToggleWorkflowConfigOptions {
	_options.WorkflowConfigID = core.StringPtr(workflowConfigID)
	return _options
}

// SetEnabled : Allow user to set Enabled
func (_options *ToggleWorkflowConfigOptions) SetEnabled(enabled bool) *ToggleWorkflowConfigOptions {
	_options.Enabled = core.BoolPtr(enabled)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ToggleWorkflowConfigOptions) SetHeaders(param map[string]string) *ToggleWorkflowConfigOptions {
	options.Headers = param
	return options
}

// UpdateCollectionOptions : The UpdateCollection options.
type UpdateCollectionOptions struct {
	// Collection Id of the collection.
	CollectionID *string `json:"collection_id" validate:"required,ne="`

	// Collection name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name,omitempty"`

	// Description of the collection.
	Description *string `json:"description,omitempty"`

	// Tags associated with the collection, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewUpdateCollectionOptions : Instantiate UpdateCollectionOptions
func (*AppConfigurationV1) NewUpdateCollectionOptions(collectionID string) *UpdateCollectionOptions {
	return &UpdateCollectionOptions{
		CollectionID: core.StringPtr(collectionID),
	}
}

// SetCollectionID : Allow user to set CollectionID
func (_options *UpdateCollectionOptions) SetCollectionID(collectionID string) *UpdateCollectionOptions {
	_options.CollectionID = core.StringPtr(collectionID)
	return _options
}

// SetName : Allow user to set Name
func (_options *UpdateCollectionOptions) SetName(name string) *UpdateCollectionOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *UpdateCollectionOptions) SetDescription(description string) *UpdateCollectionOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *UpdateCollectionOptions) SetTags(tags string) *UpdateCollectionOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateCollectionOptions) SetHeaders(param map[string]string) *UpdateCollectionOptions {
	options.Headers = param
	return options
}

// UpdateEnvironmentOptions : The UpdateEnvironment options.
type UpdateEnvironmentOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Environment name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name,omitempty"`

	// Environment description.
	Description *string `json:"description,omitempty"`

	// Tags associated with the environment, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Color code to distinguish the environment. The Hex code for the color. For example `#FF0000` for `red`.
	ColorCode *string `json:"color_code,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewUpdateEnvironmentOptions : Instantiate UpdateEnvironmentOptions
func (*AppConfigurationV1) NewUpdateEnvironmentOptions(environmentID string) *UpdateEnvironmentOptions {
	return &UpdateEnvironmentOptions{
		EnvironmentID: core.StringPtr(environmentID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *UpdateEnvironmentOptions) SetEnvironmentID(environmentID string) *UpdateEnvironmentOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetName : Allow user to set Name
func (_options *UpdateEnvironmentOptions) SetName(name string) *UpdateEnvironmentOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *UpdateEnvironmentOptions) SetDescription(description string) *UpdateEnvironmentOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *UpdateEnvironmentOptions) SetTags(tags string) *UpdateEnvironmentOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetColorCode : Allow user to set ColorCode
func (_options *UpdateEnvironmentOptions) SetColorCode(colorCode string) *UpdateEnvironmentOptions {
	_options.ColorCode = core.StringPtr(colorCode)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateEnvironmentOptions) SetHeaders(param map[string]string) *UpdateEnvironmentOptions {
	options.Headers = param
	return options
}

// UpdateFeatureOptions : The UpdateFeature options.
type UpdateFeatureOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// Feature name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name,omitempty"`

	// Feature description.
	Description *string `json:"description,omitempty"`

	// Value of the feature when it is enabled. The value can be Boolean, Numeric, String - TEXT, String - JSON, String -
	// YAML value as per the `type` and `format` attributes.
	EnabledValue interface{} `json:"enabled_value,omitempty"`

	// Value of the feature when it is disabled. The value can be Boolean, Numeric, String - TEXT, String - JSON, String -
	// YAML value as per the `type` and `format` attributes.
	DisabledValue interface{} `json:"disabled_value,omitempty"`

	// The state of the feature flag.
	Enabled *bool `json:"enabled,omitempty"`

	// Rollout percentage associated with feature flag. Supported only for Lite and Enterprise plans.
	RolloutPercentage *int64 `json:"rollout_percentage,omitempty"`

	// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
	// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
	RolloutType *string `json:"rollout_type,omitempty"`

	// Configuration that controls the rollout behaviour for a Progressive or Guarded rollout type.
	RolloutConfiguration *RolloutConfiguration `json:"rollout_configuration,omitempty"`

	// Tags associated with the feature, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// DEPRECATED: This field is deprecated and will be removed. Use rules api to manage rules. This used to Specify the
	// targeting rules that is used to set different feature flag values for different segments.
	// Deprecated: this field is deprecated and may be removed in a future release.
	SegmentRules []FeatureSegmentRule `json:"segment_rules,omitempty"`

	// List of collection id representing the collections that are associated with the specified property.
	Collections []CollectionUpdateRef `json:"collections,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the UpdateFeatureOptions.RolloutType property.
// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
const (
	UpdateFeatureOptions_RolloutType_Guarded = "GUARDED"
	UpdateFeatureOptions_RolloutType_Manual = "MANUAL"
	UpdateFeatureOptions_RolloutType_Progressive = "PROGRESSIVE"
)

// NewUpdateFeatureOptions : Instantiate UpdateFeatureOptions
func (*AppConfigurationV1) NewUpdateFeatureOptions(environmentID string, featureID string) *UpdateFeatureOptions {
	return &UpdateFeatureOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *UpdateFeatureOptions) SetEnvironmentID(environmentID string) *UpdateFeatureOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *UpdateFeatureOptions) SetFeatureID(featureID string) *UpdateFeatureOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetName : Allow user to set Name
func (_options *UpdateFeatureOptions) SetName(name string) *UpdateFeatureOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *UpdateFeatureOptions) SetDescription(description string) *UpdateFeatureOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetEnabledValue : Allow user to set EnabledValue
func (_options *UpdateFeatureOptions) SetEnabledValue(enabledValue interface{}) *UpdateFeatureOptions {
	_options.EnabledValue = enabledValue
	return _options
}

// SetDisabledValue : Allow user to set DisabledValue
func (_options *UpdateFeatureOptions) SetDisabledValue(disabledValue interface{}) *UpdateFeatureOptions {
	_options.DisabledValue = disabledValue
	return _options
}

// SetEnabled : Allow user to set Enabled
func (_options *UpdateFeatureOptions) SetEnabled(enabled bool) *UpdateFeatureOptions {
	_options.Enabled = core.BoolPtr(enabled)
	return _options
}

// SetRolloutPercentage : Allow user to set RolloutPercentage
func (_options *UpdateFeatureOptions) SetRolloutPercentage(rolloutPercentage int64) *UpdateFeatureOptions {
	_options.RolloutPercentage = core.Int64Ptr(rolloutPercentage)
	return _options
}

// SetRolloutType : Allow user to set RolloutType
func (_options *UpdateFeatureOptions) SetRolloutType(rolloutType string) *UpdateFeatureOptions {
	_options.RolloutType = core.StringPtr(rolloutType)
	return _options
}

// SetRolloutConfiguration : Allow user to set RolloutConfiguration
func (_options *UpdateFeatureOptions) SetRolloutConfiguration(rolloutConfiguration *RolloutConfiguration) *UpdateFeatureOptions {
	_options.RolloutConfiguration = rolloutConfiguration
	return _options
}

// SetTags : Allow user to set Tags
func (_options *UpdateFeatureOptions) SetTags(tags string) *UpdateFeatureOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetSegmentRules : Allow user to set SegmentRules
// Deprecated: this method is deprecated and may be removed in a future release.
func (_options *UpdateFeatureOptions) SetSegmentRules(segmentRules []FeatureSegmentRule) *UpdateFeatureOptions {
	_options.SegmentRules = segmentRules
	return _options
}

// SetCollections : Allow user to set Collections
func (_options *UpdateFeatureOptions) SetCollections(collections []CollectionUpdateRef) *UpdateFeatureOptions {
	_options.Collections = collections
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateFeatureOptions) SetHeaders(param map[string]string) *UpdateFeatureOptions {
	options.Headers = param
	return options
}

// UpdateFeatureRuleOptions : The UpdateFeatureRule options.
type UpdateFeatureRuleOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// rule id.
	RuleID *string `json:"rule_id" validate:"required,ne="`

	// The list of targeted segments.
	Rules []TargetSegments `json:"rules,omitempty"`

	// Value to be used for evaluation for this rule. The value can be Boolean, SecretRef, String - TEXT , String - JSON ,
	// String - YAML or a Numeric value as per the `type` and `format` attributes.
	Value interface{} `json:"value,omitempty"`

	// Name assigned to a particular rule.
	RuleName *string `json:"rule_name,omitempty"`

	// Rollout percentage associated with feature flag. Supported only for Lite and Enterprise plans.
	RolloutPercentage *int64 `json:"rollout_percentage,omitempty"`

	// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
	// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
	RolloutType *string `json:"rollout_type,omitempty"`

	// Configuration that controls the rollout behaviour for a Progressive or Guarded rollout type.
	RolloutConfiguration *RolloutConfiguration `json:"rollout_configuration,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the UpdateFeatureRuleOptions.RolloutType property.
// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
const (
	UpdateFeatureRuleOptions_RolloutType_Guarded = "GUARDED"
	UpdateFeatureRuleOptions_RolloutType_Manual = "MANUAL"
	UpdateFeatureRuleOptions_RolloutType_Progressive = "PROGRESSIVE"
)

// NewUpdateFeatureRuleOptions : Instantiate UpdateFeatureRuleOptions
func (*AppConfigurationV1) NewUpdateFeatureRuleOptions(environmentID string, featureID string, ruleID string) *UpdateFeatureRuleOptions {
	return &UpdateFeatureRuleOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
		RuleID: core.StringPtr(ruleID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *UpdateFeatureRuleOptions) SetEnvironmentID(environmentID string) *UpdateFeatureRuleOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *UpdateFeatureRuleOptions) SetFeatureID(featureID string) *UpdateFeatureRuleOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetRuleID : Allow user to set RuleID
func (_options *UpdateFeatureRuleOptions) SetRuleID(ruleID string) *UpdateFeatureRuleOptions {
	_options.RuleID = core.StringPtr(ruleID)
	return _options
}

// SetRules : Allow user to set Rules
func (_options *UpdateFeatureRuleOptions) SetRules(rules []TargetSegments) *UpdateFeatureRuleOptions {
	_options.Rules = rules
	return _options
}

// SetValue : Allow user to set Value
func (_options *UpdateFeatureRuleOptions) SetValue(value interface{}) *UpdateFeatureRuleOptions {
	_options.Value = value
	return _options
}

// SetRuleName : Allow user to set RuleName
func (_options *UpdateFeatureRuleOptions) SetRuleName(ruleName string) *UpdateFeatureRuleOptions {
	_options.RuleName = core.StringPtr(ruleName)
	return _options
}

// SetRolloutPercentage : Allow user to set RolloutPercentage
func (_options *UpdateFeatureRuleOptions) SetRolloutPercentage(rolloutPercentage int64) *UpdateFeatureRuleOptions {
	_options.RolloutPercentage = core.Int64Ptr(rolloutPercentage)
	return _options
}

// SetRolloutType : Allow user to set RolloutType
func (_options *UpdateFeatureRuleOptions) SetRolloutType(rolloutType string) *UpdateFeatureRuleOptions {
	_options.RolloutType = core.StringPtr(rolloutType)
	return _options
}

// SetRolloutConfiguration : Allow user to set RolloutConfiguration
func (_options *UpdateFeatureRuleOptions) SetRolloutConfiguration(rolloutConfiguration *RolloutConfiguration) *UpdateFeatureRuleOptions {
	_options.RolloutConfiguration = rolloutConfiguration
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateFeatureRuleOptions) SetHeaders(param map[string]string) *UpdateFeatureRuleOptions {
	options.Headers = param
	return options
}

// UpdateFeatureRuleOrderOptions : The UpdateFeatureRuleOrder options.
type UpdateFeatureRuleOrderOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// The request body to re-order feature rule.
	UpdateFeatureRuleOrder ReorderFeatureRulesIntf `json:"UpdateFeatureRuleOrder" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewUpdateFeatureRuleOrderOptions : Instantiate UpdateFeatureRuleOrderOptions
func (*AppConfigurationV1) NewUpdateFeatureRuleOrderOptions(environmentID string, featureID string, updateFeatureRuleOrder ReorderFeatureRulesIntf) *UpdateFeatureRuleOrderOptions {
	return &UpdateFeatureRuleOrderOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
		UpdateFeatureRuleOrder: updateFeatureRuleOrder,
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *UpdateFeatureRuleOrderOptions) SetEnvironmentID(environmentID string) *UpdateFeatureRuleOrderOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *UpdateFeatureRuleOrderOptions) SetFeatureID(featureID string) *UpdateFeatureRuleOrderOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetUpdateFeatureRuleOrder : Allow user to set UpdateFeatureRuleOrder
func (_options *UpdateFeatureRuleOrderOptions) SetUpdateFeatureRuleOrder(updateFeatureRuleOrder ReorderFeatureRulesIntf) *UpdateFeatureRuleOrderOptions {
	_options.UpdateFeatureRuleOrder = updateFeatureRuleOrder
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateFeatureRuleOrderOptions) SetHeaders(param map[string]string) *UpdateFeatureRuleOrderOptions {
	options.Headers = param
	return options
}

// UpdateFeatureValuesOptions : The UpdateFeatureValues options.
type UpdateFeatureValuesOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Feature Id.
	FeatureID *string `json:"feature_id" validate:"required,ne="`

	// Feature name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name,omitempty"`

	// Feature description.
	Description *string `json:"description,omitempty"`

	// Tags associated with the feature, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Value of the feature when it is enabled. The value can be Boolean, Numeric, String - TEXT, String - JSON, String -
	// YAML value as per the `type` and `format` attributes.
	EnabledValue interface{} `json:"enabled_value,omitempty"`

	// Value of the feature when it is disabled. The value can be Boolean, Numeric, String - TEXT, String - JSON, String -
	// YAML value as per the `type` and `format` attributes.
	DisabledValue interface{} `json:"disabled_value,omitempty"`

	// Rollout percentage associated with feature flag. Supported only for Lite and Enterprise plans.
	RolloutPercentage *int64 `json:"rollout_percentage,omitempty"`

	// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
	// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
	RolloutType *string `json:"rollout_type,omitempty"`

	// Configuration that controls the rollout behaviour for a Progressive or Guarded rollout type.
	RolloutConfiguration *RolloutConfiguration `json:"rollout_configuration,omitempty"`

	// DEPRECATED: This field is deprecated and will be removed. Use rules api to manage rules. This used to Specify the
	// targeting rules that is used to set different feature flag values for different segments.
	// Deprecated: this field is deprecated and may be removed in a future release.
	SegmentRules []FeatureSegmentRule `json:"segment_rules,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the UpdateFeatureValuesOptions.RolloutType property.
// The rollout strategy type for the feature flag. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based
// rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.
const (
	UpdateFeatureValuesOptions_RolloutType_Guarded = "GUARDED"
	UpdateFeatureValuesOptions_RolloutType_Manual = "MANUAL"
	UpdateFeatureValuesOptions_RolloutType_Progressive = "PROGRESSIVE"
)

// NewUpdateFeatureValuesOptions : Instantiate UpdateFeatureValuesOptions
func (*AppConfigurationV1) NewUpdateFeatureValuesOptions(environmentID string, featureID string) *UpdateFeatureValuesOptions {
	return &UpdateFeatureValuesOptions{
		EnvironmentID: core.StringPtr(environmentID),
		FeatureID: core.StringPtr(featureID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *UpdateFeatureValuesOptions) SetEnvironmentID(environmentID string) *UpdateFeatureValuesOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetFeatureID : Allow user to set FeatureID
func (_options *UpdateFeatureValuesOptions) SetFeatureID(featureID string) *UpdateFeatureValuesOptions {
	_options.FeatureID = core.StringPtr(featureID)
	return _options
}

// SetName : Allow user to set Name
func (_options *UpdateFeatureValuesOptions) SetName(name string) *UpdateFeatureValuesOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *UpdateFeatureValuesOptions) SetDescription(description string) *UpdateFeatureValuesOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *UpdateFeatureValuesOptions) SetTags(tags string) *UpdateFeatureValuesOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetEnabledValue : Allow user to set EnabledValue
func (_options *UpdateFeatureValuesOptions) SetEnabledValue(enabledValue interface{}) *UpdateFeatureValuesOptions {
	_options.EnabledValue = enabledValue
	return _options
}

// SetDisabledValue : Allow user to set DisabledValue
func (_options *UpdateFeatureValuesOptions) SetDisabledValue(disabledValue interface{}) *UpdateFeatureValuesOptions {
	_options.DisabledValue = disabledValue
	return _options
}

// SetRolloutPercentage : Allow user to set RolloutPercentage
func (_options *UpdateFeatureValuesOptions) SetRolloutPercentage(rolloutPercentage int64) *UpdateFeatureValuesOptions {
	_options.RolloutPercentage = core.Int64Ptr(rolloutPercentage)
	return _options
}

// SetRolloutType : Allow user to set RolloutType
func (_options *UpdateFeatureValuesOptions) SetRolloutType(rolloutType string) *UpdateFeatureValuesOptions {
	_options.RolloutType = core.StringPtr(rolloutType)
	return _options
}

// SetRolloutConfiguration : Allow user to set RolloutConfiguration
func (_options *UpdateFeatureValuesOptions) SetRolloutConfiguration(rolloutConfiguration *RolloutConfiguration) *UpdateFeatureValuesOptions {
	_options.RolloutConfiguration = rolloutConfiguration
	return _options
}

// SetSegmentRules : Allow user to set SegmentRules
// Deprecated: this method is deprecated and may be removed in a future release.
func (_options *UpdateFeatureValuesOptions) SetSegmentRules(segmentRules []FeatureSegmentRule) *UpdateFeatureValuesOptions {
	_options.SegmentRules = segmentRules
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateFeatureValuesOptions) SetHeaders(param map[string]string) *UpdateFeatureValuesOptions {
	options.Headers = param
	return options
}

// UpdateGitconfigOptions : The UpdateGitconfig options.
type UpdateGitconfigOptions struct {
	// Git Config Id.
	GitConfigID *string `json:"git_config_id" validate:"required,ne="`

	// Git config name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	GitConfigName *string `json:"git_config_name,omitempty"`

	// Collection Id.
	CollectionID *string `json:"collection_id,omitempty"`

	// Environment Id.
	EnvironmentID *string `json:"environment_id,omitempty"`

	// Git url which will be used to connect to the github account. The url must be formed in this format,
	// https://api.github.com/repos/{owner}/{repo_name} for the personal git account. If you are using the organization
	// account then url must be in this format https://github.{organization_name}.com/api/v3/repos/{owner}/{repo_name} .
	// Note do not provide /(slash) in the beginning or at the end of the url.
	GitURL *string `json:"git_url,omitempty"`

	// Branch name to which you need to write or update the configuration. Just provide the branch name, do not provide any
	// /(slashes) in the beginning or at the end of the branch name. Note make sure branch exists in your repository.
	GitBranch *string `json:"git_branch,omitempty"`

	// Git file path, this is a path where your configuration file will be written. The path must contain the file name
	// with `json` extension. We only create or update `json` extension file. Note do not provide any /(slashes) in the
	// beginning or at the end of the file path.
	GitFilePath *string `json:"git_file_path,omitempty"`

	// Git token, this needs to be provided with enough permission to write and update the file.
	GitToken *string `json:"git_token,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewUpdateGitconfigOptions : Instantiate UpdateGitconfigOptions
func (*AppConfigurationV1) NewUpdateGitconfigOptions(gitConfigID string) *UpdateGitconfigOptions {
	return &UpdateGitconfigOptions{
		GitConfigID: core.StringPtr(gitConfigID),
	}
}

// SetGitConfigID : Allow user to set GitConfigID
func (_options *UpdateGitconfigOptions) SetGitConfigID(gitConfigID string) *UpdateGitconfigOptions {
	_options.GitConfigID = core.StringPtr(gitConfigID)
	return _options
}

// SetGitConfigName : Allow user to set GitConfigName
func (_options *UpdateGitconfigOptions) SetGitConfigName(gitConfigName string) *UpdateGitconfigOptions {
	_options.GitConfigName = core.StringPtr(gitConfigName)
	return _options
}

// SetCollectionID : Allow user to set CollectionID
func (_options *UpdateGitconfigOptions) SetCollectionID(collectionID string) *UpdateGitconfigOptions {
	_options.CollectionID = core.StringPtr(collectionID)
	return _options
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *UpdateGitconfigOptions) SetEnvironmentID(environmentID string) *UpdateGitconfigOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetGitURL : Allow user to set GitURL
func (_options *UpdateGitconfigOptions) SetGitURL(gitURL string) *UpdateGitconfigOptions {
	_options.GitURL = core.StringPtr(gitURL)
	return _options
}

// SetGitBranch : Allow user to set GitBranch
func (_options *UpdateGitconfigOptions) SetGitBranch(gitBranch string) *UpdateGitconfigOptions {
	_options.GitBranch = core.StringPtr(gitBranch)
	return _options
}

// SetGitFilePath : Allow user to set GitFilePath
func (_options *UpdateGitconfigOptions) SetGitFilePath(gitFilePath string) *UpdateGitconfigOptions {
	_options.GitFilePath = core.StringPtr(gitFilePath)
	return _options
}

// SetGitToken : Allow user to set GitToken
func (_options *UpdateGitconfigOptions) SetGitToken(gitToken string) *UpdateGitconfigOptions {
	_options.GitToken = core.StringPtr(gitToken)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateGitconfigOptions) SetHeaders(param map[string]string) *UpdateGitconfigOptions {
	options.Headers = param
	return options
}

// UpdateMetricOptions : The UpdateMetric options.
type UpdateMetricOptions struct {
	// Metric ID.
	MetricID *string `json:"metric_id" validate:"required,ne="`

	// Metric name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	MetricName *string `json:"metric_name,omitempty"`

	// Metric description.
	Description *string `json:"description,omitempty"`

	// The event key used to record metric data.
	EventKey *string `json:"event_key,omitempty"`

	// Whether a higher or lower metric value indicates improvement.
	Direction *string `json:"direction,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the UpdateMetricOptions.Direction property.
// Whether a higher or lower metric value indicates improvement.
const (
	UpdateMetricOptions_Direction_Higher = "HIGHER"
	UpdateMetricOptions_Direction_Lower = "LOWER"
)

// NewUpdateMetricOptions : Instantiate UpdateMetricOptions
func (*AppConfigurationV1) NewUpdateMetricOptions(metricID string) *UpdateMetricOptions {
	return &UpdateMetricOptions{
		MetricID: core.StringPtr(metricID),
	}
}

// SetMetricID : Allow user to set MetricID
func (_options *UpdateMetricOptions) SetMetricID(metricID string) *UpdateMetricOptions {
	_options.MetricID = core.StringPtr(metricID)
	return _options
}

// SetMetricName : Allow user to set MetricName
func (_options *UpdateMetricOptions) SetMetricName(metricName string) *UpdateMetricOptions {
	_options.MetricName = core.StringPtr(metricName)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *UpdateMetricOptions) SetDescription(description string) *UpdateMetricOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetEventKey : Allow user to set EventKey
func (_options *UpdateMetricOptions) SetEventKey(eventKey string) *UpdateMetricOptions {
	_options.EventKey = core.StringPtr(eventKey)
	return _options
}

// SetDirection : Allow user to set Direction
func (_options *UpdateMetricOptions) SetDirection(direction string) *UpdateMetricOptions {
	_options.Direction = core.StringPtr(direction)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateMetricOptions) SetHeaders(param map[string]string) *UpdateMetricOptions {
	options.Headers = param
	return options
}

// UpdateOriginconfigsOptions : The UpdateOriginconfigs options.
type UpdateOriginconfigsOptions struct {
	// List of allowed origins. Specify the parameter as a list of comma separated origins.
	AllowedOrigins []string `json:"allowed_origins" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewUpdateOriginconfigsOptions : Instantiate UpdateOriginconfigsOptions
func (*AppConfigurationV1) NewUpdateOriginconfigsOptions(allowedOrigins []string) *UpdateOriginconfigsOptions {
	return &UpdateOriginconfigsOptions{
		AllowedOrigins: allowedOrigins,
	}
}

// SetAllowedOrigins : Allow user to set AllowedOrigins
func (_options *UpdateOriginconfigsOptions) SetAllowedOrigins(allowedOrigins []string) *UpdateOriginconfigsOptions {
	_options.AllowedOrigins = allowedOrigins
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateOriginconfigsOptions) SetHeaders(param map[string]string) *UpdateOriginconfigsOptions {
	options.Headers = param
	return options
}

// UpdatePropertyOptions : The UpdateProperty options.
type UpdatePropertyOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Property Id.
	PropertyID *string `json:"property_id" validate:"required,ne="`

	// Property name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name,omitempty"`

	// Property description.
	Description *string `json:"description,omitempty"`

	// Value of the Property. The value can be Boolean, Numeric, SecretRef, String - TEXT, String - JSON, String - YAML as
	// per the `type` and `format` attributes.
	Value interface{} `json:"value,omitempty"`

	// Tags associated with the property, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Specify the targeting rules that is used to set different property values for different segments.
	SegmentRules []SegmentRule `json:"segment_rules,omitempty"`

	// List of collection id representing the collections that are associated with the specified property.
	Collections []CollectionUpdateRef `json:"collections,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewUpdatePropertyOptions : Instantiate UpdatePropertyOptions
func (*AppConfigurationV1) NewUpdatePropertyOptions(environmentID string, propertyID string) *UpdatePropertyOptions {
	return &UpdatePropertyOptions{
		EnvironmentID: core.StringPtr(environmentID),
		PropertyID: core.StringPtr(propertyID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *UpdatePropertyOptions) SetEnvironmentID(environmentID string) *UpdatePropertyOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetPropertyID : Allow user to set PropertyID
func (_options *UpdatePropertyOptions) SetPropertyID(propertyID string) *UpdatePropertyOptions {
	_options.PropertyID = core.StringPtr(propertyID)
	return _options
}

// SetName : Allow user to set Name
func (_options *UpdatePropertyOptions) SetName(name string) *UpdatePropertyOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *UpdatePropertyOptions) SetDescription(description string) *UpdatePropertyOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetValue : Allow user to set Value
func (_options *UpdatePropertyOptions) SetValue(value interface{}) *UpdatePropertyOptions {
	_options.Value = value
	return _options
}

// SetTags : Allow user to set Tags
func (_options *UpdatePropertyOptions) SetTags(tags string) *UpdatePropertyOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetSegmentRules : Allow user to set SegmentRules
func (_options *UpdatePropertyOptions) SetSegmentRules(segmentRules []SegmentRule) *UpdatePropertyOptions {
	_options.SegmentRules = segmentRules
	return _options
}

// SetCollections : Allow user to set Collections
func (_options *UpdatePropertyOptions) SetCollections(collections []CollectionUpdateRef) *UpdatePropertyOptions {
	_options.Collections = collections
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdatePropertyOptions) SetHeaders(param map[string]string) *UpdatePropertyOptions {
	options.Headers = param
	return options
}

// UpdatePropertyValuesOptions : The UpdatePropertyValues options.
type UpdatePropertyValuesOptions struct {
	// Environment Id.
	EnvironmentID *string `json:"environment_id" validate:"required,ne="`

	// Property Id.
	PropertyID *string `json:"property_id" validate:"required,ne="`

	// Property name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name,omitempty"`

	// Property description.
	Description *string `json:"description,omitempty"`

	// Tags associated with the property, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// Value of the Property. The value can be Boolean, Numeric, SecretRef, String - TEXT, String - JSON, String - YAML as
	// per the `type` and `format` attributes.
	Value interface{} `json:"value,omitempty"`

	// Specify the targeting rules that is used to set different property values for different segments.
	SegmentRules []SegmentRule `json:"segment_rules,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewUpdatePropertyValuesOptions : Instantiate UpdatePropertyValuesOptions
func (*AppConfigurationV1) NewUpdatePropertyValuesOptions(environmentID string, propertyID string) *UpdatePropertyValuesOptions {
	return &UpdatePropertyValuesOptions{
		EnvironmentID: core.StringPtr(environmentID),
		PropertyID: core.StringPtr(propertyID),
	}
}

// SetEnvironmentID : Allow user to set EnvironmentID
func (_options *UpdatePropertyValuesOptions) SetEnvironmentID(environmentID string) *UpdatePropertyValuesOptions {
	_options.EnvironmentID = core.StringPtr(environmentID)
	return _options
}

// SetPropertyID : Allow user to set PropertyID
func (_options *UpdatePropertyValuesOptions) SetPropertyID(propertyID string) *UpdatePropertyValuesOptions {
	_options.PropertyID = core.StringPtr(propertyID)
	return _options
}

// SetName : Allow user to set Name
func (_options *UpdatePropertyValuesOptions) SetName(name string) *UpdatePropertyValuesOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *UpdatePropertyValuesOptions) SetDescription(description string) *UpdatePropertyValuesOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *UpdatePropertyValuesOptions) SetTags(tags string) *UpdatePropertyValuesOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetValue : Allow user to set Value
func (_options *UpdatePropertyValuesOptions) SetValue(value interface{}) *UpdatePropertyValuesOptions {
	_options.Value = value
	return _options
}

// SetSegmentRules : Allow user to set SegmentRules
func (_options *UpdatePropertyValuesOptions) SetSegmentRules(segmentRules []SegmentRule) *UpdatePropertyValuesOptions {
	_options.SegmentRules = segmentRules
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdatePropertyValuesOptions) SetHeaders(param map[string]string) *UpdatePropertyValuesOptions {
	options.Headers = param
	return options
}

// UpdateSegmentOptions : The UpdateSegment options.
type UpdateSegmentOptions struct {
	// Segment Id.
	SegmentID *string `json:"segment_id" validate:"required,ne="`

	// Segment name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.
	Name *string `json:"name,omitempty"`

	// Segment description.
	Description *string `json:"description,omitempty"`

	// Tags associated with segments, allowed special characters are [_. ,-:].
	Tags *string `json:"tags,omitempty"`

	// List of rules that determine if the entity belongs to the segment during feature / property evaluation. An entity is
	// identified by an unique identifier and the attributes that it defines. Any feature flag and property value
	// evaluation is performed in the context of an entity when it is targeted to segments.
	Rules []Rule `json:"rules,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewUpdateSegmentOptions : Instantiate UpdateSegmentOptions
func (*AppConfigurationV1) NewUpdateSegmentOptions(segmentID string) *UpdateSegmentOptions {
	return &UpdateSegmentOptions{
		SegmentID: core.StringPtr(segmentID),
	}
}

// SetSegmentID : Allow user to set SegmentID
func (_options *UpdateSegmentOptions) SetSegmentID(segmentID string) *UpdateSegmentOptions {
	_options.SegmentID = core.StringPtr(segmentID)
	return _options
}

// SetName : Allow user to set Name
func (_options *UpdateSegmentOptions) SetName(name string) *UpdateSegmentOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *UpdateSegmentOptions) SetDescription(description string) *UpdateSegmentOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetTags : Allow user to set Tags
func (_options *UpdateSegmentOptions) SetTags(tags string) *UpdateSegmentOptions {
	_options.Tags = core.StringPtr(tags)
	return _options
}

// SetRules : Allow user to set Rules
func (_options *UpdateSegmentOptions) SetRules(rules []Rule) *UpdateSegmentOptions {
	_options.Rules = rules
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateSegmentOptions) SetHeaders(param map[string]string) *UpdateSegmentOptions {
	options.Headers = param
	return options
}

// UpdateWorkflowConfigsOptions : The UpdateWorkflowConfigs options.
type UpdateWorkflowConfigsOptions struct {
	// id of workflow configuration.
	WorkflowConfigID *string `json:"workflow_config_id" validate:"required,ne="`

	// Name of the workflow configuration.
	Name *string `json:"name" validate:"required"`

	// Unique identifier for the workflow configuration.
	WorkflowID *string `json:"workflow_id" validate:"required"`

	// Whether the workflow is enabled.
	Enabled *bool `json:"enabled" validate:"required"`

	// Provider configuration for a workflow.
	Provider *WorkflowProvider `json:"provider" validate:"required"`

	// Scope configuration for the workflow. At least one of collections, segments, or environments must be specified.
	Scope *WorkflowScope `json:"scope" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewUpdateWorkflowConfigsOptions : Instantiate UpdateWorkflowConfigsOptions
func (*AppConfigurationV1) NewUpdateWorkflowConfigsOptions(workflowConfigID string, name string, workflowID string, enabled bool, provider *WorkflowProvider, scope *WorkflowScope) *UpdateWorkflowConfigsOptions {
	return &UpdateWorkflowConfigsOptions{
		WorkflowConfigID: core.StringPtr(workflowConfigID),
		Name: core.StringPtr(name),
		WorkflowID: core.StringPtr(workflowID),
		Enabled: core.BoolPtr(enabled),
		Provider: provider,
		Scope: scope,
	}
}

// SetWorkflowConfigID : Allow user to set WorkflowConfigID
func (_options *UpdateWorkflowConfigsOptions) SetWorkflowConfigID(workflowConfigID string) *UpdateWorkflowConfigsOptions {
	_options.WorkflowConfigID = core.StringPtr(workflowConfigID)
	return _options
}

// SetName : Allow user to set Name
func (_options *UpdateWorkflowConfigsOptions) SetName(name string) *UpdateWorkflowConfigsOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetWorkflowID : Allow user to set WorkflowID
func (_options *UpdateWorkflowConfigsOptions) SetWorkflowID(workflowID string) *UpdateWorkflowConfigsOptions {
	_options.WorkflowID = core.StringPtr(workflowID)
	return _options
}

// SetEnabled : Allow user to set Enabled
func (_options *UpdateWorkflowConfigsOptions) SetEnabled(enabled bool) *UpdateWorkflowConfigsOptions {
	_options.Enabled = core.BoolPtr(enabled)
	return _options
}

// SetProvider : Allow user to set Provider
func (_options *UpdateWorkflowConfigsOptions) SetProvider(provider *WorkflowProvider) *UpdateWorkflowConfigsOptions {
	_options.Provider = provider
	return _options
}

// SetScope : Allow user to set Scope
func (_options *UpdateWorkflowConfigsOptions) SetScope(scope *WorkflowScope) *UpdateWorkflowConfigsOptions {
	_options.Scope = scope
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateWorkflowConfigsOptions) SetHeaders(param map[string]string) *UpdateWorkflowConfigsOptions {
	options.Headers = param
	return options
}

// WorkflowApprovalDetails : Details of the workflow approval.
type WorkflowApprovalDetails struct {
	// Name of the workflow configuration.
	WorkflowName *string `json:"workflow_name" validate:"required"`

	// Unique identifier of the workflow configuration.
	WorkflowID *string `json:"workflow_id" validate:"required"`

	// Type of workflow provider.
	ProviderType *string `json:"provider_type" validate:"required"`

	// ServiceNow change request number.
	ChangeRequestNumber *string `json:"change_request_number" validate:"required"`

	// Status of the change request in ServiceNow.
	ChangeRequestStatus *string `json:"change_request_status" validate:"required"`

	// Execution status of the workflow.
	ExecutionStatus *string `json:"execution_status" validate:"required"`

	// URL to view the change request in ServiceNow.
	ApprovalURL *string `json:"approval_url" validate:"required"`

	// Type of resource being modified.
	ResourceType *string `json:"resource_type" validate:"required"`

	// Unique identifier of the resource.
	ResourceID *string `json:"resource_id" validate:"required"`

	// Environment identifier. Only present for FEATURE, PROPERTY and ENVIRONMENT resource types (SEGMENT, or COLLECTION).
	EnvironmentID *string `json:"environment_id,omitempty"`

	// Timestamp when the workflow approval was created.
	CreatedTime *strfmt.DateTime `json:"created_time" validate:"required"`

	// Timestamp when the workflow approval was last updated.
	UpdatedTime *strfmt.DateTime `json:"updated_time" validate:"required"`
}

// Constants associated with the WorkflowApprovalDetails.ProviderType property.
// Type of workflow provider.
const (
	WorkflowApprovalDetails_ProviderType_ServicenowExternal = "SERVICENOW_EXTERNAL"
	WorkflowApprovalDetails_ProviderType_ServicenowIbm = "SERVICENOW_IBM"
)

// Constants associated with the WorkflowApprovalDetails.ChangeRequestStatus property.
// Status of the change request in ServiceNow.
const (
	WorkflowApprovalDetails_ChangeRequestStatus_Approved = "APPROVED"
	WorkflowApprovalDetails_ChangeRequestStatus_Cancelled = "CANCELLED"
	WorkflowApprovalDetails_ChangeRequestStatus_Pending = "PENDING"
	WorkflowApprovalDetails_ChangeRequestStatus_Rejected = "REJECTED"
)

// Constants associated with the WorkflowApprovalDetails.ExecutionStatus property.
// Execution status of the workflow.
const (
	WorkflowApprovalDetails_ExecutionStatus_Completed = "COMPLETED"
	WorkflowApprovalDetails_ExecutionStatus_Failed = "FAILED"
	WorkflowApprovalDetails_ExecutionStatus_InProgress = "IN_PROGRESS"
	WorkflowApprovalDetails_ExecutionStatus_Pending = "PENDING"
)

// Constants associated with the WorkflowApprovalDetails.ResourceType property.
// Type of resource being modified.
const (
	WorkflowApprovalDetails_ResourceType_Collection = "COLLECTION"
	WorkflowApprovalDetails_ResourceType_Environment = "ENVIRONMENT"
	WorkflowApprovalDetails_ResourceType_Feature = "FEATURE"
	WorkflowApprovalDetails_ResourceType_Property = "PROPERTY"
	WorkflowApprovalDetails_ResourceType_Segment = "SEGMENT"
)

// UnmarshalWorkflowApprovalDetails unmarshals an instance of WorkflowApprovalDetails from the specified map of raw messages.
func UnmarshalWorkflowApprovalDetails(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowApprovalDetails)
	err = core.UnmarshalPrimitive(m, "workflow_name", &obj.WorkflowName)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "workflow_id", &obj.WorkflowID)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "provider_type", &obj.ProviderType)
	if err != nil {
		err = core.SDKErrorf(err, "", "provider_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "change_request_number", &obj.ChangeRequestNumber)
	if err != nil {
		err = core.SDKErrorf(err, "", "change_request_number-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "change_request_status", &obj.ChangeRequestStatus)
	if err != nil {
		err = core.SDKErrorf(err, "", "change_request_status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "execution_status", &obj.ExecutionStatus)
	if err != nil {
		err = core.SDKErrorf(err, "", "execution_status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "approval_url", &obj.ApprovalURL)
	if err != nil {
		err = core.SDKErrorf(err, "", "approval_url-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "resource_type", &obj.ResourceType)
	if err != nil {
		err = core.SDKErrorf(err, "", "resource_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "resource_id", &obj.ResourceID)
	if err != nil {
		err = core.SDKErrorf(err, "", "resource_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "environment_id", &obj.EnvironmentID)
	if err != nil {
		err = core.SDKErrorf(err, "", "environment_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowApprovalInfo : Workflow approval information attached to a resource when it's under approval. This field is only present when
// workflow is enabled and the resource has an active change request.
type WorkflowApprovalInfo struct {
	// Name of the workflow configuration.
	WorkflowName *string `json:"workflow_name" validate:"required"`

	// Unique identifier of the workflow configuration.
	WorkflowID *string `json:"workflow_id" validate:"required"`

	// Type of workflow provider.
	ProviderType *string `json:"provider_type" validate:"required"`

	// ServiceNow change request number.
	ChangeRequestNumber *string `json:"change_request_number" validate:"required"`

	// Status of the change request in ServiceNow.
	ChangeRequestStatus *string `json:"change_request_status" validate:"required"`

	// Execution status of the workflow.
	ExecutionStatus *string `json:"execution_status" validate:"required"`

	// URL to view the change request in ServiceNow.
	ApprovalURL *string `json:"approval_url" validate:"required"`

	// Type of resource.
	ResourceType *string `json:"resource_type" validate:"required"`

	// Unique identifier of the resource. Present for FEATURE, PROPERTY, SEGMENT, and COLLECTION. Not present for
	// ENVIRONMENT.
	ResourceID *string `json:"resource_id,omitempty"`

	// Environment identifier. Only present for FEATURE, PROPERTY and ENVIRONMENT. Not present for SEGMENT and COLLECTION.
	EnvironmentID *string `json:"environment_id,omitempty"`

	// Timestamp when the workflow approval was created.
	CreatedTime *strfmt.DateTime `json:"created_time" validate:"required"`

	// Timestamp when the workflow approval was last updated.
	UpdatedTime *strfmt.DateTime `json:"updated_time" validate:"required"`

	// Timestamp when the workflow approval status was last polled from ServiceNow.
	LastPollTime *strfmt.DateTime `json:"last_poll_time,omitempty"`
}

// Constants associated with the WorkflowApprovalInfo.ProviderType property.
// Type of workflow provider.
const (
	WorkflowApprovalInfo_ProviderType_ServicenowExternal = "SERVICENOW_EXTERNAL"
	WorkflowApprovalInfo_ProviderType_ServicenowIbm = "SERVICENOW_IBM"
)

// Constants associated with the WorkflowApprovalInfo.ChangeRequestStatus property.
// Status of the change request in ServiceNow.
const (
	WorkflowApprovalInfo_ChangeRequestStatus_Approved = "APPROVED"
	WorkflowApprovalInfo_ChangeRequestStatus_Cancelled = "CANCELLED"
	WorkflowApprovalInfo_ChangeRequestStatus_Pending = "PENDING"
	WorkflowApprovalInfo_ChangeRequestStatus_Rejected = "REJECTED"
)

// Constants associated with the WorkflowApprovalInfo.ExecutionStatus property.
// Execution status of the workflow.
const (
	WorkflowApprovalInfo_ExecutionStatus_Completed = "COMPLETED"
	WorkflowApprovalInfo_ExecutionStatus_Failed = "FAILED"
	WorkflowApprovalInfo_ExecutionStatus_InProgress = "IN_PROGRESS"
	WorkflowApprovalInfo_ExecutionStatus_Pending = "PENDING"
)

// Constants associated with the WorkflowApprovalInfo.ResourceType property.
// Type of resource.
const (
	WorkflowApprovalInfo_ResourceType_Collection = "COLLECTION"
	WorkflowApprovalInfo_ResourceType_Environment = "ENVIRONMENT"
	WorkflowApprovalInfo_ResourceType_Feature = "FEATURE"
	WorkflowApprovalInfo_ResourceType_Property = "PROPERTY"
	WorkflowApprovalInfo_ResourceType_Segment = "SEGMENT"
)

// NewWorkflowApprovalInfo : Instantiate WorkflowApprovalInfo (Generic Model Constructor)
func (*AppConfigurationV1) NewWorkflowApprovalInfo(workflowName string, workflowID string, providerType string, changeRequestNumber string, changeRequestStatus string, executionStatus string, approvalURL string, resourceType string, createdTime *strfmt.DateTime, updatedTime *strfmt.DateTime) (_model *WorkflowApprovalInfo, err error) {
	_model = &WorkflowApprovalInfo{
		WorkflowName: core.StringPtr(workflowName),
		WorkflowID: core.StringPtr(workflowID),
		ProviderType: core.StringPtr(providerType),
		ChangeRequestNumber: core.StringPtr(changeRequestNumber),
		ChangeRequestStatus: core.StringPtr(changeRequestStatus),
		ExecutionStatus: core.StringPtr(executionStatus),
		ApprovalURL: core.StringPtr(approvalURL),
		ResourceType: core.StringPtr(resourceType),
		CreatedTime: createdTime,
		UpdatedTime: updatedTime,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalWorkflowApprovalInfo unmarshals an instance of WorkflowApprovalInfo from the specified map of raw messages.
func UnmarshalWorkflowApprovalInfo(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowApprovalInfo)
	err = core.UnmarshalPrimitive(m, "workflow_name", &obj.WorkflowName)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "workflow_id", &obj.WorkflowID)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "provider_type", &obj.ProviderType)
	if err != nil {
		err = core.SDKErrorf(err, "", "provider_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "change_request_number", &obj.ChangeRequestNumber)
	if err != nil {
		err = core.SDKErrorf(err, "", "change_request_number-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "change_request_status", &obj.ChangeRequestStatus)
	if err != nil {
		err = core.SDKErrorf(err, "", "change_request_status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "execution_status", &obj.ExecutionStatus)
	if err != nil {
		err = core.SDKErrorf(err, "", "execution_status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "approval_url", &obj.ApprovalURL)
	if err != nil {
		err = core.SDKErrorf(err, "", "approval_url-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "resource_type", &obj.ResourceType)
	if err != nil {
		err = core.SDKErrorf(err, "", "resource_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "resource_id", &obj.ResourceID)
	if err != nil {
		err = core.SDKErrorf(err, "", "resource_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "environment_id", &obj.EnvironmentID)
	if err != nil {
		err = core.SDKErrorf(err, "", "environment_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "last_poll_time", &obj.LastPollTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "last_poll_time-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowApprovalInitiatedResponse : Response when workflow approval is initiated for a resource change.
type WorkflowApprovalInitiatedResponse struct {
	// Message describing the workflow approval initiation. Message varies based on resource type and operation.
	Message *string `json:"message" validate:"required"`

	// Details of the workflow approval.
	WorkflowApproval *WorkflowApprovalDetails `json:"workflow_approval" validate:"required"`
}

// UnmarshalWorkflowApprovalInitiatedResponse unmarshals an instance of WorkflowApprovalInitiatedResponse from the specified map of raw messages.
func UnmarshalWorkflowApprovalInitiatedResponse(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowApprovalInitiatedResponse)
	err = core.UnmarshalPrimitive(m, "message", &obj.Message)
	if err != nil {
		err = core.SDKErrorf(err, "", "message-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "workflow_approval", &obj.WorkflowApproval, UnmarshalWorkflowApprovalDetails)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_approval-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowConfigResponse : Base schema for a workflow configuration.
type WorkflowConfigResponse struct {
	// Name of the workflow configuration.
	Name *string `json:"name" validate:"required"`

	// Unique identifier for the workflow configuration.
	WorkflowID *string `json:"workflow_id" validate:"required"`

	// Whether the workflow is enabled.
	Enabled *bool `json:"enabled" validate:"required"`

	// Provider configuration for a workflow.
	Provider *WorkflowProvider `json:"provider" validate:"required"`

	// Scope configuration for the workflow. At least one of collections, segments, or environments must be specified.
	Scope *WorkflowScope `json:"scope" validate:"required"`

	// Timestamp when the workflow was created.
	CreatedTime *strfmt.DateTime `json:"created_time,omitempty"`

	// Timestamp when the workflow was last updated.
	UpdatedTime *strfmt.DateTime `json:"updated_time,omitempty"`

	// URL to access this workflow configuration.
	Href *string `json:"href,omitempty"`
}

// UnmarshalWorkflowConfigResponse unmarshals an instance of WorkflowConfigResponse from the specified map of raw messages.
func UnmarshalWorkflowConfigResponse(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowConfigResponse)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "workflow_id", &obj.WorkflowID)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "enabled", &obj.Enabled)
	if err != nil {
		err = core.SDKErrorf(err, "", "enabled-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "provider", &obj.Provider, UnmarshalWorkflowProvider)
	if err != nil {
		err = core.SDKErrorf(err, "", "provider-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "scope", &obj.Scope, UnmarshalWorkflowScope)
	if err != nil {
		err = core.SDKErrorf(err, "", "scope-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_time", &obj.CreatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_time", &obj.UpdatedTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowConfigsList : List of workflow configurations with pagination.
type WorkflowConfigsList struct {
	// Array of workflow configuration objects.
	WorkflowConfigs []WorkflowConfigResponse `json:"workflow_configs" validate:"required"`

	// The number of records that are retrieved in a list.
	Limit *int64 `json:"limit" validate:"required"`

	// The number of records that are skipped in a list.
	Offset *int64 `json:"offset" validate:"required"`

	// The total number of records.
	TotalCount *int64 `json:"total_count" validate:"required"`

	// URL to navigate to the first page of records.
	First *PaginatedListFirst `json:"first" validate:"required"`

	// URL to navigate to the previous list of records.
	Previous *PaginatedListPrevious `json:"previous,omitempty"`

	// URL to navigate to the next list of records.
	Next *PaginatedListNext `json:"next,omitempty"`

	// URL to navigate to the last page of records.
	Last *PaginatedListLast `json:"last" validate:"required"`
}

// UnmarshalWorkflowConfigsList unmarshals an instance of WorkflowConfigsList from the specified map of raw messages.
func UnmarshalWorkflowConfigsList(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowConfigsList)
	err = core.UnmarshalModel(m, "workflow_configs", &obj.WorkflowConfigs, UnmarshalWorkflowConfigResponse)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_configs-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "offset", &obj.Offset)
	if err != nil {
		err = core.SDKErrorf(err, "", "offset-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_count", &obj.TotalCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPaginatedListFirst)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "previous", &obj.Previous, UnmarshalPaginatedListPrevious)
	if err != nil {
		err = core.SDKErrorf(err, "", "previous-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPaginatedListNext)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "last", &obj.Last, UnmarshalPaginatedListLast)
	if err != nil {
		err = core.SDKErrorf(err, "", "last-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *WorkflowConfigsList) GetNextOffset() (*int64, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	offset, err := core.GetQueryParam(resp.Next.Href, "offset")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if offset == nil {
		return nil, nil
	}
	var offsetValue int64
	offsetValue, err = strconv.ParseInt(*offset, 10, 64)
	if err != nil {
		err = core.SDKErrorf(err, "", "parse-int-query-error", common.GetComponentInfo())
		return nil, err
	}
	return core.Int64Ptr(offsetValue), nil
}

// WorkflowEnvironment : Environment-specific workflow configuration.
type WorkflowEnvironment struct {
	// Environment identifier.
	EnvironmentID *string `json:"environment_id" validate:"required"`

	// Resources configuration for the environment.
	Resources *WorkflowEnvironmentResources `json:"resources,omitempty"`
}

// NewWorkflowEnvironment : Instantiate WorkflowEnvironment (Generic Model Constructor)
func (*AppConfigurationV1) NewWorkflowEnvironment(environmentID string) (_model *WorkflowEnvironment, err error) {
	_model = &WorkflowEnvironment{
		EnvironmentID: core.StringPtr(environmentID),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalWorkflowEnvironment unmarshals an instance of WorkflowEnvironment from the specified map of raw messages.
func UnmarshalWorkflowEnvironment(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowEnvironment)
	err = core.UnmarshalPrimitive(m, "environment_id", &obj.EnvironmentID)
	if err != nil {
		err = core.SDKErrorf(err, "", "environment_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "resources", &obj.Resources, UnmarshalWorkflowEnvironmentResources)
	if err != nil {
		err = core.SDKErrorf(err, "", "resources-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowEnvironmentResources : Resources configuration for the environment.
type WorkflowEnvironmentResources struct {
	Environment *WorkflowEnvironmentResourcesEnvironment `json:"environment,omitempty"`

	// Scope mode configuration. Only ALL mode is supported.
	Features *WorkflowScopeMode `json:"features,omitempty"`

	// Scope mode configuration. Only ALL mode is supported.
	Properties *WorkflowScopeMode `json:"properties,omitempty"`
}

// UnmarshalWorkflowEnvironmentResources unmarshals an instance of WorkflowEnvironmentResources from the specified map of raw messages.
func UnmarshalWorkflowEnvironmentResources(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowEnvironmentResources)
	err = core.UnmarshalModel(m, "environment", &obj.Environment, UnmarshalWorkflowEnvironmentResourcesEnvironment)
	if err != nil {
		err = core.SDKErrorf(err, "", "environment-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "features", &obj.Features, UnmarshalWorkflowScopeMode)
	if err != nil {
		err = core.SDKErrorf(err, "", "features-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "properties", &obj.Properties, UnmarshalWorkflowScopeMode)
	if err != nil {
		err = core.SDKErrorf(err, "", "properties-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowEnvironmentResourcesEnvironment : WorkflowEnvironmentResourcesEnvironment struct
type WorkflowEnvironmentResourcesEnvironment struct {
	// Whether environment-level workflow is enabled.
	Enable *bool `json:"enable,omitempty"`
}

// UnmarshalWorkflowEnvironmentResourcesEnvironment unmarshals an instance of WorkflowEnvironmentResourcesEnvironment from the specified map of raw messages.
func UnmarshalWorkflowEnvironmentResourcesEnvironment(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowEnvironmentResourcesEnvironment)
	err = core.UnmarshalPrimitive(m, "enable", &obj.Enable)
	if err != nil {
		err = core.SDKErrorf(err, "", "enable-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowMetadata : Metadata for a ServiceNow provider. Discriminated by the provider 'type' field.
// Models which "extend" this model:
// - WorkflowMetadataExternalServiceNowMetadata
// - WorkflowMetadataIBMServiceNowMetadata
type WorkflowMetadata struct {
	// Approval expiration time in days.
	ApprovalExpiration *int64 `json:"approval_expiration,omitempty"`

	// Name of the approval group in ServiceNow.
	ApprovalGroupName *string `json:"approval_group_name,omitempty"`

	// Secret Manager secret ID for ServiceNow credentials.
	SmSecretID *string `json:"sm_secret_id,omitempty"`

	// ServiceNow instance URL.
	WorkflowURL *string `json:"workflow_url,omitempty"`

	// List of ServiceNow approval groups that are added to the change request.
	ApprovalGroups []string `json:"approval_groups,omitempty"`

	// CRN mask for the service.
	CrnMask *string `json:"crn_mask,omitempty"`

	// The email id to which the change request will be assigned.
	DefaultEmail *string `json:"default_email,omitempty"`

	// The ServiceNow change request environment context. If not provided, it defaults to production.
	ServiceEnvironment *string `json:"service_environment,omitempty"`

	// Secret Manager secret CRN for ServiceNow credentials.
	SmSecretCrn *string `json:"sm_secret_crn,omitempty"`
}

// Constants associated with the WorkflowMetadata.ServiceEnvironment property.
// The ServiceNow change request environment context. If not provided, it defaults to production.
const (
	WorkflowMetadata_ServiceEnvironment_PreProd = "pre_prod"
	WorkflowMetadata_ServiceEnvironment_Production = "production"
)
func (*WorkflowMetadata) isaWorkflowMetadata() bool {
	return true
}

type WorkflowMetadataIntf interface {
	isaWorkflowMetadata() bool
}

// UnmarshalWorkflowMetadata unmarshals an instance of WorkflowMetadata from the specified map of raw messages.
func UnmarshalWorkflowMetadata(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowMetadata)
	err = core.UnmarshalPrimitive(m, "approval_expiration", &obj.ApprovalExpiration)
	if err != nil {
		err = core.SDKErrorf(err, "", "approval_expiration-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "approval_group_name", &obj.ApprovalGroupName)
	if err != nil {
		err = core.SDKErrorf(err, "", "approval_group_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "sm_secret_id", &obj.SmSecretID)
	if err != nil {
		err = core.SDKErrorf(err, "", "sm_secret_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "workflow_url", &obj.WorkflowURL)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_url-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "approval_groups", &obj.ApprovalGroups)
	if err != nil {
		err = core.SDKErrorf(err, "", "approval_groups-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "crn_mask", &obj.CrnMask)
	if err != nil {
		err = core.SDKErrorf(err, "", "crn_mask-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "default_email", &obj.DefaultEmail)
	if err != nil {
		err = core.SDKErrorf(err, "", "default_email-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "service_environment", &obj.ServiceEnvironment)
	if err != nil {
		err = core.SDKErrorf(err, "", "service_environment-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "sm_secret_crn", &obj.SmSecretCrn)
	if err != nil {
		err = core.SDKErrorf(err, "", "sm_secret_crn-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowProvider : Provider configuration for a workflow.
type WorkflowProvider struct {
	Type *string `json:"type" validate:"required"`

	// Metadata for a ServiceNow provider. Discriminated by the provider 'type' field.
	Metadata WorkflowMetadataIntf `json:"metadata" validate:"required"`
}

// Constants associated with the WorkflowProvider.Type property.
const (
	WorkflowProvider_Type_ServicenowExternal = "SERVICENOW_EXTERNAL"
	WorkflowProvider_Type_ServicenowIbm = "SERVICENOW_IBM"
)

// NewWorkflowProvider : Instantiate WorkflowProvider (Generic Model Constructor)
func (*AppConfigurationV1) NewWorkflowProvider(typeVar string, metadata WorkflowMetadataIntf) (_model *WorkflowProvider, err error) {
	_model = &WorkflowProvider{
		Type: core.StringPtr(typeVar),
		Metadata: metadata,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalWorkflowProvider unmarshals an instance of WorkflowProvider from the specified map of raw messages.
func UnmarshalWorkflowProvider(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowProvider)
	err = core.UnmarshalPrimitive(m, "type", &obj.Type)
	if err != nil {
		err = core.SDKErrorf(err, "", "type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "metadata", &obj.Metadata, UnmarshalWorkflowMetadata)
	if err != nil {
		err = core.SDKErrorf(err, "", "metadata-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowProviderValidationResponse : Response from testing a workflow provider configuration. Indicates whether the workflow provider (ServiceNow)
// connection and configuration are valid.
type WorkflowProviderValidationResponse struct {
	// Descriptive message about the validation result. Contains success confirmation or detailed error information if
	// validation failed.
	Message *string `json:"message" validate:"required"`

	// Indicates whether the workflow provider validation was successful. Returns true if the connection to ServiceNow was
	// established and credentials are valid, false otherwise.
	Success *bool `json:"success" validate:"required"`
}

// UnmarshalWorkflowProviderValidationResponse unmarshals an instance of WorkflowProviderValidationResponse from the specified map of raw messages.
func UnmarshalWorkflowProviderValidationResponse(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowProviderValidationResponse)
	err = core.UnmarshalPrimitive(m, "message", &obj.Message)
	if err != nil {
		err = core.SDKErrorf(err, "", "message-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "success", &obj.Success)
	if err != nil {
		err = core.SDKErrorf(err, "", "success-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowScope : Scope configuration for the workflow. At least one of collections, segments, or environments must be specified.
type WorkflowScope struct {
	// Scope mode configuration. Only ALL mode is supported.
	Collections *WorkflowScopeMode `json:"collections,omitempty"`

	// Scope mode configuration. Only ALL mode is supported.
	Segments *WorkflowScopeMode `json:"segments,omitempty"`

	// List of environments where the workflow applies.
	Environments []WorkflowEnvironment `json:"environments,omitempty"`
}

// UnmarshalWorkflowScope unmarshals an instance of WorkflowScope from the specified map of raw messages.
func UnmarshalWorkflowScope(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowScope)
	err = core.UnmarshalModel(m, "collections", &obj.Collections, UnmarshalWorkflowScopeMode)
	if err != nil {
		err = core.SDKErrorf(err, "", "collections-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "segments", &obj.Segments, UnmarshalWorkflowScopeMode)
	if err != nil {
		err = core.SDKErrorf(err, "", "segments-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "environments", &obj.Environments, UnmarshalWorkflowEnvironment)
	if err != nil {
		err = core.SDKErrorf(err, "", "environments-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowScopeMode : Scope mode configuration. Only ALL mode is supported.
type WorkflowScopeMode struct {
	// Scope mode - only ALL is supported.
	Mode *string `json:"mode" validate:"required"`

	// List of IDs - always empty when mode is ALL.
	Ids []string `json:"ids" validate:"required"`
}

// Constants associated with the WorkflowScopeMode.Mode property.
// Scope mode - only ALL is supported.
const (
	WorkflowScopeMode_Mode_All = "ALL"
)

// NewWorkflowScopeMode : Instantiate WorkflowScopeMode (Generic Model Constructor)
func (*AppConfigurationV1) NewWorkflowScopeMode(mode string, ids []string) (_model *WorkflowScopeMode, err error) {
	_model = &WorkflowScopeMode{
		Mode: core.StringPtr(mode),
		Ids: ids,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalWorkflowScopeMode unmarshals an instance of WorkflowScopeMode from the specified map of raw messages.
func UnmarshalWorkflowScopeMode(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowScopeMode)
	err = core.UnmarshalPrimitive(m, "mode", &obj.Mode)
	if err != nil {
		err = core.SDKErrorf(err, "", "mode-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "ids", &obj.Ids)
	if err != nil {
		err = core.SDKErrorf(err, "", "ids-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ConfigActionGitConfigPromote : Details of the promote operation.
// This model "extends" ConfigAction
type ConfigActionGitConfigPromote struct {
	// Git commit id will be given as part of the response upon successful git operation.
	GitCommitID *string `json:"git_commit_id" validate:"required"`

	// Git commit message.
	GitCommitMessage *string `json:"git_commit_message" validate:"required"`

	// Latest time when the snapshot was synced to git.
	LastSyncTime *strfmt.DateTime `json:"last_sync_time,omitempty"`
}

func (*ConfigActionGitConfigPromote) isaConfigAction() bool {
	return true
}

// UnmarshalConfigActionGitConfigPromote unmarshals an instance of ConfigActionGitConfigPromote from the specified map of raw messages.
func UnmarshalConfigActionGitConfigPromote(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ConfigActionGitConfigPromote)
	err = core.UnmarshalPrimitive(m, "git_commit_id", &obj.GitCommitID)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_commit_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "git_commit_message", &obj.GitCommitMessage)
	if err != nil {
		err = core.SDKErrorf(err, "", "git_commit_message-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "last_sync_time", &obj.LastSyncTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "last_sync_time-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ConfigActionGitConfigRestore : Details of the restore operation.
// This model "extends" ConfigAction
type ConfigActionGitConfigRestore struct {
	// The environments array will contain the environment data and it will also contains properties array and features
	// array that belongs to that environment.
	Environments []ImportEnvironmentSchema `json:"environments" validate:"required"`

	// Segments that belongs to the features or properties.
	Segments []ImportSegmentSchema `json:"segments" validate:"required"`
}

func (*ConfigActionGitConfigRestore) isaConfigAction() bool {
	return true
}

// UnmarshalConfigActionGitConfigRestore unmarshals an instance of ConfigActionGitConfigRestore from the specified map of raw messages.
func UnmarshalConfigActionGitConfigRestore(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ConfigActionGitConfigRestore)
	err = core.UnmarshalModel(m, "environments", &obj.Environments, UnmarshalImportEnvironmentSchema)
	if err != nil {
		err = core.SDKErrorf(err, "", "environments-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "segments", &obj.Segments, UnmarshalImportSegmentSchema)
	if err != nil {
		err = core.SDKErrorf(err, "", "segments-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// CreateIntegrationMetadataCreateEnIntegrationMetadata : Metadata required to create Event Notifications integration.
// This model "extends" CreateIntegrationMetadata
type CreateIntegrationMetadataCreateEnIntegrationMetadata struct {
	// The CRN of the Event Notifications service instance.
	EventNotificationsInstanceCrn *string `json:"event_notifications_instance_crn" validate:"required"`

	// The URL endpoint of the Event Notifications service instance.
	EventNotificationsEndpoint *string `json:"event_notifications_endpoint" validate:"required"`

	// Source name. This name will be shown in your Event Notification instance sources page.
	EventNotificationsSourceName *string `json:"event_notifications_source_name" validate:"required"`

	// Source description. This description will be shown in your Event Notification instance sources page under above
	// source name.
	EventNotificationsSourceDescription *string `json:"event_notifications_source_description,omitempty"`
}

// NewCreateIntegrationMetadataCreateEnIntegrationMetadata : Instantiate CreateIntegrationMetadataCreateEnIntegrationMetadata (Generic Model Constructor)
func (*AppConfigurationV1) NewCreateIntegrationMetadataCreateEnIntegrationMetadata(eventNotificationsInstanceCrn string, eventNotificationsEndpoint string, eventNotificationsSourceName string) (_model *CreateIntegrationMetadataCreateEnIntegrationMetadata, err error) {
	_model = &CreateIntegrationMetadataCreateEnIntegrationMetadata{
		EventNotificationsInstanceCrn: core.StringPtr(eventNotificationsInstanceCrn),
		EventNotificationsEndpoint: core.StringPtr(eventNotificationsEndpoint),
		EventNotificationsSourceName: core.StringPtr(eventNotificationsSourceName),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

func (*CreateIntegrationMetadataCreateEnIntegrationMetadata) isaCreateIntegrationMetadata() bool {
	return true
}

// UnmarshalCreateIntegrationMetadataCreateEnIntegrationMetadata unmarshals an instance of CreateIntegrationMetadataCreateEnIntegrationMetadata from the specified map of raw messages.
func UnmarshalCreateIntegrationMetadataCreateEnIntegrationMetadata(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(CreateIntegrationMetadataCreateEnIntegrationMetadata)
	err = core.UnmarshalPrimitive(m, "event_notifications_instance_crn", &obj.EventNotificationsInstanceCrn)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_instance_crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_notifications_endpoint", &obj.EventNotificationsEndpoint)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_endpoint-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_notifications_source_name", &obj.EventNotificationsSourceName)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_source_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_notifications_source_description", &obj.EventNotificationsSourceDescription)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_source_description-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// CreateIntegrationMetadataCreateKmsIntegrationMetadata : Metadata required to create KMS integration.
// This model "extends" CreateIntegrationMetadata
type CreateIntegrationMetadataCreateKmsIntegrationMetadata struct {
	// The CRN of the Key Protect service instance.
	KmsInstanceCrn *string `json:"kms_instance_crn" validate:"required"`

	// The URL endpoint of Key Protect instance. Deprecated - this field is ignored. The endpoint is automatically
	// discovered from the kms_instance_crn.
	// Deprecated: this field is deprecated and may be removed in a future release.
	KmsEndpoint *string `json:"kms_endpoint,omitempty"`

	// The rootkey id of Key Protect instance.
	RootKeyID *string `json:"root_key_id" validate:"required"`
}

// NewCreateIntegrationMetadataCreateKmsIntegrationMetadata : Instantiate CreateIntegrationMetadataCreateKmsIntegrationMetadata (Generic Model Constructor)
func (*AppConfigurationV1) NewCreateIntegrationMetadataCreateKmsIntegrationMetadata(kmsInstanceCrn string, rootKeyID string) (_model *CreateIntegrationMetadataCreateKmsIntegrationMetadata, err error) {
	_model = &CreateIntegrationMetadataCreateKmsIntegrationMetadata{
		KmsInstanceCrn: core.StringPtr(kmsInstanceCrn),
		RootKeyID: core.StringPtr(rootKeyID),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

func (*CreateIntegrationMetadataCreateKmsIntegrationMetadata) isaCreateIntegrationMetadata() bool {
	return true
}

// UnmarshalCreateIntegrationMetadataCreateKmsIntegrationMetadata unmarshals an instance of CreateIntegrationMetadataCreateKmsIntegrationMetadata from the specified map of raw messages.
func UnmarshalCreateIntegrationMetadataCreateKmsIntegrationMetadata(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(CreateIntegrationMetadataCreateKmsIntegrationMetadata)
	err = core.UnmarshalPrimitive(m, "kms_instance_crn", &obj.KmsInstanceCrn)
	if err != nil {
		err = core.SDKErrorf(err, "", "kms_instance_crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "kms_endpoint", &obj.KmsEndpoint)
	if err != nil {
		err = core.SDKErrorf(err, "", "kms_endpoint-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "root_key_id", &obj.RootKeyID)
	if err != nil {
		err = core.SDKErrorf(err, "", "root_key_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// IntegrationMetadataMetadataEnIntegration : Metadata details of the retrieved EN integration.
// This model "extends" IntegrationMetadata
type IntegrationMetadataMetadataEnIntegration struct {
	// Event Notifications source id.
	EventNotificationsSourceID *string `json:"event_notifications_source_id" validate:"required"`

	// Event Notifications URL endpoint.
	EventNotificationsEndpoint *string `json:"event_notifications_endpoint" validate:"required"`

	// Event Notifications instance CRN.
	EventNotificationsInstanceCrn *string `json:"event_notifications_instance_crn" validate:"required"`
}

func (*IntegrationMetadataMetadataEnIntegration) isaIntegrationMetadata() bool {
	return true
}

// UnmarshalIntegrationMetadataMetadataEnIntegration unmarshals an instance of IntegrationMetadataMetadataEnIntegration from the specified map of raw messages.
func UnmarshalIntegrationMetadataMetadataEnIntegration(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(IntegrationMetadataMetadataEnIntegration)
	err = core.UnmarshalPrimitive(m, "event_notifications_source_id", &obj.EventNotificationsSourceID)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_source_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_notifications_endpoint", &obj.EventNotificationsEndpoint)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_endpoint-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "event_notifications_instance_crn", &obj.EventNotificationsInstanceCrn)
	if err != nil {
		err = core.SDKErrorf(err, "", "event_notifications_instance_crn-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// IntegrationMetadataMetadataKmsIntegration : Metadata details of the retrieved Key Protect integration.
// This model "extends" IntegrationMetadata
type IntegrationMetadataMetadataKmsIntegration struct {
	// Key Protect instance root key id.
	RootKeyID *string `json:"root_key_id" validate:"required"`

	// Key Protect URL endpoint.
	KmsEndpoint *string `json:"kms_endpoint" validate:"required"`

	// Key Protect instance CRN.
	KmsInstanceCrn *string `json:"kms_instance_crn" validate:"required"`

	// Key Protect instance root key status.
	KeyStatus *string `json:"key_status,omitempty"`

	// For service name "kms" the schema type is "BYOK".
	KmsSchemeType *string `json:"kms_scheme_type,omitempty"`
}

// Constants associated with the IntegrationMetadataMetadataKmsIntegration.KeyStatus property.
// Key Protect instance root key status.
const (
	IntegrationMetadataMetadataKmsIntegration_KeyStatus_NonUsableDelete = "NON_USABLE_DELETE"
	IntegrationMetadataMetadataKmsIntegration_KeyStatus_NonUsableDisable = "NON_USABLE_DISABLE"
	IntegrationMetadataMetadataKmsIntegration_KeyStatus_Usable = "USABLE"
)

func (*IntegrationMetadataMetadataKmsIntegration) isaIntegrationMetadata() bool {
	return true
}

// UnmarshalIntegrationMetadataMetadataKmsIntegration unmarshals an instance of IntegrationMetadataMetadataKmsIntegration from the specified map of raw messages.
func UnmarshalIntegrationMetadataMetadataKmsIntegration(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(IntegrationMetadataMetadataKmsIntegration)
	err = core.UnmarshalPrimitive(m, "root_key_id", &obj.RootKeyID)
	if err != nil {
		err = core.SDKErrorf(err, "", "root_key_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "kms_endpoint", &obj.KmsEndpoint)
	if err != nil {
		err = core.SDKErrorf(err, "", "kms_endpoint-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "kms_instance_crn", &obj.KmsInstanceCrn)
	if err != nil {
		err = core.SDKErrorf(err, "", "kms_instance_crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "key_status", &obj.KeyStatus)
	if err != nil {
		err = core.SDKErrorf(err, "", "key_status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "kms_scheme_type", &obj.KmsSchemeType)
	if err != nil {
		err = core.SDKErrorf(err, "", "kms_scheme_type-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ReorderFeatureRulesBySwap : ReorderFeatureRulesBySwap struct
// This model "extends" ReorderFeatureRules
type ReorderFeatureRulesBySwap struct {
	// Rules can be re-ordered either by `swap` or `move`.
	Action *string `json:"action" validate:"required"`

	// Rule id which the user want to swap.
	SourceRuleID *string `json:"source_rule_id" validate:"required"`

	// Rule id which the user want to swap.
	TargetRuleID *string `json:"target_rule_id" validate:"required"`
}

// NewReorderFeatureRulesBySwap : Instantiate ReorderFeatureRulesBySwap (Generic Model Constructor)
func (*AppConfigurationV1) NewReorderFeatureRulesBySwap(action string, sourceRuleID string, targetRuleID string) (_model *ReorderFeatureRulesBySwap, err error) {
	_model = &ReorderFeatureRulesBySwap{
		Action: core.StringPtr(action),
		SourceRuleID: core.StringPtr(sourceRuleID),
		TargetRuleID: core.StringPtr(targetRuleID),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

func (*ReorderFeatureRulesBySwap) isaReorderFeatureRules() bool {
	return true
}

// UnmarshalReorderFeatureRulesBySwap unmarshals an instance of ReorderFeatureRulesBySwap from the specified map of raw messages.
func UnmarshalReorderFeatureRulesBySwap(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ReorderFeatureRulesBySwap)
	err = core.UnmarshalPrimitive(m, "action", &obj.Action)
	if err != nil {
		err = core.SDKErrorf(err, "", "action-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "source_rule_id", &obj.SourceRuleID)
	if err != nil {
		err = core.SDKErrorf(err, "", "source_rule_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "target_rule_id", &obj.TargetRuleID)
	if err != nil {
		err = core.SDKErrorf(err, "", "target_rule_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ReorderFeatureRulesReoderFeatureRulesByMove : ReorderFeatureRulesReoderFeatureRulesByMove struct
// This model "extends" ReorderFeatureRules
type ReorderFeatureRulesReoderFeatureRulesByMove struct {
	// Rules can be re-ordered either by `swap` or `move`.
	Action *string `json:"action" validate:"required"`

	// Rule id which the user want to move.
	RuleID *string `json:"rule_id" validate:"required"`

	// specify the target order that the rule must be moved.
	Order *int64 `json:"order" validate:"required"`
}

// NewReorderFeatureRulesReoderFeatureRulesByMove : Instantiate ReorderFeatureRulesReoderFeatureRulesByMove (Generic Model Constructor)
func (*AppConfigurationV1) NewReorderFeatureRulesReoderFeatureRulesByMove(action string, ruleID string, order int64) (_model *ReorderFeatureRulesReoderFeatureRulesByMove, err error) {
	_model = &ReorderFeatureRulesReoderFeatureRulesByMove{
		Action: core.StringPtr(action),
		RuleID: core.StringPtr(ruleID),
		Order: core.Int64Ptr(order),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

func (*ReorderFeatureRulesReoderFeatureRulesByMove) isaReorderFeatureRules() bool {
	return true
}

// UnmarshalReorderFeatureRulesReoderFeatureRulesByMove unmarshals an instance of ReorderFeatureRulesReoderFeatureRulesByMove from the specified map of raw messages.
func UnmarshalReorderFeatureRulesReoderFeatureRulesByMove(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ReorderFeatureRulesReoderFeatureRulesByMove)
	err = core.UnmarshalPrimitive(m, "action", &obj.Action)
	if err != nil {
		err = core.SDKErrorf(err, "", "action-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "rule_id", &obj.RuleID)
	if err != nil {
		err = core.SDKErrorf(err, "", "rule_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "order", &obj.Order)
	if err != nil {
		err = core.SDKErrorf(err, "", "order-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowMetadataExternalServiceNowMetadata : Metadata for External ServiceNow provider.
// This model "extends" WorkflowMetadata
type WorkflowMetadataExternalServiceNowMetadata struct {
	// Approval expiration time in days.
	ApprovalExpiration *int64 `json:"approval_expiration" validate:"required"`

	// Name of the approval group in ServiceNow.
	ApprovalGroupName *string `json:"approval_group_name" validate:"required"`

	// Secret Manager secret ID for ServiceNow credentials.
	SmSecretID *string `json:"sm_secret_id" validate:"required"`

	// ServiceNow instance URL.
	WorkflowURL *string `json:"workflow_url" validate:"required"`
}

// NewWorkflowMetadataExternalServiceNowMetadata : Instantiate WorkflowMetadataExternalServiceNowMetadata (Generic Model Constructor)
func (*AppConfigurationV1) NewWorkflowMetadataExternalServiceNowMetadata(approvalExpiration int64, approvalGroupName string, smSecretID string, workflowURL string) (_model *WorkflowMetadataExternalServiceNowMetadata, err error) {
	_model = &WorkflowMetadataExternalServiceNowMetadata{
		ApprovalExpiration: core.Int64Ptr(approvalExpiration),
		ApprovalGroupName: core.StringPtr(approvalGroupName),
		SmSecretID: core.StringPtr(smSecretID),
		WorkflowURL: core.StringPtr(workflowURL),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

func (*WorkflowMetadataExternalServiceNowMetadata) isaWorkflowMetadata() bool {
	return true
}

// UnmarshalWorkflowMetadataExternalServiceNowMetadata unmarshals an instance of WorkflowMetadataExternalServiceNowMetadata from the specified map of raw messages.
func UnmarshalWorkflowMetadataExternalServiceNowMetadata(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowMetadataExternalServiceNowMetadata)
	err = core.UnmarshalPrimitive(m, "approval_expiration", &obj.ApprovalExpiration)
	if err != nil {
		err = core.SDKErrorf(err, "", "approval_expiration-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "approval_group_name", &obj.ApprovalGroupName)
	if err != nil {
		err = core.SDKErrorf(err, "", "approval_group_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "sm_secret_id", &obj.SmSecretID)
	if err != nil {
		err = core.SDKErrorf(err, "", "sm_secret_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "workflow_url", &obj.WorkflowURL)
	if err != nil {
		err = core.SDKErrorf(err, "", "workflow_url-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkflowMetadataIBMServiceNowMetadata : Metadata for IBM ServiceNow provider.
// This model "extends" WorkflowMetadata
type WorkflowMetadataIBMServiceNowMetadata struct {
	// Approval expiration time in days.
	ApprovalExpiration *int64 `json:"approval_expiration" validate:"required"`

	// List of ServiceNow approval groups that are added to the change request.
	ApprovalGroups []string `json:"approval_groups,omitempty"`

	// CRN mask for the service.
	CrnMask *string `json:"crn_mask" validate:"required"`

	// The email id to which the change request will be assigned.
	DefaultEmail *string `json:"default_email,omitempty"`

	// The ServiceNow change request environment context. If not provided, it defaults to production.
	ServiceEnvironment *string `json:"service_environment,omitempty"`

	// Secret Manager secret CRN for ServiceNow credentials.
	SmSecretCrn *string `json:"sm_secret_crn" validate:"required"`
}

// Constants associated with the WorkflowMetadataIBMServiceNowMetadata.ServiceEnvironment property.
// The ServiceNow change request environment context. If not provided, it defaults to production.
const (
	WorkflowMetadataIBMServiceNowMetadata_ServiceEnvironment_PreProd = "pre_prod"
	WorkflowMetadataIBMServiceNowMetadata_ServiceEnvironment_Production = "production"
)

// NewWorkflowMetadataIBMServiceNowMetadata : Instantiate WorkflowMetadataIBMServiceNowMetadata (Generic Model Constructor)
func (*AppConfigurationV1) NewWorkflowMetadataIBMServiceNowMetadata(approvalExpiration int64, crnMask string, smSecretCrn string) (_model *WorkflowMetadataIBMServiceNowMetadata, err error) {
	_model = &WorkflowMetadataIBMServiceNowMetadata{
		ApprovalExpiration: core.Int64Ptr(approvalExpiration),
		CrnMask: core.StringPtr(crnMask),
		SmSecretCrn: core.StringPtr(smSecretCrn),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

func (*WorkflowMetadataIBMServiceNowMetadata) isaWorkflowMetadata() bool {
	return true
}

// UnmarshalWorkflowMetadataIBMServiceNowMetadata unmarshals an instance of WorkflowMetadataIBMServiceNowMetadata from the specified map of raw messages.
func UnmarshalWorkflowMetadataIBMServiceNowMetadata(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkflowMetadataIBMServiceNowMetadata)
	err = core.UnmarshalPrimitive(m, "approval_expiration", &obj.ApprovalExpiration)
	if err != nil {
		err = core.SDKErrorf(err, "", "approval_expiration-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "approval_groups", &obj.ApprovalGroups)
	if err != nil {
		err = core.SDKErrorf(err, "", "approval_groups-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "crn_mask", &obj.CrnMask)
	if err != nil {
		err = core.SDKErrorf(err, "", "crn_mask-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "default_email", &obj.DefaultEmail)
	if err != nil {
		err = core.SDKErrorf(err, "", "default_email-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "service_environment", &obj.ServiceEnvironment)
	if err != nil {
		err = core.SDKErrorf(err, "", "service_environment-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "sm_secret_crn", &obj.SmSecretCrn)
	if err != nil {
		err = core.SDKErrorf(err, "", "sm_secret_crn-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

//
// EnvironmentsPager can be used to simplify the use of the "ListEnvironments" method.
//
type EnvironmentsPager struct {
	hasNext bool
	options *ListEnvironmentsOptions
	client  *AppConfigurationV1
	pageContext struct {
		next *int64
	}
}

// NewEnvironmentsPager returns a new EnvironmentsPager instance.
func (appConfiguration *AppConfigurationV1) NewEnvironmentsPager(options *ListEnvironmentsOptions) (pager *EnvironmentsPager, err error) {
	if options.Offset != nil && *options.Offset != 0 {
		err = core.SDKErrorf(nil, "the 'options.Offset' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &EnvironmentsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  appConfiguration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *EnvironmentsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *EnvironmentsPager) GetNextWithContext(ctx context.Context) (page []Environment, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Offset = pager.pageContext.next

	var result *EnvironmentList
	result, _, err = pager.client.ListEnvironmentsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *int64
	if result.Next != nil {
		var offset *int64
		offset, err = core.GetQueryParamAsInt(result.Next.Href, "offset")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'offset' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = offset
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Environments

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *EnvironmentsPager) GetAllWithContext(ctx context.Context) (allItems []Environment, err error) {
	for pager.HasNext() {
		var nextPage []Environment
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *EnvironmentsPager) GetNext() (page []Environment, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *EnvironmentsPager) GetAll() (allItems []Environment, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// CollectionsPager can be used to simplify the use of the "ListCollections" method.
//
type CollectionsPager struct {
	hasNext bool
	options *ListCollectionsOptions
	client  *AppConfigurationV1
	pageContext struct {
		next *int64
	}
}

// NewCollectionsPager returns a new CollectionsPager instance.
func (appConfiguration *AppConfigurationV1) NewCollectionsPager(options *ListCollectionsOptions) (pager *CollectionsPager, err error) {
	if options.Offset != nil && *options.Offset != 0 {
		err = core.SDKErrorf(nil, "the 'options.Offset' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &CollectionsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  appConfiguration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *CollectionsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *CollectionsPager) GetNextWithContext(ctx context.Context) (page []Collection, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Offset = pager.pageContext.next

	var result *CollectionList
	result, _, err = pager.client.ListCollectionsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *int64
	if result.Next != nil {
		var offset *int64
		offset, err = core.GetQueryParamAsInt(result.Next.Href, "offset")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'offset' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = offset
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Collections

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *CollectionsPager) GetAllWithContext(ctx context.Context) (allItems []Collection, err error) {
	for pager.HasNext() {
		var nextPage []Collection
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *CollectionsPager) GetNext() (page []Collection, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *CollectionsPager) GetAll() (allItems []Collection, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// FeaturesPager can be used to simplify the use of the "ListFeatures" method.
//
type FeaturesPager struct {
	hasNext bool
	options *ListFeaturesOptions
	client  *AppConfigurationV1
	pageContext struct {
		next *int64
	}
}

// NewFeaturesPager returns a new FeaturesPager instance.
func (appConfiguration *AppConfigurationV1) NewFeaturesPager(options *ListFeaturesOptions) (pager *FeaturesPager, err error) {
	if options.Offset != nil && *options.Offset != 0 {
		err = core.SDKErrorf(nil, "the 'options.Offset' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &FeaturesPager{
		hasNext: true,
		options: &optionsCopy,
		client:  appConfiguration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *FeaturesPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *FeaturesPager) GetNextWithContext(ctx context.Context) (page []Feature, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Offset = pager.pageContext.next

	var result *FeaturesList
	result, _, err = pager.client.ListFeaturesWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *int64
	if result.Next != nil {
		var offset *int64
		offset, err = core.GetQueryParamAsInt(result.Next.Href, "offset")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'offset' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = offset
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Features

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *FeaturesPager) GetAllWithContext(ctx context.Context) (allItems []Feature, err error) {
	for pager.HasNext() {
		var nextPage []Feature
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *FeaturesPager) GetNext() (page []Feature, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *FeaturesPager) GetAll() (allItems []Feature, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// PropertiesPager can be used to simplify the use of the "ListProperties" method.
//
type PropertiesPager struct {
	hasNext bool
	options *ListPropertiesOptions
	client  *AppConfigurationV1
	pageContext struct {
		next *int64
	}
}

// NewPropertiesPager returns a new PropertiesPager instance.
func (appConfiguration *AppConfigurationV1) NewPropertiesPager(options *ListPropertiesOptions) (pager *PropertiesPager, err error) {
	if options.Offset != nil && *options.Offset != 0 {
		err = core.SDKErrorf(nil, "the 'options.Offset' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &PropertiesPager{
		hasNext: true,
		options: &optionsCopy,
		client:  appConfiguration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *PropertiesPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *PropertiesPager) GetNextWithContext(ctx context.Context) (page []Property, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Offset = pager.pageContext.next

	var result *PropertiesList
	result, _, err = pager.client.ListPropertiesWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *int64
	if result.Next != nil {
		var offset *int64
		offset, err = core.GetQueryParamAsInt(result.Next.Href, "offset")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'offset' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = offset
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Properties

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *PropertiesPager) GetAllWithContext(ctx context.Context) (allItems []Property, err error) {
	for pager.HasNext() {
		var nextPage []Property
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *PropertiesPager) GetNext() (page []Property, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *PropertiesPager) GetAll() (allItems []Property, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// SegmentsPager can be used to simplify the use of the "ListSegments" method.
//
type SegmentsPager struct {
	hasNext bool
	options *ListSegmentsOptions
	client  *AppConfigurationV1
	pageContext struct {
		next *int64
	}
}

// NewSegmentsPager returns a new SegmentsPager instance.
func (appConfiguration *AppConfigurationV1) NewSegmentsPager(options *ListSegmentsOptions) (pager *SegmentsPager, err error) {
	if options.Offset != nil && *options.Offset != 0 {
		err = core.SDKErrorf(nil, "the 'options.Offset' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &SegmentsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  appConfiguration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *SegmentsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *SegmentsPager) GetNextWithContext(ctx context.Context) (page []Segment, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Offset = pager.pageContext.next

	var result *SegmentsList
	result, _, err = pager.client.ListSegmentsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *int64
	if result.Next != nil {
		var offset *int64
		offset, err = core.GetQueryParamAsInt(result.Next.Href, "offset")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'offset' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = offset
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Segments

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *SegmentsPager) GetAllWithContext(ctx context.Context) (allItems []Segment, err error) {
	for pager.HasNext() {
		var nextPage []Segment
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *SegmentsPager) GetNext() (page []Segment, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *SegmentsPager) GetAll() (allItems []Segment, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// GitconfigsPager can be used to simplify the use of the "ListGitconfigs" method.
//
type GitconfigsPager struct {
	hasNext bool
	options *ListGitconfigsOptions
	client  *AppConfigurationV1
	pageContext struct {
		next *int64
	}
}

// NewGitconfigsPager returns a new GitconfigsPager instance.
func (appConfiguration *AppConfigurationV1) NewGitconfigsPager(options *ListGitconfigsOptions) (pager *GitconfigsPager, err error) {
	if options.Offset != nil && *options.Offset != 0 {
		err = core.SDKErrorf(nil, "the 'options.Offset' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &GitconfigsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  appConfiguration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *GitconfigsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *GitconfigsPager) GetNextWithContext(ctx context.Context) (page []GitConfig, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Offset = pager.pageContext.next

	var result *GitConfigList
	result, _, err = pager.client.ListGitconfigsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *int64
	if result.Next != nil {
		var offset *int64
		offset, err = core.GetQueryParamAsInt(result.Next.Href, "offset")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'offset' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = offset
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.GitConfig

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *GitconfigsPager) GetAllWithContext(ctx context.Context) (allItems []GitConfig, err error) {
	for pager.HasNext() {
		var nextPage []GitConfig
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *GitconfigsPager) GetNext() (page []GitConfig, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *GitconfigsPager) GetAll() (allItems []GitConfig, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// IntegrationsPager can be used to simplify the use of the "ListIntegrations" method.
//
type IntegrationsPager struct {
	hasNext bool
	options *ListIntegrationsOptions
	client  *AppConfigurationV1
	pageContext struct {
		next *int64
	}
}

// NewIntegrationsPager returns a new IntegrationsPager instance.
func (appConfiguration *AppConfigurationV1) NewIntegrationsPager(options *ListIntegrationsOptions) (pager *IntegrationsPager, err error) {
	if options.Offset != nil && *options.Offset != 0 {
		err = core.SDKErrorf(nil, "the 'options.Offset' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &IntegrationsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  appConfiguration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *IntegrationsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *IntegrationsPager) GetNextWithContext(ctx context.Context) (page []Integration, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Offset = pager.pageContext.next

	var result *IntegrationList
	result, _, err = pager.client.ListIntegrationsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *int64
	if result.Next != nil {
		var offset *int64
		offset, err = core.GetQueryParamAsInt(result.Next.Href, "offset")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'offset' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = offset
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Integrations

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *IntegrationsPager) GetAllWithContext(ctx context.Context) (allItems []Integration, err error) {
	for pager.HasNext() {
		var nextPage []Integration
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *IntegrationsPager) GetNext() (page []Integration, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *IntegrationsPager) GetAll() (allItems []Integration, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// WorkflowConfigsPager can be used to simplify the use of the "ListWorkflowConfigs" method.
//
type WorkflowConfigsPager struct {
	hasNext bool
	options *ListWorkflowConfigsOptions
	client  *AppConfigurationV1
	pageContext struct {
		next *int64
	}
}

// NewWorkflowConfigsPager returns a new WorkflowConfigsPager instance.
func (appConfiguration *AppConfigurationV1) NewWorkflowConfigsPager(options *ListWorkflowConfigsOptions) (pager *WorkflowConfigsPager, err error) {
	if options.Offset != nil && *options.Offset != 0 {
		err = core.SDKErrorf(nil, "the 'options.Offset' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &WorkflowConfigsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  appConfiguration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *WorkflowConfigsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *WorkflowConfigsPager) GetNextWithContext(ctx context.Context) (page []WorkflowConfigResponse, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Offset = pager.pageContext.next

	var result *WorkflowConfigsList
	result, _, err = pager.client.ListWorkflowConfigsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *int64
	if result.Next != nil {
		var offset *int64
		offset, err = core.GetQueryParamAsInt(result.Next.Href, "offset")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'offset' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = offset
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.WorkflowConfigs

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *WorkflowConfigsPager) GetAllWithContext(ctx context.Context) (allItems []WorkflowConfigResponse, err error) {
	for pager.HasNext() {
		var nextPage []WorkflowConfigResponse
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *WorkflowConfigsPager) GetNext() (page []WorkflowConfigResponse, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *WorkflowConfigsPager) GetAll() (allItems []WorkflowConfigResponse, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// GuardedRolloutsPager can be used to simplify the use of the "ListGuardedRollouts" method.
//
type GuardedRolloutsPager struct {
	hasNext bool
	options *ListGuardedRolloutsOptions
	client  *AppConfigurationV1
	pageContext struct {
		next *int64
	}
}

// NewGuardedRolloutsPager returns a new GuardedRolloutsPager instance.
func (appConfiguration *AppConfigurationV1) NewGuardedRolloutsPager(options *ListGuardedRolloutsOptions) (pager *GuardedRolloutsPager, err error) {
	if options.Offset != nil && *options.Offset != 0 {
		err = core.SDKErrorf(nil, "the 'options.Offset' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &GuardedRolloutsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  appConfiguration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *GuardedRolloutsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *GuardedRolloutsPager) GetNextWithContext(ctx context.Context) (page []GuardedRollout, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Offset = pager.pageContext.next

	var result *GuardedRolloutsList
	result, _, err = pager.client.ListGuardedRolloutsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *int64
	if result.Next != nil {
		var offset *int64
		offset, err = core.GetQueryParamAsInt(result.Next.Href, "offset")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'offset' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = offset
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.GuardedRollouts

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *GuardedRolloutsPager) GetAllWithContext(ctx context.Context) (allItems []GuardedRollout, err error) {
	for pager.HasNext() {
		var nextPage []GuardedRollout
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *GuardedRolloutsPager) GetNext() (page []GuardedRollout, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *GuardedRolloutsPager) GetAll() (allItems []GuardedRollout, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// MetricsPager can be used to simplify the use of the "ListMetrics" method.
//
type MetricsPager struct {
	hasNext bool
	options *ListMetricsOptions
	client  *AppConfigurationV1
	pageContext struct {
		next *int64
	}
}

// NewMetricsPager returns a new MetricsPager instance.
func (appConfiguration *AppConfigurationV1) NewMetricsPager(options *ListMetricsOptions) (pager *MetricsPager, err error) {
	if options.Offset != nil && *options.Offset != 0 {
		err = core.SDKErrorf(nil, "the 'options.Offset' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &MetricsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  appConfiguration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *MetricsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *MetricsPager) GetNextWithContext(ctx context.Context) (page []MetricDetail, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Offset = pager.pageContext.next

	var result *MetricsList
	result, _, err = pager.client.ListMetricsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *int64
	if result.Next != nil {
		var offset *int64
		offset, err = core.GetQueryParamAsInt(result.Next.Href, "offset")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'offset' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = offset
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Metrics

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *MetricsPager) GetAllWithContext(ctx context.Context) (allItems []MetricDetail, err error) {
	for pager.HasNext() {
		var nextPage []MetricDetail
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *MetricsPager) GetNext() (page []MetricDetail, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *MetricsPager) GetAll() (allItems []MetricDetail, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}
