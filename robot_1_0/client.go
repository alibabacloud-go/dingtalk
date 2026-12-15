// This file is auto-generated, don't edit it. Thanks.
package robot_1_0

import (
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	gatewayclient "github.com/alibabacloud-go/gateway-dingtalk/client"
	openapiutil "github.com/alibabacloud-go/openapi-util/service"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
)

type AddOrgRobotInstanceToGroupHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s AddOrgRobotInstanceToGroupHeaders) String() string {
	return tea.Prettify(s)
}

func (s AddOrgRobotInstanceToGroupHeaders) GoString() string {
	return s.String()
}

func (s *AddOrgRobotInstanceToGroupHeaders) SetCommonHeaders(v map[string]*string) *AddOrgRobotInstanceToGroupHeaders {
	s.CommonHeaders = v
	return s
}

func (s *AddOrgRobotInstanceToGroupHeaders) SetXAcsDingtalkAccessToken(v string) *AddOrgRobotInstanceToGroupHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type AddOrgRobotInstanceToGroupRequest struct {
	// This parameter is required.
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
	// This parameter is required.
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s AddOrgRobotInstanceToGroupRequest) String() string {
	return tea.Prettify(s)
}

func (s AddOrgRobotInstanceToGroupRequest) GoString() string {
	return s.String()
}

func (s *AddOrgRobotInstanceToGroupRequest) SetOpenConversationId(v string) *AddOrgRobotInstanceToGroupRequest {
	s.OpenConversationId = &v
	return s
}

func (s *AddOrgRobotInstanceToGroupRequest) SetRobotCode(v string) *AddOrgRobotInstanceToGroupRequest {
	s.RobotCode = &v
	return s
}

type AddOrgRobotInstanceToGroupResponseBody struct {
	Result *bool `json:"result,omitempty" xml:"result,omitempty"`
}

func (s AddOrgRobotInstanceToGroupResponseBody) String() string {
	return tea.Prettify(s)
}

func (s AddOrgRobotInstanceToGroupResponseBody) GoString() string {
	return s.String()
}

func (s *AddOrgRobotInstanceToGroupResponseBody) SetResult(v bool) *AddOrgRobotInstanceToGroupResponseBody {
	s.Result = &v
	return s
}

type AddOrgRobotInstanceToGroupResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddOrgRobotInstanceToGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddOrgRobotInstanceToGroupResponse) String() string {
	return tea.Prettify(s)
}

func (s AddOrgRobotInstanceToGroupResponse) GoString() string {
	return s.String()
}

func (s *AddOrgRobotInstanceToGroupResponse) SetHeaders(v map[string]*string) *AddOrgRobotInstanceToGroupResponse {
	s.Headers = v
	return s
}

func (s *AddOrgRobotInstanceToGroupResponse) SetStatusCode(v int32) *AddOrgRobotInstanceToGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *AddOrgRobotInstanceToGroupResponse) SetBody(v *AddOrgRobotInstanceToGroupResponseBody) *AddOrgRobotInstanceToGroupResponse {
	s.Body = v
	return s
}

type BatchOTOQueryHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s BatchOTOQueryHeaders) String() string {
	return tea.Prettify(s)
}

func (s BatchOTOQueryHeaders) GoString() string {
	return s.String()
}

func (s *BatchOTOQueryHeaders) SetCommonHeaders(v map[string]*string) *BatchOTOQueryHeaders {
	s.CommonHeaders = v
	return s
}

func (s *BatchOTOQueryHeaders) SetXAcsDingtalkAccessToken(v string) *BatchOTOQueryHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type BatchOTOQueryRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// asdfasdfasdf
	ProcessQueryKey *string `json:"processQueryKey,omitempty" xml:"processQueryKey,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// dingcxx5317
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s BatchOTOQueryRequest) String() string {
	return tea.Prettify(s)
}

func (s BatchOTOQueryRequest) GoString() string {
	return s.String()
}

func (s *BatchOTOQueryRequest) SetProcessQueryKey(v string) *BatchOTOQueryRequest {
	s.ProcessQueryKey = &v
	return s
}

func (s *BatchOTOQueryRequest) SetRobotCode(v string) *BatchOTOQueryRequest {
	s.RobotCode = &v
	return s
}

type BatchOTOQueryResponseBody struct {
	MessageReadInfoList []*BatchOTOQueryResponseBodyMessageReadInfoList `json:"messageReadInfoList,omitempty" xml:"messageReadInfoList,omitempty" type:"Repeated"`
	// example:
	//
	// SUCESS
	SendStatus *string `json:"sendStatus,omitempty" xml:"sendStatus,omitempty"`
}

func (s BatchOTOQueryResponseBody) String() string {
	return tea.Prettify(s)
}

func (s BatchOTOQueryResponseBody) GoString() string {
	return s.String()
}

func (s *BatchOTOQueryResponseBody) SetMessageReadInfoList(v []*BatchOTOQueryResponseBodyMessageReadInfoList) *BatchOTOQueryResponseBody {
	s.MessageReadInfoList = v
	return s
}

func (s *BatchOTOQueryResponseBody) SetSendStatus(v string) *BatchOTOQueryResponseBody {
	s.SendStatus = &v
	return s
}

type BatchOTOQueryResponseBodyMessageReadInfoList struct {
	// This parameter is required.
	//
	// example:
	//
	// 曲大岳
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// READ
	ReadStatus *string `json:"readStatus,omitempty" xml:"readStatus,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 1433138400000
	ReadTimestamp *int64 `json:"readTimestamp,omitempty" xml:"readTimestamp,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 201382020
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s BatchOTOQueryResponseBodyMessageReadInfoList) String() string {
	return tea.Prettify(s)
}

func (s BatchOTOQueryResponseBodyMessageReadInfoList) GoString() string {
	return s.String()
}

func (s *BatchOTOQueryResponseBodyMessageReadInfoList) SetName(v string) *BatchOTOQueryResponseBodyMessageReadInfoList {
	s.Name = &v
	return s
}

func (s *BatchOTOQueryResponseBodyMessageReadInfoList) SetReadStatus(v string) *BatchOTOQueryResponseBodyMessageReadInfoList {
	s.ReadStatus = &v
	return s
}

func (s *BatchOTOQueryResponseBodyMessageReadInfoList) SetReadTimestamp(v int64) *BatchOTOQueryResponseBodyMessageReadInfoList {
	s.ReadTimestamp = &v
	return s
}

func (s *BatchOTOQueryResponseBodyMessageReadInfoList) SetUserId(v string) *BatchOTOQueryResponseBodyMessageReadInfoList {
	s.UserId = &v
	return s
}

type BatchOTOQueryResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchOTOQueryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchOTOQueryResponse) String() string {
	return tea.Prettify(s)
}

func (s BatchOTOQueryResponse) GoString() string {
	return s.String()
}

func (s *BatchOTOQueryResponse) SetHeaders(v map[string]*string) *BatchOTOQueryResponse {
	s.Headers = v
	return s
}

func (s *BatchOTOQueryResponse) SetStatusCode(v int32) *BatchOTOQueryResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchOTOQueryResponse) SetBody(v *BatchOTOQueryResponseBody) *BatchOTOQueryResponse {
	s.Body = v
	return s
}

type BatchRecallGroupHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s BatchRecallGroupHeaders) String() string {
	return tea.Prettify(s)
}

func (s BatchRecallGroupHeaders) GoString() string {
	return s.String()
}

func (s *BatchRecallGroupHeaders) SetCommonHeaders(v map[string]*string) *BatchRecallGroupHeaders {
	s.CommonHeaders = v
	return s
}

func (s *BatchRecallGroupHeaders) SetXAcsDingtalkAccessToken(v string) *BatchRecallGroupHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type BatchRecallGroupRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// dingXXXXXXXXXX
	ChatbotId *string `json:"chatbotId,omitempty" xml:"chatbotId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// cidfCSpXXXXXXXXXXXchatbotId
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
	// This parameter is required.
	ProcessQueryKeys []*string `json:"processQueryKeys,omitempty" xml:"processQueryKeys,omitempty" type:"Repeated"`
}

func (s BatchRecallGroupRequest) String() string {
	return tea.Prettify(s)
}

func (s BatchRecallGroupRequest) GoString() string {
	return s.String()
}

func (s *BatchRecallGroupRequest) SetChatbotId(v string) *BatchRecallGroupRequest {
	s.ChatbotId = &v
	return s
}

func (s *BatchRecallGroupRequest) SetOpenConversationId(v string) *BatchRecallGroupRequest {
	s.OpenConversationId = &v
	return s
}

func (s *BatchRecallGroupRequest) SetProcessQueryKeys(v []*string) *BatchRecallGroupRequest {
	s.ProcessQueryKeys = v
	return s
}

type BatchRecallGroupResponseBody struct {
	// This parameter is required.
	//
	// example:
	//
	// 5fe11095f46315d8d30d3f8XXXXXX:SYSTEM_ERROR
	FailedResult map[string]*string `json:"failedResult,omitempty" xml:"failedResult,omitempty"`
	// This parameter is required.
	SuccessResult []*string `json:"successResult,omitempty" xml:"successResult,omitempty" type:"Repeated"`
}

func (s BatchRecallGroupResponseBody) String() string {
	return tea.Prettify(s)
}

func (s BatchRecallGroupResponseBody) GoString() string {
	return s.String()
}

func (s *BatchRecallGroupResponseBody) SetFailedResult(v map[string]*string) *BatchRecallGroupResponseBody {
	s.FailedResult = v
	return s
}

func (s *BatchRecallGroupResponseBody) SetSuccessResult(v []*string) *BatchRecallGroupResponseBody {
	s.SuccessResult = v
	return s
}

type BatchRecallGroupResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchRecallGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchRecallGroupResponse) String() string {
	return tea.Prettify(s)
}

func (s BatchRecallGroupResponse) GoString() string {
	return s.String()
}

func (s *BatchRecallGroupResponse) SetHeaders(v map[string]*string) *BatchRecallGroupResponse {
	s.Headers = v
	return s
}

func (s *BatchRecallGroupResponse) SetStatusCode(v int32) *BatchRecallGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchRecallGroupResponse) SetBody(v *BatchRecallGroupResponseBody) *BatchRecallGroupResponse {
	s.Body = v
	return s
}

type BatchRecallOTOHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s BatchRecallOTOHeaders) String() string {
	return tea.Prettify(s)
}

func (s BatchRecallOTOHeaders) GoString() string {
	return s.String()
}

func (s *BatchRecallOTOHeaders) SetCommonHeaders(v map[string]*string) *BatchRecallOTOHeaders {
	s.CommonHeaders = v
	return s
}

func (s *BatchRecallOTOHeaders) SetXAcsDingtalkAccessToken(v string) *BatchRecallOTOHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type BatchRecallOTORequest struct {
	// This parameter is required.
	ProcessQueryKeys []*string `json:"processQueryKeys,omitempty" xml:"processQueryKeys,omitempty" type:"Repeated"`
	// This parameter is required.
	//
	// example:
	//
	// dingXXXXXX
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s BatchRecallOTORequest) String() string {
	return tea.Prettify(s)
}

func (s BatchRecallOTORequest) GoString() string {
	return s.String()
}

func (s *BatchRecallOTORequest) SetProcessQueryKeys(v []*string) *BatchRecallOTORequest {
	s.ProcessQueryKeys = v
	return s
}

func (s *BatchRecallOTORequest) SetRobotCode(v string) *BatchRecallOTORequest {
	s.RobotCode = &v
	return s
}

type BatchRecallOTOResponseBody struct {
	// example:
	//
	// b5fe11095f46315d8d30d3f8XXXXXX:system error
	FailedResult  map[string]*string `json:"failedResult,omitempty" xml:"failedResult,omitempty"`
	SuccessResult []*string          `json:"successResult,omitempty" xml:"successResult,omitempty" type:"Repeated"`
}

func (s BatchRecallOTOResponseBody) String() string {
	return tea.Prettify(s)
}

func (s BatchRecallOTOResponseBody) GoString() string {
	return s.String()
}

func (s *BatchRecallOTOResponseBody) SetFailedResult(v map[string]*string) *BatchRecallOTOResponseBody {
	s.FailedResult = v
	return s
}

func (s *BatchRecallOTOResponseBody) SetSuccessResult(v []*string) *BatchRecallOTOResponseBody {
	s.SuccessResult = v
	return s
}

type BatchRecallOTOResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchRecallOTOResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchRecallOTOResponse) String() string {
	return tea.Prettify(s)
}

func (s BatchRecallOTOResponse) GoString() string {
	return s.String()
}

func (s *BatchRecallOTOResponse) SetHeaders(v map[string]*string) *BatchRecallOTOResponse {
	s.Headers = v
	return s
}

func (s *BatchRecallOTOResponse) SetStatusCode(v int32) *BatchRecallOTOResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchRecallOTOResponse) SetBody(v *BatchRecallOTOResponseBody) *BatchRecallOTOResponse {
	s.Body = v
	return s
}

type BatchRecallPrivateChatHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s BatchRecallPrivateChatHeaders) String() string {
	return tea.Prettify(s)
}

func (s BatchRecallPrivateChatHeaders) GoString() string {
	return s.String()
}

func (s *BatchRecallPrivateChatHeaders) SetCommonHeaders(v map[string]*string) *BatchRecallPrivateChatHeaders {
	s.CommonHeaders = v
	return s
}

func (s *BatchRecallPrivateChatHeaders) SetXAcsDingtalkAccessToken(v string) *BatchRecallPrivateChatHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type BatchRecallPrivateChatRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// cidfCSpXXXXXXXXXXXchatbotId
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
	// This parameter is required.
	ProcessQueryKeys []*string `json:"processQueryKeys,omitempty" xml:"processQueryKeys,omitempty" type:"Repeated"`
	// This parameter is required.
	//
	// example:
	//
	// dingXXXXXXXXXX
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s BatchRecallPrivateChatRequest) String() string {
	return tea.Prettify(s)
}

func (s BatchRecallPrivateChatRequest) GoString() string {
	return s.String()
}

func (s *BatchRecallPrivateChatRequest) SetOpenConversationId(v string) *BatchRecallPrivateChatRequest {
	s.OpenConversationId = &v
	return s
}

func (s *BatchRecallPrivateChatRequest) SetProcessQueryKeys(v []*string) *BatchRecallPrivateChatRequest {
	s.ProcessQueryKeys = v
	return s
}

func (s *BatchRecallPrivateChatRequest) SetRobotCode(v string) *BatchRecallPrivateChatRequest {
	s.RobotCode = &v
	return s
}

type BatchRecallPrivateChatResponseBody struct {
	// This parameter is required.
	//
	// example:
	//
	// 5fe11095f46315d8d30d3f8XXXXXX:SYSTEM_ERROR
	FailedResult map[string]*string `json:"failedResult,omitempty" xml:"failedResult,omitempty"`
	// This parameter is required.
	SuccessResult []*string `json:"successResult,omitempty" xml:"successResult,omitempty" type:"Repeated"`
}

func (s BatchRecallPrivateChatResponseBody) String() string {
	return tea.Prettify(s)
}

func (s BatchRecallPrivateChatResponseBody) GoString() string {
	return s.String()
}

func (s *BatchRecallPrivateChatResponseBody) SetFailedResult(v map[string]*string) *BatchRecallPrivateChatResponseBody {
	s.FailedResult = v
	return s
}

func (s *BatchRecallPrivateChatResponseBody) SetSuccessResult(v []*string) *BatchRecallPrivateChatResponseBody {
	s.SuccessResult = v
	return s
}

type BatchRecallPrivateChatResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchRecallPrivateChatResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchRecallPrivateChatResponse) String() string {
	return tea.Prettify(s)
}

func (s BatchRecallPrivateChatResponse) GoString() string {
	return s.String()
}

func (s *BatchRecallPrivateChatResponse) SetHeaders(v map[string]*string) *BatchRecallPrivateChatResponse {
	s.Headers = v
	return s
}

func (s *BatchRecallPrivateChatResponse) SetStatusCode(v int32) *BatchRecallPrivateChatResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchRecallPrivateChatResponse) SetBody(v *BatchRecallPrivateChatResponseBody) *BatchRecallPrivateChatResponse {
	s.Body = v
	return s
}

type BatchSendOTOHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s BatchSendOTOHeaders) String() string {
	return tea.Prettify(s)
}

func (s BatchSendOTOHeaders) GoString() string {
	return s.String()
}

func (s *BatchSendOTOHeaders) SetCommonHeaders(v map[string]*string) *BatchSendOTOHeaders {
	s.CommonHeaders = v
	return s
}

func (s *BatchSendOTOHeaders) SetXAcsDingtalkAccessToken(v string) *BatchSendOTOHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type BatchSendOTORequest struct {
	// This parameter is required.
	//
	// example:
	//
	// sampleMarkdown
	MsgKey *string `json:"msgKey,omitempty" xml:"msgKey,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// {"text": "hello dafu","title": "hello title"}
	MsgParam *string `json:"msgParam,omitempty" xml:"msgParam,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// dingxxxxxx
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
	// This parameter is required.
	UserIds []*string `json:"userIds,omitempty" xml:"userIds,omitempty" type:"Repeated"`
}

func (s BatchSendOTORequest) String() string {
	return tea.Prettify(s)
}

func (s BatchSendOTORequest) GoString() string {
	return s.String()
}

func (s *BatchSendOTORequest) SetMsgKey(v string) *BatchSendOTORequest {
	s.MsgKey = &v
	return s
}

