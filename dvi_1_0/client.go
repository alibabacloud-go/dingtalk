// This file is auto-generated, don't edit it. Thanks.
package dvi_1_0

import (
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	gatewayclient "github.com/alibabacloud-go/gateway-dingtalk/client"
	openapiutil "github.com/alibabacloud-go/openapi-util/service"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
)

type ResultUserDeviceStatusMapValue struct {
	Sn     *string                               `json:"sn,omitempty" xml:"sn,omitempty"`
	Status *ResultUserDeviceStatusMapValueStatus `json:"status,omitempty" xml:"status,omitempty" type:"Struct"`
}

func (s ResultUserDeviceStatusMapValue) String() string {
	return tea.Prettify(s)
}

func (s ResultUserDeviceStatusMapValue) GoString() string {
	return s.String()
}

func (s *ResultUserDeviceStatusMapValue) SetSn(v string) *ResultUserDeviceStatusMapValue {
	s.Sn = &v
	return s
}

func (s *ResultUserDeviceStatusMapValue) SetStatus(v *ResultUserDeviceStatusMapValueStatus) *ResultUserDeviceStatusMapValue {
	s.Status = v
	return s
}

type ResultUserDeviceStatusMapValueStatus struct {
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ResultUserDeviceStatusMapValueStatus) String() string {
	return tea.Prettify(s)
}

func (s ResultUserDeviceStatusMapValueStatus) GoString() string {
	return s.String()
}

func (s *ResultUserDeviceStatusMapValueStatus) SetValue(v string) *ResultUserDeviceStatusMapValueStatus {
	s.Value = &v
	return s
}

type BatchQueryA1IndustryDeviceBindingHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s BatchQueryA1IndustryDeviceBindingHeaders) String() string {
	return tea.Prettify(s)
}

func (s BatchQueryA1IndustryDeviceBindingHeaders) GoString() string {
	return s.String()
}

func (s *BatchQueryA1IndustryDeviceBindingHeaders) SetCommonHeaders(v map[string]*string) *BatchQueryA1IndustryDeviceBindingHeaders {
	s.CommonHeaders = v
	return s
}

func (s *BatchQueryA1IndustryDeviceBindingHeaders) SetXAcsDingtalkAccessToken(v string) *BatchQueryA1IndustryDeviceBindingHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type BatchQueryA1IndustryDeviceBindingRequest struct {
	// This parameter is required.
	SnList []*string `json:"snList,omitempty" xml:"snList,omitempty" type:"Repeated"`
}

func (s BatchQueryA1IndustryDeviceBindingRequest) String() string {
	return tea.Prettify(s)
}

func (s BatchQueryA1IndustryDeviceBindingRequest) GoString() string {
	return s.String()
}

func (s *BatchQueryA1IndustryDeviceBindingRequest) SetSnList(v []*string) *BatchQueryA1IndustryDeviceBindingRequest {
	s.SnList = v
	return s
}

type BatchQueryA1IndustryDeviceBindingResponseBody struct {
	Result *BatchQueryA1IndustryDeviceBindingResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s BatchQueryA1IndustryDeviceBindingResponseBody) String() string {
	return tea.Prettify(s)
}

func (s BatchQueryA1IndustryDeviceBindingResponseBody) GoString() string {
	return s.String()
}

func (s *BatchQueryA1IndustryDeviceBindingResponseBody) SetResult(v *BatchQueryA1IndustryDeviceBindingResponseBodyResult) *BatchQueryA1IndustryDeviceBindingResponseBody {
	s.Result = v
	return s
}

type BatchQueryA1IndustryDeviceBindingResponseBodyResult struct {
	PartialSuccess *bool                                                         `json:"partialSuccess,omitempty" xml:"partialSuccess,omitempty"`
	Results        []*BatchQueryA1IndustryDeviceBindingResponseBodyResultResults `json:"results,omitempty" xml:"results,omitempty" type:"Repeated"`
}

func (s BatchQueryA1IndustryDeviceBindingResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s BatchQueryA1IndustryDeviceBindingResponseBodyResult) GoString() string {
	return s.String()
}

func (s *BatchQueryA1IndustryDeviceBindingResponseBodyResult) SetPartialSuccess(v bool) *BatchQueryA1IndustryDeviceBindingResponseBodyResult {
	s.PartialSuccess = &v
	return s
}

func (s *BatchQueryA1IndustryDeviceBindingResponseBodyResult) SetResults(v []*BatchQueryA1IndustryDeviceBindingResponseBodyResultResults) *BatchQueryA1IndustryDeviceBindingResponseBodyResult {
	s.Results = v
	return s
}

type BatchQueryA1IndustryDeviceBindingResponseBodyResultResults struct {
	BindTimestamp *int64  `json:"bindTimestamp,omitempty" xml:"bindTimestamp,omitempty"`
	BindingStatus *string `json:"bindingStatus,omitempty" xml:"bindingStatus,omitempty"`
	ErrorCode     *int32  `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMessage  *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	Sn            *string `json:"sn,omitempty" xml:"sn,omitempty"`
	Success       *bool   `json:"success,omitempty" xml:"success,omitempty"`
	UnionId       *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s BatchQueryA1IndustryDeviceBindingResponseBodyResultResults) String() string {
	return tea.Prettify(s)
}

func (s BatchQueryA1IndustryDeviceBindingResponseBodyResultResults) GoString() string {
	return s.String()
}

func (s *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults) SetBindTimestamp(v int64) *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults {
	s.BindTimestamp = &v
	return s
}

func (s *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults) SetBindingStatus(v string) *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults {
	s.BindingStatus = &v
	return s
}

func (s *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults) SetErrorCode(v int32) *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults {
	s.ErrorCode = &v
	return s
}

func (s *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults) SetErrorMessage(v string) *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults {
	s.ErrorMessage = &v
	return s
}

func (s *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults) SetSn(v string) *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults {
	s.Sn = &v
	return s
}

func (s *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults) SetSuccess(v bool) *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults {
	s.Success = &v
	return s
}

func (s *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults) SetUnionId(v string) *BatchQueryA1IndustryDeviceBindingResponseBodyResultResults {
	s.UnionId = &v
	return s
}

type BatchQueryA1IndustryDeviceBindingResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchQueryA1IndustryDeviceBindingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchQueryA1IndustryDeviceBindingResponse) String() string {
	return tea.Prettify(s)
}

func (s BatchQueryA1IndustryDeviceBindingResponse) GoString() string {
	return s.String()
}

func (s *BatchQueryA1IndustryDeviceBindingResponse) SetHeaders(v map[string]*string) *BatchQueryA1IndustryDeviceBindingResponse {
	s.Headers = v
	return s
}

func (s *BatchQueryA1IndustryDeviceBindingResponse) SetStatusCode(v int32) *BatchQueryA1IndustryDeviceBindingResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchQueryA1IndustryDeviceBindingResponse) SetBody(v *BatchQueryA1IndustryDeviceBindingResponseBody) *BatchQueryA1IndustryDeviceBindingResponse {
	s.Body = v
	return s
}

type BatchQueryUserDeviceStatusHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s BatchQueryUserDeviceStatusHeaders) String() string {
	return tea.Prettify(s)
}

func (s BatchQueryUserDeviceStatusHeaders) GoString() string {
	return s.String()
}

func (s *BatchQueryUserDeviceStatusHeaders) SetCommonHeaders(v map[string]*string) *BatchQueryUserDeviceStatusHeaders {
	s.CommonHeaders = v
	return s
}

func (s *BatchQueryUserDeviceStatusHeaders) SetXAcsDingtalkAccessToken(v string) *BatchQueryUserDeviceStatusHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type BatchQueryUserDeviceStatusRequest struct {
	// This parameter is required.
	UserIdList []*string `json:"userIdList,omitempty" xml:"userIdList,omitempty" type:"Repeated"`
}

func (s BatchQueryUserDeviceStatusRequest) String() string {
	return tea.Prettify(s)
}

func (s BatchQueryUserDeviceStatusRequest) GoString() string {
	return s.String()
}

func (s *BatchQueryUserDeviceStatusRequest) SetUserIdList(v []*string) *BatchQueryUserDeviceStatusRequest {
	s.UserIdList = v
	return s
}

type BatchQueryUserDeviceStatusResponseBody struct {
	Result *BatchQueryUserDeviceStatusResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s BatchQueryUserDeviceStatusResponseBody) String() string {
	return tea.Prettify(s)
}

func (s BatchQueryUserDeviceStatusResponseBody) GoString() string {
	return s.String()
}

func (s *BatchQueryUserDeviceStatusResponseBody) SetResult(v *BatchQueryUserDeviceStatusResponseBodyResult) *BatchQueryUserDeviceStatusResponseBody {
	s.Result = v
	return s
}

type BatchQueryUserDeviceStatusResponseBodyResult struct {
	UserDeviceStatusMap map[string][]*ResultUserDeviceStatusMapValue `json:"userDeviceStatusMap,omitempty" xml:"userDeviceStatusMap,omitempty"`
}

func (s BatchQueryUserDeviceStatusResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s BatchQueryUserDeviceStatusResponseBodyResult) GoString() string {
	return s.String()
}

func (s *BatchQueryUserDeviceStatusResponseBodyResult) SetUserDeviceStatusMap(v map[string][]*ResultUserDeviceStatusMapValue) *BatchQueryUserDeviceStatusResponseBodyResult {
	s.UserDeviceStatusMap = v
	return s
}

type BatchQueryUserDeviceStatusResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchQueryUserDeviceStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchQueryUserDeviceStatusResponse) String() string {
	return tea.Prettify(s)
}

func (s BatchQueryUserDeviceStatusResponse) GoString() string {
	return s.String()
}

func (s *BatchQueryUserDeviceStatusResponse) SetHeaders(v map[string]*string) *BatchQueryUserDeviceStatusResponse {
	s.Headers = v
	return s
}

func (s *BatchQueryUserDeviceStatusResponse) SetStatusCode(v int32) *BatchQueryUserDeviceStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchQueryUserDeviceStatusResponse) SetBody(v *BatchQueryUserDeviceStatusResponseBody) *BatchQueryUserDeviceStatusResponse {
	s.Body = v
	return s
}

type BatchUpdateDeviceCutCustomerSwitchHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s BatchUpdateDeviceCutCustomerSwitchHeaders) String() string {
	return tea.Prettify(s)
}

func (s BatchUpdateDeviceCutCustomerSwitchHeaders) GoString() string {
	return s.String()
}

func (s *BatchUpdateDeviceCutCustomerSwitchHeaders) SetCommonHeaders(v map[string]*string) *BatchUpdateDeviceCutCustomerSwitchHeaders {
	s.CommonHeaders = v
	return s
}

func (s *BatchUpdateDeviceCutCustomerSwitchHeaders) SetXAcsDingtalkAccessToken(v string) *BatchUpdateDeviceCutCustomerSwitchHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type BatchUpdateDeviceCutCustomerSwitchRequest struct {
	Enabled *bool     `json:"enabled,omitempty" xml:"enabled,omitempty"`
	SnList  []*string `json:"snList,omitempty" xml:"snList,omitempty" type:"Repeated"`
}

func (s BatchUpdateDeviceCutCustomerSwitchRequest) String() string {
	return tea.Prettify(s)
}

func (s BatchUpdateDeviceCutCustomerSwitchRequest) GoString() string {
	return s.String()
}

func (s *BatchUpdateDeviceCutCustomerSwitchRequest) SetEnabled(v bool) *BatchUpdateDeviceCutCustomerSwitchRequest {
	s.Enabled = &v
	return s
}

func (s *BatchUpdateDeviceCutCustomerSwitchRequest) SetSnList(v []*string) *BatchUpdateDeviceCutCustomerSwitchRequest {
	s.SnList = v
	return s
}

type BatchUpdateDeviceCutCustomerSwitchShrinkRequest struct {
	Enabled      *bool   `json:"enabled,omitempty" xml:"enabled,omitempty"`
	SnListShrink *string `json:"snList,omitempty" xml:"snList,omitempty"`
}

func (s BatchUpdateDeviceCutCustomerSwitchShrinkRequest) String() string {
	return tea.Prettify(s)
}

func (s BatchUpdateDeviceCutCustomerSwitchShrinkRequest) GoString() string {
	return s.String()
}

func (s *BatchUpdateDeviceCutCustomerSwitchShrinkRequest) SetEnabled(v bool) *BatchUpdateDeviceCutCustomerSwitchShrinkRequest {
	s.Enabled = &v
	return s
}

func (s *BatchUpdateDeviceCutCustomerSwitchShrinkRequest) SetSnListShrink(v string) *BatchUpdateDeviceCutCustomerSwitchShrinkRequest {
	s.SnListShrink = &v
	return s
}

type BatchUpdateDeviceCutCustomerSwitchResponseBody struct {
	Result *bool `json:"result,omitempty" xml:"result,omitempty"`
}

func (s BatchUpdateDeviceCutCustomerSwitchResponseBody) String() string {
	return tea.Prettify(s)
}

func (s BatchUpdateDeviceCutCustomerSwitchResponseBody) GoString() string {
	return s.String()
}

func (s *BatchUpdateDeviceCutCustomerSwitchResponseBody) SetResult(v bool) *BatchUpdateDeviceCutCustomerSwitchResponseBody {
	s.Result = &v
	return s
}

type BatchUpdateDeviceCutCustomerSwitchResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchUpdateDeviceCutCustomerSwitchResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchUpdateDeviceCutCustomerSwitchResponse) String() string {
	return tea.Prettify(s)
}

func (s BatchUpdateDeviceCutCustomerSwitchResponse) GoString() string {
	return s.String()
}

func (s *BatchUpdateDeviceCutCustomerSwitchResponse) SetHeaders(v map[string]*string) *BatchUpdateDeviceCutCustomerSwitchResponse {
	s.Headers = v
	return s
}

func (s *BatchUpdateDeviceCutCustomerSwitchResponse) SetStatusCode(v int32) *BatchUpdateDeviceCutCustomerSwitchResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchUpdateDeviceCutCustomerSwitchResponse) SetBody(v *BatchUpdateDeviceCutCustomerSwitchResponseBody) *BatchUpdateDeviceCutCustomerSwitchResponse {
	s.Body = v
	return s
}

type BindKanjianRecordTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s BindKanjianRecordTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s BindKanjianRecordTaskHeaders) GoString() string {
	return s.String()
}

func (s *BindKanjianRecordTaskHeaders) SetCommonHeaders(v map[string]*string) *BindKanjianRecordTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *BindKanjianRecordTaskHeaders) SetXAcsDingtalkAccessToken(v string) *BindKanjianRecordTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type BindKanjianRecordTaskRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// task0001
	MainTaskId *string `json:"mainTaskId,omitempty" xml:"mainTaskId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// manager1234
	OperatorUserId *string `json:"operatorUserId,omitempty" xml:"operatorUserId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// record0001
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
}

func (s BindKanjianRecordTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s BindKanjianRecordTaskRequest) GoString() string {
	return s.String()
}

func (s *BindKanjianRecordTaskRequest) SetMainTaskId(v string) *BindKanjianRecordTaskRequest {
	s.MainTaskId = &v
	return s
}

func (s *BindKanjianRecordTaskRequest) SetOperatorUserId(v string) *BindKanjianRecordTaskRequest {
	s.OperatorUserId = &v
	return s
}

func (s *BindKanjianRecordTaskRequest) SetRecordId(v string) *BindKanjianRecordTaskRequest {
	s.RecordId = &v
	return s
}

type BindKanjianRecordTaskResponseBody struct {
	Result *BindKanjianRecordTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s BindKanjianRecordTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s BindKanjianRecordTaskResponseBody) GoString() string {
	return s.String()
}

func (s *BindKanjianRecordTaskResponseBody) SetResult(v *BindKanjianRecordTaskResponseBodyResult) *BindKanjianRecordTaskResponseBody {
	s.Result = v
	return s
}

type BindKanjianRecordTaskResponseBodyResult struct {
	ExecutionId *string `json:"executionId,omitempty" xml:"executionId,omitempty"`
	Success     *bool   `json:"success,omitempty" xml:"success,omitempty"`
	VersionNo   *string `json:"versionNo,omitempty" xml:"versionNo,omitempty"`
}

func (s BindKanjianRecordTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s BindKanjianRecordTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *BindKanjianRecordTaskResponseBodyResult) SetExecutionId(v string) *BindKanjianRecordTaskResponseBodyResult {
	s.ExecutionId = &v
	return s
}

func (s *BindKanjianRecordTaskResponseBodyResult) SetSuccess(v bool) *BindKanjianRecordTaskResponseBodyResult {
	s.Success = &v
	return s
}

func (s *BindKanjianRecordTaskResponseBodyResult) SetVersionNo(v string) *BindKanjianRecordTaskResponseBodyResult {
	s.VersionNo = &v
	return s
}

type BindKanjianRecordTaskResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BindKanjianRecordTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BindKanjianRecordTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s BindKanjianRecordTaskResponse) GoString() string {
	return s.String()
}

func (s *BindKanjianRecordTaskResponse) SetHeaders(v map[string]*string) *BindKanjianRecordTaskResponse {
	s.Headers = v
	return s
}

func (s *BindKanjianRecordTaskResponse) SetStatusCode(v int32) *BindKanjianRecordTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *BindKanjianRecordTaskResponse) SetBody(v *BindKanjianRecordTaskResponseBody) *BindKanjianRecordTaskResponse {
	s.Body = v
	return s
}

type ControlRecordingHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ControlRecordingHeaders) String() string {
	return tea.Prettify(s)
}

func (s ControlRecordingHeaders) GoString() string {
	return s.String()
}

func (s *ControlRecordingHeaders) SetCommonHeaders(v map[string]*string) *ControlRecordingHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ControlRecordingHeaders) SetXAcsDingtalkAccessToken(v string) *ControlRecordingHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ControlRecordingRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// bind
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// This parameter is required.
	Agree *bool `json:"agree,omitempty" xml:"agree,omitempty"`
	// example:
	//
	// 20260423112233
	OutBizData *string `json:"outBizData,omitempty" xml:"outBizData,omitempty"`
	TeamCode   *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
	// This parameter is required.
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ControlRecordingRequest) String() string {
	return tea.Prettify(s)
}

func (s ControlRecordingRequest) GoString() string {
	return s.String()
}

func (s *ControlRecordingRequest) SetAction(v string) *ControlRecordingRequest {
	s.Action = &v
	return s
}

func (s *ControlRecordingRequest) SetAgree(v bool) *ControlRecordingRequest {
	s.Agree = &v
	return s
}

func (s *ControlRecordingRequest) SetOutBizData(v string) *ControlRecordingRequest {
	s.OutBizData = &v
	return s
}

func (s *ControlRecordingRequest) SetTeamCode(v string) *ControlRecordingRequest {
	s.TeamCode = &v
	return s
}

func (s *ControlRecordingRequest) SetUserId(v string) *ControlRecordingRequest {
	s.UserId = &v
	return s
}

type ControlRecordingResponseBody struct {
	Result *bool `json:"result,omitempty" xml:"result,omitempty"`
}

func (s ControlRecordingResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ControlRecordingResponseBody) GoString() string {
	return s.String()
}

func (s *ControlRecordingResponseBody) SetResult(v bool) *ControlRecordingResponseBody {
	s.Result = &v
	return s
}

type ControlRecordingResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ControlRecordingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ControlRecordingResponse) String() string {
	return tea.Prettify(s)
}

func (s ControlRecordingResponse) GoString() string {
	return s.String()
}

func (s *ControlRecordingResponse) SetHeaders(v map[string]*string) *ControlRecordingResponse {
	s.Headers = v
	return s
}

func (s *ControlRecordingResponse) SetStatusCode(v int32) *ControlRecordingResponse {
	s.StatusCode = &v
	return s
}

func (s *ControlRecordingResponse) SetBody(v *ControlRecordingResponseBody) *ControlRecordingResponse {
	s.Body = v
	return s
}

type CreateAsrTranscriptionHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateAsrTranscriptionHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateAsrTranscriptionHeaders) GoString() string {
	return s.String()
}

func (s *CreateAsrTranscriptionHeaders) SetCommonHeaders(v map[string]*string) *CreateAsrTranscriptionHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateAsrTranscriptionHeaders) SetXAcsDingtalkAccessToken(v string) *CreateAsrTranscriptionHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateAsrTranscriptionRequest struct {
	BizKey  *string   `json:"bizKey,omitempty" xml:"bizKey,omitempty"`
	Phrases []*string `json:"phrases,omitempty" xml:"phrases,omitempty" type:"Repeated"`
	// This parameter is required.
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s CreateAsrTranscriptionRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateAsrTranscriptionRequest) GoString() string {
	return s.String()
}

func (s *CreateAsrTranscriptionRequest) SetBizKey(v string) *CreateAsrTranscriptionRequest {
	s.BizKey = &v
	return s
}

func (s *CreateAsrTranscriptionRequest) SetPhrases(v []*string) *CreateAsrTranscriptionRequest {
	s.Phrases = v
	return s
}

func (s *CreateAsrTranscriptionRequest) SetUrl(v string) *CreateAsrTranscriptionRequest {
	s.Url = &v
	return s
}

type CreateAsrTranscriptionResponseBody struct {
	Result *CreateAsrTranscriptionResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s CreateAsrTranscriptionResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateAsrTranscriptionResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAsrTranscriptionResponseBody) SetResult(v *CreateAsrTranscriptionResponseBodyResult) *CreateAsrTranscriptionResponseBody {
	s.Result = v
	return s
}

type CreateAsrTranscriptionResponseBodyResult struct {
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s CreateAsrTranscriptionResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateAsrTranscriptionResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateAsrTranscriptionResponseBodyResult) SetTaskId(v string) *CreateAsrTranscriptionResponseBodyResult {
	s.TaskId = &v
	return s
}

type CreateAsrTranscriptionResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAsrTranscriptionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAsrTranscriptionResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateAsrTranscriptionResponse) GoString() string {
	return s.String()
}

func (s *CreateAsrTranscriptionResponse) SetHeaders(v map[string]*string) *CreateAsrTranscriptionResponse {
	s.Headers = v
	return s
}

func (s *CreateAsrTranscriptionResponse) SetStatusCode(v int32) *CreateAsrTranscriptionResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAsrTranscriptionResponse) SetBody(v *CreateAsrTranscriptionResponseBody) *CreateAsrTranscriptionResponse {
	s.Body = v
	return s
}

type CreateKanjianTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateKanjianTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateKanjianTaskHeaders) GoString() string {
	return s.String()
}

func (s *CreateKanjianTaskHeaders) SetCommonHeaders(v map[string]*string) *CreateKanjianTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateKanjianTaskHeaders) SetXAcsDingtalkAccessToken(v string) *CreateKanjianTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateKanjianTaskRequest struct {
	// This parameter is required.
	AdminUserIds []*string `json:"adminUserIds,omitempty" xml:"adminUserIds,omitempty" type:"Repeated"`
	// This parameter is required.
	//
	// example:
	//
	// check shelf and price tags
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// This parameter is required.
	ExecutorUserIds []*string `json:"executorUserIds,omitempty" xml:"executorUserIds,omitempty" type:"Repeated"`
	// This parameter is required.
	//
	// example:
	//
	// aily-check
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// manager1234
	OperatorUserId *string `json:"operatorUserId,omitempty" xml:"operatorUserId,omitempty"`
	// example:
	//
	// summarize issues
	ReportContent *string                                 `json:"reportContent,omitempty" xml:"reportContent,omitempty"`
	ReportFields  []*CreateKanjianTaskRequestReportFields `json:"reportFields,omitempty" xml:"reportFields,omitempty" type:"Repeated"`
	SubTasks      []*CreateKanjianTaskRequestSubTasks     `json:"subTasks,omitempty" xml:"subTasks,omitempty" type:"Repeated"`
}

func (s CreateKanjianTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateKanjianTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateKanjianTaskRequest) SetAdminUserIds(v []*string) *CreateKanjianTaskRequest {
	s.AdminUserIds = v
	return s
}

func (s *CreateKanjianTaskRequest) SetDescription(v string) *CreateKanjianTaskRequest {
	s.Description = &v
	return s
}

func (s *CreateKanjianTaskRequest) SetExecutorUserIds(v []*string) *CreateKanjianTaskRequest {
	s.ExecutorUserIds = v
	return s
}

func (s *CreateKanjianTaskRequest) SetName(v string) *CreateKanjianTaskRequest {
	s.Name = &v
	return s
}

func (s *CreateKanjianTaskRequest) SetOperatorUserId(v string) *CreateKanjianTaskRequest {
	s.OperatorUserId = &v
	return s
}

func (s *CreateKanjianTaskRequest) SetReportContent(v string) *CreateKanjianTaskRequest {
	s.ReportContent = &v
	return s
}

func (s *CreateKanjianTaskRequest) SetReportFields(v []*CreateKanjianTaskRequestReportFields) *CreateKanjianTaskRequest {
	s.ReportFields = v
	return s
}

func (s *CreateKanjianTaskRequest) SetSubTasks(v []*CreateKanjianTaskRequestSubTasks) *CreateKanjianTaskRequest {
	s.SubTasks = v
	return s
}

type CreateKanjianTaskRequestReportFields struct {
	// example:
	//
	// f2
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// example:
	//
	// 迎宾情况
	Label       *string                                        `json:"label,omitempty" xml:"label,omitempty"`
	ListVisible *bool                                          `json:"listVisible,omitempty" xml:"listVisible,omitempty"`
	Options     []*CreateKanjianTaskRequestReportFieldsOptions `json:"options,omitempty" xml:"options,omitempty" type:"Repeated"`
	// example:
	//
	// 是否对每位进店顾客打招呼
	Requirement *string `json:"requirement,omitempty" xml:"requirement,omitempty"`
	// example:
	//
	// single_select
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateKanjianTaskRequestReportFields) String() string {
	return tea.Prettify(s)
}

func (s CreateKanjianTaskRequestReportFields) GoString() string {
	return s.String()
}

func (s *CreateKanjianTaskRequestReportFields) SetId(v string) *CreateKanjianTaskRequestReportFields {
	s.Id = &v
	return s
}

func (s *CreateKanjianTaskRequestReportFields) SetLabel(v string) *CreateKanjianTaskRequestReportFields {
	s.Label = &v
	return s
}

func (s *CreateKanjianTaskRequestReportFields) SetListVisible(v bool) *CreateKanjianTaskRequestReportFields {
	s.ListVisible = &v
	return s
}

func (s *CreateKanjianTaskRequestReportFields) SetOptions(v []*CreateKanjianTaskRequestReportFieldsOptions) *CreateKanjianTaskRequestReportFields {
	s.Options = v
	return s
}

func (s *CreateKanjianTaskRequestReportFields) SetRequirement(v string) *CreateKanjianTaskRequestReportFields {
	s.Requirement = &v
	return s
}

func (s *CreateKanjianTaskRequestReportFields) SetType(v string) *CreateKanjianTaskRequestReportFields {
	s.Type = &v
	return s
}

type CreateKanjianTaskRequestReportFieldsOptions struct {
	// example:
	//
	// 每位顾客进店都有打招呼
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// example:
	//
	// 已迎宾
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s CreateKanjianTaskRequestReportFieldsOptions) String() string {
	return tea.Prettify(s)
}

func (s CreateKanjianTaskRequestReportFieldsOptions) GoString() string {
	return s.String()
}

func (s *CreateKanjianTaskRequestReportFieldsOptions) SetDescription(v string) *CreateKanjianTaskRequestReportFieldsOptions {
	s.Description = &v
	return s
}

func (s *CreateKanjianTaskRequestReportFieldsOptions) SetName(v string) *CreateKanjianTaskRequestReportFieldsOptions {
	s.Name = &v
	return s
}

type CreateKanjianTaskRequestSubTasks struct {
	// example:
	//
	// is the shelf tidy
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// example:
	//
	// shelf-check
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// example:
	//
	// subTask0001
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s CreateKanjianTaskRequestSubTasks) String() string {
	return tea.Prettify(s)
}

func (s CreateKanjianTaskRequestSubTasks) GoString() string {
	return s.String()
}

func (s *CreateKanjianTaskRequestSubTasks) SetInstruction(v string) *CreateKanjianTaskRequestSubTasks {
	s.Instruction = &v
	return s
}

func (s *CreateKanjianTaskRequestSubTasks) SetName(v string) *CreateKanjianTaskRequestSubTasks {
	s.Name = &v
	return s
}

func (s *CreateKanjianTaskRequestSubTasks) SetTaskId(v string) *CreateKanjianTaskRequestSubTasks {
	s.TaskId = &v
	return s
}

type CreateKanjianTaskResponseBody struct {
	Result *CreateKanjianTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s CreateKanjianTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateKanjianTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateKanjianTaskResponseBody) SetResult(v *CreateKanjianTaskResponseBodyResult) *CreateKanjianTaskResponseBody {
	s.Result = v
	return s
}

type CreateKanjianTaskResponseBodyResult struct {
	// example:
	//
	// task0001
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s CreateKanjianTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateKanjianTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateKanjianTaskResponseBodyResult) SetTaskId(v string) *CreateKanjianTaskResponseBodyResult {
	s.TaskId = &v
	return s
}

type CreateKanjianTaskResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateKanjianTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateKanjianTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateKanjianTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateKanjianTaskResponse) SetHeaders(v map[string]*string) *CreateKanjianTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateKanjianTaskResponse) SetStatusCode(v int32) *CreateKanjianTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateKanjianTaskResponse) SetBody(v *CreateKanjianTaskResponseBody) *CreateKanjianTaskResponse {
	s.Body = v
	return s
}

type CreateRecordingScheduleHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateRecordingScheduleHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateRecordingScheduleHeaders) GoString() string {
	return s.String()
}

func (s *CreateRecordingScheduleHeaders) SetCommonHeaders(v map[string]*string) *CreateRecordingScheduleHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateRecordingScheduleHeaders) SetXAcsDingtalkAccessToken(v string) *CreateRecordingScheduleHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateRecordingScheduleRequest struct {
	// This parameter is required.
	Schedules []*CreateRecordingScheduleRequestSchedules `json:"schedules,omitempty" xml:"schedules,omitempty" type:"Repeated"`
	// This parameter is required.
	Sn *string `json:"sn,omitempty" xml:"sn,omitempty"`
}

func (s CreateRecordingScheduleRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateRecordingScheduleRequest) GoString() string {
	return s.String()
}

func (s *CreateRecordingScheduleRequest) SetSchedules(v []*CreateRecordingScheduleRequestSchedules) *CreateRecordingScheduleRequest {
	s.Schedules = v
	return s
}

func (s *CreateRecordingScheduleRequest) SetSn(v string) *CreateRecordingScheduleRequest {
	s.Sn = &v
	return s
}

type CreateRecordingScheduleRequestSchedules struct {
	// This parameter is required.
	BusinessOrder *string `json:"businessOrder,omitempty" xml:"businessOrder,omitempty"`
	// This parameter is required.
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// This parameter is required.
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
}

func (s CreateRecordingScheduleRequestSchedules) String() string {
	return tea.Prettify(s)
}

func (s CreateRecordingScheduleRequestSchedules) GoString() string {
	return s.String()
}

func (s *CreateRecordingScheduleRequestSchedules) SetBusinessOrder(v string) *CreateRecordingScheduleRequestSchedules {
	s.BusinessOrder = &v
	return s
}

func (s *CreateRecordingScheduleRequestSchedules) SetEndTime(v int64) *CreateRecordingScheduleRequestSchedules {
	s.EndTime = &v
	return s
}

func (s *CreateRecordingScheduleRequestSchedules) SetStartTime(v int64) *CreateRecordingScheduleRequestSchedules {
	s.StartTime = &v
	return s
}

type CreateRecordingScheduleResponseBody struct {
	Result []*CreateRecordingScheduleResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
}

func (s CreateRecordingScheduleResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateRecordingScheduleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateRecordingScheduleResponseBody) SetResult(v []*CreateRecordingScheduleResponseBodyResult) *CreateRecordingScheduleResponseBody {
	s.Result = v
	return s
}

type CreateRecordingScheduleResponseBodyResult struct {
	BusinessOrder *string `json:"businessOrder,omitempty" xml:"businessOrder,omitempty"`
	EndTime       *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	StartTime     *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	TaskId        *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s CreateRecordingScheduleResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateRecordingScheduleResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateRecordingScheduleResponseBodyResult) SetBusinessOrder(v string) *CreateRecordingScheduleResponseBodyResult {
	s.BusinessOrder = &v
	return s
}

func (s *CreateRecordingScheduleResponseBodyResult) SetEndTime(v int64) *CreateRecordingScheduleResponseBodyResult {
	s.EndTime = &v
	return s
}

func (s *CreateRecordingScheduleResponseBodyResult) SetStartTime(v int64) *CreateRecordingScheduleResponseBodyResult {
	s.StartTime = &v
	return s
}

func (s *CreateRecordingScheduleResponseBodyResult) SetTaskId(v string) *CreateRecordingScheduleResponseBodyResult {
	s.TaskId = &v
	return s
}

type CreateRecordingScheduleResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateRecordingScheduleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateRecordingScheduleResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateRecordingScheduleResponse) GoString() string {
	return s.String()
}

func (s *CreateRecordingScheduleResponse) SetHeaders(v map[string]*string) *CreateRecordingScheduleResponse {
	s.Headers = v
	return s
}

func (s *CreateRecordingScheduleResponse) SetStatusCode(v int32) *CreateRecordingScheduleResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateRecordingScheduleResponse) SetBody(v *CreateRecordingScheduleResponseBody) *CreateRecordingScheduleResponse {
	s.Body = v
	return s
}

type CreateTeamHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateTeamHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateTeamHeaders) GoString() string {
	return s.String()
}

func (s *CreateTeamHeaders) SetCommonHeaders(v map[string]*string) *CreateTeamHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateTeamHeaders) SetXAcsDingtalkAccessToken(v string) *CreateTeamHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateTeamRequest struct {
	AdminUserIds []*string `json:"adminUserIds,omitempty" xml:"adminUserIds,omitempty" type:"Repeated"`
	DialectCode  *string   `json:"dialectCode,omitempty" xml:"dialectCode,omitempty"`
	// This parameter is required.
	Name           *string `json:"name,omitempty" xml:"name,omitempty"`
	ParentTeamCode *string `json:"parentTeamCode,omitempty" xml:"parentTeamCode,omitempty"`
	// This parameter is required.
	SceneCodes []*string `json:"sceneCodes,omitempty" xml:"sceneCodes,omitempty" type:"Repeated"`
	// This parameter is required.
	SolutionCode *string   `json:"solutionCode,omitempty" xml:"solutionCode,omitempty"`
	UserIds      []*string `json:"userIds,omitempty" xml:"userIds,omitempty" type:"Repeated"`
}

func (s CreateTeamRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateTeamRequest) GoString() string {
	return s.String()
}

func (s *CreateTeamRequest) SetAdminUserIds(v []*string) *CreateTeamRequest {
	s.AdminUserIds = v
	return s
}

func (s *CreateTeamRequest) SetDialectCode(v string) *CreateTeamRequest {
	s.DialectCode = &v
	return s
}

func (s *CreateTeamRequest) SetName(v string) *CreateTeamRequest {
	s.Name = &v
	return s
}

func (s *CreateTeamRequest) SetParentTeamCode(v string) *CreateTeamRequest {
	s.ParentTeamCode = &v
	return s
}

func (s *CreateTeamRequest) SetSceneCodes(v []*string) *CreateTeamRequest {
	s.SceneCodes = v
	return s
}

func (s *CreateTeamRequest) SetSolutionCode(v string) *CreateTeamRequest {
	s.SolutionCode = &v
	return s
}

func (s *CreateTeamRequest) SetUserIds(v []*string) *CreateTeamRequest {
	s.UserIds = v
	return s
}

type CreateTeamResponseBody struct {
	Result *CreateTeamResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s CreateTeamResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateTeamResponseBody) GoString() string {
	return s.String()
}

func (s *CreateTeamResponseBody) SetResult(v *CreateTeamResponseBodyResult) *CreateTeamResponseBody {
	s.Result = v
	return s
}

type CreateTeamResponseBodyResult struct {
	Name     *string `json:"name,omitempty" xml:"name,omitempty"`
	TeamCode *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
}

func (s CreateTeamResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateTeamResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateTeamResponseBodyResult) SetName(v string) *CreateTeamResponseBodyResult {
	s.Name = &v
	return s
}

func (s *CreateTeamResponseBodyResult) SetTeamCode(v string) *CreateTeamResponseBodyResult {
	s.TeamCode = &v
	return s
}

type CreateTeamResponse struct {
	Headers    map[string]*string      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateTeamResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateTeamResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateTeamResponse) GoString() string {
	return s.String()
}

func (s *CreateTeamResponse) SetHeaders(v map[string]*string) *CreateTeamResponse {
	s.Headers = v
	return s
}

func (s *CreateTeamResponse) SetStatusCode(v int32) *CreateTeamResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateTeamResponse) SetBody(v *CreateTeamResponseBody) *CreateTeamResponse {
	s.Body = v
	return s
}

type DeleteKanjianTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s DeleteKanjianTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s DeleteKanjianTaskHeaders) GoString() string {
	return s.String()
}

func (s *DeleteKanjianTaskHeaders) SetCommonHeaders(v map[string]*string) *DeleteKanjianTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *DeleteKanjianTaskHeaders) SetXAcsDingtalkAccessToken(v string) *DeleteKanjianTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type DeleteKanjianTaskRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// manager1234
	OperatorUserId *string `json:"operatorUserId,omitempty" xml:"operatorUserId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// task0001
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s DeleteKanjianTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteKanjianTaskRequest) GoString() string {
	return s.String()
}

func (s *DeleteKanjianTaskRequest) SetOperatorUserId(v string) *DeleteKanjianTaskRequest {
	s.OperatorUserId = &v
	return s
}

func (s *DeleteKanjianTaskRequest) SetTaskId(v string) *DeleteKanjianTaskRequest {
	s.TaskId = &v
	return s
}

type DeleteKanjianTaskResponseBody struct {
	Result *DeleteKanjianTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s DeleteKanjianTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s DeleteKanjianTaskResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteKanjianTaskResponseBody) SetResult(v *DeleteKanjianTaskResponseBodyResult) *DeleteKanjianTaskResponseBody {
	s.Result = v
	return s
}

type DeleteKanjianTaskResponseBodyResult struct {
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s DeleteKanjianTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s DeleteKanjianTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *DeleteKanjianTaskResponseBodyResult) SetSuccess(v bool) *DeleteKanjianTaskResponseBodyResult {
	s.Success = &v
	return s
}

type DeleteKanjianTaskResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteKanjianTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteKanjianTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteKanjianTaskResponse) GoString() string {
	return s.String()
}

func (s *DeleteKanjianTaskResponse) SetHeaders(v map[string]*string) *DeleteKanjianTaskResponse {
	s.Headers = v
	return s
}

func (s *DeleteKanjianTaskResponse) SetStatusCode(v int32) *DeleteKanjianTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteKanjianTaskResponse) SetBody(v *DeleteKanjianTaskResponseBody) *DeleteKanjianTaskResponse {
	s.Body = v
	return s
}

type DeleteRecordingScheduleHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s DeleteRecordingScheduleHeaders) String() string {
	return tea.Prettify(s)
}

func (s DeleteRecordingScheduleHeaders) GoString() string {
	return s.String()
}

func (s *DeleteRecordingScheduleHeaders) SetCommonHeaders(v map[string]*string) *DeleteRecordingScheduleHeaders {
	s.CommonHeaders = v
	return s
}

func (s *DeleteRecordingScheduleHeaders) SetXAcsDingtalkAccessToken(v string) *DeleteRecordingScheduleHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type DeleteRecordingScheduleRequest struct {
}

func (s DeleteRecordingScheduleRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteRecordingScheduleRequest) GoString() string {
	return s.String()
}

type DeleteRecordingScheduleResponseBody struct {
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s DeleteRecordingScheduleResponseBody) String() string {
	return tea.Prettify(s)
}

func (s DeleteRecordingScheduleResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteRecordingScheduleResponseBody) SetSuccess(v bool) *DeleteRecordingScheduleResponseBody {
	s.Success = &v
	return s
}

type DeleteRecordingScheduleResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteRecordingScheduleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteRecordingScheduleResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteRecordingScheduleResponse) GoString() string {
	return s.String()
}

func (s *DeleteRecordingScheduleResponse) SetHeaders(v map[string]*string) *DeleteRecordingScheduleResponse {
	s.Headers = v
	return s
}

func (s *DeleteRecordingScheduleResponse) SetStatusCode(v int32) *DeleteRecordingScheduleResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteRecordingScheduleResponse) SetBody(v *DeleteRecordingScheduleResponseBody) *DeleteRecordingScheduleResponse {
	s.Body = v
	return s
}

type GetA1DeviceBindingHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetA1DeviceBindingHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetA1DeviceBindingHeaders) GoString() string {
	return s.String()
}

func (s *GetA1DeviceBindingHeaders) SetCommonHeaders(v map[string]*string) *GetA1DeviceBindingHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetA1DeviceBindingHeaders) SetXAcsDingtalkAccessToken(v string) *GetA1DeviceBindingHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetA1DeviceBindingRequest struct {
	// This parameter is required.
	Sn *string `json:"sn,omitempty" xml:"sn,omitempty"`
}

func (s GetA1DeviceBindingRequest) String() string {
	return tea.Prettify(s)
}

func (s GetA1DeviceBindingRequest) GoString() string {
	return s.String()
}

func (s *GetA1DeviceBindingRequest) SetSn(v string) *GetA1DeviceBindingRequest {
	s.Sn = &v
	return s
}

type GetA1DeviceBindingResponseBody struct {
	Result *GetA1DeviceBindingResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetA1DeviceBindingResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetA1DeviceBindingResponseBody) GoString() string {
	return s.String()
}

func (s *GetA1DeviceBindingResponseBody) SetResult(v *GetA1DeviceBindingResponseBodyResult) *GetA1DeviceBindingResponseBody {
	s.Result = v
	return s
}

type GetA1DeviceBindingResponseBodyResult struct {
	Binding *GetA1DeviceBindingResponseBodyResultBinding `json:"binding,omitempty" xml:"binding,omitempty" type:"Struct"`
}

func (s GetA1DeviceBindingResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetA1DeviceBindingResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetA1DeviceBindingResponseBodyResult) SetBinding(v *GetA1DeviceBindingResponseBodyResultBinding) *GetA1DeviceBindingResponseBodyResult {
	s.Binding = v
	return s
}

type GetA1DeviceBindingResponseBodyResultBinding struct {
	BindTimestamp *int64  `json:"bindTimestamp,omitempty" xml:"bindTimestamp,omitempty"`
	BindingStatus *string `json:"bindingStatus,omitempty" xml:"bindingStatus,omitempty"`
	Sn            *string `json:"sn,omitempty" xml:"sn,omitempty"`
	UnionId       *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s GetA1DeviceBindingResponseBodyResultBinding) String() string {
	return tea.Prettify(s)
}

func (s GetA1DeviceBindingResponseBodyResultBinding) GoString() string {
	return s.String()
}

func (s *GetA1DeviceBindingResponseBodyResultBinding) SetBindTimestamp(v int64) *GetA1DeviceBindingResponseBodyResultBinding {
	s.BindTimestamp = &v
	return s
}

func (s *GetA1DeviceBindingResponseBodyResultBinding) SetBindingStatus(v string) *GetA1DeviceBindingResponseBodyResultBinding {
	s.BindingStatus = &v
	return s
}

func (s *GetA1DeviceBindingResponseBodyResultBinding) SetSn(v string) *GetA1DeviceBindingResponseBodyResultBinding {
	s.Sn = &v
	return s
}

func (s *GetA1DeviceBindingResponseBodyResultBinding) SetUnionId(v string) *GetA1DeviceBindingResponseBodyResultBinding {
	s.UnionId = &v
	return s
}

type GetA1DeviceBindingResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetA1DeviceBindingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetA1DeviceBindingResponse) String() string {
	return tea.Prettify(s)
}

func (s GetA1DeviceBindingResponse) GoString() string {
	return s.String()
}

func (s *GetA1DeviceBindingResponse) SetHeaders(v map[string]*string) *GetA1DeviceBindingResponse {
	s.Headers = v
	return s
}

func (s *GetA1DeviceBindingResponse) SetStatusCode(v int32) *GetA1DeviceBindingResponse {
	s.StatusCode = &v
	return s
}

func (s *GetA1DeviceBindingResponse) SetBody(v *GetA1DeviceBindingResponseBody) *GetA1DeviceBindingResponse {
	s.Body = v
	return s
}

type GetA1DeviceDetailHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetA1DeviceDetailHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetA1DeviceDetailHeaders) GoString() string {
	return s.String()
}

func (s *GetA1DeviceDetailHeaders) SetCommonHeaders(v map[string]*string) *GetA1DeviceDetailHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetA1DeviceDetailHeaders) SetXAcsDingtalkAccessToken(v string) *GetA1DeviceDetailHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetA1DeviceDetailRequest struct {
	// This parameter is required.
	Sn *string `json:"sn,omitempty" xml:"sn,omitempty"`
}

func (s GetA1DeviceDetailRequest) String() string {
	return tea.Prettify(s)
}

func (s GetA1DeviceDetailRequest) GoString() string {
	return s.String()
}

func (s *GetA1DeviceDetailRequest) SetSn(v string) *GetA1DeviceDetailRequest {
	s.Sn = &v
	return s
}

type GetA1DeviceDetailResponseBody struct {
	Result *GetA1DeviceDetailResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetA1DeviceDetailResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetA1DeviceDetailResponseBody) GoString() string {
	return s.String()
}

func (s *GetA1DeviceDetailResponseBody) SetResult(v *GetA1DeviceDetailResponseBodyResult) *GetA1DeviceDetailResponseBody {
	s.Result = v
	return s
}

type GetA1DeviceDetailResponseBodyResult struct {
	Device *GetA1DeviceDetailResponseBodyResultDevice `json:"device,omitempty" xml:"device,omitempty" type:"Struct"`
}

func (s GetA1DeviceDetailResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetA1DeviceDetailResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetA1DeviceDetailResponseBodyResult) SetDevice(v *GetA1DeviceDetailResponseBodyResultDevice) *GetA1DeviceDetailResponseBodyResult {
	s.Device = v
	return s
}

type GetA1DeviceDetailResponseBodyResultDevice struct {
	BindTimestamp *int64  `json:"bindTimestamp,omitempty" xml:"bindTimestamp,omitempty"`
	BindingStatus *string `json:"bindingStatus,omitempty" xml:"bindingStatus,omitempty"`
	DeviceModel   *string `json:"deviceModel,omitempty" xml:"deviceModel,omitempty"`
	DeviceName    *string `json:"deviceName,omitempty" xml:"deviceName,omitempty"`
	Sn            *string `json:"sn,omitempty" xml:"sn,omitempty"`
	UnionId       *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s GetA1DeviceDetailResponseBodyResultDevice) String() string {
	return tea.Prettify(s)
}

func (s GetA1DeviceDetailResponseBodyResultDevice) GoString() string {
	return s.String()
}

func (s *GetA1DeviceDetailResponseBodyResultDevice) SetBindTimestamp(v int64) *GetA1DeviceDetailResponseBodyResultDevice {
	s.BindTimestamp = &v
	return s
}

func (s *GetA1DeviceDetailResponseBodyResultDevice) SetBindingStatus(v string) *GetA1DeviceDetailResponseBodyResultDevice {
	s.BindingStatus = &v
	return s
}

func (s *GetA1DeviceDetailResponseBodyResultDevice) SetDeviceModel(v string) *GetA1DeviceDetailResponseBodyResultDevice {
	s.DeviceModel = &v
	return s
}

func (s *GetA1DeviceDetailResponseBodyResultDevice) SetDeviceName(v string) *GetA1DeviceDetailResponseBodyResultDevice {
	s.DeviceName = &v
	return s
}

func (s *GetA1DeviceDetailResponseBodyResultDevice) SetSn(v string) *GetA1DeviceDetailResponseBodyResultDevice {
	s.Sn = &v
	return s
}

func (s *GetA1DeviceDetailResponseBodyResultDevice) SetUnionId(v string) *GetA1DeviceDetailResponseBodyResultDevice {
	s.UnionId = &v
	return s
}

type GetA1DeviceDetailResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetA1DeviceDetailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetA1DeviceDetailResponse) String() string {
	return tea.Prettify(s)
}

func (s GetA1DeviceDetailResponse) GoString() string {
	return s.String()
}

func (s *GetA1DeviceDetailResponse) SetHeaders(v map[string]*string) *GetA1DeviceDetailResponse {
	s.Headers = v
	return s
}

func (s *GetA1DeviceDetailResponse) SetStatusCode(v int32) *GetA1DeviceDetailResponse {
	s.StatusCode = &v
	return s
}

func (s *GetA1DeviceDetailResponse) SetBody(v *GetA1DeviceDetailResponseBody) *GetA1DeviceDetailResponse {
	s.Body = v
	return s
}

type GetAsrTranscriptionHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetAsrTranscriptionHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetAsrTranscriptionHeaders) GoString() string {
	return s.String()
}

func (s *GetAsrTranscriptionHeaders) SetCommonHeaders(v map[string]*string) *GetAsrTranscriptionHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetAsrTranscriptionHeaders) SetXAcsDingtalkAccessToken(v string) *GetAsrTranscriptionHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetAsrTranscriptionRequest struct {
	MaxResults *int32  `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken  *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// This parameter is required.
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s GetAsrTranscriptionRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAsrTranscriptionRequest) GoString() string {
	return s.String()
}

func (s *GetAsrTranscriptionRequest) SetMaxResults(v int32) *GetAsrTranscriptionRequest {
	s.MaxResults = &v
	return s
}

func (s *GetAsrTranscriptionRequest) SetNextToken(v string) *GetAsrTranscriptionRequest {
	s.NextToken = &v
	return s
}

func (s *GetAsrTranscriptionRequest) SetTaskId(v string) *GetAsrTranscriptionRequest {
	s.TaskId = &v
	return s
}

type GetAsrTranscriptionResponseBody struct {
	Result *GetAsrTranscriptionResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetAsrTranscriptionResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetAsrTranscriptionResponseBody) GoString() string {
	return s.String()
}

func (s *GetAsrTranscriptionResponseBody) SetResult(v *GetAsrTranscriptionResponseBodyResult) *GetAsrTranscriptionResponseBody {
	s.Result = v
	return s
}

type GetAsrTranscriptionResponseBodyResult struct {
	BizKey     *string                                          `json:"bizKey,omitempty" xml:"bizKey,omitempty"`
	NextToken  *string                                          `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	ResultInfo *GetAsrTranscriptionResponseBodyResultResultInfo `json:"resultInfo,omitempty" xml:"resultInfo,omitempty" type:"Struct"`
	TaskId     *string                                          `json:"taskId,omitempty" xml:"taskId,omitempty"`
	TaskStatus *string                                          `json:"taskStatus,omitempty" xml:"taskStatus,omitempty"`
}

func (s GetAsrTranscriptionResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetAsrTranscriptionResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetAsrTranscriptionResponseBodyResult) SetBizKey(v string) *GetAsrTranscriptionResponseBodyResult {
	s.BizKey = &v
	return s
}

func (s *GetAsrTranscriptionResponseBodyResult) SetNextToken(v string) *GetAsrTranscriptionResponseBodyResult {
	s.NextToken = &v
	return s
}

func (s *GetAsrTranscriptionResponseBodyResult) SetResultInfo(v *GetAsrTranscriptionResponseBodyResultResultInfo) *GetAsrTranscriptionResponseBodyResult {
	s.ResultInfo = v
	return s
}

func (s *GetAsrTranscriptionResponseBodyResult) SetTaskId(v string) *GetAsrTranscriptionResponseBodyResult {
	s.TaskId = &v
	return s
}

func (s *GetAsrTranscriptionResponseBodyResult) SetTaskStatus(v string) *GetAsrTranscriptionResponseBodyResult {
	s.TaskStatus = &v
	return s
}

type GetAsrTranscriptionResponseBodyResultResultInfo struct {
	ParagraphList []*GetAsrTranscriptionResponseBodyResultResultInfoParagraphList `json:"paragraphList,omitempty" xml:"paragraphList,omitempty" type:"Repeated"`
}

func (s GetAsrTranscriptionResponseBodyResultResultInfo) String() string {
	return tea.Prettify(s)
}

func (s GetAsrTranscriptionResponseBodyResultResultInfo) GoString() string {
	return s.String()
}

func (s *GetAsrTranscriptionResponseBodyResultResultInfo) SetParagraphList(v []*GetAsrTranscriptionResponseBodyResultResultInfoParagraphList) *GetAsrTranscriptionResponseBodyResultResultInfo {
	s.ParagraphList = v
	return s
}

type GetAsrTranscriptionResponseBodyResultResultInfoParagraphList struct {
	EndTime   *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	Paragraph *string `json:"paragraph,omitempty" xml:"paragraph,omitempty"`
	SpeakerId *string `json:"speakerId,omitempty" xml:"speakerId,omitempty"`
	StartTime *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
}

func (s GetAsrTranscriptionResponseBodyResultResultInfoParagraphList) String() string {
	return tea.Prettify(s)
}

func (s GetAsrTranscriptionResponseBodyResultResultInfoParagraphList) GoString() string {
	return s.String()
}

func (s *GetAsrTranscriptionResponseBodyResultResultInfoParagraphList) SetEndTime(v int64) *GetAsrTranscriptionResponseBodyResultResultInfoParagraphList {
	s.EndTime = &v
	return s
}

func (s *GetAsrTranscriptionResponseBodyResultResultInfoParagraphList) SetParagraph(v string) *GetAsrTranscriptionResponseBodyResultResultInfoParagraphList {
	s.Paragraph = &v
	return s
}

func (s *GetAsrTranscriptionResponseBodyResultResultInfoParagraphList) SetSpeakerId(v string) *GetAsrTranscriptionResponseBodyResultResultInfoParagraphList {
	s.SpeakerId = &v
	return s
}

func (s *GetAsrTranscriptionResponseBodyResultResultInfoParagraphList) SetStartTime(v int64) *GetAsrTranscriptionResponseBodyResultResultInfoParagraphList {
	s.StartTime = &v
	return s
}

type GetAsrTranscriptionResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAsrTranscriptionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAsrTranscriptionResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAsrTranscriptionResponse) GoString() string {
	return s.String()
}

func (s *GetAsrTranscriptionResponse) SetHeaders(v map[string]*string) *GetAsrTranscriptionResponse {
	s.Headers = v
	return s
}

func (s *GetAsrTranscriptionResponse) SetStatusCode(v int32) *GetAsrTranscriptionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAsrTranscriptionResponse) SetBody(v *GetAsrTranscriptionResponseBody) *GetAsrTranscriptionResponse {
	s.Body = v
	return s
}

type GetAudioFileDownloadInfoHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetAudioFileDownloadInfoHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetAudioFileDownloadInfoHeaders) GoString() string {
	return s.String()
}

func (s *GetAudioFileDownloadInfoHeaders) SetCommonHeaders(v map[string]*string) *GetAudioFileDownloadInfoHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetAudioFileDownloadInfoHeaders) SetXAcsDingtalkAccessToken(v string) *GetAudioFileDownloadInfoHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetAudioFileDownloadInfoRequest struct {
	// This parameter is required.
	DeviceType *string `json:"deviceType,omitempty" xml:"deviceType,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// da5ad92d-79dc-4599-8f92-ba8209c68569
	FileId *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
}

func (s GetAudioFileDownloadInfoRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAudioFileDownloadInfoRequest) GoString() string {
	return s.String()
}

func (s *GetAudioFileDownloadInfoRequest) SetDeviceType(v string) *GetAudioFileDownloadInfoRequest {
	s.DeviceType = &v
	return s
}

func (s *GetAudioFileDownloadInfoRequest) SetFileId(v string) *GetAudioFileDownloadInfoRequest {
	s.FileId = &v
	return s
}

type GetAudioFileDownloadInfoResponseBody struct {
	Result *GetAudioFileDownloadInfoResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetAudioFileDownloadInfoResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetAudioFileDownloadInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetAudioFileDownloadInfoResponseBody) SetResult(v *GetAudioFileDownloadInfoResponseBodyResult) *GetAudioFileDownloadInfoResponseBody {
	s.Result = v
	return s
}

type GetAudioFileDownloadInfoResponseBodyResult struct {
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s GetAudioFileDownloadInfoResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetAudioFileDownloadInfoResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetAudioFileDownloadInfoResponseBodyResult) SetUrl(v string) *GetAudioFileDownloadInfoResponseBodyResult {
	s.Url = &v
	return s
}

type GetAudioFileDownloadInfoResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAudioFileDownloadInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAudioFileDownloadInfoResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAudioFileDownloadInfoResponse) GoString() string {
	return s.String()
}

func (s *GetAudioFileDownloadInfoResponse) SetHeaders(v map[string]*string) *GetAudioFileDownloadInfoResponse {
	s.Headers = v
	return s
}

func (s *GetAudioFileDownloadInfoResponse) SetStatusCode(v int32) *GetAudioFileDownloadInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAudioFileDownloadInfoResponse) SetBody(v *GetAudioFileDownloadInfoResponseBody) *GetAudioFileDownloadInfoResponse {
	s.Body = v
	return s
}

type GetAudioFileInfoHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetAudioFileInfoHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetAudioFileInfoHeaders) GoString() string {
	return s.String()
}

func (s *GetAudioFileInfoHeaders) SetCommonHeaders(v map[string]*string) *GetAudioFileInfoHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetAudioFileInfoHeaders) SetXAcsDingtalkAccessToken(v string) *GetAudioFileInfoHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetAudioFileInfoRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// A1
	DeviceType *string `json:"deviceType,omitempty" xml:"deviceType,omitempty"`
	// This parameter is required.
	FileId *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
}

func (s GetAudioFileInfoRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAudioFileInfoRequest) GoString() string {
	return s.String()
}

func (s *GetAudioFileInfoRequest) SetDeviceType(v string) *GetAudioFileInfoRequest {
	s.DeviceType = &v
	return s
}

func (s *GetAudioFileInfoRequest) SetFileId(v string) *GetAudioFileInfoRequest {
	s.FileId = &v
	return s
}

type GetAudioFileInfoResponseBody struct {
	Result *GetAudioFileInfoResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetAudioFileInfoResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetAudioFileInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetAudioFileInfoResponseBody) SetResult(v *GetAudioFileInfoResponseBodyResult) *GetAudioFileInfoResponseBody {
	s.Result = v
	return s
}

type GetAudioFileInfoResponseBodyResult struct {
	Attributes    map[string]interface{} `json:"attributes,omitempty" xml:"attributes,omitempty"`
	CreateTime    *int64                 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	CreatorUserId *string                `json:"creatorUserId,omitempty" xml:"creatorUserId,omitempty"`
	Duration      *int64                 `json:"duration,omitempty" xml:"duration,omitempty"`
	FileId        *string                `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName      *string                `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize      *int64                 `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	Sn            *string                `json:"sn,omitempty" xml:"sn,omitempty"`
}

func (s GetAudioFileInfoResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetAudioFileInfoResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetAudioFileInfoResponseBodyResult) SetAttributes(v map[string]interface{}) *GetAudioFileInfoResponseBodyResult {
	s.Attributes = v
	return s
}

func (s *GetAudioFileInfoResponseBodyResult) SetCreateTime(v int64) *GetAudioFileInfoResponseBodyResult {
	s.CreateTime = &v
	return s
}

func (s *GetAudioFileInfoResponseBodyResult) SetCreatorUserId(v string) *GetAudioFileInfoResponseBodyResult {
	s.CreatorUserId = &v
	return s
}

func (s *GetAudioFileInfoResponseBodyResult) SetDuration(v int64) *GetAudioFileInfoResponseBodyResult {
	s.Duration = &v
	return s
}

func (s *GetAudioFileInfoResponseBodyResult) SetFileId(v string) *GetAudioFileInfoResponseBodyResult {
	s.FileId = &v
	return s
}

func (s *GetAudioFileInfoResponseBodyResult) SetFileName(v string) *GetAudioFileInfoResponseBodyResult {
	s.FileName = &v
	return s
}

func (s *GetAudioFileInfoResponseBodyResult) SetFileSize(v int64) *GetAudioFileInfoResponseBodyResult {
	s.FileSize = &v
	return s
}

func (s *GetAudioFileInfoResponseBodyResult) SetSn(v string) *GetAudioFileInfoResponseBodyResult {
	s.Sn = &v
	return s
}

type GetAudioFileInfoResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAudioFileInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAudioFileInfoResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAudioFileInfoResponse) GoString() string {
	return s.String()
}

func (s *GetAudioFileInfoResponse) SetHeaders(v map[string]*string) *GetAudioFileInfoResponse {
	s.Headers = v
	return s
}

func (s *GetAudioFileInfoResponse) SetStatusCode(v int32) *GetAudioFileInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAudioFileInfoResponse) SetBody(v *GetAudioFileInfoResponseBody) *GetAudioFileInfoResponse {
	s.Body = v
	return s
}

type GetAudioTranscriptHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetAudioTranscriptHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetAudioTranscriptHeaders) GoString() string {
	return s.String()
}

func (s *GetAudioTranscriptHeaders) SetCommonHeaders(v map[string]*string) *GetAudioTranscriptHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetAudioTranscriptHeaders) SetXAcsDingtalkAccessToken(v string) *GetAudioTranscriptHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetAudioTranscriptRequest struct {
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s GetAudioTranscriptRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAudioTranscriptRequest) GoString() string {
	return s.String()
}

func (s *GetAudioTranscriptRequest) SetUserId(v string) *GetAudioTranscriptRequest {
	s.UserId = &v
	return s
}

type GetAudioTranscriptResponseBody struct {
	Result *GetAudioTranscriptResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetAudioTranscriptResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetAudioTranscriptResponseBody) GoString() string {
	return s.String()
}

func (s *GetAudioTranscriptResponseBody) SetResult(v *GetAudioTranscriptResponseBodyResult) *GetAudioTranscriptResponseBody {
	s.Result = v
	return s
}

type GetAudioTranscriptResponseBodyResult struct {
	Sentences []*GetAudioTranscriptResponseBodyResultSentences `json:"sentences,omitempty" xml:"sentences,omitempty" type:"Repeated"`
	Status    *string                                          `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetAudioTranscriptResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetAudioTranscriptResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetAudioTranscriptResponseBodyResult) SetSentences(v []*GetAudioTranscriptResponseBodyResultSentences) *GetAudioTranscriptResponseBodyResult {
	s.Sentences = v
	return s
}

func (s *GetAudioTranscriptResponseBodyResult) SetStatus(v string) *GetAudioTranscriptResponseBodyResult {
	s.Status = &v
	return s
}

type GetAudioTranscriptResponseBodyResultSentences struct {
	Channel   *string `json:"channel,omitempty" xml:"channel,omitempty"`
	EndTime   *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	StartTime *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	Text      *string `json:"text,omitempty" xml:"text,omitempty"`
}

func (s GetAudioTranscriptResponseBodyResultSentences) String() string {
	return tea.Prettify(s)
}

func (s GetAudioTranscriptResponseBodyResultSentences) GoString() string {
	return s.String()
}

func (s *GetAudioTranscriptResponseBodyResultSentences) SetChannel(v string) *GetAudioTranscriptResponseBodyResultSentences {
	s.Channel = &v
	return s
}

func (s *GetAudioTranscriptResponseBodyResultSentences) SetEndTime(v int64) *GetAudioTranscriptResponseBodyResultSentences {
	s.EndTime = &v
	return s
}

func (s *GetAudioTranscriptResponseBodyResultSentences) SetStartTime(v int64) *GetAudioTranscriptResponseBodyResultSentences {
	s.StartTime = &v
	return s
}

func (s *GetAudioTranscriptResponseBodyResultSentences) SetText(v string) *GetAudioTranscriptResponseBodyResultSentences {
	s.Text = &v
	return s
}

type GetAudioTranscriptResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAudioTranscriptResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAudioTranscriptResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAudioTranscriptResponse) GoString() string {
	return s.String()
}

func (s *GetAudioTranscriptResponse) SetHeaders(v map[string]*string) *GetAudioTranscriptResponse {
	s.Headers = v
	return s
}

func (s *GetAudioTranscriptResponse) SetStatusCode(v int32) *GetAudioTranscriptResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAudioTranscriptResponse) SetBody(v *GetAudioTranscriptResponseBody) *GetAudioTranscriptResponse {
	s.Body = v
	return s
}

type GetCustomerInfoHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetCustomerInfoHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInfoHeaders) GoString() string {
	return s.String()
}

func (s *GetCustomerInfoHeaders) SetCommonHeaders(v map[string]*string) *GetCustomerInfoHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetCustomerInfoHeaders) SetXAcsDingtalkAccessToken(v string) *GetCustomerInfoHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetCustomerInfoRequest struct {
	// This parameter is required.
	CustomerId *string `json:"customerId,omitempty" xml:"customerId,omitempty"`
}

func (s GetCustomerInfoRequest) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInfoRequest) GoString() string {
	return s.String()
}

func (s *GetCustomerInfoRequest) SetCustomerId(v string) *GetCustomerInfoRequest {
	s.CustomerId = &v
	return s
}

type GetCustomerInfoResponseBody struct {
	Result *GetCustomerInfoResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetCustomerInfoResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetCustomerInfoResponseBody) SetResult(v *GetCustomerInfoResponseBodyResult) *GetCustomerInfoResponseBody {
	s.Result = v
	return s
}

type GetCustomerInfoResponseBodyResult struct {
	CreateAt    *string `json:"createAt,omitempty" xml:"createAt,omitempty"`
	Id          *string `json:"id,omitempty" xml:"id,omitempty"`
	Name        *string `json:"name,omitempty" xml:"name,omitempty"`
	OwnerUserId *string `json:"ownerUserId,omitempty" xml:"ownerUserId,omitempty"`
	Phone       *string `json:"phone,omitempty" xml:"phone,omitempty"`
	TeamCode    *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
}

func (s GetCustomerInfoResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInfoResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetCustomerInfoResponseBodyResult) SetCreateAt(v string) *GetCustomerInfoResponseBodyResult {
	s.CreateAt = &v
	return s
}

func (s *GetCustomerInfoResponseBodyResult) SetId(v string) *GetCustomerInfoResponseBodyResult {
	s.Id = &v
	return s
}

func (s *GetCustomerInfoResponseBodyResult) SetName(v string) *GetCustomerInfoResponseBodyResult {
	s.Name = &v
	return s
}

func (s *GetCustomerInfoResponseBodyResult) SetOwnerUserId(v string) *GetCustomerInfoResponseBodyResult {
	s.OwnerUserId = &v
	return s
}

func (s *GetCustomerInfoResponseBodyResult) SetPhone(v string) *GetCustomerInfoResponseBodyResult {
	s.Phone = &v
	return s
}

func (s *GetCustomerInfoResponseBodyResult) SetTeamCode(v string) *GetCustomerInfoResponseBodyResult {
	s.TeamCode = &v
	return s
}

type GetCustomerInfoResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCustomerInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCustomerInfoResponse) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInfoResponse) GoString() string {
	return s.String()
}

func (s *GetCustomerInfoResponse) SetHeaders(v map[string]*string) *GetCustomerInfoResponse {
	s.Headers = v
	return s
}

func (s *GetCustomerInfoResponse) SetStatusCode(v int32) *GetCustomerInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCustomerInfoResponse) SetBody(v *GetCustomerInfoResponseBody) *GetCustomerInfoResponse {
	s.Body = v
	return s
}

type GetCustomerInsightHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetCustomerInsightHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInsightHeaders) GoString() string {
	return s.String()
}

func (s *GetCustomerInsightHeaders) SetCommonHeaders(v map[string]*string) *GetCustomerInsightHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetCustomerInsightHeaders) SetXAcsDingtalkAccessToken(v string) *GetCustomerInsightHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetCustomerInsightRequest struct {
	// This parameter is required.
	CustomerId *string `json:"customerId,omitempty" xml:"customerId,omitempty"`
}

func (s GetCustomerInsightRequest) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInsightRequest) GoString() string {
	return s.String()
}

func (s *GetCustomerInsightRequest) SetCustomerId(v string) *GetCustomerInsightRequest {
	s.CustomerId = &v
	return s
}

type GetCustomerInsightResponseBody struct {
	Result *GetCustomerInsightResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetCustomerInsightResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInsightResponseBody) GoString() string {
	return s.String()
}

func (s *GetCustomerInsightResponseBody) SetResult(v *GetCustomerInsightResponseBodyResult) *GetCustomerInsightResponseBody {
	s.Result = v
	return s
}

type GetCustomerInsightResponseBodyResult struct {
	Intention *GetCustomerInsightResponseBodyResultIntention `json:"intention,omitempty" xml:"intention,omitempty" type:"Struct"`
	Tag       *GetCustomerInsightResponseBodyResultTag       `json:"tag,omitempty" xml:"tag,omitempty" type:"Struct"`
}

func (s GetCustomerInsightResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInsightResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetCustomerInsightResponseBodyResult) SetIntention(v *GetCustomerInsightResponseBodyResultIntention) *GetCustomerInsightResponseBodyResult {
	s.Intention = v
	return s
}

func (s *GetCustomerInsightResponseBodyResult) SetTag(v *GetCustomerInsightResponseBodyResultTag) *GetCustomerInsightResponseBodyResult {
	s.Tag = v
	return s
}

type GetCustomerInsightResponseBodyResultIntention struct {
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	Intention   *string `json:"intention,omitempty" xml:"intention,omitempty"`
}

func (s GetCustomerInsightResponseBodyResultIntention) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInsightResponseBodyResultIntention) GoString() string {
	return s.String()
}

func (s *GetCustomerInsightResponseBodyResultIntention) SetDescription(v string) *GetCustomerInsightResponseBodyResultIntention {
	s.Description = &v
	return s
}

func (s *GetCustomerInsightResponseBodyResultIntention) SetIntention(v string) *GetCustomerInsightResponseBodyResultIntention {
	s.Intention = &v
	return s
}

type GetCustomerInsightResponseBodyResultTag struct {
	AiTag   []*GetCustomerInsightResponseBodyResultTagAiTag   `json:"aiTag,omitempty" xml:"aiTag,omitempty" type:"Repeated"`
	UserTag []*GetCustomerInsightResponseBodyResultTagUserTag `json:"userTag,omitempty" xml:"userTag,omitempty" type:"Repeated"`
}

func (s GetCustomerInsightResponseBodyResultTag) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInsightResponseBodyResultTag) GoString() string {
	return s.String()
}

func (s *GetCustomerInsightResponseBodyResultTag) SetAiTag(v []*GetCustomerInsightResponseBodyResultTagAiTag) *GetCustomerInsightResponseBodyResultTag {
	s.AiTag = v
	return s
}

func (s *GetCustomerInsightResponseBodyResultTag) SetUserTag(v []*GetCustomerInsightResponseBodyResultTagUserTag) *GetCustomerInsightResponseBodyResultTag {
	s.UserTag = v
	return s
}

type GetCustomerInsightResponseBodyResultTagAiTag struct {
	Code  *string `json:"code,omitempty" xml:"code,omitempty"`
	Name  *string `json:"name,omitempty" xml:"name,omitempty"`
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s GetCustomerInsightResponseBodyResultTagAiTag) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInsightResponseBodyResultTagAiTag) GoString() string {
	return s.String()
}

func (s *GetCustomerInsightResponseBodyResultTagAiTag) SetCode(v string) *GetCustomerInsightResponseBodyResultTagAiTag {
	s.Code = &v
	return s
}

func (s *GetCustomerInsightResponseBodyResultTagAiTag) SetName(v string) *GetCustomerInsightResponseBodyResultTagAiTag {
	s.Name = &v
	return s
}

func (s *GetCustomerInsightResponseBodyResultTagAiTag) SetValue(v string) *GetCustomerInsightResponseBodyResultTagAiTag {
	s.Value = &v
	return s
}

type GetCustomerInsightResponseBodyResultTagUserTag struct {
	Code  *string `json:"code,omitempty" xml:"code,omitempty"`
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s GetCustomerInsightResponseBodyResultTagUserTag) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInsightResponseBodyResultTagUserTag) GoString() string {
	return s.String()
}

func (s *GetCustomerInsightResponseBodyResultTagUserTag) SetCode(v string) *GetCustomerInsightResponseBodyResultTagUserTag {
	s.Code = &v
	return s
}

func (s *GetCustomerInsightResponseBodyResultTagUserTag) SetValue(v string) *GetCustomerInsightResponseBodyResultTagUserTag {
	s.Value = &v
	return s
}

type GetCustomerInsightResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCustomerInsightResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCustomerInsightResponse) String() string {
	return tea.Prettify(s)
}

func (s GetCustomerInsightResponse) GoString() string {
	return s.String()
}

func (s *GetCustomerInsightResponse) SetHeaders(v map[string]*string) *GetCustomerInsightResponse {
	s.Headers = v
	return s
}

func (s *GetCustomerInsightResponse) SetStatusCode(v int32) *GetCustomerInsightResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCustomerInsightResponse) SetBody(v *GetCustomerInsightResponseBody) *GetCustomerInsightResponse {
	s.Body = v
	return s
}

type GetKanjianDeviceHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetKanjianDeviceHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianDeviceHeaders) GoString() string {
	return s.String()
}

func (s *GetKanjianDeviceHeaders) SetCommonHeaders(v map[string]*string) *GetKanjianDeviceHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetKanjianDeviceHeaders) SetXAcsDingtalkAccessToken(v string) *GetKanjianDeviceHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetKanjianDeviceRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// BV0000000001
	DeviceSn *string `json:"deviceSn,omitempty" xml:"deviceSn,omitempty"`
}

func (s GetKanjianDeviceRequest) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianDeviceRequest) GoString() string {
	return s.String()
}

func (s *GetKanjianDeviceRequest) SetDeviceSn(v string) *GetKanjianDeviceRequest {
	s.DeviceSn = &v
	return s
}

type GetKanjianDeviceResponseBody struct {
	Result *GetKanjianDeviceResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetKanjianDeviceResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianDeviceResponseBody) GoString() string {
	return s.String()
}

func (s *GetKanjianDeviceResponseBody) SetResult(v *GetKanjianDeviceResponseBodyResult) *GetKanjianDeviceResponseBody {
	s.Result = v
	return s
}

type GetKanjianDeviceResponseBodyResult struct {
	// example:
	//
	// 80
	BatteryLevel *int64 `json:"batteryLevel,omitempty" xml:"batteryLevel,omitempty"`
	// example:
	//
	// BOUND
	BindStatus   *string `json:"bindStatus,omitempty" xml:"bindStatus,omitempty"`
	ChargeStatus *bool   `json:"chargeStatus,omitempty" xml:"chargeStatus,omitempty"`
	// example:
	//
	// OPEN
	CoverStatus *string `json:"coverStatus,omitempty" xml:"coverStatus,omitempty"`
	// example:
	//
	// store-front
	DeviceName *string `json:"deviceName,omitempty" xml:"deviceName,omitempty"`
	// example:
	//
	// BV0000000001
	DeviceSn *string `json:"deviceSn,omitempty" xml:"deviceSn,omitempty"`
	// example:
	//
	// 1.0.0
	FirmwareVersion *string `json:"firmwareVersion,omitempty" xml:"firmwareVersion,omitempty"`
	// example:
	//
	// ONLINE
	OnlineStatus *string `json:"onlineStatus,omitempty" xml:"onlineStatus,omitempty"`
	// example:
	//
	// 1760000000000
	RecordingStartTimeMs *int64 `json:"recordingStartTimeMs,omitempty" xml:"recordingStartTimeMs,omitempty"`
	// example:
	//
	// 0
	SignalStrength *int64 `json:"signalStrength,omitempty" xml:"signalStrength,omitempty"`
	// example:
	//
	// 32768
	StorageFreeMb *int64 `json:"storageFreeMb,omitempty" xml:"storageFreeMb,omitempty"`
	// example:
	//
	// 65536
	StorageTotalMb *int64 `json:"storageTotalMb,omitempty" xml:"storageTotalMb,omitempty"`
	// example:
	//
	// IDLE
	WorkStatus *string `json:"workStatus,omitempty" xml:"workStatus,omitempty"`
}

func (s GetKanjianDeviceResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianDeviceResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetKanjianDeviceResponseBodyResult) SetBatteryLevel(v int64) *GetKanjianDeviceResponseBodyResult {
	s.BatteryLevel = &v
	return s
}

func (s *GetKanjianDeviceResponseBodyResult) SetBindStatus(v string) *GetKanjianDeviceResponseBodyResult {
	s.BindStatus = &v
	return s
}

func (s *GetKanjianDeviceResponseBodyResult) SetChargeStatus(v bool) *GetKanjianDeviceResponseBodyResult {
	s.ChargeStatus = &v
	return s
}

func (s *GetKanjianDeviceResponseBodyResult) SetCoverStatus(v string) *GetKanjianDeviceResponseBodyResult {
	s.CoverStatus = &v
	return s
}

func (s *GetKanjianDeviceResponseBodyResult) SetDeviceName(v string) *GetKanjianDeviceResponseBodyResult {
	s.DeviceName = &v
	return s
}

func (s *GetKanjianDeviceResponseBodyResult) SetDeviceSn(v string) *GetKanjianDeviceResponseBodyResult {
	s.DeviceSn = &v
	return s
}

func (s *GetKanjianDeviceResponseBodyResult) SetFirmwareVersion(v string) *GetKanjianDeviceResponseBodyResult {
	s.FirmwareVersion = &v
	return s
}

func (s *GetKanjianDeviceResponseBodyResult) SetOnlineStatus(v string) *GetKanjianDeviceResponseBodyResult {
	s.OnlineStatus = &v
	return s
}

func (s *GetKanjianDeviceResponseBodyResult) SetRecordingStartTimeMs(v int64) *GetKanjianDeviceResponseBodyResult {
	s.RecordingStartTimeMs = &v
	return s
}

func (s *GetKanjianDeviceResponseBodyResult) SetSignalStrength(v int64) *GetKanjianDeviceResponseBodyResult {
	s.SignalStrength = &v
	return s
}

func (s *GetKanjianDeviceResponseBodyResult) SetStorageFreeMb(v int64) *GetKanjianDeviceResponseBodyResult {
	s.StorageFreeMb = &v
	return s
}

func (s *GetKanjianDeviceResponseBodyResult) SetStorageTotalMb(v int64) *GetKanjianDeviceResponseBodyResult {
	s.StorageTotalMb = &v
	return s
}

func (s *GetKanjianDeviceResponseBodyResult) SetWorkStatus(v string) *GetKanjianDeviceResponseBodyResult {
	s.WorkStatus = &v
	return s
}

type GetKanjianDeviceResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetKanjianDeviceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetKanjianDeviceResponse) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianDeviceResponse) GoString() string {
	return s.String()
}

func (s *GetKanjianDeviceResponse) SetHeaders(v map[string]*string) *GetKanjianDeviceResponse {
	s.Headers = v
	return s
}

func (s *GetKanjianDeviceResponse) SetStatusCode(v int32) *GetKanjianDeviceResponse {
	s.StatusCode = &v
	return s
}

func (s *GetKanjianDeviceResponse) SetBody(v *GetKanjianDeviceResponseBody) *GetKanjianDeviceResponse {
	s.Body = v
	return s
}

type GetKanjianRecordHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetKanjianRecordHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianRecordHeaders) GoString() string {
	return s.String()
}

func (s *GetKanjianRecordHeaders) SetCommonHeaders(v map[string]*string) *GetKanjianRecordHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetKanjianRecordHeaders) SetXAcsDingtalkAccessToken(v string) *GetKanjianRecordHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetKanjianRecordRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// record0001
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
}

func (s GetKanjianRecordRequest) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianRecordRequest) GoString() string {
	return s.String()
}

func (s *GetKanjianRecordRequest) SetRecordId(v string) *GetKanjianRecordRequest {
	s.RecordId = &v
	return s
}

type GetKanjianRecordResponseBody struct {
	Result *GetKanjianRecordResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetKanjianRecordResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianRecordResponseBody) GoString() string {
	return s.String()
}

func (s *GetKanjianRecordResponseBody) SetResult(v *GetKanjianRecordResponseBodyResult) *GetKanjianRecordResponseBody {
	s.Result = v
	return s
}

type GetKanjianRecordResponseBodyResult struct {
	// example:
	//
	// store is clean
	AiDescription *string `json:"aiDescription,omitempty" xml:"aiDescription,omitempty"`
	// example:
	//
	// clip-001
	BizId *string `json:"bizId,omitempty" xml:"bizId,omitempty"`
	// example:
	//
	// BV0000000001
	DeviceSn *string `json:"deviceSn,omitempty" xml:"deviceSn,omitempty"`
	// example:
	//
	// 600000
	Duration *int64 `json:"duration,omitempty" xml:"duration,omitempty"`
	// example:
	//
	// 1760000600000
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// example:
	//
	// exec0001
	ExecutionId *string                                     `json:"executionId,omitempty" xml:"executionId,omitempty"`
	Fields      []*GetKanjianRecordResponseBodyResultFields `json:"fields,omitempty" xml:"fields,omitempty" type:"Repeated"`
	// example:
	//
	// task0001
	MainTaskId *string `json:"mainTaskId,omitempty" xml:"mainTaskId,omitempty"`
	// example:
	//
	// daily-check
	MainTaskTitle *string `json:"mainTaskTitle,omitempty" xml:"mainTaskTitle,omitempty"`
	// example:
	//
	// https://example.com/media.mp4
	MediaUrl *string `json:"mediaUrl,omitempty" xml:"mediaUrl,omitempty"`
	// example:
	//
	// URL_EXPIRED
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// example:
	//
	// record0001
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
	// example:
	//
	// summarize issues
	ReportContent *string `json:"reportContent,omitempty" xml:"reportContent,omitempty"`
	// example:
	//
	// dingtalk_bv
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// example:
	//
	// 1760000000000
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// example:
	//
	// aiSummaried
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// example:
	//
	// store check passed
	Summary *string `json:"summary,omitempty" xml:"summary,omitempty"`
	// example:
	//
	// https://example.com/thumb.jpg
	ThumbnailUrl *string `json:"thumbnailUrl,omitempty" xml:"thumbnailUrl,omitempty"`
	// example:
	//
	// store-check
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// example:
	//
	// 100
	UploadProgress *int64 `json:"uploadProgress,omitempty" xml:"uploadProgress,omitempty"`
	// example:
	//
	// 1
	VersionNo *int64 `json:"versionNo,omitempty" xml:"versionNo,omitempty"`
}

func (s GetKanjianRecordResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianRecordResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetKanjianRecordResponseBodyResult) SetAiDescription(v string) *GetKanjianRecordResponseBodyResult {
	s.AiDescription = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetBizId(v string) *GetKanjianRecordResponseBodyResult {
	s.BizId = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetDeviceSn(v string) *GetKanjianRecordResponseBodyResult {
	s.DeviceSn = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetDuration(v int64) *GetKanjianRecordResponseBodyResult {
	s.Duration = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetEndTime(v int64) *GetKanjianRecordResponseBodyResult {
	s.EndTime = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetExecutionId(v string) *GetKanjianRecordResponseBodyResult {
	s.ExecutionId = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetFields(v []*GetKanjianRecordResponseBodyResultFields) *GetKanjianRecordResponseBodyResult {
	s.Fields = v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetMainTaskId(v string) *GetKanjianRecordResponseBodyResult {
	s.MainTaskId = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetMainTaskTitle(v string) *GetKanjianRecordResponseBodyResult {
	s.MainTaskTitle = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetMediaUrl(v string) *GetKanjianRecordResponseBodyResult {
	s.MediaUrl = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetReason(v string) *GetKanjianRecordResponseBodyResult {
	s.Reason = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetRecordId(v string) *GetKanjianRecordResponseBodyResult {
	s.RecordId = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetReportContent(v string) *GetKanjianRecordResponseBodyResult {
	s.ReportContent = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetSource(v string) *GetKanjianRecordResponseBodyResult {
	s.Source = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetStartTime(v int64) *GetKanjianRecordResponseBodyResult {
	s.StartTime = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetStatus(v string) *GetKanjianRecordResponseBodyResult {
	s.Status = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetSummary(v string) *GetKanjianRecordResponseBodyResult {
	s.Summary = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetThumbnailUrl(v string) *GetKanjianRecordResponseBodyResult {
	s.ThumbnailUrl = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetTitle(v string) *GetKanjianRecordResponseBodyResult {
	s.Title = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetUploadProgress(v int64) *GetKanjianRecordResponseBodyResult {
	s.UploadProgress = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResult) SetVersionNo(v int64) *GetKanjianRecordResponseBodyResult {
	s.VersionNo = &v
	return s
}

type GetKanjianRecordResponseBodyResultFields struct {
	// example:
	//
	// f1
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// example:
	//
	// 迎宾情况
	Label       *string `json:"label,omitempty" xml:"label,omitempty"`
	ListVisible *bool   `json:"listVisible,omitempty" xml:"listVisible,omitempty"`
	// example:
	//
	// FILLED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// example:
	//
	// single_select
	Type  *string     `json:"type,omitempty" xml:"type,omitempty"`
	Value interface{} `json:"value,omitempty" xml:"value,omitempty"`
}

func (s GetKanjianRecordResponseBodyResultFields) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianRecordResponseBodyResultFields) GoString() string {
	return s.String()
}

func (s *GetKanjianRecordResponseBodyResultFields) SetId(v string) *GetKanjianRecordResponseBodyResultFields {
	s.Id = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResultFields) SetLabel(v string) *GetKanjianRecordResponseBodyResultFields {
	s.Label = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResultFields) SetListVisible(v bool) *GetKanjianRecordResponseBodyResultFields {
	s.ListVisible = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResultFields) SetStatus(v string) *GetKanjianRecordResponseBodyResultFields {
	s.Status = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResultFields) SetType(v string) *GetKanjianRecordResponseBodyResultFields {
	s.Type = &v
	return s
}

func (s *GetKanjianRecordResponseBodyResultFields) SetValue(v interface{}) *GetKanjianRecordResponseBodyResultFields {
	s.Value = v
	return s
}

type GetKanjianRecordResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetKanjianRecordResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetKanjianRecordResponse) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianRecordResponse) GoString() string {
	return s.String()
}

func (s *GetKanjianRecordResponse) SetHeaders(v map[string]*string) *GetKanjianRecordResponse {
	s.Headers = v
	return s
}

func (s *GetKanjianRecordResponse) SetStatusCode(v int32) *GetKanjianRecordResponse {
	s.StatusCode = &v
	return s
}

func (s *GetKanjianRecordResponse) SetBody(v *GetKanjianRecordResponseBody) *GetKanjianRecordResponse {
	s.Body = v
	return s
}

type GetKanjianTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetKanjianTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianTaskHeaders) GoString() string {
	return s.String()
}

func (s *GetKanjianTaskHeaders) SetCommonHeaders(v map[string]*string) *GetKanjianTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetKanjianTaskHeaders) SetXAcsDingtalkAccessToken(v string) *GetKanjianTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetKanjianTaskRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// task0001
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s GetKanjianTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianTaskRequest) GoString() string {
	return s.String()
}

func (s *GetKanjianTaskRequest) SetTaskId(v string) *GetKanjianTaskRequest {
	s.TaskId = &v
	return s
}

type GetKanjianTaskResponseBody struct {
	Result *GetKanjianTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetKanjianTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianTaskResponseBody) GoString() string {
	return s.String()
}

func (s *GetKanjianTaskResponseBody) SetResult(v *GetKanjianTaskResponseBodyResult) *GetKanjianTaskResponseBody {
	s.Result = v
	return s
}

type GetKanjianTaskResponseBodyResult struct {
	AdminUserIds []*string `json:"adminUserIds,omitempty" xml:"adminUserIds,omitempty" type:"Repeated"`
	// example:
	//
	// manager1234
	CreatorUserId *string `json:"creatorUserId,omitempty" xml:"creatorUserId,omitempty"`
	// example:
	//
	// check shelf and price tags
	Description     *string   `json:"description,omitempty" xml:"description,omitempty"`
	ExecutorUserIds []*string `json:"executorUserIds,omitempty" xml:"executorUserIds,omitempty" type:"Repeated"`
	// example:
	//
	// 1760000000000
	GmtCreation *int64 `json:"gmtCreation,omitempty" xml:"gmtCreation,omitempty"`
	// example:
	//
	// 1760000060000
	GmtModification *int64 `json:"gmtModification,omitempty" xml:"gmtModification,omitempty"`
	// example:
	//
	// daily-check
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// example:
	//
	// summarize issues
	ReportContent *string                                         `json:"reportContent,omitempty" xml:"reportContent,omitempty"`
	ReportFields  []*GetKanjianTaskResponseBodyResultReportFields `json:"reportFields,omitempty" xml:"reportFields,omitempty" type:"Repeated"`
	// example:
	//
	// RUNNING
	Status   *string                                     `json:"status,omitempty" xml:"status,omitempty"`
	SubTasks []*GetKanjianTaskResponseBodyResultSubTasks `json:"subTasks,omitempty" xml:"subTasks,omitempty" type:"Repeated"`
	// example:
	//
	// task0001
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s GetKanjianTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetKanjianTaskResponseBodyResult) SetAdminUserIds(v []*string) *GetKanjianTaskResponseBodyResult {
	s.AdminUserIds = v
	return s
}

func (s *GetKanjianTaskResponseBodyResult) SetCreatorUserId(v string) *GetKanjianTaskResponseBodyResult {
	s.CreatorUserId = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResult) SetDescription(v string) *GetKanjianTaskResponseBodyResult {
	s.Description = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResult) SetExecutorUserIds(v []*string) *GetKanjianTaskResponseBodyResult {
	s.ExecutorUserIds = v
	return s
}

func (s *GetKanjianTaskResponseBodyResult) SetGmtCreation(v int64) *GetKanjianTaskResponseBodyResult {
	s.GmtCreation = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResult) SetGmtModification(v int64) *GetKanjianTaskResponseBodyResult {
	s.GmtModification = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResult) SetName(v string) *GetKanjianTaskResponseBodyResult {
	s.Name = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResult) SetReportContent(v string) *GetKanjianTaskResponseBodyResult {
	s.ReportContent = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResult) SetReportFields(v []*GetKanjianTaskResponseBodyResultReportFields) *GetKanjianTaskResponseBodyResult {
	s.ReportFields = v
	return s
}

func (s *GetKanjianTaskResponseBodyResult) SetStatus(v string) *GetKanjianTaskResponseBodyResult {
	s.Status = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResult) SetSubTasks(v []*GetKanjianTaskResponseBodyResultSubTasks) *GetKanjianTaskResponseBodyResult {
	s.SubTasks = v
	return s
}

func (s *GetKanjianTaskResponseBodyResult) SetTaskId(v string) *GetKanjianTaskResponseBodyResult {
	s.TaskId = &v
	return s
}

type GetKanjianTaskResponseBodyResultReportFields struct {
	// example:
	//
	// f2
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// example:
	//
	// 迎宾情况
	Label       *string                                                `json:"label,omitempty" xml:"label,omitempty"`
	ListVisible *bool                                                  `json:"listVisible,omitempty" xml:"listVisible,omitempty"`
	Options     []*GetKanjianTaskResponseBodyResultReportFieldsOptions `json:"options,omitempty" xml:"options,omitempty" type:"Repeated"`
	// example:
	//
	// 是否对每位进店顾客打招呼
	Requirement *string `json:"requirement,omitempty" xml:"requirement,omitempty"`
	// example:
	//
	// single_select
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetKanjianTaskResponseBodyResultReportFields) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianTaskResponseBodyResultReportFields) GoString() string {
	return s.String()
}

func (s *GetKanjianTaskResponseBodyResultReportFields) SetId(v string) *GetKanjianTaskResponseBodyResultReportFields {
	s.Id = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResultReportFields) SetLabel(v string) *GetKanjianTaskResponseBodyResultReportFields {
	s.Label = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResultReportFields) SetListVisible(v bool) *GetKanjianTaskResponseBodyResultReportFields {
	s.ListVisible = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResultReportFields) SetOptions(v []*GetKanjianTaskResponseBodyResultReportFieldsOptions) *GetKanjianTaskResponseBodyResultReportFields {
	s.Options = v
	return s
}

func (s *GetKanjianTaskResponseBodyResultReportFields) SetRequirement(v string) *GetKanjianTaskResponseBodyResultReportFields {
	s.Requirement = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResultReportFields) SetType(v string) *GetKanjianTaskResponseBodyResultReportFields {
	s.Type = &v
	return s
}

type GetKanjianTaskResponseBodyResultReportFieldsOptions struct {
	// example:
	//
	// 每位顾客进店都有打招呼
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// example:
	//
	// 已迎宾
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetKanjianTaskResponseBodyResultReportFieldsOptions) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianTaskResponseBodyResultReportFieldsOptions) GoString() string {
	return s.String()
}

func (s *GetKanjianTaskResponseBodyResultReportFieldsOptions) SetDescription(v string) *GetKanjianTaskResponseBodyResultReportFieldsOptions {
	s.Description = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResultReportFieldsOptions) SetName(v string) *GetKanjianTaskResponseBodyResultReportFieldsOptions {
	s.Name = &v
	return s
}

type GetKanjianTaskResponseBodyResultSubTasks struct {
	// example:
	//
	// is the shelf tidy
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// example:
	//
	// shelf-check
	Name    *string   `json:"name,omitempty" xml:"name,omitempty"`
	Options []*string `json:"options,omitempty" xml:"options,omitempty" type:"Repeated"`
	// example:
	//
	// item0001
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// example:
	//
	// judge
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetKanjianTaskResponseBodyResultSubTasks) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianTaskResponseBodyResultSubTasks) GoString() string {
	return s.String()
}

func (s *GetKanjianTaskResponseBodyResultSubTasks) SetInstruction(v string) *GetKanjianTaskResponseBodyResultSubTasks {
	s.Instruction = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResultSubTasks) SetName(v string) *GetKanjianTaskResponseBodyResultSubTasks {
	s.Name = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResultSubTasks) SetOptions(v []*string) *GetKanjianTaskResponseBodyResultSubTasks {
	s.Options = v
	return s
}

func (s *GetKanjianTaskResponseBodyResultSubTasks) SetTaskId(v string) *GetKanjianTaskResponseBodyResultSubTasks {
	s.TaskId = &v
	return s
}

func (s *GetKanjianTaskResponseBodyResultSubTasks) SetType(v string) *GetKanjianTaskResponseBodyResultSubTasks {
	s.Type = &v
	return s
}

type GetKanjianTaskResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetKanjianTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetKanjianTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s GetKanjianTaskResponse) GoString() string {
	return s.String()
}

func (s *GetKanjianTaskResponse) SetHeaders(v map[string]*string) *GetKanjianTaskResponse {
	s.Headers = v
	return s
}

func (s *GetKanjianTaskResponse) SetStatusCode(v int32) *GetKanjianTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *GetKanjianTaskResponse) SetBody(v *GetKanjianTaskResponseBody) *GetKanjianTaskResponse {
	s.Body = v
	return s
}

type GetRecordingScheduleHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetRecordingScheduleHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetRecordingScheduleHeaders) GoString() string {
	return s.String()
}

func (s *GetRecordingScheduleHeaders) SetCommonHeaders(v map[string]*string) *GetRecordingScheduleHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetRecordingScheduleHeaders) SetXAcsDingtalkAccessToken(v string) *GetRecordingScheduleHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetRecordingScheduleRequest struct {
}

func (s GetRecordingScheduleRequest) String() string {
	return tea.Prettify(s)
}

func (s GetRecordingScheduleRequest) GoString() string {
	return s.String()
}

type GetRecordingScheduleResponseBody struct {
	Result *GetRecordingScheduleResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetRecordingScheduleResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetRecordingScheduleResponseBody) GoString() string {
	return s.String()
}

func (s *GetRecordingScheduleResponseBody) SetResult(v *GetRecordingScheduleResponseBodyResult) *GetRecordingScheduleResponseBody {
	s.Result = v
	return s
}

type GetRecordingScheduleResponseBodyResult struct {
	BusinessOrder *string `json:"businessOrder,omitempty" xml:"businessOrder,omitempty"`
	EndTime       *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	Sn            *string `json:"sn,omitempty" xml:"sn,omitempty"`
	StartTime     *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	Status        *int32  `json:"status,omitempty" xml:"status,omitempty"`
	TaskId        *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s GetRecordingScheduleResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetRecordingScheduleResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetRecordingScheduleResponseBodyResult) SetBusinessOrder(v string) *GetRecordingScheduleResponseBodyResult {
	s.BusinessOrder = &v
	return s
}

func (s *GetRecordingScheduleResponseBodyResult) SetEndTime(v int64) *GetRecordingScheduleResponseBodyResult {
	s.EndTime = &v
	return s
}

func (s *GetRecordingScheduleResponseBodyResult) SetSn(v string) *GetRecordingScheduleResponseBodyResult {
	s.Sn = &v
	return s
}

func (s *GetRecordingScheduleResponseBodyResult) SetStartTime(v int64) *GetRecordingScheduleResponseBodyResult {
	s.StartTime = &v
	return s
}

func (s *GetRecordingScheduleResponseBodyResult) SetStatus(v int32) *GetRecordingScheduleResponseBodyResult {
	s.Status = &v
	return s
}

func (s *GetRecordingScheduleResponseBodyResult) SetTaskId(v string) *GetRecordingScheduleResponseBodyResult {
	s.TaskId = &v
	return s
}

type GetRecordingScheduleResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetRecordingScheduleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetRecordingScheduleResponse) String() string {
	return tea.Prettify(s)
}

func (s GetRecordingScheduleResponse) GoString() string {
	return s.String()
}

func (s *GetRecordingScheduleResponse) SetHeaders(v map[string]*string) *GetRecordingScheduleResponse {
	s.Headers = v
	return s
}

func (s *GetRecordingScheduleResponse) SetStatusCode(v int32) *GetRecordingScheduleResponse {
	s.StatusCode = &v
	return s
}

func (s *GetRecordingScheduleResponse) SetBody(v *GetRecordingScheduleResponseBody) *GetRecordingScheduleResponse {
	s.Body = v
	return s
}

type GetServiceChapterSummaryHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetServiceChapterSummaryHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChapterSummaryHeaders) GoString() string {
	return s.String()
}

func (s *GetServiceChapterSummaryHeaders) SetCommonHeaders(v map[string]*string) *GetServiceChapterSummaryHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetServiceChapterSummaryHeaders) SetXAcsDingtalkAccessToken(v string) *GetServiceChapterSummaryHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetServiceChapterSummaryRequest struct {
	// This parameter is required.
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
}

func (s GetServiceChapterSummaryRequest) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChapterSummaryRequest) GoString() string {
	return s.String()
}

func (s *GetServiceChapterSummaryRequest) SetRecordId(v string) *GetServiceChapterSummaryRequest {
	s.RecordId = &v
	return s
}

type GetServiceChapterSummaryResponseBody struct {
	NextToken  *string                                       `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	Result     []*GetServiceChapterSummaryResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
	TotalCount *int32                                        `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s GetServiceChapterSummaryResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChapterSummaryResponseBody) GoString() string {
	return s.String()
}

func (s *GetServiceChapterSummaryResponseBody) SetNextToken(v string) *GetServiceChapterSummaryResponseBody {
	s.NextToken = &v
	return s
}

func (s *GetServiceChapterSummaryResponseBody) SetResult(v []*GetServiceChapterSummaryResponseBodyResult) *GetServiceChapterSummaryResponseBody {
	s.Result = v
	return s
}

func (s *GetServiceChapterSummaryResponseBody) SetTotalCount(v int32) *GetServiceChapterSummaryResponseBody {
	s.TotalCount = &v
	return s
}

type GetServiceChapterSummaryResponseBodyResult struct {
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	Name    *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetServiceChapterSummaryResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChapterSummaryResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetServiceChapterSummaryResponseBodyResult) SetContent(v string) *GetServiceChapterSummaryResponseBodyResult {
	s.Content = &v
	return s
}

func (s *GetServiceChapterSummaryResponseBodyResult) SetName(v string) *GetServiceChapterSummaryResponseBodyResult {
	s.Name = &v
	return s
}

type GetServiceChapterSummaryResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetServiceChapterSummaryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetServiceChapterSummaryResponse) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChapterSummaryResponse) GoString() string {
	return s.String()
}

func (s *GetServiceChapterSummaryResponse) SetHeaders(v map[string]*string) *GetServiceChapterSummaryResponse {
	s.Headers = v
	return s
}

func (s *GetServiceChapterSummaryResponse) SetStatusCode(v int32) *GetServiceChapterSummaryResponse {
	s.StatusCode = &v
	return s
}

func (s *GetServiceChapterSummaryResponse) SetBody(v *GetServiceChapterSummaryResponseBody) *GetServiceChapterSummaryResponse {
	s.Body = v
	return s
}

type GetServiceChatSummaryHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetServiceChatSummaryHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChatSummaryHeaders) GoString() string {
	return s.String()
}

func (s *GetServiceChatSummaryHeaders) SetCommonHeaders(v map[string]*string) *GetServiceChatSummaryHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetServiceChatSummaryHeaders) SetXAcsDingtalkAccessToken(v string) *GetServiceChatSummaryHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetServiceChatSummaryRequest struct {
	// This parameter is required.
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
}

func (s GetServiceChatSummaryRequest) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChatSummaryRequest) GoString() string {
	return s.String()
}

func (s *GetServiceChatSummaryRequest) SetRecordId(v string) *GetServiceChatSummaryRequest {
	s.RecordId = &v
	return s
}

type GetServiceChatSummaryResponseBody struct {
	Result *GetServiceChatSummaryResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetServiceChatSummaryResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChatSummaryResponseBody) GoString() string {
	return s.String()
}

func (s *GetServiceChatSummaryResponseBody) SetResult(v *GetServiceChatSummaryResponseBodyResult) *GetServiceChatSummaryResponseBody {
	s.Result = v
	return s
}

type GetServiceChatSummaryResponseBodyResult struct {
	Basic   []*GetServiceChatSummaryResponseBodyResultBasic   `json:"basic,omitempty" xml:"basic,omitempty" type:"Repeated"`
	Product []*GetServiceChatSummaryResponseBodyResultProduct `json:"product,omitempty" xml:"product,omitempty" type:"Repeated"`
}

func (s GetServiceChatSummaryResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChatSummaryResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetServiceChatSummaryResponseBodyResult) SetBasic(v []*GetServiceChatSummaryResponseBodyResultBasic) *GetServiceChatSummaryResponseBodyResult {
	s.Basic = v
	return s
}

func (s *GetServiceChatSummaryResponseBodyResult) SetProduct(v []*GetServiceChatSummaryResponseBodyResultProduct) *GetServiceChatSummaryResponseBodyResult {
	s.Product = v
	return s
}

type GetServiceChatSummaryResponseBodyResultBasic struct {
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	Name    *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetServiceChatSummaryResponseBodyResultBasic) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChatSummaryResponseBodyResultBasic) GoString() string {
	return s.String()
}

func (s *GetServiceChatSummaryResponseBodyResultBasic) SetContent(v string) *GetServiceChatSummaryResponseBodyResultBasic {
	s.Content = &v
	return s
}

func (s *GetServiceChatSummaryResponseBodyResultBasic) SetName(v string) *GetServiceChatSummaryResponseBodyResultBasic {
	s.Name = &v
	return s
}

type GetServiceChatSummaryResponseBodyResultProduct struct {
	ItemList []*GetServiceChatSummaryResponseBodyResultProductItemList `json:"itemList,omitempty" xml:"itemList,omitempty" type:"Repeated"`
	Product  *string                                                   `json:"product,omitempty" xml:"product,omitempty"`
}

func (s GetServiceChatSummaryResponseBodyResultProduct) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChatSummaryResponseBodyResultProduct) GoString() string {
	return s.String()
}

func (s *GetServiceChatSummaryResponseBodyResultProduct) SetItemList(v []*GetServiceChatSummaryResponseBodyResultProductItemList) *GetServiceChatSummaryResponseBodyResultProduct {
	s.ItemList = v
	return s
}

func (s *GetServiceChatSummaryResponseBodyResultProduct) SetProduct(v string) *GetServiceChatSummaryResponseBodyResultProduct {
	s.Product = &v
	return s
}

type GetServiceChatSummaryResponseBodyResultProductItemList struct {
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	Name    *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetServiceChatSummaryResponseBodyResultProductItemList) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChatSummaryResponseBodyResultProductItemList) GoString() string {
	return s.String()
}

func (s *GetServiceChatSummaryResponseBodyResultProductItemList) SetContent(v string) *GetServiceChatSummaryResponseBodyResultProductItemList {
	s.Content = &v
	return s
}

func (s *GetServiceChatSummaryResponseBodyResultProductItemList) SetName(v string) *GetServiceChatSummaryResponseBodyResultProductItemList {
	s.Name = &v
	return s
}

type GetServiceChatSummaryResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetServiceChatSummaryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetServiceChatSummaryResponse) String() string {
	return tea.Prettify(s)
}

func (s GetServiceChatSummaryResponse) GoString() string {
	return s.String()
}

func (s *GetServiceChatSummaryResponse) SetHeaders(v map[string]*string) *GetServiceChatSummaryResponse {
	s.Headers = v
	return s
}

func (s *GetServiceChatSummaryResponse) SetStatusCode(v int32) *GetServiceChatSummaryResponse {
	s.StatusCode = &v
	return s
}

func (s *GetServiceChatSummaryResponse) SetBody(v *GetServiceChatSummaryResponseBody) *GetServiceChatSummaryResponse {
	s.Body = v
	return s
}

type GetServiceQualityInspectionHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetServiceQualityInspectionHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetServiceQualityInspectionHeaders) GoString() string {
	return s.String()
}

func (s *GetServiceQualityInspectionHeaders) SetCommonHeaders(v map[string]*string) *GetServiceQualityInspectionHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetServiceQualityInspectionHeaders) SetXAcsDingtalkAccessToken(v string) *GetServiceQualityInspectionHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetServiceQualityInspectionRequest struct {
	// This parameter is required.
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
}

func (s GetServiceQualityInspectionRequest) String() string {
	return tea.Prettify(s)
}

func (s GetServiceQualityInspectionRequest) GoString() string {
	return s.String()
}

func (s *GetServiceQualityInspectionRequest) SetRecordId(v string) *GetServiceQualityInspectionRequest {
	s.RecordId = &v
	return s
}

type GetServiceQualityInspectionResponseBody struct {
	Result *GetServiceQualityInspectionResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetServiceQualityInspectionResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetServiceQualityInspectionResponseBody) GoString() string {
	return s.String()
}

func (s *GetServiceQualityInspectionResponseBody) SetResult(v *GetServiceQualityInspectionResponseBodyResult) *GetServiceQualityInspectionResponseBody {
	s.Result = v
	return s
}

type GetServiceQualityInspectionResponseBodyResult struct {
	GroupList []*GetServiceQualityInspectionResponseBodyResultGroupList `json:"groupList,omitempty" xml:"groupList,omitempty" type:"Repeated"`
	Score     *int32                                                    `json:"score,omitempty" xml:"score,omitempty"`
	Summary   *string                                                   `json:"summary,omitempty" xml:"summary,omitempty"`
}

func (s GetServiceQualityInspectionResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetServiceQualityInspectionResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetServiceQualityInspectionResponseBodyResult) SetGroupList(v []*GetServiceQualityInspectionResponseBodyResultGroupList) *GetServiceQualityInspectionResponseBodyResult {
	s.GroupList = v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResult) SetScore(v int32) *GetServiceQualityInspectionResponseBodyResult {
	s.Score = &v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResult) SetSummary(v string) *GetServiceQualityInspectionResponseBodyResult {
	s.Summary = &v
	return s
}

type GetServiceQualityInspectionResponseBodyResultGroupList struct {
	DecimalScore *float64                                                          `json:"decimalScore,omitempty" xml:"decimalScore,omitempty"`
	ItemList     []*GetServiceQualityInspectionResponseBodyResultGroupListItemList `json:"itemList,omitempty" xml:"itemList,omitempty" type:"Repeated"`
	Name         *string                                                           `json:"name,omitempty" xml:"name,omitempty"`
	Score        *int32                                                            `json:"score,omitempty" xml:"score,omitempty"`
}

func (s GetServiceQualityInspectionResponseBodyResultGroupList) String() string {
	return tea.Prettify(s)
}

func (s GetServiceQualityInspectionResponseBodyResultGroupList) GoString() string {
	return s.String()
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupList) SetDecimalScore(v float64) *GetServiceQualityInspectionResponseBodyResultGroupList {
	s.DecimalScore = &v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupList) SetItemList(v []*GetServiceQualityInspectionResponseBodyResultGroupListItemList) *GetServiceQualityInspectionResponseBodyResultGroupList {
	s.ItemList = v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupList) SetName(v string) *GetServiceQualityInspectionResponseBodyResultGroupList {
	s.Name = &v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupList) SetScore(v int32) *GetServiceQualityInspectionResponseBodyResultGroupList {
	s.Score = &v
	return s
}

type GetServiceQualityInspectionResponseBodyResultGroupListItemList struct {
	Citations    []*GetServiceQualityInspectionResponseBodyResultGroupListItemListCitations `json:"citations,omitempty" xml:"citations,omitempty" type:"Repeated"`
	DecimalScore *float64                                                                   `json:"decimalScore,omitempty" xml:"decimalScore,omitempty"`
	FlowName     *string                                                                    `json:"flowName,omitempty" xml:"flowName,omitempty"`
	Highlights   *string                                                                    `json:"highlights,omitempty" xml:"highlights,omitempty"`
	IsHit        *string                                                                    `json:"isHit,omitempty" xml:"isHit,omitempty"`
	Name         *string                                                                    `json:"name,omitempty" xml:"name,omitempty"`
	Reason       *string                                                                    `json:"reason,omitempty" xml:"reason,omitempty"`
	Score        *int32                                                                     `json:"score,omitempty" xml:"score,omitempty"`
	Script       *string                                                                    `json:"script,omitempty" xml:"script,omitempty"`
}

func (s GetServiceQualityInspectionResponseBodyResultGroupListItemList) String() string {
	return tea.Prettify(s)
}

func (s GetServiceQualityInspectionResponseBodyResultGroupListItemList) GoString() string {
	return s.String()
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupListItemList) SetCitations(v []*GetServiceQualityInspectionResponseBodyResultGroupListItemListCitations) *GetServiceQualityInspectionResponseBodyResultGroupListItemList {
	s.Citations = v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupListItemList) SetDecimalScore(v float64) *GetServiceQualityInspectionResponseBodyResultGroupListItemList {
	s.DecimalScore = &v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupListItemList) SetFlowName(v string) *GetServiceQualityInspectionResponseBodyResultGroupListItemList {
	s.FlowName = &v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupListItemList) SetHighlights(v string) *GetServiceQualityInspectionResponseBodyResultGroupListItemList {
	s.Highlights = &v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupListItemList) SetIsHit(v string) *GetServiceQualityInspectionResponseBodyResultGroupListItemList {
	s.IsHit = &v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupListItemList) SetName(v string) *GetServiceQualityInspectionResponseBodyResultGroupListItemList {
	s.Name = &v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupListItemList) SetReason(v string) *GetServiceQualityInspectionResponseBodyResultGroupListItemList {
	s.Reason = &v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupListItemList) SetScore(v int32) *GetServiceQualityInspectionResponseBodyResultGroupListItemList {
	s.Score = &v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupListItemList) SetScript(v string) *GetServiceQualityInspectionResponseBodyResultGroupListItemList {
	s.Script = &v
	return s
}

type GetServiceQualityInspectionResponseBodyResultGroupListItemListCitations struct {
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	Time    *int64  `json:"time,omitempty" xml:"time,omitempty"`
}

func (s GetServiceQualityInspectionResponseBodyResultGroupListItemListCitations) String() string {
	return tea.Prettify(s)
}

func (s GetServiceQualityInspectionResponseBodyResultGroupListItemListCitations) GoString() string {
	return s.String()
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupListItemListCitations) SetContent(v string) *GetServiceQualityInspectionResponseBodyResultGroupListItemListCitations {
	s.Content = &v
	return s
}

func (s *GetServiceQualityInspectionResponseBodyResultGroupListItemListCitations) SetTime(v int64) *GetServiceQualityInspectionResponseBodyResultGroupListItemListCitations {
	s.Time = &v
	return s
}

type GetServiceQualityInspectionResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetServiceQualityInspectionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetServiceQualityInspectionResponse) String() string {
	return tea.Prettify(s)
}

func (s GetServiceQualityInspectionResponse) GoString() string {
	return s.String()
}

func (s *GetServiceQualityInspectionResponse) SetHeaders(v map[string]*string) *GetServiceQualityInspectionResponse {
	s.Headers = v
	return s
}

func (s *GetServiceQualityInspectionResponse) SetStatusCode(v int32) *GetServiceQualityInspectionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetServiceQualityInspectionResponse) SetBody(v *GetServiceQualityInspectionResponseBody) *GetServiceQualityInspectionResponse {
	s.Body = v
	return s
}

type GetServiceRecordHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetServiceRecordHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordHeaders) GoString() string {
	return s.String()
}

func (s *GetServiceRecordHeaders) SetCommonHeaders(v map[string]*string) *GetServiceRecordHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetServiceRecordHeaders) SetXAcsDingtalkAccessToken(v string) *GetServiceRecordHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetServiceRecordRequest struct {
	// This parameter is required.
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
}

func (s GetServiceRecordRequest) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordRequest) GoString() string {
	return s.String()
}

func (s *GetServiceRecordRequest) SetId(v string) *GetServiceRecordRequest {
	s.Id = &v
	return s
}

type GetServiceRecordResponseBody struct {
	Result *GetServiceRecordResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetServiceRecordResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordResponseBody) GoString() string {
	return s.String()
}

func (s *GetServiceRecordResponseBody) SetResult(v *GetServiceRecordResponseBodyResult) *GetServiceRecordResponseBody {
	s.Result = v
	return s
}

type GetServiceRecordResponseBodyResult struct {
	CustomerId             *string                                      `json:"customerId,omitempty" xml:"customerId,omitempty"`
	DeviceSn               *string                                      `json:"deviceSn,omitempty" xml:"deviceSn,omitempty"`
	Duration               *string                                      `json:"duration,omitempty" xml:"duration,omitempty"`
	EndTimestamp           *int64                                       `json:"endTimestamp,omitempty" xml:"endTimestamp,omitempty"`
	OutBizData             *string                                      `json:"outBizData,omitempty" xml:"outBizData,omitempty"`
	QualityInspectionScore *int32                                       `json:"qualityInspectionScore,omitempty" xml:"qualityInspectionScore,omitempty"`
	RecordId               *string                                      `json:"recordId,omitempty" xml:"recordId,omitempty"`
	SceneInfo              *GetServiceRecordResponseBodyResultSceneInfo `json:"sceneInfo,omitempty" xml:"sceneInfo,omitempty" type:"Struct"`
	StartTimestamp         *int64                                       `json:"startTimestamp,omitempty" xml:"startTimestamp,omitempty"`
	Team                   *GetServiceRecordResponseBodyResultTeam      `json:"team,omitempty" xml:"team,omitempty" type:"Struct"`
	User                   *GetServiceRecordResponseBodyResultUser      `json:"user,omitempty" xml:"user,omitempty" type:"Struct"`
	Valid                  *bool                                        `json:"valid,omitempty" xml:"valid,omitempty"`
}

func (s GetServiceRecordResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetServiceRecordResponseBodyResult) SetCustomerId(v string) *GetServiceRecordResponseBodyResult {
	s.CustomerId = &v
	return s
}

func (s *GetServiceRecordResponseBodyResult) SetDeviceSn(v string) *GetServiceRecordResponseBodyResult {
	s.DeviceSn = &v
	return s
}

func (s *GetServiceRecordResponseBodyResult) SetDuration(v string) *GetServiceRecordResponseBodyResult {
	s.Duration = &v
	return s
}

func (s *GetServiceRecordResponseBodyResult) SetEndTimestamp(v int64) *GetServiceRecordResponseBodyResult {
	s.EndTimestamp = &v
	return s
}

func (s *GetServiceRecordResponseBodyResult) SetOutBizData(v string) *GetServiceRecordResponseBodyResult {
	s.OutBizData = &v
	return s
}

func (s *GetServiceRecordResponseBodyResult) SetQualityInspectionScore(v int32) *GetServiceRecordResponseBodyResult {
	s.QualityInspectionScore = &v
	return s
}

func (s *GetServiceRecordResponseBodyResult) SetRecordId(v string) *GetServiceRecordResponseBodyResult {
	s.RecordId = &v
	return s
}

func (s *GetServiceRecordResponseBodyResult) SetSceneInfo(v *GetServiceRecordResponseBodyResultSceneInfo) *GetServiceRecordResponseBodyResult {
	s.SceneInfo = v
	return s
}

func (s *GetServiceRecordResponseBodyResult) SetStartTimestamp(v int64) *GetServiceRecordResponseBodyResult {
	s.StartTimestamp = &v
	return s
}

func (s *GetServiceRecordResponseBodyResult) SetTeam(v *GetServiceRecordResponseBodyResultTeam) *GetServiceRecordResponseBodyResult {
	s.Team = v
	return s
}

func (s *GetServiceRecordResponseBodyResult) SetUser(v *GetServiceRecordResponseBodyResultUser) *GetServiceRecordResponseBodyResult {
	s.User = v
	return s
}

func (s *GetServiceRecordResponseBodyResult) SetValid(v bool) *GetServiceRecordResponseBodyResult {
	s.Valid = &v
	return s
}

type GetServiceRecordResponseBodyResultSceneInfo struct {
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetServiceRecordResponseBodyResultSceneInfo) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordResponseBodyResultSceneInfo) GoString() string {
	return s.String()
}

func (s *GetServiceRecordResponseBodyResultSceneInfo) SetCode(v string) *GetServiceRecordResponseBodyResultSceneInfo {
	s.Code = &v
	return s
}

func (s *GetServiceRecordResponseBodyResultSceneInfo) SetName(v string) *GetServiceRecordResponseBodyResultSceneInfo {
	s.Name = &v
	return s
}

type GetServiceRecordResponseBodyResultTeam struct {
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetServiceRecordResponseBodyResultTeam) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordResponseBodyResultTeam) GoString() string {
	return s.String()
}

func (s *GetServiceRecordResponseBodyResultTeam) SetCode(v string) *GetServiceRecordResponseBodyResultTeam {
	s.Code = &v
	return s
}

func (s *GetServiceRecordResponseBodyResultTeam) SetName(v string) *GetServiceRecordResponseBodyResultTeam {
	s.Name = &v
	return s
}

type GetServiceRecordResponseBodyResultUser struct {
	Name   *string `json:"name,omitempty" xml:"name,omitempty"`
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s GetServiceRecordResponseBodyResultUser) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordResponseBodyResultUser) GoString() string {
	return s.String()
}

func (s *GetServiceRecordResponseBodyResultUser) SetName(v string) *GetServiceRecordResponseBodyResultUser {
	s.Name = &v
	return s
}

func (s *GetServiceRecordResponseBodyResultUser) SetUserId(v string) *GetServiceRecordResponseBodyResultUser {
	s.UserId = &v
	return s
}

type GetServiceRecordResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetServiceRecordResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetServiceRecordResponse) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordResponse) GoString() string {
	return s.String()
}

func (s *GetServiceRecordResponse) SetHeaders(v map[string]*string) *GetServiceRecordResponse {
	s.Headers = v
	return s
}

func (s *GetServiceRecordResponse) SetStatusCode(v int32) *GetServiceRecordResponse {
	s.StatusCode = &v
	return s
}

func (s *GetServiceRecordResponse) SetBody(v *GetServiceRecordResponseBody) *GetServiceRecordResponse {
	s.Body = v
	return s
}

type GetServiceRecordTranscriptHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetServiceRecordTranscriptHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordTranscriptHeaders) GoString() string {
	return s.String()
}

func (s *GetServiceRecordTranscriptHeaders) SetCommonHeaders(v map[string]*string) *GetServiceRecordTranscriptHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetServiceRecordTranscriptHeaders) SetXAcsDingtalkAccessToken(v string) *GetServiceRecordTranscriptHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetServiceRecordTranscriptRequest struct {
	// This parameter is required.
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
}

func (s GetServiceRecordTranscriptRequest) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordTranscriptRequest) GoString() string {
	return s.String()
}

func (s *GetServiceRecordTranscriptRequest) SetId(v string) *GetServiceRecordTranscriptRequest {
	s.Id = &v
	return s
}

type GetServiceRecordTranscriptResponseBody struct {
	Result *GetServiceRecordTranscriptResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetServiceRecordTranscriptResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordTranscriptResponseBody) GoString() string {
	return s.String()
}

func (s *GetServiceRecordTranscriptResponseBody) SetResult(v *GetServiceRecordTranscriptResponseBodyResult) *GetServiceRecordTranscriptResponseBody {
	s.Result = v
	return s
}

type GetServiceRecordTranscriptResponseBodyResult struct {
	AudionText         *GetServiceRecordTranscriptResponseBodyResultAudionText         `json:"audionText,omitempty" xml:"audionText,omitempty" type:"Struct"`
	EnhanceChatContent *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContent `json:"enhanceChatContent,omitempty" xml:"enhanceChatContent,omitempty" type:"Struct"`
	Speaker            *GetServiceRecordTranscriptResponseBodyResultSpeaker            `json:"speaker,omitempty" xml:"speaker,omitempty" type:"Struct"`
}

func (s GetServiceRecordTranscriptResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordTranscriptResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetServiceRecordTranscriptResponseBodyResult) SetAudionText(v *GetServiceRecordTranscriptResponseBodyResultAudionText) *GetServiceRecordTranscriptResponseBodyResult {
	s.AudionText = v
	return s
}

func (s *GetServiceRecordTranscriptResponseBodyResult) SetEnhanceChatContent(v *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContent) *GetServiceRecordTranscriptResponseBodyResult {
	s.EnhanceChatContent = v
	return s
}

func (s *GetServiceRecordTranscriptResponseBodyResult) SetSpeaker(v *GetServiceRecordTranscriptResponseBodyResultSpeaker) *GetServiceRecordTranscriptResponseBodyResult {
	s.Speaker = v
	return s
}

type GetServiceRecordTranscriptResponseBodyResultAudionText struct {
	DataList []*GetServiceRecordTranscriptResponseBodyResultAudionTextDataList `json:"dataList,omitempty" xml:"dataList,omitempty" type:"Repeated"`
	Status   *string                                                           `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetServiceRecordTranscriptResponseBodyResultAudionText) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordTranscriptResponseBodyResultAudionText) GoString() string {
	return s.String()
}

func (s *GetServiceRecordTranscriptResponseBodyResultAudionText) SetDataList(v []*GetServiceRecordTranscriptResponseBodyResultAudionTextDataList) *GetServiceRecordTranscriptResponseBodyResultAudionText {
	s.DataList = v
	return s
}

func (s *GetServiceRecordTranscriptResponseBodyResultAudionText) SetStatus(v string) *GetServiceRecordTranscriptResponseBodyResultAudionText {
	s.Status = &v
	return s
}

type GetServiceRecordTranscriptResponseBodyResultAudionTextDataList struct {
	Channel   *string `json:"channel,omitempty" xml:"channel,omitempty"`
	EndTime   *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	Text      *string `json:"text,omitempty" xml:"text,omitempty"`
}

func (s GetServiceRecordTranscriptResponseBodyResultAudionTextDataList) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordTranscriptResponseBodyResultAudionTextDataList) GoString() string {
	return s.String()
}

func (s *GetServiceRecordTranscriptResponseBodyResultAudionTextDataList) SetChannel(v string) *GetServiceRecordTranscriptResponseBodyResultAudionTextDataList {
	s.Channel = &v
	return s
}

func (s *GetServiceRecordTranscriptResponseBodyResultAudionTextDataList) SetEndTime(v string) *GetServiceRecordTranscriptResponseBodyResultAudionTextDataList {
	s.EndTime = &v
	return s
}

func (s *GetServiceRecordTranscriptResponseBodyResultAudionTextDataList) SetStartTime(v string) *GetServiceRecordTranscriptResponseBodyResultAudionTextDataList {
	s.StartTime = &v
	return s
}

func (s *GetServiceRecordTranscriptResponseBodyResultAudionTextDataList) SetText(v string) *GetServiceRecordTranscriptResponseBodyResultAudionTextDataList {
	s.Text = &v
	return s
}

type GetServiceRecordTranscriptResponseBodyResultEnhanceChatContent struct {
	DataList []*GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList `json:"dataList,omitempty" xml:"dataList,omitempty" type:"Repeated"`
	Status   *string                                                                   `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetServiceRecordTranscriptResponseBodyResultEnhanceChatContent) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordTranscriptResponseBodyResultEnhanceChatContent) GoString() string {
	return s.String()
}

func (s *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContent) SetDataList(v []*GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList) *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContent {
	s.DataList = v
	return s
}

func (s *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContent) SetStatus(v string) *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContent {
	s.Status = &v
	return s
}

type GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList struct {
	Channel   *string `json:"channel,omitempty" xml:"channel,omitempty"`
	EndTime   *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	Text      *string `json:"text,omitempty" xml:"text,omitempty"`
}

func (s GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList) GoString() string {
	return s.String()
}

func (s *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList) SetChannel(v string) *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList {
	s.Channel = &v
	return s
}

func (s *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList) SetEndTime(v string) *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList {
	s.EndTime = &v
	return s
}

func (s *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList) SetStartTime(v string) *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList {
	s.StartTime = &v
	return s
}

func (s *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList) SetText(v string) *GetServiceRecordTranscriptResponseBodyResultEnhanceChatContentDataList {
	s.Text = &v
	return s
}

type GetServiceRecordTranscriptResponseBodyResultSpeaker struct {
	DataList []*GetServiceRecordTranscriptResponseBodyResultSpeakerDataList `json:"dataList,omitempty" xml:"dataList,omitempty" type:"Repeated"`
	Status   *string                                                        `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetServiceRecordTranscriptResponseBodyResultSpeaker) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordTranscriptResponseBodyResultSpeaker) GoString() string {
	return s.String()
}

func (s *GetServiceRecordTranscriptResponseBodyResultSpeaker) SetDataList(v []*GetServiceRecordTranscriptResponseBodyResultSpeakerDataList) *GetServiceRecordTranscriptResponseBodyResultSpeaker {
	s.DataList = v
	return s
}

func (s *GetServiceRecordTranscriptResponseBodyResultSpeaker) SetStatus(v string) *GetServiceRecordTranscriptResponseBodyResultSpeaker {
	s.Status = &v
	return s
}

type GetServiceRecordTranscriptResponseBodyResultSpeakerDataList struct {
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	Role    *string `json:"role,omitempty" xml:"role,omitempty"`
}

func (s GetServiceRecordTranscriptResponseBodyResultSpeakerDataList) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordTranscriptResponseBodyResultSpeakerDataList) GoString() string {
	return s.String()
}

func (s *GetServiceRecordTranscriptResponseBodyResultSpeakerDataList) SetChannel(v string) *GetServiceRecordTranscriptResponseBodyResultSpeakerDataList {
	s.Channel = &v
	return s
}

func (s *GetServiceRecordTranscriptResponseBodyResultSpeakerDataList) SetRole(v string) *GetServiceRecordTranscriptResponseBodyResultSpeakerDataList {
	s.Role = &v
	return s
}

type GetServiceRecordTranscriptResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetServiceRecordTranscriptResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetServiceRecordTranscriptResponse) String() string {
	return tea.Prettify(s)
}

func (s GetServiceRecordTranscriptResponse) GoString() string {
	return s.String()
}

func (s *GetServiceRecordTranscriptResponse) SetHeaders(v map[string]*string) *GetServiceRecordTranscriptResponse {
	s.Headers = v
	return s
}

func (s *GetServiceRecordTranscriptResponse) SetStatusCode(v int32) *GetServiceRecordTranscriptResponse {
	s.StatusCode = &v
	return s
}

func (s *GetServiceRecordTranscriptResponse) SetBody(v *GetServiceRecordTranscriptResponseBody) *GetServiceRecordTranscriptResponse {
	s.Body = v
	return s
}

type GetSolutionConfigHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetSolutionConfigHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetSolutionConfigHeaders) GoString() string {
	return s.String()
}

func (s *GetSolutionConfigHeaders) SetCommonHeaders(v map[string]*string) *GetSolutionConfigHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetSolutionConfigHeaders) SetXAcsDingtalkAccessToken(v string) *GetSolutionConfigHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetSolutionConfigRequest struct {
}

func (s GetSolutionConfigRequest) String() string {
	return tea.Prettify(s)
}

func (s GetSolutionConfigRequest) GoString() string {
	return s.String()
}

type GetSolutionConfigResponseBody struct {
	Result *GetSolutionConfigResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetSolutionConfigResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetSolutionConfigResponseBody) GoString() string {
	return s.String()
}

func (s *GetSolutionConfigResponseBody) SetResult(v *GetSolutionConfigResponseBodyResult) *GetSolutionConfigResponseBody {
	s.Result = v
	return s
}

type GetSolutionConfigResponseBodyResult struct {
	DialectList  []*GetSolutionConfigResponseBodyResultDialectList  `json:"dialectList,omitempty" xml:"dialectList,omitempty" type:"Repeated"`
	SolutionList []*GetSolutionConfigResponseBodyResultSolutionList `json:"solutionList,omitempty" xml:"solutionList,omitempty" type:"Repeated"`
}

func (s GetSolutionConfigResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetSolutionConfigResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetSolutionConfigResponseBodyResult) SetDialectList(v []*GetSolutionConfigResponseBodyResultDialectList) *GetSolutionConfigResponseBodyResult {
	s.DialectList = v
	return s
}

func (s *GetSolutionConfigResponseBodyResult) SetSolutionList(v []*GetSolutionConfigResponseBodyResultSolutionList) *GetSolutionConfigResponseBodyResult {
	s.SolutionList = v
	return s
}

type GetSolutionConfigResponseBodyResultDialectList struct {
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetSolutionConfigResponseBodyResultDialectList) String() string {
	return tea.Prettify(s)
}

func (s GetSolutionConfigResponseBodyResultDialectList) GoString() string {
	return s.String()
}

func (s *GetSolutionConfigResponseBodyResultDialectList) SetCode(v string) *GetSolutionConfigResponseBodyResultDialectList {
	s.Code = &v
	return s
}

func (s *GetSolutionConfigResponseBodyResultDialectList) SetName(v string) *GetSolutionConfigResponseBodyResultDialectList {
	s.Name = &v
	return s
}

type GetSolutionConfigResponseBodyResultSolutionList struct {
	Code      *string                                                     `json:"code,omitempty" xml:"code,omitempty"`
	Name      *string                                                     `json:"name,omitempty" xml:"name,omitempty"`
	SceneList []*GetSolutionConfigResponseBodyResultSolutionListSceneList `json:"sceneList,omitempty" xml:"sceneList,omitempty" type:"Repeated"`
}

func (s GetSolutionConfigResponseBodyResultSolutionList) String() string {
	return tea.Prettify(s)
}

func (s GetSolutionConfigResponseBodyResultSolutionList) GoString() string {
	return s.String()
}

func (s *GetSolutionConfigResponseBodyResultSolutionList) SetCode(v string) *GetSolutionConfigResponseBodyResultSolutionList {
	s.Code = &v
	return s
}

func (s *GetSolutionConfigResponseBodyResultSolutionList) SetName(v string) *GetSolutionConfigResponseBodyResultSolutionList {
	s.Name = &v
	return s
}

func (s *GetSolutionConfigResponseBodyResultSolutionList) SetSceneList(v []*GetSolutionConfigResponseBodyResultSolutionListSceneList) *GetSolutionConfigResponseBodyResultSolutionList {
	s.SceneList = v
	return s
}

type GetSolutionConfigResponseBodyResultSolutionListSceneList struct {
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetSolutionConfigResponseBodyResultSolutionListSceneList) String() string {
	return tea.Prettify(s)
}

func (s GetSolutionConfigResponseBodyResultSolutionListSceneList) GoString() string {
	return s.String()
}

func (s *GetSolutionConfigResponseBodyResultSolutionListSceneList) SetCode(v string) *GetSolutionConfigResponseBodyResultSolutionListSceneList {
	s.Code = &v
	return s
}

func (s *GetSolutionConfigResponseBodyResultSolutionListSceneList) SetName(v string) *GetSolutionConfigResponseBodyResultSolutionListSceneList {
	s.Name = &v
	return s
}

type GetSolutionConfigResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSolutionConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSolutionConfigResponse) String() string {
	return tea.Prettify(s)
}

func (s GetSolutionConfigResponse) GoString() string {
	return s.String()
}

func (s *GetSolutionConfigResponse) SetHeaders(v map[string]*string) *GetSolutionConfigResponse {
	s.Headers = v
	return s
}

func (s *GetSolutionConfigResponse) SetStatusCode(v int32) *GetSolutionConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSolutionConfigResponse) SetBody(v *GetSolutionConfigResponseBody) *GetSolutionConfigResponse {
	s.Body = v
	return s
}

type GetTeamHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetTeamHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetTeamHeaders) GoString() string {
	return s.String()
}

func (s *GetTeamHeaders) SetCommonHeaders(v map[string]*string) *GetTeamHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetTeamHeaders) SetXAcsDingtalkAccessToken(v string) *GetTeamHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetTeamRequest struct {
}

func (s GetTeamRequest) String() string {
	return tea.Prettify(s)
}

func (s GetTeamRequest) GoString() string {
	return s.String()
}

type GetTeamResponseBody struct {
	Result *GetTeamResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetTeamResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetTeamResponseBody) GoString() string {
	return s.String()
}

func (s *GetTeamResponseBody) SetResult(v *GetTeamResponseBodyResult) *GetTeamResponseBody {
	s.Result = v
	return s
}

type GetTeamResponseBodyResult struct {
	Code           *string                               `json:"code,omitempty" xml:"code,omitempty"`
	DialectCode    *string                               `json:"dialectCode,omitempty" xml:"dialectCode,omitempty"`
	DialectName    *string                               `json:"dialectName,omitempty" xml:"dialectName,omitempty"`
	Name           *string                               `json:"name,omitempty" xml:"name,omitempty"`
	ParentTeamCode *string                               `json:"parentTeamCode,omitempty" xml:"parentTeamCode,omitempty"`
	SceneList      []*GetTeamResponseBodyResultSceneList `json:"sceneList,omitempty" xml:"sceneList,omitempty" type:"Repeated"`
	SolutionCode   *string                               `json:"solutionCode,omitempty" xml:"solutionCode,omitempty"`
	SolutionName   *string                               `json:"solutionName,omitempty" xml:"solutionName,omitempty"`
	TagList        []*GetTeamResponseBodyResultTagList   `json:"tagList,omitempty" xml:"tagList,omitempty" type:"Repeated"`
}

func (s GetTeamResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetTeamResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetTeamResponseBodyResult) SetCode(v string) *GetTeamResponseBodyResult {
	s.Code = &v
	return s
}

func (s *GetTeamResponseBodyResult) SetDialectCode(v string) *GetTeamResponseBodyResult {
	s.DialectCode = &v
	return s
}

func (s *GetTeamResponseBodyResult) SetDialectName(v string) *GetTeamResponseBodyResult {
	s.DialectName = &v
	return s
}

func (s *GetTeamResponseBodyResult) SetName(v string) *GetTeamResponseBodyResult {
	s.Name = &v
	return s
}

func (s *GetTeamResponseBodyResult) SetParentTeamCode(v string) *GetTeamResponseBodyResult {
	s.ParentTeamCode = &v
	return s
}

func (s *GetTeamResponseBodyResult) SetSceneList(v []*GetTeamResponseBodyResultSceneList) *GetTeamResponseBodyResult {
	s.SceneList = v
	return s
}

func (s *GetTeamResponseBodyResult) SetSolutionCode(v string) *GetTeamResponseBodyResult {
	s.SolutionCode = &v
	return s
}

func (s *GetTeamResponseBodyResult) SetSolutionName(v string) *GetTeamResponseBodyResult {
	s.SolutionName = &v
	return s
}

func (s *GetTeamResponseBodyResult) SetTagList(v []*GetTeamResponseBodyResultTagList) *GetTeamResponseBodyResult {
	s.TagList = v
	return s
}

type GetTeamResponseBodyResultSceneList struct {
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetTeamResponseBodyResultSceneList) String() string {
	return tea.Prettify(s)
}

func (s GetTeamResponseBodyResultSceneList) GoString() string {
	return s.String()
}

func (s *GetTeamResponseBodyResultSceneList) SetCode(v string) *GetTeamResponseBodyResultSceneList {
	s.Code = &v
	return s
}

func (s *GetTeamResponseBodyResultSceneList) SetName(v string) *GetTeamResponseBodyResultSceneList {
	s.Name = &v
	return s
}

type GetTeamResponseBodyResultTagList struct {
	Code      *string                                      `json:"code,omitempty" xml:"code,omitempty"`
	Name      *string                                      `json:"name,omitempty" xml:"name,omitempty"`
	ValueList []*GetTeamResponseBodyResultTagListValueList `json:"valueList,omitempty" xml:"valueList,omitempty" type:"Repeated"`
}

func (s GetTeamResponseBodyResultTagList) String() string {
	return tea.Prettify(s)
}

func (s GetTeamResponseBodyResultTagList) GoString() string {
	return s.String()
}

func (s *GetTeamResponseBodyResultTagList) SetCode(v string) *GetTeamResponseBodyResultTagList {
	s.Code = &v
	return s
}

func (s *GetTeamResponseBodyResultTagList) SetName(v string) *GetTeamResponseBodyResultTagList {
	s.Name = &v
	return s
}

func (s *GetTeamResponseBodyResultTagList) SetValueList(v []*GetTeamResponseBodyResultTagListValueList) *GetTeamResponseBodyResultTagList {
	s.ValueList = v
	return s
}

type GetTeamResponseBodyResultTagListValueList struct {
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetTeamResponseBodyResultTagListValueList) String() string {
	return tea.Prettify(s)
}

func (s GetTeamResponseBodyResultTagListValueList) GoString() string {
	return s.String()
}

func (s *GetTeamResponseBodyResultTagListValueList) SetCode(v string) *GetTeamResponseBodyResultTagListValueList {
	s.Code = &v
	return s
}

func (s *GetTeamResponseBodyResultTagListValueList) SetName(v string) *GetTeamResponseBodyResultTagListValueList {
	s.Name = &v
	return s
}

type GetTeamResponse struct {
	Headers    map[string]*string   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTeamResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTeamResponse) String() string {
	return tea.Prettify(s)
}

func (s GetTeamResponse) GoString() string {
	return s.String()
}

func (s *GetTeamResponse) SetHeaders(v map[string]*string) *GetTeamResponse {
	s.Headers = v
	return s
}

func (s *GetTeamResponse) SetStatusCode(v int32) *GetTeamResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTeamResponse) SetBody(v *GetTeamResponseBody) *GetTeamResponse {
	s.Body = v
	return s
}

type GetTeamMemberHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetTeamMemberHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetTeamMemberHeaders) GoString() string {
	return s.String()
}

func (s *GetTeamMemberHeaders) SetCommonHeaders(v map[string]*string) *GetTeamMemberHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetTeamMemberHeaders) SetXAcsDingtalkAccessToken(v string) *GetTeamMemberHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetTeamMemberRequest struct {
}

func (s GetTeamMemberRequest) String() string {
	return tea.Prettify(s)
}

func (s GetTeamMemberRequest) GoString() string {
	return s.String()
}

type GetTeamMemberResponseBody struct {
	Result *GetTeamMemberResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetTeamMemberResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetTeamMemberResponseBody) GoString() string {
	return s.String()
}

func (s *GetTeamMemberResponseBody) SetResult(v *GetTeamMemberResponseBodyResult) *GetTeamMemberResponseBody {
	s.Result = v
	return s
}

type GetTeamMemberResponseBodyResult struct {
	Admins  []*GetTeamMemberResponseBodyResultAdmins  `json:"admins,omitempty" xml:"admins,omitempty" type:"Repeated"`
	Members []*GetTeamMemberResponseBodyResultMembers `json:"members,omitempty" xml:"members,omitempty" type:"Repeated"`
}

func (s GetTeamMemberResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetTeamMemberResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetTeamMemberResponseBodyResult) SetAdmins(v []*GetTeamMemberResponseBodyResultAdmins) *GetTeamMemberResponseBodyResult {
	s.Admins = v
	return s
}

func (s *GetTeamMemberResponseBodyResult) SetMembers(v []*GetTeamMemberResponseBodyResultMembers) *GetTeamMemberResponseBodyResult {
	s.Members = v
	return s
}

type GetTeamMemberResponseBodyResultAdmins struct {
	Name   *string `json:"name,omitempty" xml:"name,omitempty"`
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s GetTeamMemberResponseBodyResultAdmins) String() string {
	return tea.Prettify(s)
}

func (s GetTeamMemberResponseBodyResultAdmins) GoString() string {
	return s.String()
}

func (s *GetTeamMemberResponseBodyResultAdmins) SetName(v string) *GetTeamMemberResponseBodyResultAdmins {
	s.Name = &v
	return s
}

func (s *GetTeamMemberResponseBodyResultAdmins) SetUserId(v string) *GetTeamMemberResponseBodyResultAdmins {
	s.UserId = &v
	return s
}

type GetTeamMemberResponseBodyResultMembers struct {
	Name   *string `json:"name,omitempty" xml:"name,omitempty"`
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s GetTeamMemberResponseBodyResultMembers) String() string {
	return tea.Prettify(s)
}

func (s GetTeamMemberResponseBodyResultMembers) GoString() string {
	return s.String()
}

func (s *GetTeamMemberResponseBodyResultMembers) SetName(v string) *GetTeamMemberResponseBodyResultMembers {
	s.Name = &v
	return s
}

func (s *GetTeamMemberResponseBodyResultMembers) SetUserId(v string) *GetTeamMemberResponseBodyResultMembers {
	s.UserId = &v
	return s
}

type GetTeamMemberResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTeamMemberResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTeamMemberResponse) String() string {
	return tea.Prettify(s)
}

func (s GetTeamMemberResponse) GoString() string {
	return s.String()
}

func (s *GetTeamMemberResponse) SetHeaders(v map[string]*string) *GetTeamMemberResponse {
	s.Headers = v
	return s
}

func (s *GetTeamMemberResponse) SetStatusCode(v int32) *GetTeamMemberResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTeamMemberResponse) SetBody(v *GetTeamMemberResponseBody) *GetTeamMemberResponse {
	s.Body = v
	return s
}

type GetTranscriptSummaryHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetTranscriptSummaryHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetTranscriptSummaryHeaders) GoString() string {
	return s.String()
}

func (s *GetTranscriptSummaryHeaders) SetCommonHeaders(v map[string]*string) *GetTranscriptSummaryHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetTranscriptSummaryHeaders) SetXAcsDingtalkAccessToken(v string) *GetTranscriptSummaryHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetTranscriptSummaryRequest struct {
	// This parameter is required.
	DeviceType *string `json:"deviceType,omitempty" xml:"deviceType,omitempty"`
	// This parameter is required.
	FileId *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
}

func (s GetTranscriptSummaryRequest) String() string {
	return tea.Prettify(s)
}

func (s GetTranscriptSummaryRequest) GoString() string {
	return s.String()
}

func (s *GetTranscriptSummaryRequest) SetDeviceType(v string) *GetTranscriptSummaryRequest {
	s.DeviceType = &v
	return s
}

func (s *GetTranscriptSummaryRequest) SetFileId(v string) *GetTranscriptSummaryRequest {
	s.FileId = &v
	return s
}

type GetTranscriptSummaryResponseBody struct {
	Result *GetTranscriptSummaryResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s GetTranscriptSummaryResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetTranscriptSummaryResponseBody) GoString() string {
	return s.String()
}

func (s *GetTranscriptSummaryResponseBody) SetResult(v *GetTranscriptSummaryResponseBodyResult) *GetTranscriptSummaryResponseBody {
	s.Result = v
	return s
}

type GetTranscriptSummaryResponseBodyResult struct {
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
}

func (s GetTranscriptSummaryResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetTranscriptSummaryResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetTranscriptSummaryResponseBodyResult) SetContent(v string) *GetTranscriptSummaryResponseBodyResult {
	s.Content = &v
	return s
}

type GetTranscriptSummaryResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTranscriptSummaryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTranscriptSummaryResponse) String() string {
	return tea.Prettify(s)
}

func (s GetTranscriptSummaryResponse) GoString() string {
	return s.String()
}

func (s *GetTranscriptSummaryResponse) SetHeaders(v map[string]*string) *GetTranscriptSummaryResponse {
	s.Headers = v
	return s
}

func (s *GetTranscriptSummaryResponse) SetStatusCode(v int32) *GetTranscriptSummaryResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTranscriptSummaryResponse) SetBody(v *GetTranscriptSummaryResponseBody) *GetTranscriptSummaryResponse {
	s.Body = v
	return s
}

type ListA1DeviceHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ListA1DeviceHeaders) String() string {
	return tea.Prettify(s)
}

func (s ListA1DeviceHeaders) GoString() string {
	return s.String()
}

func (s *ListA1DeviceHeaders) SetCommonHeaders(v map[string]*string) *ListA1DeviceHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListA1DeviceHeaders) SetXAcsDingtalkAccessToken(v string) *ListA1DeviceHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ListA1DeviceRequest struct {
	MaxResults *int32  `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken  *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListA1DeviceRequest) String() string {
	return tea.Prettify(s)
}

func (s ListA1DeviceRequest) GoString() string {
	return s.String()
}

func (s *ListA1DeviceRequest) SetMaxResults(v int32) *ListA1DeviceRequest {
	s.MaxResults = &v
	return s
}

func (s *ListA1DeviceRequest) SetNextToken(v string) *ListA1DeviceRequest {
	s.NextToken = &v
	return s
}

type ListA1DeviceResponseBody struct {
	Result *ListA1DeviceResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s ListA1DeviceResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ListA1DeviceResponseBody) GoString() string {
	return s.String()
}

func (s *ListA1DeviceResponseBody) SetResult(v *ListA1DeviceResponseBodyResult) *ListA1DeviceResponseBody {
	s.Result = v
	return s
}

type ListA1DeviceResponseBodyResult struct {
	Items     []*ListA1DeviceResponseBodyResultItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	NextToken *string                                `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListA1DeviceResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s ListA1DeviceResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListA1DeviceResponseBodyResult) SetItems(v []*ListA1DeviceResponseBodyResultItems) *ListA1DeviceResponseBodyResult {
	s.Items = v
	return s
}

func (s *ListA1DeviceResponseBodyResult) SetNextToken(v string) *ListA1DeviceResponseBodyResult {
	s.NextToken = &v
	return s
}

type ListA1DeviceResponseBodyResultItems struct {
	BindTimestamp *int64  `json:"bindTimestamp,omitempty" xml:"bindTimestamp,omitempty"`
	BindingStatus *string `json:"bindingStatus,omitempty" xml:"bindingStatus,omitempty"`
	DeviceModel   *string `json:"deviceModel,omitempty" xml:"deviceModel,omitempty"`
	DeviceName    *string `json:"deviceName,omitempty" xml:"deviceName,omitempty"`
	Sn            *string `json:"sn,omitempty" xml:"sn,omitempty"`
	UnionId       *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s ListA1DeviceResponseBodyResultItems) String() string {
	return tea.Prettify(s)
}

func (s ListA1DeviceResponseBodyResultItems) GoString() string {
	return s.String()
}

func (s *ListA1DeviceResponseBodyResultItems) SetBindTimestamp(v int64) *ListA1DeviceResponseBodyResultItems {
	s.BindTimestamp = &v
	return s
}

func (s *ListA1DeviceResponseBodyResultItems) SetBindingStatus(v string) *ListA1DeviceResponseBodyResultItems {
	s.BindingStatus = &v
	return s
}

func (s *ListA1DeviceResponseBodyResultItems) SetDeviceModel(v string) *ListA1DeviceResponseBodyResultItems {
	s.DeviceModel = &v
	return s
}

func (s *ListA1DeviceResponseBodyResultItems) SetDeviceName(v string) *ListA1DeviceResponseBodyResultItems {
	s.DeviceName = &v
	return s
}

func (s *ListA1DeviceResponseBodyResultItems) SetSn(v string) *ListA1DeviceResponseBodyResultItems {
	s.Sn = &v
	return s
}

func (s *ListA1DeviceResponseBodyResultItems) SetUnionId(v string) *ListA1DeviceResponseBodyResultItems {
	s.UnionId = &v
	return s
}

type ListA1DeviceResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListA1DeviceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListA1DeviceResponse) String() string {
	return tea.Prettify(s)
}

func (s ListA1DeviceResponse) GoString() string {
	return s.String()
}

func (s *ListA1DeviceResponse) SetHeaders(v map[string]*string) *ListA1DeviceResponse {
	s.Headers = v
	return s
}

func (s *ListA1DeviceResponse) SetStatusCode(v int32) *ListA1DeviceResponse {
	s.StatusCode = &v
	return s
}

func (s *ListA1DeviceResponse) SetBody(v *ListA1DeviceResponseBody) *ListA1DeviceResponse {
	s.Body = v
	return s
}

type ListA1IndustryUserDevicesHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ListA1IndustryUserDevicesHeaders) String() string {
	return tea.Prettify(s)
}

func (s ListA1IndustryUserDevicesHeaders) GoString() string {
	return s.String()
}

func (s *ListA1IndustryUserDevicesHeaders) SetCommonHeaders(v map[string]*string) *ListA1IndustryUserDevicesHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListA1IndustryUserDevicesHeaders) SetXAcsDingtalkAccessToken(v string) *ListA1IndustryUserDevicesHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ListA1IndustryUserDevicesRequest struct {
	MaxResults *int32  `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken  *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// This parameter is required.
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s ListA1IndustryUserDevicesRequest) String() string {
	return tea.Prettify(s)
}

func (s ListA1IndustryUserDevicesRequest) GoString() string {
	return s.String()
}

func (s *ListA1IndustryUserDevicesRequest) SetMaxResults(v int32) *ListA1IndustryUserDevicesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListA1IndustryUserDevicesRequest) SetNextToken(v string) *ListA1IndustryUserDevicesRequest {
	s.NextToken = &v
	return s
}

func (s *ListA1IndustryUserDevicesRequest) SetUnionId(v string) *ListA1IndustryUserDevicesRequest {
	s.UnionId = &v
	return s
}

type ListA1IndustryUserDevicesResponseBody struct {
	Result *ListA1IndustryUserDevicesResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s ListA1IndustryUserDevicesResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ListA1IndustryUserDevicesResponseBody) GoString() string {
	return s.String()
}

func (s *ListA1IndustryUserDevicesResponseBody) SetResult(v *ListA1IndustryUserDevicesResponseBodyResult) *ListA1IndustryUserDevicesResponseBody {
	s.Result = v
	return s
}

type ListA1IndustryUserDevicesResponseBodyResult struct {
	Items     []*ListA1IndustryUserDevicesResponseBodyResultItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	NextToken *string                                             `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListA1IndustryUserDevicesResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s ListA1IndustryUserDevicesResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListA1IndustryUserDevicesResponseBodyResult) SetItems(v []*ListA1IndustryUserDevicesResponseBodyResultItems) *ListA1IndustryUserDevicesResponseBodyResult {
	s.Items = v
	return s
}

func (s *ListA1IndustryUserDevicesResponseBodyResult) SetNextToken(v string) *ListA1IndustryUserDevicesResponseBodyResult {
	s.NextToken = &v
	return s
}

type ListA1IndustryUserDevicesResponseBodyResultItems struct {
	DeviceModel *string `json:"deviceModel,omitempty" xml:"deviceModel,omitempty"`
	Sn          *string `json:"sn,omitempty" xml:"sn,omitempty"`
}

func (s ListA1IndustryUserDevicesResponseBodyResultItems) String() string {
	return tea.Prettify(s)
}

func (s ListA1IndustryUserDevicesResponseBodyResultItems) GoString() string {
	return s.String()
}

func (s *ListA1IndustryUserDevicesResponseBodyResultItems) SetDeviceModel(v string) *ListA1IndustryUserDevicesResponseBodyResultItems {
	s.DeviceModel = &v
	return s
}

func (s *ListA1IndustryUserDevicesResponseBodyResultItems) SetSn(v string) *ListA1IndustryUserDevicesResponseBodyResultItems {
	s.Sn = &v
	return s
}

type ListA1IndustryUserDevicesResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListA1IndustryUserDevicesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListA1IndustryUserDevicesResponse) String() string {
	return tea.Prettify(s)
}

func (s ListA1IndustryUserDevicesResponse) GoString() string {
	return s.String()
}

func (s *ListA1IndustryUserDevicesResponse) SetHeaders(v map[string]*string) *ListA1IndustryUserDevicesResponse {
	s.Headers = v
	return s
}

func (s *ListA1IndustryUserDevicesResponse) SetStatusCode(v int32) *ListA1IndustryUserDevicesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListA1IndustryUserDevicesResponse) SetBody(v *ListA1IndustryUserDevicesResponseBody) *ListA1IndustryUserDevicesResponse {
	s.Body = v
	return s
}

type ListCustomerHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ListCustomerHeaders) String() string {
	return tea.Prettify(s)
}

func (s ListCustomerHeaders) GoString() string {
	return s.String()
}

func (s *ListCustomerHeaders) SetCommonHeaders(v map[string]*string) *ListCustomerHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListCustomerHeaders) SetXAcsDingtalkAccessToken(v string) *ListCustomerHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ListCustomerRequest struct {
	EndTime     *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	MaxResults  *int32  `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken   *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	OwnerUserId *string `json:"ownerUserId,omitempty" xml:"ownerUserId,omitempty"`
	StartTime   *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// This parameter is required.
	TeamCode *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
}

func (s ListCustomerRequest) String() string {
	return tea.Prettify(s)
}

func (s ListCustomerRequest) GoString() string {
	return s.String()
}

func (s *ListCustomerRequest) SetEndTime(v int64) *ListCustomerRequest {
	s.EndTime = &v
	return s
}

func (s *ListCustomerRequest) SetMaxResults(v int32) *ListCustomerRequest {
	s.MaxResults = &v
	return s
}

func (s *ListCustomerRequest) SetNextToken(v string) *ListCustomerRequest {
	s.NextToken = &v
	return s
}

func (s *ListCustomerRequest) SetOwnerUserId(v string) *ListCustomerRequest {
	s.OwnerUserId = &v
	return s
}

func (s *ListCustomerRequest) SetStartTime(v int64) *ListCustomerRequest {
	s.StartTime = &v
	return s
}

func (s *ListCustomerRequest) SetTeamCode(v string) *ListCustomerRequest {
	s.TeamCode = &v
	return s
}

type ListCustomerResponseBody struct {
	NextToken  *string                           `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	Result     []*ListCustomerResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
	TotalCount *int32                            `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListCustomerResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ListCustomerResponseBody) GoString() string {
	return s.String()
}

func (s *ListCustomerResponseBody) SetNextToken(v string) *ListCustomerResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListCustomerResponseBody) SetResult(v []*ListCustomerResponseBodyResult) *ListCustomerResponseBody {
	s.Result = v
	return s
}

func (s *ListCustomerResponseBody) SetTotalCount(v int32) *ListCustomerResponseBody {
	s.TotalCount = &v
	return s
}

type ListCustomerResponseBodyResult struct {
	CreateAt    *string `json:"createAt,omitempty" xml:"createAt,omitempty"`
	Id          *string `json:"id,omitempty" xml:"id,omitempty"`
	Name        *string `json:"name,omitempty" xml:"name,omitempty"`
	OwnerUserId *string `json:"ownerUserId,omitempty" xml:"ownerUserId,omitempty"`
	Phone       *string `json:"phone,omitempty" xml:"phone,omitempty"`
	TeamCode    *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
}

func (s ListCustomerResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s ListCustomerResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListCustomerResponseBodyResult) SetCreateAt(v string) *ListCustomerResponseBodyResult {
	s.CreateAt = &v
	return s
}

func (s *ListCustomerResponseBodyResult) SetId(v string) *ListCustomerResponseBodyResult {
	s.Id = &v
	return s
}

func (s *ListCustomerResponseBodyResult) SetName(v string) *ListCustomerResponseBodyResult {
	s.Name = &v
	return s
}

func (s *ListCustomerResponseBodyResult) SetOwnerUserId(v string) *ListCustomerResponseBodyResult {
	s.OwnerUserId = &v
	return s
}

func (s *ListCustomerResponseBodyResult) SetPhone(v string) *ListCustomerResponseBodyResult {
	s.Phone = &v
	return s
}

func (s *ListCustomerResponseBodyResult) SetTeamCode(v string) *ListCustomerResponseBodyResult {
	s.TeamCode = &v
	return s
}

type ListCustomerResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListCustomerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListCustomerResponse) String() string {
	return tea.Prettify(s)
}

func (s ListCustomerResponse) GoString() string {
	return s.String()
}

func (s *ListCustomerResponse) SetHeaders(v map[string]*string) *ListCustomerResponse {
	s.Headers = v
	return s
}

func (s *ListCustomerResponse) SetStatusCode(v int32) *ListCustomerResponse {
	s.StatusCode = &v
	return s
}

func (s *ListCustomerResponse) SetBody(v *ListCustomerResponseBody) *ListCustomerResponse {
	s.Body = v
	return s
}

type ListDeviceHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ListDeviceHeaders) String() string {
	return tea.Prettify(s)
}

func (s ListDeviceHeaders) GoString() string {
	return s.String()
}

func (s *ListDeviceHeaders) SetCommonHeaders(v map[string]*string) *ListDeviceHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListDeviceHeaders) SetXAcsDingtalkAccessToken(v string) *ListDeviceHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ListDeviceRequest struct {
	MaxResults *int32  `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken  *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	Sn         *string `json:"sn,omitempty" xml:"sn,omitempty"`
	TeamCode   *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
	UserId     *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ListDeviceRequest) String() string {
	return tea.Prettify(s)
}

func (s ListDeviceRequest) GoString() string {
	return s.String()
}

func (s *ListDeviceRequest) SetMaxResults(v int32) *ListDeviceRequest {
	s.MaxResults = &v
	return s
}

func (s *ListDeviceRequest) SetNextToken(v string) *ListDeviceRequest {
	s.NextToken = &v
	return s
}

func (s *ListDeviceRequest) SetSn(v string) *ListDeviceRequest {
	s.Sn = &v
	return s
}

func (s *ListDeviceRequest) SetTeamCode(v string) *ListDeviceRequest {
	s.TeamCode = &v
	return s
}

func (s *ListDeviceRequest) SetUserId(v string) *ListDeviceRequest {
	s.UserId = &v
	return s
}

type ListDeviceResponseBody struct {
	NextToken  *string                         `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	Result     []*ListDeviceResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
	TotalCount *int32                          `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListDeviceResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ListDeviceResponseBody) GoString() string {
	return s.String()
}

func (s *ListDeviceResponseBody) SetNextToken(v string) *ListDeviceResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListDeviceResponseBody) SetResult(v []*ListDeviceResponseBodyResult) *ListDeviceResponseBody {
	s.Result = v
	return s
}

func (s *ListDeviceResponseBody) SetTotalCount(v int32) *ListDeviceResponseBody {
	s.TotalCount = &v
	return s
}

type ListDeviceResponseBodyResult struct {
	BindTimestamp *int64  `json:"bindTimestamp,omitempty" xml:"bindTimestamp,omitempty"`
	Sn            *string `json:"sn,omitempty" xml:"sn,omitempty"`
	TeamCode      *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
	UserId        *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ListDeviceResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s ListDeviceResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListDeviceResponseBodyResult) SetBindTimestamp(v int64) *ListDeviceResponseBodyResult {
	s.BindTimestamp = &v
	return s
}

func (s *ListDeviceResponseBodyResult) SetSn(v string) *ListDeviceResponseBodyResult {
	s.Sn = &v
	return s
}

func (s *ListDeviceResponseBodyResult) SetTeamCode(v string) *ListDeviceResponseBodyResult {
	s.TeamCode = &v
	return s
}

func (s *ListDeviceResponseBodyResult) SetUserId(v string) *ListDeviceResponseBodyResult {
	s.UserId = &v
	return s
}

type ListDeviceResponse struct {
	Headers    map[string]*string      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDeviceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDeviceResponse) String() string {
	return tea.Prettify(s)
}

func (s ListDeviceResponse) GoString() string {
	return s.String()
}

func (s *ListDeviceResponse) SetHeaders(v map[string]*string) *ListDeviceResponse {
	s.Headers = v
	return s
}

func (s *ListDeviceResponse) SetStatusCode(v int32) *ListDeviceResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDeviceResponse) SetBody(v *ListDeviceResponseBody) *ListDeviceResponse {
	s.Body = v
	return s
}

type ListDeviceRecordingDurationHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ListDeviceRecordingDurationHeaders) String() string {
	return tea.Prettify(s)
}

func (s ListDeviceRecordingDurationHeaders) GoString() string {
	return s.String()
}

func (s *ListDeviceRecordingDurationHeaders) SetCommonHeaders(v map[string]*string) *ListDeviceRecordingDurationHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListDeviceRecordingDurationHeaders) SetXAcsDingtalkAccessToken(v string) *ListDeviceRecordingDurationHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ListDeviceRecordingDurationRequest struct {
	// This parameter is required.
	EndTime    *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	MaxResults *int32  `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken  *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	Sn         *string `json:"sn,omitempty" xml:"sn,omitempty"`
	// This parameter is required.
	StartTime *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	TeamCode  *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
	UserId    *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ListDeviceRecordingDurationRequest) String() string {
	return tea.Prettify(s)
}

func (s ListDeviceRecordingDurationRequest) GoString() string {
	return s.String()
}

func (s *ListDeviceRecordingDurationRequest) SetEndTime(v int64) *ListDeviceRecordingDurationRequest {
	s.EndTime = &v
	return s
}

func (s *ListDeviceRecordingDurationRequest) SetMaxResults(v int32) *ListDeviceRecordingDurationRequest {
	s.MaxResults = &v
	return s
}

func (s *ListDeviceRecordingDurationRequest) SetNextToken(v string) *ListDeviceRecordingDurationRequest {
	s.NextToken = &v
	return s
}

func (s *ListDeviceRecordingDurationRequest) SetSn(v string) *ListDeviceRecordingDurationRequest {
	s.Sn = &v
	return s
}

func (s *ListDeviceRecordingDurationRequest) SetStartTime(v int64) *ListDeviceRecordingDurationRequest {
	s.StartTime = &v
	return s
}

func (s *ListDeviceRecordingDurationRequest) SetTeamCode(v string) *ListDeviceRecordingDurationRequest {
	s.TeamCode = &v
	return s
}

func (s *ListDeviceRecordingDurationRequest) SetUserId(v string) *ListDeviceRecordingDurationRequest {
	s.UserId = &v
	return s
}

type ListDeviceRecordingDurationResponseBody struct {
	NextToken  *string                                          `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	Result     []*ListDeviceRecordingDurationResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
	TotalCount *int32                                           `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListDeviceRecordingDurationResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ListDeviceRecordingDurationResponseBody) GoString() string {
	return s.String()
}

func (s *ListDeviceRecordingDurationResponseBody) SetNextToken(v string) *ListDeviceRecordingDurationResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListDeviceRecordingDurationResponseBody) SetResult(v []*ListDeviceRecordingDurationResponseBodyResult) *ListDeviceRecordingDurationResponseBody {
	s.Result = v
	return s
}

func (s *ListDeviceRecordingDurationResponseBody) SetTotalCount(v int32) *ListDeviceRecordingDurationResponseBody {
	s.TotalCount = &v
	return s
}

type ListDeviceRecordingDurationResponseBodyResult struct {
	Duration       *int64  `json:"duration,omitempty" xml:"duration,omitempty"`
	EndTimestamp   *int64  `json:"endTimestamp,omitempty" xml:"endTimestamp,omitempty"`
	RecordId       *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
	Sn             *string `json:"sn,omitempty" xml:"sn,omitempty"`
	StartTimestamp *int64  `json:"startTimestamp,omitempty" xml:"startTimestamp,omitempty"`
}

func (s ListDeviceRecordingDurationResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s ListDeviceRecordingDurationResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListDeviceRecordingDurationResponseBodyResult) SetDuration(v int64) *ListDeviceRecordingDurationResponseBodyResult {
	s.Duration = &v
	return s
}

func (s *ListDeviceRecordingDurationResponseBodyResult) SetEndTimestamp(v int64) *ListDeviceRecordingDurationResponseBodyResult {
	s.EndTimestamp = &v
	return s
}

func (s *ListDeviceRecordingDurationResponseBodyResult) SetRecordId(v string) *ListDeviceRecordingDurationResponseBodyResult {
	s.RecordId = &v
	return s
}

func (s *ListDeviceRecordingDurationResponseBodyResult) SetSn(v string) *ListDeviceRecordingDurationResponseBodyResult {
	s.Sn = &v
	return s
}

func (s *ListDeviceRecordingDurationResponseBodyResult) SetStartTimestamp(v int64) *ListDeviceRecordingDurationResponseBodyResult {
	s.StartTimestamp = &v
	return s
}

type ListDeviceRecordingDurationResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDeviceRecordingDurationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDeviceRecordingDurationResponse) String() string {
	return tea.Prettify(s)
}

func (s ListDeviceRecordingDurationResponse) GoString() string {
	return s.String()
}

func (s *ListDeviceRecordingDurationResponse) SetHeaders(v map[string]*string) *ListDeviceRecordingDurationResponse {
	s.Headers = v
	return s
}

func (s *ListDeviceRecordingDurationResponse) SetStatusCode(v int32) *ListDeviceRecordingDurationResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDeviceRecordingDurationResponse) SetBody(v *ListDeviceRecordingDurationResponseBody) *ListDeviceRecordingDurationResponse {
	s.Body = v
	return s
}

type ListKanjianDevicesHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ListKanjianDevicesHeaders) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianDevicesHeaders) GoString() string {
	return s.String()
}

func (s *ListKanjianDevicesHeaders) SetCommonHeaders(v map[string]*string) *ListKanjianDevicesHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListKanjianDevicesHeaders) SetXAcsDingtalkAccessToken(v string) *ListKanjianDevicesHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ListKanjianDevicesRequest struct {
	// example:
	//
	// MTA
	Cursor *string `json:"cursor,omitempty" xml:"cursor,omitempty"`
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
}

func (s ListKanjianDevicesRequest) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianDevicesRequest) GoString() string {
	return s.String()
}

func (s *ListKanjianDevicesRequest) SetCursor(v string) *ListKanjianDevicesRequest {
	s.Cursor = &v
	return s
}

func (s *ListKanjianDevicesRequest) SetPageSize(v int64) *ListKanjianDevicesRequest {
	s.PageSize = &v
	return s
}

type ListKanjianDevicesResponseBody struct {
	Result *ListKanjianDevicesResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s ListKanjianDevicesResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianDevicesResponseBody) GoString() string {
	return s.String()
}

func (s *ListKanjianDevicesResponseBody) SetResult(v *ListKanjianDevicesResponseBodyResult) *ListKanjianDevicesResponseBody {
	s.Result = v
	return s
}

type ListKanjianDevicesResponseBodyResult struct {
	HasMore *bool                                        `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	Items   []*ListKanjianDevicesResponseBodyResultItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// example:
	//
	// MTA
	NextCursor *string `json:"nextCursor,omitempty" xml:"nextCursor,omitempty"`
}

func (s ListKanjianDevicesResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianDevicesResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListKanjianDevicesResponseBodyResult) SetHasMore(v bool) *ListKanjianDevicesResponseBodyResult {
	s.HasMore = &v
	return s
}

func (s *ListKanjianDevicesResponseBodyResult) SetItems(v []*ListKanjianDevicesResponseBodyResultItems) *ListKanjianDevicesResponseBodyResult {
	s.Items = v
	return s
}

func (s *ListKanjianDevicesResponseBodyResult) SetNextCursor(v string) *ListKanjianDevicesResponseBodyResult {
	s.NextCursor = &v
	return s
}

type ListKanjianDevicesResponseBodyResultItems struct {
	// example:
	//
	// manager1234
	BindUserId *string `json:"bindUserId,omitempty" xml:"bindUserId,omitempty"`
	// example:
	//
	// store-front
	DeviceName *string `json:"deviceName,omitempty" xml:"deviceName,omitempty"`
	// example:
	//
	// BV0000000001
	DeviceSn *string `json:"deviceSn,omitempty" xml:"deviceSn,omitempty"`
}

func (s ListKanjianDevicesResponseBodyResultItems) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianDevicesResponseBodyResultItems) GoString() string {
	return s.String()
}

func (s *ListKanjianDevicesResponseBodyResultItems) SetBindUserId(v string) *ListKanjianDevicesResponseBodyResultItems {
	s.BindUserId = &v
	return s
}

func (s *ListKanjianDevicesResponseBodyResultItems) SetDeviceName(v string) *ListKanjianDevicesResponseBodyResultItems {
	s.DeviceName = &v
	return s
}

func (s *ListKanjianDevicesResponseBodyResultItems) SetDeviceSn(v string) *ListKanjianDevicesResponseBodyResultItems {
	s.DeviceSn = &v
	return s
}

type ListKanjianDevicesResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListKanjianDevicesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListKanjianDevicesResponse) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianDevicesResponse) GoString() string {
	return s.String()
}

func (s *ListKanjianDevicesResponse) SetHeaders(v map[string]*string) *ListKanjianDevicesResponse {
	s.Headers = v
	return s
}

func (s *ListKanjianDevicesResponse) SetStatusCode(v int32) *ListKanjianDevicesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListKanjianDevicesResponse) SetBody(v *ListKanjianDevicesResponseBody) *ListKanjianDevicesResponse {
	s.Body = v
	return s
}

type ListKanjianRecordsHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ListKanjianRecordsHeaders) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianRecordsHeaders) GoString() string {
	return s.String()
}

func (s *ListKanjianRecordsHeaders) SetCommonHeaders(v map[string]*string) *ListKanjianRecordsHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListKanjianRecordsHeaders) SetXAcsDingtalkAccessToken(v string) *ListKanjianRecordsHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ListKanjianRecordsRequest struct {
	// example:
	//
	// aWQ6MTAw
	Cursor *string `json:"cursor,omitempty" xml:"cursor,omitempty"`
	// example:
	//
	// BV0000000001
	DeviceSn *string `json:"deviceSn,omitempty" xml:"deviceSn,omitempty"`
	// example:
	//
	// 1760086400000
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// example:
	//
	// task0001
	MainTaskId     *string `json:"mainTaskId,omitempty" xml:"mainTaskId,omitempty"`
	OperatorUserId *string `json:"operatorUserId,omitempty" xml:"operatorUserId,omitempty"`
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// example:
	//
	// dingtalk_bv
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// example:
	//
	// 1760000000000
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
}

func (s ListKanjianRecordsRequest) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianRecordsRequest) GoString() string {
	return s.String()
}

func (s *ListKanjianRecordsRequest) SetCursor(v string) *ListKanjianRecordsRequest {
	s.Cursor = &v
	return s
}

func (s *ListKanjianRecordsRequest) SetDeviceSn(v string) *ListKanjianRecordsRequest {
	s.DeviceSn = &v
	return s
}

func (s *ListKanjianRecordsRequest) SetEndTime(v int64) *ListKanjianRecordsRequest {
	s.EndTime = &v
	return s
}

func (s *ListKanjianRecordsRequest) SetMainTaskId(v string) *ListKanjianRecordsRequest {
	s.MainTaskId = &v
	return s
}

func (s *ListKanjianRecordsRequest) SetOperatorUserId(v string) *ListKanjianRecordsRequest {
	s.OperatorUserId = &v
	return s
}

func (s *ListKanjianRecordsRequest) SetPageSize(v int64) *ListKanjianRecordsRequest {
	s.PageSize = &v
	return s
}

func (s *ListKanjianRecordsRequest) SetSource(v string) *ListKanjianRecordsRequest {
	s.Source = &v
	return s
}

func (s *ListKanjianRecordsRequest) SetStartTime(v int64) *ListKanjianRecordsRequest {
	s.StartTime = &v
	return s
}

type ListKanjianRecordsResponseBody struct {
	Result *ListKanjianRecordsResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s ListKanjianRecordsResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *ListKanjianRecordsResponseBody) SetResult(v *ListKanjianRecordsResponseBodyResult) *ListKanjianRecordsResponseBody {
	s.Result = v
	return s
}

type ListKanjianRecordsResponseBodyResult struct {
	HasMore *bool                                        `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	Items   []*ListKanjianRecordsResponseBodyResultItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// example:
	//
	// aWQ6MTAw
	NextCursor *string `json:"nextCursor,omitempty" xml:"nextCursor,omitempty"`
}

func (s ListKanjianRecordsResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianRecordsResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListKanjianRecordsResponseBodyResult) SetHasMore(v bool) *ListKanjianRecordsResponseBodyResult {
	s.HasMore = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResult) SetItems(v []*ListKanjianRecordsResponseBodyResultItems) *ListKanjianRecordsResponseBodyResult {
	s.Items = v
	return s
}

func (s *ListKanjianRecordsResponseBodyResult) SetNextCursor(v string) *ListKanjianRecordsResponseBodyResult {
	s.NextCursor = &v
	return s
}

type ListKanjianRecordsResponseBodyResultItems struct {
	BizId *string `json:"bizId,omitempty" xml:"bizId,omitempty"`
	// example:
	//
	// zhangsan
	CreatorName *string `json:"creatorName,omitempty" xml:"creatorName,omitempty"`
	// example:
	//
	// BV0000000001
	DeviceSn *string `json:"deviceSn,omitempty" xml:"deviceSn,omitempty"`
	// example:
	//
	// 600000
	Duration *int64 `json:"duration,omitempty" xml:"duration,omitempty"`
	// example:
	//
	// 1760000600000
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// example:
	//
	// 1760000000000
	GmtCreate *int64 `json:"gmtCreate,omitempty" xml:"gmtCreate,omitempty"`
	// example:
	//
	// task0001
	MainTaskId *string `json:"mainTaskId,omitempty" xml:"mainTaskId,omitempty"`
	// example:
	//
	// daily-check
	MainTaskTitle *string `json:"mainTaskTitle,omitempty" xml:"mainTaskTitle,omitempty"`
	// example:
	//
	// https://example.com/media.mp4
	MediaUrl *string `json:"mediaUrl,omitempty" xml:"mediaUrl,omitempty"`
	// example:
	//
	// clip-001
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// example:
	//
	// record0001
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
	// example:
	//
	// dingtalk_bv
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// example:
	//
	// 1760000000000
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// example:
	//
	// aiSummaried
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// example:
	//
	// https://example.com/thumb.jpg
	ThumbnailUrl *string `json:"thumbnailUrl,omitempty" xml:"thumbnailUrl,omitempty"`
	// example:
	//
	// store-check
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// example:
	//
	// 100
	UploadProgress *int64 `json:"uploadProgress,omitempty" xml:"uploadProgress,omitempty"`
}

func (s ListKanjianRecordsResponseBodyResultItems) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianRecordsResponseBodyResultItems) GoString() string {
	return s.String()
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetBizId(v string) *ListKanjianRecordsResponseBodyResultItems {
	s.BizId = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetCreatorName(v string) *ListKanjianRecordsResponseBodyResultItems {
	s.CreatorName = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetDeviceSn(v string) *ListKanjianRecordsResponseBodyResultItems {
	s.DeviceSn = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetDuration(v int64) *ListKanjianRecordsResponseBodyResultItems {
	s.Duration = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetEndTime(v int64) *ListKanjianRecordsResponseBodyResultItems {
	s.EndTime = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetGmtCreate(v int64) *ListKanjianRecordsResponseBodyResultItems {
	s.GmtCreate = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetMainTaskId(v string) *ListKanjianRecordsResponseBodyResultItems {
	s.MainTaskId = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetMainTaskTitle(v string) *ListKanjianRecordsResponseBodyResultItems {
	s.MainTaskTitle = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetMediaUrl(v string) *ListKanjianRecordsResponseBodyResultItems {
	s.MediaUrl = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetReason(v string) *ListKanjianRecordsResponseBodyResultItems {
	s.Reason = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetRecordId(v string) *ListKanjianRecordsResponseBodyResultItems {
	s.RecordId = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetSource(v string) *ListKanjianRecordsResponseBodyResultItems {
	s.Source = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetStartTime(v int64) *ListKanjianRecordsResponseBodyResultItems {
	s.StartTime = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetStatus(v string) *ListKanjianRecordsResponseBodyResultItems {
	s.Status = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetThumbnailUrl(v string) *ListKanjianRecordsResponseBodyResultItems {
	s.ThumbnailUrl = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetTitle(v string) *ListKanjianRecordsResponseBodyResultItems {
	s.Title = &v
	return s
}

func (s *ListKanjianRecordsResponseBodyResultItems) SetUploadProgress(v int64) *ListKanjianRecordsResponseBodyResultItems {
	s.UploadProgress = &v
	return s
}

type ListKanjianRecordsResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListKanjianRecordsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListKanjianRecordsResponse) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianRecordsResponse) GoString() string {
	return s.String()
}

func (s *ListKanjianRecordsResponse) SetHeaders(v map[string]*string) *ListKanjianRecordsResponse {
	s.Headers = v
	return s
}

func (s *ListKanjianRecordsResponse) SetStatusCode(v int32) *ListKanjianRecordsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListKanjianRecordsResponse) SetBody(v *ListKanjianRecordsResponseBody) *ListKanjianRecordsResponse {
	s.Body = v
	return s
}

type ListKanjianTasksHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ListKanjianTasksHeaders) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianTasksHeaders) GoString() string {
	return s.String()
}

func (s *ListKanjianTasksHeaders) SetCommonHeaders(v map[string]*string) *ListKanjianTasksHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListKanjianTasksHeaders) SetXAcsDingtalkAccessToken(v string) *ListKanjianTasksHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ListKanjianTasksRequest struct {
	// example:
	//
	// aWQ6MTAw
	Cursor *string `json:"cursor,omitempty" xml:"cursor,omitempty"`
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
}

func (s ListKanjianTasksRequest) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianTasksRequest) GoString() string {
	return s.String()
}

func (s *ListKanjianTasksRequest) SetCursor(v string) *ListKanjianTasksRequest {
	s.Cursor = &v
	return s
}

func (s *ListKanjianTasksRequest) SetPageSize(v int64) *ListKanjianTasksRequest {
	s.PageSize = &v
	return s
}

type ListKanjianTasksResponseBody struct {
	Result *ListKanjianTasksResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s ListKanjianTasksResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianTasksResponseBody) GoString() string {
	return s.String()
}

func (s *ListKanjianTasksResponseBody) SetResult(v *ListKanjianTasksResponseBodyResult) *ListKanjianTasksResponseBody {
	s.Result = v
	return s
}

type ListKanjianTasksResponseBodyResult struct {
	HasMore *bool                                      `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	Items   []*ListKanjianTasksResponseBodyResultItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// example:
	//
	// aWQ6MTAw
	NextCursor *string `json:"nextCursor,omitempty" xml:"nextCursor,omitempty"`
}

func (s ListKanjianTasksResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianTasksResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListKanjianTasksResponseBodyResult) SetHasMore(v bool) *ListKanjianTasksResponseBodyResult {
	s.HasMore = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResult) SetItems(v []*ListKanjianTasksResponseBodyResultItems) *ListKanjianTasksResponseBodyResult {
	s.Items = v
	return s
}

func (s *ListKanjianTasksResponseBodyResult) SetNextCursor(v string) *ListKanjianTasksResponseBodyResult {
	s.NextCursor = &v
	return s
}

type ListKanjianTasksResponseBodyResultItems struct {
	AdminUserIds []*string `json:"adminUserIds,omitempty" xml:"adminUserIds,omitempty" type:"Repeated"`
	// example:
	//
	// manager1234
	CreatorUserId *string `json:"creatorUserId,omitempty" xml:"creatorUserId,omitempty"`
	// example:
	//
	// check shelf and price tags
	Description     *string   `json:"description,omitempty" xml:"description,omitempty"`
	ExecutorUserIds []*string `json:"executorUserIds,omitempty" xml:"executorUserIds,omitempty" type:"Repeated"`
	// example:
	//
	// 1760000000000
	GmtCreation *int64 `json:"gmtCreation,omitempty" xml:"gmtCreation,omitempty"`
	// example:
	//
	// 1760000060000
	GmtModification *int64 `json:"gmtModification,omitempty" xml:"gmtModification,omitempty"`
	// example:
	//
	// daily-check
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// example:
	//
	// summarize issues
	ReportContent *string                                                `json:"reportContent,omitempty" xml:"reportContent,omitempty"`
	ReportFields  []*ListKanjianTasksResponseBodyResultItemsReportFields `json:"reportFields,omitempty" xml:"reportFields,omitempty" type:"Repeated"`
	// example:
	//
	// RUNNING
	Status   *string                                            `json:"status,omitempty" xml:"status,omitempty"`
	SubTasks []*ListKanjianTasksResponseBodyResultItemsSubTasks `json:"subTasks,omitempty" xml:"subTasks,omitempty" type:"Repeated"`
	// example:
	//
	// task0001
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s ListKanjianTasksResponseBodyResultItems) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianTasksResponseBodyResultItems) GoString() string {
	return s.String()
}

func (s *ListKanjianTasksResponseBodyResultItems) SetAdminUserIds(v []*string) *ListKanjianTasksResponseBodyResultItems {
	s.AdminUserIds = v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItems) SetCreatorUserId(v string) *ListKanjianTasksResponseBodyResultItems {
	s.CreatorUserId = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItems) SetDescription(v string) *ListKanjianTasksResponseBodyResultItems {
	s.Description = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItems) SetExecutorUserIds(v []*string) *ListKanjianTasksResponseBodyResultItems {
	s.ExecutorUserIds = v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItems) SetGmtCreation(v int64) *ListKanjianTasksResponseBodyResultItems {
	s.GmtCreation = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItems) SetGmtModification(v int64) *ListKanjianTasksResponseBodyResultItems {
	s.GmtModification = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItems) SetName(v string) *ListKanjianTasksResponseBodyResultItems {
	s.Name = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItems) SetReportContent(v string) *ListKanjianTasksResponseBodyResultItems {
	s.ReportContent = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItems) SetReportFields(v []*ListKanjianTasksResponseBodyResultItemsReportFields) *ListKanjianTasksResponseBodyResultItems {
	s.ReportFields = v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItems) SetStatus(v string) *ListKanjianTasksResponseBodyResultItems {
	s.Status = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItems) SetSubTasks(v []*ListKanjianTasksResponseBodyResultItemsSubTasks) *ListKanjianTasksResponseBodyResultItems {
	s.SubTasks = v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItems) SetTaskId(v string) *ListKanjianTasksResponseBodyResultItems {
	s.TaskId = &v
	return s
}

type ListKanjianTasksResponseBodyResultItemsReportFields struct {
	// example:
	//
	// f2
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// example:
	//
	// 迎宾情况
	Label       *string                                                       `json:"label,omitempty" xml:"label,omitempty"`
	ListVisible *bool                                                         `json:"listVisible,omitempty" xml:"listVisible,omitempty"`
	Options     []*ListKanjianTasksResponseBodyResultItemsReportFieldsOptions `json:"options,omitempty" xml:"options,omitempty" type:"Repeated"`
	// example:
	//
	// 是否对每位进店顾客打招呼
	Requirement *string `json:"requirement,omitempty" xml:"requirement,omitempty"`
	// example:
	//
	// single_select
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListKanjianTasksResponseBodyResultItemsReportFields) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianTasksResponseBodyResultItemsReportFields) GoString() string {
	return s.String()
}

func (s *ListKanjianTasksResponseBodyResultItemsReportFields) SetId(v string) *ListKanjianTasksResponseBodyResultItemsReportFields {
	s.Id = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItemsReportFields) SetLabel(v string) *ListKanjianTasksResponseBodyResultItemsReportFields {
	s.Label = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItemsReportFields) SetListVisible(v bool) *ListKanjianTasksResponseBodyResultItemsReportFields {
	s.ListVisible = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItemsReportFields) SetOptions(v []*ListKanjianTasksResponseBodyResultItemsReportFieldsOptions) *ListKanjianTasksResponseBodyResultItemsReportFields {
	s.Options = v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItemsReportFields) SetRequirement(v string) *ListKanjianTasksResponseBodyResultItemsReportFields {
	s.Requirement = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItemsReportFields) SetType(v string) *ListKanjianTasksResponseBodyResultItemsReportFields {
	s.Type = &v
	return s
}

type ListKanjianTasksResponseBodyResultItemsReportFieldsOptions struct {
	// example:
	//
	// 每位顾客进店都有打招呼
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// example:
	//
	// 已迎宾
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListKanjianTasksResponseBodyResultItemsReportFieldsOptions) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianTasksResponseBodyResultItemsReportFieldsOptions) GoString() string {
	return s.String()
}

func (s *ListKanjianTasksResponseBodyResultItemsReportFieldsOptions) SetDescription(v string) *ListKanjianTasksResponseBodyResultItemsReportFieldsOptions {
	s.Description = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItemsReportFieldsOptions) SetName(v string) *ListKanjianTasksResponseBodyResultItemsReportFieldsOptions {
	s.Name = &v
	return s
}

type ListKanjianTasksResponseBodyResultItemsSubTasks struct {
	// example:
	//
	// is the shelf tidy
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// example:
	//
	// shelf-check
	Name    *string   `json:"name,omitempty" xml:"name,omitempty"`
	Options []*string `json:"options,omitempty" xml:"options,omitempty" type:"Repeated"`
	// example:
	//
	// item0001
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// example:
	//
	// judge
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListKanjianTasksResponseBodyResultItemsSubTasks) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianTasksResponseBodyResultItemsSubTasks) GoString() string {
	return s.String()
}

func (s *ListKanjianTasksResponseBodyResultItemsSubTasks) SetInstruction(v string) *ListKanjianTasksResponseBodyResultItemsSubTasks {
	s.Instruction = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItemsSubTasks) SetName(v string) *ListKanjianTasksResponseBodyResultItemsSubTasks {
	s.Name = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItemsSubTasks) SetOptions(v []*string) *ListKanjianTasksResponseBodyResultItemsSubTasks {
	s.Options = v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItemsSubTasks) SetTaskId(v string) *ListKanjianTasksResponseBodyResultItemsSubTasks {
	s.TaskId = &v
	return s
}

func (s *ListKanjianTasksResponseBodyResultItemsSubTasks) SetType(v string) *ListKanjianTasksResponseBodyResultItemsSubTasks {
	s.Type = &v
	return s
}

type ListKanjianTasksResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListKanjianTasksResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListKanjianTasksResponse) String() string {
	return tea.Prettify(s)
}

func (s ListKanjianTasksResponse) GoString() string {
	return s.String()
}

func (s *ListKanjianTasksResponse) SetHeaders(v map[string]*string) *ListKanjianTasksResponse {
	s.Headers = v
	return s
}

func (s *ListKanjianTasksResponse) SetStatusCode(v int32) *ListKanjianTasksResponse {
	s.StatusCode = &v
	return s
}

func (s *ListKanjianTasksResponse) SetBody(v *ListKanjianTasksResponseBody) *ListKanjianTasksResponse {
	s.Body = v
	return s
}

type ListServiceRecordHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ListServiceRecordHeaders) String() string {
	return tea.Prettify(s)
}

func (s ListServiceRecordHeaders) GoString() string {
	return s.String()
}

func (s *ListServiceRecordHeaders) SetCommonHeaders(v map[string]*string) *ListServiceRecordHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListServiceRecordHeaders) SetXAcsDingtalkAccessToken(v string) *ListServiceRecordHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ListServiceRecordRequest struct {
	CustomerId *string `json:"customerId,omitempty" xml:"customerId,omitempty"`
	EndTime    *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	MaxResults *int32  `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken  *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	OrderNo    *string `json:"orderNo,omitempty" xml:"orderNo,omitempty"`
	StartTime  *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	TeamCode   *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
	UserId     *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ListServiceRecordRequest) String() string {
	return tea.Prettify(s)
}

func (s ListServiceRecordRequest) GoString() string {
	return s.String()
}

func (s *ListServiceRecordRequest) SetCustomerId(v string) *ListServiceRecordRequest {
	s.CustomerId = &v
	return s
}

func (s *ListServiceRecordRequest) SetEndTime(v int64) *ListServiceRecordRequest {
	s.EndTime = &v
	return s
}

func (s *ListServiceRecordRequest) SetMaxResults(v int32) *ListServiceRecordRequest {
	s.MaxResults = &v
	return s
}

func (s *ListServiceRecordRequest) SetNextToken(v string) *ListServiceRecordRequest {
	s.NextToken = &v
	return s
}

func (s *ListServiceRecordRequest) SetOrderNo(v string) *ListServiceRecordRequest {
	s.OrderNo = &v
	return s
}

func (s *ListServiceRecordRequest) SetStartTime(v int64) *ListServiceRecordRequest {
	s.StartTime = &v
	return s
}

func (s *ListServiceRecordRequest) SetTeamCode(v string) *ListServiceRecordRequest {
	s.TeamCode = &v
	return s
}

func (s *ListServiceRecordRequest) SetUserId(v string) *ListServiceRecordRequest {
	s.UserId = &v
	return s
}

type ListServiceRecordResponseBody struct {
	NextToken  *string                                `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	Result     []*ListServiceRecordResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
	TotalCount *int32                                 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListServiceRecordResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ListServiceRecordResponseBody) GoString() string {
	return s.String()
}

func (s *ListServiceRecordResponseBody) SetNextToken(v string) *ListServiceRecordResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListServiceRecordResponseBody) SetResult(v []*ListServiceRecordResponseBodyResult) *ListServiceRecordResponseBody {
	s.Result = v
	return s
}

func (s *ListServiceRecordResponseBody) SetTotalCount(v int32) *ListServiceRecordResponseBody {
	s.TotalCount = &v
	return s
}

type ListServiceRecordResponseBodyResult struct {
	CustomerId             *string                                       `json:"customerId,omitempty" xml:"customerId,omitempty"`
	DeviceSn               *string                                       `json:"deviceSn,omitempty" xml:"deviceSn,omitempty"`
	Duration               *string                                       `json:"duration,omitempty" xml:"duration,omitempty"`
	EndTimestamp           *int64                                        `json:"endTimestamp,omitempty" xml:"endTimestamp,omitempty"`
	OrderNo                *string                                       `json:"orderNo,omitempty" xml:"orderNo,omitempty"`
	OutBizData             *string                                       `json:"outBizData,omitempty" xml:"outBizData,omitempty"`
	QualityInspectionScore *int32                                        `json:"qualityInspectionScore,omitempty" xml:"qualityInspectionScore,omitempty"`
	RecordId               *string                                       `json:"recordId,omitempty" xml:"recordId,omitempty"`
	SceneInfo              *ListServiceRecordResponseBodyResultSceneInfo `json:"sceneInfo,omitempty" xml:"sceneInfo,omitempty" type:"Struct"`
	StartTimestamp         *int64                                        `json:"startTimestamp,omitempty" xml:"startTimestamp,omitempty"`
	Team                   *ListServiceRecordResponseBodyResultTeam      `json:"team,omitempty" xml:"team,omitempty" type:"Struct"`
	User                   *ListServiceRecordResponseBodyResultUser      `json:"user,omitempty" xml:"user,omitempty" type:"Struct"`
	Valid                  *bool                                         `json:"valid,omitempty" xml:"valid,omitempty"`
}

func (s ListServiceRecordResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s ListServiceRecordResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListServiceRecordResponseBodyResult) SetCustomerId(v string) *ListServiceRecordResponseBodyResult {
	s.CustomerId = &v
	return s
}

func (s *ListServiceRecordResponseBodyResult) SetDeviceSn(v string) *ListServiceRecordResponseBodyResult {
	s.DeviceSn = &v
	return s
}

func (s *ListServiceRecordResponseBodyResult) SetDuration(v string) *ListServiceRecordResponseBodyResult {
	s.Duration = &v
	return s
}

func (s *ListServiceRecordResponseBodyResult) SetEndTimestamp(v int64) *ListServiceRecordResponseBodyResult {
	s.EndTimestamp = &v
	return s
}

func (s *ListServiceRecordResponseBodyResult) SetOrderNo(v string) *ListServiceRecordResponseBodyResult {
	s.OrderNo = &v
	return s
}

func (s *ListServiceRecordResponseBodyResult) SetOutBizData(v string) *ListServiceRecordResponseBodyResult {
	s.OutBizData = &v
	return s
}

func (s *ListServiceRecordResponseBodyResult) SetQualityInspectionScore(v int32) *ListServiceRecordResponseBodyResult {
	s.QualityInspectionScore = &v
	return s
}

func (s *ListServiceRecordResponseBodyResult) SetRecordId(v string) *ListServiceRecordResponseBodyResult {
	s.RecordId = &v
	return s
}

func (s *ListServiceRecordResponseBodyResult) SetSceneInfo(v *ListServiceRecordResponseBodyResultSceneInfo) *ListServiceRecordResponseBodyResult {
	s.SceneInfo = v
	return s
}

func (s *ListServiceRecordResponseBodyResult) SetStartTimestamp(v int64) *ListServiceRecordResponseBodyResult {
	s.StartTimestamp = &v
	return s
}

func (s *ListServiceRecordResponseBodyResult) SetTeam(v *ListServiceRecordResponseBodyResultTeam) *ListServiceRecordResponseBodyResult {
	s.Team = v
	return s
}

func (s *ListServiceRecordResponseBodyResult) SetUser(v *ListServiceRecordResponseBodyResultUser) *ListServiceRecordResponseBodyResult {
	s.User = v
	return s
}

func (s *ListServiceRecordResponseBodyResult) SetValid(v bool) *ListServiceRecordResponseBodyResult {
	s.Valid = &v
	return s
}

type ListServiceRecordResponseBodyResultSceneInfo struct {
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListServiceRecordResponseBodyResultSceneInfo) String() string {
	return tea.Prettify(s)
}

func (s ListServiceRecordResponseBodyResultSceneInfo) GoString() string {
	return s.String()
}

func (s *ListServiceRecordResponseBodyResultSceneInfo) SetCode(v string) *ListServiceRecordResponseBodyResultSceneInfo {
	s.Code = &v
	return s
}

func (s *ListServiceRecordResponseBodyResultSceneInfo) SetName(v string) *ListServiceRecordResponseBodyResultSceneInfo {
	s.Name = &v
	return s
}

type ListServiceRecordResponseBodyResultTeam struct {
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListServiceRecordResponseBodyResultTeam) String() string {
	return tea.Prettify(s)
}

func (s ListServiceRecordResponseBodyResultTeam) GoString() string {
	return s.String()
}

func (s *ListServiceRecordResponseBodyResultTeam) SetCode(v string) *ListServiceRecordResponseBodyResultTeam {
	s.Code = &v
	return s
}

func (s *ListServiceRecordResponseBodyResultTeam) SetName(v string) *ListServiceRecordResponseBodyResultTeam {
	s.Name = &v
	return s
}

type ListServiceRecordResponseBodyResultUser struct {
	Name   *string `json:"name,omitempty" xml:"name,omitempty"`
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ListServiceRecordResponseBodyResultUser) String() string {
	return tea.Prettify(s)
}

func (s ListServiceRecordResponseBodyResultUser) GoString() string {
	return s.String()
}

func (s *ListServiceRecordResponseBodyResultUser) SetName(v string) *ListServiceRecordResponseBodyResultUser {
	s.Name = &v
	return s
}

func (s *ListServiceRecordResponseBodyResultUser) SetUserId(v string) *ListServiceRecordResponseBodyResultUser {
	s.UserId = &v
	return s
}

type ListServiceRecordResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListServiceRecordResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListServiceRecordResponse) String() string {
	return tea.Prettify(s)
}

func (s ListServiceRecordResponse) GoString() string {
	return s.String()
}

func (s *ListServiceRecordResponse) SetHeaders(v map[string]*string) *ListServiceRecordResponse {
	s.Headers = v
	return s
}

func (s *ListServiceRecordResponse) SetStatusCode(v int32) *ListServiceRecordResponse {
	s.StatusCode = &v
	return s
}

func (s *ListServiceRecordResponse) SetBody(v *ListServiceRecordResponseBody) *ListServiceRecordResponse {
	s.Body = v
	return s
}

type ListServiceTodoHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ListServiceTodoHeaders) String() string {
	return tea.Prettify(s)
}

func (s ListServiceTodoHeaders) GoString() string {
	return s.String()
}

func (s *ListServiceTodoHeaders) SetCommonHeaders(v map[string]*string) *ListServiceTodoHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListServiceTodoHeaders) SetXAcsDingtalkAccessToken(v string) *ListServiceTodoHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ListServiceTodoRequest struct {
	// This parameter is required.
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
}

func (s ListServiceTodoRequest) String() string {
	return tea.Prettify(s)
}

func (s ListServiceTodoRequest) GoString() string {
	return s.String()
}

func (s *ListServiceTodoRequest) SetRecordId(v string) *ListServiceTodoRequest {
	s.RecordId = &v
	return s
}

type ListServiceTodoResponseBody struct {
	Result []*ListServiceTodoResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
}

func (s ListServiceTodoResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ListServiceTodoResponseBody) GoString() string {
	return s.String()
}

func (s *ListServiceTodoResponseBody) SetResult(v []*ListServiceTodoResponseBodyResult) *ListServiceTodoResponseBody {
	s.Result = v
	return s
}

type ListServiceTodoResponseBodyResult struct {
	Creator        *string                                       `json:"creator,omitempty" xml:"creator,omitempty"`
	DingTodoId     *string                                       `json:"dingTodoId,omitempty" xml:"dingTodoId,omitempty"`
	Executors      []*ListServiceTodoResponseBodyResultExecutors `json:"executors,omitempty" xml:"executors,omitempty" type:"Repeated"`
	Finished       *bool                                         `json:"finished,omitempty" xml:"finished,omitempty"`
	PlanFinishDate *int64                                        `json:"planFinishDate,omitempty" xml:"planFinishDate,omitempty"`
	TodoContent    *string                                       `json:"todoContent,omitempty" xml:"todoContent,omitempty"`
	Uuid           *string                                       `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s ListServiceTodoResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s ListServiceTodoResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListServiceTodoResponseBodyResult) SetCreator(v string) *ListServiceTodoResponseBodyResult {
	s.Creator = &v
	return s
}

func (s *ListServiceTodoResponseBodyResult) SetDingTodoId(v string) *ListServiceTodoResponseBodyResult {
	s.DingTodoId = &v
	return s
}

func (s *ListServiceTodoResponseBodyResult) SetExecutors(v []*ListServiceTodoResponseBodyResultExecutors) *ListServiceTodoResponseBodyResult {
	s.Executors = v
	return s
}

func (s *ListServiceTodoResponseBodyResult) SetFinished(v bool) *ListServiceTodoResponseBodyResult {
	s.Finished = &v
	return s
}

func (s *ListServiceTodoResponseBodyResult) SetPlanFinishDate(v int64) *ListServiceTodoResponseBodyResult {
	s.PlanFinishDate = &v
	return s
}

func (s *ListServiceTodoResponseBodyResult) SetTodoContent(v string) *ListServiceTodoResponseBodyResult {
	s.TodoContent = &v
	return s
}

func (s *ListServiceTodoResponseBodyResult) SetUuid(v string) *ListServiceTodoResponseBodyResult {
	s.Uuid = &v
	return s
}

type ListServiceTodoResponseBodyResultExecutors struct {
	Name   *string `json:"name,omitempty" xml:"name,omitempty"`
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ListServiceTodoResponseBodyResultExecutors) String() string {
	return tea.Prettify(s)
}

func (s ListServiceTodoResponseBodyResultExecutors) GoString() string {
	return s.String()
}

func (s *ListServiceTodoResponseBodyResultExecutors) SetName(v string) *ListServiceTodoResponseBodyResultExecutors {
	s.Name = &v
	return s
}

func (s *ListServiceTodoResponseBodyResultExecutors) SetUserId(v string) *ListServiceTodoResponseBodyResultExecutors {
	s.UserId = &v
	return s
}

type ListServiceTodoResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListServiceTodoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListServiceTodoResponse) String() string {
	return tea.Prettify(s)
}

func (s ListServiceTodoResponse) GoString() string {
	return s.String()
}

func (s *ListServiceTodoResponse) SetHeaders(v map[string]*string) *ListServiceTodoResponse {
	s.Headers = v
	return s
}

func (s *ListServiceTodoResponse) SetStatusCode(v int32) *ListServiceTodoResponse {
	s.StatusCode = &v
	return s
}

func (s *ListServiceTodoResponse) SetBody(v *ListServiceTodoResponseBody) *ListServiceTodoResponse {
	s.Body = v
	return s
}

type ListTeamHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ListTeamHeaders) String() string {
	return tea.Prettify(s)
}

func (s ListTeamHeaders) GoString() string {
	return s.String()
}

func (s *ListTeamHeaders) SetCommonHeaders(v map[string]*string) *ListTeamHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListTeamHeaders) SetXAcsDingtalkAccessToken(v string) *ListTeamHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ListTeamRequest struct {
	MaxResults *int32  `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken  *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListTeamRequest) String() string {
	return tea.Prettify(s)
}

func (s ListTeamRequest) GoString() string {
	return s.String()
}

func (s *ListTeamRequest) SetMaxResults(v int32) *ListTeamRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTeamRequest) SetNextToken(v string) *ListTeamRequest {
	s.NextToken = &v
	return s
}

type ListTeamResponseBody struct {
	NextToken  *string                       `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	Result     []*ListTeamResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
	TotalCount *int32                        `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListTeamResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ListTeamResponseBody) GoString() string {
	return s.String()
}

func (s *ListTeamResponseBody) SetNextToken(v string) *ListTeamResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListTeamResponseBody) SetResult(v []*ListTeamResponseBodyResult) *ListTeamResponseBody {
	s.Result = v
	return s
}

func (s *ListTeamResponseBody) SetTotalCount(v int32) *ListTeamResponseBody {
	s.TotalCount = &v
	return s
}

type ListTeamResponseBodyResult struct {
	Code           *string                              `json:"code,omitempty" xml:"code,omitempty"`
	Name           *string                              `json:"name,omitempty" xml:"name,omitempty"`
	ParentTeamCode *string                              `json:"parentTeamCode,omitempty" xml:"parentTeamCode,omitempty"`
	TagList        []*ListTeamResponseBodyResultTagList `json:"tagList,omitempty" xml:"tagList,omitempty" type:"Repeated"`
}

func (s ListTeamResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s ListTeamResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListTeamResponseBodyResult) SetCode(v string) *ListTeamResponseBodyResult {
	s.Code = &v
	return s
}

func (s *ListTeamResponseBodyResult) SetName(v string) *ListTeamResponseBodyResult {
	s.Name = &v
	return s
}

func (s *ListTeamResponseBodyResult) SetParentTeamCode(v string) *ListTeamResponseBodyResult {
	s.ParentTeamCode = &v
	return s
}

func (s *ListTeamResponseBodyResult) SetTagList(v []*ListTeamResponseBodyResultTagList) *ListTeamResponseBodyResult {
	s.TagList = v
	return s
}

type ListTeamResponseBodyResultTagList struct {
	Code      *string                                       `json:"code,omitempty" xml:"code,omitempty"`
	Name      *string                                       `json:"name,omitempty" xml:"name,omitempty"`
	ValueList []*ListTeamResponseBodyResultTagListValueList `json:"valueList,omitempty" xml:"valueList,omitempty" type:"Repeated"`
}

func (s ListTeamResponseBodyResultTagList) String() string {
	return tea.Prettify(s)
}

func (s ListTeamResponseBodyResultTagList) GoString() string {
	return s.String()
}

func (s *ListTeamResponseBodyResultTagList) SetCode(v string) *ListTeamResponseBodyResultTagList {
	s.Code = &v
	return s
}

func (s *ListTeamResponseBodyResultTagList) SetName(v string) *ListTeamResponseBodyResultTagList {
	s.Name = &v
	return s
}

func (s *ListTeamResponseBodyResultTagList) SetValueList(v []*ListTeamResponseBodyResultTagListValueList) *ListTeamResponseBodyResultTagList {
	s.ValueList = v
	return s
}

type ListTeamResponseBodyResultTagListValueList struct {
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListTeamResponseBodyResultTagListValueList) String() string {
	return tea.Prettify(s)
}

func (s ListTeamResponseBodyResultTagListValueList) GoString() string {
	return s.String()
}

func (s *ListTeamResponseBodyResultTagListValueList) SetCode(v string) *ListTeamResponseBodyResultTagListValueList {
	s.Code = &v
	return s
}

func (s *ListTeamResponseBodyResultTagListValueList) SetName(v string) *ListTeamResponseBodyResultTagListValueList {
	s.Name = &v
	return s
}

type ListTeamResponse struct {
	Headers    map[string]*string    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListTeamResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListTeamResponse) String() string {
	return tea.Prettify(s)
}

func (s ListTeamResponse) GoString() string {
	return s.String()
}

func (s *ListTeamResponse) SetHeaders(v map[string]*string) *ListTeamResponse {
	s.Headers = v
	return s
}

func (s *ListTeamResponse) SetStatusCode(v int32) *ListTeamResponse {
	s.StatusCode = &v
	return s
}

func (s *ListTeamResponse) SetBody(v *ListTeamResponseBody) *ListTeamResponse {
	s.Body = v
	return s
}

type ManageTeamMemberHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ManageTeamMemberHeaders) String() string {
	return tea.Prettify(s)
}

func (s ManageTeamMemberHeaders) GoString() string {
	return s.String()
}

func (s *ManageTeamMemberHeaders) SetCommonHeaders(v map[string]*string) *ManageTeamMemberHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ManageTeamMemberHeaders) SetXAcsDingtalkAccessToken(v string) *ManageTeamMemberHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ManageTeamMemberRequest struct {
	AddMembers    *ManageTeamMemberRequestAddMembers    `json:"addMembers,omitempty" xml:"addMembers,omitempty" type:"Struct"`
	RemoveMembers *ManageTeamMemberRequestRemoveMembers `json:"removeMembers,omitempty" xml:"removeMembers,omitempty" type:"Struct"`
	// This parameter is required.
	TeamCode *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
}

func (s ManageTeamMemberRequest) String() string {
	return tea.Prettify(s)
}

func (s ManageTeamMemberRequest) GoString() string {
	return s.String()
}

func (s *ManageTeamMemberRequest) SetAddMembers(v *ManageTeamMemberRequestAddMembers) *ManageTeamMemberRequest {
	s.AddMembers = v
	return s
}

func (s *ManageTeamMemberRequest) SetRemoveMembers(v *ManageTeamMemberRequestRemoveMembers) *ManageTeamMemberRequest {
	s.RemoveMembers = v
	return s
}

func (s *ManageTeamMemberRequest) SetTeamCode(v string) *ManageTeamMemberRequest {
	s.TeamCode = &v
	return s
}

type ManageTeamMemberRequestAddMembers struct {
	AdminUserIds []*string `json:"adminUserIds,omitempty" xml:"adminUserIds,omitempty" type:"Repeated"`
	UserIds      []*string `json:"userIds,omitempty" xml:"userIds,omitempty" type:"Repeated"`
}

func (s ManageTeamMemberRequestAddMembers) String() string {
	return tea.Prettify(s)
}

func (s ManageTeamMemberRequestAddMembers) GoString() string {
	return s.String()
}

func (s *ManageTeamMemberRequestAddMembers) SetAdminUserIds(v []*string) *ManageTeamMemberRequestAddMembers {
	s.AdminUserIds = v
	return s
}

func (s *ManageTeamMemberRequestAddMembers) SetUserIds(v []*string) *ManageTeamMemberRequestAddMembers {
	s.UserIds = v
	return s
}

type ManageTeamMemberRequestRemoveMembers struct {
	AdminUserIds []*string `json:"adminUserIds,omitempty" xml:"adminUserIds,omitempty" type:"Repeated"`
	UserIds      []*string `json:"userIds,omitempty" xml:"userIds,omitempty" type:"Repeated"`
}

func (s ManageTeamMemberRequestRemoveMembers) String() string {
	return tea.Prettify(s)
}

func (s ManageTeamMemberRequestRemoveMembers) GoString() string {
	return s.String()
}

func (s *ManageTeamMemberRequestRemoveMembers) SetAdminUserIds(v []*string) *ManageTeamMemberRequestRemoveMembers {
	s.AdminUserIds = v
	return s
}

func (s *ManageTeamMemberRequestRemoveMembers) SetUserIds(v []*string) *ManageTeamMemberRequestRemoveMembers {
	s.UserIds = v
	return s
}

type ManageTeamMemberResponseBody struct {
	Result *bool `json:"result,omitempty" xml:"result,omitempty"`
}

func (s ManageTeamMemberResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ManageTeamMemberResponseBody) GoString() string {
	return s.String()
}

func (s *ManageTeamMemberResponseBody) SetResult(v bool) *ManageTeamMemberResponseBody {
	s.Result = &v
	return s
}

type ManageTeamMemberResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ManageTeamMemberResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ManageTeamMemberResponse) String() string {
	return tea.Prettify(s)
}

func (s ManageTeamMemberResponse) GoString() string {
	return s.String()
}

func (s *ManageTeamMemberResponse) SetHeaders(v map[string]*string) *ManageTeamMemberResponse {
	s.Headers = v
	return s
}

func (s *ManageTeamMemberResponse) SetStatusCode(v int32) *ManageTeamMemberResponse {
	s.StatusCode = &v
	return s
}

func (s *ManageTeamMemberResponse) SetBody(v *ManageTeamMemberResponseBody) *ManageTeamMemberResponse {
	s.Body = v
	return s
}

type PageKanjianRecordAnalysisHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s PageKanjianRecordAnalysisHeaders) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordAnalysisHeaders) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordAnalysisHeaders) SetCommonHeaders(v map[string]*string) *PageKanjianRecordAnalysisHeaders {
	s.CommonHeaders = v
	return s
}

func (s *PageKanjianRecordAnalysisHeaders) SetXAcsDingtalkAccessToken(v string) *PageKanjianRecordAnalysisHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type PageKanjianRecordAnalysisRequest struct {
	// example:
	//
	// cGc6bzE
	Cursor *string `json:"cursor,omitempty" xml:"cursor,omitempty"`
	// example:
	//
	// 1
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// record0001
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
}

func (s PageKanjianRecordAnalysisRequest) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordAnalysisRequest) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordAnalysisRequest) SetCursor(v string) *PageKanjianRecordAnalysisRequest {
	s.Cursor = &v
	return s
}

func (s *PageKanjianRecordAnalysisRequest) SetPageSize(v int64) *PageKanjianRecordAnalysisRequest {
	s.PageSize = &v
	return s
}

func (s *PageKanjianRecordAnalysisRequest) SetRecordId(v string) *PageKanjianRecordAnalysisRequest {
	s.RecordId = &v
	return s
}

type PageKanjianRecordAnalysisResponseBody struct {
	Result *PageKanjianRecordAnalysisResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s PageKanjianRecordAnalysisResponseBody) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordAnalysisResponseBody) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordAnalysisResponseBody) SetResult(v *PageKanjianRecordAnalysisResponseBodyResult) *PageKanjianRecordAnalysisResponseBody {
	s.Result = v
	return s
}

type PageKanjianRecordAnalysisResponseBodyResult struct {
	Details []*PageKanjianRecordAnalysisResponseBodyResultDetails `json:"details,omitempty" xml:"details,omitempty" type:"Repeated"`
	// example:
	//
	// exec0001
	ExecutionId *string `json:"executionId,omitempty" xml:"executionId,omitempty"`
	HasMore     *bool   `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	// example:
	//
	// cGc6bzE
	NextCursor *string `json:"nextCursor,omitempty" xml:"nextCursor,omitempty"`
	// example:
	//
	// record0001
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
}

func (s PageKanjianRecordAnalysisResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordAnalysisResponseBodyResult) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordAnalysisResponseBodyResult) SetDetails(v []*PageKanjianRecordAnalysisResponseBodyResultDetails) *PageKanjianRecordAnalysisResponseBodyResult {
	s.Details = v
	return s
}

func (s *PageKanjianRecordAnalysisResponseBodyResult) SetExecutionId(v string) *PageKanjianRecordAnalysisResponseBodyResult {
	s.ExecutionId = &v
	return s
}

func (s *PageKanjianRecordAnalysisResponseBodyResult) SetHasMore(v bool) *PageKanjianRecordAnalysisResponseBodyResult {
	s.HasMore = &v
	return s
}

func (s *PageKanjianRecordAnalysisResponseBodyResult) SetNextCursor(v string) *PageKanjianRecordAnalysisResponseBodyResult {
	s.NextCursor = &v
	return s
}

func (s *PageKanjianRecordAnalysisResponseBodyResult) SetRecordId(v string) *PageKanjianRecordAnalysisResponseBodyResult {
	s.RecordId = &v
	return s
}

type PageKanjianRecordAnalysisResponseBodyResultDetails struct {
	Items []*PageKanjianRecordAnalysisResponseBodyResultDetailsItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// example:
	//
	// 12000
	TimestampMs *int64 `json:"timestampMs,omitempty" xml:"timestampMs,omitempty"`
}

func (s PageKanjianRecordAnalysisResponseBodyResultDetails) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordAnalysisResponseBodyResultDetails) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordAnalysisResponseBodyResultDetails) SetItems(v []*PageKanjianRecordAnalysisResponseBodyResultDetailsItems) *PageKanjianRecordAnalysisResponseBodyResultDetails {
	s.Items = v
	return s
}

func (s *PageKanjianRecordAnalysisResponseBodyResultDetails) SetTimestampMs(v int64) *PageKanjianRecordAnalysisResponseBodyResultDetails {
	s.TimestampMs = &v
	return s
}

type PageKanjianRecordAnalysisResponseBodyResultDetailsItems struct {
	// example:
	//
	// shelf ok
	AsrText *string `json:"asrText,omitempty" xml:"asrText,omitempty"`
	// example:
	//
	// shelf is tidy
	Description *string   `json:"description,omitempty" xml:"description,omitempty"`
	KeyFrames   []*string `json:"keyFrames,omitempty" xml:"keyFrames,omitempty" type:"Repeated"`
	// example:
	//
	// item0001
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// example:
	//
	// true
	Result *string `json:"result,omitempty" xml:"result,omitempty"`
	// example:
	//
	// shelf-check
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
}

func (s PageKanjianRecordAnalysisResponseBodyResultDetailsItems) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordAnalysisResponseBodyResultDetailsItems) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordAnalysisResponseBodyResultDetailsItems) SetAsrText(v string) *PageKanjianRecordAnalysisResponseBodyResultDetailsItems {
	s.AsrText = &v
	return s
}

func (s *PageKanjianRecordAnalysisResponseBodyResultDetailsItems) SetDescription(v string) *PageKanjianRecordAnalysisResponseBodyResultDetailsItems {
	s.Description = &v
	return s
}

func (s *PageKanjianRecordAnalysisResponseBodyResultDetailsItems) SetKeyFrames(v []*string) *PageKanjianRecordAnalysisResponseBodyResultDetailsItems {
	s.KeyFrames = v
	return s
}

func (s *PageKanjianRecordAnalysisResponseBodyResultDetailsItems) SetName(v string) *PageKanjianRecordAnalysisResponseBodyResultDetailsItems {
	s.Name = &v
	return s
}

func (s *PageKanjianRecordAnalysisResponseBodyResultDetailsItems) SetResult(v string) *PageKanjianRecordAnalysisResponseBodyResultDetailsItems {
	s.Result = &v
	return s
}

func (s *PageKanjianRecordAnalysisResponseBodyResultDetailsItems) SetTaskName(v string) *PageKanjianRecordAnalysisResponseBodyResultDetailsItems {
	s.TaskName = &v
	return s
}

type PageKanjianRecordAnalysisResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PageKanjianRecordAnalysisResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PageKanjianRecordAnalysisResponse) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordAnalysisResponse) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordAnalysisResponse) SetHeaders(v map[string]*string) *PageKanjianRecordAnalysisResponse {
	s.Headers = v
	return s
}

func (s *PageKanjianRecordAnalysisResponse) SetStatusCode(v int32) *PageKanjianRecordAnalysisResponse {
	s.StatusCode = &v
	return s
}

func (s *PageKanjianRecordAnalysisResponse) SetBody(v *PageKanjianRecordAnalysisResponseBody) *PageKanjianRecordAnalysisResponse {
	s.Body = v
	return s
}

type PageKanjianRecordProcessHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s PageKanjianRecordProcessHeaders) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordProcessHeaders) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordProcessHeaders) SetCommonHeaders(v map[string]*string) *PageKanjianRecordProcessHeaders {
	s.CommonHeaders = v
	return s
}

func (s *PageKanjianRecordProcessHeaders) SetXAcsDingtalkAccessToken(v string) *PageKanjianRecordProcessHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type PageKanjianRecordProcessRequest struct {
	// example:
	//
	// o1
	Cursor   *string `json:"cursor,omitempty" xml:"cursor,omitempty"`
	PageSize *int64  `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// record0001
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
}

func (s PageKanjianRecordProcessRequest) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordProcessRequest) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordProcessRequest) SetCursor(v string) *PageKanjianRecordProcessRequest {
	s.Cursor = &v
	return s
}

func (s *PageKanjianRecordProcessRequest) SetPageSize(v int64) *PageKanjianRecordProcessRequest {
	s.PageSize = &v
	return s
}

func (s *PageKanjianRecordProcessRequest) SetRecordId(v string) *PageKanjianRecordProcessRequest {
	s.RecordId = &v
	return s
}

type PageKanjianRecordProcessResponseBody struct {
	Result *PageKanjianRecordProcessResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s PageKanjianRecordProcessResponseBody) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordProcessResponseBody) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordProcessResponseBody) SetResult(v *PageKanjianRecordProcessResponseBodyResult) *PageKanjianRecordProcessResponseBody {
	s.Result = v
	return s
}

type PageKanjianRecordProcessResponseBodyResult struct {
	Events []*PageKanjianRecordProcessResponseBodyResultEvents `json:"events,omitempty" xml:"events,omitempty" type:"Repeated"`
	// example:
	//
	// exec0001
	ExecutionId *string `json:"executionId,omitempty" xml:"executionId,omitempty"`
	HasMore     *bool   `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	// example:
	//
	// o1
	NextCursor *string `json:"nextCursor,omitempty" xml:"nextCursor,omitempty"`
	// example:
	//
	// record0001
	RecordId *string                                               `json:"recordId,omitempty" xml:"recordId,omitempty"`
	Segments []*PageKanjianRecordProcessResponseBodyResultSegments `json:"segments,omitempty" xml:"segments,omitempty" type:"Repeated"`
}

func (s PageKanjianRecordProcessResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordProcessResponseBodyResult) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordProcessResponseBodyResult) SetEvents(v []*PageKanjianRecordProcessResponseBodyResultEvents) *PageKanjianRecordProcessResponseBodyResult {
	s.Events = v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResult) SetExecutionId(v string) *PageKanjianRecordProcessResponseBodyResult {
	s.ExecutionId = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResult) SetHasMore(v bool) *PageKanjianRecordProcessResponseBodyResult {
	s.HasMore = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResult) SetNextCursor(v string) *PageKanjianRecordProcessResponseBodyResult {
	s.NextCursor = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResult) SetRecordId(v string) *PageKanjianRecordProcessResponseBodyResult {
	s.RecordId = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResult) SetSegments(v []*PageKanjianRecordProcessResponseBodyResultSegments) *PageKanjianRecordProcessResponseBodyResult {
	s.Segments = v
	return s
}

type PageKanjianRecordProcessResponseBodyResultEvents struct {
	// example:
	//
	// normal
	AttentionPriority *string `json:"attentionPriority,omitempty" xml:"attentionPriority,omitempty"`
	// example:
	//
	// entrance
	ChapterTitle *string `json:"chapterTitle,omitempty" xml:"chapterTitle,omitempty"`
	// example:
	//
	// shelf is tidy
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// example:
	//
	// event0001
	EventId *string                                                   `json:"eventId,omitempty" xml:"eventId,omitempty"`
	Images  []*PageKanjianRecordProcessResponseBodyResultEventsImages `json:"images,omitempty" xml:"images,omitempty" type:"Repeated"`
	// example:
	//
	// 12000
	KeyFrameMs *int64 `json:"keyFrameMs,omitempty" xml:"keyFrameMs,omitempty"`
	// example:
	//
	// segment0001
	ParentSegmentId *string `json:"parentSegmentId,omitempty" xml:"parentSegmentId,omitempty"`
	// example:
	//
	// shelf
	SubjectLabel *string `json:"subjectLabel,omitempty" xml:"subjectLabel,omitempty"`
	// example:
	//
	// 15000
	TimestampEndMs *int64 `json:"timestampEndMs,omitempty" xml:"timestampEndMs,omitempty"`
	// example:
	//
	// 10000
	TimestampStartMs *int64 `json:"timestampStartMs,omitempty" xml:"timestampStartMs,omitempty"`
}

func (s PageKanjianRecordProcessResponseBodyResultEvents) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordProcessResponseBodyResultEvents) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordProcessResponseBodyResultEvents) SetAttentionPriority(v string) *PageKanjianRecordProcessResponseBodyResultEvents {
	s.AttentionPriority = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultEvents) SetChapterTitle(v string) *PageKanjianRecordProcessResponseBodyResultEvents {
	s.ChapterTitle = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultEvents) SetDescription(v string) *PageKanjianRecordProcessResponseBodyResultEvents {
	s.Description = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultEvents) SetEventId(v string) *PageKanjianRecordProcessResponseBodyResultEvents {
	s.EventId = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultEvents) SetImages(v []*PageKanjianRecordProcessResponseBodyResultEventsImages) *PageKanjianRecordProcessResponseBodyResultEvents {
	s.Images = v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultEvents) SetKeyFrameMs(v int64) *PageKanjianRecordProcessResponseBodyResultEvents {
	s.KeyFrameMs = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultEvents) SetParentSegmentId(v string) *PageKanjianRecordProcessResponseBodyResultEvents {
	s.ParentSegmentId = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultEvents) SetSubjectLabel(v string) *PageKanjianRecordProcessResponseBodyResultEvents {
	s.SubjectLabel = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultEvents) SetTimestampEndMs(v int64) *PageKanjianRecordProcessResponseBodyResultEvents {
	s.TimestampEndMs = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultEvents) SetTimestampStartMs(v int64) *PageKanjianRecordProcessResponseBodyResultEvents {
	s.TimestampStartMs = &v
	return s
}

type PageKanjianRecordProcessResponseBodyResultEventsImages struct {
	// example:
	//
	// 12000
	Timestamp *int64 `json:"timestamp,omitempty" xml:"timestamp,omitempty"`
	// example:
	//
	// https://example.com/frame.jpg
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s PageKanjianRecordProcessResponseBodyResultEventsImages) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordProcessResponseBodyResultEventsImages) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordProcessResponseBodyResultEventsImages) SetTimestamp(v int64) *PageKanjianRecordProcessResponseBodyResultEventsImages {
	s.Timestamp = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultEventsImages) SetUrl(v string) *PageKanjianRecordProcessResponseBodyResultEventsImages {
	s.Url = &v
	return s
}

type PageKanjianRecordProcessResponseBodyResultSegments struct {
	ChildEventIds []*string `json:"childEventIds,omitempty" xml:"childEventIds,omitempty" type:"Repeated"`
	// example:
	//
	// check the shelf
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// example:
	//
	// shelf-area
	SegmentArea *string `json:"segmentArea,omitempty" xml:"segmentArea,omitempty"`
	// example:
	//
	// seg0001
	SegmentId     *string                                                            `json:"segmentId,omitempty" xml:"segmentId,omitempty"`
	TimeIntervals []*PageKanjianRecordProcessResponseBodyResultSegmentsTimeIntervals `json:"timeIntervals,omitempty" xml:"timeIntervals,omitempty" type:"Repeated"`
}

func (s PageKanjianRecordProcessResponseBodyResultSegments) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordProcessResponseBodyResultSegments) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordProcessResponseBodyResultSegments) SetChildEventIds(v []*string) *PageKanjianRecordProcessResponseBodyResultSegments {
	s.ChildEventIds = v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultSegments) SetDescription(v string) *PageKanjianRecordProcessResponseBodyResultSegments {
	s.Description = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultSegments) SetSegmentArea(v string) *PageKanjianRecordProcessResponseBodyResultSegments {
	s.SegmentArea = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultSegments) SetSegmentId(v string) *PageKanjianRecordProcessResponseBodyResultSegments {
	s.SegmentId = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultSegments) SetTimeIntervals(v []*PageKanjianRecordProcessResponseBodyResultSegmentsTimeIntervals) *PageKanjianRecordProcessResponseBodyResultSegments {
	s.TimeIntervals = v
	return s
}

type PageKanjianRecordProcessResponseBodyResultSegmentsTimeIntervals struct {
	// example:
	//
	// 60000
	EndMs *int64 `json:"endMs,omitempty" xml:"endMs,omitempty"`
	// example:
	//
	// 0
	StartMs *int64 `json:"startMs,omitempty" xml:"startMs,omitempty"`
}

func (s PageKanjianRecordProcessResponseBodyResultSegmentsTimeIntervals) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordProcessResponseBodyResultSegmentsTimeIntervals) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordProcessResponseBodyResultSegmentsTimeIntervals) SetEndMs(v int64) *PageKanjianRecordProcessResponseBodyResultSegmentsTimeIntervals {
	s.EndMs = &v
	return s
}

func (s *PageKanjianRecordProcessResponseBodyResultSegmentsTimeIntervals) SetStartMs(v int64) *PageKanjianRecordProcessResponseBodyResultSegmentsTimeIntervals {
	s.StartMs = &v
	return s
}

type PageKanjianRecordProcessResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PageKanjianRecordProcessResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PageKanjianRecordProcessResponse) String() string {
	return tea.Prettify(s)
}

func (s PageKanjianRecordProcessResponse) GoString() string {
	return s.String()
}

func (s *PageKanjianRecordProcessResponse) SetHeaders(v map[string]*string) *PageKanjianRecordProcessResponse {
	s.Headers = v
	return s
}

func (s *PageKanjianRecordProcessResponse) SetStatusCode(v int32) *PageKanjianRecordProcessResponse {
	s.StatusCode = &v
	return s
}

func (s *PageKanjianRecordProcessResponse) SetBody(v *PageKanjianRecordProcessResponseBody) *PageKanjianRecordProcessResponse {
	s.Body = v
	return s
}

type QueryAsrTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryAsrTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryAsrTaskHeaders) GoString() string {
	return s.String()
}

func (s *QueryAsrTaskHeaders) SetCommonHeaders(v map[string]*string) *QueryAsrTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryAsrTaskHeaders) SetXAcsDingtalkAccessToken(v string) *QueryAsrTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryAsrTaskRequest struct {
	MaxResults *int32  `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken  *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// This parameter is required.
	TaskId  *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s QueryAsrTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAsrTaskRequest) GoString() string {
	return s.String()
}

func (s *QueryAsrTaskRequest) SetMaxResults(v int32) *QueryAsrTaskRequest {
	s.MaxResults = &v
	return s
}

func (s *QueryAsrTaskRequest) SetNextToken(v string) *QueryAsrTaskRequest {
	s.NextToken = &v
	return s
}

func (s *QueryAsrTaskRequest) SetTaskId(v string) *QueryAsrTaskRequest {
	s.TaskId = &v
	return s
}

func (s *QueryAsrTaskRequest) SetUnionId(v string) *QueryAsrTaskRequest {
	s.UnionId = &v
	return s
}

type QueryAsrTaskResponseBody struct {
	ErrorCode *string                         `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                         `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	Result    *QueryAsrTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success   *bool                           `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryAsrTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryAsrTaskResponseBody) GoString() string {
	return s.String()
}

func (s *QueryAsrTaskResponseBody) SetErrorCode(v string) *QueryAsrTaskResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *QueryAsrTaskResponseBody) SetErrorMsg(v string) *QueryAsrTaskResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *QueryAsrTaskResponseBody) SetResult(v *QueryAsrTaskResponseBodyResult) *QueryAsrTaskResponseBody {
	s.Result = v
	return s
}

func (s *QueryAsrTaskResponseBody) SetSuccess(v bool) *QueryAsrTaskResponseBody {
	s.Success = &v
	return s
}

type QueryAsrTaskResponseBodyResult struct {
	BizKey     *string                                   `json:"bizKey,omitempty" xml:"bizKey,omitempty"`
	NextToken  *string                                   `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	ResultInfo *QueryAsrTaskResponseBodyResultResultInfo `json:"resultInfo,omitempty" xml:"resultInfo,omitempty" type:"Struct"`
	TaskId     *string                                   `json:"taskId,omitempty" xml:"taskId,omitempty"`
	TaskStatus *string                                   `json:"taskStatus,omitempty" xml:"taskStatus,omitempty"`
}

func (s QueryAsrTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryAsrTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryAsrTaskResponseBodyResult) SetBizKey(v string) *QueryAsrTaskResponseBodyResult {
	s.BizKey = &v
	return s
}

func (s *QueryAsrTaskResponseBodyResult) SetNextToken(v string) *QueryAsrTaskResponseBodyResult {
	s.NextToken = &v
	return s
}

func (s *QueryAsrTaskResponseBodyResult) SetResultInfo(v *QueryAsrTaskResponseBodyResultResultInfo) *QueryAsrTaskResponseBodyResult {
	s.ResultInfo = v
	return s
}

func (s *QueryAsrTaskResponseBodyResult) SetTaskId(v string) *QueryAsrTaskResponseBodyResult {
	s.TaskId = &v
	return s
}

func (s *QueryAsrTaskResponseBodyResult) SetTaskStatus(v string) *QueryAsrTaskResponseBodyResult {
	s.TaskStatus = &v
	return s
}

type QueryAsrTaskResponseBodyResultResultInfo struct {
	ParagraphList []*QueryAsrTaskResponseBodyResultResultInfoParagraphList `json:"paragraphList,omitempty" xml:"paragraphList,omitempty" type:"Repeated"`
}

func (s QueryAsrTaskResponseBodyResultResultInfo) String() string {
	return tea.Prettify(s)
}

func (s QueryAsrTaskResponseBodyResultResultInfo) GoString() string {
	return s.String()
}

func (s *QueryAsrTaskResponseBodyResultResultInfo) SetParagraphList(v []*QueryAsrTaskResponseBodyResultResultInfoParagraphList) *QueryAsrTaskResponseBodyResultResultInfo {
	s.ParagraphList = v
	return s
}

type QueryAsrTaskResponseBodyResultResultInfoParagraphList struct {
	EndTime      *int64                                                               `json:"endTime,omitempty" xml:"endTime,omitempty"`
	Paragraph    *string                                                              `json:"paragraph,omitempty" xml:"paragraph,omitempty"`
	SentenceList []*QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList `json:"sentenceList,omitempty" xml:"sentenceList,omitempty" type:"Repeated"`
	SpeakerId    *string                                                              `json:"speakerId,omitempty" xml:"speakerId,omitempty"`
	StartTime    *int64                                                               `json:"startTime,omitempty" xml:"startTime,omitempty"`
}

func (s QueryAsrTaskResponseBodyResultResultInfoParagraphList) String() string {
	return tea.Prettify(s)
}

func (s QueryAsrTaskResponseBodyResultResultInfoParagraphList) GoString() string {
	return s.String()
}

func (s *QueryAsrTaskResponseBodyResultResultInfoParagraphList) SetEndTime(v int64) *QueryAsrTaskResponseBodyResultResultInfoParagraphList {
	s.EndTime = &v
	return s
}

func (s *QueryAsrTaskResponseBodyResultResultInfoParagraphList) SetParagraph(v string) *QueryAsrTaskResponseBodyResultResultInfoParagraphList {
	s.Paragraph = &v
	return s
}

func (s *QueryAsrTaskResponseBodyResultResultInfoParagraphList) SetSentenceList(v []*QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList) *QueryAsrTaskResponseBodyResultResultInfoParagraphList {
	s.SentenceList = v
	return s
}

func (s *QueryAsrTaskResponseBodyResultResultInfoParagraphList) SetSpeakerId(v string) *QueryAsrTaskResponseBodyResultResultInfoParagraphList {
	s.SpeakerId = &v
	return s
}

func (s *QueryAsrTaskResponseBodyResultResultInfoParagraphList) SetStartTime(v int64) *QueryAsrTaskResponseBodyResultResultInfoParagraphList {
	s.StartTime = &v
	return s
}

type QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList struct {
	EndTime   *int64                                                                       `json:"endTime,omitempty" xml:"endTime,omitempty"`
	Sentence  *string                                                                      `json:"sentence,omitempty" xml:"sentence,omitempty"`
	StartTime *int64                                                                       `json:"startTime,omitempty" xml:"startTime,omitempty"`
	WordList  []*QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceListWordList `json:"wordList,omitempty" xml:"wordList,omitempty" type:"Repeated"`
}

func (s QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList) String() string {
	return tea.Prettify(s)
}

func (s QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList) GoString() string {
	return s.String()
}

func (s *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList) SetEndTime(v int64) *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList {
	s.EndTime = &v
	return s
}

func (s *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList) SetSentence(v string) *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList {
	s.Sentence = &v
	return s
}

func (s *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList) SetStartTime(v int64) *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList {
	s.StartTime = &v
	return s
}

func (s *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList) SetWordList(v []*QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceListWordList) *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceList {
	s.WordList = v
	return s
}

type QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceListWordList struct {
	EndTime   *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	StartTime *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	Text      *string `json:"text,omitempty" xml:"text,omitempty"`
}

func (s QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceListWordList) String() string {
	return tea.Prettify(s)
}

func (s QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceListWordList) GoString() string {
	return s.String()
}

func (s *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceListWordList) SetEndTime(v int64) *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceListWordList {
	s.EndTime = &v
	return s
}

func (s *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceListWordList) SetStartTime(v int64) *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceListWordList {
	s.StartTime = &v
	return s
}

func (s *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceListWordList) SetText(v string) *QueryAsrTaskResponseBodyResultResultInfoParagraphListSentenceListWordList {
	s.Text = &v
	return s
}

type QueryAsrTaskResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryAsrTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryAsrTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAsrTaskResponse) GoString() string {
	return s.String()
}

func (s *QueryAsrTaskResponse) SetHeaders(v map[string]*string) *QueryAsrTaskResponse {
	s.Headers = v
	return s
}

func (s *QueryAsrTaskResponse) SetStatusCode(v int32) *QueryAsrTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryAsrTaskResponse) SetBody(v *QueryAsrTaskResponseBody) *QueryAsrTaskResponse {
	s.Body = v
	return s
}

type QueryAudioFileHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryAudioFileHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryAudioFileHeaders) GoString() string {
	return s.String()
}

func (s *QueryAudioFileHeaders) SetCommonHeaders(v map[string]*string) *QueryAudioFileHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryAudioFileHeaders) SetXAcsDingtalkAccessToken(v string) *QueryAudioFileHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryAudioFileRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// A1
	DeviceType   *string `json:"deviceType,omitempty" xml:"deviceType,omitempty"`
	EndTimestamp *int64  `json:"endTimestamp,omitempty" xml:"endTimestamp,omitempty"`
	// example:
	//
	// 5
	MaxResults *int32  `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken  *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// This parameter is required.
	Sn             *string `json:"sn,omitempty" xml:"sn,omitempty"`
	StartTimestamp *int64  `json:"startTimestamp,omitempty" xml:"startTimestamp,omitempty"`
}

func (s QueryAudioFileRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAudioFileRequest) GoString() string {
	return s.String()
}

func (s *QueryAudioFileRequest) SetDeviceType(v string) *QueryAudioFileRequest {
	s.DeviceType = &v
	return s
}

func (s *QueryAudioFileRequest) SetEndTimestamp(v int64) *QueryAudioFileRequest {
	s.EndTimestamp = &v
	return s
}

func (s *QueryAudioFileRequest) SetMaxResults(v int32) *QueryAudioFileRequest {
	s.MaxResults = &v
	return s
}

func (s *QueryAudioFileRequest) SetNextToken(v string) *QueryAudioFileRequest {
	s.NextToken = &v
	return s
}

func (s *QueryAudioFileRequest) SetSn(v string) *QueryAudioFileRequest {
	s.Sn = &v
	return s
}

func (s *QueryAudioFileRequest) SetStartTimestamp(v int64) *QueryAudioFileRequest {
	s.StartTimestamp = &v
	return s
}

type QueryAudioFileResponseBody struct {
	NextToken  *string                             `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	Result     []*QueryAudioFileResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
	TotalCount *int64                              `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s QueryAudioFileResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryAudioFileResponseBody) GoString() string {
	return s.String()
}

func (s *QueryAudioFileResponseBody) SetNextToken(v string) *QueryAudioFileResponseBody {
	s.NextToken = &v
	return s
}

func (s *QueryAudioFileResponseBody) SetResult(v []*QueryAudioFileResponseBodyResult) *QueryAudioFileResponseBody {
	s.Result = v
	return s
}

func (s *QueryAudioFileResponseBody) SetTotalCount(v int64) *QueryAudioFileResponseBody {
	s.TotalCount = &v
	return s
}

type QueryAudioFileResponseBodyResult struct {
	Attributes    map[string]interface{} `json:"attributes,omitempty" xml:"attributes,omitempty"`
	CreateTime    *int64                 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	CreatorUserId *string                `json:"creatorUserId,omitempty" xml:"creatorUserId,omitempty"`
	Duration      *int64                 `json:"duration,omitempty" xml:"duration,omitempty"`
	FileId        *string                `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName      *string                `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize      *int64                 `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	Sn            *string                `json:"sn,omitempty" xml:"sn,omitempty"`
}

func (s QueryAudioFileResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryAudioFileResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryAudioFileResponseBodyResult) SetAttributes(v map[string]interface{}) *QueryAudioFileResponseBodyResult {
	s.Attributes = v
	return s
}

func (s *QueryAudioFileResponseBodyResult) SetCreateTime(v int64) *QueryAudioFileResponseBodyResult {
	s.CreateTime = &v
	return s
}

func (s *QueryAudioFileResponseBodyResult) SetCreatorUserId(v string) *QueryAudioFileResponseBodyResult {
	s.CreatorUserId = &v
	return s
}

func (s *QueryAudioFileResponseBodyResult) SetDuration(v int64) *QueryAudioFileResponseBodyResult {
	s.Duration = &v
	return s
}

func (s *QueryAudioFileResponseBodyResult) SetFileId(v string) *QueryAudioFileResponseBodyResult {
	s.FileId = &v
	return s
}

func (s *QueryAudioFileResponseBodyResult) SetFileName(v string) *QueryAudioFileResponseBodyResult {
	s.FileName = &v
	return s
}

func (s *QueryAudioFileResponseBodyResult) SetFileSize(v int64) *QueryAudioFileResponseBodyResult {
	s.FileSize = &v
	return s
}

func (s *QueryAudioFileResponseBodyResult) SetSn(v string) *QueryAudioFileResponseBodyResult {
	s.Sn = &v
	return s
}

type QueryAudioFileResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryAudioFileResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryAudioFileResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAudioFileResponse) GoString() string {
	return s.String()
}

func (s *QueryAudioFileResponse) SetHeaders(v map[string]*string) *QueryAudioFileResponse {
	s.Headers = v
	return s
}

func (s *QueryAudioFileResponse) SetStatusCode(v int32) *QueryAudioFileResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryAudioFileResponse) SetBody(v *QueryAudioFileResponseBody) *QueryAudioFileResponse {
	s.Body = v
	return s
}

type QueryDeviceDetailHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryDeviceDetailHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceDetailHeaders) GoString() string {
	return s.String()
}

func (s *QueryDeviceDetailHeaders) SetCommonHeaders(v map[string]*string) *QueryDeviceDetailHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryDeviceDetailHeaders) SetXAcsDingtalkAccessToken(v string) *QueryDeviceDetailHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryDeviceDetailRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// A1
	DeviceType *string `json:"deviceType,omitempty" xml:"deviceType,omitempty"`
	// This parameter is required.
	SnList []*string `json:"snList,omitempty" xml:"snList,omitempty" type:"Repeated"`
}

func (s QueryDeviceDetailRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceDetailRequest) GoString() string {
	return s.String()
}

func (s *QueryDeviceDetailRequest) SetDeviceType(v string) *QueryDeviceDetailRequest {
	s.DeviceType = &v
	return s
}

func (s *QueryDeviceDetailRequest) SetSnList(v []*string) *QueryDeviceDetailRequest {
	s.SnList = v
	return s
}

type QueryDeviceDetailResponseBody struct {
	Result []*QueryDeviceDetailResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
}

func (s QueryDeviceDetailResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceDetailResponseBody) GoString() string {
	return s.String()
}

func (s *QueryDeviceDetailResponseBody) SetResult(v []*QueryDeviceDetailResponseBodyResult) *QueryDeviceDetailResponseBody {
	s.Result = v
	return s
}

type QueryDeviceDetailResponseBodyResult struct {
	BindTimestamp *int64  `json:"bindTimestamp,omitempty" xml:"bindTimestamp,omitempty"`
	DeviceName    *string `json:"deviceName,omitempty" xml:"deviceName,omitempty"`
	Sn            *string `json:"sn,omitempty" xml:"sn,omitempty"`
	UserId        *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QueryDeviceDetailResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceDetailResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryDeviceDetailResponseBodyResult) SetBindTimestamp(v int64) *QueryDeviceDetailResponseBodyResult {
	s.BindTimestamp = &v
	return s
}

func (s *QueryDeviceDetailResponseBodyResult) SetDeviceName(v string) *QueryDeviceDetailResponseBodyResult {
	s.DeviceName = &v
	return s
}

func (s *QueryDeviceDetailResponseBodyResult) SetSn(v string) *QueryDeviceDetailResponseBodyResult {
	s.Sn = &v
	return s
}

func (s *QueryDeviceDetailResponseBodyResult) SetUserId(v string) *QueryDeviceDetailResponseBodyResult {
	s.UserId = &v
	return s
}

type QueryDeviceDetailResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryDeviceDetailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryDeviceDetailResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceDetailResponse) GoString() string {
	return s.String()
}

func (s *QueryDeviceDetailResponse) SetHeaders(v map[string]*string) *QueryDeviceDetailResponse {
	s.Headers = v
	return s
}

func (s *QueryDeviceDetailResponse) SetStatusCode(v int32) *QueryDeviceDetailResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryDeviceDetailResponse) SetBody(v *QueryDeviceDetailResponseBody) *QueryDeviceDetailResponse {
	s.Body = v
	return s
}

type QueryDeviceStatusHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryDeviceStatusHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceStatusHeaders) GoString() string {
	return s.String()
}

func (s *QueryDeviceStatusHeaders) SetCommonHeaders(v map[string]*string) *QueryDeviceStatusHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryDeviceStatusHeaders) SetXAcsDingtalkAccessToken(v string) *QueryDeviceStatusHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryDeviceStatusRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// A1
	DeviceType *string `json:"deviceType,omitempty" xml:"deviceType,omitempty"`
	// This parameter is required.
	SnList []*string `json:"snList,omitempty" xml:"snList,omitempty" type:"Repeated"`
}

func (s QueryDeviceStatusRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceStatusRequest) GoString() string {
	return s.String()
}

func (s *QueryDeviceStatusRequest) SetDeviceType(v string) *QueryDeviceStatusRequest {
	s.DeviceType = &v
	return s
}

func (s *QueryDeviceStatusRequest) SetSnList(v []*string) *QueryDeviceStatusRequest {
	s.SnList = v
	return s
}

type QueryDeviceStatusResponseBody struct {
	Result []*QueryDeviceStatusResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
}

func (s QueryDeviceStatusResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceStatusResponseBody) GoString() string {
	return s.String()
}

func (s *QueryDeviceStatusResponseBody) SetResult(v []*QueryDeviceStatusResponseBodyResult) *QueryDeviceStatusResponseBody {
	s.Result = v
	return s
}

type QueryDeviceStatusResponseBodyResult struct {
	Battery            *QueryDeviceStatusResponseBodyResultBattery            `json:"battery,omitempty" xml:"battery,omitempty" type:"Struct"`
	Firmware           *QueryDeviceStatusResponseBodyResultFirmware           `json:"firmware,omitempty" xml:"firmware,omitempty" type:"Struct"`
	RecordingStartTime *QueryDeviceStatusResponseBodyResultRecordingStartTime `json:"recordingStartTime,omitempty" xml:"recordingStartTime,omitempty" type:"Struct"`
	Sn                 *string                                                `json:"sn,omitempty" xml:"sn,omitempty"`
	Status             *QueryDeviceStatusResponseBodyResultStatus             `json:"status,omitempty" xml:"status,omitempty" type:"Struct"`
}

func (s QueryDeviceStatusResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceStatusResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryDeviceStatusResponseBodyResult) SetBattery(v *QueryDeviceStatusResponseBodyResultBattery) *QueryDeviceStatusResponseBodyResult {
	s.Battery = v
	return s
}

func (s *QueryDeviceStatusResponseBodyResult) SetFirmware(v *QueryDeviceStatusResponseBodyResultFirmware) *QueryDeviceStatusResponseBodyResult {
	s.Firmware = v
	return s
}

func (s *QueryDeviceStatusResponseBodyResult) SetRecordingStartTime(v *QueryDeviceStatusResponseBodyResultRecordingStartTime) *QueryDeviceStatusResponseBodyResult {
	s.RecordingStartTime = v
	return s
}

func (s *QueryDeviceStatusResponseBodyResult) SetSn(v string) *QueryDeviceStatusResponseBodyResult {
	s.Sn = &v
	return s
}

func (s *QueryDeviceStatusResponseBodyResult) SetStatus(v *QueryDeviceStatusResponseBodyResultStatus) *QueryDeviceStatusResponseBodyResult {
	s.Status = v
	return s
}

type QueryDeviceStatusResponseBodyResultBattery struct {
	Timestamp *int64 `json:"timestamp,omitempty" xml:"timestamp,omitempty"`
	Value     *int32 `json:"value,omitempty" xml:"value,omitempty"`
}

func (s QueryDeviceStatusResponseBodyResultBattery) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceStatusResponseBodyResultBattery) GoString() string {
	return s.String()
}

func (s *QueryDeviceStatusResponseBodyResultBattery) SetTimestamp(v int64) *QueryDeviceStatusResponseBodyResultBattery {
	s.Timestamp = &v
	return s
}

func (s *QueryDeviceStatusResponseBodyResultBattery) SetValue(v int32) *QueryDeviceStatusResponseBodyResultBattery {
	s.Value = &v
	return s
}

type QueryDeviceStatusResponseBodyResultFirmware struct {
	Timestamp *int64  `json:"timestamp,omitempty" xml:"timestamp,omitempty"`
	Value     *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s QueryDeviceStatusResponseBodyResultFirmware) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceStatusResponseBodyResultFirmware) GoString() string {
	return s.String()
}

func (s *QueryDeviceStatusResponseBodyResultFirmware) SetTimestamp(v int64) *QueryDeviceStatusResponseBodyResultFirmware {
	s.Timestamp = &v
	return s
}

func (s *QueryDeviceStatusResponseBodyResultFirmware) SetValue(v string) *QueryDeviceStatusResponseBodyResultFirmware {
	s.Value = &v
	return s
}

type QueryDeviceStatusResponseBodyResultRecordingStartTime struct {
	Timestamp *int64 `json:"timestamp,omitempty" xml:"timestamp,omitempty"`
	Value     *int64 `json:"value,omitempty" xml:"value,omitempty"`
}

func (s QueryDeviceStatusResponseBodyResultRecordingStartTime) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceStatusResponseBodyResultRecordingStartTime) GoString() string {
	return s.String()
}

func (s *QueryDeviceStatusResponseBodyResultRecordingStartTime) SetTimestamp(v int64) *QueryDeviceStatusResponseBodyResultRecordingStartTime {
	s.Timestamp = &v
	return s
}

func (s *QueryDeviceStatusResponseBodyResultRecordingStartTime) SetValue(v int64) *QueryDeviceStatusResponseBodyResultRecordingStartTime {
	s.Value = &v
	return s
}

type QueryDeviceStatusResponseBodyResultStatus struct {
	Timestamp *int64  `json:"timestamp,omitempty" xml:"timestamp,omitempty"`
	Value     *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s QueryDeviceStatusResponseBodyResultStatus) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceStatusResponseBodyResultStatus) GoString() string {
	return s.String()
}

func (s *QueryDeviceStatusResponseBodyResultStatus) SetTimestamp(v int64) *QueryDeviceStatusResponseBodyResultStatus {
	s.Timestamp = &v
	return s
}

func (s *QueryDeviceStatusResponseBodyResultStatus) SetValue(v string) *QueryDeviceStatusResponseBodyResultStatus {
	s.Value = &v
	return s
}

type QueryDeviceStatusResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryDeviceStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryDeviceStatusResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceStatusResponse) GoString() string {
	return s.String()
}

func (s *QueryDeviceStatusResponse) SetHeaders(v map[string]*string) *QueryDeviceStatusResponse {
	s.Headers = v
	return s
}

func (s *QueryDeviceStatusResponse) SetStatusCode(v int32) *QueryDeviceStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryDeviceStatusResponse) SetBody(v *QueryDeviceStatusResponseBody) *QueryDeviceStatusResponse {
	s.Body = v
	return s
}

type QueryFileInfoByMinutesIdHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryFileInfoByMinutesIdHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryFileInfoByMinutesIdHeaders) GoString() string {
	return s.String()
}

func (s *QueryFileInfoByMinutesIdHeaders) SetCommonHeaders(v map[string]*string) *QueryFileInfoByMinutesIdHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryFileInfoByMinutesIdHeaders) SetXAcsDingtalkAccessToken(v string) *QueryFileInfoByMinutesIdHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryFileInfoByMinutesIdRequest struct {
	// This parameter is required.
	MinutesId *string `json:"minutesId,omitempty" xml:"minutesId,omitempty"`
}

func (s QueryFileInfoByMinutesIdRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryFileInfoByMinutesIdRequest) GoString() string {
	return s.String()
}

func (s *QueryFileInfoByMinutesIdRequest) SetMinutesId(v string) *QueryFileInfoByMinutesIdRequest {
	s.MinutesId = &v
	return s
}

type QueryFileInfoByMinutesIdResponseBody struct {
	Result *QueryFileInfoByMinutesIdResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s QueryFileInfoByMinutesIdResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryFileInfoByMinutesIdResponseBody) GoString() string {
	return s.String()
}

func (s *QueryFileInfoByMinutesIdResponseBody) SetResult(v *QueryFileInfoByMinutesIdResponseBodyResult) *QueryFileInfoByMinutesIdResponseBody {
	s.Result = v
	return s
}

type QueryFileInfoByMinutesIdResponseBodyResult struct {
	Attributes    map[string]interface{} `json:"attributes,omitempty" xml:"attributes,omitempty"`
	CreateTime    *int64                 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	CreatorUserId *string                `json:"creatorUserId,omitempty" xml:"creatorUserId,omitempty"`
	Duration      *int64                 `json:"duration,omitempty" xml:"duration,omitempty"`
	FileId        *string                `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName      *string                `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize      *int64                 `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	Sn            *string                `json:"sn,omitempty" xml:"sn,omitempty"`
}

func (s QueryFileInfoByMinutesIdResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryFileInfoByMinutesIdResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryFileInfoByMinutesIdResponseBodyResult) SetAttributes(v map[string]interface{}) *QueryFileInfoByMinutesIdResponseBodyResult {
	s.Attributes = v
	return s
}

func (s *QueryFileInfoByMinutesIdResponseBodyResult) SetCreateTime(v int64) *QueryFileInfoByMinutesIdResponseBodyResult {
	s.CreateTime = &v
	return s
}

func (s *QueryFileInfoByMinutesIdResponseBodyResult) SetCreatorUserId(v string) *QueryFileInfoByMinutesIdResponseBodyResult {
	s.CreatorUserId = &v
	return s
}

func (s *QueryFileInfoByMinutesIdResponseBodyResult) SetDuration(v int64) *QueryFileInfoByMinutesIdResponseBodyResult {
	s.Duration = &v
	return s
}

func (s *QueryFileInfoByMinutesIdResponseBodyResult) SetFileId(v string) *QueryFileInfoByMinutesIdResponseBodyResult {
	s.FileId = &v
	return s
}

func (s *QueryFileInfoByMinutesIdResponseBodyResult) SetFileName(v string) *QueryFileInfoByMinutesIdResponseBodyResult {
	s.FileName = &v
	return s
}

func (s *QueryFileInfoByMinutesIdResponseBodyResult) SetFileSize(v int64) *QueryFileInfoByMinutesIdResponseBodyResult {
	s.FileSize = &v
	return s
}

func (s *QueryFileInfoByMinutesIdResponseBodyResult) SetSn(v string) *QueryFileInfoByMinutesIdResponseBodyResult {
	s.Sn = &v
	return s
}

type QueryFileInfoByMinutesIdResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryFileInfoByMinutesIdResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryFileInfoByMinutesIdResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryFileInfoByMinutesIdResponse) GoString() string {
	return s.String()
}

func (s *QueryFileInfoByMinutesIdResponse) SetHeaders(v map[string]*string) *QueryFileInfoByMinutesIdResponse {
	s.Headers = v
	return s
}

func (s *QueryFileInfoByMinutesIdResponse) SetStatusCode(v int32) *QueryFileInfoByMinutesIdResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryFileInfoByMinutesIdResponse) SetBody(v *QueryFileInfoByMinutesIdResponseBody) *QueryFileInfoByMinutesIdResponse {
	s.Body = v
	return s
}

type QueryRawAudioFileHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryRawAudioFileHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryRawAudioFileHeaders) GoString() string {
	return s.String()
}

func (s *QueryRawAudioFileHeaders) SetCommonHeaders(v map[string]*string) *QueryRawAudioFileHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryRawAudioFileHeaders) SetXAcsDingtalkAccessToken(v string) *QueryRawAudioFileHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryRawAudioFileRequest struct {
	EndTimestamp *int64  `json:"endTimestamp,omitempty" xml:"endTimestamp,omitempty"`
	MaxResults   *int32  `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken    *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// This parameter is required.
	Sn             *string `json:"sn,omitempty" xml:"sn,omitempty"`
	StartTimestamp *int64  `json:"startTimestamp,omitempty" xml:"startTimestamp,omitempty"`
}

func (s QueryRawAudioFileRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryRawAudioFileRequest) GoString() string {
	return s.String()
}

func (s *QueryRawAudioFileRequest) SetEndTimestamp(v int64) *QueryRawAudioFileRequest {
	s.EndTimestamp = &v
	return s
}

func (s *QueryRawAudioFileRequest) SetMaxResults(v int32) *QueryRawAudioFileRequest {
	s.MaxResults = &v
	return s
}

func (s *QueryRawAudioFileRequest) SetNextToken(v string) *QueryRawAudioFileRequest {
	s.NextToken = &v
	return s
}

func (s *QueryRawAudioFileRequest) SetSn(v string) *QueryRawAudioFileRequest {
	s.Sn = &v
	return s
}

func (s *QueryRawAudioFileRequest) SetStartTimestamp(v int64) *QueryRawAudioFileRequest {
	s.StartTimestamp = &v
	return s
}

type QueryRawAudioFileResponseBody struct {
	NextToken  *string                                `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	Result     []*QueryRawAudioFileResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
	TotalCount *int64                                 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s QueryRawAudioFileResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryRawAudioFileResponseBody) GoString() string {
	return s.String()
}

func (s *QueryRawAudioFileResponseBody) SetNextToken(v string) *QueryRawAudioFileResponseBody {
	s.NextToken = &v
	return s
}

func (s *QueryRawAudioFileResponseBody) SetResult(v []*QueryRawAudioFileResponseBodyResult) *QueryRawAudioFileResponseBody {
	s.Result = v
	return s
}

func (s *QueryRawAudioFileResponseBody) SetTotalCount(v int64) *QueryRawAudioFileResponseBody {
	s.TotalCount = &v
	return s
}

type QueryRawAudioFileResponseBodyResult struct {
	CreateTime    *int64  `json:"createTime,omitempty" xml:"createTime,omitempty"`
	CreatorUserId *string `json:"creatorUserId,omitempty" xml:"creatorUserId,omitempty"`
	Duration      *int64  `json:"duration,omitempty" xml:"duration,omitempty"`
	FileId        *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName      *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize      *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	Sn            *string `json:"sn,omitempty" xml:"sn,omitempty"`
}

func (s QueryRawAudioFileResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryRawAudioFileResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryRawAudioFileResponseBodyResult) SetCreateTime(v int64) *QueryRawAudioFileResponseBodyResult {
	s.CreateTime = &v
	return s
}

func (s *QueryRawAudioFileResponseBodyResult) SetCreatorUserId(v string) *QueryRawAudioFileResponseBodyResult {
	s.CreatorUserId = &v
	return s
}

func (s *QueryRawAudioFileResponseBodyResult) SetDuration(v int64) *QueryRawAudioFileResponseBodyResult {
	s.Duration = &v
	return s
}

func (s *QueryRawAudioFileResponseBodyResult) SetFileId(v string) *QueryRawAudioFileResponseBodyResult {
	s.FileId = &v
	return s
}

func (s *QueryRawAudioFileResponseBodyResult) SetFileName(v string) *QueryRawAudioFileResponseBodyResult {
	s.FileName = &v
	return s
}

func (s *QueryRawAudioFileResponseBodyResult) SetFileSize(v int64) *QueryRawAudioFileResponseBodyResult {
	s.FileSize = &v
	return s
}

func (s *QueryRawAudioFileResponseBodyResult) SetSn(v string) *QueryRawAudioFileResponseBodyResult {
	s.Sn = &v
	return s
}

type QueryRawAudioFileResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryRawAudioFileResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryRawAudioFileResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryRawAudioFileResponse) GoString() string {
	return s.String()
}

func (s *QueryRawAudioFileResponse) SetHeaders(v map[string]*string) *QueryRawAudioFileResponse {
	s.Headers = v
	return s
}

func (s *QueryRawAudioFileResponse) SetStatusCode(v int32) *QueryRawAudioFileResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryRawAudioFileResponse) SetBody(v *QueryRawAudioFileResponseBody) *QueryRawAudioFileResponse {
	s.Body = v
	return s
}

type QuerySalesInsightsHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QuerySalesInsightsHeaders) String() string {
	return tea.Prettify(s)
}

func (s QuerySalesInsightsHeaders) GoString() string {
	return s.String()
}

func (s *QuerySalesInsightsHeaders) SetCommonHeaders(v map[string]*string) *QuerySalesInsightsHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QuerySalesInsightsHeaders) SetXAcsDingtalkAccessToken(v string) *QuerySalesInsightsHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QuerySalesInsightsRequest struct {
	AnalysisDate *string   `json:"analysisDate,omitempty" xml:"analysisDate,omitempty"`
	UserIdList   []*string `json:"userIdList,omitempty" xml:"userIdList,omitempty" type:"Repeated"`
}

func (s QuerySalesInsightsRequest) String() string {
	return tea.Prettify(s)
}

func (s QuerySalesInsightsRequest) GoString() string {
	return s.String()
}

func (s *QuerySalesInsightsRequest) SetAnalysisDate(v string) *QuerySalesInsightsRequest {
	s.AnalysisDate = &v
	return s
}

func (s *QuerySalesInsightsRequest) SetUserIdList(v []*string) *QuerySalesInsightsRequest {
	s.UserIdList = v
	return s
}

type QuerySalesInsightsShrinkRequest struct {
	AnalysisDate     *string `json:"analysisDate,omitempty" xml:"analysisDate,omitempty"`
	UserIdListShrink *string `json:"userIdList,omitempty" xml:"userIdList,omitempty"`
}

func (s QuerySalesInsightsShrinkRequest) String() string {
	return tea.Prettify(s)
}

func (s QuerySalesInsightsShrinkRequest) GoString() string {
	return s.String()
}

func (s *QuerySalesInsightsShrinkRequest) SetAnalysisDate(v string) *QuerySalesInsightsShrinkRequest {
	s.AnalysisDate = &v
	return s
}

func (s *QuerySalesInsightsShrinkRequest) SetUserIdListShrink(v string) *QuerySalesInsightsShrinkRequest {
	s.UserIdListShrink = &v
	return s
}

type QuerySalesInsightsResponseBody struct {
	Result []*QuerySalesInsightsResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
}

func (s QuerySalesInsightsResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QuerySalesInsightsResponseBody) GoString() string {
	return s.String()
}

func (s *QuerySalesInsightsResponseBody) SetResult(v []*QuerySalesInsightsResponseBodyResult) *QuerySalesInsightsResponseBody {
	s.Result = v
	return s
}

type QuerySalesInsightsResponseBodyResult struct {
	AnalysisDate    *string                                              `json:"analysisDate,omitempty" xml:"analysisDate,omitempty"`
	CapabilityRadar *QuerySalesInsightsResponseBodyResultCapabilityRadar `json:"capabilityRadar,omitempty" xml:"capabilityRadar,omitempty" type:"Struct"`
	InsightList     []*QuerySalesInsightsResponseBodyResultInsightList   `json:"insightList,omitempty" xml:"insightList,omitempty" type:"Repeated"`
	TeamCode        *string                                              `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
	UserId          *string                                              `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QuerySalesInsightsResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QuerySalesInsightsResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QuerySalesInsightsResponseBodyResult) SetAnalysisDate(v string) *QuerySalesInsightsResponseBodyResult {
	s.AnalysisDate = &v
	return s
}

func (s *QuerySalesInsightsResponseBodyResult) SetCapabilityRadar(v *QuerySalesInsightsResponseBodyResultCapabilityRadar) *QuerySalesInsightsResponseBodyResult {
	s.CapabilityRadar = v
	return s
}

func (s *QuerySalesInsightsResponseBodyResult) SetInsightList(v []*QuerySalesInsightsResponseBodyResultInsightList) *QuerySalesInsightsResponseBodyResult {
	s.InsightList = v
	return s
}

func (s *QuerySalesInsightsResponseBodyResult) SetTeamCode(v string) *QuerySalesInsightsResponseBodyResult {
	s.TeamCode = &v
	return s
}

func (s *QuerySalesInsightsResponseBodyResult) SetUserId(v string) *QuerySalesInsightsResponseBodyResult {
	s.UserId = &v
	return s
}

type QuerySalesInsightsResponseBodyResultCapabilityRadar struct {
	Dimensions []*QuerySalesInsightsResponseBodyResultCapabilityRadarDimensions `json:"dimensions,omitempty" xml:"dimensions,omitempty" type:"Repeated"`
}

func (s QuerySalesInsightsResponseBodyResultCapabilityRadar) String() string {
	return tea.Prettify(s)
}

func (s QuerySalesInsightsResponseBodyResultCapabilityRadar) GoString() string {
	return s.String()
}

func (s *QuerySalesInsightsResponseBodyResultCapabilityRadar) SetDimensions(v []*QuerySalesInsightsResponseBodyResultCapabilityRadarDimensions) *QuerySalesInsightsResponseBodyResultCapabilityRadar {
	s.Dimensions = v
	return s
}

type QuerySalesInsightsResponseBodyResultCapabilityRadarDimensions struct {
	Label *string  `json:"label,omitempty" xml:"label,omitempty"`
	Score *float32 `json:"score,omitempty" xml:"score,omitempty"`
}

func (s QuerySalesInsightsResponseBodyResultCapabilityRadarDimensions) String() string {
	return tea.Prettify(s)
}

func (s QuerySalesInsightsResponseBodyResultCapabilityRadarDimensions) GoString() string {
	return s.String()
}

func (s *QuerySalesInsightsResponseBodyResultCapabilityRadarDimensions) SetLabel(v string) *QuerySalesInsightsResponseBodyResultCapabilityRadarDimensions {
	s.Label = &v
	return s
}

func (s *QuerySalesInsightsResponseBodyResultCapabilityRadarDimensions) SetScore(v float32) *QuerySalesInsightsResponseBodyResultCapabilityRadarDimensions {
	s.Score = &v
	return s
}

type QuerySalesInsightsResponseBodyResultInsightList struct {
	CommonSummary []*QuerySalesInsightsResponseBodyResultInsightListCommonSummary `json:"commonSummary,omitempty" xml:"commonSummary,omitempty" type:"Repeated"`
	Name          *string                                                         `json:"name,omitempty" xml:"name,omitempty"`
}

func (s QuerySalesInsightsResponseBodyResultInsightList) String() string {
	return tea.Prettify(s)
}

func (s QuerySalesInsightsResponseBodyResultInsightList) GoString() string {
	return s.String()
}

func (s *QuerySalesInsightsResponseBodyResultInsightList) SetCommonSummary(v []*QuerySalesInsightsResponseBodyResultInsightListCommonSummary) *QuerySalesInsightsResponseBodyResultInsightList {
	s.CommonSummary = v
	return s
}

func (s *QuerySalesInsightsResponseBodyResultInsightList) SetName(v string) *QuerySalesInsightsResponseBodyResultInsightList {
	s.Name = &v
	return s
}

type QuerySalesInsightsResponseBodyResultInsightListCommonSummary struct {
	Content      *string `json:"content,omitempty" xml:"content,omitempty"`
	Name         *string `json:"name,omitempty" xml:"name,omitempty"`
	Priority     *string `json:"priority,omitempty" xml:"priority,omitempty"`
	PriorityText *string `json:"priorityText,omitempty" xml:"priorityText,omitempty"`
}

func (s QuerySalesInsightsResponseBodyResultInsightListCommonSummary) String() string {
	return tea.Prettify(s)
}

func (s QuerySalesInsightsResponseBodyResultInsightListCommonSummary) GoString() string {
	return s.String()
}

func (s *QuerySalesInsightsResponseBodyResultInsightListCommonSummary) SetContent(v string) *QuerySalesInsightsResponseBodyResultInsightListCommonSummary {
	s.Content = &v
	return s
}

func (s *QuerySalesInsightsResponseBodyResultInsightListCommonSummary) SetName(v string) *QuerySalesInsightsResponseBodyResultInsightListCommonSummary {
	s.Name = &v
	return s
}

func (s *QuerySalesInsightsResponseBodyResultInsightListCommonSummary) SetPriority(v string) *QuerySalesInsightsResponseBodyResultInsightListCommonSummary {
	s.Priority = &v
	return s
}

func (s *QuerySalesInsightsResponseBodyResultInsightListCommonSummary) SetPriorityText(v string) *QuerySalesInsightsResponseBodyResultInsightListCommonSummary {
	s.PriorityText = &v
	return s
}

type QuerySalesInsightsResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QuerySalesInsightsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QuerySalesInsightsResponse) String() string {
	return tea.Prettify(s)
}

func (s QuerySalesInsightsResponse) GoString() string {
	return s.String()
}

func (s *QuerySalesInsightsResponse) SetHeaders(v map[string]*string) *QuerySalesInsightsResponse {
	s.Headers = v
	return s
}

func (s *QuerySalesInsightsResponse) SetStatusCode(v int32) *QuerySalesInsightsResponse {
	s.StatusCode = &v
	return s
}

func (s *QuerySalesInsightsResponse) SetBody(v *QuerySalesInsightsResponseBody) *QuerySalesInsightsResponse {
	s.Body = v
	return s
}

type QueryServiceRecordLocationHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryServiceRecordLocationHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryServiceRecordLocationHeaders) GoString() string {
	return s.String()
}

func (s *QueryServiceRecordLocationHeaders) SetCommonHeaders(v map[string]*string) *QueryServiceRecordLocationHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryServiceRecordLocationHeaders) SetXAcsDingtalkAccessToken(v string) *QueryServiceRecordLocationHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryServiceRecordLocationRequest struct {
	LocationAmountLimit *int64    `json:"locationAmountLimit,omitempty" xml:"locationAmountLimit,omitempty"`
	RecordIdList        []*string `json:"recordIdList,omitempty" xml:"recordIdList,omitempty" type:"Repeated"`
}

func (s QueryServiceRecordLocationRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryServiceRecordLocationRequest) GoString() string {
	return s.String()
}

func (s *QueryServiceRecordLocationRequest) SetLocationAmountLimit(v int64) *QueryServiceRecordLocationRequest {
	s.LocationAmountLimit = &v
	return s
}

func (s *QueryServiceRecordLocationRequest) SetRecordIdList(v []*string) *QueryServiceRecordLocationRequest {
	s.RecordIdList = v
	return s
}

type QueryServiceRecordLocationShrinkRequest struct {
	LocationAmountLimit *int64  `json:"locationAmountLimit,omitempty" xml:"locationAmountLimit,omitempty"`
	RecordIdListShrink  *string `json:"recordIdList,omitempty" xml:"recordIdList,omitempty"`
}

func (s QueryServiceRecordLocationShrinkRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryServiceRecordLocationShrinkRequest) GoString() string {
	return s.String()
}

func (s *QueryServiceRecordLocationShrinkRequest) SetLocationAmountLimit(v int64) *QueryServiceRecordLocationShrinkRequest {
	s.LocationAmountLimit = &v
	return s
}

func (s *QueryServiceRecordLocationShrinkRequest) SetRecordIdListShrink(v string) *QueryServiceRecordLocationShrinkRequest {
	s.RecordIdListShrink = &v
	return s
}

type QueryServiceRecordLocationResponseBody struct {
	Result []*QueryServiceRecordLocationResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
}

func (s QueryServiceRecordLocationResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryServiceRecordLocationResponseBody) GoString() string {
	return s.String()
}

func (s *QueryServiceRecordLocationResponseBody) SetResult(v []*QueryServiceRecordLocationResponseBodyResult) *QueryServiceRecordLocationResponseBody {
	s.Result = v
	return s
}

type QueryServiceRecordLocationResponseBodyResult struct {
	Locations []*QueryServiceRecordLocationResponseBodyResultLocations `json:"locations,omitempty" xml:"locations,omitempty" type:"Repeated"`
	RecordId  *string                                                  `json:"recordId,omitempty" xml:"recordId,omitempty"`
}

func (s QueryServiceRecordLocationResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryServiceRecordLocationResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryServiceRecordLocationResponseBodyResult) SetLocations(v []*QueryServiceRecordLocationResponseBodyResultLocations) *QueryServiceRecordLocationResponseBodyResult {
	s.Locations = v
	return s
}

func (s *QueryServiceRecordLocationResponseBodyResult) SetRecordId(v string) *QueryServiceRecordLocationResponseBodyResult {
	s.RecordId = &v
	return s
}

type QueryServiceRecordLocationResponseBodyResultLocations struct {
	Latitude  *string `json:"latitude,omitempty" xml:"latitude,omitempty"`
	Longitude *string `json:"longitude,omitempty" xml:"longitude,omitempty"`
	Time      *int64  `json:"time,omitempty" xml:"time,omitempty"`
}

func (s QueryServiceRecordLocationResponseBodyResultLocations) String() string {
	return tea.Prettify(s)
}

func (s QueryServiceRecordLocationResponseBodyResultLocations) GoString() string {
	return s.String()
}

func (s *QueryServiceRecordLocationResponseBodyResultLocations) SetLatitude(v string) *QueryServiceRecordLocationResponseBodyResultLocations {
	s.Latitude = &v
	return s
}

func (s *QueryServiceRecordLocationResponseBodyResultLocations) SetLongitude(v string) *QueryServiceRecordLocationResponseBodyResultLocations {
	s.Longitude = &v
	return s
}

func (s *QueryServiceRecordLocationResponseBodyResultLocations) SetTime(v int64) *QueryServiceRecordLocationResponseBodyResultLocations {
	s.Time = &v
	return s
}

type QueryServiceRecordLocationResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryServiceRecordLocationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryServiceRecordLocationResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryServiceRecordLocationResponse) GoString() string {
	return s.String()
}

func (s *QueryServiceRecordLocationResponse) SetHeaders(v map[string]*string) *QueryServiceRecordLocationResponse {
	s.Headers = v
	return s
}

func (s *QueryServiceRecordLocationResponse) SetStatusCode(v int32) *QueryServiceRecordLocationResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryServiceRecordLocationResponse) SetBody(v *QueryServiceRecordLocationResponseBody) *QueryServiceRecordLocationResponse {
	s.Body = v
	return s
}

type QueryStaffStatisticDataHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryStaffStatisticDataHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryStaffStatisticDataHeaders) GoString() string {
	return s.String()
}

func (s *QueryStaffStatisticDataHeaders) SetCommonHeaders(v map[string]*string) *QueryStaffStatisticDataHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryStaffStatisticDataHeaders) SetXAcsDingtalkAccessToken(v string) *QueryStaffStatisticDataHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryStaffStatisticDataRequest struct {
	// This parameter is required.
	Day        *string `json:"day,omitempty" xml:"day,omitempty"`
	MaxResults *int32  `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken  *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	TeamCode   *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
	UserId     *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QueryStaffStatisticDataRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryStaffStatisticDataRequest) GoString() string {
	return s.String()
}

func (s *QueryStaffStatisticDataRequest) SetDay(v string) *QueryStaffStatisticDataRequest {
	s.Day = &v
	return s
}

func (s *QueryStaffStatisticDataRequest) SetMaxResults(v int32) *QueryStaffStatisticDataRequest {
	s.MaxResults = &v
	return s
}

func (s *QueryStaffStatisticDataRequest) SetNextToken(v string) *QueryStaffStatisticDataRequest {
	s.NextToken = &v
	return s
}

func (s *QueryStaffStatisticDataRequest) SetTeamCode(v string) *QueryStaffStatisticDataRequest {
	s.TeamCode = &v
	return s
}

func (s *QueryStaffStatisticDataRequest) SetUserId(v string) *QueryStaffStatisticDataRequest {
	s.UserId = &v
	return s
}

type QueryStaffStatisticDataResponseBody struct {
	MaxResults *int32                                       `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	NextToken  *string                                      `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	Result     []*QueryStaffStatisticDataResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
	Success    *bool                                        `json:"success,omitempty" xml:"success,omitempty"`
	TotalCount *int64                                       `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s QueryStaffStatisticDataResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryStaffStatisticDataResponseBody) GoString() string {
	return s.String()
}

func (s *QueryStaffStatisticDataResponseBody) SetMaxResults(v int32) *QueryStaffStatisticDataResponseBody {
	s.MaxResults = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBody) SetNextToken(v string) *QueryStaffStatisticDataResponseBody {
	s.NextToken = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBody) SetResult(v []*QueryStaffStatisticDataResponseBodyResult) *QueryStaffStatisticDataResponseBody {
	s.Result = v
	return s
}

func (s *QueryStaffStatisticDataResponseBody) SetSuccess(v bool) *QueryStaffStatisticDataResponseBody {
	s.Success = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBody) SetTotalCount(v int64) *QueryStaffStatisticDataResponseBody {
	s.TotalCount = &v
	return s
}

type QueryStaffStatisticDataResponseBodyResult struct {
	AverageQualityInspectionScorePerService *float64                                                         `json:"averageQualityInspectionScorePerService,omitempty" xml:"averageQualityInspectionScorePerService,omitempty"`
	Day                                     *string                                                          `json:"day,omitempty" xml:"day,omitempty"`
	HighestQualityInspectionScore           *float64                                                         `json:"highestQualityInspectionScore,omitempty" xml:"highestQualityInspectionScore,omitempty"`
	QualityInspectL1Data                    []*QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data `json:"qualityInspectL1Data,omitempty" xml:"qualityInspectL1Data,omitempty" type:"Repeated"`
	SaleSopPercentage                       map[string]interface{}                                           `json:"saleSopPercentage,omitempty" xml:"saleSopPercentage,omitempty"`
	ServiceRecordCount                      *int64                                                           `json:"serviceRecordCount,omitempty" xml:"serviceRecordCount,omitempty"`
	ServiceRecordWithInvalidCount           *int64                                                           `json:"serviceRecordWithInvalidCount,omitempty" xml:"serviceRecordWithInvalidCount,omitempty"`
	StaffName                               *string                                                          `json:"staffName,omitempty" xml:"staffName,omitempty"`
	TeamCode                                *string                                                          `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
	TeamName                                *string                                                          `json:"teamName,omitempty" xml:"teamName,omitempty"`
	TotalServiceTime                        *int64                                                           `json:"totalServiceTime,omitempty" xml:"totalServiceTime,omitempty"`
	UserId                                  *string                                                          `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QueryStaffStatisticDataResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryStaffStatisticDataResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryStaffStatisticDataResponseBodyResult) SetAverageQualityInspectionScorePerService(v float64) *QueryStaffStatisticDataResponseBodyResult {
	s.AverageQualityInspectionScorePerService = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResult) SetDay(v string) *QueryStaffStatisticDataResponseBodyResult {
	s.Day = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResult) SetHighestQualityInspectionScore(v float64) *QueryStaffStatisticDataResponseBodyResult {
	s.HighestQualityInspectionScore = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResult) SetQualityInspectL1Data(v []*QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data) *QueryStaffStatisticDataResponseBodyResult {
	s.QualityInspectL1Data = v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResult) SetSaleSopPercentage(v map[string]interface{}) *QueryStaffStatisticDataResponseBodyResult {
	s.SaleSopPercentage = v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResult) SetServiceRecordCount(v int64) *QueryStaffStatisticDataResponseBodyResult {
	s.ServiceRecordCount = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResult) SetServiceRecordWithInvalidCount(v int64) *QueryStaffStatisticDataResponseBodyResult {
	s.ServiceRecordWithInvalidCount = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResult) SetStaffName(v string) *QueryStaffStatisticDataResponseBodyResult {
	s.StaffName = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResult) SetTeamCode(v string) *QueryStaffStatisticDataResponseBodyResult {
	s.TeamCode = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResult) SetTeamName(v string) *QueryStaffStatisticDataResponseBodyResult {
	s.TeamName = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResult) SetTotalServiceTime(v int64) *QueryStaffStatisticDataResponseBodyResult {
	s.TotalServiceTime = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResult) SetUserId(v string) *QueryStaffStatisticDataResponseBodyResult {
	s.UserId = &v
	return s
}

type QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data struct {
	HitRate     *string `json:"hitRate,omitempty" xml:"hitRate,omitempty"`
	Level1Code  *string `json:"level1Code,omitempty" xml:"level1Code,omitempty"`
	Level1Name  *string `json:"level1Name,omitempty" xml:"level1Name,omitempty"`
	RecordCount *string `json:"recordCount,omitempty" xml:"recordCount,omitempty"`
	SceneCode   *string `json:"sceneCode,omitempty" xml:"sceneCode,omitempty"`
	TotalScore  *string `json:"totalScore,omitempty" xml:"totalScore,omitempty"`
}

func (s QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data) String() string {
	return tea.Prettify(s)
}

func (s QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data) GoString() string {
	return s.String()
}

func (s *QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data) SetHitRate(v string) *QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data {
	s.HitRate = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data) SetLevel1Code(v string) *QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data {
	s.Level1Code = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data) SetLevel1Name(v string) *QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data {
	s.Level1Name = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data) SetRecordCount(v string) *QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data {
	s.RecordCount = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data) SetSceneCode(v string) *QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data {
	s.SceneCode = &v
	return s
}

func (s *QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data) SetTotalScore(v string) *QueryStaffStatisticDataResponseBodyResultQualityInspectL1Data {
	s.TotalScore = &v
	return s
}

type QueryStaffStatisticDataResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryStaffStatisticDataResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryStaffStatisticDataResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryStaffStatisticDataResponse) GoString() string {
	return s.String()
}

func (s *QueryStaffStatisticDataResponse) SetHeaders(v map[string]*string) *QueryStaffStatisticDataResponse {
	s.Headers = v
	return s
}

func (s *QueryStaffStatisticDataResponse) SetStatusCode(v int32) *QueryStaffStatisticDataResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryStaffStatisticDataResponse) SetBody(v *QueryStaffStatisticDataResponseBody) *QueryStaffStatisticDataResponse {
	s.Body = v
	return s
}

type QueryUserBindDeviceLocationHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryUserBindDeviceLocationHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryUserBindDeviceLocationHeaders) GoString() string {
	return s.String()
}

func (s *QueryUserBindDeviceLocationHeaders) SetCommonHeaders(v map[string]*string) *QueryUserBindDeviceLocationHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryUserBindDeviceLocationHeaders) SetXAcsDingtalkAccessToken(v string) *QueryUserBindDeviceLocationHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryUserBindDeviceLocationRequest struct {
	UserIdList []*string `json:"userIdList,omitempty" xml:"userIdList,omitempty" type:"Repeated"`
}

func (s QueryUserBindDeviceLocationRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryUserBindDeviceLocationRequest) GoString() string {
	return s.String()
}

func (s *QueryUserBindDeviceLocationRequest) SetUserIdList(v []*string) *QueryUserBindDeviceLocationRequest {
	s.UserIdList = v
	return s
}

type QueryUserBindDeviceLocationShrinkRequest struct {
	UserIdListShrink *string `json:"userIdList,omitempty" xml:"userIdList,omitempty"`
}

func (s QueryUserBindDeviceLocationShrinkRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryUserBindDeviceLocationShrinkRequest) GoString() string {
	return s.String()
}

func (s *QueryUserBindDeviceLocationShrinkRequest) SetUserIdListShrink(v string) *QueryUserBindDeviceLocationShrinkRequest {
	s.UserIdListShrink = &v
	return s
}

type QueryUserBindDeviceLocationResponseBody struct {
	Result []*QueryUserBindDeviceLocationResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
}

func (s QueryUserBindDeviceLocationResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryUserBindDeviceLocationResponseBody) GoString() string {
	return s.String()
}

func (s *QueryUserBindDeviceLocationResponseBody) SetResult(v []*QueryUserBindDeviceLocationResponseBodyResult) *QueryUserBindDeviceLocationResponseBody {
	s.Result = v
	return s
}

type QueryUserBindDeviceLocationResponseBodyResult struct {
	LatestLocation *QueryUserBindDeviceLocationResponseBodyResultLatestLocation `json:"latestLocation,omitempty" xml:"latestLocation,omitempty" type:"Struct"`
	Sn             *string                                                      `json:"sn,omitempty" xml:"sn,omitempty"`
	UserId         *string                                                      `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QueryUserBindDeviceLocationResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryUserBindDeviceLocationResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryUserBindDeviceLocationResponseBodyResult) SetLatestLocation(v *QueryUserBindDeviceLocationResponseBodyResultLatestLocation) *QueryUserBindDeviceLocationResponseBodyResult {
	s.LatestLocation = v
	return s
}

func (s *QueryUserBindDeviceLocationResponseBodyResult) SetSn(v string) *QueryUserBindDeviceLocationResponseBodyResult {
	s.Sn = &v
	return s
}

func (s *QueryUserBindDeviceLocationResponseBodyResult) SetUserId(v string) *QueryUserBindDeviceLocationResponseBodyResult {
	s.UserId = &v
	return s
}

type QueryUserBindDeviceLocationResponseBodyResultLatestLocation struct {
	Latitude  *string `json:"latitude,omitempty" xml:"latitude,omitempty"`
	Longitude *string `json:"longitude,omitempty" xml:"longitude,omitempty"`
	Time      *int64  `json:"time,omitempty" xml:"time,omitempty"`
}

func (s QueryUserBindDeviceLocationResponseBodyResultLatestLocation) String() string {
	return tea.Prettify(s)
}

func (s QueryUserBindDeviceLocationResponseBodyResultLatestLocation) GoString() string {
	return s.String()
}

func (s *QueryUserBindDeviceLocationResponseBodyResultLatestLocation) SetLatitude(v string) *QueryUserBindDeviceLocationResponseBodyResultLatestLocation {
	s.Latitude = &v
	return s
}

func (s *QueryUserBindDeviceLocationResponseBodyResultLatestLocation) SetLongitude(v string) *QueryUserBindDeviceLocationResponseBodyResultLatestLocation {
	s.Longitude = &v
	return s
}

func (s *QueryUserBindDeviceLocationResponseBodyResultLatestLocation) SetTime(v int64) *QueryUserBindDeviceLocationResponseBodyResultLatestLocation {
	s.Time = &v
	return s
}

type QueryUserBindDeviceLocationResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryUserBindDeviceLocationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryUserBindDeviceLocationResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryUserBindDeviceLocationResponse) GoString() string {
	return s.String()
}

func (s *QueryUserBindDeviceLocationResponse) SetHeaders(v map[string]*string) *QueryUserBindDeviceLocationResponse {
	s.Headers = v
	return s
}

func (s *QueryUserBindDeviceLocationResponse) SetStatusCode(v int32) *QueryUserBindDeviceLocationResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryUserBindDeviceLocationResponse) SetBody(v *QueryUserBindDeviceLocationResponseBody) *QueryUserBindDeviceLocationResponse {
	s.Body = v
	return s
}

type QueryUserDeviceLocationHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryUserDeviceLocationHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryUserDeviceLocationHeaders) GoString() string {
	return s.String()
}

func (s *QueryUserDeviceLocationHeaders) SetCommonHeaders(v map[string]*string) *QueryUserDeviceLocationHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryUserDeviceLocationHeaders) SetXAcsDingtalkAccessToken(v string) *QueryUserDeviceLocationHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryUserDeviceLocationRequest struct {
	// This parameter is required.
	EndTime *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	Sn      *string `json:"sn,omitempty" xml:"sn,omitempty"`
	// This parameter is required.
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// This parameter is required.
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QueryUserDeviceLocationRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryUserDeviceLocationRequest) GoString() string {
	return s.String()
}

func (s *QueryUserDeviceLocationRequest) SetEndTime(v int64) *QueryUserDeviceLocationRequest {
	s.EndTime = &v
	return s
}

func (s *QueryUserDeviceLocationRequest) SetSn(v string) *QueryUserDeviceLocationRequest {
	s.Sn = &v
	return s
}

func (s *QueryUserDeviceLocationRequest) SetStartTime(v int64) *QueryUserDeviceLocationRequest {
	s.StartTime = &v
	return s
}

func (s *QueryUserDeviceLocationRequest) SetUserId(v string) *QueryUserDeviceLocationRequest {
	s.UserId = &v
	return s
}

type QueryUserDeviceLocationResponseBody struct {
	Result *QueryUserDeviceLocationResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s QueryUserDeviceLocationResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryUserDeviceLocationResponseBody) GoString() string {
	return s.String()
}

func (s *QueryUserDeviceLocationResponseBody) SetResult(v *QueryUserDeviceLocationResponseBodyResult) *QueryUserDeviceLocationResponseBody {
	s.Result = v
	return s
}

type QueryUserDeviceLocationResponseBodyResult struct {
	DeviceLocations []*QueryUserDeviceLocationResponseBodyResultDeviceLocations `json:"deviceLocations,omitempty" xml:"deviceLocations,omitempty" type:"Repeated"`
}

func (s QueryUserDeviceLocationResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryUserDeviceLocationResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryUserDeviceLocationResponseBodyResult) SetDeviceLocations(v []*QueryUserDeviceLocationResponseBodyResultDeviceLocations) *QueryUserDeviceLocationResponseBodyResult {
	s.DeviceLocations = v
	return s
}

type QueryUserDeviceLocationResponseBodyResultDeviceLocations struct {
	Locations []*QueryUserDeviceLocationResponseBodyResultDeviceLocationsLocations `json:"locations,omitempty" xml:"locations,omitempty" type:"Repeated"`
	Sn        *string                                                              `json:"sn,omitempty" xml:"sn,omitempty"`
}

func (s QueryUserDeviceLocationResponseBodyResultDeviceLocations) String() string {
	return tea.Prettify(s)
}

func (s QueryUserDeviceLocationResponseBodyResultDeviceLocations) GoString() string {
	return s.String()
}

func (s *QueryUserDeviceLocationResponseBodyResultDeviceLocations) SetLocations(v []*QueryUserDeviceLocationResponseBodyResultDeviceLocationsLocations) *QueryUserDeviceLocationResponseBodyResultDeviceLocations {
	s.Locations = v
	return s
}

func (s *QueryUserDeviceLocationResponseBodyResultDeviceLocations) SetSn(v string) *QueryUserDeviceLocationResponseBodyResultDeviceLocations {
	s.Sn = &v
	return s
}

type QueryUserDeviceLocationResponseBodyResultDeviceLocationsLocations struct {
	Latitude  *string `json:"latitude,omitempty" xml:"latitude,omitempty"`
	Longitude *string `json:"longitude,omitempty" xml:"longitude,omitempty"`
	Time      *string `json:"time,omitempty" xml:"time,omitempty"`
}

func (s QueryUserDeviceLocationResponseBodyResultDeviceLocationsLocations) String() string {
	return tea.Prettify(s)
}

func (s QueryUserDeviceLocationResponseBodyResultDeviceLocationsLocations) GoString() string {
	return s.String()
}

func (s *QueryUserDeviceLocationResponseBodyResultDeviceLocationsLocations) SetLatitude(v string) *QueryUserDeviceLocationResponseBodyResultDeviceLocationsLocations {
	s.Latitude = &v
	return s
}

func (s *QueryUserDeviceLocationResponseBodyResultDeviceLocationsLocations) SetLongitude(v string) *QueryUserDeviceLocationResponseBodyResultDeviceLocationsLocations {
	s.Longitude = &v
	return s
}

func (s *QueryUserDeviceLocationResponseBodyResultDeviceLocationsLocations) SetTime(v string) *QueryUserDeviceLocationResponseBodyResultDeviceLocationsLocations {
	s.Time = &v
	return s
}

type QueryUserDeviceLocationResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryUserDeviceLocationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryUserDeviceLocationResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryUserDeviceLocationResponse) GoString() string {
	return s.String()
}

func (s *QueryUserDeviceLocationResponse) SetHeaders(v map[string]*string) *QueryUserDeviceLocationResponse {
	s.Headers = v
	return s
}

func (s *QueryUserDeviceLocationResponse) SetStatusCode(v int32) *QueryUserDeviceLocationResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryUserDeviceLocationResponse) SetBody(v *QueryUserDeviceLocationResponseBody) *QueryUserDeviceLocationResponse {
	s.Body = v
	return s
}

type StartKanjianRecordingHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s StartKanjianRecordingHeaders) String() string {
	return tea.Prettify(s)
}

func (s StartKanjianRecordingHeaders) GoString() string {
	return s.String()
}

func (s *StartKanjianRecordingHeaders) SetCommonHeaders(v map[string]*string) *StartKanjianRecordingHeaders {
	s.CommonHeaders = v
	return s
}

func (s *StartKanjianRecordingHeaders) SetXAcsDingtalkAccessToken(v string) *StartKanjianRecordingHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type StartKanjianRecordingRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// BV0000000001
	DeviceSn *string `json:"deviceSn,omitempty" xml:"deviceSn,omitempty"`
	// example:
	//
	// task0001
	MainTaskId *string `json:"mainTaskId,omitempty" xml:"mainTaskId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// manager1234
	OperatorUserId *string `json:"operatorUserId,omitempty" xml:"operatorUserId,omitempty"`
	// example:
	//
	// morning-check
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
}

func (s StartKanjianRecordingRequest) String() string {
	return tea.Prettify(s)
}

func (s StartKanjianRecordingRequest) GoString() string {
	return s.String()
}

func (s *StartKanjianRecordingRequest) SetDeviceSn(v string) *StartKanjianRecordingRequest {
	s.DeviceSn = &v
	return s
}

func (s *StartKanjianRecordingRequest) SetMainTaskId(v string) *StartKanjianRecordingRequest {
	s.MainTaskId = &v
	return s
}

func (s *StartKanjianRecordingRequest) SetOperatorUserId(v string) *StartKanjianRecordingRequest {
	s.OperatorUserId = &v
	return s
}

func (s *StartKanjianRecordingRequest) SetTitle(v string) *StartKanjianRecordingRequest {
	s.Title = &v
	return s
}

type StartKanjianRecordingResponseBody struct {
	Result *StartKanjianRecordingResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s StartKanjianRecordingResponseBody) String() string {
	return tea.Prettify(s)
}

func (s StartKanjianRecordingResponseBody) GoString() string {
	return s.String()
}

func (s *StartKanjianRecordingResponseBody) SetResult(v *StartKanjianRecordingResponseBodyResult) *StartKanjianRecordingResponseBody {
	s.Result = v
	return s
}

type StartKanjianRecordingResponseBodyResult struct {
	// example:
	//
	// record0001
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
	// example:
	//
	// session0001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
}

func (s StartKanjianRecordingResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s StartKanjianRecordingResponseBodyResult) GoString() string {
	return s.String()
}

func (s *StartKanjianRecordingResponseBodyResult) SetRecordId(v string) *StartKanjianRecordingResponseBodyResult {
	s.RecordId = &v
	return s
}

func (s *StartKanjianRecordingResponseBodyResult) SetSessionId(v string) *StartKanjianRecordingResponseBodyResult {
	s.SessionId = &v
	return s
}

type StartKanjianRecordingResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *StartKanjianRecordingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StartKanjianRecordingResponse) String() string {
	return tea.Prettify(s)
}

func (s StartKanjianRecordingResponse) GoString() string {
	return s.String()
}

func (s *StartKanjianRecordingResponse) SetHeaders(v map[string]*string) *StartKanjianRecordingResponse {
	s.Headers = v
	return s
}

func (s *StartKanjianRecordingResponse) SetStatusCode(v int32) *StartKanjianRecordingResponse {
	s.StatusCode = &v
	return s
}

func (s *StartKanjianRecordingResponse) SetBody(v *StartKanjianRecordingResponseBody) *StartKanjianRecordingResponse {
	s.Body = v
	return s
}

type StopKanjianRecordingHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s StopKanjianRecordingHeaders) String() string {
	return tea.Prettify(s)
}

func (s StopKanjianRecordingHeaders) GoString() string {
	return s.String()
}

func (s *StopKanjianRecordingHeaders) SetCommonHeaders(v map[string]*string) *StopKanjianRecordingHeaders {
	s.CommonHeaders = v
	return s
}

func (s *StopKanjianRecordingHeaders) SetXAcsDingtalkAccessToken(v string) *StopKanjianRecordingHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type StopKanjianRecordingRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// manager1234
	OperatorUserId *string `json:"operatorUserId,omitempty" xml:"operatorUserId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// session0001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
}

func (s StopKanjianRecordingRequest) String() string {
	return tea.Prettify(s)
}

func (s StopKanjianRecordingRequest) GoString() string {
	return s.String()
}

func (s *StopKanjianRecordingRequest) SetOperatorUserId(v string) *StopKanjianRecordingRequest {
	s.OperatorUserId = &v
	return s
}

func (s *StopKanjianRecordingRequest) SetSessionId(v string) *StopKanjianRecordingRequest {
	s.SessionId = &v
	return s
}

type StopKanjianRecordingResponseBody struct {
	Result *StopKanjianRecordingResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s StopKanjianRecordingResponseBody) String() string {
	return tea.Prettify(s)
}

func (s StopKanjianRecordingResponseBody) GoString() string {
	return s.String()
}

func (s *StopKanjianRecordingResponseBody) SetResult(v *StopKanjianRecordingResponseBodyResult) *StopKanjianRecordingResponseBody {
	s.Result = v
	return s
}

type StopKanjianRecordingResponseBodyResult struct {
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s StopKanjianRecordingResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s StopKanjianRecordingResponseBodyResult) GoString() string {
	return s.String()
}

func (s *StopKanjianRecordingResponseBodyResult) SetSuccess(v bool) *StopKanjianRecordingResponseBodyResult {
	s.Success = &v
	return s
}

type StopKanjianRecordingResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *StopKanjianRecordingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StopKanjianRecordingResponse) String() string {
	return tea.Prettify(s)
}

func (s StopKanjianRecordingResponse) GoString() string {
	return s.String()
}

func (s *StopKanjianRecordingResponse) SetHeaders(v map[string]*string) *StopKanjianRecordingResponse {
	s.Headers = v
	return s
}

func (s *StopKanjianRecordingResponse) SetStatusCode(v int32) *StopKanjianRecordingResponse {
	s.StatusCode = &v
	return s
}

func (s *StopKanjianRecordingResponse) SetBody(v *StopKanjianRecordingResponseBody) *StopKanjianRecordingResponse {
	s.Body = v
	return s
}

type SubmitAgentTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s SubmitAgentTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s SubmitAgentTaskHeaders) GoString() string {
	return s.String()
}

func (s *SubmitAgentTaskHeaders) SetCommonHeaders(v map[string]*string) *SubmitAgentTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *SubmitAgentTaskHeaders) SetXAcsDingtalkAccessToken(v string) *SubmitAgentTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type SubmitAgentTaskRequest struct {
	// This parameter is required.
	AgentCode *string `json:"agentCode,omitempty" xml:"agentCode,omitempty"`
	// This parameter is required.
	BizIdentify *string `json:"bizIdentify,omitempty" xml:"bizIdentify,omitempty"`
	// This parameter is required.
	Input  *string `json:"input,omitempty" xml:"input,omitempty"`
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s SubmitAgentTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s SubmitAgentTaskRequest) GoString() string {
	return s.String()
}

func (s *SubmitAgentTaskRequest) SetAgentCode(v string) *SubmitAgentTaskRequest {
	s.AgentCode = &v
	return s
}

func (s *SubmitAgentTaskRequest) SetBizIdentify(v string) *SubmitAgentTaskRequest {
	s.BizIdentify = &v
	return s
}

func (s *SubmitAgentTaskRequest) SetInput(v string) *SubmitAgentTaskRequest {
	s.Input = &v
	return s
}

func (s *SubmitAgentTaskRequest) SetUserId(v string) *SubmitAgentTaskRequest {
	s.UserId = &v
	return s
}

type SubmitAgentTaskResponseBody struct {
	Result *SubmitAgentTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s SubmitAgentTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s SubmitAgentTaskResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitAgentTaskResponseBody) SetResult(v *SubmitAgentTaskResponseBodyResult) *SubmitAgentTaskResponseBody {
	s.Result = v
	return s
}

type SubmitAgentTaskResponseBodyResult struct {
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s SubmitAgentTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s SubmitAgentTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *SubmitAgentTaskResponseBodyResult) SetTaskId(v string) *SubmitAgentTaskResponseBodyResult {
	s.TaskId = &v
	return s
}

type SubmitAgentTaskResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitAgentTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitAgentTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s SubmitAgentTaskResponse) GoString() string {
	return s.String()
}

func (s *SubmitAgentTaskResponse) SetHeaders(v map[string]*string) *SubmitAgentTaskResponse {
	s.Headers = v
	return s
}

func (s *SubmitAgentTaskResponse) SetStatusCode(v int32) *SubmitAgentTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitAgentTaskResponse) SetBody(v *SubmitAgentTaskResponseBody) *SubmitAgentTaskResponse {
	s.Body = v
	return s
}

type SubmitAsrTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s SubmitAsrTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s SubmitAsrTaskHeaders) GoString() string {
	return s.String()
}

func (s *SubmitAsrTaskHeaders) SetCommonHeaders(v map[string]*string) *SubmitAsrTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *SubmitAsrTaskHeaders) SetXAcsDingtalkAccessToken(v string) *SubmitAsrTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type SubmitAsrTaskRequest struct {
	BizKey *string `json:"bizKey,omitempty" xml:"bizKey,omitempty"`
	// This parameter is required.
	DentryId *string   `json:"dentryId,omitempty" xml:"dentryId,omitempty"`
	Phrases  []*string `json:"phrases,omitempty" xml:"phrases,omitempty" type:"Repeated"`
	// This parameter is required.
	SourceLanguage *string `json:"sourceLanguage,omitempty" xml:"sourceLanguage,omitempty"`
	// This parameter is required.
	SpaceId       *string                            `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
	Transcription *SubmitAsrTaskRequestTranscription `json:"transcription,omitempty" xml:"transcription,omitempty" type:"Struct"`
	// This parameter is required.
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s SubmitAsrTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s SubmitAsrTaskRequest) GoString() string {
	return s.String()
}

func (s *SubmitAsrTaskRequest) SetBizKey(v string) *SubmitAsrTaskRequest {
	s.BizKey = &v
	return s
}

func (s *SubmitAsrTaskRequest) SetDentryId(v string) *SubmitAsrTaskRequest {
	s.DentryId = &v
	return s
}

func (s *SubmitAsrTaskRequest) SetPhrases(v []*string) *SubmitAsrTaskRequest {
	s.Phrases = v
	return s
}

func (s *SubmitAsrTaskRequest) SetSourceLanguage(v string) *SubmitAsrTaskRequest {
	s.SourceLanguage = &v
	return s
}

func (s *SubmitAsrTaskRequest) SetSpaceId(v string) *SubmitAsrTaskRequest {
	s.SpaceId = &v
	return s
}

func (s *SubmitAsrTaskRequest) SetTranscription(v *SubmitAsrTaskRequestTranscription) *SubmitAsrTaskRequest {
	s.Transcription = v
	return s
}

func (s *SubmitAsrTaskRequest) SetUnionId(v string) *SubmitAsrTaskRequest {
	s.UnionId = &v
	return s
}

type SubmitAsrTaskRequestTranscription struct {
	Diarization        *SubmitAsrTaskRequestTranscriptionDiarization `json:"diarization,omitempty" xml:"diarization,omitempty" type:"Struct"`
	DiarizationEnabled *bool                                         `json:"diarizationEnabled,omitempty" xml:"diarizationEnabled,omitempty"`
}

func (s SubmitAsrTaskRequestTranscription) String() string {
	return tea.Prettify(s)
}

func (s SubmitAsrTaskRequestTranscription) GoString() string {
	return s.String()
}

func (s *SubmitAsrTaskRequestTranscription) SetDiarization(v *SubmitAsrTaskRequestTranscriptionDiarization) *SubmitAsrTaskRequestTranscription {
	s.Diarization = v
	return s
}

func (s *SubmitAsrTaskRequestTranscription) SetDiarizationEnabled(v bool) *SubmitAsrTaskRequestTranscription {
	s.DiarizationEnabled = &v
	return s
}

type SubmitAsrTaskRequestTranscriptionDiarization struct {
	SpeakerCount *int64 `json:"speakerCount,omitempty" xml:"speakerCount,omitempty"`
}

func (s SubmitAsrTaskRequestTranscriptionDiarization) String() string {
	return tea.Prettify(s)
}

func (s SubmitAsrTaskRequestTranscriptionDiarization) GoString() string {
	return s.String()
}

func (s *SubmitAsrTaskRequestTranscriptionDiarization) SetSpeakerCount(v int64) *SubmitAsrTaskRequestTranscriptionDiarization {
	s.SpeakerCount = &v
	return s
}

type SubmitAsrTaskResponseBody struct {
	ErrorCode *string                          `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                          `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	Result    *SubmitAsrTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success   *string                          `json:"success,omitempty" xml:"success,omitempty"`
}

func (s SubmitAsrTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s SubmitAsrTaskResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitAsrTaskResponseBody) SetErrorCode(v string) *SubmitAsrTaskResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *SubmitAsrTaskResponseBody) SetErrorMsg(v string) *SubmitAsrTaskResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *SubmitAsrTaskResponseBody) SetResult(v *SubmitAsrTaskResponseBodyResult) *SubmitAsrTaskResponseBody {
	s.Result = v
	return s
}

func (s *SubmitAsrTaskResponseBody) SetSuccess(v string) *SubmitAsrTaskResponseBody {
	s.Success = &v
	return s
}

type SubmitAsrTaskResponseBodyResult struct {
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s SubmitAsrTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s SubmitAsrTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *SubmitAsrTaskResponseBodyResult) SetTaskId(v string) *SubmitAsrTaskResponseBodyResult {
	s.TaskId = &v
	return s
}

type SubmitAsrTaskResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitAsrTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitAsrTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s SubmitAsrTaskResponse) GoString() string {
	return s.String()
}

func (s *SubmitAsrTaskResponse) SetHeaders(v map[string]*string) *SubmitAsrTaskResponse {
	s.Headers = v
	return s
}

func (s *SubmitAsrTaskResponse) SetStatusCode(v int32) *SubmitAsrTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitAsrTaskResponse) SetBody(v *SubmitAsrTaskResponseBody) *SubmitAsrTaskResponse {
	s.Body = v
	return s
}

type SubmitCustomerSplitDataHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s SubmitCustomerSplitDataHeaders) String() string {
	return tea.Prettify(s)
}

func (s SubmitCustomerSplitDataHeaders) GoString() string {
	return s.String()
}

func (s *SubmitCustomerSplitDataHeaders) SetCommonHeaders(v map[string]*string) *SubmitCustomerSplitDataHeaders {
	s.CommonHeaders = v
	return s
}

func (s *SubmitCustomerSplitDataHeaders) SetXAcsDingtalkAccessToken(v string) *SubmitCustomerSplitDataHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type SubmitCustomerSplitDataRequest struct {
	// This parameter is required.
	SplitParams []*SubmitCustomerSplitDataRequestSplitParams `json:"splitParams,omitempty" xml:"splitParams,omitempty" type:"Repeated"`
	// This parameter is required.
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s SubmitCustomerSplitDataRequest) String() string {
	return tea.Prettify(s)
}

func (s SubmitCustomerSplitDataRequest) GoString() string {
	return s.String()
}

func (s *SubmitCustomerSplitDataRequest) SetSplitParams(v []*SubmitCustomerSplitDataRequestSplitParams) *SubmitCustomerSplitDataRequest {
	s.SplitParams = v
	return s
}

func (s *SubmitCustomerSplitDataRequest) SetUserId(v string) *SubmitCustomerSplitDataRequest {
	s.UserId = &v
	return s
}

type SubmitCustomerSplitDataRequestSplitParams struct {
	EndTime    *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	OutBizData *string `json:"outBizData,omitempty" xml:"outBizData,omitempty"`
	// This parameter is required.
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
}

func (s SubmitCustomerSplitDataRequestSplitParams) String() string {
	return tea.Prettify(s)
}

func (s SubmitCustomerSplitDataRequestSplitParams) GoString() string {
	return s.String()
}

func (s *SubmitCustomerSplitDataRequestSplitParams) SetEndTime(v int64) *SubmitCustomerSplitDataRequestSplitParams {
	s.EndTime = &v
	return s
}

func (s *SubmitCustomerSplitDataRequestSplitParams) SetOutBizData(v string) *SubmitCustomerSplitDataRequestSplitParams {
	s.OutBizData = &v
	return s
}

func (s *SubmitCustomerSplitDataRequestSplitParams) SetStartTime(v int64) *SubmitCustomerSplitDataRequestSplitParams {
	s.StartTime = &v
	return s
}

type SubmitCustomerSplitDataShrinkRequest struct {
	// This parameter is required.
	SplitParamsShrink *string `json:"splitParams,omitempty" xml:"splitParams,omitempty"`
	// This parameter is required.
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s SubmitCustomerSplitDataShrinkRequest) String() string {
	return tea.Prettify(s)
}

func (s SubmitCustomerSplitDataShrinkRequest) GoString() string {
	return s.String()
}

func (s *SubmitCustomerSplitDataShrinkRequest) SetSplitParamsShrink(v string) *SubmitCustomerSplitDataShrinkRequest {
	s.SplitParamsShrink = &v
	return s
}

func (s *SubmitCustomerSplitDataShrinkRequest) SetUserId(v string) *SubmitCustomerSplitDataShrinkRequest {
	s.UserId = &v
	return s
}

type SubmitCustomerSplitDataResponseBody struct {
	ErrorMsg *string                                    `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	Result   *SubmitCustomerSplitDataResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success  *bool                                      `json:"success,omitempty" xml:"success,omitempty"`
}

func (s SubmitCustomerSplitDataResponseBody) String() string {
	return tea.Prettify(s)
}

func (s SubmitCustomerSplitDataResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitCustomerSplitDataResponseBody) SetErrorMsg(v string) *SubmitCustomerSplitDataResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *SubmitCustomerSplitDataResponseBody) SetResult(v *SubmitCustomerSplitDataResponseBodyResult) *SubmitCustomerSplitDataResponseBody {
	s.Result = v
	return s
}

func (s *SubmitCustomerSplitDataResponseBody) SetSuccess(v bool) *SubmitCustomerSplitDataResponseBody {
	s.Success = &v
	return s
}

type SubmitCustomerSplitDataResponseBodyResult struct {
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s SubmitCustomerSplitDataResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s SubmitCustomerSplitDataResponseBodyResult) GoString() string {
	return s.String()
}

func (s *SubmitCustomerSplitDataResponseBodyResult) SetRequestId(v string) *SubmitCustomerSplitDataResponseBodyResult {
	s.RequestId = &v
	return s
}

type SubmitCustomerSplitDataResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitCustomerSplitDataResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitCustomerSplitDataResponse) String() string {
	return tea.Prettify(s)
}

func (s SubmitCustomerSplitDataResponse) GoString() string {
	return s.String()
}

func (s *SubmitCustomerSplitDataResponse) SetHeaders(v map[string]*string) *SubmitCustomerSplitDataResponse {
	s.Headers = v
	return s
}

func (s *SubmitCustomerSplitDataResponse) SetStatusCode(v int32) *SubmitCustomerSplitDataResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitCustomerSplitDataResponse) SetBody(v *SubmitCustomerSplitDataResponseBody) *SubmitCustomerSplitDataResponse {
	s.Body = v
	return s
}

type SubmitKanjianRecordHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s SubmitKanjianRecordHeaders) String() string {
	return tea.Prettify(s)
}

func (s SubmitKanjianRecordHeaders) GoString() string {
	return s.String()
}

func (s *SubmitKanjianRecordHeaders) SetCommonHeaders(v map[string]*string) *SubmitKanjianRecordHeaders {
	s.CommonHeaders = v
	return s
}

func (s *SubmitKanjianRecordHeaders) SetXAcsDingtalkAccessToken(v string) *SubmitKanjianRecordHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type SubmitKanjianRecordRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// clip-001
	BizId *string `json:"bizId,omitempty" xml:"bizId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// task0001
	MainTaskId *string `json:"mainTaskId,omitempty" xml:"mainTaskId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// manager1234
	OperatorUserId *string `json:"operatorUserId,omitempty" xml:"operatorUserId,omitempty"`
	// example:
	//
	// 1760000000000
	StartTime *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	Title     *string `json:"title,omitempty" xml:"title,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/clip.mp4
	VideoUrl *string `json:"videoUrl,omitempty" xml:"videoUrl,omitempty"`
}

func (s SubmitKanjianRecordRequest) String() string {
	return tea.Prettify(s)
}

func (s SubmitKanjianRecordRequest) GoString() string {
	return s.String()
}

func (s *SubmitKanjianRecordRequest) SetBizId(v string) *SubmitKanjianRecordRequest {
	s.BizId = &v
	return s
}

func (s *SubmitKanjianRecordRequest) SetMainTaskId(v string) *SubmitKanjianRecordRequest {
	s.MainTaskId = &v
	return s
}

func (s *SubmitKanjianRecordRequest) SetOperatorUserId(v string) *SubmitKanjianRecordRequest {
	s.OperatorUserId = &v
	return s
}

func (s *SubmitKanjianRecordRequest) SetStartTime(v int64) *SubmitKanjianRecordRequest {
	s.StartTime = &v
	return s
}

func (s *SubmitKanjianRecordRequest) SetTitle(v string) *SubmitKanjianRecordRequest {
	s.Title = &v
	return s
}

func (s *SubmitKanjianRecordRequest) SetVideoUrl(v string) *SubmitKanjianRecordRequest {
	s.VideoUrl = &v
	return s
}

type SubmitKanjianRecordResponseBody struct {
	Result *SubmitKanjianRecordResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s SubmitKanjianRecordResponseBody) String() string {
	return tea.Prettify(s)
}

func (s SubmitKanjianRecordResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitKanjianRecordResponseBody) SetResult(v *SubmitKanjianRecordResponseBodyResult) *SubmitKanjianRecordResponseBody {
	s.Result = v
	return s
}

type SubmitKanjianRecordResponseBodyResult struct {
	// example:
	//
	// clip-001
	BizId *string `json:"bizId,omitempty" xml:"bizId,omitempty"`
	// example:
	//
	// exec0002
	ExecutionId *string `json:"executionId,omitempty" xml:"executionId,omitempty"`
	// example:
	//
	// URL_EXPIRED
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// example:
	//
	// record0001
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
	// example:
	//
	// uploading
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// example:
	//
	// 2
	VersionNo *string `json:"versionNo,omitempty" xml:"versionNo,omitempty"`
}

func (s SubmitKanjianRecordResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s SubmitKanjianRecordResponseBodyResult) GoString() string {
	return s.String()
}

func (s *SubmitKanjianRecordResponseBodyResult) SetBizId(v string) *SubmitKanjianRecordResponseBodyResult {
	s.BizId = &v
	return s
}

func (s *SubmitKanjianRecordResponseBodyResult) SetExecutionId(v string) *SubmitKanjianRecordResponseBodyResult {
	s.ExecutionId = &v
	return s
}

func (s *SubmitKanjianRecordResponseBodyResult) SetReason(v string) *SubmitKanjianRecordResponseBodyResult {
	s.Reason = &v
	return s
}

func (s *SubmitKanjianRecordResponseBodyResult) SetRecordId(v string) *SubmitKanjianRecordResponseBodyResult {
	s.RecordId = &v
	return s
}

func (s *SubmitKanjianRecordResponseBodyResult) SetStatus(v string) *SubmitKanjianRecordResponseBodyResult {
	s.Status = &v
	return s
}

func (s *SubmitKanjianRecordResponseBodyResult) SetVersionNo(v string) *SubmitKanjianRecordResponseBodyResult {
	s.VersionNo = &v
	return s
}

type SubmitKanjianRecordResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitKanjianRecordResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitKanjianRecordResponse) String() string {
	return tea.Prettify(s)
}

func (s SubmitKanjianRecordResponse) GoString() string {
	return s.String()
}

func (s *SubmitKanjianRecordResponse) SetHeaders(v map[string]*string) *SubmitKanjianRecordResponse {
	s.Headers = v
	return s
}

func (s *SubmitKanjianRecordResponse) SetStatusCode(v int32) *SubmitKanjianRecordResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitKanjianRecordResponse) SetBody(v *SubmitKanjianRecordResponseBody) *SubmitKanjianRecordResponse {
	s.Body = v
	return s
}

type UpdateDeviceBindingHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s UpdateDeviceBindingHeaders) String() string {
	return tea.Prettify(s)
}

func (s UpdateDeviceBindingHeaders) GoString() string {
	return s.String()
}

func (s *UpdateDeviceBindingHeaders) SetCommonHeaders(v map[string]*string) *UpdateDeviceBindingHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UpdateDeviceBindingHeaders) SetXAcsDingtalkAccessToken(v string) *UpdateDeviceBindingHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type UpdateDeviceBindingRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// bind
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// This parameter is required.
	Sn *string `json:"sn,omitempty" xml:"sn,omitempty"`
	// This parameter is required.
	TeamCode *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
	// This parameter is required.
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s UpdateDeviceBindingRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateDeviceBindingRequest) GoString() string {
	return s.String()
}

func (s *UpdateDeviceBindingRequest) SetAction(v string) *UpdateDeviceBindingRequest {
	s.Action = &v
	return s
}

func (s *UpdateDeviceBindingRequest) SetSn(v string) *UpdateDeviceBindingRequest {
	s.Sn = &v
	return s
}

func (s *UpdateDeviceBindingRequest) SetTeamCode(v string) *UpdateDeviceBindingRequest {
	s.TeamCode = &v
	return s
}

func (s *UpdateDeviceBindingRequest) SetUserId(v string) *UpdateDeviceBindingRequest {
	s.UserId = &v
	return s
}

type UpdateDeviceBindingResponseBody struct {
	Result *bool `json:"result,omitempty" xml:"result,omitempty"`
}

func (s UpdateDeviceBindingResponseBody) String() string {
	return tea.Prettify(s)
}

func (s UpdateDeviceBindingResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateDeviceBindingResponseBody) SetResult(v bool) *UpdateDeviceBindingResponseBody {
	s.Result = &v
	return s
}

type UpdateDeviceBindingResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateDeviceBindingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateDeviceBindingResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateDeviceBindingResponse) GoString() string {
	return s.String()
}

func (s *UpdateDeviceBindingResponse) SetHeaders(v map[string]*string) *UpdateDeviceBindingResponse {
	s.Headers = v
	return s
}

func (s *UpdateDeviceBindingResponse) SetStatusCode(v int32) *UpdateDeviceBindingResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateDeviceBindingResponse) SetBody(v *UpdateDeviceBindingResponseBody) *UpdateDeviceBindingResponse {
	s.Body = v
	return s
}

type UpdateKanjianTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s UpdateKanjianTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s UpdateKanjianTaskHeaders) GoString() string {
	return s.String()
}

func (s *UpdateKanjianTaskHeaders) SetCommonHeaders(v map[string]*string) *UpdateKanjianTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UpdateKanjianTaskHeaders) SetXAcsDingtalkAccessToken(v string) *UpdateKanjianTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type UpdateKanjianTaskRequest struct {
	AdminUserIds []*string `json:"adminUserIds,omitempty" xml:"adminUserIds,omitempty" type:"Repeated"`
	// example:
	//
	// check shelf and price tags
	Description     *string   `json:"description,omitempty" xml:"description,omitempty"`
	ExecutorUserIds []*string `json:"executorUserIds,omitempty" xml:"executorUserIds,omitempty" type:"Repeated"`
	// example:
	//
	// daily-check-v2
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// example:
	//
	// "operatorUserId": "manager1234",
	OperatorUserId *string `json:"operatorUserId,omitempty" xml:"operatorUserId,omitempty"`
	// example:
	//
	// summarize issues
	ReportContent *string                                 `json:"reportContent,omitempty" xml:"reportContent,omitempty"`
	ReportFields  []*UpdateKanjianTaskRequestReportFields `json:"reportFields,omitempty" xml:"reportFields,omitempty" type:"Repeated"`
	SubTasks      []*UpdateKanjianTaskRequestSubTasks     `json:"subTasks,omitempty" xml:"subTasks,omitempty" type:"Repeated"`
	// example:
	//
	// task0001
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s UpdateKanjianTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateKanjianTaskRequest) GoString() string {
	return s.String()
}

func (s *UpdateKanjianTaskRequest) SetAdminUserIds(v []*string) *UpdateKanjianTaskRequest {
	s.AdminUserIds = v
	return s
}

func (s *UpdateKanjianTaskRequest) SetDescription(v string) *UpdateKanjianTaskRequest {
	s.Description = &v
	return s
}

func (s *UpdateKanjianTaskRequest) SetExecutorUserIds(v []*string) *UpdateKanjianTaskRequest {
	s.ExecutorUserIds = v
	return s
}

func (s *UpdateKanjianTaskRequest) SetName(v string) *UpdateKanjianTaskRequest {
	s.Name = &v
	return s
}

func (s *UpdateKanjianTaskRequest) SetOperatorUserId(v string) *UpdateKanjianTaskRequest {
	s.OperatorUserId = &v
	return s
}

func (s *UpdateKanjianTaskRequest) SetReportContent(v string) *UpdateKanjianTaskRequest {
	s.ReportContent = &v
	return s
}

func (s *UpdateKanjianTaskRequest) SetReportFields(v []*UpdateKanjianTaskRequestReportFields) *UpdateKanjianTaskRequest {
	s.ReportFields = v
	return s
}

func (s *UpdateKanjianTaskRequest) SetSubTasks(v []*UpdateKanjianTaskRequestSubTasks) *UpdateKanjianTaskRequest {
	s.SubTasks = v
	return s
}

func (s *UpdateKanjianTaskRequest) SetTaskId(v string) *UpdateKanjianTaskRequest {
	s.TaskId = &v
	return s
}

type UpdateKanjianTaskRequestReportFields struct {
	// example:
	//
	// f2
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// example:
	//
	// 迎宾情况
	Label       *string                                        `json:"label,omitempty" xml:"label,omitempty"`
	ListVisible *bool                                          `json:"listVisible,omitempty" xml:"listVisible,omitempty"`
	Options     []*UpdateKanjianTaskRequestReportFieldsOptions `json:"options,omitempty" xml:"options,omitempty" type:"Repeated"`
	// example:
	//
	// 是否对每位进店顾客打招呼
	Requirement *string `json:"requirement,omitempty" xml:"requirement,omitempty"`
	// example:
	//
	// single_select
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateKanjianTaskRequestReportFields) String() string {
	return tea.Prettify(s)
}

func (s UpdateKanjianTaskRequestReportFields) GoString() string {
	return s.String()
}

func (s *UpdateKanjianTaskRequestReportFields) SetId(v string) *UpdateKanjianTaskRequestReportFields {
	s.Id = &v
	return s
}

func (s *UpdateKanjianTaskRequestReportFields) SetLabel(v string) *UpdateKanjianTaskRequestReportFields {
	s.Label = &v
	return s
}

func (s *UpdateKanjianTaskRequestReportFields) SetListVisible(v bool) *UpdateKanjianTaskRequestReportFields {
	s.ListVisible = &v
	return s
}

func (s *UpdateKanjianTaskRequestReportFields) SetOptions(v []*UpdateKanjianTaskRequestReportFieldsOptions) *UpdateKanjianTaskRequestReportFields {
	s.Options = v
	return s
}

func (s *UpdateKanjianTaskRequestReportFields) SetRequirement(v string) *UpdateKanjianTaskRequestReportFields {
	s.Requirement = &v
	return s
}

func (s *UpdateKanjianTaskRequestReportFields) SetType(v string) *UpdateKanjianTaskRequestReportFields {
	s.Type = &v
	return s
}

type UpdateKanjianTaskRequestReportFieldsOptions struct {
	// example:
	//
	// 每位顾客进店都有打招呼
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// example:
	//
	// 已迎宾
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s UpdateKanjianTaskRequestReportFieldsOptions) String() string {
	return tea.Prettify(s)
}

func (s UpdateKanjianTaskRequestReportFieldsOptions) GoString() string {
	return s.String()
}

func (s *UpdateKanjianTaskRequestReportFieldsOptions) SetDescription(v string) *UpdateKanjianTaskRequestReportFieldsOptions {
	s.Description = &v
	return s
}

func (s *UpdateKanjianTaskRequestReportFieldsOptions) SetName(v string) *UpdateKanjianTaskRequestReportFieldsOptions {
	s.Name = &v
	return s
}

type UpdateKanjianTaskRequestSubTasks struct {
	// example:
	//
	// is the shelf tidy
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// example:
	//
	// shelf-check
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// example:
	//
	// item0001
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s UpdateKanjianTaskRequestSubTasks) String() string {
	return tea.Prettify(s)
}

func (s UpdateKanjianTaskRequestSubTasks) GoString() string {
	return s.String()
}

func (s *UpdateKanjianTaskRequestSubTasks) SetInstruction(v string) *UpdateKanjianTaskRequestSubTasks {
	s.Instruction = &v
	return s
}

func (s *UpdateKanjianTaskRequestSubTasks) SetName(v string) *UpdateKanjianTaskRequestSubTasks {
	s.Name = &v
	return s
}

func (s *UpdateKanjianTaskRequestSubTasks) SetTaskId(v string) *UpdateKanjianTaskRequestSubTasks {
	s.TaskId = &v
	return s
}

type UpdateKanjianTaskResponseBody struct {
	Result *UpdateKanjianTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s UpdateKanjianTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s UpdateKanjianTaskResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateKanjianTaskResponseBody) SetResult(v *UpdateKanjianTaskResponseBodyResult) *UpdateKanjianTaskResponseBody {
	s.Result = v
	return s
}

type UpdateKanjianTaskResponseBodyResult struct {
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UpdateKanjianTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s UpdateKanjianTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *UpdateKanjianTaskResponseBodyResult) SetSuccess(v bool) *UpdateKanjianTaskResponseBodyResult {
	s.Success = &v
	return s
}

type UpdateKanjianTaskResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateKanjianTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateKanjianTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateKanjianTaskResponse) GoString() string {
	return s.String()
}

func (s *UpdateKanjianTaskResponse) SetHeaders(v map[string]*string) *UpdateKanjianTaskResponse {
	s.Headers = v
	return s
}

func (s *UpdateKanjianTaskResponse) SetStatusCode(v int32) *UpdateKanjianTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateKanjianTaskResponse) SetBody(v *UpdateKanjianTaskResponseBody) *UpdateKanjianTaskResponse {
	s.Body = v
	return s
}

type UpdateRecordingScheduleHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s UpdateRecordingScheduleHeaders) String() string {
	return tea.Prettify(s)
}

func (s UpdateRecordingScheduleHeaders) GoString() string {
	return s.String()
}

func (s *UpdateRecordingScheduleHeaders) SetCommonHeaders(v map[string]*string) *UpdateRecordingScheduleHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UpdateRecordingScheduleHeaders) SetXAcsDingtalkAccessToken(v string) *UpdateRecordingScheduleHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type UpdateRecordingScheduleRequest struct {
	EndTime   *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// This parameter is required.
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s UpdateRecordingScheduleRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateRecordingScheduleRequest) GoString() string {
	return s.String()
}

func (s *UpdateRecordingScheduleRequest) SetEndTime(v int64) *UpdateRecordingScheduleRequest {
	s.EndTime = &v
	return s
}

func (s *UpdateRecordingScheduleRequest) SetStartTime(v int64) *UpdateRecordingScheduleRequest {
	s.StartTime = &v
	return s
}

func (s *UpdateRecordingScheduleRequest) SetTaskId(v string) *UpdateRecordingScheduleRequest {
	s.TaskId = &v
	return s
}

type UpdateRecordingScheduleResponseBody struct {
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UpdateRecordingScheduleResponseBody) String() string {
	return tea.Prettify(s)
}

func (s UpdateRecordingScheduleResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateRecordingScheduleResponseBody) SetSuccess(v bool) *UpdateRecordingScheduleResponseBody {
	s.Success = &v
	return s
}

type UpdateRecordingScheduleResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateRecordingScheduleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateRecordingScheduleResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateRecordingScheduleResponse) GoString() string {
	return s.String()
}

func (s *UpdateRecordingScheduleResponse) SetHeaders(v map[string]*string) *UpdateRecordingScheduleResponse {
	s.Headers = v
	return s
}

func (s *UpdateRecordingScheduleResponse) SetStatusCode(v int32) *UpdateRecordingScheduleResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateRecordingScheduleResponse) SetBody(v *UpdateRecordingScheduleResponseBody) *UpdateRecordingScheduleResponse {
	s.Body = v
	return s
}

type UpdateServiceRecordHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s UpdateServiceRecordHeaders) String() string {
	return tea.Prettify(s)
}

func (s UpdateServiceRecordHeaders) GoString() string {
	return s.String()
}

func (s *UpdateServiceRecordHeaders) SetCommonHeaders(v map[string]*string) *UpdateServiceRecordHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UpdateServiceRecordHeaders) SetXAcsDingtalkAccessToken(v string) *UpdateServiceRecordHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type UpdateServiceRecordRequest struct {
	// This parameter is required.
	RecordId  *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
	SceneCode *string `json:"sceneCode,omitempty" xml:"sceneCode,omitempty"`
	// This parameter is required.
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s UpdateServiceRecordRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateServiceRecordRequest) GoString() string {
	return s.String()
}

func (s *UpdateServiceRecordRequest) SetRecordId(v string) *UpdateServiceRecordRequest {
	s.RecordId = &v
	return s
}

func (s *UpdateServiceRecordRequest) SetSceneCode(v string) *UpdateServiceRecordRequest {
	s.SceneCode = &v
	return s
}

func (s *UpdateServiceRecordRequest) SetUserId(v string) *UpdateServiceRecordRequest {
	s.UserId = &v
	return s
}

type UpdateServiceRecordResponseBody struct {
	Result *UpdateServiceRecordResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s UpdateServiceRecordResponseBody) String() string {
	return tea.Prettify(s)
}

func (s UpdateServiceRecordResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateServiceRecordResponseBody) SetResult(v *UpdateServiceRecordResponseBodyResult) *UpdateServiceRecordResponseBody {
	s.Result = v
	return s
}

type UpdateServiceRecordResponseBodyResult struct {
	RecordId *string `json:"recordId,omitempty" xml:"recordId,omitempty"`
}

func (s UpdateServiceRecordResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s UpdateServiceRecordResponseBodyResult) GoString() string {
	return s.String()
}

func (s *UpdateServiceRecordResponseBodyResult) SetRecordId(v string) *UpdateServiceRecordResponseBodyResult {
	s.RecordId = &v
	return s
}

type UpdateServiceRecordResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateServiceRecordResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateServiceRecordResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateServiceRecordResponse) GoString() string {
	return s.String()
}

func (s *UpdateServiceRecordResponse) SetHeaders(v map[string]*string) *UpdateServiceRecordResponse {
	s.Headers = v
	return s
}

func (s *UpdateServiceRecordResponse) SetStatusCode(v int32) *UpdateServiceRecordResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateServiceRecordResponse) SetBody(v *UpdateServiceRecordResponseBody) *UpdateServiceRecordResponse {
	s.Body = v
	return s
}

type UpdateServiceRecordRestrictHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s UpdateServiceRecordRestrictHeaders) String() string {
	return tea.Prettify(s)
}

func (s UpdateServiceRecordRestrictHeaders) GoString() string {
	return s.String()
}

func (s *UpdateServiceRecordRestrictHeaders) SetCommonHeaders(v map[string]*string) *UpdateServiceRecordRestrictHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UpdateServiceRecordRestrictHeaders) SetXAcsDingtalkAccessToken(v string) *UpdateServiceRecordRestrictHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type UpdateServiceRecordRestrictRequest struct {
	// This parameter is required.
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// This parameter is required.
	RecordIds []*string `json:"recordIds,omitempty" xml:"recordIds,omitempty" type:"Repeated"`
}

func (s UpdateServiceRecordRestrictRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateServiceRecordRestrictRequest) GoString() string {
	return s.String()
}

func (s *UpdateServiceRecordRestrictRequest) SetAction(v string) *UpdateServiceRecordRestrictRequest {
	s.Action = &v
	return s
}

func (s *UpdateServiceRecordRestrictRequest) SetRecordIds(v []*string) *UpdateServiceRecordRestrictRequest {
	s.RecordIds = v
	return s
}

type UpdateServiceRecordRestrictShrinkRequest struct {
	// This parameter is required.
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// This parameter is required.
	RecordIdsShrink *string `json:"recordIds,omitempty" xml:"recordIds,omitempty"`
}

func (s UpdateServiceRecordRestrictShrinkRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateServiceRecordRestrictShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateServiceRecordRestrictShrinkRequest) SetAction(v string) *UpdateServiceRecordRestrictShrinkRequest {
	s.Action = &v
	return s
}

func (s *UpdateServiceRecordRestrictShrinkRequest) SetRecordIdsShrink(v string) *UpdateServiceRecordRestrictShrinkRequest {
	s.RecordIdsShrink = &v
	return s
}

type UpdateServiceRecordRestrictResponseBody struct {
	Result *UpdateServiceRecordRestrictResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
}

func (s UpdateServiceRecordRestrictResponseBody) String() string {
	return tea.Prettify(s)
}

func (s UpdateServiceRecordRestrictResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateServiceRecordRestrictResponseBody) SetResult(v *UpdateServiceRecordRestrictResponseBodyResult) *UpdateServiceRecordRestrictResponseBody {
	s.Result = v
	return s
}

type UpdateServiceRecordRestrictResponseBodyResult struct {
	FailCount       *int32    `json:"failCount,omitempty" xml:"failCount,omitempty"`
	FailedRecordIds []*string `json:"failedRecordIds,omitempty" xml:"failedRecordIds,omitempty" type:"Repeated"`
	SuccessCount    *int32    `json:"successCount,omitempty" xml:"successCount,omitempty"`
	Total           *int32    `json:"total,omitempty" xml:"total,omitempty"`
}

func (s UpdateServiceRecordRestrictResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s UpdateServiceRecordRestrictResponseBodyResult) GoString() string {
	return s.String()
}

func (s *UpdateServiceRecordRestrictResponseBodyResult) SetFailCount(v int32) *UpdateServiceRecordRestrictResponseBodyResult {
	s.FailCount = &v
	return s
}

func (s *UpdateServiceRecordRestrictResponseBodyResult) SetFailedRecordIds(v []*string) *UpdateServiceRecordRestrictResponseBodyResult {
	s.FailedRecordIds = v
	return s
}

func (s *UpdateServiceRecordRestrictResponseBodyResult) SetSuccessCount(v int32) *UpdateServiceRecordRestrictResponseBodyResult {
	s.SuccessCount = &v
	return s
}

func (s *UpdateServiceRecordRestrictResponseBodyResult) SetTotal(v int32) *UpdateServiceRecordRestrictResponseBodyResult {
	s.Total = &v
	return s
}

type UpdateServiceRecordRestrictResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateServiceRecordRestrictResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateServiceRecordRestrictResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateServiceRecordRestrictResponse) GoString() string {
	return s.String()
}

func (s *UpdateServiceRecordRestrictResponse) SetHeaders(v map[string]*string) *UpdateServiceRecordRestrictResponse {
	s.Headers = v
	return s
}

func (s *UpdateServiceRecordRestrictResponse) SetStatusCode(v int32) *UpdateServiceRecordRestrictResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateServiceRecordRestrictResponse) SetBody(v *UpdateServiceRecordRestrictResponseBody) *UpdateServiceRecordRestrictResponse {
	s.Body = v
	return s
}

type UpdateTeamHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s UpdateTeamHeaders) String() string {
	return tea.Prettify(s)
}

func (s UpdateTeamHeaders) GoString() string {
	return s.String()
}

func (s *UpdateTeamHeaders) SetCommonHeaders(v map[string]*string) *UpdateTeamHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UpdateTeamHeaders) SetXAcsDingtalkAccessToken(v string) *UpdateTeamHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type UpdateTeamRequest struct {
	DialectCode    *string   `json:"dialectCode,omitempty" xml:"dialectCode,omitempty"`
	Name           *string   `json:"name,omitempty" xml:"name,omitempty"`
	ParentTeamCode *string   `json:"parentTeamCode,omitempty" xml:"parentTeamCode,omitempty"`
	SceneCodes     []*string `json:"sceneCodes,omitempty" xml:"sceneCodes,omitempty" type:"Repeated"`
	// This parameter is required.
	TeamCode *string `json:"teamCode,omitempty" xml:"teamCode,omitempty"`
}

func (s UpdateTeamRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateTeamRequest) GoString() string {
	return s.String()
}

func (s *UpdateTeamRequest) SetDialectCode(v string) *UpdateTeamRequest {
	s.DialectCode = &v
	return s
}

func (s *UpdateTeamRequest) SetName(v string) *UpdateTeamRequest {
	s.Name = &v
	return s
}

func (s *UpdateTeamRequest) SetParentTeamCode(v string) *UpdateTeamRequest {
	s.ParentTeamCode = &v
	return s
}

func (s *UpdateTeamRequest) SetSceneCodes(v []*string) *UpdateTeamRequest {
	s.SceneCodes = v
	return s
}

func (s *UpdateTeamRequest) SetTeamCode(v string) *UpdateTeamRequest {
	s.TeamCode = &v
	return s
}

type UpdateTeamResponseBody struct {
	Result *bool `json:"result,omitempty" xml:"result,omitempty"`
}

func (s UpdateTeamResponseBody) String() string {
	return tea.Prettify(s)
}

func (s UpdateTeamResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateTeamResponseBody) SetResult(v bool) *UpdateTeamResponseBody {
	s.Result = &v
	return s
}

type UpdateTeamResponse struct {
	Headers    map[string]*string      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateTeamResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateTeamResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateTeamResponse) GoString() string {
	return s.String()
}

func (s *UpdateTeamResponse) SetHeaders(v map[string]*string) *UpdateTeamResponse {
	s.Headers = v
	return s
}

func (s *UpdateTeamResponse) SetStatusCode(v int32) *UpdateTeamResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateTeamResponse) SetBody(v *UpdateTeamResponseBody) *UpdateTeamResponse {
	s.Body = v
	return s
}

type VideoCustomerSplitHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s VideoCustomerSplitHeaders) String() string {
	return tea.Prettify(s)
}

func (s VideoCustomerSplitHeaders) GoString() string {
	return s.String()
}

func (s *VideoCustomerSplitHeaders) SetCommonHeaders(v map[string]*string) *VideoCustomerSplitHeaders {
	s.CommonHeaders = v
	return s
}

func (s *VideoCustomerSplitHeaders) SetXAcsDingtalkAccessToken(v string) *VideoCustomerSplitHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type VideoCustomerSplitRequest struct {
	// This parameter is required.
	Customer *VideoCustomerSplitRequestCustomer `json:"customer,omitempty" xml:"customer,omitempty" type:"Struct"`
	// This parameter is required.
	SegmentId *string `json:"segmentId,omitempty" xml:"segmentId,omitempty"`
	// This parameter is required.
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s VideoCustomerSplitRequest) String() string {
	return tea.Prettify(s)
}

func (s VideoCustomerSplitRequest) GoString() string {
	return s.String()
}

func (s *VideoCustomerSplitRequest) SetCustomer(v *VideoCustomerSplitRequestCustomer) *VideoCustomerSplitRequest {
	s.Customer = v
	return s
}

func (s *VideoCustomerSplitRequest) SetSegmentId(v string) *VideoCustomerSplitRequest {
	s.SegmentId = &v
	return s
}

func (s *VideoCustomerSplitRequest) SetUserId(v string) *VideoCustomerSplitRequest {
	s.UserId = &v
	return s
}

type VideoCustomerSplitRequestCustomer struct {
	// This parameter is required.
	Customers []*VideoCustomerSplitRequestCustomerCustomers `json:"customers,omitempty" xml:"customers,omitempty" type:"Repeated"`
}

func (s VideoCustomerSplitRequestCustomer) String() string {
	return tea.Prettify(s)
}

func (s VideoCustomerSplitRequestCustomer) GoString() string {
	return s.String()
}

func (s *VideoCustomerSplitRequestCustomer) SetCustomers(v []*VideoCustomerSplitRequestCustomerCustomers) *VideoCustomerSplitRequestCustomer {
	s.Customers = v
	return s
}

type VideoCustomerSplitRequestCustomerCustomers struct {
	// This parameter is required.
	Appearance *VideoCustomerSplitRequestCustomerCustomersAppearance `json:"appearance,omitempty" xml:"appearance,omitempty" type:"Struct"`
	// This parameter is required.
	CustomerId *string `json:"customerId,omitempty" xml:"customerId,omitempty"`
}

func (s VideoCustomerSplitRequestCustomerCustomers) String() string {
	return tea.Prettify(s)
}

func (s VideoCustomerSplitRequestCustomerCustomers) GoString() string {
	return s.String()
}

func (s *VideoCustomerSplitRequestCustomerCustomers) SetAppearance(v *VideoCustomerSplitRequestCustomerCustomersAppearance) *VideoCustomerSplitRequestCustomerCustomers {
	s.Appearance = v
	return s
}

func (s *VideoCustomerSplitRequestCustomerCustomers) SetCustomerId(v string) *VideoCustomerSplitRequestCustomerCustomers {
	s.CustomerId = &v
	return s
}

type VideoCustomerSplitRequestCustomerCustomersAppearance struct {
	// This parameter is required.
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// This parameter is required.
	StartTime *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	VideoId   *string `json:"videoId,omitempty" xml:"videoId,omitempty"`
}

func (s VideoCustomerSplitRequestCustomerCustomersAppearance) String() string {
	return tea.Prettify(s)
}

func (s VideoCustomerSplitRequestCustomerCustomersAppearance) GoString() string {
	return s.String()
}

func (s *VideoCustomerSplitRequestCustomerCustomersAppearance) SetEndTime(v int64) *VideoCustomerSplitRequestCustomerCustomersAppearance {
	s.EndTime = &v
	return s
}

func (s *VideoCustomerSplitRequestCustomerCustomersAppearance) SetStartTime(v int64) *VideoCustomerSplitRequestCustomerCustomersAppearance {
	s.StartTime = &v
	return s
}

func (s *VideoCustomerSplitRequestCustomerCustomersAppearance) SetVideoId(v string) *VideoCustomerSplitRequestCustomerCustomersAppearance {
	s.VideoId = &v
	return s
}

type VideoCustomerSplitResponseBody struct {
	ErrorCode *string                               `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                               `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	Result    *VideoCustomerSplitResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success   *string                               `json:"success,omitempty" xml:"success,omitempty"`
}

func (s VideoCustomerSplitResponseBody) String() string {
	return tea.Prettify(s)
}

func (s VideoCustomerSplitResponseBody) GoString() string {
	return s.String()
}

func (s *VideoCustomerSplitResponseBody) SetErrorCode(v string) *VideoCustomerSplitResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *VideoCustomerSplitResponseBody) SetErrorMsg(v string) *VideoCustomerSplitResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *VideoCustomerSplitResponseBody) SetResult(v *VideoCustomerSplitResponseBodyResult) *VideoCustomerSplitResponseBody {
	s.Result = v
	return s
}

func (s *VideoCustomerSplitResponseBody) SetSuccess(v string) *VideoCustomerSplitResponseBody {
	s.Success = &v
	return s
}

type VideoCustomerSplitResponseBodyResult struct {
	CreateServiceRecordResult []*VideoCustomerSplitResponseBodyResultCreateServiceRecordResult `json:"createServiceRecordResult,omitempty" xml:"createServiceRecordResult,omitempty" type:"Repeated"`
}

func (s VideoCustomerSplitResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s VideoCustomerSplitResponseBodyResult) GoString() string {
	return s.String()
}

func (s *VideoCustomerSplitResponseBodyResult) SetCreateServiceRecordResult(v []*VideoCustomerSplitResponseBodyResultCreateServiceRecordResult) *VideoCustomerSplitResponseBodyResult {
	s.CreateServiceRecordResult = v
	return s
}

type VideoCustomerSplitResponseBodyResultCreateServiceRecordResult struct {
	RecordIds []*string `json:"recordIds,omitempty" xml:"recordIds,omitempty" type:"Repeated"`
	SegmentId *string   `json:"segmentId,omitempty" xml:"segmentId,omitempty"`
}

func (s VideoCustomerSplitResponseBodyResultCreateServiceRecordResult) String() string {
	return tea.Prettify(s)
}

func (s VideoCustomerSplitResponseBodyResultCreateServiceRecordResult) GoString() string {
	return s.String()
}

func (s *VideoCustomerSplitResponseBodyResultCreateServiceRecordResult) SetRecordIds(v []*string) *VideoCustomerSplitResponseBodyResultCreateServiceRecordResult {
	s.RecordIds = v
	return s
}

func (s *VideoCustomerSplitResponseBodyResultCreateServiceRecordResult) SetSegmentId(v string) *VideoCustomerSplitResponseBodyResultCreateServiceRecordResult {
	s.SegmentId = &v
	return s
}

type VideoCustomerSplitResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *VideoCustomerSplitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s VideoCustomerSplitResponse) String() string {
	return tea.Prettify(s)
}

func (s VideoCustomerSplitResponse) GoString() string {
	return s.String()
}

func (s *VideoCustomerSplitResponse) SetHeaders(v map[string]*string) *VideoCustomerSplitResponse {
	s.Headers = v
	return s
}

func (s *VideoCustomerSplitResponse) SetStatusCode(v int32) *VideoCustomerSplitResponse {
	s.StatusCode = &v
	return s
}

func (s *VideoCustomerSplitResponse) SetBody(v *VideoCustomerSplitResponseBody) *VideoCustomerSplitResponse {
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
// 批量查询行业应用范围内 A1 设备绑定关系
//
// @param request - BatchQueryA1IndustryDeviceBindingRequest
//
// @param headers - BatchQueryA1IndustryDeviceBindingHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchQueryA1IndustryDeviceBindingResponse
func (client *Client) BatchQueryA1IndustryDeviceBindingWithOptions(request *BatchQueryA1IndustryDeviceBindingRequest, headers *BatchQueryA1IndustryDeviceBindingHeaders, runtime *util.RuntimeOptions) (_result *BatchQueryA1IndustryDeviceBindingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.SnList)) {
		body["snList"] = request.SnList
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
		Action:      tea.String("BatchQueryA1IndustryDeviceBinding"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/a1/industry/devices/binding/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &BatchQueryA1IndustryDeviceBindingResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 批量查询行业应用范围内 A1 设备绑定关系
//
// @param request - BatchQueryA1IndustryDeviceBindingRequest
//
// @return BatchQueryA1IndustryDeviceBindingResponse
func (client *Client) BatchQueryA1IndustryDeviceBinding(request *BatchQueryA1IndustryDeviceBindingRequest) (_result *BatchQueryA1IndustryDeviceBindingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &BatchQueryA1IndustryDeviceBindingHeaders{}
	_result = &BatchQueryA1IndustryDeviceBindingResponse{}
	_body, _err := client.BatchQueryA1IndustryDeviceBindingWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 按 userId 列表批量查询用户绑定设备的状态
//
// @param request - BatchQueryUserDeviceStatusRequest
//
// @param headers - BatchQueryUserDeviceStatusHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchQueryUserDeviceStatusResponse
func (client *Client) BatchQueryUserDeviceStatusWithOptions(request *BatchQueryUserDeviceStatusRequest, headers *BatchQueryUserDeviceStatusHeaders, runtime *util.RuntimeOptions) (_result *BatchQueryUserDeviceStatusResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.UserIdList)) {
		body["userIdList"] = request.UserIdList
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
		Action:      tea.String("BatchQueryUserDeviceStatus"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/device/batchQueryUserDeviceStatus"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &BatchQueryUserDeviceStatusResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 按 userId 列表批量查询用户绑定设备的状态
//
// @param request - BatchQueryUserDeviceStatusRequest
//
// @return BatchQueryUserDeviceStatusResponse
func (client *Client) BatchQueryUserDeviceStatus(request *BatchQueryUserDeviceStatusRequest) (_result *BatchQueryUserDeviceStatusResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &BatchQueryUserDeviceStatusHeaders{}
	_result = &BatchQueryUserDeviceStatusResponse{}
	_body, _err := client.BatchQueryUserDeviceStatusWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 批量设置设备的切客开关状态
//
// @param tmpReq - BatchUpdateDeviceCutCustomerSwitchRequest
//
// @param headers - BatchUpdateDeviceCutCustomerSwitchHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchUpdateDeviceCutCustomerSwitchResponse
func (client *Client) BatchUpdateDeviceCutCustomerSwitchWithOptions(tmpReq *BatchUpdateDeviceCutCustomerSwitchRequest, headers *BatchUpdateDeviceCutCustomerSwitchHeaders, runtime *util.RuntimeOptions) (_result *BatchUpdateDeviceCutCustomerSwitchResponse, _err error) {
	_err = util.ValidateModel(tmpReq)
	if _err != nil {
		return _result, _err
	}
	request := &BatchUpdateDeviceCutCustomerSwitchShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !tea.BoolValue(util.IsUnset(tmpReq.SnList)) {
		request.SnListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SnList, tea.String("snList"), tea.String("json"))
	}

	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Enabled)) {
		query["enabled"] = request.Enabled
	}

	if !tea.BoolValue(util.IsUnset(request.SnListShrink)) {
		query["snList"] = request.SnListShrink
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
		Action:      tea.String("BatchUpdateDeviceCutCustomerSwitch"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/devices/cutcustomer/switch"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &BatchUpdateDeviceCutCustomerSwitchResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 批量设置设备的切客开关状态
//
// @param request - BatchUpdateDeviceCutCustomerSwitchRequest
//
// @return BatchUpdateDeviceCutCustomerSwitchResponse
func (client *Client) BatchUpdateDeviceCutCustomerSwitch(request *BatchUpdateDeviceCutCustomerSwitchRequest) (_result *BatchUpdateDeviceCutCustomerSwitchResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &BatchUpdateDeviceCutCustomerSwitchHeaders{}
	_result = &BatchUpdateDeviceCutCustomerSwitchResponse{}
	_body, _err := client.BatchUpdateDeviceCutCustomerSwitchWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 看鉴记录绑定主任务进行AI分析
//
// @param request - BindKanjianRecordTaskRequest
//
// @param headers - BindKanjianRecordTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BindKanjianRecordTaskResponse
func (client *Client) BindKanjianRecordTaskWithOptions(request *BindKanjianRecordTaskRequest, headers *BindKanjianRecordTaskHeaders, runtime *util.RuntimeOptions) (_result *BindKanjianRecordTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.MainTaskId)) {
		body["mainTaskId"] = request.MainTaskId
	}

	if !tea.BoolValue(util.IsUnset(request.OperatorUserId)) {
		body["operatorUserId"] = request.OperatorUserId
	}

	if !tea.BoolValue(util.IsUnset(request.RecordId)) {
		body["recordId"] = request.RecordId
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
		Action:      tea.String("BindKanjianRecordTask"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/records/task"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &BindKanjianRecordTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 看鉴记录绑定主任务进行AI分析
//
// @param request - BindKanjianRecordTaskRequest
//
// @return BindKanjianRecordTaskResponse
func (client *Client) BindKanjianRecordTask(request *BindKanjianRecordTaskRequest) (_result *BindKanjianRecordTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &BindKanjianRecordTaskHeaders{}
	_result = &BindKanjianRecordTaskResponse{}
	_body, _err := client.BindKanjianRecordTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 设备录音启停控制
//
// @param request - ControlRecordingRequest
//
// @param headers - ControlRecordingHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ControlRecordingResponse
func (client *Client) ControlRecordingWithOptions(request *ControlRecordingRequest, headers *ControlRecordingHeaders, runtime *util.RuntimeOptions) (_result *ControlRecordingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Action)) {
		body["action"] = request.Action
	}

	if !tea.BoolValue(util.IsUnset(request.Agree)) {
		body["agree"] = request.Agree
	}

	if !tea.BoolValue(util.IsUnset(request.OutBizData)) {
		body["outBizData"] = request.OutBizData
	}

	if !tea.BoolValue(util.IsUnset(request.TeamCode)) {
		body["teamCode"] = request.TeamCode
	}

	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		body["userId"] = request.UserId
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
		Action:      tea.String("ControlRecording"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/devices/recording/control"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ControlRecordingResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 设备录音启停控制
//
// @param request - ControlRecordingRequest
//
// @return ControlRecordingResponse
func (client *Client) ControlRecording(request *ControlRecordingRequest) (_result *ControlRecordingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ControlRecordingHeaders{}
	_result = &ControlRecordingResponse{}
	_body, _err := client.ControlRecordingWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建ASR离线转写任务
//
// @param request - CreateAsrTranscriptionRequest
//
// @param headers - CreateAsrTranscriptionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAsrTranscriptionResponse
func (client *Client) CreateAsrTranscriptionWithOptions(request *CreateAsrTranscriptionRequest, headers *CreateAsrTranscriptionHeaders, runtime *util.RuntimeOptions) (_result *CreateAsrTranscriptionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.BizKey)) {
		body["bizKey"] = request.BizKey
	}

	if !tea.BoolValue(util.IsUnset(request.Phrases)) {
		body["phrases"] = request.Phrases
	}

	if !tea.BoolValue(util.IsUnset(request.Url)) {
		body["url"] = request.Url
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
		Action:      tea.String("CreateAsrTranscription"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/asr/transcriptions"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateAsrTranscriptionResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建ASR离线转写任务
//
// @param request - CreateAsrTranscriptionRequest
//
// @return CreateAsrTranscriptionResponse
func (client *Client) CreateAsrTranscription(request *CreateAsrTranscriptionRequest) (_result *CreateAsrTranscriptionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateAsrTranscriptionHeaders{}
	_result = &CreateAsrTranscriptionResponse{}
	_body, _err := client.CreateAsrTranscriptionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建看鉴任务
//
// @param request - CreateKanjianTaskRequest
//
// @param headers - CreateKanjianTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKanjianTaskResponse
func (client *Client) CreateKanjianTaskWithOptions(request *CreateKanjianTaskRequest, headers *CreateKanjianTaskHeaders, runtime *util.RuntimeOptions) (_result *CreateKanjianTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.AdminUserIds)) {
		body["adminUserIds"] = request.AdminUserIds
	}

	if !tea.BoolValue(util.IsUnset(request.Description)) {
		body["description"] = request.Description
	}

	if !tea.BoolValue(util.IsUnset(request.ExecutorUserIds)) {
		body["executorUserIds"] = request.ExecutorUserIds
	}

	if !tea.BoolValue(util.IsUnset(request.Name)) {
		body["name"] = request.Name
	}

	if !tea.BoolValue(util.IsUnset(request.OperatorUserId)) {
		body["operatorUserId"] = request.OperatorUserId
	}

	if !tea.BoolValue(util.IsUnset(request.ReportContent)) {
		body["reportContent"] = request.ReportContent
	}

	if !tea.BoolValue(util.IsUnset(request.ReportFields)) {
		body["reportFields"] = request.ReportFields
	}

	if !tea.BoolValue(util.IsUnset(request.SubTasks)) {
		body["subTasks"] = request.SubTasks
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
		Action:      tea.String("CreateKanjianTask"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/tasks"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateKanjianTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建看鉴任务
//
// @param request - CreateKanjianTaskRequest
//
// @return CreateKanjianTaskResponse
func (client *Client) CreateKanjianTask(request *CreateKanjianTaskRequest) (_result *CreateKanjianTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateKanjianTaskHeaders{}
	_result = &CreateKanjianTaskResponse{}
	_body, _err := client.CreateKanjianTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建录制计划
//
// @param request - CreateRecordingScheduleRequest
//
// @param headers - CreateRecordingScheduleHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRecordingScheduleResponse
func (client *Client) CreateRecordingScheduleWithOptions(request *CreateRecordingScheduleRequest, headers *CreateRecordingScheduleHeaders, runtime *util.RuntimeOptions) (_result *CreateRecordingScheduleResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Schedules)) {
		body["schedules"] = request.Schedules
	}

	if !tea.BoolValue(util.IsUnset(request.Sn)) {
		body["sn"] = request.Sn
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
		Action:      tea.String("CreateRecordingSchedule"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/devices/recording/schedules"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateRecordingScheduleResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建录制计划
//
// @param request - CreateRecordingScheduleRequest
//
// @return CreateRecordingScheduleResponse
func (client *Client) CreateRecordingSchedule(request *CreateRecordingScheduleRequest) (_result *CreateRecordingScheduleResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateRecordingScheduleHeaders{}
	_result = &CreateRecordingScheduleResponse{}
	_body, _err := client.CreateRecordingScheduleWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建团队
//
// @param request - CreateTeamRequest
//
// @param headers - CreateTeamHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTeamResponse
func (client *Client) CreateTeamWithOptions(request *CreateTeamRequest, headers *CreateTeamHeaders, runtime *util.RuntimeOptions) (_result *CreateTeamResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.AdminUserIds)) {
		body["adminUserIds"] = request.AdminUserIds
	}

	if !tea.BoolValue(util.IsUnset(request.DialectCode)) {
		body["dialectCode"] = request.DialectCode
	}

	if !tea.BoolValue(util.IsUnset(request.Name)) {
		body["name"] = request.Name
	}

	if !tea.BoolValue(util.IsUnset(request.ParentTeamCode)) {
		body["parentTeamCode"] = request.ParentTeamCode
	}

	if !tea.BoolValue(util.IsUnset(request.SceneCodes)) {
		body["sceneCodes"] = request.SceneCodes
	}

	if !tea.BoolValue(util.IsUnset(request.SolutionCode)) {
		body["solutionCode"] = request.SolutionCode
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
		Action:      tea.String("CreateTeam"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/teams"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateTeamResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建团队
//
// @param request - CreateTeamRequest
//
// @return CreateTeamResponse
func (client *Client) CreateTeam(request *CreateTeamRequest) (_result *CreateTeamResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateTeamHeaders{}
	_result = &CreateTeamResponse{}
	_body, _err := client.CreateTeamWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 删除看鉴任务
//
// @param request - DeleteKanjianTaskRequest
//
// @param headers - DeleteKanjianTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteKanjianTaskResponse
func (client *Client) DeleteKanjianTaskWithOptions(request *DeleteKanjianTaskRequest, headers *DeleteKanjianTaskHeaders, runtime *util.RuntimeOptions) (_result *DeleteKanjianTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.OperatorUserId)) {
		query["operatorUserId"] = request.OperatorUserId
	}

	if !tea.BoolValue(util.IsUnset(request.TaskId)) {
		query["taskId"] = request.TaskId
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
		Action:      tea.String("DeleteKanjianTask"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/tasks"),
		Method:      tea.String("DELETE"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &DeleteKanjianTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 删除看鉴任务
//
// @param request - DeleteKanjianTaskRequest
//
// @return DeleteKanjianTaskResponse
func (client *Client) DeleteKanjianTask(request *DeleteKanjianTaskRequest) (_result *DeleteKanjianTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &DeleteKanjianTaskHeaders{}
	_result = &DeleteKanjianTaskResponse{}
	_body, _err := client.DeleteKanjianTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 删除录制计划
//
// @param request - DeleteRecordingScheduleRequest
//
// @param headers - DeleteRecordingScheduleHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteRecordingScheduleResponse
func (client *Client) DeleteRecordingScheduleWithOptions(taskId *string, request *DeleteRecordingScheduleRequest, headers *DeleteRecordingScheduleHeaders, runtime *util.RuntimeOptions) (_result *DeleteRecordingScheduleResponse, _err error) {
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
		Action:      tea.String("DeleteRecordingSchedule"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/devices/recording/schedules/" + tea.StringValue(taskId)),
		Method:      tea.String("DELETE"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &DeleteRecordingScheduleResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 删除录制计划
//
// @param request - DeleteRecordingScheduleRequest
//
// @return DeleteRecordingScheduleResponse
func (client *Client) DeleteRecordingSchedule(taskId *string, request *DeleteRecordingScheduleRequest) (_result *DeleteRecordingScheduleResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &DeleteRecordingScheduleHeaders{}
	_result = &DeleteRecordingScheduleResponse{}
	_body, _err := client.DeleteRecordingScheduleWithOptions(taskId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取 A1 系列企业设备当前绑定关系
//
// @param request - GetA1DeviceBindingRequest
//
// @param headers - GetA1DeviceBindingHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetA1DeviceBindingResponse
func (client *Client) GetA1DeviceBindingWithOptions(request *GetA1DeviceBindingRequest, headers *GetA1DeviceBindingHeaders, runtime *util.RuntimeOptions) (_result *GetA1DeviceBindingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Sn)) {
		body["sn"] = request.Sn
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
		Action:      tea.String("GetA1DeviceBinding"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/a1/devices/binding/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetA1DeviceBindingResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取 A1 系列企业设备当前绑定关系
//
// @param request - GetA1DeviceBindingRequest
//
// @return GetA1DeviceBindingResponse
func (client *Client) GetA1DeviceBinding(request *GetA1DeviceBindingRequest) (_result *GetA1DeviceBindingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetA1DeviceBindingHeaders{}
	_result = &GetA1DeviceBindingResponse{}
	_body, _err := client.GetA1DeviceBindingWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取 A1 系列企业设备详情
//
// @param request - GetA1DeviceDetailRequest
//
// @param headers - GetA1DeviceDetailHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetA1DeviceDetailResponse
func (client *Client) GetA1DeviceDetailWithOptions(request *GetA1DeviceDetailRequest, headers *GetA1DeviceDetailHeaders, runtime *util.RuntimeOptions) (_result *GetA1DeviceDetailResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Sn)) {
		body["sn"] = request.Sn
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
		Action:      tea.String("GetA1DeviceDetail"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/a1/devices/info/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetA1DeviceDetailResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取 A1 系列企业设备详情
//
// @param request - GetA1DeviceDetailRequest
//
// @return GetA1DeviceDetailResponse
func (client *Client) GetA1DeviceDetail(request *GetA1DeviceDetailRequest) (_result *GetA1DeviceDetailResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetA1DeviceDetailHeaders{}
	_result = &GetA1DeviceDetailResponse{}
	_body, _err := client.GetA1DeviceDetailWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询ASR转写结果
//
// @param request - GetAsrTranscriptionRequest
//
// @param headers - GetAsrTranscriptionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAsrTranscriptionResponse
func (client *Client) GetAsrTranscriptionWithOptions(request *GetAsrTranscriptionRequest, headers *GetAsrTranscriptionHeaders, runtime *util.RuntimeOptions) (_result *GetAsrTranscriptionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.MaxResults)) {
		query["maxResults"] = request.MaxResults
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		query["nextToken"] = request.NextToken
	}

	if !tea.BoolValue(util.IsUnset(request.TaskId)) {
		query["taskId"] = request.TaskId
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
		Action:      tea.String("GetAsrTranscription"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/asr/transcriptions"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetAsrTranscriptionResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询ASR转写结果
//
// @param request - GetAsrTranscriptionRequest
//
// @return GetAsrTranscriptionResponse
func (client *Client) GetAsrTranscription(request *GetAsrTranscriptionRequest) (_result *GetAsrTranscriptionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetAsrTranscriptionHeaders{}
	_result = &GetAsrTranscriptionResponse{}
	_body, _err := client.GetAsrTranscriptionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取音频文件下载地址
//
// @param request - GetAudioFileDownloadInfoRequest
//
// @param headers - GetAudioFileDownloadInfoHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAudioFileDownloadInfoResponse
func (client *Client) GetAudioFileDownloadInfoWithOptions(request *GetAudioFileDownloadInfoRequest, headers *GetAudioFileDownloadInfoHeaders, runtime *util.RuntimeOptions) (_result *GetAudioFileDownloadInfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.DeviceType)) {
		body["deviceType"] = request.DeviceType
	}

	if !tea.BoolValue(util.IsUnset(request.FileId)) {
		body["fileId"] = request.FileId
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
		Action:      tea.String("GetAudioFileDownloadInfo"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/device/audio/download"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetAudioFileDownloadInfoResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取音频文件下载地址
//
// @param request - GetAudioFileDownloadInfoRequest
//
// @return GetAudioFileDownloadInfoResponse
func (client *Client) GetAudioFileDownloadInfo(request *GetAudioFileDownloadInfoRequest) (_result *GetAudioFileDownloadInfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetAudioFileDownloadInfoHeaders{}
	_result = &GetAudioFileDownloadInfoResponse{}
	_body, _err := client.GetAudioFileDownloadInfoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取音频文件信息
//
// @param request - GetAudioFileInfoRequest
//
// @param headers - GetAudioFileInfoHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAudioFileInfoResponse
func (client *Client) GetAudioFileInfoWithOptions(request *GetAudioFileInfoRequest, headers *GetAudioFileInfoHeaders, runtime *util.RuntimeOptions) (_result *GetAudioFileInfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.DeviceType)) {
		body["deviceType"] = request.DeviceType
	}

	if !tea.BoolValue(util.IsUnset(request.FileId)) {
		body["fileId"] = request.FileId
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
		Action:      tea.String("GetAudioFileInfo"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/device/audio/get"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetAudioFileInfoResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取音频文件信息
//
// @param request - GetAudioFileInfoRequest
//
// @return GetAudioFileInfoResponse
func (client *Client) GetAudioFileInfo(request *GetAudioFileInfoRequest) (_result *GetAudioFileInfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetAudioFileInfoHeaders{}
	_result = &GetAudioFileInfoResponse{}
	_body, _err := client.GetAudioFileInfoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取音频转写信息
//
// @param request - GetAudioTranscriptRequest
//
// @param headers - GetAudioTranscriptHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAudioTranscriptResponse
func (client *Client) GetAudioTranscriptWithOptions(fileId *string, request *GetAudioTranscriptRequest, headers *GetAudioTranscriptHeaders, runtime *util.RuntimeOptions) (_result *GetAudioTranscriptResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		query["userId"] = request.UserId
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
		Action:      tea.String("GetAudioTranscript"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/audio/raw/files/" + tea.StringValue(fileId) + "/transcripts"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetAudioTranscriptResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取音频转写信息
//
// @param request - GetAudioTranscriptRequest
//
// @return GetAudioTranscriptResponse
func (client *Client) GetAudioTranscript(fileId *string, request *GetAudioTranscriptRequest) (_result *GetAudioTranscriptResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetAudioTranscriptHeaders{}
	_result = &GetAudioTranscriptResponse{}
	_body, _err := client.GetAudioTranscriptWithOptions(fileId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询客户数据
//
// @param request - GetCustomerInfoRequest
//
// @param headers - GetCustomerInfoHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCustomerInfoResponse
func (client *Client) GetCustomerInfoWithOptions(request *GetCustomerInfoRequest, headers *GetCustomerInfoHeaders, runtime *util.RuntimeOptions) (_result *GetCustomerInfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CustomerId)) {
		query["customerId"] = request.CustomerId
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
		Action:      tea.String("GetCustomerInfo"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/customer"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetCustomerInfoResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询客户数据
//
// @param request - GetCustomerInfoRequest
//
// @return GetCustomerInfoResponse
func (client *Client) GetCustomerInfo(request *GetCustomerInfoRequest) (_result *GetCustomerInfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetCustomerInfoHeaders{}
	_result = &GetCustomerInfoResponse{}
	_body, _err := client.GetCustomerInfoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取客户洞察信息
//
// @param request - GetCustomerInsightRequest
//
// @param headers - GetCustomerInsightHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCustomerInsightResponse
func (client *Client) GetCustomerInsightWithOptions(request *GetCustomerInsightRequest, headers *GetCustomerInsightHeaders, runtime *util.RuntimeOptions) (_result *GetCustomerInsightResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CustomerId)) {
		query["customerId"] = request.CustomerId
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
		Action:      tea.String("GetCustomerInsight"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/customers/insights"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetCustomerInsightResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取客户洞察信息
//
// @param request - GetCustomerInsightRequest
//
// @return GetCustomerInsightResponse
func (client *Client) GetCustomerInsight(request *GetCustomerInsightRequest) (_result *GetCustomerInsightResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetCustomerInsightHeaders{}
	_result = &GetCustomerInsightResponse{}
	_body, _err := client.GetCustomerInsightWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询企业看鉴 BV 设备详情
//
// @param request - GetKanjianDeviceRequest
//
// @param headers - GetKanjianDeviceHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKanjianDeviceResponse
func (client *Client) GetKanjianDeviceWithOptions(request *GetKanjianDeviceRequest, headers *GetKanjianDeviceHeaders, runtime *util.RuntimeOptions) (_result *GetKanjianDeviceResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.DeviceSn)) {
		query["deviceSn"] = request.DeviceSn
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
		Action:      tea.String("GetKanjianDevice"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/devices/detail"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetKanjianDeviceResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询企业看鉴 BV 设备详情
//
// @param request - GetKanjianDeviceRequest
//
// @return GetKanjianDeviceResponse
func (client *Client) GetKanjianDevice(request *GetKanjianDeviceRequest) (_result *GetKanjianDeviceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetKanjianDeviceHeaders{}
	_result = &GetKanjianDeviceResponse{}
	_body, _err := client.GetKanjianDeviceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询看鉴记录详情
//
// @param request - GetKanjianRecordRequest
//
// @param headers - GetKanjianRecordHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKanjianRecordResponse
func (client *Client) GetKanjianRecordWithOptions(request *GetKanjianRecordRequest, headers *GetKanjianRecordHeaders, runtime *util.RuntimeOptions) (_result *GetKanjianRecordResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.RecordId)) {
		query["recordId"] = request.RecordId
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
		Action:      tea.String("GetKanjianRecord"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/records/detail"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetKanjianRecordResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询看鉴记录详情
//
// @param request - GetKanjianRecordRequest
//
// @return GetKanjianRecordResponse
func (client *Client) GetKanjianRecord(request *GetKanjianRecordRequest) (_result *GetKanjianRecordResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetKanjianRecordHeaders{}
	_result = &GetKanjianRecordResponse{}
	_body, _err := client.GetKanjianRecordWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询看鉴主任务详情及子任务列表
//
// @param request - GetKanjianTaskRequest
//
// @param headers - GetKanjianTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKanjianTaskResponse
func (client *Client) GetKanjianTaskWithOptions(request *GetKanjianTaskRequest, headers *GetKanjianTaskHeaders, runtime *util.RuntimeOptions) (_result *GetKanjianTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.TaskId)) {
		query["taskId"] = request.TaskId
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
		Action:      tea.String("GetKanjianTask"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/tasks/detail"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetKanjianTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询看鉴主任务详情及子任务列表
//
// @param request - GetKanjianTaskRequest
//
// @return GetKanjianTaskResponse
func (client *Client) GetKanjianTask(request *GetKanjianTaskRequest) (_result *GetKanjianTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetKanjianTaskHeaders{}
	_result = &GetKanjianTaskResponse{}
	_body, _err := client.GetKanjianTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取录制计划
//
// @param request - GetRecordingScheduleRequest
//
// @param headers - GetRecordingScheduleHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRecordingScheduleResponse
func (client *Client) GetRecordingScheduleWithOptions(taskId *string, request *GetRecordingScheduleRequest, headers *GetRecordingScheduleHeaders, runtime *util.RuntimeOptions) (_result *GetRecordingScheduleResponse, _err error) {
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
		Action:      tea.String("GetRecordingSchedule"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/devices/recording/schedules/" + tea.StringValue(taskId)),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetRecordingScheduleResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取录制计划
//
// @param request - GetRecordingScheduleRequest
//
// @return GetRecordingScheduleResponse
func (client *Client) GetRecordingSchedule(taskId *string, request *GetRecordingScheduleRequest) (_result *GetRecordingScheduleResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetRecordingScheduleHeaders{}
	_result = &GetRecordingScheduleResponse{}
	_body, _err := client.GetRecordingScheduleWithOptions(taskId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取服务章节摘要
//
// @param request - GetServiceChapterSummaryRequest
//
// @param headers - GetServiceChapterSummaryHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetServiceChapterSummaryResponse
func (client *Client) GetServiceChapterSummaryWithOptions(request *GetServiceChapterSummaryRequest, headers *GetServiceChapterSummaryHeaders, runtime *util.RuntimeOptions) (_result *GetServiceChapterSummaryResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.RecordId)) {
		query["recordId"] = request.RecordId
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
		Action:      tea.String("GetServiceChapterSummary"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/service/chapters/summary"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetServiceChapterSummaryResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取服务章节摘要
//
// @param request - GetServiceChapterSummaryRequest
//
// @return GetServiceChapterSummaryResponse
func (client *Client) GetServiceChapterSummary(request *GetServiceChapterSummaryRequest) (_result *GetServiceChapterSummaryResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetServiceChapterSummaryHeaders{}
	_result = &GetServiceChapterSummaryResponse{}
	_body, _err := client.GetServiceChapterSummaryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取服务会话总结
//
// @param request - GetServiceChatSummaryRequest
//
// @param headers - GetServiceChatSummaryHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetServiceChatSummaryResponse
func (client *Client) GetServiceChatSummaryWithOptions(request *GetServiceChatSummaryRequest, headers *GetServiceChatSummaryHeaders, runtime *util.RuntimeOptions) (_result *GetServiceChatSummaryResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.RecordId)) {
		query["recordId"] = request.RecordId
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
		Action:      tea.String("GetServiceChatSummary"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/service/chats/summary"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetServiceChatSummaryResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取服务会话总结
//
// @param request - GetServiceChatSummaryRequest
//
// @return GetServiceChatSummaryResponse
func (client *Client) GetServiceChatSummary(request *GetServiceChatSummaryRequest) (_result *GetServiceChatSummaryResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetServiceChatSummaryHeaders{}
	_result = &GetServiceChatSummaryResponse{}
	_body, _err := client.GetServiceChatSummaryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询服务质检信息
//
// @param request - GetServiceQualityInspectionRequest
//
// @param headers - GetServiceQualityInspectionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetServiceQualityInspectionResponse
func (client *Client) GetServiceQualityInspectionWithOptions(request *GetServiceQualityInspectionRequest, headers *GetServiceQualityInspectionHeaders, runtime *util.RuntimeOptions) (_result *GetServiceQualityInspectionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.RecordId)) {
		query["recordId"] = request.RecordId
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
		Action:      tea.String("GetServiceQualityInspection"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/service/quality-inspections"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetServiceQualityInspectionResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询服务质检信息
//
// @param request - GetServiceQualityInspectionRequest
//
// @return GetServiceQualityInspectionResponse
func (client *Client) GetServiceQualityInspection(request *GetServiceQualityInspectionRequest) (_result *GetServiceQualityInspectionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetServiceQualityInspectionHeaders{}
	_result = &GetServiceQualityInspectionResponse{}
	_body, _err := client.GetServiceQualityInspectionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取单条服务记录
//
// @param request - GetServiceRecordRequest
//
// @param headers - GetServiceRecordHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetServiceRecordResponse
func (client *Client) GetServiceRecordWithOptions(request *GetServiceRecordRequest, headers *GetServiceRecordHeaders, runtime *util.RuntimeOptions) (_result *GetServiceRecordResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Id)) {
		query["id"] = request.Id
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
		Action:      tea.String("GetServiceRecord"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/service-record"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetServiceRecordResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取单条服务记录
//
// @param request - GetServiceRecordRequest
//
// @return GetServiceRecordResponse
func (client *Client) GetServiceRecord(request *GetServiceRecordRequest) (_result *GetServiceRecordResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetServiceRecordHeaders{}
	_result = &GetServiceRecordResponse{}
	_body, _err := client.GetServiceRecordWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取服务记录音频转写信息
//
// @param request - GetServiceRecordTranscriptRequest
//
// @param headers - GetServiceRecordTranscriptHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetServiceRecordTranscriptResponse
func (client *Client) GetServiceRecordTranscriptWithOptions(request *GetServiceRecordTranscriptRequest, headers *GetServiceRecordTranscriptHeaders, runtime *util.RuntimeOptions) (_result *GetServiceRecordTranscriptResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Id)) {
		query["id"] = request.Id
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
		Action:      tea.String("GetServiceRecordTranscript"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/service/transcript"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetServiceRecordTranscriptResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取服务记录音频转写信息
//
// @param request - GetServiceRecordTranscriptRequest
//
// @return GetServiceRecordTranscriptResponse
func (client *Client) GetServiceRecordTranscript(request *GetServiceRecordTranscriptRequest) (_result *GetServiceRecordTranscriptResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetServiceRecordTranscriptHeaders{}
	_result = &GetServiceRecordTranscriptResponse{}
	_body, _err := client.GetServiceRecordTranscriptWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取分析方案配置
//
// @param request - GetSolutionConfigRequest
//
// @param headers - GetSolutionConfigHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSolutionConfigResponse
func (client *Client) GetSolutionConfigWithOptions(request *GetSolutionConfigRequest, headers *GetSolutionConfigHeaders, runtime *util.RuntimeOptions) (_result *GetSolutionConfigResponse, _err error) {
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
		Action:      tea.String("GetSolutionConfig"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/solutions/configurations"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetSolutionConfigResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取分析方案配置
//
// @param request - GetSolutionConfigRequest
//
// @return GetSolutionConfigResponse
func (client *Client) GetSolutionConfig(request *GetSolutionConfigRequest) (_result *GetSolutionConfigResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetSolutionConfigHeaders{}
	_result = &GetSolutionConfigResponse{}
	_body, _err := client.GetSolutionConfigWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取团队信息
//
// @param request - GetTeamRequest
//
// @param headers - GetTeamHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTeamResponse
func (client *Client) GetTeamWithOptions(teamCode *string, request *GetTeamRequest, headers *GetTeamHeaders, runtime *util.RuntimeOptions) (_result *GetTeamResponse, _err error) {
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
		Action:      tea.String("GetTeam"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/teams/" + tea.StringValue(teamCode)),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetTeamResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取团队信息
//
// @param request - GetTeamRequest
//
// @return GetTeamResponse
func (client *Client) GetTeam(teamCode *string, request *GetTeamRequest) (_result *GetTeamResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetTeamHeaders{}
	_result = &GetTeamResponse{}
	_body, _err := client.GetTeamWithOptions(teamCode, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询团队成员
//
// @param request - GetTeamMemberRequest
//
// @param headers - GetTeamMemberHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTeamMemberResponse
func (client *Client) GetTeamMemberWithOptions(teamCode *string, request *GetTeamMemberRequest, headers *GetTeamMemberHeaders, runtime *util.RuntimeOptions) (_result *GetTeamMemberResponse, _err error) {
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
		Action:      tea.String("GetTeamMember"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/teams/" + tea.StringValue(teamCode) + "/members"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetTeamMemberResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询团队成员
//
// @param request - GetTeamMemberRequest
//
// @return GetTeamMemberResponse
func (client *Client) GetTeamMember(teamCode *string, request *GetTeamMemberRequest) (_result *GetTeamMemberResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetTeamMemberHeaders{}
	_result = &GetTeamMemberResponse{}
	_body, _err := client.GetTeamMemberWithOptions(teamCode, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取文件转写的概要信息
//
// @param request - GetTranscriptSummaryRequest
//
// @param headers - GetTranscriptSummaryHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTranscriptSummaryResponse
func (client *Client) GetTranscriptSummaryWithOptions(request *GetTranscriptSummaryRequest, headers *GetTranscriptSummaryHeaders, runtime *util.RuntimeOptions) (_result *GetTranscriptSummaryResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.DeviceType)) {
		query["deviceType"] = request.DeviceType
	}

	if !tea.BoolValue(util.IsUnset(request.FileId)) {
		query["fileId"] = request.FileId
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
		Action:      tea.String("GetTranscriptSummary"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/transcripts/summary"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetTranscriptSummaryResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取文件转写的概要信息
//
// @param request - GetTranscriptSummaryRequest
//
// @return GetTranscriptSummaryResponse
func (client *Client) GetTranscriptSummary(request *GetTranscriptSummaryRequest) (_result *GetTranscriptSummaryResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetTranscriptSummaryHeaders{}
	_result = &GetTranscriptSummaryResponse{}
	_body, _err := client.GetTranscriptSummaryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询 A1 系列企业设备列表
//
// @param request - ListA1DeviceRequest
//
// @param headers - ListA1DeviceHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListA1DeviceResponse
func (client *Client) ListA1DeviceWithOptions(request *ListA1DeviceRequest, headers *ListA1DeviceHeaders, runtime *util.RuntimeOptions) (_result *ListA1DeviceResponse, _err error) {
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
		Action:      tea.String("ListA1Device"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/a1/devices/list"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ListA1DeviceResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询 A1 系列企业设备列表
//
// @param request - ListA1DeviceRequest
//
// @return ListA1DeviceResponse
func (client *Client) ListA1Device(request *ListA1DeviceRequest) (_result *ListA1DeviceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ListA1DeviceHeaders{}
	_result = &ListA1DeviceResponse{}
	_body, _err := client.ListA1DeviceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询指定绑定人在授权企业中的 A1、A2 企业版设备
//
// @param request - ListA1IndustryUserDevicesRequest
//
// @param headers - ListA1IndustryUserDevicesHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListA1IndustryUserDevicesResponse
func (client *Client) ListA1IndustryUserDevicesWithOptions(request *ListA1IndustryUserDevicesRequest, headers *ListA1IndustryUserDevicesHeaders, runtime *util.RuntimeOptions) (_result *ListA1IndustryUserDevicesResponse, _err error) {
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

	if !tea.BoolValue(util.IsUnset(request.UnionId)) {
		body["unionId"] = request.UnionId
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
		Action:      tea.String("ListA1IndustryUserDevices"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/a1/industry/users/devices/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ListA1IndustryUserDevicesResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询指定绑定人在授权企业中的 A1、A2 企业版设备
//
// @param request - ListA1IndustryUserDevicesRequest
//
// @return ListA1IndustryUserDevicesResponse
func (client *Client) ListA1IndustryUserDevices(request *ListA1IndustryUserDevicesRequest) (_result *ListA1IndustryUserDevicesResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ListA1IndustryUserDevicesHeaders{}
	_result = &ListA1IndustryUserDevicesResponse{}
	_body, _err := client.ListA1IndustryUserDevicesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询客户列表
//
// @param request - ListCustomerRequest
//
// @param headers - ListCustomerHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCustomerResponse
func (client *Client) ListCustomerWithOptions(request *ListCustomerRequest, headers *ListCustomerHeaders, runtime *util.RuntimeOptions) (_result *ListCustomerResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.EndTime)) {
		query["endTime"] = request.EndTime
	}

	if !tea.BoolValue(util.IsUnset(request.MaxResults)) {
		query["maxResults"] = request.MaxResults
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		query["nextToken"] = request.NextToken
	}

	if !tea.BoolValue(util.IsUnset(request.OwnerUserId)) {
		query["ownerUserId"] = request.OwnerUserId
	}

	if !tea.BoolValue(util.IsUnset(request.StartTime)) {
		query["startTime"] = request.StartTime
	}

	if !tea.BoolValue(util.IsUnset(request.TeamCode)) {
		query["teamCode"] = request.TeamCode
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
		Action:      tea.String("ListCustomer"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/customers"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ListCustomerResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询客户列表
//
// @param request - ListCustomerRequest
//
// @return ListCustomerResponse
func (client *Client) ListCustomer(request *ListCustomerRequest) (_result *ListCustomerResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ListCustomerHeaders{}
	_result = &ListCustomerResponse{}
	_body, _err := client.ListCustomerWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询设备列表
//
// @param request - ListDeviceRequest
//
// @param headers - ListDeviceHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDeviceResponse
func (client *Client) ListDeviceWithOptions(request *ListDeviceRequest, headers *ListDeviceHeaders, runtime *util.RuntimeOptions) (_result *ListDeviceResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.MaxResults)) {
		query["maxResults"] = request.MaxResults
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		query["nextToken"] = request.NextToken
	}

	if !tea.BoolValue(util.IsUnset(request.Sn)) {
		query["sn"] = request.Sn
	}

	if !tea.BoolValue(util.IsUnset(request.TeamCode)) {
		query["teamCode"] = request.TeamCode
	}

	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		query["userId"] = request.UserId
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
		Action:      tea.String("ListDevice"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/devices"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ListDeviceResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询设备列表
//
// @param request - ListDeviceRequest
//
// @return ListDeviceResponse
func (client *Client) ListDevice(request *ListDeviceRequest) (_result *ListDeviceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ListDeviceHeaders{}
	_result = &ListDeviceResponse{}
	_body, _err := client.ListDeviceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询设备录音时长
//
// @param request - ListDeviceRecordingDurationRequest
//
// @param headers - ListDeviceRecordingDurationHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDeviceRecordingDurationResponse
func (client *Client) ListDeviceRecordingDurationWithOptions(request *ListDeviceRecordingDurationRequest, headers *ListDeviceRecordingDurationHeaders, runtime *util.RuntimeOptions) (_result *ListDeviceRecordingDurationResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.EndTime)) {
		query["endTime"] = request.EndTime
	}

	if !tea.BoolValue(util.IsUnset(request.MaxResults)) {
		query["maxResults"] = request.MaxResults
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		query["nextToken"] = request.NextToken
	}

	if !tea.BoolValue(util.IsUnset(request.Sn)) {
		query["sn"] = request.Sn
	}

	if !tea.BoolValue(util.IsUnset(request.StartTime)) {
		query["startTime"] = request.StartTime
	}

	if !tea.BoolValue(util.IsUnset(request.TeamCode)) {
		query["teamCode"] = request.TeamCode
	}

	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		query["userId"] = request.UserId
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
		Action:      tea.String("ListDeviceRecordingDuration"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/devices/recording-durations"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ListDeviceRecordingDurationResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询设备录音时长
//
// @param request - ListDeviceRecordingDurationRequest
//
// @return ListDeviceRecordingDurationResponse
func (client *Client) ListDeviceRecordingDuration(request *ListDeviceRecordingDurationRequest) (_result *ListDeviceRecordingDurationResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ListDeviceRecordingDurationHeaders{}
	_result = &ListDeviceRecordingDurationResponse{}
	_body, _err := client.ListDeviceRecordingDurationWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询看鉴 BV 设备列表
//
// @param request - ListKanjianDevicesRequest
//
// @param headers - ListKanjianDevicesHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKanjianDevicesResponse
func (client *Client) ListKanjianDevicesWithOptions(request *ListKanjianDevicesRequest, headers *ListKanjianDevicesHeaders, runtime *util.RuntimeOptions) (_result *ListKanjianDevicesResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Cursor)) {
		query["cursor"] = request.Cursor
	}

	if !tea.BoolValue(util.IsUnset(request.PageSize)) {
		query["pageSize"] = request.PageSize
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
		Action:      tea.String("ListKanjianDevices"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/devices"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ListKanjianDevicesResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询看鉴 BV 设备列表
//
// @param request - ListKanjianDevicesRequest
//
// @return ListKanjianDevicesResponse
func (client *Client) ListKanjianDevices(request *ListKanjianDevicesRequest) (_result *ListKanjianDevicesResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ListKanjianDevicesHeaders{}
	_result = &ListKanjianDevicesResponse{}
	_body, _err := client.ListKanjianDevicesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询看鉴记录列表
//
// @param request - ListKanjianRecordsRequest
//
// @param headers - ListKanjianRecordsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKanjianRecordsResponse
func (client *Client) ListKanjianRecordsWithOptions(request *ListKanjianRecordsRequest, headers *ListKanjianRecordsHeaders, runtime *util.RuntimeOptions) (_result *ListKanjianRecordsResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Cursor)) {
		query["cursor"] = request.Cursor
	}

	if !tea.BoolValue(util.IsUnset(request.DeviceSn)) {
		query["deviceSn"] = request.DeviceSn
	}

	if !tea.BoolValue(util.IsUnset(request.EndTime)) {
		query["endTime"] = request.EndTime
	}

	if !tea.BoolValue(util.IsUnset(request.MainTaskId)) {
		query["mainTaskId"] = request.MainTaskId
	}

	if !tea.BoolValue(util.IsUnset(request.OperatorUserId)) {
		query["operatorUserId"] = request.OperatorUserId
	}

	if !tea.BoolValue(util.IsUnset(request.PageSize)) {
		query["pageSize"] = request.PageSize
	}

	if !tea.BoolValue(util.IsUnset(request.Source)) {
		query["source"] = request.Source
	}

	if !tea.BoolValue(util.IsUnset(request.StartTime)) {
		query["startTime"] = request.StartTime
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
		Action:      tea.String("ListKanjianRecords"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/records"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ListKanjianRecordsResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询看鉴记录列表
//
// @param request - ListKanjianRecordsRequest
//
// @return ListKanjianRecordsResponse
func (client *Client) ListKanjianRecords(request *ListKanjianRecordsRequest) (_result *ListKanjianRecordsResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ListKanjianRecordsHeaders{}
	_result = &ListKanjianRecordsResponse{}
	_body, _err := client.ListKanjianRecordsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询看鉴任务列表
//
// @param request - ListKanjianTasksRequest
//
// @param headers - ListKanjianTasksHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKanjianTasksResponse
func (client *Client) ListKanjianTasksWithOptions(request *ListKanjianTasksRequest, headers *ListKanjianTasksHeaders, runtime *util.RuntimeOptions) (_result *ListKanjianTasksResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Cursor)) {
		query["cursor"] = request.Cursor
	}

	if !tea.BoolValue(util.IsUnset(request.PageSize)) {
		query["pageSize"] = request.PageSize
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
		Action:      tea.String("ListKanjianTasks"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/tasks"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ListKanjianTasksResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询看鉴任务列表
//
// @param request - ListKanjianTasksRequest
//
// @return ListKanjianTasksResponse
func (client *Client) ListKanjianTasks(request *ListKanjianTasksRequest) (_result *ListKanjianTasksResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ListKanjianTasksHeaders{}
	_result = &ListKanjianTasksResponse{}
	_body, _err := client.ListKanjianTasksWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询服务记录
//
// @param request - ListServiceRecordRequest
//
// @param headers - ListServiceRecordHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListServiceRecordResponse
func (client *Client) ListServiceRecordWithOptions(request *ListServiceRecordRequest, headers *ListServiceRecordHeaders, runtime *util.RuntimeOptions) (_result *ListServiceRecordResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CustomerId)) {
		query["customerId"] = request.CustomerId
	}

	if !tea.BoolValue(util.IsUnset(request.EndTime)) {
		query["endTime"] = request.EndTime
	}

	if !tea.BoolValue(util.IsUnset(request.MaxResults)) {
		query["maxResults"] = request.MaxResults
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		query["nextToken"] = request.NextToken
	}

	if !tea.BoolValue(util.IsUnset(request.OrderNo)) {
		query["orderNo"] = request.OrderNo
	}

	if !tea.BoolValue(util.IsUnset(request.StartTime)) {
		query["startTime"] = request.StartTime
	}

	if !tea.BoolValue(util.IsUnset(request.TeamCode)) {
		query["teamCode"] = request.TeamCode
	}

	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		query["userId"] = request.UserId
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
		Action:      tea.String("ListServiceRecord"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/service-records"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ListServiceRecordResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询服务记录
//
// @param request - ListServiceRecordRequest
//
// @return ListServiceRecordResponse
func (client *Client) ListServiceRecord(request *ListServiceRecordRequest) (_result *ListServiceRecordResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ListServiceRecordHeaders{}
	_result = &ListServiceRecordResponse{}
	_body, _err := client.ListServiceRecordWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询服务记录待办列表
//
// @param request - ListServiceTodoRequest
//
// @param headers - ListServiceTodoHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListServiceTodoResponse
func (client *Client) ListServiceTodoWithOptions(request *ListServiceTodoRequest, headers *ListServiceTodoHeaders, runtime *util.RuntimeOptions) (_result *ListServiceTodoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.RecordId)) {
		query["recordId"] = request.RecordId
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
		Action:      tea.String("ListServiceTodo"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/service-todos"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ListServiceTodoResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询服务记录待办列表
//
// @param request - ListServiceTodoRequest
//
// @return ListServiceTodoResponse
func (client *Client) ListServiceTodo(request *ListServiceTodoRequest) (_result *ListServiceTodoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ListServiceTodoHeaders{}
	_result = &ListServiceTodoResponse{}
	_body, _err := client.ListServiceTodoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询团队列表
//
// @param request - ListTeamRequest
//
// @param headers - ListTeamHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTeamResponse
func (client *Client) ListTeamWithOptions(request *ListTeamRequest, headers *ListTeamHeaders, runtime *util.RuntimeOptions) (_result *ListTeamResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.MaxResults)) {
		query["maxResults"] = request.MaxResults
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		query["nextToken"] = request.NextToken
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
		Action:      tea.String("ListTeam"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/teams"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ListTeamResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询团队列表
//
// @param request - ListTeamRequest
//
// @return ListTeamResponse
func (client *Client) ListTeam(request *ListTeamRequest) (_result *ListTeamResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ListTeamHeaders{}
	_result = &ListTeamResponse{}
	_body, _err := client.ListTeamWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 团队成员管理
//
// @param request - ManageTeamMemberRequest
//
// @param headers - ManageTeamMemberHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ManageTeamMemberResponse
func (client *Client) ManageTeamMemberWithOptions(request *ManageTeamMemberRequest, headers *ManageTeamMemberHeaders, runtime *util.RuntimeOptions) (_result *ManageTeamMemberResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.AddMembers)) {
		body["addMembers"] = request.AddMembers
	}

	if !tea.BoolValue(util.IsUnset(request.RemoveMembers)) {
		body["removeMembers"] = request.RemoveMembers
	}

	if !tea.BoolValue(util.IsUnset(request.TeamCode)) {
		body["teamCode"] = request.TeamCode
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
		Action:      tea.String("ManageTeamMember"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/teams/members"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ManageTeamMemberResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 团队成员管理
//
// @param request - ManageTeamMemberRequest
//
// @return ManageTeamMemberResponse
func (client *Client) ManageTeamMember(request *ManageTeamMemberRequest) (_result *ManageTeamMemberResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ManageTeamMemberHeaders{}
	_result = &ManageTeamMemberResponse{}
	_body, _err := client.ManageTeamMemberWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页拉取看鉴记录的关键识别结果
//
// @param request - PageKanjianRecordAnalysisRequest
//
// @param headers - PageKanjianRecordAnalysisHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PageKanjianRecordAnalysisResponse
func (client *Client) PageKanjianRecordAnalysisWithOptions(request *PageKanjianRecordAnalysisRequest, headers *PageKanjianRecordAnalysisHeaders, runtime *util.RuntimeOptions) (_result *PageKanjianRecordAnalysisResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Cursor)) {
		query["cursor"] = request.Cursor
	}

	if !tea.BoolValue(util.IsUnset(request.PageSize)) {
		query["pageSize"] = request.PageSize
	}

	if !tea.BoolValue(util.IsUnset(request.RecordId)) {
		query["recordId"] = request.RecordId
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
		Action:      tea.String("PageKanjianRecordAnalysis"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/records/analysis"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &PageKanjianRecordAnalysisResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页拉取看鉴记录的关键识别结果
//
// @param request - PageKanjianRecordAnalysisRequest
//
// @return PageKanjianRecordAnalysisResponse
func (client *Client) PageKanjianRecordAnalysis(request *PageKanjianRecordAnalysisRequest) (_result *PageKanjianRecordAnalysisResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &PageKanjianRecordAnalysisHeaders{}
	_result = &PageKanjianRecordAnalysisResponse{}
	_body, _err := client.PageKanjianRecordAnalysisWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页拉取看鉴记录的过程记录结果
//
// @param request - PageKanjianRecordProcessRequest
//
// @param headers - PageKanjianRecordProcessHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PageKanjianRecordProcessResponse
func (client *Client) PageKanjianRecordProcessWithOptions(request *PageKanjianRecordProcessRequest, headers *PageKanjianRecordProcessHeaders, runtime *util.RuntimeOptions) (_result *PageKanjianRecordProcessResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Cursor)) {
		query["cursor"] = request.Cursor
	}

	if !tea.BoolValue(util.IsUnset(request.PageSize)) {
		query["pageSize"] = request.PageSize
	}

	if !tea.BoolValue(util.IsUnset(request.RecordId)) {
		query["recordId"] = request.RecordId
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
		Action:      tea.String("PageKanjianRecordProcess"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/records/process"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &PageKanjianRecordProcessResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页拉取看鉴记录的过程记录结果
//
// @param request - PageKanjianRecordProcessRequest
//
// @return PageKanjianRecordProcessResponse
func (client *Client) PageKanjianRecordProcess(request *PageKanjianRecordProcessRequest) (_result *PageKanjianRecordProcessResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &PageKanjianRecordProcessHeaders{}
	_result = &PageKanjianRecordProcessResponse{}
	_body, _err := client.PageKanjianRecordProcessWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询asr结果
//
// @param request - QueryAsrTaskRequest
//
// @param headers - QueryAsrTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryAsrTaskResponse
func (client *Client) QueryAsrTaskWithOptions(request *QueryAsrTaskRequest, headers *QueryAsrTaskHeaders, runtime *util.RuntimeOptions) (_result *QueryAsrTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.MaxResults)) {
		query["maxResults"] = request.MaxResults
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		query["nextToken"] = request.NextToken
	}

	if !tea.BoolValue(util.IsUnset(request.TaskId)) {
		query["taskId"] = request.TaskId
	}

	if !tea.BoolValue(util.IsUnset(request.UnionId)) {
		query["unionId"] = request.UnionId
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
		Action:      tea.String("QueryAsrTask"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/asr/query"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryAsrTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询asr结果
//
// @param request - QueryAsrTaskRequest
//
// @return QueryAsrTaskResponse
func (client *Client) QueryAsrTask(request *QueryAsrTaskRequest) (_result *QueryAsrTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryAsrTaskHeaders{}
	_result = &QueryAsrTaskResponse{}
	_body, _err := client.QueryAsrTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询指定设备的音频文件列表
//
// @param request - QueryAudioFileRequest
//
// @param headers - QueryAudioFileHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryAudioFileResponse
func (client *Client) QueryAudioFileWithOptions(request *QueryAudioFileRequest, headers *QueryAudioFileHeaders, runtime *util.RuntimeOptions) (_result *QueryAudioFileResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.DeviceType)) {
		body["deviceType"] = request.DeviceType
	}

	if !tea.BoolValue(util.IsUnset(request.EndTimestamp)) {
		body["endTimestamp"] = request.EndTimestamp
	}

	if !tea.BoolValue(util.IsUnset(request.MaxResults)) {
		body["maxResults"] = request.MaxResults
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		body["nextToken"] = request.NextToken
	}

	if !tea.BoolValue(util.IsUnset(request.Sn)) {
		body["sn"] = request.Sn
	}

	if !tea.BoolValue(util.IsUnset(request.StartTimestamp)) {
		body["startTimestamp"] = request.StartTimestamp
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
		Action:      tea.String("QueryAudioFile"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/device/audio/list"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryAudioFileResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询指定设备的音频文件列表
//
// @param request - QueryAudioFileRequest
//
// @return QueryAudioFileResponse
func (client *Client) QueryAudioFile(request *QueryAudioFileRequest) (_result *QueryAudioFileResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryAudioFileHeaders{}
	_result = &QueryAudioFileResponse{}
	_body, _err := client.QueryAudioFileWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 批量获取设备详情
//
// @param request - QueryDeviceDetailRequest
//
// @param headers - QueryDeviceDetailHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryDeviceDetailResponse
func (client *Client) QueryDeviceDetailWithOptions(request *QueryDeviceDetailRequest, headers *QueryDeviceDetailHeaders, runtime *util.RuntimeOptions) (_result *QueryDeviceDetailResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.DeviceType)) {
		body["deviceType"] = request.DeviceType
	}

	if !tea.BoolValue(util.IsUnset(request.SnList)) {
		body["snList"] = request.SnList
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
		Action:      tea.String("QueryDeviceDetail"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/device/list"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryDeviceDetailResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 批量获取设备详情
//
// @param request - QueryDeviceDetailRequest
//
// @return QueryDeviceDetailResponse
func (client *Client) QueryDeviceDetail(request *QueryDeviceDetailRequest) (_result *QueryDeviceDetailResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryDeviceDetailHeaders{}
	_result = &QueryDeviceDetailResponse{}
	_body, _err := client.QueryDeviceDetailWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询设备属性
//
// @param request - QueryDeviceStatusRequest
//
// @param headers - QueryDeviceStatusHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryDeviceStatusResponse
func (client *Client) QueryDeviceStatusWithOptions(request *QueryDeviceStatusRequest, headers *QueryDeviceStatusHeaders, runtime *util.RuntimeOptions) (_result *QueryDeviceStatusResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.DeviceType)) {
		body["deviceType"] = request.DeviceType
	}

	if !tea.BoolValue(util.IsUnset(request.SnList)) {
		body["snList"] = request.SnList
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
		Action:      tea.String("QueryDeviceStatus"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/device/status"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryDeviceStatusResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询设备属性
//
// @param request - QueryDeviceStatusRequest
//
// @return QueryDeviceStatusResponse
func (client *Client) QueryDeviceStatus(request *QueryDeviceStatusRequest) (_result *QueryDeviceStatusResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryDeviceStatusHeaders{}
	_result = &QueryDeviceStatusResponse{}
	_body, _err := client.QueryDeviceStatusWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 根据听记ID获取A1音频文件信息
//
// @param request - QueryFileInfoByMinutesIdRequest
//
// @param headers - QueryFileInfoByMinutesIdHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFileInfoByMinutesIdResponse
func (client *Client) QueryFileInfoByMinutesIdWithOptions(request *QueryFileInfoByMinutesIdRequest, headers *QueryFileInfoByMinutesIdHeaders, runtime *util.RuntimeOptions) (_result *QueryFileInfoByMinutesIdResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.MinutesId)) {
		query["minutesId"] = request.MinutesId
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
		Action:      tea.String("QueryFileInfoByMinutesId"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/audios/minutes"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryFileInfoByMinutesIdResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 根据听记ID获取A1音频文件信息
//
// @param request - QueryFileInfoByMinutesIdRequest
//
// @return QueryFileInfoByMinutesIdResponse
func (client *Client) QueryFileInfoByMinutesId(request *QueryFileInfoByMinutesIdRequest) (_result *QueryFileInfoByMinutesIdResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryFileInfoByMinutesIdHeaders{}
	_result = &QueryFileInfoByMinutesIdResponse{}
	_body, _err := client.QueryFileInfoByMinutesIdWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询指定设备的完整原始录音文件
//
// @param request - QueryRawAudioFileRequest
//
// @param headers - QueryRawAudioFileHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRawAudioFileResponse
func (client *Client) QueryRawAudioFileWithOptions(request *QueryRawAudioFileRequest, headers *QueryRawAudioFileHeaders, runtime *util.RuntimeOptions) (_result *QueryRawAudioFileResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.EndTimestamp)) {
		query["endTimestamp"] = request.EndTimestamp
	}

	if !tea.BoolValue(util.IsUnset(request.MaxResults)) {
		query["maxResults"] = request.MaxResults
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		query["nextToken"] = request.NextToken
	}

	if !tea.BoolValue(util.IsUnset(request.Sn)) {
		query["sn"] = request.Sn
	}

	if !tea.BoolValue(util.IsUnset(request.StartTimestamp)) {
		query["startTimestamp"] = request.StartTimestamp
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
		Action:      tea.String("QueryRawAudioFile"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/audio/raw/files"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryRawAudioFileResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询指定设备的完整原始录音文件
//
// @param request - QueryRawAudioFileRequest
//
// @return QueryRawAudioFileResponse
func (client *Client) QueryRawAudioFile(request *QueryRawAudioFileRequest) (_result *QueryRawAudioFileResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryRawAudioFileHeaders{}
	_result = &QueryRawAudioFileResponse{}
	_body, _err := client.QueryRawAudioFileWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询销售洞察数据
//
// @param tmpReq - QuerySalesInsightsRequest
//
// @param headers - QuerySalesInsightsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySalesInsightsResponse
func (client *Client) QuerySalesInsightsWithOptions(tmpReq *QuerySalesInsightsRequest, headers *QuerySalesInsightsHeaders, runtime *util.RuntimeOptions) (_result *QuerySalesInsightsResponse, _err error) {
	_err = util.ValidateModel(tmpReq)
	if _err != nil {
		return _result, _err
	}
	request := &QuerySalesInsightsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !tea.BoolValue(util.IsUnset(tmpReq.UserIdList)) {
		request.UserIdListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserIdList, tea.String("userIdList"), tea.String("json"))
	}

	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.AnalysisDate)) {
		query["analysisDate"] = request.AnalysisDate
	}

	if !tea.BoolValue(util.IsUnset(request.UserIdListShrink)) {
		query["userIdList"] = request.UserIdListShrink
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
		Action:      tea.String("QuerySalesInsights"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/sales/insights"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QuerySalesInsightsResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询销售洞察数据
//
// @param request - QuerySalesInsightsRequest
//
// @return QuerySalesInsightsResponse
func (client *Client) QuerySalesInsights(request *QuerySalesInsightsRequest) (_result *QuerySalesInsightsResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QuerySalesInsightsHeaders{}
	_result = &QuerySalesInsightsResponse{}
	_body, _err := client.QuerySalesInsightsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询服务记录定位信息
//
// @param tmpReq - QueryServiceRecordLocationRequest
//
// @param headers - QueryServiceRecordLocationHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryServiceRecordLocationResponse
func (client *Client) QueryServiceRecordLocationWithOptions(tmpReq *QueryServiceRecordLocationRequest, headers *QueryServiceRecordLocationHeaders, runtime *util.RuntimeOptions) (_result *QueryServiceRecordLocationResponse, _err error) {
	_err = util.ValidateModel(tmpReq)
	if _err != nil {
		return _result, _err
	}
	request := &QueryServiceRecordLocationShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !tea.BoolValue(util.IsUnset(tmpReq.RecordIdList)) {
		request.RecordIdListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RecordIdList, tea.String("recordIdList"), tea.String("json"))
	}

	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.LocationAmountLimit)) {
		query["locationAmountLimit"] = request.LocationAmountLimit
	}

	if !tea.BoolValue(util.IsUnset(request.RecordIdListShrink)) {
		query["recordIdList"] = request.RecordIdListShrink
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
		Action:      tea.String("QueryServiceRecordLocation"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/service-record/location"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryServiceRecordLocationResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询服务记录定位信息
//
// @param request - QueryServiceRecordLocationRequest
//
// @return QueryServiceRecordLocationResponse
func (client *Client) QueryServiceRecordLocation(request *QueryServiceRecordLocationRequest) (_result *QueryServiceRecordLocationResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryServiceRecordLocationHeaders{}
	_result = &QueryServiceRecordLocationResponse{}
	_body, _err := client.QueryServiceRecordLocationWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询员工统计数据
//
// @param request - QueryStaffStatisticDataRequest
//
// @param headers - QueryStaffStatisticDataHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryStaffStatisticDataResponse
func (client *Client) QueryStaffStatisticDataWithOptions(request *QueryStaffStatisticDataRequest, headers *QueryStaffStatisticDataHeaders, runtime *util.RuntimeOptions) (_result *QueryStaffStatisticDataResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Day)) {
		query["day"] = request.Day
	}

	if !tea.BoolValue(util.IsUnset(request.MaxResults)) {
		query["maxResults"] = request.MaxResults
	}

	if !tea.BoolValue(util.IsUnset(request.NextToken)) {
		query["nextToken"] = request.NextToken
	}

	if !tea.BoolValue(util.IsUnset(request.TeamCode)) {
		query["teamCode"] = request.TeamCode
	}

	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		query["userId"] = request.UserId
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
		Action:      tea.String("QueryStaffStatisticData"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/data/staff"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryStaffStatisticDataResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询员工统计数据
//
// @param request - QueryStaffStatisticDataRequest
//
// @return QueryStaffStatisticDataResponse
func (client *Client) QueryStaffStatisticData(request *QueryStaffStatisticDataRequest) (_result *QueryStaffStatisticDataResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryStaffStatisticDataHeaders{}
	_result = &QueryStaffStatisticDataResponse{}
	_body, _err := client.QueryStaffStatisticDataWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 批量查询用户绑定设备位置的信息
//
// @param tmpReq - QueryUserBindDeviceLocationRequest
//
// @param headers - QueryUserBindDeviceLocationHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryUserBindDeviceLocationResponse
func (client *Client) QueryUserBindDeviceLocationWithOptions(tmpReq *QueryUserBindDeviceLocationRequest, headers *QueryUserBindDeviceLocationHeaders, runtime *util.RuntimeOptions) (_result *QueryUserBindDeviceLocationResponse, _err error) {
	_err = util.ValidateModel(tmpReq)
	if _err != nil {
		return _result, _err
	}
	request := &QueryUserBindDeviceLocationShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !tea.BoolValue(util.IsUnset(tmpReq.UserIdList)) {
		request.UserIdListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserIdList, tea.String("userIdList"), tea.String("json"))
	}

	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.UserIdListShrink)) {
		query["userIdList"] = request.UserIdListShrink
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
		Action:      tea.String("QueryUserBindDeviceLocation"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/user/location"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryUserBindDeviceLocationResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 批量查询用户绑定设备位置的信息
//
// @param request - QueryUserBindDeviceLocationRequest
//
// @return QueryUserBindDeviceLocationResponse
func (client *Client) QueryUserBindDeviceLocation(request *QueryUserBindDeviceLocationRequest) (_result *QueryUserBindDeviceLocationResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryUserBindDeviceLocationHeaders{}
	_result = &QueryUserBindDeviceLocationResponse{}
	_body, _err := client.QueryUserBindDeviceLocationWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 根据员工 userId 查询其当前绑定设备在指定时间范围内的位置（轨迹）信息
//
// @param request - QueryUserDeviceLocationRequest
//
// @param headers - QueryUserDeviceLocationHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryUserDeviceLocationResponse
func (client *Client) QueryUserDeviceLocationWithOptions(request *QueryUserDeviceLocationRequest, headers *QueryUserDeviceLocationHeaders, runtime *util.RuntimeOptions) (_result *QueryUserDeviceLocationResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.EndTime)) {
		query["endTime"] = request.EndTime
	}

	if !tea.BoolValue(util.IsUnset(request.Sn)) {
		query["sn"] = request.Sn
	}

	if !tea.BoolValue(util.IsUnset(request.StartTime)) {
		query["startTime"] = request.StartTime
	}

	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		query["userId"] = request.UserId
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
		Action:      tea.String("QueryUserDeviceLocation"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/device/queryUserDeviceLocation"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryUserDeviceLocationResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 根据员工 userId 查询其当前绑定设备在指定时间范围内的位置（轨迹）信息
//
// @param request - QueryUserDeviceLocationRequest
//
// @return QueryUserDeviceLocationResponse
func (client *Client) QueryUserDeviceLocation(request *QueryUserDeviceLocationRequest) (_result *QueryUserDeviceLocationResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryUserDeviceLocationHeaders{}
	_result = &QueryUserDeviceLocationResponse{}
	_body, _err := client.QueryUserDeviceLocationWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # BV 设备开始录制
//
// @param request - StartKanjianRecordingRequest
//
// @param headers - StartKanjianRecordingHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartKanjianRecordingResponse
func (client *Client) StartKanjianRecordingWithOptions(request *StartKanjianRecordingRequest, headers *StartKanjianRecordingHeaders, runtime *util.RuntimeOptions) (_result *StartKanjianRecordingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.DeviceSn)) {
		body["deviceSn"] = request.DeviceSn
	}

	if !tea.BoolValue(util.IsUnset(request.MainTaskId)) {
		body["mainTaskId"] = request.MainTaskId
	}

	if !tea.BoolValue(util.IsUnset(request.OperatorUserId)) {
		body["operatorUserId"] = request.OperatorUserId
	}

	if !tea.BoolValue(util.IsUnset(request.Title)) {
		body["title"] = request.Title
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
		Action:      tea.String("StartKanjianRecording"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/recordings/start"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &StartKanjianRecordingResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # BV 设备开始录制
//
// @param request - StartKanjianRecordingRequest
//
// @return StartKanjianRecordingResponse
func (client *Client) StartKanjianRecording(request *StartKanjianRecordingRequest) (_result *StartKanjianRecordingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &StartKanjianRecordingHeaders{}
	_result = &StartKanjianRecordingResponse{}
	_body, _err := client.StartKanjianRecordingWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # BV 设备结束录制
//
// @param request - StopKanjianRecordingRequest
//
// @param headers - StopKanjianRecordingHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopKanjianRecordingResponse
func (client *Client) StopKanjianRecordingWithOptions(request *StopKanjianRecordingRequest, headers *StopKanjianRecordingHeaders, runtime *util.RuntimeOptions) (_result *StopKanjianRecordingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.OperatorUserId)) {
		body["operatorUserId"] = request.OperatorUserId
	}

	if !tea.BoolValue(util.IsUnset(request.SessionId)) {
		body["sessionId"] = request.SessionId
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
		Action:      tea.String("StopKanjianRecording"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/recordings/stop"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &StopKanjianRecordingResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # BV 设备结束录制
//
// @param request - StopKanjianRecordingRequest
//
// @return StopKanjianRecordingResponse
func (client *Client) StopKanjianRecording(request *StopKanjianRecordingRequest) (_result *StopKanjianRecordingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &StopKanjianRecordingHeaders{}
	_result = &StopKanjianRecordingResponse{}
	_body, _err := client.StopKanjianRecordingWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 提交agent异步任务
//
// @param request - SubmitAgentTaskRequest
//
// @param headers - SubmitAgentTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitAgentTaskResponse
func (client *Client) SubmitAgentTaskWithOptions(request *SubmitAgentTaskRequest, headers *SubmitAgentTaskHeaders, runtime *util.RuntimeOptions) (_result *SubmitAgentTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.AgentCode)) {
		query["agentCode"] = request.AgentCode
	}

	if !tea.BoolValue(util.IsUnset(request.BizIdentify)) {
		query["bizIdentify"] = request.BizIdentify
	}

	if !tea.BoolValue(util.IsUnset(request.Input)) {
		query["input"] = request.Input
	}

	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		query["userId"] = request.UserId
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
		Action:      tea.String("SubmitAgentTask"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/agenttask/submit"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &SubmitAgentTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 提交agent异步任务
//
// @param request - SubmitAgentTaskRequest
//
// @return SubmitAgentTaskResponse
func (client *Client) SubmitAgentTask(request *SubmitAgentTaskRequest) (_result *SubmitAgentTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &SubmitAgentTaskHeaders{}
	_result = &SubmitAgentTaskResponse{}
	_body, _err := client.SubmitAgentTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// asr离线任务
//
// @param request - SubmitAsrTaskRequest
//
// @param headers - SubmitAsrTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitAsrTaskResponse
func (client *Client) SubmitAsrTaskWithOptions(request *SubmitAsrTaskRequest, headers *SubmitAsrTaskHeaders, runtime *util.RuntimeOptions) (_result *SubmitAsrTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.BizKey)) {
		body["bizKey"] = request.BizKey
	}

	if !tea.BoolValue(util.IsUnset(request.DentryId)) {
		body["dentryId"] = request.DentryId
	}

	if !tea.BoolValue(util.IsUnset(request.Phrases)) {
		body["phrases"] = request.Phrases
	}

	if !tea.BoolValue(util.IsUnset(request.SourceLanguage)) {
		body["sourceLanguage"] = request.SourceLanguage
	}

	if !tea.BoolValue(util.IsUnset(request.SpaceId)) {
		body["spaceId"] = request.SpaceId
	}

	if !tea.BoolValue(util.IsUnset(request.Transcription)) {
		body["transcription"] = request.Transcription
	}

	if !tea.BoolValue(util.IsUnset(request.UnionId)) {
		body["unionId"] = request.UnionId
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
		Action:      tea.String("SubmitAsrTask"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/asr/create"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &SubmitAsrTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// asr离线任务
//
// @param request - SubmitAsrTaskRequest
//
// @return SubmitAsrTaskResponse
func (client *Client) SubmitAsrTask(request *SubmitAsrTaskRequest) (_result *SubmitAsrTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &SubmitAsrTaskHeaders{}
	_result = &SubmitAsrTaskResponse{}
	_body, _err := client.SubmitAsrTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 提交切客数据
//
// @param tmpReq - SubmitCustomerSplitDataRequest
//
// @param headers - SubmitCustomerSplitDataHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitCustomerSplitDataResponse
func (client *Client) SubmitCustomerSplitDataWithOptions(tmpReq *SubmitCustomerSplitDataRequest, headers *SubmitCustomerSplitDataHeaders, runtime *util.RuntimeOptions) (_result *SubmitCustomerSplitDataResponse, _err error) {
	_err = util.ValidateModel(tmpReq)
	if _err != nil {
		return _result, _err
	}
	request := &SubmitCustomerSplitDataShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !tea.BoolValue(util.IsUnset(tmpReq.SplitParams)) {
		request.SplitParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SplitParams, tea.String("splitParams"), tea.String("json"))
	}

	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.SplitParamsShrink)) {
		query["splitParams"] = request.SplitParamsShrink
	}

	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		query["userId"] = request.UserId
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
		Action:      tea.String("SubmitCustomerSplitData"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/customersplit/submit"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &SubmitCustomerSplitDataResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 提交切客数据
//
// @param request - SubmitCustomerSplitDataRequest
//
// @return SubmitCustomerSplitDataResponse
func (client *Client) SubmitCustomerSplitData(request *SubmitCustomerSplitDataRequest) (_result *SubmitCustomerSplitDataResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &SubmitCustomerSplitDataHeaders{}
	_result = &SubmitCustomerSplitDataResponse{}
	_body, _err := client.SubmitCustomerSplitDataWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 提交视频创建看鉴记录并触发AI分析
//
// @param request - SubmitKanjianRecordRequest
//
// @param headers - SubmitKanjianRecordHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitKanjianRecordResponse
func (client *Client) SubmitKanjianRecordWithOptions(request *SubmitKanjianRecordRequest, headers *SubmitKanjianRecordHeaders, runtime *util.RuntimeOptions) (_result *SubmitKanjianRecordResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.BizId)) {
		body["bizId"] = request.BizId
	}

	if !tea.BoolValue(util.IsUnset(request.MainTaskId)) {
		body["mainTaskId"] = request.MainTaskId
	}

	if !tea.BoolValue(util.IsUnset(request.OperatorUserId)) {
		body["operatorUserId"] = request.OperatorUserId
	}

	if !tea.BoolValue(util.IsUnset(request.StartTime)) {
		body["startTime"] = request.StartTime
	}

	if !tea.BoolValue(util.IsUnset(request.Title)) {
		body["title"] = request.Title
	}

	if !tea.BoolValue(util.IsUnset(request.VideoUrl)) {
		body["videoUrl"] = request.VideoUrl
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
		Action:      tea.String("SubmitKanjianRecord"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/records/submit"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &SubmitKanjianRecordResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 提交视频创建看鉴记录并触发AI分析
//
// @param request - SubmitKanjianRecordRequest
//
// @return SubmitKanjianRecordResponse
func (client *Client) SubmitKanjianRecord(request *SubmitKanjianRecordRequest) (_result *SubmitKanjianRecordResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &SubmitKanjianRecordHeaders{}
	_result = &SubmitKanjianRecordResponse{}
	_body, _err := client.SubmitKanjianRecordWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 更新设备绑定关系
//
// @param request - UpdateDeviceBindingRequest
//
// @param headers - UpdateDeviceBindingHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDeviceBindingResponse
func (client *Client) UpdateDeviceBindingWithOptions(request *UpdateDeviceBindingRequest, headers *UpdateDeviceBindingHeaders, runtime *util.RuntimeOptions) (_result *UpdateDeviceBindingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Action)) {
		body["action"] = request.Action
	}

	if !tea.BoolValue(util.IsUnset(request.Sn)) {
		body["sn"] = request.Sn
	}

	if !tea.BoolValue(util.IsUnset(request.TeamCode)) {
		body["teamCode"] = request.TeamCode
	}

	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		body["userId"] = request.UserId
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
		Action:      tea.String("UpdateDeviceBinding"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/devices/binding/update"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &UpdateDeviceBindingResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 更新设备绑定关系
//
// @param request - UpdateDeviceBindingRequest
//
// @return UpdateDeviceBindingResponse
func (client *Client) UpdateDeviceBinding(request *UpdateDeviceBindingRequest) (_result *UpdateDeviceBindingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &UpdateDeviceBindingHeaders{}
	_result = &UpdateDeviceBindingResponse{}
	_body, _err := client.UpdateDeviceBindingWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 更新看鉴主任务
//
// @param request - UpdateKanjianTaskRequest
//
// @param headers - UpdateKanjianTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateKanjianTaskResponse
func (client *Client) UpdateKanjianTaskWithOptions(request *UpdateKanjianTaskRequest, headers *UpdateKanjianTaskHeaders, runtime *util.RuntimeOptions) (_result *UpdateKanjianTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.AdminUserIds)) {
		body["adminUserIds"] = request.AdminUserIds
	}

	if !tea.BoolValue(util.IsUnset(request.Description)) {
		body["description"] = request.Description
	}

	if !tea.BoolValue(util.IsUnset(request.ExecutorUserIds)) {
		body["executorUserIds"] = request.ExecutorUserIds
	}

	if !tea.BoolValue(util.IsUnset(request.Name)) {
		body["name"] = request.Name
	}

	if !tea.BoolValue(util.IsUnset(request.OperatorUserId)) {
		body["operatorUserId"] = request.OperatorUserId
	}

	if !tea.BoolValue(util.IsUnset(request.ReportContent)) {
		body["reportContent"] = request.ReportContent
	}

	if !tea.BoolValue(util.IsUnset(request.ReportFields)) {
		body["reportFields"] = request.ReportFields
	}

	if !tea.BoolValue(util.IsUnset(request.SubTasks)) {
		body["subTasks"] = request.SubTasks
	}

	if !tea.BoolValue(util.IsUnset(request.TaskId)) {
		body["taskId"] = request.TaskId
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
		Action:      tea.String("UpdateKanjianTask"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/bv/kanjian/tasks"),
		Method:      tea.String("PATCH"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &UpdateKanjianTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 更新看鉴主任务
//
// @param request - UpdateKanjianTaskRequest
//
// @return UpdateKanjianTaskResponse
func (client *Client) UpdateKanjianTask(request *UpdateKanjianTaskRequest) (_result *UpdateKanjianTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &UpdateKanjianTaskHeaders{}
	_result = &UpdateKanjianTaskResponse{}
	_body, _err := client.UpdateKanjianTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 更新录制计划
//
// @param request - UpdateRecordingScheduleRequest
//
// @param headers - UpdateRecordingScheduleHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateRecordingScheduleResponse
func (client *Client) UpdateRecordingScheduleWithOptions(request *UpdateRecordingScheduleRequest, headers *UpdateRecordingScheduleHeaders, runtime *util.RuntimeOptions) (_result *UpdateRecordingScheduleResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.EndTime)) {
		body["endTime"] = request.EndTime
	}

	if !tea.BoolValue(util.IsUnset(request.StartTime)) {
		body["startTime"] = request.StartTime
	}

	if !tea.BoolValue(util.IsUnset(request.TaskId)) {
		body["taskId"] = request.TaskId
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
		Action:      tea.String("UpdateRecordingSchedule"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/devices/recording/schedules"),
		Method:      tea.String("PUT"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &UpdateRecordingScheduleResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 更新录制计划
//
// @param request - UpdateRecordingScheduleRequest
//
// @return UpdateRecordingScheduleResponse
func (client *Client) UpdateRecordingSchedule(request *UpdateRecordingScheduleRequest) (_result *UpdateRecordingScheduleResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &UpdateRecordingScheduleHeaders{}
	_result = &UpdateRecordingScheduleResponse{}
	_body, _err := client.UpdateRecordingScheduleWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 修改服务记录
//
// @param request - UpdateServiceRecordRequest
//
// @param headers - UpdateServiceRecordHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateServiceRecordResponse
func (client *Client) UpdateServiceRecordWithOptions(request *UpdateServiceRecordRequest, headers *UpdateServiceRecordHeaders, runtime *util.RuntimeOptions) (_result *UpdateServiceRecordResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.RecordId)) {
		body["recordId"] = request.RecordId
	}

	if !tea.BoolValue(util.IsUnset(request.SceneCode)) {
		body["sceneCode"] = request.SceneCode
	}

	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		body["userId"] = request.UserId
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
		Action:      tea.String("UpdateServiceRecord"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/service-records/update"),
		Method:      tea.String("PUT"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &UpdateServiceRecordResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 修改服务记录
//
// @param request - UpdateServiceRecordRequest
//
// @return UpdateServiceRecordResponse
func (client *Client) UpdateServiceRecord(request *UpdateServiceRecordRequest) (_result *UpdateServiceRecordResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &UpdateServiceRecordHeaders{}
	_result = &UpdateServiceRecordResponse{}
	_body, _err := client.UpdateServiceRecordWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 批量更新服务记录约束规则
//
// @param tmpReq - UpdateServiceRecordRestrictRequest
//
// @param headers - UpdateServiceRecordRestrictHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateServiceRecordRestrictResponse
func (client *Client) UpdateServiceRecordRestrictWithOptions(tmpReq *UpdateServiceRecordRestrictRequest, headers *UpdateServiceRecordRestrictHeaders, runtime *util.RuntimeOptions) (_result *UpdateServiceRecordRestrictResponse, _err error) {
	_err = util.ValidateModel(tmpReq)
	if _err != nil {
		return _result, _err
	}
	request := &UpdateServiceRecordRestrictShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !tea.BoolValue(util.IsUnset(tmpReq.RecordIds)) {
		request.RecordIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RecordIds, tea.String("recordIds"), tea.String("json"))
	}

	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Action)) {
		query["action"] = request.Action
	}

	if !tea.BoolValue(util.IsUnset(request.RecordIdsShrink)) {
		query["recordIds"] = request.RecordIdsShrink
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
		Action:      tea.String("UpdateServiceRecordRestrict"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/service/batch-update-restrict"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &UpdateServiceRecordRestrictResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 批量更新服务记录约束规则
//
// @param request - UpdateServiceRecordRestrictRequest
//
// @return UpdateServiceRecordRestrictResponse
func (client *Client) UpdateServiceRecordRestrict(request *UpdateServiceRecordRestrictRequest) (_result *UpdateServiceRecordRestrictResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &UpdateServiceRecordRestrictHeaders{}
	_result = &UpdateServiceRecordRestrictResponse{}
	_body, _err := client.UpdateServiceRecordRestrictWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 修改团队
//
// @param request - UpdateTeamRequest
//
// @param headers - UpdateTeamHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateTeamResponse
func (client *Client) UpdateTeamWithOptions(request *UpdateTeamRequest, headers *UpdateTeamHeaders, runtime *util.RuntimeOptions) (_result *UpdateTeamResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.DialectCode)) {
		body["dialectCode"] = request.DialectCode
	}

	if !tea.BoolValue(util.IsUnset(request.Name)) {
		body["name"] = request.Name
	}

	if !tea.BoolValue(util.IsUnset(request.ParentTeamCode)) {
		body["parentTeamCode"] = request.ParentTeamCode
	}

	if !tea.BoolValue(util.IsUnset(request.SceneCodes)) {
		body["sceneCodes"] = request.SceneCodes
	}

	if !tea.BoolValue(util.IsUnset(request.TeamCode)) {
		body["teamCode"] = request.TeamCode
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
		Action:      tea.String("UpdateTeam"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/teams"),
		Method:      tea.String("PUT"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &UpdateTeamResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 修改团队
//
// @param request - UpdateTeamRequest
//
// @return UpdateTeamResponse
func (client *Client) UpdateTeam(request *UpdateTeamRequest) (_result *UpdateTeamResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &UpdateTeamHeaders{}
	_result = &UpdateTeamResponse{}
	_body, _err := client.UpdateTeamWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// asr离线任务
//
// @param request - VideoCustomerSplitRequest
//
// @param headers - VideoCustomerSplitHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return VideoCustomerSplitResponse
func (client *Client) VideoCustomerSplitWithOptions(request *VideoCustomerSplitRequest, headers *VideoCustomerSplitHeaders, runtime *util.RuntimeOptions) (_result *VideoCustomerSplitResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Customer)) {
		body["customer"] = request.Customer
	}

	if !tea.BoolValue(util.IsUnset(request.SegmentId)) {
		body["segmentId"] = request.SegmentId
	}

	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		body["userId"] = request.UserId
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
		Action:      tea.String("VideoCustomerSplit"),
		Version:     tea.String("dvi_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/dvi/service/audiosplit"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &VideoCustomerSplitResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// asr离线任务
//
// @param request - VideoCustomerSplitRequest
//
// @return VideoCustomerSplitResponse
func (client *Client) VideoCustomerSplit(request *VideoCustomerSplitRequest) (_result *VideoCustomerSplitResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &VideoCustomerSplitHeaders{}
	_result = &VideoCustomerSplitResponse{}
	_body, _err := client.VideoCustomerSplitWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
