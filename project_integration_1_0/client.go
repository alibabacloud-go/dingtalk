// This file is auto-generated, don't edit it. Thanks.
package project_integration_1_0

import (
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	gatewayclient "github.com/alibabacloud-go/gateway-dingtalk/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
)

type AddAttendeeToEventGroupHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s AddAttendeeToEventGroupHeaders) String() string {
	return tea.Prettify(s)
}

func (s AddAttendeeToEventGroupHeaders) GoString() string {
	return s.String()
}

func (s *AddAttendeeToEventGroupHeaders) SetCommonHeaders(v map[string]*string) *AddAttendeeToEventGroupHeaders {
	s.CommonHeaders = v
	return s
}

func (s *AddAttendeeToEventGroupHeaders) SetXAcsDingtalkAccessToken(v string) *AddAttendeeToEventGroupHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type AddAttendeeToEventGroupRequest struct {
}

func (s AddAttendeeToEventGroupRequest) String() string {
	return tea.Prettify(s)
}

func (s AddAttendeeToEventGroupRequest) GoString() string {
	return s.String()
}

type AddAttendeeToEventGroupResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       map[string]interface{} `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddAttendeeToEventGroupResponse) String() string {
	return tea.Prettify(s)
}

func (s AddAttendeeToEventGroupResponse) GoString() string {
	return s.String()
}

func (s *AddAttendeeToEventGroupResponse) SetHeaders(v map[string]*string) *AddAttendeeToEventGroupResponse {
	s.Headers = v
	return s
}

func (s *AddAttendeeToEventGroupResponse) SetStatusCode(v int32) *AddAttendeeToEventGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *AddAttendeeToEventGroupResponse) SetBody(v map[string]interface{}) *AddAttendeeToEventGroupResponse {
	s.Body = v
	return s
}

type CreateEventGroupHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateEventGroupHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateEventGroupHeaders) GoString() string {
	return s.String()
}

func (s *CreateEventGroupHeaders) SetCommonHeaders(v map[string]*string) *CreateEventGroupHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateEventGroupHeaders) SetXAcsDingtalkAccessToken(v string) *CreateEventGroupHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateEventGroupRequest struct {
}

func (s CreateEventGroupRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateEventGroupRequest) GoString() string {
	return s.String()
}

type CreateEventGroupResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       map[string]interface{} `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateEventGroupResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateEventGroupResponse) GoString() string {
	return s.String()
}

func (s *CreateEventGroupResponse) SetHeaders(v map[string]*string) *CreateEventGroupResponse {
	s.Headers = v
	return s
}

func (s *CreateEventGroupResponse) SetStatusCode(v int32) *CreateEventGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateEventGroupResponse) SetBody(v map[string]interface{}) *CreateEventGroupResponse {
	s.Body = v
	return s
}

type SendInteractiveCardHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s SendInteractiveCardHeaders) String() string {
	return tea.Prettify(s)
}

func (s SendInteractiveCardHeaders) GoString() string {
	return s.String()
}

func (s *SendInteractiveCardHeaders) SetCommonHeaders(v map[string]*string) *SendInteractiveCardHeaders {
	s.CommonHeaders = v
	return s
}

func (s *SendInteractiveCardHeaders) SetXAcsDingtalkAccessToken(v string) *SendInteractiveCardHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type SendInteractiveCardRequest struct {
}

func (s SendInteractiveCardRequest) String() string {
	return tea.Prettify(s)
}

func (s SendInteractiveCardRequest) GoString() string {
	return s.String()
}

type SendInteractiveCardResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       map[string]interface{} `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SendInteractiveCardResponse) String() string {
	return tea.Prettify(s)
}

func (s SendInteractiveCardResponse) GoString() string {
	return s.String()
}

func (s *SendInteractiveCardResponse) SetHeaders(v map[string]*string) *SendInteractiveCardResponse {
	s.Headers = v
	return s
}

func (s *SendInteractiveCardResponse) SetStatusCode(v int32) *SendInteractiveCardResponse {
	s.StatusCode = &v
	return s
}

func (s *SendInteractiveCardResponse) SetBody(v map[string]interface{}) *SendInteractiveCardResponse {
	s.Body = v
	return s
}

type SendSingleInteractiveCardHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s SendSingleInteractiveCardHeaders) String() string {
	return tea.Prettify(s)
}

func (s SendSingleInteractiveCardHeaders) GoString() string {
	return s.String()
}

func (s *SendSingleInteractiveCardHeaders) SetCommonHeaders(v map[string]*string) *SendSingleInteractiveCardHeaders {
	s.CommonHeaders = v
	return s
}

func (s *SendSingleInteractiveCardHeaders) SetXAcsDingtalkAccessToken(v string) *SendSingleInteractiveCardHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type SendSingleInteractiveCardRequest struct {
}

func (s SendSingleInteractiveCardRequest) String() string {
	return tea.Prettify(s)
}

func (s SendSingleInteractiveCardRequest) GoString() string {
	return s.String()
}

type SendSingleInteractiveCardResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       map[string]interface{} `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SendSingleInteractiveCardResponse) String() string {
	return tea.Prettify(s)
}

func (s SendSingleInteractiveCardResponse) GoString() string {
	return s.String()
}

func (s *SendSingleInteractiveCardResponse) SetHeaders(v map[string]*string) *SendSingleInteractiveCardResponse {
	s.Headers = v
	return s
}

func (s *SendSingleInteractiveCardResponse) SetStatusCode(v int32) *SendSingleInteractiveCardResponse {
	s.StatusCode = &v
	return s
}

func (s *SendSingleInteractiveCardResponse) SetBody(v map[string]interface{}) *SendSingleInteractiveCardResponse {
	s.Body = v
	return s
}

type UpdateInteractiveCardHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s UpdateInteractiveCardHeaders) String() string {
	return tea.Prettify(s)
}

func (s UpdateInteractiveCardHeaders) GoString() string {
	return s.String()
}

func (s *UpdateInteractiveCardHeaders) SetCommonHeaders(v map[string]*string) *UpdateInteractiveCardHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UpdateInteractiveCardHeaders) SetXAcsDingtalkAccessToken(v string) *UpdateInteractiveCardHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type UpdateInteractiveCardRequest struct {
}

func (s UpdateInteractiveCardRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateInteractiveCardRequest) GoString() string {
	return s.String()
}

type UpdateInteractiveCardResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       map[string]interface{} `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateInteractiveCardResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateInteractiveCardResponse) GoString() string {
	return s.String()
}

func (s *UpdateInteractiveCardResponse) SetHeaders(v map[string]*string) *UpdateInteractiveCardResponse {
	s.Headers = v
	return s
}

func (s *UpdateInteractiveCardResponse) SetStatusCode(v int32) *UpdateInteractiveCardResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateInteractiveCardResponse) SetBody(v map[string]interface{}) *UpdateInteractiveCardResponse {
	s.Body = v
	return s
}

type Client struct {
	openapi.Client
}

func NewClient(config *openapi.Config) (*Client, error) {
	client := new(Client)
	err := client.Init(config)
	return client, err
}

func (client *Client) Init(config *openapi.Config) (_err error) {
	_err = client.Client.Init(config)
	if _err != nil {
		return _err
	}
	client.ProductId = tea.String("dingtalk")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = tea.String("")
	if tea.BoolValue(util.Empty(client.Endpoint)) {
		client.Endpoint = tea.String("api.dingtalk.com")
	}

	return nil
}

// Summary:
//
// 在项目事件会话中加人
//
// @param request - AddAttendeeToEventGroupRequest
//
// @param headers - AddAttendeeToEventGroupHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddAttendeeToEventGroupResponse
func (client *Client) AddAttendeeToEventGroupWithOptions(userId *string, groupId *string, request *AddAttendeeToEventGroupRequest, headers *AddAttendeeToEventGroupHeaders, runtime *util.RuntimeOptions) (_result *AddAttendeeToEventGroupResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	realHeaders := make(map[string]*string)
	if !tea.BoolValue(util.IsUnset(headers.CommonHeaders)) {
		realHeaders = headers.CommonHeaders
	}

	if !tea.BoolValue(util.IsUnset(headers.XAcsDingtalkAccessToken)) {
		realHeaders["x-acs-dingtalk-access-token"] = util.ToJSONString(headers.XAcsDingtalkAccessToken)
	}

	req := &openapi.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapi.Params{
		Action:      tea.String("AddAttendeeToEventGroup"),
		Version:     tea.String("projectIntegration_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/projectIntegration/users/" + tea.StringValue(userId) + "/eventGroups/" + tea.StringValue(groupId) + "/members"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("json"),
		BodyType:    tea.String("json"),
	}
	_result = &AddAttendeeToEventGroupResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 在项目事件会话中加人
//
// @param request - AddAttendeeToEventGroupRequest
//
// @return AddAttendeeToEventGroupResponse
func (client *Client) AddAttendeeToEventGroup(userId *string, groupId *string, request *AddAttendeeToEventGroupRequest) (_result *AddAttendeeToEventGroupResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &AddAttendeeToEventGroupHeaders{}
	_result = &AddAttendeeToEventGroupResponse{}
	_body, _err := client.AddAttendeeToEventGroupWithOptions(userId, groupId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建项目事件会话
//
// @param request - CreateEventGroupRequest
//
// @param headers - CreateEventGroupHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateEventGroupResponse
func (client *Client) CreateEventGroupWithOptions(userId *string, request *CreateEventGroupRequest, headers *CreateEventGroupHeaders, runtime *util.RuntimeOptions) (_result *CreateEventGroupResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	realHeaders := make(map[string]*string)
	if !tea.BoolValue(util.IsUnset(headers.CommonHeaders)) {
		realHeaders = headers.CommonHeaders
	}

	if !tea.BoolValue(util.IsUnset(headers.XAcsDingtalkAccessToken)) {
		realHeaders["x-acs-dingtalk-access-token"] = util.ToJSONString(headers.XAcsDingtalkAccessToken)
	}

	req := &openapi.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapi.Params{
		Action:      tea.String("CreateEventGroup"),
		Version:     tea.String("projectIntegration_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/projectIntegration/users/" + tea.StringValue(userId) + "/eventGroups"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("json"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateEventGroupResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建项目事件会话
//
// @param request - CreateEventGroupRequest
//
// @return CreateEventGroupResponse
func (client *Client) CreateEventGroup(userId *string, request *CreateEventGroupRequest) (_result *CreateEventGroupResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateEventGroupHeaders{}
	_result = &CreateEventGroupResponse{}
	_body, _err := client.CreateEventGroupWithOptions(userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 在群会话发送项目卡片消息
//
// @param request - SendInteractiveCardRequest
//
// @param headers - SendInteractiveCardHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendInteractiveCardResponse
func (client *Client) SendInteractiveCardWithOptions(userId *string, request *SendInteractiveCardRequest, headers *SendInteractiveCardHeaders, runtime *util.RuntimeOptions) (_result *SendInteractiveCardResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	realHeaders := make(map[string]*string)
	if !tea.BoolValue(util.IsUnset(headers.CommonHeaders)) {
		realHeaders = headers.CommonHeaders
	}

	if !tea.BoolValue(util.IsUnset(headers.XAcsDingtalkAccessToken)) {
		realHeaders["x-acs-dingtalk-access-token"] = util.ToJSONString(headers.XAcsDingtalkAccessToken)
	}

	req := &openapi.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapi.Params{
		Action:      tea.String("SendInteractiveCard"),
		Version:     tea.String("projectIntegration_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/projectIntegration/users/" + tea.StringValue(userId) + "/groupChatCardMessages"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("json"),
		BodyType:    tea.String("json"),
	}
	_result = &SendInteractiveCardResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 在群会话发送项目卡片消息
//
// @param request - SendInteractiveCardRequest
//
// @return SendInteractiveCardResponse
func (client *Client) SendInteractiveCard(userId *string, request *SendInteractiveCardRequest) (_result *SendInteractiveCardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &SendInteractiveCardHeaders{}
	_result = &SendInteractiveCardResponse{}
	_body, _err := client.SendInteractiveCardWithOptions(userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 单聊会话发送项目卡片消息
//
// @param request - SendSingleInteractiveCardRequest
//
// @param headers - SendSingleInteractiveCardHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendSingleInteractiveCardResponse
func (client *Client) SendSingleInteractiveCardWithOptions(userId *string, request *SendSingleInteractiveCardRequest, headers *SendSingleInteractiveCardHeaders, runtime *util.RuntimeOptions) (_result *SendSingleInteractiveCardResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	realHeaders := make(map[string]*string)
	if !tea.BoolValue(util.IsUnset(headers.CommonHeaders)) {
		realHeaders = headers.CommonHeaders
	}

	if !tea.BoolValue(util.IsUnset(headers.XAcsDingtalkAccessToken)) {
		realHeaders["x-acs-dingtalk-access-token"] = util.ToJSONString(headers.XAcsDingtalkAccessToken)
	}

	req := &openapi.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapi.Params{
		Action:      tea.String("SendSingleInteractiveCard"),
		Version:     tea.String("projectIntegration_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/projectIntegration/users/" + tea.StringValue(userId) + "/singleChatCardMessages"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("json"),
		BodyType:    tea.String("json"),
	}
	_result = &SendSingleInteractiveCardResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 单聊会话发送项目卡片消息
//
// @param request - SendSingleInteractiveCardRequest
//
// @return SendSingleInteractiveCardResponse
func (client *Client) SendSingleInteractiveCard(userId *string, request *SendSingleInteractiveCardRequest) (_result *SendSingleInteractiveCardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &SendSingleInteractiveCardHeaders{}
	_result = &SendSingleInteractiveCardResponse{}
	_body, _err := client.SendSingleInteractiveCardWithOptions(userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 更新项目卡片消息
//
// @param request - UpdateInteractiveCardRequest
//
// @param headers - UpdateInteractiveCardHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateInteractiveCardResponse
func (client *Client) UpdateInteractiveCardWithOptions(userId *string, request *UpdateInteractiveCardRequest, headers *UpdateInteractiveCardHeaders, runtime *util.RuntimeOptions) (_result *UpdateInteractiveCardResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	realHeaders := make(map[string]*string)
	if !tea.BoolValue(util.IsUnset(headers.CommonHeaders)) {
		realHeaders = headers.CommonHeaders
	}

	if !tea.BoolValue(util.IsUnset(headers.XAcsDingtalkAccessToken)) {
		realHeaders["x-acs-dingtalk-access-token"] = util.ToJSONString(headers.XAcsDingtalkAccessToken)
	}

	req := &openapi.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapi.Params{
		Action:      tea.String("UpdateInteractiveCard"),
		Version:     tea.String("projectIntegration_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/projectIntegration/users/" + tea.StringValue(userId) + "/cardMessages"),
		Method:      tea.String("PUT"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("json"),
		BodyType:    tea.String("json"),
	}
	_result = &UpdateInteractiveCardResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 更新项目卡片消息
//
// @param request - UpdateInteractiveCardRequest
//
// @return UpdateInteractiveCardResponse
func (client *Client) UpdateInteractiveCard(userId *string, request *UpdateInteractiveCardRequest) (_result *UpdateInteractiveCardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &UpdateInteractiveCardHeaders{}
	_result = &UpdateInteractiveCardResponse{}
	_body, _err := client.UpdateInteractiveCardWithOptions(userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