func (s *BatchSendOTORequest) SetMsgParam(v string) *BatchSendOTORequest {
	s.MsgParam = &v
	return s
}

func (s *BatchSendOTORequest) SetRobotCode(v string) *BatchSendOTORequest {
	s.RobotCode = &v
	return s
}

func (s *BatchSendOTORequest) SetUserIds(v []*string) *BatchSendOTORequest {
	s.UserIds = v
	return s
}

type BatchSendOTOResponseBody struct {
	FilteredStaffIdList       []*string `json:"filteredStaffIdList,omitempty" xml:"filteredStaffIdList,omitempty" type:"Repeated"`
	FlowControlledStaffIdList []*string `json:"flowControlledStaffIdList,omitempty" xml:"flowControlledStaffIdList,omitempty" type:"Repeated"`
	InvalidStaffIdList        []*string `json:"invalidStaffIdList,omitempty" xml:"invalidStaffIdList,omitempty" type:"Repeated"`
	ProcessQueryKey           *string   `json:"processQueryKey,omitempty" xml:"processQueryKey,omitempty"`
}

func (s BatchSendOTOResponseBody) String() string {
	return tea.Prettify(s)
}

func (s BatchSendOTOResponseBody) GoString() string {
	return s.String()
}

func (s *BatchSendOTOResponseBody) SetFilteredStaffIdList(v []*string) *BatchSendOTOResponseBody {
	s.FilteredStaffIdList = v
	return s
}

func (s *BatchSendOTOResponseBody) SetFlowControlledStaffIdList(v []*string) *BatchSendOTOResponseBody {
	s.FlowControlledStaffIdList = v
	return s
}

func (s *BatchSendOTOResponseBody) SetInvalidStaffIdList(v []*string) *BatchSendOTOResponseBody {
	s.InvalidStaffIdList = v
	return s
}

func (s *BatchSendOTOResponseBody) SetProcessQueryKey(v string) *BatchSendOTOResponseBody {
	s.ProcessQueryKey = &v
	return s
}

type BatchSendOTOResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchSendOTOResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchSendOTOResponse) String() string {
	return tea.Prettify(s)
}

func (s BatchSendOTOResponse) GoString() string {
	return s.String()
}

func (s *BatchSendOTOResponse) SetHeaders(v map[string]*string) *BatchSendOTOResponse {
	s.Headers = v
	return s
}

func (s *BatchSendOTOResponse) SetStatusCode(v int32) *BatchSendOTOResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchSendOTOResponse) SetBody(v *BatchSendOTOResponseBody) *BatchSendOTOResponse {
	s.Body = v
	return s
}

type ClearRobotPluginHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ClearRobotPluginHeaders) String() string {
	return tea.Prettify(s)
}

func (s ClearRobotPluginHeaders) GoString() string {
	return s.String()
}

func (s *ClearRobotPluginHeaders) SetCommonHeaders(v map[string]*string) *ClearRobotPluginHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ClearRobotPluginHeaders) SetXAcsDingtalkAccessToken(v string) *ClearRobotPluginHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ClearRobotPluginRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// dingkxnemxbqkifzl
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s ClearRobotPluginRequest) String() string {
	return tea.Prettify(s)
}

func (s ClearRobotPluginRequest) GoString() string {
	return s.String()
}

func (s *ClearRobotPluginRequest) SetRobotCode(v string) *ClearRobotPluginRequest {
	s.RobotCode = &v
	return s
}

type ClearRobotPluginResponseBody struct {
	Result *bool `json:"result,omitempty" xml:"result,omitempty"`
}

func (s ClearRobotPluginResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ClearRobotPluginResponseBody) GoString() string {
	return s.String()
}

func (s *ClearRobotPluginResponseBody) SetResult(v bool) *ClearRobotPluginResponseBody {
	s.Result = &v
	return s
}

type ClearRobotPluginResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ClearRobotPluginResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ClearRobotPluginResponse) String() string {
	return tea.Prettify(s)
}

func (s ClearRobotPluginResponse) GoString() string {
	return s.String()
}

func (s *ClearRobotPluginResponse) SetHeaders(v map[string]*string) *ClearRobotPluginResponse {
	s.Headers = v
	return s
}

func (s *ClearRobotPluginResponse) SetStatusCode(v int32) *ClearRobotPluginResponse {
	s.StatusCode = &v
	return s
}

func (s *ClearRobotPluginResponse) SetBody(v *ClearRobotPluginResponseBody) *ClearRobotPluginResponse {
	s.Body = v
	return s
}

type DeleteCustomRobotHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s DeleteCustomRobotHeaders) String() string {
	return tea.Prettify(s)
}

func (s DeleteCustomRobotHeaders) GoString() string {
	return s.String()
}

func (s *DeleteCustomRobotHeaders) SetCommonHeaders(v map[string]*string) *DeleteCustomRobotHeaders {
	s.CommonHeaders = v
	return s
}

func (s *DeleteCustomRobotHeaders) SetXAcsDingtalkAccessToken(v string) *DeleteCustomRobotHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type DeleteCustomRobotRequest struct {
	// This parameter is required.
	ActionType *string `json:"actionType,omitempty" xml:"actionType,omitempty"`
	// This parameter is required.
	SendNotification *bool `json:"sendNotification,omitempty" xml:"sendNotification,omitempty"`
	// This parameter is required.
	Token *string `json:"token,omitempty" xml:"token,omitempty"`
}

func (s DeleteCustomRobotRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteCustomRobotRequest) GoString() string {
	return s.String()
}

func (s *DeleteCustomRobotRequest) SetActionType(v string) *DeleteCustomRobotRequest {
	s.ActionType = &v
	return s
}

func (s *DeleteCustomRobotRequest) SetSendNotification(v bool) *DeleteCustomRobotRequest {
	s.SendNotification = &v
	return s
}

func (s *DeleteCustomRobotRequest) SetToken(v string) *DeleteCustomRobotRequest {
	s.Token = &v
	return s
}

type DeleteCustomRobotResponseBody struct {
	Result *bool `json:"result,omitempty" xml:"result,omitempty"`
}

func (s DeleteCustomRobotResponseBody) String() string {
	return tea.Prettify(s)
}

func (s DeleteCustomRobotResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteCustomRobotResponseBody) SetResult(v bool) *DeleteCustomRobotResponseBody {
	s.Result = &v
	return s
}

type DeleteCustomRobotResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteCustomRobotResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteCustomRobotResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteCustomRobotResponse) GoString() string {
	return s.String()
}

func (s *DeleteCustomRobotResponse) SetHeaders(v map[string]*string) *DeleteCustomRobotResponse {
	s.Headers = v
	return s
}

func (s *DeleteCustomRobotResponse) SetStatusCode(v int32) *DeleteCustomRobotResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteCustomRobotResponse) SetBody(v *DeleteCustomRobotResponseBody) *DeleteCustomRobotResponse {
	s.Body = v
	return s
}

type EnableCustomRobotHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s EnableCustomRobotHeaders) String() string {
	return tea.Prettify(s)
}

func (s EnableCustomRobotHeaders) GoString() string {
	return s.String()
}

func (s *EnableCustomRobotHeaders) SetCommonHeaders(v map[string]*string) *EnableCustomRobotHeaders {
	s.CommonHeaders = v
	return s
}

func (s *EnableCustomRobotHeaders) SetXAcsDingtalkAccessToken(v string) *EnableCustomRobotHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type EnableCustomRobotRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// enable
	ActionType *string `json:"actionType,omitempty" xml:"actionType,omitempty"`
	// This parameter is required.
	SendNotification *bool `json:"sendNotification,omitempty" xml:"sendNotification,omitempty"`
	// This parameter is required.
	Token *string `json:"token,omitempty" xml:"token,omitempty"`
}

func (s EnableCustomRobotRequest) String() string {
	return tea.Prettify(s)
}

func (s EnableCustomRobotRequest) GoString() string {
	return s.String()
}

func (s *EnableCustomRobotRequest) SetActionType(v string) *EnableCustomRobotRequest {
	s.ActionType = &v
	return s
}

func (s *EnableCustomRobotRequest) SetSendNotification(v bool) *EnableCustomRobotRequest {
	s.SendNotification = &v
	return s
}

func (s *EnableCustomRobotRequest) SetToken(v string) *EnableCustomRobotRequest {
	s.Token = &v
	return s
}

type EnableCustomRobotResponseBody struct {
	Result *bool `json:"result,omitempty" xml:"result,omitempty"`
}

func (s EnableCustomRobotResponseBody) String() string {
	return tea.Prettify(s)
}

func (s EnableCustomRobotResponseBody) GoString() string {
	return s.String()
}

func (s *EnableCustomRobotResponseBody) SetResult(v bool) *EnableCustomRobotResponseBody {
	s.Result = &v
	return s
}

type EnableCustomRobotResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *EnableCustomRobotResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableCustomRobotResponse) String() string {
	return tea.Prettify(s)
}

func (s EnableCustomRobotResponse) GoString() string {
	return s.String()
}

func (s *EnableCustomRobotResponse) SetHeaders(v map[string]*string) *EnableCustomRobotResponse {
	s.Headers = v
	return s
}

func (s *EnableCustomRobotResponse) SetStatusCode(v int32) *EnableCustomRobotResponse {
	s.StatusCode = &v
	return s
}

func (s *EnableCustomRobotResponse) SetBody(v *EnableCustomRobotResponseBody) *EnableCustomRobotResponse {
	s.Body = v
	return s
}

type ExecuteRobotAiSkillHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ExecuteRobotAiSkillHeaders) String() string {
	return tea.Prettify(s)
}

func (s ExecuteRobotAiSkillHeaders) GoString() string {
	return s.String()
}

func (s *ExecuteRobotAiSkillHeaders) SetCommonHeaders(v map[string]*string) *ExecuteRobotAiSkillHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ExecuteRobotAiSkillHeaders) SetXAcsDingtalkAccessToken(v string) *ExecuteRobotAiSkillHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ExecuteRobotAiSkillRequest struct {
	Context map[string]interface{} `json:"context,omitempty" xml:"context,omitempty"`
	// This parameter is required.
	Input *string `json:"input,omitempty" xml:"input,omitempty"`
	// This parameter is required.
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
	SkillId   *string `json:"skillId,omitempty" xml:"skillId,omitempty"`
}

func (s ExecuteRobotAiSkillRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecuteRobotAiSkillRequest) GoString() string {
	return s.String()
}

func (s *ExecuteRobotAiSkillRequest) SetContext(v map[string]interface{}) *ExecuteRobotAiSkillRequest {
	s.Context = v
	return s
}

func (s *ExecuteRobotAiSkillRequest) SetInput(v string) *ExecuteRobotAiSkillRequest {
	s.Input = &v
	return s
}

func (s *ExecuteRobotAiSkillRequest) SetRobotCode(v string) *ExecuteRobotAiSkillRequest {
	s.RobotCode = &v
	return s
}

func (s *ExecuteRobotAiSkillRequest) SetSkillId(v string) *ExecuteRobotAiSkillRequest {
	s.SkillId = &v
	return s
}

type ExecuteRobotAiSkillResponseBody struct {
	Result         *string `json:"result,omitempty" xml:"result,omitempty"`
	SkillExecuteId *string `json:"skillExecuteId,omitempty" xml:"skillExecuteId,omitempty"`
}

func (s ExecuteRobotAiSkillResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ExecuteRobotAiSkillResponseBody) GoString() string {
	return s.String()
}

func (s *ExecuteRobotAiSkillResponseBody) SetResult(v string) *ExecuteRobotAiSkillResponseBody {
	s.Result = &v
	return s
}

func (s *ExecuteRobotAiSkillResponseBody) SetSkillExecuteId(v string) *ExecuteRobotAiSkillResponseBody {
	s.SkillExecuteId = &v
	return s
}

type ExecuteRobotAiSkillResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ExecuteRobotAiSkillResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExecuteRobotAiSkillResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecuteRobotAiSkillResponse) GoString() string {
	return s.String()
}

func (s *ExecuteRobotAiSkillResponse) SetHeaders(v map[string]*string) *ExecuteRobotAiSkillResponse {
	s.Headers = v
	return s
}

func (s *ExecuteRobotAiSkillResponse) SetStatusCode(v int32) *ExecuteRobotAiSkillResponse {
	s.StatusCode = &v
	return s
}

func (s *ExecuteRobotAiSkillResponse) SetBody(v *ExecuteRobotAiSkillResponseBody) *ExecuteRobotAiSkillResponse {
	s.Body = v
	return s
}

type GetBotListInGroupHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetBotListInGroupHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetBotListInGroupHeaders) GoString() string {
	return s.String()
}

func (s *GetBotListInGroupHeaders) SetCommonHeaders(v map[string]*string) *GetBotListInGroupHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetBotListInGroupHeaders) SetXAcsDingtalkAccessToken(v string) *GetBotListInGroupHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetBotListInGroupRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// cidjknasndcbaXXXXX
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
}

func (s GetBotListInGroupRequest) String() string {
	return tea.Prettify(s)
}

func (s GetBotListInGroupRequest) GoString() string {
	return s.String()
}

func (s *GetBotListInGroupRequest) SetOpenConversationId(v string) *GetBotListInGroupRequest {
	s.OpenConversationId = &v
	return s
}

type GetBotListInGroupResponseBody struct {
	ChatbotInstanceVOList []*GetBotListInGroupResponseBodyChatbotInstanceVOList `json:"chatbotInstanceVOList,omitempty" xml:"chatbotInstanceVOList,omitempty" type:"Repeated"`
}

func (s GetBotListInGroupResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetBotListInGroupResponseBody) GoString() string {
	return s.String()
}

func (s *GetBotListInGroupResponseBody) SetChatbotInstanceVOList(v []*GetBotListInGroupResponseBodyChatbotInstanceVOList) *GetBotListInGroupResponseBody {
	s.ChatbotInstanceVOList = v
	return s
}

type GetBotListInGroupResponseBodyChatbotInstanceVOList struct {
	CreatorUserId   *string `json:"creatorUserId,omitempty" xml:"creatorUserId,omitempty"`
	DownloadIconURL *string `json:"downloadIconURL,omitempty" xml:"downloadIconURL,omitempty"`
	Name            *string `json:"name,omitempty" xml:"name,omitempty"`
	OpenRobotType   *int32  `json:"openRobotType,omitempty" xml:"openRobotType,omitempty"`
	RobotCode       *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s GetBotListInGroupResponseBodyChatbotInstanceVOList) String() string {
	return tea.Prettify(s)
}

func (s GetBotListInGroupResponseBodyChatbotInstanceVOList) GoString() string {
	return s.String()
}

func (s *GetBotListInGroupResponseBodyChatbotInstanceVOList) SetCreatorUserId(v string) *GetBotListInGroupResponseBodyChatbotInstanceVOList {
	s.CreatorUserId = &v
	return s
}

func (s *GetBotListInGroupResponseBodyChatbotInstanceVOList) SetDownloadIconURL(v string) *GetBotListInGroupResponseBodyChatbotInstanceVOList {
	s.DownloadIconURL = &v
	return s
}

func (s *GetBotListInGroupResponseBodyChatbotInstanceVOList) SetName(v string) *GetBotListInGroupResponseBodyChatbotInstanceVOList {
	s.Name = &v
	return s
}

func (s *GetBotListInGroupResponseBodyChatbotInstanceVOList) SetOpenRobotType(v int32) *GetBotListInGroupResponseBodyChatbotInstanceVOList {
	s.OpenRobotType = &v
	return s
}

func (s *GetBotListInGroupResponseBodyChatbotInstanceVOList) SetRobotCode(v string) *GetBotListInGroupResponseBodyChatbotInstanceVOList {
	s.RobotCode = &v
	return s
}

type GetBotListInGroupResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetBotListInGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetBotListInGroupResponse) String() string {
	return tea.Prettify(s)
}

func (s GetBotListInGroupResponse) GoString() string {
	return s.String()
}

func (s *GetBotListInGroupResponse) SetHeaders(v map[string]*string) *GetBotListInGroupResponse {
	s.Headers = v
	return s
}

func (s *GetBotListInGroupResponse) SetStatusCode(v int32) *GetBotListInGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *GetBotListInGroupResponse) SetBody(v *GetBotListInGroupResponseBody) *GetBotListInGroupResponse {
	s.Body = v
	return s
}

type GroupBotWebhookQueryHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GroupBotWebhookQueryHeaders) String() string {
	return tea.Prettify(s)
}

func (s GroupBotWebhookQueryHeaders) GoString() string {
	return s.String()
}

func (s *GroupBotWebhookQueryHeaders) SetCommonHeaders(v map[string]*string) *GroupBotWebhookQueryHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GroupBotWebhookQueryHeaders) SetXAcsDingtalkAccessToken(v string) *GroupBotWebhookQueryHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GroupBotWebhookQueryRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// cidjknasndcbaXXXXX
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
}

func (s GroupBotWebhookQueryRequest) String() string {
	return tea.Prettify(s)
}

func (s GroupBotWebhookQueryRequest) GoString() string {
	return s.String()
}

func (s *GroupBotWebhookQueryRequest) SetOpenConversationId(v string) *GroupBotWebhookQueryRequest {
	s.OpenConversationId = &v
	return s
}

type GroupBotWebhookQueryResponseBody struct {
	ChatbotInstanceVOList []*GroupBotWebhookQueryResponseBodyChatbotInstanceVOList `json:"chatbotInstanceVOList,omitempty" xml:"chatbotInstanceVOList,omitempty" type:"Repeated"`
}

func (s GroupBotWebhookQueryResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GroupBotWebhookQueryResponseBody) GoString() string {
	return s.String()
}

func (s *GroupBotWebhookQueryResponseBody) SetChatbotInstanceVOList(v []*GroupBotWebhookQueryResponseBodyChatbotInstanceVOList) *GroupBotWebhookQueryResponseBody {
	s.ChatbotInstanceVOList = v
	return s
}

type GroupBotWebhookQueryResponseBodyChatbotInstanceVOList struct {
	CreatorUserId   *string `json:"creatorUserId,omitempty" xml:"creatorUserId,omitempty"`
	DownloadIconURL *string `json:"downloadIconURL,omitempty" xml:"downloadIconURL,omitempty"`
	Name            *string `json:"name,omitempty" xml:"name,omitempty"`
	OpenRobotType   *int32  `json:"openRobotType,omitempty" xml:"openRobotType,omitempty"`
	RobotCode       *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
	Webhook         *string `json:"webhook,omitempty" xml:"webhook,omitempty"`
}

func (s GroupBotWebhookQueryResponseBodyChatbotInstanceVOList) String() string {
	return tea.Prettify(s)
}

func (s GroupBotWebhookQueryResponseBodyChatbotInstanceVOList) GoString() string {
	return s.String()
}

func (s *GroupBotWebhookQueryResponseBodyChatbotInstanceVOList) SetCreatorUserId(v string) *GroupBotWebhookQueryResponseBodyChatbotInstanceVOList {
	s.CreatorUserId = &v
	return s
}

func (s *GroupBotWebhookQueryResponseBodyChatbotInstanceVOList) SetDownloadIconURL(v string) *GroupBotWebhookQueryResponseBodyChatbotInstanceVOList {
	s.DownloadIconURL = &v
	return s
}

func (s *GroupBotWebhookQueryResponseBodyChatbotInstanceVOList) SetName(v string) *GroupBotWebhookQueryResponseBodyChatbotInstanceVOList {
	s.Name = &v
	return s
}

func (s *GroupBotWebhookQueryResponseBodyChatbotInstanceVOList) SetOpenRobotType(v int32) *GroupBotWebhookQueryResponseBodyChatbotInstanceVOList {
	s.OpenRobotType = &v
	return s
}

func (s *GroupBotWebhookQueryResponseBodyChatbotInstanceVOList) SetRobotCode(v string) *GroupBotWebhookQueryResponseBodyChatbotInstanceVOList {
	s.RobotCode = &v
	return s
}

func (s *GroupBotWebhookQueryResponseBodyChatbotInstanceVOList) SetWebhook(v string) *GroupBotWebhookQueryResponseBodyChatbotInstanceVOList {
	s.Webhook = &v
	return s
}

type GroupBotWebhookQueryResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GroupBotWebhookQueryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GroupBotWebhookQueryResponse) String() string {
	return tea.Prettify(s)
}

func (s GroupBotWebhookQueryResponse) GoString() string {
	return s.String()
}

func (s *GroupBotWebhookQueryResponse) SetHeaders(v map[string]*string) *GroupBotWebhookQueryResponse {
	s.Headers = v
	return s
}

func (s *GroupBotWebhookQueryResponse) SetStatusCode(v int32) *GroupBotWebhookQueryResponse {
	s.StatusCode = &v
	return s
}

func (s *GroupBotWebhookQueryResponse) SetBody(v *GroupBotWebhookQueryResponseBody) *GroupBotWebhookQueryResponse {
	s.Body = v
	return s
}

type ManageSingleChatRobotStatusHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ManageSingleChatRobotStatusHeaders) String() string {
	return tea.Prettify(s)
}

func (s ManageSingleChatRobotStatusHeaders) GoString() string {
	return s.String()
}

func (s *ManageSingleChatRobotStatusHeaders) SetCommonHeaders(v map[string]*string) *ManageSingleChatRobotStatusHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ManageSingleChatRobotStatusHeaders) SetXAcsDingtalkAccessToken(v string) *ManageSingleChatRobotStatusHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ManageSingleChatRobotStatusRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// dingykcdkjnwpcll27gm
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// enable
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ManageSingleChatRobotStatusRequest) String() string {
	return tea.Prettify(s)
}

func (s ManageSingleChatRobotStatusRequest) GoString() string {
	return s.String()
}

func (s *ManageSingleChatRobotStatusRequest) SetRobotCode(v string) *ManageSingleChatRobotStatusRequest {
	s.RobotCode = &v
	return s
}

func (s *ManageSingleChatRobotStatusRequest) SetStatus(v string) *ManageSingleChatRobotStatusRequest {
	s.Status = &v
	return s
}

type ManageSingleChatRobotStatusResponseBody struct {
	Result *bool `json:"result,omitempty" xml:"result,omitempty"`
}

func (s ManageSingleChatRobotStatusResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ManageSingleChatRobotStatusResponseBody) GoString() string {
	return s.String()
}

func (s *ManageSingleChatRobotStatusResponseBody) SetResult(v bool) *ManageSingleChatRobotStatusResponseBody {
	s.Result = &v
	return s
}

type ManageSingleChatRobotStatusResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ManageSingleChatRobotStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ManageSingleChatRobotStatusResponse) String() string {
	return tea.Prettify(s)
}

func (s ManageSingleChatRobotStatusResponse) GoString() string {
	return s.String()
}

func (s *ManageSingleChatRobotStatusResponse) SetHeaders(v map[string]*string) *ManageSingleChatRobotStatusResponse {
	s.Headers = v
	return s
}

func (s *ManageSingleChatRobotStatusResponse) SetStatusCode(v int32) *ManageSingleChatRobotStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *ManageSingleChatRobotStatusResponse) SetBody(v *ManageSingleChatRobotStatusResponseBody) *ManageSingleChatRobotStatusResponse {
	s.Body = v
	return s
}

type OrgGroupQueryHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s OrgGroupQueryHeaders) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupQueryHeaders) GoString() string {
	return s.String()
}

func (s *OrgGroupQueryHeaders) SetCommonHeaders(v map[string]*string) *OrgGroupQueryHeaders {
	s.CommonHeaders = v
	return s
}

func (s *OrgGroupQueryHeaders) SetXAcsDingtalkAccessToken(v string) *OrgGroupQueryHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type OrgGroupQueryRequest struct {
	// example:
	//
	// 50
	MaxResults *int64 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// example:
	//
	// 50
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// example:
	//
	// cid6KeBBLoveMJOGXoYKF5x7EeiodoA==
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// Kna29Ra5pdJznx1ghavbumkQKwDzgfxZLapw55G7x0Q=
	ProcessQueryKey *string `json:"processQueryKey,omitempty" xml:"processQueryKey,omitempty"`
	// example:
	//
	// dingue4kfzdxbyn0pjqd
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
	// example:
	//
	// 02feb1cd4ncmed92998723813a6bfa89eea1df91a750721979992870dd90bdfa
	Token *string `json:"token,omitempty" xml:"token,omitempty"`
}

func (s OrgGroupQueryRequest) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupQueryRequest) GoString() string {
	return s.String()
}

func (s *OrgGroupQueryRequest) SetMaxResults(v int64) *OrgGroupQueryRequest {
	s.MaxResults = &v
	return s
}

func (s *OrgGroupQueryRequest) SetNextToken(v string) *OrgGroupQueryRequest {
	s.NextToken = &v
	return s
}

func (s *OrgGroupQueryRequest) SetOpenConversationId(v string) *OrgGroupQueryRequest {
	s.OpenConversationId = &v
	return s
}

func (s *OrgGroupQueryRequest) SetProcessQueryKey(v string) *OrgGroupQueryRequest {
	s.ProcessQueryKey = &v
	return s
}

func (s *OrgGroupQueryRequest) SetRobotCode(v string) *OrgGroupQueryRequest {
	s.RobotCode = &v
	return s
}

func (s *OrgGroupQueryRequest) SetToken(v string) *OrgGroupQueryRequest {
	s.Token = &v
	return s
}

type OrgGroupQueryResponseBody struct {
	// example:
	//
	// true
	HasMore *bool `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	// example:
	//
	// Kna29Ra5pdJznx1ghavbumkQKwDzgfxZLapw55G7x0Q=
	NextToken   *string                               `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	ReadUserIds []*string                             `json:"readUserIds,omitempty" xml:"readUserIds,omitempty" type:"Repeated"`
	ReadUsers   []*OrgGroupQueryResponseBodyReadUsers `json:"readUsers,omitempty" xml:"readUsers,omitempty" type:"Repeated"`
	// example:
	//
	// SUCCESS
	SendStatus *string `json:"sendStatus,omitempty" xml:"sendStatus,omitempty"`
}

func (s OrgGroupQueryResponseBody) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupQueryResponseBody) GoString() string {
	return s.String()
}

func (s *OrgGroupQueryResponseBody) SetHasMore(v bool) *OrgGroupQueryResponseBody {
	s.HasMore = &v
	return s
}

func (s *OrgGroupQueryResponseBody) SetNextToken(v string) *OrgGroupQueryResponseBody {
	s.NextToken = &v
	return s
}

func (s *OrgGroupQueryResponseBody) SetReadUserIds(v []*string) *OrgGroupQueryResponseBody {
	s.ReadUserIds = v
	return s
}

func (s *OrgGroupQueryResponseBody) SetReadUsers(v []*OrgGroupQueryResponseBodyReadUsers) *OrgGroupQueryResponseBody {
	s.ReadUsers = v
	return s
}

func (s *OrgGroupQueryResponseBody) SetSendStatus(v string) *OrgGroupQueryResponseBody {
	s.SendStatus = &v
	return s
}

type OrgGroupQueryResponseBodyReadUsers struct {
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
	UserId  *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s OrgGroupQueryResponseBodyReadUsers) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupQueryResponseBodyReadUsers) GoString() string {
	return s.String()
}

func (s *OrgGroupQueryResponseBodyReadUsers) SetUnionId(v string) *OrgGroupQueryResponseBodyReadUsers {
	s.UnionId = &v
	return s
}

func (s *OrgGroupQueryResponseBodyReadUsers) SetUserId(v string) *OrgGroupQueryResponseBodyReadUsers {
	s.UserId = &v
	return s
}

type OrgGroupQueryResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OrgGroupQueryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OrgGroupQueryResponse) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupQueryResponse) GoString() string {
	return s.String()
}

func (s *OrgGroupQueryResponse) SetHeaders(v map[string]*string) *OrgGroupQueryResponse {
	s.Headers = v
	return s
}

func (s *OrgGroupQueryResponse) SetStatusCode(v int32) *OrgGroupQueryResponse {
	s.StatusCode = &v
	return s
}

func (s *OrgGroupQueryResponse) SetBody(v *OrgGroupQueryResponseBody) *OrgGroupQueryResponse {
	s.Body = v
	return s
}

type OrgGroupRecallHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s OrgGroupRecallHeaders) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupRecallHeaders) GoString() string {
	return s.String()
}

func (s *OrgGroupRecallHeaders) SetCommonHeaders(v map[string]*string) *OrgGroupRecallHeaders {
	s.CommonHeaders = v
	return s
}

func (s *OrgGroupRecallHeaders) SetXAcsDingtalkAccessToken(v string) *OrgGroupRecallHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type OrgGroupRecallRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// cidfCSpXXXXXXXXXXXchatbotId
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
	// This parameter is required.
	ProcessQueryKeys []*string `json:"processQueryKeys,omitempty" xml:"processQueryKeys,omitempty" type:"Repeated"`
	// This parameter is required.
	//
	// example:
	//
	// dingXXXXXXXXXX
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s OrgGroupRecallRequest) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupRecallRequest) GoString() string {
	return s.String()
}

func (s *OrgGroupRecallRequest) SetOpenConversationId(v string) *OrgGroupRecallRequest {
	s.OpenConversationId = &v
	return s
}

func (s *OrgGroupRecallRequest) SetProcessQueryKeys(v []*string) *OrgGroupRecallRequest {
	s.ProcessQueryKeys = v
	return s
}

func (s *OrgGroupRecallRequest) SetRobotCode(v string) *OrgGroupRecallRequest {
	s.RobotCode = &v
	return s
}

type OrgGroupRecallResponseBody struct {
	// This parameter is required.
	//
	// example:
	//
	// 5fe11095f46315d8d30d3f8XXXXXX:SYSTEM_ERROR
	FailedResult map[string]*string `json:"failedResult,omitempty" xml:"failedResult,omitempty"`
	// This parameter is required.
	SuccessResult []*string `json:"successResult,omitempty" xml:"successResult,omitempty" type:"Repeated"`
}

func (s OrgGroupRecallResponseBody) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupRecallResponseBody) GoString() string {
	return s.String()
}

func (s *OrgGroupRecallResponseBody) SetFailedResult(v map[string]*string) *OrgGroupRecallResponseBody {
	s.FailedResult = v
	return s
}

func (s *OrgGroupRecallResponseBody) SetSuccessResult(v []*string) *OrgGroupRecallResponseBody {
	s.SuccessResult = v
	return s
}

type OrgGroupRecallResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OrgGroupRecallResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OrgGroupRecallResponse) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupRecallResponse) GoString() string {
	return s.String()
}

func (s *OrgGroupRecallResponse) SetHeaders(v map[string]*string) *OrgGroupRecallResponse {
	s.Headers = v
	return s
}

func (s *OrgGroupRecallResponse) SetStatusCode(v int32) *OrgGroupRecallResponse {
	s.StatusCode = &v
	return s
}

func (s *OrgGroupRecallResponse) SetBody(v *OrgGroupRecallResponseBody) *OrgGroupRecallResponse {
	s.Body = v
	return s
}

type OrgGroupSendHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s OrgGroupSendHeaders) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupSendHeaders) GoString() string {
	return s.String()
}

func (s *OrgGroupSendHeaders) SetCommonHeaders(v map[string]*string) *OrgGroupSendHeaders {
	s.CommonHeaders = v
	return s
}

func (s *OrgGroupSendHeaders) SetXAcsDingtalkAccessToken(v string) *OrgGroupSendHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type OrgGroupSendRequest struct {
	// example:
	//
	// COOLAPP-1-10182EEDD1AC0BA600D9000J
	CoolAppCode *string `json:"coolAppCode,omitempty" xml:"coolAppCode,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// sampleText
	MsgKey *string `json:"msgKey,omitempty" xml:"msgKey,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// {"content":"今天吃肘子"}
	MsgParam *string `json:"msgParam,omitempty" xml:"msgParam,omitempty"`
	// example:
	//
	// cid6KeBBLoveMJOGXoYKF5x7EeiodoA==
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
	// example:
	//
	// dingue4kfzdxbyn0pjqd
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
	// example:
	//
	// 02feb1cd4ncmed92998723813a6bfa89eea1df91a750721979992870dd90bdfa
	Token *string `json:"token,omitempty" xml:"token,omitempty"`
}

func (s OrgGroupSendRequest) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupSendRequest) GoString() string {
	return s.String()
}

func (s *OrgGroupSendRequest) SetCoolAppCode(v string) *OrgGroupSendRequest {
	s.CoolAppCode = &v
	return s
}

func (s *OrgGroupSendRequest) SetMsgKey(v string) *OrgGroupSendRequest {
	s.MsgKey = &v
	return s
}

func (s *OrgGroupSendRequest) SetMsgParam(v string) *OrgGroupSendRequest {
	s.MsgParam = &v
	return s
}

func (s *OrgGroupSendRequest) SetOpenConversationId(v string) *OrgGroupSendRequest {
	s.OpenConversationId = &v
	return s
}

func (s *OrgGroupSendRequest) SetRobotCode(v string) *OrgGroupSendRequest {
	s.RobotCode = &v
	return s
}

func (s *OrgGroupSendRequest) SetToken(v string) *OrgGroupSendRequest {
	s.Token = &v
	return s
}

type OrgGroupSendResponseBody struct {
	// This parameter is required.
	ProcessQueryKey *string `json:"processQueryKey,omitempty" xml:"processQueryKey,omitempty"`
}

func (s OrgGroupSendResponseBody) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupSendResponseBody) GoString() string {
	return s.String()
}

func (s *OrgGroupSendResponseBody) SetProcessQueryKey(v string) *OrgGroupSendResponseBody {
	s.ProcessQueryKey = &v
	return s
}

type OrgGroupSendResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OrgGroupSendResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OrgGroupSendResponse) String() string {
	return tea.Prettify(s)
}

func (s OrgGroupSendResponse) GoString() string {
	return s.String()
}

func (s *OrgGroupSendResponse) SetHeaders(v map[string]*string) *OrgGroupSendResponse {
	s.Headers = v
	return s
}

func (s *OrgGroupSendResponse) SetStatusCode(v int32) *OrgGroupSendResponse {
	s.StatusCode = &v
	return s
}

func (s *OrgGroupSendResponse) SetBody(v *OrgGroupSendResponseBody) *OrgGroupSendResponse {
	s.Body = v
	return s
}

type PrivateChatQueryHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s PrivateChatQueryHeaders) String() string {
	return tea.Prettify(s)
}

func (s PrivateChatQueryHeaders) GoString() string {
	return s.String()
}

func (s *PrivateChatQueryHeaders) SetCommonHeaders(v map[string]*string) *PrivateChatQueryHeaders {
	s.CommonHeaders = v
	return s
}

func (s *PrivateChatQueryHeaders) SetXAcsDingtalkAccessToken(v string) *PrivateChatQueryHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type PrivateChatQueryRequest struct {
	// example:
	//
	// 50
	MaxResults *int64 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// example:
	//
	// 50
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// example:
	//
	// cid6KeBBLoveMJOGXoYKF5x7EeiodoA==
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// Kna29Ra5pdJznx1ghavbumkQKwDzgfxZLapw55G7x0Q=
	ProcessQueryKey *string `json:"processQueryKey,omitempty" xml:"processQueryKey,omitempty"`
	// example:
	//
	// dingue4kfzdxbyn0pjqd
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s PrivateChatQueryRequest) String() string {
	return tea.Prettify(s)
}

func (s PrivateChatQueryRequest) GoString() string {
	return s.String()
}

func (s *PrivateChatQueryRequest) SetMaxResults(v int64) *PrivateChatQueryRequest {
	s.MaxResults = &v
	return s
}

func (s *PrivateChatQueryRequest) SetNextToken(v string) *PrivateChatQueryRequest {
	s.NextToken = &v
	return s
}

func (s *PrivateChatQueryRequest) SetOpenConversationId(v string) *PrivateChatQueryRequest {
	s.OpenConversationId = &v
	return s
}

func (s *PrivateChatQueryRequest) SetProcessQueryKey(v string) *PrivateChatQueryRequest {
	s.ProcessQueryKey = &v
	return s
}

func (s *PrivateChatQueryRequest) SetRobotCode(v string) *PrivateChatQueryRequest {
	s.RobotCode = &v
	return s
}

type PrivateChatQueryResponseBody struct {
	// example:
	//
	// true
	HasMore *bool `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	// example:
	//
	// Kna29Ra5pdJznx1ghavbumkQKwDzgfxZLapw55G7x0Q=
	NextToken   *string   `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	ReadUserIds []*string `json:"readUserIds,omitempty" xml:"readUserIds,omitempty" type:"Repeated"`
	// example:
	//
	// SUCCESS
	SendStatus *string `json:"sendStatus,omitempty" xml:"sendStatus,omitempty"`
}

func (s PrivateChatQueryResponseBody) String() string {
	return tea.Prettify(s)
}

func (s PrivateChatQueryResponseBody) GoString() string {
	return s.String()
}

func (s *PrivateChatQueryResponseBody) SetHasMore(v bool) *PrivateChatQueryResponseBody {
	s.HasMore = &v
	return s
}

func (s *PrivateChatQueryResponseBody) SetNextToken(v string) *PrivateChatQueryResponseBody {
	s.NextToken = &v
	return s
}

func (s *PrivateChatQueryResponseBody) SetReadUserIds(v []*string) *PrivateChatQueryResponseBody {
	s.ReadUserIds = v
	return s
}

func (s *PrivateChatQueryResponseBody) SetSendStatus(v string) *PrivateChatQueryResponseBody {
	s.SendStatus = &v
	return s
}

type PrivateChatQueryResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PrivateChatQueryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PrivateChatQueryResponse) String() string {
	return tea.Prettify(s)
}

func (s PrivateChatQueryResponse) GoString() string {
	return s.String()
}

func (s *PrivateChatQueryResponse) SetHeaders(v map[string]*string) *PrivateChatQueryResponse {
	s.Headers = v
	return s
}

func (s *PrivateChatQueryResponse) SetStatusCode(v int32) *PrivateChatQueryResponse {
	s.StatusCode = &v
	return s
}

func (s *PrivateChatQueryResponse) SetBody(v *PrivateChatQueryResponseBody) *PrivateChatQueryResponse {
	s.Body = v
	return s
}

type PrivateChatSendHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s PrivateChatSendHeaders) String() string {
	return tea.Prettify(s)
}

func (s PrivateChatSendHeaders) GoString() string {
	return s.String()
}

func (s *PrivateChatSendHeaders) SetCommonHeaders(v map[string]*string) *PrivateChatSendHeaders {
	s.CommonHeaders = v
	return s
}

func (s *PrivateChatSendHeaders) SetXAcsDingtalkAccessToken(v string) *PrivateChatSendHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type PrivateChatSendRequest struct {
	// example:
	//
	// COOLAPP-1-10182EEDD1AC0BA600D9000J
	CoolAppCode *string `json:"coolAppCode,omitempty" xml:"coolAppCode,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// sampleText
	MsgKey *string `json:"msgKey,omitempty" xml:"msgKey,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// {"content":"今天吃肘子"}
	MsgParam *string `json:"msgParam,omitempty" xml:"msgParam,omitempty"`
	// example:
	//
	// cid6KeBBLoveMJOGXoYKF5x7EeiodoA==
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
	// example:
	//
	// dingue4kfzdxbyn0pjqd
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s PrivateChatSendRequest) String() string {
	return tea.Prettify(s)
}

func (s PrivateChatSendRequest) GoString() string {
	return s.String()
}

func (s *PrivateChatSendRequest) SetCoolAppCode(v string) *PrivateChatSendRequest {
	s.CoolAppCode = &v
	return s
}

func (s *PrivateChatSendRequest) SetMsgKey(v string) *PrivateChatSendRequest {
	s.MsgKey = &v
	return s
}

func (s *PrivateChatSendRequest) SetMsgParam(v string) *PrivateChatSendRequest {
	s.MsgParam = &v
	return s
}

func (s *PrivateChatSendRequest) SetOpenConversationId(v string) *PrivateChatSendRequest {
	s.OpenConversationId = &v
	return s
}

func (s *PrivateChatSendRequest) SetRobotCode(v string) *PrivateChatSendRequest {
	s.RobotCode = &v
	return s
}

type PrivateChatSendResponseBody struct {
	// This parameter is required.
	ProcessQueryKey *string `json:"processQueryKey,omitempty" xml:"processQueryKey,omitempty"`
}

func (s PrivateChatSendResponseBody) String() string {
	return tea.Prettify(s)
}

func (s PrivateChatSendResponseBody) GoString() string {
	return s.String()
}

func (s *PrivateChatSendResponseBody) SetProcessQueryKey(v string) *PrivateChatSendResponseBody {
	s.ProcessQueryKey = &v
	return s
}

type PrivateChatSendResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PrivateChatSendResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PrivateChatSendResponse) String() string {
	return tea.Prettify(s)
}

func (s PrivateChatSendResponse) GoString() string {
	return s.String()
}

func (s *PrivateChatSendResponse) SetHeaders(v map[string]*string) *PrivateChatSendResponse {
	s.Headers = v
	return s
}

func (s *PrivateChatSendResponse) SetStatusCode(v int32) *PrivateChatSendResponse {
	s.StatusCode = &v
	return s
}

func (s *PrivateChatSendResponse) SetBody(v *PrivateChatSendResponseBody) *PrivateChatSendResponse {
	s.Body = v
	return s
}

type QueryBotInstanceInGroupInfoHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryBotInstanceInGroupInfoHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryBotInstanceInGroupInfoHeaders) GoString() string {
	return s.String()
}

func (s *QueryBotInstanceInGroupInfoHeaders) SetCommonHeaders(v map[string]*string) *QueryBotInstanceInGroupInfoHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryBotInstanceInGroupInfoHeaders) SetXAcsDingtalkAccessToken(v string) *QueryBotInstanceInGroupInfoHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryBotInstanceInGroupInfoRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// 0
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// dingykcdkjnwpcll27gm
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s QueryBotInstanceInGroupInfoRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBotInstanceInGroupInfoRequest) GoString() string {
	return s.String()
}

func (s *QueryBotInstanceInGroupInfoRequest) SetPageNumber(v int32) *QueryBotInstanceInGroupInfoRequest {
	s.PageNumber = &v
	return s
}

func (s *QueryBotInstanceInGroupInfoRequest) SetPageSize(v int32) *QueryBotInstanceInGroupInfoRequest {
	s.PageSize = &v
	return s
}

func (s *QueryBotInstanceInGroupInfoRequest) SetRobotCode(v string) *QueryBotInstanceInGroupInfoRequest {
	s.RobotCode = &v
	return s
}

type QueryBotInstanceInGroupInfoResponseBody struct {
	HasMore             *bool     `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	OpenConversationIds []*string `json:"openConversationIds,omitempty" xml:"openConversationIds,omitempty" type:"Repeated"`
}

func (s QueryBotInstanceInGroupInfoResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryBotInstanceInGroupInfoResponseBody) GoString() string {
	return s.String()
}

func (s *QueryBotInstanceInGroupInfoResponseBody) SetHasMore(v bool) *QueryBotInstanceInGroupInfoResponseBody {
	s.HasMore = &v
	return s
}

func (s *QueryBotInstanceInGroupInfoResponseBody) SetOpenConversationIds(v []*string) *QueryBotInstanceInGroupInfoResponseBody {
	s.OpenConversationIds = v
	return s
}

type QueryBotInstanceInGroupInfoResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryBotInstanceInGroupInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryBotInstanceInGroupInfoResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBotInstanceInGroupInfoResponse) GoString() string {
	return s.String()
}

func (s *QueryBotInstanceInGroupInfoResponse) SetHeaders(v map[string]*string) *QueryBotInstanceInGroupInfoResponse {
	s.Headers = v
	return s
}

func (s *QueryBotInstanceInGroupInfoResponse) SetStatusCode(v int32) *QueryBotInstanceInGroupInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryBotInstanceInGroupInfoResponse) SetBody(v *QueryBotInstanceInGroupInfoResponseBody) *QueryBotInstanceInGroupInfoResponse {
	s.Body = v
	return s
}

type QueryRobotDingReadStatusHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryRobotDingReadStatusHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotDingReadStatusHeaders) GoString() string {
	return s.String()
}

func (s *QueryRobotDingReadStatusHeaders) SetCommonHeaders(v map[string]*string) *QueryRobotDingReadStatusHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryRobotDingReadStatusHeaders) SetXAcsDingtalkAccessToken(v string) *QueryRobotDingReadStatusHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryRobotDingReadStatusRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// openDingId
	OpenDingId *string `json:"openDingId,omitempty" xml:"openDingId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// robotCode
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s QueryRobotDingReadStatusRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotDingReadStatusRequest) GoString() string {
	return s.String()
}

func (s *QueryRobotDingReadStatusRequest) SetOpenDingId(v string) *QueryRobotDingReadStatusRequest {
	s.OpenDingId = &v
	return s
}

func (s *QueryRobotDingReadStatusRequest) SetRobotCode(v string) *QueryRobotDingReadStatusRequest {
	s.RobotCode = &v
	return s
}

type QueryRobotDingReadStatusResponseBody struct {
	Result  *QueryRobotDingReadStatusResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                       `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryRobotDingReadStatusResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotDingReadStatusResponseBody) GoString() string {
	return s.String()
}

func (s *QueryRobotDingReadStatusResponseBody) SetResult(v *QueryRobotDingReadStatusResponseBodyResult) *QueryRobotDingReadStatusResponseBody {
	s.Result = v
	return s
}

func (s *QueryRobotDingReadStatusResponseBody) SetSuccess(v bool) *QueryRobotDingReadStatusResponseBody {
	s.Success = &v
	return s
}

type QueryRobotDingReadStatusResponseBodyResult struct {
	RobotDingReadInfoList []*QueryRobotDingReadStatusResponseBodyResultRobotDingReadInfoList `json:"robotDingReadInfoList,omitempty" xml:"robotDingReadInfoList,omitempty" type:"Repeated"`
}

func (s QueryRobotDingReadStatusResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotDingReadStatusResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryRobotDingReadStatusResponseBodyResult) SetRobotDingReadInfoList(v []*QueryRobotDingReadStatusResponseBodyResultRobotDingReadInfoList) *QueryRobotDingReadStatusResponseBodyResult {
	s.RobotDingReadInfoList = v
	return s
}

type QueryRobotDingReadStatusResponseBodyResultRobotDingReadInfoList struct {
	ReadStatus *string `json:"readStatus,omitempty" xml:"readStatus,omitempty"`
	UserId     *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QueryRobotDingReadStatusResponseBodyResultRobotDingReadInfoList) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotDingReadStatusResponseBodyResultRobotDingReadInfoList) GoString() string {
	return s.String()
}

func (s *QueryRobotDingReadStatusResponseBodyResultRobotDingReadInfoList) SetReadStatus(v string) *QueryRobotDingReadStatusResponseBodyResultRobotDingReadInfoList {
	s.ReadStatus = &v
	return s
}

func (s *QueryRobotDingReadStatusResponseBodyResultRobotDingReadInfoList) SetUserId(v string) *QueryRobotDingReadStatusResponseBodyResultRobotDingReadInfoList {
	s.UserId = &v
	return s
}

type QueryRobotDingReadStatusResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryRobotDingReadStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryRobotDingReadStatusResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotDingReadStatusResponse) GoString() string {
	return s.String()
}

func (s *QueryRobotDingReadStatusResponse) SetHeaders(v map[string]*string) *QueryRobotDingReadStatusResponse {
	s.Headers = v
	return s
}

func (s *QueryRobotDingReadStatusResponse) SetStatusCode(v int32) *QueryRobotDingReadStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryRobotDingReadStatusResponse) SetBody(v *QueryRobotDingReadStatusResponseBody) *QueryRobotDingReadStatusResponse {
	s.Body = v
	return s
}

type QueryRobotInstanceInGroupInfoHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryRobotInstanceInGroupInfoHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotInstanceInGroupInfoHeaders) GoString() string {
	return s.String()
}

func (s *QueryRobotInstanceInGroupInfoHeaders) SetCommonHeaders(v map[string]*string) *QueryRobotInstanceInGroupInfoHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryRobotInstanceInGroupInfoHeaders) SetXAcsDingtalkAccessToken(v string) *QueryRobotInstanceInGroupInfoHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryRobotInstanceInGroupInfoRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// 10
	MaxResult *int32 `json:"maxResult,omitempty" xml:"maxResult,omitempty"`
	// example:
	//
	// v1:123456
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// dingxxxxxxxxcll27gm
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s QueryRobotInstanceInGroupInfoRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotInstanceInGroupInfoRequest) GoString() string {
	return s.String()
}

func (s *QueryRobotInstanceInGroupInfoRequest) SetMaxResult(v int32) *QueryRobotInstanceInGroupInfoRequest {
	s.MaxResult = &v
	return s
}

func (s *QueryRobotInstanceInGroupInfoRequest) SetNextToken(v string) *QueryRobotInstanceInGroupInfoRequest {
	s.NextToken = &v
	return s
}

func (s *QueryRobotInstanceInGroupInfoRequest) SetRobotCode(v string) *QueryRobotInstanceInGroupInfoRequest {
	s.RobotCode = &v
	return s
}

type QueryRobotInstanceInGroupInfoResponseBody struct {
	HasMore             *bool     `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	NextToken           *string   `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	OpenConversationIds []*string `json:"openConversationIds,omitempty" xml:"openConversationIds,omitempty" type:"Repeated"`
}

func (s QueryRobotInstanceInGroupInfoResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotInstanceInGroupInfoResponseBody) GoString() string {
	return s.String()
}

func (s *QueryRobotInstanceInGroupInfoResponseBody) SetHasMore(v bool) *QueryRobotInstanceInGroupInfoResponseBody {
	s.HasMore = &v
	return s
}

func (s *QueryRobotInstanceInGroupInfoResponseBody) SetNextToken(v string) *QueryRobotInstanceInGroupInfoResponseBody {
	s.NextToken = &v
	return s
}

func (s *QueryRobotInstanceInGroupInfoResponseBody) SetOpenConversationIds(v []*string) *QueryRobotInstanceInGroupInfoResponseBody {
	s.OpenConversationIds = v
	return s
}

type QueryRobotInstanceInGroupInfoResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryRobotInstanceInGroupInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryRobotInstanceInGroupInfoResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotInstanceInGroupInfoResponse) GoString() string {
	return s.String()
}

func (s *QueryRobotInstanceInGroupInfoResponse) SetHeaders(v map[string]*string) *QueryRobotInstanceInGroupInfoResponse {
	s.Headers = v
	return s
}

func (s *QueryRobotInstanceInGroupInfoResponse) SetStatusCode(v int32) *QueryRobotInstanceInGroupInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryRobotInstanceInGroupInfoResponse) SetBody(v *QueryRobotInstanceInGroupInfoResponseBody) *QueryRobotInstanceInGroupInfoResponse {
	s.Body = v
	return s
}

type QueryRobotPluginHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryRobotPluginHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotPluginHeaders) GoString() string {
	return s.String()
}

func (s *QueryRobotPluginHeaders) SetCommonHeaders(v map[string]*string) *QueryRobotPluginHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryRobotPluginHeaders) SetXAcsDingtalkAccessToken(v string) *QueryRobotPluginHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryRobotPluginRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// dingykcdkjnwpcll27gm
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s QueryRobotPluginRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotPluginRequest) GoString() string {
	return s.String()
}

func (s *QueryRobotPluginRequest) SetRobotCode(v string) *QueryRobotPluginRequest {
	s.RobotCode = &v
	return s
}

type QueryRobotPluginResponseBody struct {
	PluginInfoList []*QueryRobotPluginResponseBodyPluginInfoList `json:"pluginInfoList,omitempty" xml:"pluginInfoList,omitempty" type:"Repeated"`
}

func (s QueryRobotPluginResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotPluginResponseBody) GoString() string {
	return s.String()
}

func (s *QueryRobotPluginResponseBody) SetPluginInfoList(v []*QueryRobotPluginResponseBodyPluginInfoList) *QueryRobotPluginResponseBody {
	s.PluginInfoList = v
	return s
}

type QueryRobotPluginResponseBodyPluginInfoList struct {
	// example:
	//
	// @lALPDtXaDkO3j7hgYA
	Icon *string `json:"icon,omitempty" xml:"icon,omitempty"`
	// example:
	//
	// https://www.dingtalk.com
	MobileUrl *string `json:"mobileUrl,omitempty" xml:"mobileUrl,omitempty"`
	// example:
	//
	// 快捷入口名称
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// example:
	//
	// https://www.dingtalk.com
	PcUrl *string `json:"pcUrl,omitempty" xml:"pcUrl,omitempty"`
}

func (s QueryRobotPluginResponseBodyPluginInfoList) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotPluginResponseBodyPluginInfoList) GoString() string {
	return s.String()
}

func (s *QueryRobotPluginResponseBodyPluginInfoList) SetIcon(v string) *QueryRobotPluginResponseBodyPluginInfoList {
	s.Icon = &v
	return s
}

func (s *QueryRobotPluginResponseBodyPluginInfoList) SetMobileUrl(v string) *QueryRobotPluginResponseBodyPluginInfoList {
	s.MobileUrl = &v
	return s
}

func (s *QueryRobotPluginResponseBodyPluginInfoList) SetName(v string) *QueryRobotPluginResponseBodyPluginInfoList {
	s.Name = &v
	return s
}

func (s *QueryRobotPluginResponseBodyPluginInfoList) SetPcUrl(v string) *QueryRobotPluginResponseBodyPluginInfoList {
	s.PcUrl = &v
	return s
}

type QueryRobotPluginResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryRobotPluginResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryRobotPluginResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryRobotPluginResponse) GoString() string {
	return s.String()
}

func (s *QueryRobotPluginResponse) SetHeaders(v map[string]*string) *QueryRobotPluginResponse {
	s.Headers = v
	return s
}

func (s *QueryRobotPluginResponse) SetStatusCode(v int32) *QueryRobotPluginResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryRobotPluginResponse) SetBody(v *QueryRobotPluginResponseBody) *QueryRobotPluginResponse {
	s.Body = v
	return s
}

type RobotMessageFileDownloadHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s RobotMessageFileDownloadHeaders) String() string {
	return tea.Prettify(s)
}

func (s RobotMessageFileDownloadHeaders) GoString() string {
	return s.String()
}

func (s *RobotMessageFileDownloadHeaders) SetCommonHeaders(v map[string]*string) *RobotMessageFileDownloadHeaders {
	s.CommonHeaders = v
	return s
}

func (s *RobotMessageFileDownloadHeaders) SetXAcsDingtalkAccessToken(v string) *RobotMessageFileDownloadHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type RobotMessageFileDownloadRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// mIofN681YE3f/+m+NntqpZSvSH2iMD6xP7Ow/ezdb1Wgn38tqVwL+zoRgzXipAMzmV5uhVKUlBdjKugAIvsm+TrvaPI0JYCMjvFMAlXvMWnMJsi2nZ9a0+N2c9CoV90hiB/B+fEThASPz+jmIa4J6x4WTsmmU3E/AopGsSGugE+hkHBcu52o76Yd2SCpPNUqenvdySSqjowEt1+Ddz55/9Qj8Y8ZhTryqsb7tYwzLFB+F3lsWCotXBOQvEgy3e/bEQtOyV6YrP3KG6YNSb3Q==
	DownloadCode *string `json:"downloadCode,omitempty" xml:"downloadCode,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// dingue4kfzdxbyn0pjqd
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s RobotMessageFileDownloadRequest) String() string {
	return tea.Prettify(s)
}

func (s RobotMessageFileDownloadRequest) GoString() string {
	return s.String()
}

func (s *RobotMessageFileDownloadRequest) SetDownloadCode(v string) *RobotMessageFileDownloadRequest {
	s.DownloadCode = &v
	return s
}

func (s *RobotMessageFileDownloadRequest) SetRobotCode(v string) *RobotMessageFileDownloadRequest {
	s.RobotCode = &v
	return s
}

type RobotMessageFileDownloadResponseBody struct {
	// This parameter is required.
	DownloadUrl *string `json:"downloadUrl,omitempty" xml:"downloadUrl,omitempty"`
}

func (s RobotMessageFileDownloadResponseBody) String() string {
	return tea.Prettify(s)
}

func (s RobotMessageFileDownloadResponseBody) GoString() string {
	return s.String()
}

func (s *RobotMessageFileDownloadResponseBody) SetDownloadUrl(v string) *RobotMessageFileDownloadResponseBody {
	s.DownloadUrl = &v
	return s
}

type RobotMessageFileDownloadResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RobotMessageFileDownloadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RobotMessageFileDownloadResponse) String() string {
	return tea.Prettify(s)
}

func (s RobotMessageFileDownloadResponse) GoString() string {
	return s.String()
}

func (s *RobotMessageFileDownloadResponse) SetHeaders(v map[string]*string) *RobotMessageFileDownloadResponse {
	s.Headers = v
	return s
}

func (s *RobotMessageFileDownloadResponse) SetStatusCode(v int32) *RobotMessageFileDownloadResponse {
	s.StatusCode = &v
	return s
}

func (s *RobotMessageFileDownloadResponse) SetBody(v *RobotMessageFileDownloadResponseBody) *RobotMessageFileDownloadResponse {
	s.Body = v
	return s
}

type RobotRecallDingHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s RobotRecallDingHeaders) String() string {
	return tea.Prettify(s)
}

func (s RobotRecallDingHeaders) GoString() string {
	return s.String()
}

func (s *RobotRecallDingHeaders) SetCommonHeaders(v map[string]*string) *RobotRecallDingHeaders {
	s.CommonHeaders = v
	return s
}

func (s *RobotRecallDingHeaders) SetXAcsDingtalkAccessToken(v string) *RobotRecallDingHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type RobotRecallDingRequest struct {
	// This parameter is required.
	OpenDingId *string `json:"openDingId,omitempty" xml:"openDingId,omitempty"`
	// This parameter is required.
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s RobotRecallDingRequest) String() string {
	return tea.Prettify(s)
}

func (s RobotRecallDingRequest) GoString() string {
	return s.String()
}

func (s *RobotRecallDingRequest) SetOpenDingId(v string) *RobotRecallDingRequest {
	s.OpenDingId = &v
	return s
}

func (s *RobotRecallDingRequest) SetRobotCode(v string) *RobotRecallDingRequest {
	s.RobotCode = &v
	return s
}

type RobotRecallDingResponseBody struct {
	OpenDingId *string `json:"openDingId,omitempty" xml:"openDingId,omitempty"`
}

func (s RobotRecallDingResponseBody) String() string {
	return tea.Prettify(s)
}

func (s RobotRecallDingResponseBody) GoString() string {
	return s.String()
}

func (s *RobotRecallDingResponseBody) SetOpenDingId(v string) *RobotRecallDingResponseBody {
	s.OpenDingId = &v
	return s
}

type RobotRecallDingResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RobotRecallDingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RobotRecallDingResponse) String() string {
	return tea.Prettify(s)
}

func (s RobotRecallDingResponse) GoString() string {
	return s.String()
}

func (s *RobotRecallDingResponse) SetHeaders(v map[string]*string) *RobotRecallDingResponse {
	s.Headers = v
	return s
}

func (s *RobotRecallDingResponse) SetStatusCode(v int32) *RobotRecallDingResponse {
	s.StatusCode = &v
	return s
}

func (s *RobotRecallDingResponse) SetBody(v *RobotRecallDingResponseBody) *RobotRecallDingResponse {
	s.Body = v
	return s
}

type RobotRecallEmotionHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s RobotRecallEmotionHeaders) String() string {
	return tea.Prettify(s)
}

func (s RobotRecallEmotionHeaders) GoString() string {
	return s.String()
}

func (s *RobotRecallEmotionHeaders) SetCommonHeaders(v map[string]*string) *RobotRecallEmotionHeaders {
	s.CommonHeaders = v
	return s
}

func (s *RobotRecallEmotionHeaders) SetXAcsDingtalkAccessToken(v string) *RobotRecallEmotionHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type RobotRecallEmotionRequest struct {
	// example:
	//
	// OK
	EmotionName *string `json:"emotionName,omitempty" xml:"emotionName,omitempty"`
	EmotionType *int32  `json:"emotionType,omitempty" xml:"emotionType,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// cidxxx
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// msgxxxx
	OpenMsgId *string `json:"openMsgId,omitempty" xml:"openMsgId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 213123
	RobotCode   *string                               `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
	TextEmotion *RobotRecallEmotionRequestTextEmotion `json:"textEmotion,omitempty" xml:"textEmotion,omitempty" type:"Struct"`
}

func (s RobotRecallEmotionRequest) String() string {
	return tea.Prettify(s)
}

func (s RobotRecallEmotionRequest) GoString() string {
	return s.String()
}

func (s *RobotRecallEmotionRequest) SetEmotionName(v string) *RobotRecallEmotionRequest {
	s.EmotionName = &v
	return s
}

func (s *RobotRecallEmotionRequest) SetEmotionType(v int32) *RobotRecallEmotionRequest {
	s.EmotionType = &v
	return s
}

func (s *RobotRecallEmotionRequest) SetOpenConversationId(v string) *RobotRecallEmotionRequest {
	s.OpenConversationId = &v
	return s
}

func (s *RobotRecallEmotionRequest) SetOpenMsgId(v string) *RobotRecallEmotionRequest {
	s.OpenMsgId = &v
	return s
}

func (s *RobotRecallEmotionRequest) SetRobotCode(v string) *RobotRecallEmotionRequest {
	s.RobotCode = &v
	return s
}

func (s *RobotRecallEmotionRequest) SetTextEmotion(v *RobotRecallEmotionRequestTextEmotion) *RobotRecallEmotionRequest {
	s.TextEmotion = v
	return s
}

type RobotRecallEmotionRequestTextEmotion struct {
	// example:
	//
	// im_bg_1
	BackgroundId *string `json:"backgroundId,omitempty" xml:"backgroundId,omitempty"`
	// example:
	//
	// 12345
	EmotionId *string `json:"emotionId,omitempty" xml:"emotionId,omitempty"`
	// example:
	//
	// OK
	EmotionName *string `json:"emotionName,omitempty" xml:"emotionName,omitempty"`
	// example:
	//
	// OK
	Text *string `json:"text,omitempty" xml:"text,omitempty"`
}

func (s RobotRecallEmotionRequestTextEmotion) String() string {
	return tea.Prettify(s)
}

func (s RobotRecallEmotionRequestTextEmotion) GoString() string {
	return s.String()
}

func (s *RobotRecallEmotionRequestTextEmotion) SetBackgroundId(v string) *RobotRecallEmotionRequestTextEmotion {
	s.BackgroundId = &v
	return s
}

func (s *RobotRecallEmotionRequestTextEmotion) SetEmotionId(v string) *RobotRecallEmotionRequestTextEmotion {
	s.EmotionId = &v
	return s
}

func (s *RobotRecallEmotionRequestTextEmotion) SetEmotionName(v string) *RobotRecallEmotionRequestTextEmotion {
	s.EmotionName = &v
	return s
}

func (s *RobotRecallEmotionRequestTextEmotion) SetText(v string) *RobotRecallEmotionRequestTextEmotion {
	s.Text = &v
	return s
}

type RobotRecallEmotionResponseBody struct {
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s RobotRecallEmotionResponseBody) String() string {
	return tea.Prettify(s)
}

func (s RobotRecallEmotionResponseBody) GoString() string {
	return s.String()
}

func (s *RobotRecallEmotionResponseBody) SetSuccess(v bool) *RobotRecallEmotionResponseBody {
	s.Success = &v
	return s
}

type RobotRecallEmotionResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RobotRecallEmotionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RobotRecallEmotionResponse) String() string {
	return tea.Prettify(s)
}

func (s RobotRecallEmotionResponse) GoString() string {
	return s.String()
}

func (s *RobotRecallEmotionResponse) SetHeaders(v map[string]*string) *RobotRecallEmotionResponse {
	s.Headers = v
	return s
}

func (s *RobotRecallEmotionResponse) SetStatusCode(v int32) *RobotRecallEmotionResponse {
	s.StatusCode = &v
	return s
}

func (s *RobotRecallEmotionResponse) SetBody(v *RobotRecallEmotionResponseBody) *RobotRecallEmotionResponse {
	s.Body = v
	return s
}

type RobotReplyEmotionHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s RobotReplyEmotionHeaders) String() string {
	return tea.Prettify(s)
}

func (s RobotReplyEmotionHeaders) GoString() string {
	return s.String()
}

func (s *RobotReplyEmotionHeaders) SetCommonHeaders(v map[string]*string) *RobotReplyEmotionHeaders {
	s.CommonHeaders = v
	return s
}

func (s *RobotReplyEmotionHeaders) SetXAcsDingtalkAccessToken(v string) *RobotReplyEmotionHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type RobotReplyEmotionRequest struct {
	// example:
	//
	// OK
	EmotionName *string `json:"emotionName,omitempty" xml:"emotionName,omitempty"`
	EmotionType *int32  `json:"emotionType,omitempty" xml:"emotionType,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// cidxxx
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// msgxxxx
	OpenMsgId *string `json:"openMsgId,omitempty" xml:"openMsgId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 213123
	RobotCode   *string                              `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
	TextEmotion *RobotReplyEmotionRequestTextEmotion `json:"textEmotion,omitempty" xml:"textEmotion,omitempty" type:"Struct"`
}

func (s RobotReplyEmotionRequest) String() string {
	return tea.Prettify(s)
}

func (s RobotReplyEmotionRequest) GoString() string {
	return s.String()
}

func (s *RobotReplyEmotionRequest) SetEmotionName(v string) *RobotReplyEmotionRequest {
	s.EmotionName = &v
	return s
}

func (s *RobotReplyEmotionRequest) SetEmotionType(v int32) *RobotReplyEmotionRequest {
	s.EmotionType = &v
	return s
}

func (s *RobotReplyEmotionRequest) SetOpenConversationId(v string) *RobotReplyEmotionRequest {
	s.OpenConversationId = &v
	return s
}

func (s *RobotReplyEmotionRequest) SetOpenMsgId(v string) *RobotReplyEmotionRequest {
	s.OpenMsgId = &v
	return s
}

func (s *RobotReplyEmotionRequest) SetRobotCode(v string) *RobotReplyEmotionRequest {
	s.RobotCode = &v
	return s
}

func (s *RobotReplyEmotionRequest) SetTextEmotion(v *RobotReplyEmotionRequestTextEmotion) *RobotReplyEmotionRequest {
	s.TextEmotion = v
	return s
}

type RobotReplyEmotionRequestTextEmotion struct {
	// example:
	//
	// im_bg_1
	BackgroundId *string `json:"backgroundId,omitempty" xml:"backgroundId,omitempty"`
	// example:
	//
	// 12345
	EmotionId *string `json:"emotionId,omitempty" xml:"emotionId,omitempty"`
	// example:
	//
	// OK
	EmotionName *string `json:"emotionName,omitempty" xml:"emotionName,omitempty"`
	// example:
	//
	// OK
	Text *string `json:"text,omitempty" xml:"text,omitempty"`
}

func (s RobotReplyEmotionRequestTextEmotion) String() string {
	return tea.Prettify(s)
}

func (s RobotReplyEmotionRequestTextEmotion) GoString() string {
	return s.String()
}

func (s *RobotReplyEmotionRequestTextEmotion) SetBackgroundId(v string) *RobotReplyEmotionRequestTextEmotion {
	s.BackgroundId = &v
	return s
}

func (s *RobotReplyEmotionRequestTextEmotion) SetEmotionId(v string) *RobotReplyEmotionRequestTextEmotion {
	s.EmotionId = &v
	return s
}

func (s *RobotReplyEmotionRequestTextEmotion) SetEmotionName(v string) *RobotReplyEmotionRequestTextEmotion {
	s.EmotionName = &v
	return s
}

func (s *RobotReplyEmotionRequestTextEmotion) SetText(v string) *RobotReplyEmotionRequestTextEmotion {
	s.Text = &v
	return s
}

type RobotReplyEmotionResponseBody struct {
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s RobotReplyEmotionResponseBody) String() string {
	return tea.Prettify(s)
}

func (s RobotReplyEmotionResponseBody) GoString() string {
	return s.String()
}

func (s *RobotReplyEmotionResponseBody) SetSuccess(v bool) *RobotReplyEmotionResponseBody {
	s.Success = &v
	return s
}

type RobotReplyEmotionResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RobotReplyEmotionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RobotReplyEmotionResponse) String() string {
	return tea.Prettify(s)
}

func (s RobotReplyEmotionResponse) GoString() string {
	return s.String()
}

func (s *RobotReplyEmotionResponse) SetHeaders(v map[string]*string) *RobotReplyEmotionResponse {
	s.Headers = v
	return s
}

func (s *RobotReplyEmotionResponse) SetStatusCode(v int32) *RobotReplyEmotionResponse {
	s.StatusCode = &v
	return s
}

func (s *RobotReplyEmotionResponse) SetBody(v *RobotReplyEmotionResponseBody) *RobotReplyEmotionResponse {
	s.Body = v
	return s
}

type RobotSendDingHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s RobotSendDingHeaders) String() string {
	return tea.Prettify(s)
}

func (s RobotSendDingHeaders) GoString() string {
	return s.String()
}

func (s *RobotSendDingHeaders) SetCommonHeaders(v map[string]*string) *RobotSendDingHeaders {
	s.CommonHeaders = v
	return s
}

func (s *RobotSendDingHeaders) SetXAcsDingtalkAccessToken(v string) *RobotSendDingHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type RobotSendDingRequest struct {
	// example:
	//
	// Standard_Female_Voice
	CallVoice *string `json:"callVoice,omitempty" xml:"callVoice,omitempty"`
	// This parameter is required.
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// This parameter is required.
	ReceiverUserIdList []*string `json:"receiverUserIdList,omitempty" xml:"receiverUserIdList,omitempty" type:"Repeated"`
	// This parameter is required.
	//
	// example:
	//
	// 1:APP，2:短信，3:电话
	RemindType *int32 `json:"remindType,omitempty" xml:"remindType,omitempty"`
	// This parameter is required.
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s RobotSendDingRequest) String() string {
	return tea.Prettify(s)
}

func (s RobotSendDingRequest) GoString() string {
	return s.String()
}

func (s *RobotSendDingRequest) SetCallVoice(v string) *RobotSendDingRequest {
	s.CallVoice = &v
	return s
}

func (s *RobotSendDingRequest) SetContent(v string) *RobotSendDingRequest {
	s.Content = &v
	return s
}

func (s *RobotSendDingRequest) SetReceiverUserIdList(v []*string) *RobotSendDingRequest {
	s.ReceiverUserIdList = v
	return s
}

func (s *RobotSendDingRequest) SetRemindType(v int32) *RobotSendDingRequest {
	s.RemindType = &v
	return s
}

func (s *RobotSendDingRequest) SetRobotCode(v string) *RobotSendDingRequest {
	s.RobotCode = &v
	return s
}

type RobotSendDingResponseBody struct {
	// This parameter is required.
	FailedList map[string]interface{} `json:"failedList,omitempty" xml:"failedList,omitempty"`
	// This parameter is required.
	OpenDingId *string `json:"openDingId,omitempty" xml:"openDingId,omitempty"`
}

func (s RobotSendDingResponseBody) String() string {
	return tea.Prettify(s)
}

func (s RobotSendDingResponseBody) GoString() string {
	return s.String()
}

func (s *RobotSendDingResponseBody) SetFailedList(v map[string]interface{}) *RobotSendDingResponseBody {
	s.FailedList = v
	return s
}

func (s *RobotSendDingResponseBody) SetOpenDingId(v string) *RobotSendDingResponseBody {
	s.OpenDingId = &v
	return s
}

type RobotSendDingResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RobotSendDingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RobotSendDingResponse) String() string {
	return tea.Prettify(s)
}

func (s RobotSendDingResponse) GoString() string {
	return s.String()
}

func (s *RobotSendDingResponse) SetHeaders(v map[string]*string) *RobotSendDingResponse {
	s.Headers = v
	return s
}

func (s *RobotSendDingResponse) SetStatusCode(v int32) *RobotSendDingResponse {
	s.StatusCode = &v
	return s
}

func (s *RobotSendDingResponse) SetBody(v *RobotSendDingResponseBody) *RobotSendDingResponse {
	s.Body = v
	return s
}

type SendRobotDingMessageHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s SendRobotDingMessageHeaders) String() string {
	return tea.Prettify(s)
}

func (s SendRobotDingMessageHeaders) GoString() string {
	return s.String()
}

func (s *SendRobotDingMessageHeaders) SetCommonHeaders(v map[string]*string) *SendRobotDingMessageHeaders {
	s.CommonHeaders = v
	return s
}

func (s *SendRobotDingMessageHeaders) SetXAcsDingtalkAccessToken(v string) *SendRobotDingMessageHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type SendRobotDingMessageRequest struct {
	// This parameter is required.
	ContentParams map[string]*string `json:"contentParams,omitempty" xml:"contentParams,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// template_ding_diot_monitor
	DingTemplateId *string `json:"dingTemplateId,omitempty" xml:"dingTemplateId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// cidfCSpXXXXXXXXXXXchatbotId
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
	// This parameter is required.
	ReceiverUserIdList []*string `json:"receiverUserIdList,omitempty" xml:"receiverUserIdList,omitempty" type:"Repeated"`
	// This parameter is required.
	//
	// example:
	//
	// qF9j5G8hmFLiqJ11629XXXXXXXX
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s SendRobotDingMessageRequest) String() string {
	return tea.Prettify(s)
}

func (s SendRobotDingMessageRequest) GoString() string {
	return s.String()
}

func (s *SendRobotDingMessageRequest) SetContentParams(v map[string]*string) *SendRobotDingMessageRequest {
	s.ContentParams = v
	return s
}

func (s *SendRobotDingMessageRequest) SetDingTemplateId(v string) *SendRobotDingMessageRequest {
	s.DingTemplateId = &v
	return s
}

func (s *SendRobotDingMessageRequest) SetOpenConversationId(v string) *SendRobotDingMessageRequest {
	s.OpenConversationId = &v
	return s
}

func (s *SendRobotDingMessageRequest) SetReceiverUserIdList(v []*string) *SendRobotDingMessageRequest {
	s.ReceiverUserIdList = v
	return s
}

func (s *SendRobotDingMessageRequest) SetRobotCode(v string) *SendRobotDingMessageRequest {
	s.RobotCode = &v
	return s
}

type SendRobotDingMessageResponseBody struct {
	// This parameter is required.
	DingSendResultId *string `json:"dingSendResultId,omitempty" xml:"dingSendResultId,omitempty"`
}

func (s SendRobotDingMessageResponseBody) String() string {
	return tea.Prettify(s)
}

func (s SendRobotDingMessageResponseBody) GoString() string {
	return s.String()
}

func (s *SendRobotDingMessageResponseBody) SetDingSendResultId(v string) *SendRobotDingMessageResponseBody {
	s.DingSendResultId = &v
	return s
}

type SendRobotDingMessageResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SendRobotDingMessageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SendRobotDingMessageResponse) String() string {
	return tea.Prettify(s)
}

func (s SendRobotDingMessageResponse) GoString() string {
	return s.String()
}

func (s *SendRobotDingMessageResponse) SetHeaders(v map[string]*string) *SendRobotDingMessageResponse {
	s.Headers = v
	return s
}

func (s *SendRobotDingMessageResponse) SetStatusCode(v int32) *SendRobotDingMessageResponse {
	s.StatusCode = &v
	return s
}

func (s *SendRobotDingMessageResponse) SetBody(v *SendRobotDingMessageResponseBody) *SendRobotDingMessageResponse {
	s.Body = v
	return s
}

type SetRobotPluginHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s SetRobotPluginHeaders) String() string {
	return tea.Prettify(s)
}

func (s SetRobotPluginHeaders) GoString() string {
	return s.String()
}

func (s *SetRobotPluginHeaders) SetCommonHeaders(v map[string]*string) *SetRobotPluginHeaders {
	s.CommonHeaders = v
	return s
}

func (s *SetRobotPluginHeaders) SetXAcsDingtalkAccessToken(v string) *SetRobotPluginHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type SetRobotPluginRequest struct {
	PluginInfoList []*SetRobotPluginRequestPluginInfoList `json:"pluginInfoList,omitempty" xml:"pluginInfoList,omitempty" type:"Repeated"`
	// example:
	//
	// dingncjdnfpkN7dsh
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
}

func (s SetRobotPluginRequest) String() string {
	return tea.Prettify(s)
}

func (s SetRobotPluginRequest) GoString() string {
	return s.String()
}

func (s *SetRobotPluginRequest) SetPluginInfoList(v []*SetRobotPluginRequestPluginInfoList) *SetRobotPluginRequest {
	s.PluginInfoList = v
	return s
}

func (s *SetRobotPluginRequest) SetRobotCode(v string) *SetRobotPluginRequest {
	s.RobotCode = &v
	return s
}

type SetRobotPluginRequestPluginInfoList struct {
	// This parameter is required.
	//
	// example:
	//
	// @lALPDtXaDkO3j7hgYA
	Icon *string `json:"icon,omitempty" xml:"icon,omitempty"`
	// example:
	//
	// https://www.dingtalk.com
	MobileUrl *string `json:"mobileUrl,omitempty" xml:"mobileUrl,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 快捷入口名字
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// example:
	//
	// https://www.dingtalk.com
	PcUrl *string `json:"pcUrl,omitempty" xml:"pcUrl,omitempty"`
}

func (s SetRobotPluginRequestPluginInfoList) String() string {
	return tea.Prettify(s)
}

func (s SetRobotPluginRequestPluginInfoList) GoString() string {
	return s.String()
}

func (s *SetRobotPluginRequestPluginInfoList) SetIcon(v string) *SetRobotPluginRequestPluginInfoList {
	s.Icon = &v
	return s
}

func (s *SetRobotPluginRequestPluginInfoList) SetMobileUrl(v string) *SetRobotPluginRequestPluginInfoList {
	s.MobileUrl = &v
	return s
}

func (s *SetRobotPluginRequestPluginInfoList) SetName(v string) *SetRobotPluginRequestPluginInfoList {
	s.Name = &v
	return s
}

func (s *SetRobotPluginRequestPluginInfoList) SetPcUrl(v string) *SetRobotPluginRequestPluginInfoList {
	s.PcUrl = &v
	return s
}

type SetRobotPluginResponseBody struct {
	Result *bool `json:"result,omitempty" xml:"result,omitempty"`
}

func (s SetRobotPluginResponseBody) String() string {
	return tea.Prettify(s)
}

func (s SetRobotPluginResponseBody) GoString() string {
	return s.String()
}

func (s *SetRobotPluginResponseBody) SetResult(v bool) *SetRobotPluginResponseBody {
	s.Result = &v
	return s
}

type SetRobotPluginResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetRobotPluginResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetRobotPluginResponse) String() string {
	return tea.Prettify(s)
}

func (s SetRobotPluginResponse) GoString() string {
	return s.String()
}

func (s *SetRobotPluginResponse) SetHeaders(v map[string]*string) *SetRobotPluginResponse {
	s.Headers = v
	return s
}

func (s *SetRobotPluginResponse) SetStatusCode(v int32) *SetRobotPluginResponse {
	s.StatusCode = &v
	return s
}

func (s *SetRobotPluginResponse) SetBody(v *SetRobotPluginResponseBody) *SetRobotPluginResponse {
	s.Body = v
	return s
}

type UpdateCustomRobotOutgoingHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s UpdateCustomRobotOutgoingHeaders) String() string {
	return tea.Prettify(s)
}

func (s UpdateCustomRobotOutgoingHeaders) GoString() string {
	return s.String()
}

func (s *UpdateCustomRobotOutgoingHeaders) SetCommonHeaders(v map[string]*string) *UpdateCustomRobotOutgoingHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UpdateCustomRobotOutgoingHeaders) SetXAcsDingtalkAccessToken(v string) *UpdateCustomRobotOutgoingHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type UpdateCustomRobotOutgoingRequest struct {
	// This parameter is required.
	OutgoingUrl *string `json:"outgoingUrl,omitempty" xml:"outgoingUrl,omitempty"`
	// This parameter is required.
	Token           *string `json:"token,omitempty" xml:"token,omitempty"`
	UserCustomToken *string `json:"userCustomToken,omitempty" xml:"userCustomToken,omitempty"`
}

func (s UpdateCustomRobotOutgoingRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateCustomRobotOutgoingRequest) GoString() string {
	return s.String()
}

func (s *UpdateCustomRobotOutgoingRequest) SetOutgoingUrl(v string) *UpdateCustomRobotOutgoingRequest {
	s.OutgoingUrl = &v
	return s
}

func (s *UpdateCustomRobotOutgoingRequest) SetToken(v string) *UpdateCustomRobotOutgoingRequest {
	s.Token = &v
	return s
}

func (s *UpdateCustomRobotOutgoingRequest) SetUserCustomToken(v string) *UpdateCustomRobotOutgoingRequest {
	s.UserCustomToken = &v
	return s
}

type UpdateCustomRobotOutgoingResponseBody struct {
	OriginalUrl *string `json:"originalUrl,omitempty" xml:"originalUrl,omitempty"`
	Result      *bool   `json:"result,omitempty" xml:"result,omitempty"`
	TargetUrl   *string `json:"targetUrl,omitempty" xml:"targetUrl,omitempty"`
}

func (s UpdateCustomRobotOutgoingResponseBody) String() string {
	return tea.Prettify(s)
}

func (s UpdateCustomRobotOutgoingResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateCustomRobotOutgoingResponseBody) SetOriginalUrl(v string) *UpdateCustomRobotOutgoingResponseBody {
	s.OriginalUrl = &v
	return s
}

func (s *UpdateCustomRobotOutgoingResponseBody) SetResult(v bool) *UpdateCustomRobotOutgoingResponseBody {
	s.Result = &v
	return s
}

func (s *UpdateCustomRobotOutgoingResponseBody) SetTargetUrl(v string) *UpdateCustomRobotOutgoingResponseBody {
	s.TargetUrl = &v
	return s
}

type UpdateCustomRobotOutgoingResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateCustomRobotOutgoingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateCustomRobotOutgoingResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateCustomRobotOutgoingResponse) GoString() string {
	return s.String()
}

func (s *UpdateCustomRobotOutgoingResponse) SetHeaders(v map[string]*string) *UpdateCustomRobotOutgoingResponse {
	s.Headers = v
	return s
}

func (s *UpdateCustomRobotOutgoingResponse) SetStatusCode(v int32) *UpdateCustomRobotOutgoingResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateCustomRobotOutgoingResponse) SetBody(v *UpdateCustomRobotOutgoingResponseBody) *UpdateCustomRobotOutgoingResponse {
	s.Body = v
	return s
}

type UpdateInstalledRobotHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s UpdateInstalledRobotHeaders) String() string {
	return tea.Prettify(s)
}

func (s UpdateInstalledRobotHeaders) GoString() string {
	return s.String()
}

func (s *UpdateInstalledRobotHeaders) SetCommonHeaders(v map[string]*string) *UpdateInstalledRobotHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UpdateInstalledRobotHeaders) SetXAcsDingtalkAccessToken(v string) *UpdateInstalledRobotHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type UpdateInstalledRobotRequest struct {
	// example:
	//
	// 钉钉的助手机器人
	Brief *string `json:"brief,omitempty" xml:"brief,omitempty"`
	// example:
	//
	// 钉钉的助手机器人的详细描述
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// example:
	//
	// @IAfnkdsanfnkljn
	Icon *string `json:"icon,omitempty" xml:"icon,omitempty"`
	// example:
	//
	// 钉钉助手
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// dingXXXXXXXXXX
	RobotCode *string `json:"robotCode,omitempty" xml:"robotCode,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 1
	UpdateType *int32 `json:"updateType,omitempty" xml:"updateType,omitempty"`
}

func (s UpdateInstalledRobotRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateInstalledRobotRequest) GoString() string {
	return s.String()
}

func (s *UpdateInstalledRobotRequest) SetBrief(v string) *UpdateInstalledRobotRequest {
	s.Brief = &v
	return s
}

func (s *UpdateInstalledRobotRequest) SetDescription(v string) *UpdateInstalledRobotRequest {
	s.Description = &v
	return s
}

func (s *UpdateInstalledRobotRequest) SetIcon(v string) *UpdateInstalledRobotRequest {
	s.Icon = &v
	return s
}

func (s *UpdateInstalledRobotRequest) SetName(v string) *UpdateInstalledRobotRequest {
	s.Name = &v
	return s
}

func (s *UpdateInstalledRobotRequest) SetRobotCode(v string) *UpdateInstalledRobotRequest {
	s.RobotCode = &v
	return s
}

func (s *UpdateInstalledRobotRequest) SetUpdateType(v int32) *UpdateInstalledRobotRequest {
	s.UpdateType = &v
	return s
}

type UpdateInstalledRobotResponseBody struct {
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UpdateInstalledRobotResponseBody) String() string {
	return tea.Prettify(s)
}

func (s UpdateInstalledRobotResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateInstalledRobotResponseBody) SetSuccess(v bool) *UpdateInstalledRobotResponseBody {
	s.Success = &v
	return s
}

type UpdateInstalledRobotResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateInstalledRobotResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateInstalledRobotResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateInstalledRobotResponse) GoString() string {
	return s.String()
}

func (s *UpdateInstalledRobotResponse) SetHeaders(v map[string]*string) *UpdateInstalledRobotResponse {
	s.Headers = v
	return s
}

func (s *UpdateInstalledRobotResponse) SetStatusCode(v int32) *UpdateInstalledRobotResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateInstalledRobotResponse) SetBody(v *UpdateInstalledRobotResponseBody) *UpdateInstalledRobotResponse {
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
// 群内安装企业机器人
//
// @param request - AddOrgRobotInstanceToGroupRequest
//
// @param headers - AddOrgRobotInstanceToGroupHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddOrgRobotInstanceToGroupResponse
func (client *Client) AddOrgRobotInstanceToGroupWithOptions(request *AddOrgRobotInstanceToGroupRequest, headers *AddOrgRobotInstanceToGroupHeaders, runtime *util.RuntimeOptions) (_result *AddOrgRobotInstanceToGroupResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("AddOrgRobotInstanceToGroup"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/groups/orgRobots/add"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &AddOrgRobotInstanceToGroupResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 群内安装企业机器人
//
// @param request - AddOrgRobotInstanceToGroupRequest
//
// @return AddOrgRobotInstanceToGroupResponse
func (client *Client) AddOrgRobotInstanceToGroup(request *AddOrgRobotInstanceToGroupRequest) (_result *AddOrgRobotInstanceToGroupResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &AddOrgRobotInstanceToGroupHeaders{}
	_result = &AddOrgRobotInstanceToGroupResponse{}
	_body, _err := client.AddOrgRobotInstanceToGroupWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 批量查询人与机器人会话机器人消息是否已读
//
// @param request - BatchOTOQueryRequest
//
// @param headers - BatchOTOQueryHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchOTOQueryResponse
func (client *Client) BatchOTOQueryWithOptions(request *BatchOTOQueryRequest, headers *BatchOTOQueryHeaders, runtime *util.RuntimeOptions) (_result *BatchOTOQueryResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ProcessQueryKey)) {
		query["processQueryKey"] = request.ProcessQueryKey
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		query["robotCode"] = request.RobotCode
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
		Query:   openapiutil.Query(query),
	}
	params := &openapi.Params{
		Action:      tea.String("BatchOTOQuery"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/oToMessages/readStatus"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &BatchOTOQueryResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 批量查询人与机器人会话机器人消息是否已读
//
// @param request - BatchOTOQueryRequest
//
// @return BatchOTOQueryResponse
func (client *Client) BatchOTOQuery(request *BatchOTOQueryRequest) (_result *BatchOTOQueryResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &BatchOTOQueryHeaders{}
	_result = &BatchOTOQueryResponse{}
	_body, _err := client.BatchOTOQueryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 批量撤回群聊机器人消息
//
// @param request - BatchRecallGroupRequest
//
// @param headers - BatchRecallGroupHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchRecallGroupResponse
func (client *Client) BatchRecallGroupWithOptions(request *BatchRecallGroupRequest, headers *BatchRecallGroupHeaders, runtime *util.RuntimeOptions) (_result *BatchRecallGroupResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ChatbotId)) {
		body["chatbotId"] = request.ChatbotId
	}

	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
	}

	if !tea.BoolValue(util.IsUnset(request.ProcessQueryKeys)) {
		body["processQueryKeys"] = request.ProcessQueryKeys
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("BatchRecallGroup"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/groupMessages/batchRecall"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &BatchRecallGroupResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 批量撤回群聊机器人消息
//
// @param request - BatchRecallGroupRequest
//
// @return BatchRecallGroupResponse
func (client *Client) BatchRecallGroup(request *BatchRecallGroupRequest) (_result *BatchRecallGroupResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &BatchRecallGroupHeaders{}
	_result = &BatchRecallGroupResponse{}
	_body, _err := client.BatchRecallGroupWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 批量撤回人与机器人会话中机器人消息
//
// @param request - BatchRecallOTORequest
//
// @param headers - BatchRecallOTOHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchRecallOTOResponse
func (client *Client) BatchRecallOTOWithOptions(request *BatchRecallOTORequest, headers *BatchRecallOTOHeaders, runtime *util.RuntimeOptions) (_result *BatchRecallOTOResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ProcessQueryKeys)) {
		body["processQueryKeys"] = request.ProcessQueryKeys
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("BatchRecallOTO"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/otoMessages/batchRecall"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &BatchRecallOTOResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 批量撤回人与机器人会话中机器人消息
//
// @param request - BatchRecallOTORequest
//
// @return BatchRecallOTOResponse
func (client *Client) BatchRecallOTO(request *BatchRecallOTORequest) (_result *BatchRecallOTOResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &BatchRecallOTOHeaders{}
	_result = &BatchRecallOTOResponse{}
	_body, _err := client.BatchRecallOTOWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 批量撤回人与人会话中机器人消息
//
// @param request - BatchRecallPrivateChatRequest
//
// @param headers - BatchRecallPrivateChatHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchRecallPrivateChatResponse
func (client *Client) BatchRecallPrivateChatWithOptions(request *BatchRecallPrivateChatRequest, headers *BatchRecallPrivateChatHeaders, runtime *util.RuntimeOptions) (_result *BatchRecallPrivateChatResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
	}

	if !tea.BoolValue(util.IsUnset(request.ProcessQueryKeys)) {
		body["processQueryKeys"] = request.ProcessQueryKeys
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("BatchRecallPrivateChat"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/privateChatMessages/batchRecall"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &BatchRecallPrivateChatResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 批量撤回人与人会话中机器人消息
//
// @param request - BatchRecallPrivateChatRequest
//
// @return BatchRecallPrivateChatResponse
func (client *Client) BatchRecallPrivateChat(request *BatchRecallPrivateChatRequest) (_result *BatchRecallPrivateChatResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &BatchRecallPrivateChatHeaders{}
	_result = &BatchRecallPrivateChatResponse{}
	_body, _err := client.BatchRecallPrivateChatWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 批量发送人与机器人会话中机器人消息
//
// @param request - BatchSendOTORequest
//
// @param headers - BatchSendOTOHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchSendOTOResponse
func (client *Client) BatchSendOTOWithOptions(request *BatchSendOTORequest, headers *BatchSendOTOHeaders, runtime *util.RuntimeOptions) (_result *BatchSendOTOResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.MsgKey)) {
		body["msgKey"] = request.MsgKey
	}

	if !tea.BoolValue(util.IsUnset(request.MsgParam)) {
		body["msgParam"] = request.MsgParam
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
	}

	if !tea.BoolValue(util.IsUnset(request.UserIds)) {
		body["userIds"] = request.UserIds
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("BatchSendOTO"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/oToMessages/batchSend"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &BatchSendOTOResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 批量发送人与机器人会话中机器人消息
//
// @param request - BatchSendOTORequest
//
// @return BatchSendOTOResponse
func (client *Client) BatchSendOTO(request *BatchSendOTORequest) (_result *BatchSendOTOResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &BatchSendOTOHeaders{}
	_result = &BatchSendOTOResponse{}
	_body, _err := client.BatchSendOTOWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 清空单聊机器人快捷入口
//
// @param request - ClearRobotPluginRequest
//
// @param headers - ClearRobotPluginHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ClearRobotPluginResponse
func (client *Client) ClearRobotPluginWithOptions(request *ClearRobotPluginRequest, headers *ClearRobotPluginHeaders, runtime *util.RuntimeOptions) (_result *ClearRobotPluginResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("ClearRobotPlugin"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/plugins/clear"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ClearRobotPluginResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 清空单聊机器人快捷入口
//
// @param request - ClearRobotPluginRequest
//
// @return ClearRobotPluginResponse
func (client *Client) ClearRobotPlugin(request *ClearRobotPluginRequest) (_result *ClearRobotPluginResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ClearRobotPluginHeaders{}
	_result = &ClearRobotPluginResponse{}
	_body, _err := client.ClearRobotPluginWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 删除自定义机器人
//
// @param request - DeleteCustomRobotRequest
//
// @param headers - DeleteCustomRobotHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCustomRobotResponse
func (client *Client) DeleteCustomRobotWithOptions(request *DeleteCustomRobotRequest, headers *DeleteCustomRobotHeaders, runtime *util.RuntimeOptions) (_result *DeleteCustomRobotResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ActionType)) {
		body["actionType"] = request.ActionType
	}

	if !tea.BoolValue(util.IsUnset(request.SendNotification)) {
		body["sendNotification"] = request.SendNotification
	}

	if !tea.BoolValue(util.IsUnset(request.Token)) {
		body["token"] = request.Token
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("DeleteCustomRobot"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/custom/delete"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &DeleteCustomRobotResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 删除自定义机器人
//
// @param request - DeleteCustomRobotRequest
//
// @return DeleteCustomRobotResponse
func (client *Client) DeleteCustomRobot(request *DeleteCustomRobotRequest) (_result *DeleteCustomRobotResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &DeleteCustomRobotHeaders{}
	_result = &DeleteCustomRobotResponse{}
	_body, _err := client.DeleteCustomRobotWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 启用自定义机器人
//
// @param request - EnableCustomRobotRequest
//
// @param headers - EnableCustomRobotHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableCustomRobotResponse
func (client *Client) EnableCustomRobotWithOptions(request *EnableCustomRobotRequest, headers *EnableCustomRobotHeaders, runtime *util.RuntimeOptions) (_result *EnableCustomRobotResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ActionType)) {
		body["actionType"] = request.ActionType
	}

	if !tea.BoolValue(util.IsUnset(request.SendNotification)) {
		body["sendNotification"] = request.SendNotification
	}

	if !tea.BoolValue(util.IsUnset(request.Token)) {
		body["token"] = request.Token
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("EnableCustomRobot"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/custom/enable"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &EnableCustomRobotResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 启用自定义机器人
//
// @param request - EnableCustomRobotRequest
//
// @return EnableCustomRobotResponse
func (client *Client) EnableCustomRobot(request *EnableCustomRobotRequest) (_result *EnableCustomRobotResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &EnableCustomRobotHeaders{}
	_result = &EnableCustomRobotResponse{}
	_body, _err := client.EnableCustomRobotWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 执行机器人的AI技能
//
// @param request - ExecuteRobotAiSkillRequest
//
// @param headers - ExecuteRobotAiSkillHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteRobotAiSkillResponse
func (client *Client) ExecuteRobotAiSkillWithOptions(request *ExecuteRobotAiSkillRequest, headers *ExecuteRobotAiSkillHeaders, runtime *util.RuntimeOptions) (_result *ExecuteRobotAiSkillResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Context)) {
		body["context"] = request.Context
	}

	if !tea.BoolValue(util.IsUnset(request.Input)) {
		body["input"] = request.Input
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
	}

	if !tea.BoolValue(util.IsUnset(request.SkillId)) {
		body["skillId"] = request.SkillId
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("ExecuteRobotAiSkill"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/aiSkill/execute"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ExecuteRobotAiSkillResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 执行机器人的AI技能
//
// @param request - ExecuteRobotAiSkillRequest
//
// @return ExecuteRobotAiSkillResponse
func (client *Client) ExecuteRobotAiSkill(request *ExecuteRobotAiSkillRequest) (_result *ExecuteRobotAiSkillResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ExecuteRobotAiSkillHeaders{}
	_result = &ExecuteRobotAiSkillResponse{}
	_body, _err := client.ExecuteRobotAiSkillWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询群内的机器人列表
//
// @param request - GetBotListInGroupRequest
//
// @param headers - GetBotListInGroupHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBotListInGroupResponse
func (client *Client) GetBotListInGroupWithOptions(request *GetBotListInGroupRequest, headers *GetBotListInGroupHeaders, runtime *util.RuntimeOptions) (_result *GetBotListInGroupResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("GetBotListInGroup"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/groups/robots/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetBotListInGroupResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询群内的机器人列表
//
// @param request - GetBotListInGroupRequest
//
// @return GetBotListInGroupResponse
func (client *Client) GetBotListInGroup(request *GetBotListInGroupRequest) (_result *GetBotListInGroupResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetBotListInGroupHeaders{}
	_result = &GetBotListInGroupResponse{}
	_body, _err := client.GetBotListInGroupWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取群中机器人webhook信息
//
// @param request - GroupBotWebhookQueryRequest
//
// @param headers - GroupBotWebhookQueryHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GroupBotWebhookQueryResponse
func (client *Client) GroupBotWebhookQueryWithOptions(request *GroupBotWebhookQueryRequest, headers *GroupBotWebhookQueryHeaders, runtime *util.RuntimeOptions) (_result *GroupBotWebhookQueryResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("GroupBotWebhookQuery"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/groups/webhooks/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GroupBotWebhookQueryResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取群中机器人webhook信息
//
// @param request - GroupBotWebhookQueryRequest
//
// @return GroupBotWebhookQueryResponse
func (client *Client) GroupBotWebhookQuery(request *GroupBotWebhookQueryRequest) (_result *GroupBotWebhookQueryResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GroupBotWebhookQueryHeaders{}
	_result = &GroupBotWebhookQueryResponse{}
	_body, _err := client.GroupBotWebhookQueryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 管理机器人启用，停用状态
//
// @param request - ManageSingleChatRobotStatusRequest
//
// @param headers - ManageSingleChatRobotStatusHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ManageSingleChatRobotStatusResponse
func (client *Client) ManageSingleChatRobotStatusWithOptions(request *ManageSingleChatRobotStatusRequest, headers *ManageSingleChatRobotStatusHeaders, runtime *util.RuntimeOptions) (_result *ManageSingleChatRobotStatusResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
	}

	if !tea.BoolValue(util.IsUnset(request.Status)) {
		body["status"] = request.Status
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("ManageSingleChatRobotStatus"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/statuses/manage"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ManageSingleChatRobotStatusResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 管理机器人启用，停用状态
//
// @param request - ManageSingleChatRobotStatusRequest
//
// @return ManageSingleChatRobotStatusResponse
func (client *Client) ManageSingleChatRobotStatus(request *ManageSingleChatRobotStatusRequest) (_result *ManageSingleChatRobotStatusResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ManageSingleChatRobotStatusHeaders{}
	_result = &ManageSingleChatRobotStatusResponse{}
	_body, _err := client.ManageSingleChatRobotStatusWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询企业机器人群聊消息用户已读状态
//
// @param request - OrgGroupQueryRequest
//
// @param headers - OrgGroupQueryHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OrgGroupQueryResponse
func (client *Client) OrgGroupQueryWithOptions(request *OrgGroupQueryRequest, headers *OrgGroupQueryHeaders, runtime *util.RuntimeOptions) (_result *OrgGroupQueryResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.MaxResults)) {
		body["maxResults"] = request.MaxResults
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		body["nextToken"] = request.NextToken
	}

	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
	}

	if !tea.BoolValue(util.IsUnset(request.ProcessQueryKey)) {
		body["processQueryKey"] = request.ProcessQueryKey
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
	}

	if !tea.BoolValue(util.IsUnset(request.Token)) {
		body["token"] = request.Token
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("OrgGroupQuery"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/groupMessages/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &OrgGroupQueryResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询企业机器人群聊消息用户已读状态
//
// @param request - OrgGroupQueryRequest
//
// @return OrgGroupQueryResponse
func (client *Client) OrgGroupQuery(request *OrgGroupQueryRequest) (_result *OrgGroupQueryResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &OrgGroupQueryHeaders{}
	_result = &OrgGroupQueryResponse{}
	_body, _err := client.OrgGroupQueryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 企业机器人撤回内部群消息
//
// @param request - OrgGroupRecallRequest
//
// @param headers - OrgGroupRecallHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OrgGroupRecallResponse
func (client *Client) OrgGroupRecallWithOptions(request *OrgGroupRecallRequest, headers *OrgGroupRecallHeaders, runtime *util.RuntimeOptions) (_result *OrgGroupRecallResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
	}

	if !tea.BoolValue(util.IsUnset(request.ProcessQueryKeys)) {
		body["processQueryKeys"] = request.ProcessQueryKeys
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("OrgGroupRecall"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/groupMessages/recall"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &OrgGroupRecallResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 企业机器人撤回内部群消息
//
// @param request - OrgGroupRecallRequest
//
// @return OrgGroupRecallResponse
func (client *Client) OrgGroupRecall(request *OrgGroupRecallRequest) (_result *OrgGroupRecallResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &OrgGroupRecallHeaders{}
	_result = &OrgGroupRecallResponse{}
	_body, _err := client.OrgGroupRecallWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 机器人发送群聊消息
//
// @param request - OrgGroupSendRequest
//
// @param headers - OrgGroupSendHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OrgGroupSendResponse
func (client *Client) OrgGroupSendWithOptions(request *OrgGroupSendRequest, headers *OrgGroupSendHeaders, runtime *util.RuntimeOptions) (_result *OrgGroupSendResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CoolAppCode)) {
		body["coolAppCode"] = request.CoolAppCode
	}

	if !tea.BoolValue(util.IsUnset(request.MsgKey)) {
		body["msgKey"] = request.MsgKey
	}

	if !tea.BoolValue(util.IsUnset(request.MsgParam)) {
		body["msgParam"] = request.MsgParam
	}

	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
	}

	if !tea.BoolValue(util.IsUnset(request.Token)) {
		body["token"] = request.Token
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("OrgGroupSend"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/groupMessages/send"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &OrgGroupSendResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 机器人发送群聊消息
//
// @param request - OrgGroupSendRequest
//
// @return OrgGroupSendResponse
func (client *Client) OrgGroupSend(request *OrgGroupSendRequest) (_result *OrgGroupSendResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &OrgGroupSendHeaders{}
	_result = &OrgGroupSendResponse{}
	_body, _err := client.OrgGroupSendWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询人与人会话中机器人已读消息
//
// @param request - PrivateChatQueryRequest
//
// @param headers - PrivateChatQueryHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PrivateChatQueryResponse
func (client *Client) PrivateChatQueryWithOptions(request *PrivateChatQueryRequest, headers *PrivateChatQueryHeaders, runtime *util.RuntimeOptions) (_result *PrivateChatQueryResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.MaxResults)) {
		body["maxResults"] = request.MaxResults
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		body["nextToken"] = request.NextToken
	}

	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
	}

	if !tea.BoolValue(util.IsUnset(request.ProcessQueryKey)) {
		body["processQueryKey"] = request.ProcessQueryKey
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("PrivateChatQuery"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/privateChatMessages/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &PrivateChatQueryResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询人与人会话中机器人已读消息
//
// @param request - PrivateChatQueryRequest
//
// @return PrivateChatQueryResponse
func (client *Client) PrivateChatQuery(request *PrivateChatQueryRequest) (_result *PrivateChatQueryResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &PrivateChatQueryHeaders{}
	_result = &PrivateChatQueryResponse{}
	_body, _err := client.PrivateChatQueryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 人与人会话中机器人发送普通消息
//
// @param request - PrivateChatSendRequest
//
// @param headers - PrivateChatSendHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PrivateChatSendResponse
func (client *Client) PrivateChatSendWithOptions(request *PrivateChatSendRequest, headers *PrivateChatSendHeaders, runtime *util.RuntimeOptions) (_result *PrivateChatSendResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CoolAppCode)) {
		body["coolAppCode"] = request.CoolAppCode
	}

	if !tea.BoolValue(util.IsUnset(request.MsgKey)) {
		body["msgKey"] = request.MsgKey
	}

	if !tea.BoolValue(util.IsUnset(request.MsgParam)) {
		body["msgParam"] = request.MsgParam
	}

	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("PrivateChatSend"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/privateChatMessages/send"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &PrivateChatSendResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 人与人会话中机器人发送普通消息
//
// @param request - PrivateChatSendRequest
//
// @return PrivateChatSendResponse
func (client *Client) PrivateChatSend(request *PrivateChatSendRequest) (_result *PrivateChatSendResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &PrivateChatSendHeaders{}
	_result = &PrivateChatSendResponse{}
	_body, _err := client.PrivateChatSendWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取机器人所在群信息
//
// @param request - QueryBotInstanceInGroupInfoRequest
//
// @param headers - QueryBotInstanceInGroupInfoHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryBotInstanceInGroupInfoResponse
func (client *Client) QueryBotInstanceInGroupInfoWithOptions(request *QueryBotInstanceInGroupInfoRequest, headers *QueryBotInstanceInGroupInfoHeaders, runtime *util.RuntimeOptions) (_result *QueryBotInstanceInGroupInfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.PageNumber)) {
		body["pageNumber"] = request.PageNumber
	}

	if !tea.BoolValue(util.IsUnset(request.PageSize)) {
		body["pageSize"] = request.PageSize
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("QueryBotInstanceInGroupInfo"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/groups/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryBotInstanceInGroupInfoResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取机器人所在群信息
//
// @param request - QueryBotInstanceInGroupInfoRequest
//
// @return QueryBotInstanceInGroupInfoResponse
func (client *Client) QueryBotInstanceInGroupInfo(request *QueryBotInstanceInGroupInfoRequest) (_result *QueryBotInstanceInGroupInfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryBotInstanceInGroupInfoHeaders{}
	_result = &QueryBotInstanceInGroupInfoResponse{}
	_body, _err := client.QueryBotInstanceInGroupInfoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询机器人DING已读未读状态
//
// @param request - QueryRobotDingReadStatusRequest
//
// @param headers - QueryRobotDingReadStatusHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRobotDingReadStatusResponse
func (client *Client) QueryRobotDingReadStatusWithOptions(request *QueryRobotDingReadStatusRequest, headers *QueryRobotDingReadStatusHeaders, runtime *util.RuntimeOptions) (_result *QueryRobotDingReadStatusResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.OpenDingId)) {
		body["openDingId"] = request.OpenDingId
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("QueryRobotDingReadStatus"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/ding/readStatuses/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryRobotDingReadStatusResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询机器人DING已读未读状态
//
// @param request - QueryRobotDingReadStatusRequest
//
// @return QueryRobotDingReadStatusResponse
func (client *Client) QueryRobotDingReadStatus(request *QueryRobotDingReadStatusRequest) (_result *QueryRobotDingReadStatusResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryRobotDingReadStatusHeaders{}
	_result = &QueryRobotDingReadStatusResponse{}
	_body, _err := client.QueryRobotDingReadStatusWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取机器人所在群信息
//
// @param request - QueryRobotInstanceInGroupInfoRequest
//
// @param headers - QueryRobotInstanceInGroupInfoHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRobotInstanceInGroupInfoResponse
func (client *Client) QueryRobotInstanceInGroupInfoWithOptions(request *QueryRobotInstanceInGroupInfoRequest, headers *QueryRobotInstanceInGroupInfoHeaders, runtime *util.RuntimeOptions) (_result *QueryRobotInstanceInGroupInfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.MaxResult)) {
		body["maxResult"] = request.MaxResult
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		body["nextToken"] = request.NextToken
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("QueryRobotInstanceInGroupInfo"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/installed/groups/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryRobotInstanceInGroupInfoResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取机器人所在群信息
//
// @param request - QueryRobotInstanceInGroupInfoRequest
//
// @return QueryRobotInstanceInGroupInfoResponse
func (client *Client) QueryRobotInstanceInGroupInfo(request *QueryRobotInstanceInGroupInfoRequest) (_result *QueryRobotInstanceInGroupInfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryRobotInstanceInGroupInfoHeaders{}
	_result = &QueryRobotInstanceInGroupInfoResponse{}
	_body, _err := client.QueryRobotInstanceInGroupInfoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询单聊机器人快捷入口
//
// @param request - QueryRobotPluginRequest
//
// @param headers - QueryRobotPluginHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRobotPluginResponse
func (client *Client) QueryRobotPluginWithOptions(request *QueryRobotPluginRequest, headers *QueryRobotPluginHeaders, runtime *util.RuntimeOptions) (_result *QueryRobotPluginResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("QueryRobotPlugin"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/plugins/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryRobotPluginResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询单聊机器人快捷入口
//
// @param request - QueryRobotPluginRequest
//
// @return QueryRobotPluginResponse
func (client *Client) QueryRobotPlugin(request *QueryRobotPluginRequest) (_result *QueryRobotPluginResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryRobotPluginHeaders{}
	_result = &QueryRobotPluginResponse{}
	_body, _err := client.QueryRobotPluginWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取机器人消息中文件下载链接
//
// @param request - RobotMessageFileDownloadRequest
//
// @param headers - RobotMessageFileDownloadHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RobotMessageFileDownloadResponse
func (client *Client) RobotMessageFileDownloadWithOptions(request *RobotMessageFileDownloadRequest, headers *RobotMessageFileDownloadHeaders, runtime *util.RuntimeOptions) (_result *RobotMessageFileDownloadResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.DownloadCode)) {
		body["downloadCode"] = request.DownloadCode
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("RobotMessageFileDownload"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/messageFiles/download"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &RobotMessageFileDownloadResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取机器人消息中文件下载链接
//
// @param request - RobotMessageFileDownloadRequest
//
// @return RobotMessageFileDownloadResponse
func (client *Client) RobotMessageFileDownload(request *RobotMessageFileDownloadRequest) (_result *RobotMessageFileDownloadResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &RobotMessageFileDownloadHeaders{}
	_result = &RobotMessageFileDownloadResponse{}
	_body, _err := client.RobotMessageFileDownloadWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 撤回已经发送的DING消息
//
// @param request - RobotRecallDingRequest
//
// @param headers - RobotRecallDingHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RobotRecallDingResponse
func (client *Client) RobotRecallDingWithOptions(request *RobotRecallDingRequest, headers *RobotRecallDingHeaders, runtime *util.RuntimeOptions) (_result *RobotRecallDingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.OpenDingId)) {
		body["openDingId"] = request.OpenDingId
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("RobotRecallDing"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/ding/recall"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &RobotRecallDingResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 撤回已经发送的DING消息
//
// @param request - RobotRecallDingRequest
//
// @return RobotRecallDingResponse
func (client *Client) RobotRecallDing(request *RobotRecallDingRequest) (_result *RobotRecallDingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &RobotRecallDingHeaders{}
	_result = &RobotRecallDingResponse{}
	_body, _err := client.RobotRecallDingWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 机器人撤回贴表情
//
// @param request - RobotRecallEmotionRequest
//
// @param headers - RobotRecallEmotionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RobotRecallEmotionResponse
func (client *Client) RobotRecallEmotionWithOptions(request *RobotRecallEmotionRequest, headers *RobotRecallEmotionHeaders, runtime *util.RuntimeOptions) (_result *RobotRecallEmotionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.EmotionName)) {
		body["emotionName"] = request.EmotionName
	}

	if !tea.BoolValue(util.IsUnset(request.EmotionType)) {
		body["emotionType"] = request.EmotionType
	}

	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
	}

	if !tea.BoolValue(util.IsUnset(request.OpenMsgId)) {
		body["openMsgId"] = request.OpenMsgId
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
	}

	if !tea.BoolValue(util.IsUnset(request.TextEmotion)) {
		body["textEmotion"] = request.TextEmotion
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("RobotRecallEmotion"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/emotion/recall"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &RobotRecallEmotionResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 机器人撤回贴表情
//
// @param request - RobotRecallEmotionRequest
//
// @return RobotRecallEmotionResponse
func (client *Client) RobotRecallEmotion(request *RobotRecallEmotionRequest) (_result *RobotRecallEmotionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &RobotRecallEmotionHeaders{}
	_result = &RobotRecallEmotionResponse{}
	_body, _err := client.RobotRecallEmotionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 机器人贴表情
//
// @param request - RobotReplyEmotionRequest
//
// @param headers - RobotReplyEmotionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RobotReplyEmotionResponse
func (client *Client) RobotReplyEmotionWithOptions(request *RobotReplyEmotionRequest, headers *RobotReplyEmotionHeaders, runtime *util.RuntimeOptions) (_result *RobotReplyEmotionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.EmotionName)) {
		body["emotionName"] = request.EmotionName
	}

	if !tea.BoolValue(util.IsUnset(request.EmotionType)) {
		body["emotionType"] = request.EmotionType
	}

	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
	}

	if !tea.BoolValue(util.IsUnset(request.OpenMsgId)) {
		body["openMsgId"] = request.OpenMsgId
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
	}

	if !tea.BoolValue(util.IsUnset(request.TextEmotion)) {
		body["textEmotion"] = request.TextEmotion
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("RobotReplyEmotion"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/emotion/reply"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &RobotReplyEmotionResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 机器人贴表情
//
// @param request - RobotReplyEmotionRequest
//
// @return RobotReplyEmotionResponse
func (client *Client) RobotReplyEmotion(request *RobotReplyEmotionRequest) (_result *RobotReplyEmotionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &RobotReplyEmotionHeaders{}
	_result = &RobotReplyEmotionResponse{}
	_body, _err := client.RobotReplyEmotionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 发送DING消息
//
// @param request - RobotSendDingRequest
//
// @param headers - RobotSendDingHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RobotSendDingResponse
func (client *Client) RobotSendDingWithOptions(request *RobotSendDingRequest, headers *RobotSendDingHeaders, runtime *util.RuntimeOptions) (_result *RobotSendDingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CallVoice)) {
		body["callVoice"] = request.CallVoice
	}

	if !tea.BoolValue(util.IsUnset(request.Content)) {
		body["content"] = request.Content
	}

	if !tea.BoolValue(util.IsUnset(request.ReceiverUserIdList)) {
		body["receiverUserIdList"] = request.ReceiverUserIdList
	}

	if !tea.BoolValue(util.IsUnset(request.RemindType)) {
		body["remindType"] = request.RemindType
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("RobotSendDing"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/ding/send"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &RobotSendDingResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 发送DING消息
//
// @param request - RobotSendDingRequest
//
// @return RobotSendDingResponse
func (client *Client) RobotSendDing(request *RobotSendDingRequest) (_result *RobotSendDingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &RobotSendDingHeaders{}
	_result = &RobotSendDingResponse{}
	_body, _err := client.RobotSendDingWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 机器人发送DING消息
//
// @param request - SendRobotDingMessageRequest
//
// @param headers - SendRobotDingMessageHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendRobotDingMessageResponse
func (client *Client) SendRobotDingMessageWithOptions(request *SendRobotDingMessageRequest, headers *SendRobotDingMessageHeaders, runtime *util.RuntimeOptions) (_result *SendRobotDingMessageResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ContentParams)) {
		body["contentParams"] = request.ContentParams
	}

	if !tea.BoolValue(util.IsUnset(request.DingTemplateId)) {
		body["dingTemplateId"] = request.DingTemplateId
	}

	if !tea.BoolValue(util.IsUnset(request.OpenConversationId)) {
		body["openConversationId"] = request.OpenConversationId
	}

	if !tea.BoolValue(util.IsUnset(request.ReceiverUserIdList)) {
		body["receiverUserIdList"] = request.ReceiverUserIdList
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("SendRobotDingMessage"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/dingMessages/send"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("json"),
		BodyType:    tea.String("json"),
	}
	_result = &SendRobotDingMessageResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 机器人发送DING消息
//
// @param request - SendRobotDingMessageRequest
//
// @return SendRobotDingMessageResponse
func (client *Client) SendRobotDingMessage(request *SendRobotDingMessageRequest) (_result *SendRobotDingMessageResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &SendRobotDingMessageHeaders{}
	_result = &SendRobotDingMessageResponse{}
	_body, _err := client.SendRobotDingMessageWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 设置单聊机器人快捷入口
//
// @param request - SetRobotPluginRequest
//
// @param headers - SetRobotPluginHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetRobotPluginResponse
func (client *Client) SetRobotPluginWithOptions(request *SetRobotPluginRequest, headers *SetRobotPluginHeaders, runtime *util.RuntimeOptions) (_result *SetRobotPluginResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.PluginInfoList)) {
		body["pluginInfoList"] = request.PluginInfoList
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("SetRobotPlugin"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/plugins/set"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &SetRobotPluginResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 设置单聊机器人快捷入口
//
// @param request - SetRobotPluginRequest
//
// @return SetRobotPluginResponse
func (client *Client) SetRobotPlugin(request *SetRobotPluginRequest) (_result *SetRobotPluginResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &SetRobotPluginHeaders{}
	_result = &SetRobotPluginResponse{}
	_body, _err := client.SetRobotPluginWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 更新自定义机器人回调地址
//
// @param request - UpdateCustomRobotOutgoingRequest
//
// @param headers - UpdateCustomRobotOutgoingHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCustomRobotOutgoingResponse
func (client *Client) UpdateCustomRobotOutgoingWithOptions(request *UpdateCustomRobotOutgoingRequest, headers *UpdateCustomRobotOutgoingHeaders, runtime *util.RuntimeOptions) (_result *UpdateCustomRobotOutgoingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.OutgoingUrl)) {
		body["outgoingUrl"] = request.OutgoingUrl
	}

	if !tea.BoolValue(util.IsUnset(request.Token)) {
		body["token"] = request.Token
	}

	if !tea.BoolValue(util.IsUnset(request.UserCustomToken)) {
		body["userCustomToken"] = request.UserCustomToken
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("UpdateCustomRobotOutgoing"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/custom/outgoing/update"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &UpdateCustomRobotOutgoingResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 更新自定义机器人回调地址
//
// @param request - UpdateCustomRobotOutgoingRequest
//
// @return UpdateCustomRobotOutgoingResponse
func (client *Client) UpdateCustomRobotOutgoing(request *UpdateCustomRobotOutgoingRequest) (_result *UpdateCustomRobotOutgoingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &UpdateCustomRobotOutgoingHeaders{}
	_result = &UpdateCustomRobotOutgoingResponse{}
	_body, _err := client.UpdateCustomRobotOutgoingWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 更新安装到组织的机器人信息
//
// @param request - UpdateInstalledRobotRequest
//
// @param headers - UpdateInstalledRobotHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateInstalledRobotResponse
func (client *Client) UpdateInstalledRobotWithOptions(request *UpdateInstalledRobotRequest, headers *UpdateInstalledRobotHeaders, runtime *util.RuntimeOptions) (_result *UpdateInstalledRobotResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Brief)) {
		body["brief"] = request.Brief
	}

	if !tea.BoolValue(util.IsUnset(request.Description)) {
		body["description"] = request.Description
	}

	if !tea.BoolValue(util.IsUnset(request.Icon)) {
		body["icon"] = request.Icon
	}

	if !tea.BoolValue(util.IsUnset(request.Name)) {
		body["name"] = request.Name
	}

	if !tea.BoolValue(util.IsUnset(request.RobotCode)) {
		body["robotCode"] = request.RobotCode
	}

	if !tea.BoolValue(util.IsUnset(request.UpdateType)) {
		body["updateType"] = request.UpdateType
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
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapi.Params{
		Action:      tea.String("UpdateInstalledRobot"),
		Version:     tea.String("robot_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/robot/managements/infos"),
		Method:      tea.String("PUT"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &UpdateInstalledRobotResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 更新安装到组织的机器人信息
//
// @param request - UpdateInstalledRobotRequest
//
// @return UpdateInstalledRobotResponse
func (client *Client) UpdateInstalledRobot(request *UpdateInstalledRobotRequest) (_result *UpdateInstalledRobotResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &UpdateInstalledRobotHeaders{}
	_result = &UpdateInstalledRobotResponse{}
	_body, _err := client.UpdateInstalledRobotWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
