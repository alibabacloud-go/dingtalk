// This file is auto-generated, don't edit it. Thanks.
package contract_1_0

import (
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	gatewayclient "github.com/alibabacloud-go/gateway-dingtalk/client"
	openapiutil "github.com/alibabacloud-go/openapi-util/service"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
)

type AnalyzeSubjectTransactionRiskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s AnalyzeSubjectTransactionRiskHeaders) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskHeaders) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskHeaders) SetCommonHeaders(v map[string]*string) *AnalyzeSubjectTransactionRiskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskHeaders) SetXAcsDingtalkAccessToken(v string) *AnalyzeSubjectTransactionRiskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type AnalyzeSubjectTransactionRiskRequest struct {
	// This parameter is required.
	ContractId *int64 `json:"contractId,omitempty" xml:"contractId,omitempty"`
	// This parameter is required.
	CorpId           *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	HistoryEndTime   *int64  `json:"historyEndTime,omitempty" xml:"historyEndTime,omitempty"`
	HistoryStartTime *int64  `json:"historyStartTime,omitempty" xml:"historyStartTime,omitempty"`
	// This parameter is required.
	StaffId *string `json:"staffId,omitempty" xml:"staffId,omitempty"`
	// This parameter is required.
	SubjectUniqueCode *string `json:"subjectUniqueCode,omitempty" xml:"subjectUniqueCode,omitempty"`
}

func (s AnalyzeSubjectTransactionRiskRequest) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskRequest) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskRequest) SetContractId(v int64) *AnalyzeSubjectTransactionRiskRequest {
	s.ContractId = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskRequest) SetCorpId(v string) *AnalyzeSubjectTransactionRiskRequest {
	s.CorpId = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskRequest) SetHistoryEndTime(v int64) *AnalyzeSubjectTransactionRiskRequest {
	s.HistoryEndTime = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskRequest) SetHistoryStartTime(v int64) *AnalyzeSubjectTransactionRiskRequest {
	s.HistoryStartTime = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskRequest) SetStaffId(v string) *AnalyzeSubjectTransactionRiskRequest {
	s.StaffId = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskRequest) SetSubjectUniqueCode(v string) *AnalyzeSubjectTransactionRiskRequest {
	s.SubjectUniqueCode = &v
	return s
}

type AnalyzeSubjectTransactionRiskResponseBody struct {
	Result  *AnalyzeSubjectTransactionRiskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                            `json:"success,omitempty" xml:"success,omitempty"`
}

func (s AnalyzeSubjectTransactionRiskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskResponseBody) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskResponseBody) SetResult(v *AnalyzeSubjectTransactionRiskResponseBodyResult) *AnalyzeSubjectTransactionRiskResponseBody {
	s.Result = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBody) SetSuccess(v bool) *AnalyzeSubjectTransactionRiskResponseBody {
	s.Success = &v
	return s
}

type AnalyzeSubjectTransactionRiskResponseBodyResult struct {
	AiAnalysis         *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis         `json:"aiAnalysis,omitempty" xml:"aiAnalysis,omitempty" type:"Struct"`
	CurrentContract    *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract    `json:"currentContract,omitempty" xml:"currentContract,omitempty" type:"Struct"`
	DataStatus         *string                                                            `json:"dataStatus,omitempty" xml:"dataStatus,omitempty"`
	HistoryCooperation *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation `json:"historyCooperation,omitempty" xml:"historyCooperation,omitempty" type:"Struct"`
	SubjectInfo        *AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo        `json:"subjectInfo,omitempty" xml:"subjectInfo,omitempty" type:"Struct"`
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResult) SetAiAnalysis(v *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis) *AnalyzeSubjectTransactionRiskResponseBodyResult {
	s.AiAnalysis = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResult) SetCurrentContract(v *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) *AnalyzeSubjectTransactionRiskResponseBodyResult {
	s.CurrentContract = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResult) SetDataStatus(v string) *AnalyzeSubjectTransactionRiskResponseBodyResult {
	s.DataStatus = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResult) SetHistoryCooperation(v *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) *AnalyzeSubjectTransactionRiskResponseBodyResult {
	s.HistoryCooperation = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResult) SetSubjectInfo(v *AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo) *AnalyzeSubjectTransactionRiskResponseBodyResult {
	s.SubjectInfo = v
	return s
}

type AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis struct {
	KeyRisks    []*AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks `json:"keyRisks,omitempty" xml:"keyRisks,omitempty" type:"Repeated"`
	Limitations []*string                                                            `json:"limitations,omitempty" xml:"limitations,omitempty" type:"Repeated"`
	Status      *string                                                              `json:"status,omitempty" xml:"status,omitempty"`
	Summary     *string                                                              `json:"summary,omitempty" xml:"summary,omitempty"`
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis) SetKeyRisks(v []*AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks) *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis {
	s.KeyRisks = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis) SetLimitations(v []*string) *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis {
	s.Limitations = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis) SetStatus(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis {
	s.Status = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis) SetSummary(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysis {
	s.Summary = &v
	return s
}

type AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks struct {
	Evidence   *string `json:"evidence,omitempty" xml:"evidence,omitempty"`
	Impact     *string `json:"impact,omitempty" xml:"impact,omitempty"`
	RiskName   *string `json:"riskName,omitempty" xml:"riskName,omitempty"`
	Suggestion *string `json:"suggestion,omitempty" xml:"suggestion,omitempty"`
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks) SetEvidence(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks {
	s.Evidence = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks) SetImpact(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks {
	s.Impact = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks) SetRiskName(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks {
	s.RiskName = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks) SetSuggestion(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultAiAnalysisKeyRisks {
	s.Suggestion = &v
	return s
}

type AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract struct {
	AcceptanceTerms      *string   `json:"acceptanceTerms,omitempty" xml:"acceptanceTerms,omitempty"`
	BreachLiability      *string   `json:"breachLiability,omitempty" xml:"breachLiability,omitempty"`
	ContractAmount       *string   `json:"contractAmount,omitempty" xml:"contractAmount,omitempty"`
	ContractId           *int64    `json:"contractId,omitempty" xml:"contractId,omitempty"`
	ContractName         *string   `json:"contractName,omitempty" xml:"contractName,omitempty"`
	ContractSubject      *string   `json:"contractSubject,omitempty" xml:"contractSubject,omitempty"`
	ContractType         *string   `json:"contractType,omitempty" xml:"contractType,omitempty"`
	ContractVersion      *int64    `json:"contractVersion,omitempty" xml:"contractVersion,omitempty"`
	Currency             *string   `json:"currency,omitempty" xml:"currency,omitempty"`
	DataStatus           *string   `json:"dataStatus,omitempty" xml:"dataStatus,omitempty"`
	DeliveryTerms        *string   `json:"deliveryTerms,omitempty" xml:"deliveryTerms,omitempty"`
	DisputeResolution    *string   `json:"disputeResolution,omitempty" xml:"disputeResolution,omitempty"`
	GuaranteeTerms       *string   `json:"guaranteeTerms,omitempty" xml:"guaranteeTerms,omitempty"`
	MissingFields        []*string `json:"missingFields,omitempty" xml:"missingFields,omitempty" type:"Repeated"`
	PaymentTerms         *string   `json:"paymentTerms,omitempty" xml:"paymentTerms,omitempty"`
	PerformancePeriod    *string   `json:"performancePeriod,omitempty" xml:"performancePeriod,omitempty"`
	TerminationTerms     *string   `json:"terminationTerms,omitempty" xml:"terminationTerms,omitempty"`
	TransactionDirection *string   `json:"transactionDirection,omitempty" xml:"transactionDirection,omitempty"`
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetAcceptanceTerms(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.AcceptanceTerms = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetBreachLiability(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.BreachLiability = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetContractAmount(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.ContractAmount = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetContractId(v int64) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.ContractId = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetContractName(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.ContractName = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetContractSubject(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.ContractSubject = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetContractType(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.ContractType = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetContractVersion(v int64) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.ContractVersion = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetCurrency(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.Currency = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetDataStatus(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.DataStatus = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetDeliveryTerms(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.DeliveryTerms = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetDisputeResolution(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.DisputeResolution = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetGuaranteeTerms(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.GuaranteeTerms = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetMissingFields(v []*string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.MissingFields = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetPaymentTerms(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.PaymentTerms = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetPerformancePeriod(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.PerformancePeriod = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetTerminationTerms(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.TerminationTerms = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract) SetTransactionDirection(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultCurrentContract {
	s.TransactionDirection = &v
	return s
}

type AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation struct {
	ExpenseAmounts            *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationExpenseAmounts     `json:"expenseAmounts,omitempty" xml:"expenseAmounts,omitempty" type:"Struct"`
	HistoryDataStatus         *string                                                                              `json:"historyDataStatus,omitempty" xml:"historyDataStatus,omitempty"`
	HistoryEndTime            *int64                                                                               `json:"historyEndTime,omitempty" xml:"historyEndTime,omitempty"`
	HistoryStartTime          *int64                                                                               `json:"historyStartTime,omitempty" xml:"historyStartTime,omitempty"`
	IncomeAmounts             *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationIncomeAmounts      `json:"incomeAmounts,omitempty" xml:"incomeAmounts,omitempty" type:"Struct"`
	PerformanceAnomalies      []*string                                                                            `json:"performanceAnomalies,omitempty" xml:"performanceAnomalies,omitempty" type:"Repeated"`
	PerformanceDataStatus     *string                                                                              `json:"performanceDataStatus,omitempty" xml:"performanceDataStatus,omitempty"`
	PeriodContractCount       *int64                                                                               `json:"periodContractCount,omitempty" xml:"periodContractCount,omitempty"`
	RelatedContracts          []*AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts `json:"relatedContracts,omitempty" xml:"relatedContracts,omitempty" type:"Repeated"`
	TotalRelatedContractCount *int64                                                                               `json:"totalRelatedContractCount,omitempty" xml:"totalRelatedContractCount,omitempty"`
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) SetExpenseAmounts(v *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationExpenseAmounts) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation {
	s.ExpenseAmounts = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) SetHistoryDataStatus(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation {
	s.HistoryDataStatus = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) SetHistoryEndTime(v int64) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation {
	s.HistoryEndTime = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) SetHistoryStartTime(v int64) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation {
	s.HistoryStartTime = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) SetIncomeAmounts(v *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationIncomeAmounts) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation {
	s.IncomeAmounts = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) SetPerformanceAnomalies(v []*string) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation {
	s.PerformanceAnomalies = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) SetPerformanceDataStatus(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation {
	s.PerformanceDataStatus = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) SetPeriodContractCount(v int64) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation {
	s.PeriodContractCount = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) SetRelatedContracts(v []*AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation {
	s.RelatedContracts = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation) SetTotalRelatedContractCount(v int64) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperation {
	s.TotalRelatedContractCount = &v
	return s
}

type AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationExpenseAmounts struct {
	CNY *string `json:"cNY,omitempty" xml:"cNY,omitempty"`
	USD *string `json:"uSD,omitempty" xml:"uSD,omitempty"`
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationExpenseAmounts) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationExpenseAmounts) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationExpenseAmounts) SetCNY(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationExpenseAmounts {
	s.CNY = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationExpenseAmounts) SetUSD(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationExpenseAmounts {
	s.USD = &v
	return s
}

type AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationIncomeAmounts struct {
	CNY *string `json:"cNY,omitempty" xml:"cNY,omitempty"`
	USD *string `json:"uSD,omitempty" xml:"uSD,omitempty"`
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationIncomeAmounts) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationIncomeAmounts) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationIncomeAmounts) SetCNY(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationIncomeAmounts {
	s.CNY = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationIncomeAmounts) SetUSD(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationIncomeAmounts {
	s.USD = &v
	return s
}

type AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts struct {
	ContractAmount       *string `json:"contractAmount,omitempty" xml:"contractAmount,omitempty"`
	ContractId           *int64  `json:"contractId,omitempty" xml:"contractId,omitempty"`
	ContractName         *string `json:"contractName,omitempty" xml:"contractName,omitempty"`
	ContractType         *string `json:"contractType,omitempty" xml:"contractType,omitempty"`
	Currency             *string `json:"currency,omitempty" xml:"currency,omitempty"`
	EndDate              *int64  `json:"endDate,omitempty" xml:"endDate,omitempty"`
	StartDate            *int64  `json:"startDate,omitempty" xml:"startDate,omitempty"`
	TransactionDirection *string `json:"transactionDirection,omitempty" xml:"transactionDirection,omitempty"`
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts) SetContractAmount(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts {
	s.ContractAmount = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts) SetContractId(v int64) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts {
	s.ContractId = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts) SetContractName(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts {
	s.ContractName = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts) SetContractType(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts {
	s.ContractType = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts) SetCurrency(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts {
	s.Currency = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts) SetEndDate(v int64) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts {
	s.EndDate = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts) SetStartDate(v int64) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts {
	s.StartDate = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts) SetTransactionDirection(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultHistoryCooperationRelatedContracts {
	s.TransactionDirection = &v
	return s
}

type AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo struct {
	CreditCode         *string   `json:"creditCode,omitempty" xml:"creditCode,omitempty"`
	RelatedOwnSubjects []*string `json:"relatedOwnSubjects,omitempty" xml:"relatedOwnSubjects,omitempty" type:"Repeated"`
	SubjectName        *string   `json:"subjectName,omitempty" xml:"subjectName,omitempty"`
	SubjectTags        []*string `json:"subjectTags,omitempty" xml:"subjectTags,omitempty" type:"Repeated"`
	UniqueCode         *string   `json:"uniqueCode,omitempty" xml:"uniqueCode,omitempty"`
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo) SetCreditCode(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo {
	s.CreditCode = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo) SetRelatedOwnSubjects(v []*string) *AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo {
	s.RelatedOwnSubjects = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo) SetSubjectName(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo {
	s.SubjectName = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo) SetSubjectTags(v []*string) *AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo {
	s.SubjectTags = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo) SetUniqueCode(v string) *AnalyzeSubjectTransactionRiskResponseBodyResultSubjectInfo {
	s.UniqueCode = &v
	return s
}

type AnalyzeSubjectTransactionRiskResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AnalyzeSubjectTransactionRiskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AnalyzeSubjectTransactionRiskResponse) String() string {
	return tea.Prettify(s)
}

func (s AnalyzeSubjectTransactionRiskResponse) GoString() string {
	return s.String()
}

func (s *AnalyzeSubjectTransactionRiskResponse) SetHeaders(v map[string]*string) *AnalyzeSubjectTransactionRiskResponse {
	s.Headers = v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponse) SetStatusCode(v int32) *AnalyzeSubjectTransactionRiskResponse {
	s.StatusCode = &v
	return s
}

func (s *AnalyzeSubjectTransactionRiskResponse) SetBody(v *AnalyzeSubjectTransactionRiskResponseBody) *AnalyzeSubjectTransactionRiskResponse {
	s.Body = v
	return s
}

type AsyncCreateContractAnalysisHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s AsyncCreateContractAnalysisHeaders) String() string {
	return tea.Prettify(s)
}

func (s AsyncCreateContractAnalysisHeaders) GoString() string {
	return s.String()
}

func (s *AsyncCreateContractAnalysisHeaders) SetCommonHeaders(v map[string]*string) *AsyncCreateContractAnalysisHeaders {
	s.CommonHeaders = v
	return s
}

func (s *AsyncCreateContractAnalysisHeaders) SetXAcsDingtalkAccessToken(v string) *AsyncCreateContractAnalysisHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type AsyncCreateContractAnalysisRequest struct {
	FileInfo         *AsyncCreateContractAnalysisRequestFileInfo `json:"fileInfo,omitempty" xml:"fileInfo,omitempty" type:"Struct"`
	OriginatorUserId *string                                     `json:"originatorUserId,omitempty" xml:"originatorUserId,omitempty"`
}

func (s AsyncCreateContractAnalysisRequest) String() string {
	return tea.Prettify(s)
}

func (s AsyncCreateContractAnalysisRequest) GoString() string {
	return s.String()
}

func (s *AsyncCreateContractAnalysisRequest) SetFileInfo(v *AsyncCreateContractAnalysisRequestFileInfo) *AsyncCreateContractAnalysisRequest {
	s.FileInfo = v
	return s
}

func (s *AsyncCreateContractAnalysisRequest) SetOriginatorUserId(v string) *AsyncCreateContractAnalysisRequest {
	s.OriginatorUserId = &v
	return s
}

type AsyncCreateContractAnalysisRequestFileInfo struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
	Url      *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s AsyncCreateContractAnalysisRequestFileInfo) String() string {
	return tea.Prettify(s)
}

func (s AsyncCreateContractAnalysisRequestFileInfo) GoString() string {
	return s.String()
}

func (s *AsyncCreateContractAnalysisRequestFileInfo) SetFileId(v string) *AsyncCreateContractAnalysisRequestFileInfo {
	s.FileId = &v
	return s
}

func (s *AsyncCreateContractAnalysisRequestFileInfo) SetFileName(v string) *AsyncCreateContractAnalysisRequestFileInfo {
	s.FileName = &v
	return s
}

func (s *AsyncCreateContractAnalysisRequestFileInfo) SetFileType(v string) *AsyncCreateContractAnalysisRequestFileInfo {
	s.FileType = &v
	return s
}

func (s *AsyncCreateContractAnalysisRequestFileInfo) SetSpaceId(v string) *AsyncCreateContractAnalysisRequestFileInfo {
	s.SpaceId = &v
	return s
}

func (s *AsyncCreateContractAnalysisRequestFileInfo) SetUrl(v string) *AsyncCreateContractAnalysisRequestFileInfo {
	s.Url = &v
	return s
}

type AsyncCreateContractAnalysisResponseBody struct {
	Result  *bool `json:"result,omitempty" xml:"result,omitempty"`
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s AsyncCreateContractAnalysisResponseBody) String() string {
	return tea.Prettify(s)
}

func (s AsyncCreateContractAnalysisResponseBody) GoString() string {
	return s.String()
}

func (s *AsyncCreateContractAnalysisResponseBody) SetResult(v bool) *AsyncCreateContractAnalysisResponseBody {
	s.Result = &v
	return s
}

func (s *AsyncCreateContractAnalysisResponseBody) SetSuccess(v bool) *AsyncCreateContractAnalysisResponseBody {
	s.Success = &v
	return s
}

type AsyncCreateContractAnalysisResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AsyncCreateContractAnalysisResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AsyncCreateContractAnalysisResponse) String() string {
	return tea.Prettify(s)
}

func (s AsyncCreateContractAnalysisResponse) GoString() string {
	return s.String()
}

func (s *AsyncCreateContractAnalysisResponse) SetHeaders(v map[string]*string) *AsyncCreateContractAnalysisResponse {
	s.Headers = v
	return s
}

func (s *AsyncCreateContractAnalysisResponse) SetStatusCode(v int32) *AsyncCreateContractAnalysisResponse {
	s.StatusCode = &v
	return s
}

func (s *AsyncCreateContractAnalysisResponse) SetBody(v *AsyncCreateContractAnalysisResponseBody) *AsyncCreateContractAnalysisResponse {
	s.Body = v
	return s
}

type CancelContractReviewHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CancelContractReviewHeaders) String() string {
	return tea.Prettify(s)
}

func (s CancelContractReviewHeaders) GoString() string {
	return s.String()
}

func (s *CancelContractReviewHeaders) SetCommonHeaders(v map[string]*string) *CancelContractReviewHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CancelContractReviewHeaders) SetXAcsDingtalkAccessToken(v string) *CancelContractReviewHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CancelContractReviewRequest struct {
	ReviewType *string `json:"reviewType,omitempty" xml:"reviewType,omitempty"`
	TaskId     *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s CancelContractReviewRequest) String() string {
	return tea.Prettify(s)
}

func (s CancelContractReviewRequest) GoString() string {
	return s.String()
}

func (s *CancelContractReviewRequest) SetReviewType(v string) *CancelContractReviewRequest {
	s.ReviewType = &v
	return s
}

func (s *CancelContractReviewRequest) SetTaskId(v string) *CancelContractReviewRequest {
	s.TaskId = &v
	return s
}

type CancelContractReviewResponseBody struct {
	Result  *bool `json:"result,omitempty" xml:"result,omitempty"`
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CancelContractReviewResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CancelContractReviewResponseBody) GoString() string {
	return s.String()
}

func (s *CancelContractReviewResponseBody) SetResult(v bool) *CancelContractReviewResponseBody {
	s.Result = &v
	return s
}

func (s *CancelContractReviewResponseBody) SetSuccess(v bool) *CancelContractReviewResponseBody {
	s.Success = &v
	return s
}

type CancelContractReviewResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CancelContractReviewResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CancelContractReviewResponse) String() string {
	return tea.Prettify(s)
}

func (s CancelContractReviewResponse) GoString() string {
	return s.String()
}

func (s *CancelContractReviewResponse) SetHeaders(v map[string]*string) *CancelContractReviewResponse {
	s.Headers = v
	return s
}

func (s *CancelContractReviewResponse) SetStatusCode(v int32) *CancelContractReviewResponse {
	s.StatusCode = &v
	return s
}

func (s *CancelContractReviewResponse) SetBody(v *CancelContractReviewResponseBody) *CancelContractReviewResponse {
	s.Body = v
	return s
}

type CancelReviewOrderHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CancelReviewOrderHeaders) String() string {
	return tea.Prettify(s)
}

func (s CancelReviewOrderHeaders) GoString() string {
	return s.String()
}

func (s *CancelReviewOrderHeaders) SetCommonHeaders(v map[string]*string) *CancelReviewOrderHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CancelReviewOrderHeaders) SetXAcsDingtalkAccessToken(v string) *CancelReviewOrderHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CancelReviewOrderRequest struct {
	EndFiles  []*CancelReviewOrderRequestEndFiles `json:"endFiles,omitempty" xml:"endFiles,omitempty" type:"Repeated"`
	Extension *string                             `json:"extension,omitempty" xml:"extension,omitempty"`
	OrderId   *string                             `json:"orderId,omitempty" xml:"orderId,omitempty"`
}

func (s CancelReviewOrderRequest) String() string {
	return tea.Prettify(s)
}

func (s CancelReviewOrderRequest) GoString() string {
	return s.String()
}

func (s *CancelReviewOrderRequest) SetEndFiles(v []*CancelReviewOrderRequestEndFiles) *CancelReviewOrderRequest {
	s.EndFiles = v
	return s
}

func (s *CancelReviewOrderRequest) SetExtension(v string) *CancelReviewOrderRequest {
	s.Extension = &v
	return s
}

func (s *CancelReviewOrderRequest) SetOrderId(v string) *CancelReviewOrderRequest {
	s.OrderId = &v
	return s
}

type CancelReviewOrderRequestEndFiles struct {
	FileName    *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize    *string `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType    *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	FileVersion *int32  `json:"fileVersion,omitempty" xml:"fileVersion,omitempty"`
	Url         *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s CancelReviewOrderRequestEndFiles) String() string {
	return tea.Prettify(s)
}

func (s CancelReviewOrderRequestEndFiles) GoString() string {
	return s.String()
}

func (s *CancelReviewOrderRequestEndFiles) SetFileName(v string) *CancelReviewOrderRequestEndFiles {
	s.FileName = &v
	return s
}

func (s *CancelReviewOrderRequestEndFiles) SetFileSize(v string) *CancelReviewOrderRequestEndFiles {
	s.FileSize = &v
	return s
}

func (s *CancelReviewOrderRequestEndFiles) SetFileType(v string) *CancelReviewOrderRequestEndFiles {
	s.FileType = &v
	return s
}

func (s *CancelReviewOrderRequestEndFiles) SetFileVersion(v int32) *CancelReviewOrderRequestEndFiles {
	s.FileVersion = &v
	return s
}

func (s *CancelReviewOrderRequestEndFiles) SetUrl(v string) *CancelReviewOrderRequestEndFiles {
	s.Url = &v
	return s
}

type CancelReviewOrderResponseBody struct {
	Result  *string `json:"result,omitempty" xml:"result,omitempty"`
	Success *bool   `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CancelReviewOrderResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CancelReviewOrderResponseBody) GoString() string {
	return s.String()
}

func (s *CancelReviewOrderResponseBody) SetResult(v string) *CancelReviewOrderResponseBody {
	s.Result = &v
	return s
}

func (s *CancelReviewOrderResponseBody) SetSuccess(v bool) *CancelReviewOrderResponseBody {
	s.Success = &v
	return s
}

type CancelReviewOrderResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CancelReviewOrderResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CancelReviewOrderResponse) String() string {
	return tea.Prettify(s)
}

func (s CancelReviewOrderResponse) GoString() string {
	return s.String()
}

func (s *CancelReviewOrderResponse) SetHeaders(v map[string]*string) *CancelReviewOrderResponse {
	s.Headers = v
	return s
}

func (s *CancelReviewOrderResponse) SetStatusCode(v int32) *CancelReviewOrderResponse {
	s.StatusCode = &v
	return s
}

func (s *CancelReviewOrderResponse) SetBody(v *CancelReviewOrderResponseBody) *CancelReviewOrderResponse {
	s.Body = v
	return s
}

type CheckEsignFileHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CheckEsignFileHeaders) String() string {
	return tea.Prettify(s)
}

func (s CheckEsignFileHeaders) GoString() string {
	return s.String()
}

func (s *CheckEsignFileHeaders) SetCommonHeaders(v map[string]*string) *CheckEsignFileHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CheckEsignFileHeaders) SetXAcsDingtalkAccessToken(v string) *CheckEsignFileHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CheckEsignFileRequest struct {
	// This parameter is required.
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// This parameter is required.
	FileId *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	// This parameter is required.
	SpaceId *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
	// This parameter is required.
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s CheckEsignFileRequest) String() string {
	return tea.Prettify(s)
}

func (s CheckEsignFileRequest) GoString() string {
	return s.String()
}

func (s *CheckEsignFileRequest) SetCorpId(v string) *CheckEsignFileRequest {
	s.CorpId = &v
	return s
}

func (s *CheckEsignFileRequest) SetFileId(v string) *CheckEsignFileRequest {
	s.FileId = &v
	return s
}

func (s *CheckEsignFileRequest) SetSpaceId(v string) *CheckEsignFileRequest {
	s.SpaceId = &v
	return s
}

func (s *CheckEsignFileRequest) SetUserId(v string) *CheckEsignFileRequest {
	s.UserId = &v
	return s
}

type CheckEsignFileResponseBody struct {
	Result  *bool `json:"result,omitempty" xml:"result,omitempty"`
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CheckEsignFileResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CheckEsignFileResponseBody) GoString() string {
	return s.String()
}

func (s *CheckEsignFileResponseBody) SetResult(v bool) *CheckEsignFileResponseBody {
	s.Result = &v
	return s
}

func (s *CheckEsignFileResponseBody) SetSuccess(v bool) *CheckEsignFileResponseBody {
	s.Success = &v
	return s
}

type CheckEsignFileResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CheckEsignFileResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CheckEsignFileResponse) String() string {
	return tea.Prettify(s)
}

func (s CheckEsignFileResponse) GoString() string {
	return s.String()
}

func (s *CheckEsignFileResponse) SetHeaders(v map[string]*string) *CheckEsignFileResponse {
	s.Headers = v
	return s
}

func (s *CheckEsignFileResponse) SetStatusCode(v int32) *CheckEsignFileResponse {
	s.StatusCode = &v
	return s
}

func (s *CheckEsignFileResponse) SetBody(v *CheckEsignFileResponseBody) *CheckEsignFileResponse {
	s.Body = v
	return s
}

type ConfirmContractReviewHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ConfirmContractReviewHeaders) String() string {
	return tea.Prettify(s)
}

func (s ConfirmContractReviewHeaders) GoString() string {
	return s.String()
}

func (s *ConfirmContractReviewHeaders) SetCommonHeaders(v map[string]*string) *ConfirmContractReviewHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ConfirmContractReviewHeaders) SetXAcsDingtalkAccessToken(v string) *ConfirmContractReviewHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ConfirmContractReviewRequest struct {
	Action       *string                                    `json:"action,omitempty" xml:"action,omitempty"`
	ChecklistId  *string                                    `json:"checklist_id,omitempty" xml:"checklist_id,omitempty"`
	ContractType *string                                    `json:"contract_type,omitempty" xml:"contract_type,omitempty"`
	CustomRules  []*ConfirmContractReviewRequestCustomRules `json:"custom_rules,omitempty" xml:"custom_rules,omitempty" type:"Repeated"`
	// This parameter is required.
	ReviewId *string `json:"review_id,omitempty" xml:"review_id,omitempty"`
	Scale    *string `json:"scale,omitempty" xml:"scale,omitempty"`
	// This parameter is required.
	SessionId  *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	Standpoint *string `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s ConfirmContractReviewRequest) String() string {
	return tea.Prettify(s)
}

func (s ConfirmContractReviewRequest) GoString() string {
	return s.String()
}

func (s *ConfirmContractReviewRequest) SetAction(v string) *ConfirmContractReviewRequest {
	s.Action = &v
	return s
}

func (s *ConfirmContractReviewRequest) SetChecklistId(v string) *ConfirmContractReviewRequest {
	s.ChecklistId = &v
	return s
}

func (s *ConfirmContractReviewRequest) SetContractType(v string) *ConfirmContractReviewRequest {
	s.ContractType = &v
	return s
}

func (s *ConfirmContractReviewRequest) SetCustomRules(v []*ConfirmContractReviewRequestCustomRules) *ConfirmContractReviewRequest {
	s.CustomRules = v
	return s
}

func (s *ConfirmContractReviewRequest) SetReviewId(v string) *ConfirmContractReviewRequest {
	s.ReviewId = &v
	return s
}

func (s *ConfirmContractReviewRequest) SetScale(v string) *ConfirmContractReviewRequest {
	s.Scale = &v
	return s
}

func (s *ConfirmContractReviewRequest) SetSessionId(v string) *ConfirmContractReviewRequest {
	s.SessionId = &v
	return s
}

func (s *ConfirmContractReviewRequest) SetStandpoint(v string) *ConfirmContractReviewRequest {
	s.Standpoint = &v
	return s
}

type ConfirmContractReviewRequestCustomRules struct {
	ContractType *string                                         `json:"contract_type,omitempty" xml:"contract_type,omitempty"`
	Description  *string                                         `json:"description,omitempty" xml:"description,omitempty"`
	Id           *string                                         `json:"id,omitempty" xml:"id,omitempty"`
	Items        []*ConfirmContractReviewRequestCustomRulesItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	Name         *string                                         `json:"name,omitempty" xml:"name,omitempty"`
	RiskLevel    *string                                         `json:"risk_level,omitempty" xml:"risk_level,omitempty"`
	Standpoint   *string                                         `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s ConfirmContractReviewRequestCustomRules) String() string {
	return tea.Prettify(s)
}

func (s ConfirmContractReviewRequestCustomRules) GoString() string {
	return s.String()
}

func (s *ConfirmContractReviewRequestCustomRules) SetContractType(v string) *ConfirmContractReviewRequestCustomRules {
	s.ContractType = &v
	return s
}

func (s *ConfirmContractReviewRequestCustomRules) SetDescription(v string) *ConfirmContractReviewRequestCustomRules {
	s.Description = &v
	return s
}

func (s *ConfirmContractReviewRequestCustomRules) SetId(v string) *ConfirmContractReviewRequestCustomRules {
	s.Id = &v
	return s
}

func (s *ConfirmContractReviewRequestCustomRules) SetItems(v []*ConfirmContractReviewRequestCustomRulesItems) *ConfirmContractReviewRequestCustomRules {
	s.Items = v
	return s
}

func (s *ConfirmContractReviewRequestCustomRules) SetName(v string) *ConfirmContractReviewRequestCustomRules {
	s.Name = &v
	return s
}

func (s *ConfirmContractReviewRequestCustomRules) SetRiskLevel(v string) *ConfirmContractReviewRequestCustomRules {
	s.RiskLevel = &v
	return s
}

func (s *ConfirmContractReviewRequestCustomRules) SetStandpoint(v string) *ConfirmContractReviewRequestCustomRules {
	s.Standpoint = &v
	return s
}

type ConfirmContractReviewRequestCustomRulesItems struct {
	Criteria *string `json:"criteria,omitempty" xml:"criteria,omitempty"`
	Enabled  *bool   `json:"enabled,omitempty" xml:"enabled,omitempty"`
	Id       *string `json:"id,omitempty" xml:"id,omitempty"`
	Name     *string `json:"name,omitempty" xml:"name,omitempty"`
	Severity *string `json:"severity,omitempty" xml:"severity,omitempty"`
}

func (s ConfirmContractReviewRequestCustomRulesItems) String() string {
	return tea.Prettify(s)
}

func (s ConfirmContractReviewRequestCustomRulesItems) GoString() string {
	return s.String()
}

func (s *ConfirmContractReviewRequestCustomRulesItems) SetCriteria(v string) *ConfirmContractReviewRequestCustomRulesItems {
	s.Criteria = &v
	return s
}

func (s *ConfirmContractReviewRequestCustomRulesItems) SetEnabled(v bool) *ConfirmContractReviewRequestCustomRulesItems {
	s.Enabled = &v
	return s
}

func (s *ConfirmContractReviewRequestCustomRulesItems) SetId(v string) *ConfirmContractReviewRequestCustomRulesItems {
	s.Id = &v
	return s
}

func (s *ConfirmContractReviewRequestCustomRulesItems) SetName(v string) *ConfirmContractReviewRequestCustomRulesItems {
	s.Name = &v
	return s
}

func (s *ConfirmContractReviewRequestCustomRulesItems) SetSeverity(v string) *ConfirmContractReviewRequestCustomRulesItems {
	s.Severity = &v
	return s
}

type ConfirmContractReviewShrinkRequest struct {
	Action            *string `json:"action,omitempty" xml:"action,omitempty"`
	ChecklistId       *string `json:"checklist_id,omitempty" xml:"checklist_id,omitempty"`
	ContractType      *string `json:"contract_type,omitempty" xml:"contract_type,omitempty"`
	CustomRulesShrink *string `json:"custom_rules,omitempty" xml:"custom_rules,omitempty"`
	// This parameter is required.
	ReviewId *string `json:"review_id,omitempty" xml:"review_id,omitempty"`
	Scale    *string `json:"scale,omitempty" xml:"scale,omitempty"`
	// This parameter is required.
	SessionId  *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	Standpoint *string `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s ConfirmContractReviewShrinkRequest) String() string {
	return tea.Prettify(s)
}

func (s ConfirmContractReviewShrinkRequest) GoString() string {
	return s.String()
}

func (s *ConfirmContractReviewShrinkRequest) SetAction(v string) *ConfirmContractReviewShrinkRequest {
	s.Action = &v
	return s
}

func (s *ConfirmContractReviewShrinkRequest) SetChecklistId(v string) *ConfirmContractReviewShrinkRequest {
	s.ChecklistId = &v
	return s
}

func (s *ConfirmContractReviewShrinkRequest) SetContractType(v string) *ConfirmContractReviewShrinkRequest {
	s.ContractType = &v
	return s
}

func (s *ConfirmContractReviewShrinkRequest) SetCustomRulesShrink(v string) *ConfirmContractReviewShrinkRequest {
	s.CustomRulesShrink = &v
	return s
}

func (s *ConfirmContractReviewShrinkRequest) SetReviewId(v string) *ConfirmContractReviewShrinkRequest {
	s.ReviewId = &v
	return s
}

func (s *ConfirmContractReviewShrinkRequest) SetScale(v string) *ConfirmContractReviewShrinkRequest {
	s.Scale = &v
	return s
}

func (s *ConfirmContractReviewShrinkRequest) SetSessionId(v string) *ConfirmContractReviewShrinkRequest {
	s.SessionId = &v
	return s
}

func (s *ConfirmContractReviewShrinkRequest) SetStandpoint(v string) *ConfirmContractReviewShrinkRequest {
	s.Standpoint = &v
	return s
}

type ConfirmContractReviewResponseBody struct {
	Data *ConfirmContractReviewResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
}

func (s ConfirmContractReviewResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ConfirmContractReviewResponseBody) GoString() string {
	return s.String()
}

func (s *ConfirmContractReviewResponseBody) SetData(v *ConfirmContractReviewResponseBodyData) *ConfirmContractReviewResponseBody {
	s.Data = v
	return s
}

type ConfirmContractReviewResponseBodyData struct {
	Recommended *ConfirmContractReviewResponseBodyDataRecommended `json:"recommended,omitempty" xml:"recommended,omitempty" type:"Struct"`
	ReviewId    *string                                           `json:"review_id,omitempty" xml:"review_id,omitempty"`
	Status      *string                                           `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ConfirmContractReviewResponseBodyData) String() string {
	return tea.Prettify(s)
}

func (s ConfirmContractReviewResponseBodyData) GoString() string {
	return s.String()
}

func (s *ConfirmContractReviewResponseBodyData) SetRecommended(v *ConfirmContractReviewResponseBodyDataRecommended) *ConfirmContractReviewResponseBodyData {
	s.Recommended = v
	return s
}

func (s *ConfirmContractReviewResponseBodyData) SetReviewId(v string) *ConfirmContractReviewResponseBodyData {
	s.ReviewId = &v
	return s
}

func (s *ConfirmContractReviewResponseBodyData) SetStatus(v string) *ConfirmContractReviewResponseBodyData {
	s.Status = &v
	return s
}

type ConfirmContractReviewResponseBodyDataRecommended struct {
	ContractType *string `json:"contract_type,omitempty" xml:"contract_type,omitempty"`
	Scale        *string `json:"scale,omitempty" xml:"scale,omitempty"`
	Standpoint   *string `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s ConfirmContractReviewResponseBodyDataRecommended) String() string {
	return tea.Prettify(s)
}

func (s ConfirmContractReviewResponseBodyDataRecommended) GoString() string {
	return s.String()
}

func (s *ConfirmContractReviewResponseBodyDataRecommended) SetContractType(v string) *ConfirmContractReviewResponseBodyDataRecommended {
	s.ContractType = &v
	return s
}

func (s *ConfirmContractReviewResponseBodyDataRecommended) SetScale(v string) *ConfirmContractReviewResponseBodyDataRecommended {
	s.Scale = &v
	return s
}

func (s *ConfirmContractReviewResponseBodyDataRecommended) SetStandpoint(v string) *ConfirmContractReviewResponseBodyDataRecommended {
	s.Standpoint = &v
	return s
}

type ConfirmContractReviewResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ConfirmContractReviewResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ConfirmContractReviewResponse) String() string {
	return tea.Prettify(s)
}

func (s ConfirmContractReviewResponse) GoString() string {
	return s.String()
}

func (s *ConfirmContractReviewResponse) SetHeaders(v map[string]*string) *ConfirmContractReviewResponse {
	s.Headers = v
	return s
}

func (s *ConfirmContractReviewResponse) SetStatusCode(v int32) *ConfirmContractReviewResponse {
	s.StatusCode = &v
	return s
}

func (s *ConfirmContractReviewResponse) SetBody(v *ConfirmContractReviewResponseBody) *ConfirmContractReviewResponse {
	s.Body = v
	return s
}

type ContractAiReviewResultNotifyHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ContractAiReviewResultNotifyHeaders) String() string {
	return tea.Prettify(s)
}

func (s ContractAiReviewResultNotifyHeaders) GoString() string {
	return s.String()
}

func (s *ContractAiReviewResultNotifyHeaders) SetCommonHeaders(v map[string]*string) *ContractAiReviewResultNotifyHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ContractAiReviewResultNotifyHeaders) SetXAcsDingtalkAccessToken(v string) *ContractAiReviewResultNotifyHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ContractAiReviewResultNotifyRequest struct {
	Annotations []*ContractAiReviewResultNotifyRequestAnnotations `json:"annotations,omitempty" xml:"annotations,omitempty" type:"Repeated"`
	// This parameter is required.
	ContractAiReviewCorpId *string `json:"contractAiReviewCorpId,omitempty" xml:"contractAiReviewCorpId,omitempty"`
	ContractAiReviewId     *int64  `json:"contractAiReviewId,omitempty" xml:"contractAiReviewId,omitempty"`
	ErrorCode              *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg               *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	Extension              *string `json:"extension,omitempty" xml:"extension,omitempty"`
	// This parameter is required.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ContractAiReviewResultNotifyRequest) String() string {
	return tea.Prettify(s)
}

func (s ContractAiReviewResultNotifyRequest) GoString() string {
	return s.String()
}

func (s *ContractAiReviewResultNotifyRequest) SetAnnotations(v []*ContractAiReviewResultNotifyRequestAnnotations) *ContractAiReviewResultNotifyRequest {
	s.Annotations = v
	return s
}

func (s *ContractAiReviewResultNotifyRequest) SetContractAiReviewCorpId(v string) *ContractAiReviewResultNotifyRequest {
	s.ContractAiReviewCorpId = &v
	return s
}

func (s *ContractAiReviewResultNotifyRequest) SetContractAiReviewId(v int64) *ContractAiReviewResultNotifyRequest {
	s.ContractAiReviewId = &v
	return s
}

func (s *ContractAiReviewResultNotifyRequest) SetErrorCode(v string) *ContractAiReviewResultNotifyRequest {
	s.ErrorCode = &v
	return s
}

func (s *ContractAiReviewResultNotifyRequest) SetErrorMsg(v string) *ContractAiReviewResultNotifyRequest {
	s.ErrorMsg = &v
	return s
}

func (s *ContractAiReviewResultNotifyRequest) SetExtension(v string) *ContractAiReviewResultNotifyRequest {
	s.Extension = &v
	return s
}

func (s *ContractAiReviewResultNotifyRequest) SetSuccess(v bool) *ContractAiReviewResultNotifyRequest {
	s.Success = &v
	return s
}

type ContractAiReviewResultNotifyRequestAnnotations struct {
	CommentTexts []*ContractAiReviewResultNotifyRequestAnnotationsCommentTexts `json:"commentTexts,omitempty" xml:"commentTexts,omitempty" type:"Repeated"`
	Id           *int32                                                        `json:"id,omitempty" xml:"id,omitempty"`
	OriginalText *string                                                       `json:"originalText,omitempty" xml:"originalText,omitempty"`
	Paragraph    *string                                                       `json:"paragraph,omitempty" xml:"paragraph,omitempty"`
	RiskLevel    *string                                                       `json:"riskLevel,omitempty" xml:"riskLevel,omitempty"`
}

func (s ContractAiReviewResultNotifyRequestAnnotations) String() string {
	return tea.Prettify(s)
}

func (s ContractAiReviewResultNotifyRequestAnnotations) GoString() string {
	return s.String()
}

func (s *ContractAiReviewResultNotifyRequestAnnotations) SetCommentTexts(v []*ContractAiReviewResultNotifyRequestAnnotationsCommentTexts) *ContractAiReviewResultNotifyRequestAnnotations {
	s.CommentTexts = v
	return s
}

func (s *ContractAiReviewResultNotifyRequestAnnotations) SetId(v int32) *ContractAiReviewResultNotifyRequestAnnotations {
	s.Id = &v
	return s
}

func (s *ContractAiReviewResultNotifyRequestAnnotations) SetOriginalText(v string) *ContractAiReviewResultNotifyRequestAnnotations {
	s.OriginalText = &v
	return s
}

func (s *ContractAiReviewResultNotifyRequestAnnotations) SetParagraph(v string) *ContractAiReviewResultNotifyRequestAnnotations {
	s.Paragraph = &v
	return s
}

func (s *ContractAiReviewResultNotifyRequestAnnotations) SetRiskLevel(v string) *ContractAiReviewResultNotifyRequestAnnotations {
	s.RiskLevel = &v
	return s
}

type ContractAiReviewResultNotifyRequestAnnotationsCommentTexts struct {
	Remark    *string `json:"remark,omitempty" xml:"remark,omitempty"`
	RiskLevel *string `json:"riskLevel,omitempty" xml:"riskLevel,omitempty"`
	Text      *string `json:"text,omitempty" xml:"text,omitempty"`
}

func (s ContractAiReviewResultNotifyRequestAnnotationsCommentTexts) String() string {
	return tea.Prettify(s)
}

func (s ContractAiReviewResultNotifyRequestAnnotationsCommentTexts) GoString() string {
	return s.String()
}

func (s *ContractAiReviewResultNotifyRequestAnnotationsCommentTexts) SetRemark(v string) *ContractAiReviewResultNotifyRequestAnnotationsCommentTexts {
	s.Remark = &v
	return s
}

func (s *ContractAiReviewResultNotifyRequestAnnotationsCommentTexts) SetRiskLevel(v string) *ContractAiReviewResultNotifyRequestAnnotationsCommentTexts {
	s.RiskLevel = &v
	return s
}

func (s *ContractAiReviewResultNotifyRequestAnnotationsCommentTexts) SetText(v string) *ContractAiReviewResultNotifyRequestAnnotationsCommentTexts {
	s.Text = &v
	return s
}

type ContractAiReviewResultNotifyResponseBody struct {
	Result  *string `json:"result,omitempty" xml:"result,omitempty"`
	Success *bool   `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ContractAiReviewResultNotifyResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ContractAiReviewResultNotifyResponseBody) GoString() string {
	return s.String()
}

func (s *ContractAiReviewResultNotifyResponseBody) SetResult(v string) *ContractAiReviewResultNotifyResponseBody {
	s.Result = &v
	return s
}

func (s *ContractAiReviewResultNotifyResponseBody) SetSuccess(v bool) *ContractAiReviewResultNotifyResponseBody {
	s.Success = &v
	return s
}

type ContractAiReviewResultNotifyResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ContractAiReviewResultNotifyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ContractAiReviewResultNotifyResponse) String() string {
	return tea.Prettify(s)
}

func (s ContractAiReviewResultNotifyResponse) GoString() string {
	return s.String()
}

func (s *ContractAiReviewResultNotifyResponse) SetHeaders(v map[string]*string) *ContractAiReviewResultNotifyResponse {
	s.Headers = v
	return s
}

func (s *ContractAiReviewResultNotifyResponse) SetStatusCode(v int32) *ContractAiReviewResultNotifyResponse {
	s.StatusCode = &v
	return s
}

func (s *ContractAiReviewResultNotifyResponse) SetBody(v *ContractAiReviewResultNotifyResponseBody) *ContractAiReviewResultNotifyResponse {
	s.Body = v
	return s
}

type ContractBenefitConsumeHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ContractBenefitConsumeHeaders) String() string {
	return tea.Prettify(s)
}

func (s ContractBenefitConsumeHeaders) GoString() string {
	return s.String()
}

func (s *ContractBenefitConsumeHeaders) SetCommonHeaders(v map[string]*string) *ContractBenefitConsumeHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ContractBenefitConsumeHeaders) SetXAcsDingtalkAccessToken(v string) *ContractBenefitConsumeHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ContractBenefitConsumeRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// esign
	BenefitPoint *string `json:"benefitPoint,omitempty" xml:"benefitPoint,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// sjdaujii129w9qej2nqas
	BizRequestId *string `json:"bizRequestId,omitempty" xml:"bizRequestId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 20
	ConsumeQuota *int64 `json:"consumeQuota,omitempty" xml:"consumeQuota,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// ding1231ndu29923312
	CorpId    *string            `json:"corpId,omitempty" xml:"corpId,omitempty"`
	ExtParams map[string]*string `json:"extParams,omitempty" xml:"extParams,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// ding12939912nduaejjwe
	IsvCorpId *string `json:"isvCorpId,omitempty" xml:"isvCorpId,omitempty"`
	// example:
	//
	// djauihjauiwnkndjknkjanaae
	OptUnionId *string `json:"optUnionId,omitempty" xml:"optUnionId,omitempty"`
}

func (s ContractBenefitConsumeRequest) String() string {
	return tea.Prettify(s)
}

func (s ContractBenefitConsumeRequest) GoString() string {
	return s.String()
}

func (s *ContractBenefitConsumeRequest) SetBenefitPoint(v string) *ContractBenefitConsumeRequest {
	s.BenefitPoint = &v
	return s
}

func (s *ContractBenefitConsumeRequest) SetBizRequestId(v string) *ContractBenefitConsumeRequest {
	s.BizRequestId = &v
	return s
}

func (s *ContractBenefitConsumeRequest) SetConsumeQuota(v int64) *ContractBenefitConsumeRequest {
	s.ConsumeQuota = &v
	return s
}

func (s *ContractBenefitConsumeRequest) SetCorpId(v string) *ContractBenefitConsumeRequest {
	s.CorpId = &v
	return s
}

func (s *ContractBenefitConsumeRequest) SetExtParams(v map[string]*string) *ContractBenefitConsumeRequest {
	s.ExtParams = v
	return s
}

func (s *ContractBenefitConsumeRequest) SetIsvCorpId(v string) *ContractBenefitConsumeRequest {
	s.IsvCorpId = &v
	return s
}

func (s *ContractBenefitConsumeRequest) SetOptUnionId(v string) *ContractBenefitConsumeRequest {
	s.OptUnionId = &v
	return s
}

type ContractBenefitConsumeResponseBody struct {
	Result  *ContractBenefitConsumeResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                     `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ContractBenefitConsumeResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ContractBenefitConsumeResponseBody) GoString() string {
	return s.String()
}

func (s *ContractBenefitConsumeResponseBody) SetResult(v *ContractBenefitConsumeResponseBodyResult) *ContractBenefitConsumeResponseBody {
	s.Result = v
	return s
}

func (s *ContractBenefitConsumeResponseBody) SetSuccess(v bool) *ContractBenefitConsumeResponseBody {
	s.Success = &v
	return s
}

type ContractBenefitConsumeResponseBodyResult struct {
	ConsumeResult *bool `json:"consumeResult,omitempty" xml:"consumeResult,omitempty"`
}

func (s ContractBenefitConsumeResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s ContractBenefitConsumeResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ContractBenefitConsumeResponseBodyResult) SetConsumeResult(v bool) *ContractBenefitConsumeResponseBodyResult {
	s.ConsumeResult = &v
	return s
}

type ContractBenefitConsumeResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ContractBenefitConsumeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ContractBenefitConsumeResponse) String() string {
	return tea.Prettify(s)
}

func (s ContractBenefitConsumeResponse) GoString() string {
	return s.String()
}

func (s *ContractBenefitConsumeResponse) SetHeaders(v map[string]*string) *ContractBenefitConsumeResponse {
	s.Headers = v
	return s
}

func (s *ContractBenefitConsumeResponse) SetStatusCode(v int32) *ContractBenefitConsumeResponse {
	s.StatusCode = &v
	return s
}

func (s *ContractBenefitConsumeResponse) SetBody(v *ContractBenefitConsumeResponseBody) *ContractBenefitConsumeResponse {
	s.Body = v
	return s
}

type CreateChecklistRuleHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateChecklistRuleHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateChecklistRuleHeaders) GoString() string {
	return s.String()
}

func (s *CreateChecklistRuleHeaders) SetCommonHeaders(v map[string]*string) *CreateChecklistRuleHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateChecklistRuleHeaders) SetXAcsDingtalkAccessToken(v string) *CreateChecklistRuleHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateChecklistRuleRequest struct {
	ContractType *string                            `json:"contract_type,omitempty" xml:"contract_type,omitempty"`
	CorpId       *string                            `json:"corp_id,omitempty" xml:"corp_id,omitempty"`
	Description  *string                            `json:"description,omitempty" xml:"description,omitempty"`
	Items        []*CreateChecklistRuleRequestItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	Name         *string                            `json:"name,omitempty" xml:"name,omitempty"`
	RiskLevel    *string                            `json:"risk_level,omitempty" xml:"risk_level,omitempty"`
	Standpoint   *string                            `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s CreateChecklistRuleRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateChecklistRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateChecklistRuleRequest) SetContractType(v string) *CreateChecklistRuleRequest {
	s.ContractType = &v
	return s
}

func (s *CreateChecklistRuleRequest) SetCorpId(v string) *CreateChecklistRuleRequest {
	s.CorpId = &v
	return s
}

func (s *CreateChecklistRuleRequest) SetDescription(v string) *CreateChecklistRuleRequest {
	s.Description = &v
	return s
}

func (s *CreateChecklistRuleRequest) SetItems(v []*CreateChecklistRuleRequestItems) *CreateChecklistRuleRequest {
	s.Items = v
	return s
}

func (s *CreateChecklistRuleRequest) SetName(v string) *CreateChecklistRuleRequest {
	s.Name = &v
	return s
}

func (s *CreateChecklistRuleRequest) SetRiskLevel(v string) *CreateChecklistRuleRequest {
	s.RiskLevel = &v
	return s
}

func (s *CreateChecklistRuleRequest) SetStandpoint(v string) *CreateChecklistRuleRequest {
	s.Standpoint = &v
	return s
}

type CreateChecklistRuleRequestItems struct {
	Criteria *string `json:"criteria,omitempty" xml:"criteria,omitempty"`
	Enabled  *bool   `json:"enabled,omitempty" xml:"enabled,omitempty"`
	Id       *string `json:"id,omitempty" xml:"id,omitempty"`
	Name     *string `json:"name,omitempty" xml:"name,omitempty"`
	Severity *string `json:"severity,omitempty" xml:"severity,omitempty"`
}

func (s CreateChecklistRuleRequestItems) String() string {
	return tea.Prettify(s)
}

func (s CreateChecklistRuleRequestItems) GoString() string {
	return s.String()
}

func (s *CreateChecklistRuleRequestItems) SetCriteria(v string) *CreateChecklistRuleRequestItems {
	s.Criteria = &v
	return s
}

func (s *CreateChecklistRuleRequestItems) SetEnabled(v bool) *CreateChecklistRuleRequestItems {
	s.Enabled = &v
	return s
}

func (s *CreateChecklistRuleRequestItems) SetId(v string) *CreateChecklistRuleRequestItems {
	s.Id = &v
	return s
}

func (s *CreateChecklistRuleRequestItems) SetName(v string) *CreateChecklistRuleRequestItems {
	s.Name = &v
	return s
}

func (s *CreateChecklistRuleRequestItems) SetSeverity(v string) *CreateChecklistRuleRequestItems {
	s.Severity = &v
	return s
}

type CreateChecklistRuleShrinkRequest struct {
	ContractType *string `json:"contract_type,omitempty" xml:"contract_type,omitempty"`
	CorpId       *string `json:"corp_id,omitempty" xml:"corp_id,omitempty"`
	Description  *string `json:"description,omitempty" xml:"description,omitempty"`
	ItemsShrink  *string `json:"items,omitempty" xml:"items,omitempty"`
	Name         *string `json:"name,omitempty" xml:"name,omitempty"`
	RiskLevel    *string `json:"risk_level,omitempty" xml:"risk_level,omitempty"`
	Standpoint   *string `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s CreateChecklistRuleShrinkRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateChecklistRuleShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateChecklistRuleShrinkRequest) SetContractType(v string) *CreateChecklistRuleShrinkRequest {
	s.ContractType = &v
	return s
}

func (s *CreateChecklistRuleShrinkRequest) SetCorpId(v string) *CreateChecklistRuleShrinkRequest {
	s.CorpId = &v
	return s
}

func (s *CreateChecklistRuleShrinkRequest) SetDescription(v string) *CreateChecklistRuleShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateChecklistRuleShrinkRequest) SetItemsShrink(v string) *CreateChecklistRuleShrinkRequest {
	s.ItemsShrink = &v
	return s
}

func (s *CreateChecklistRuleShrinkRequest) SetName(v string) *CreateChecklistRuleShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateChecklistRuleShrinkRequest) SetRiskLevel(v string) *CreateChecklistRuleShrinkRequest {
	s.RiskLevel = &v
	return s
}

func (s *CreateChecklistRuleShrinkRequest) SetStandpoint(v string) *CreateChecklistRuleShrinkRequest {
	s.Standpoint = &v
	return s
}

type CreateChecklistRuleResponseBody struct {
	Data *CreateChecklistRuleResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
}

func (s CreateChecklistRuleResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateChecklistRuleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateChecklistRuleResponseBody) SetData(v *CreateChecklistRuleResponseBodyData) *CreateChecklistRuleResponseBody {
	s.Data = v
	return s
}

type CreateChecklistRuleResponseBodyData struct {
	Rule *CreateChecklistRuleResponseBodyDataRule `json:"rule,omitempty" xml:"rule,omitempty" type:"Struct"`
}

func (s CreateChecklistRuleResponseBodyData) String() string {
	return tea.Prettify(s)
}

func (s CreateChecklistRuleResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateChecklistRuleResponseBodyData) SetRule(v *CreateChecklistRuleResponseBodyDataRule) *CreateChecklistRuleResponseBodyData {
	s.Rule = v
	return s
}

type CreateChecklistRuleResponseBodyDataRule struct {
	Custom      *bool                                           `json:"custom,omitempty" xml:"custom,omitempty"`
	Description *string                                         `json:"description,omitempty" xml:"description,omitempty"`
	Id          *string                                         `json:"id,omitempty" xml:"id,omitempty"`
	Items       []*CreateChecklistRuleResponseBodyDataRuleItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	Name        *string                                         `json:"name,omitempty" xml:"name,omitempty"`
	RiskLevel   *string                                         `json:"risk_level,omitempty" xml:"risk_level,omitempty"`
	Standpoint  *string                                         `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s CreateChecklistRuleResponseBodyDataRule) String() string {
	return tea.Prettify(s)
}

func (s CreateChecklistRuleResponseBodyDataRule) GoString() string {
	return s.String()
}

func (s *CreateChecklistRuleResponseBodyDataRule) SetCustom(v bool) *CreateChecklistRuleResponseBodyDataRule {
	s.Custom = &v
	return s
}

func (s *CreateChecklistRuleResponseBodyDataRule) SetDescription(v string) *CreateChecklistRuleResponseBodyDataRule {
	s.Description = &v
	return s
}

func (s *CreateChecklistRuleResponseBodyDataRule) SetId(v string) *CreateChecklistRuleResponseBodyDataRule {
	s.Id = &v
	return s
}

func (s *CreateChecklistRuleResponseBodyDataRule) SetItems(v []*CreateChecklistRuleResponseBodyDataRuleItems) *CreateChecklistRuleResponseBodyDataRule {
	s.Items = v
	return s
}

func (s *CreateChecklistRuleResponseBodyDataRule) SetName(v string) *CreateChecklistRuleResponseBodyDataRule {
	s.Name = &v
	return s
}

func (s *CreateChecklistRuleResponseBodyDataRule) SetRiskLevel(v string) *CreateChecklistRuleResponseBodyDataRule {
	s.RiskLevel = &v
	return s
}

func (s *CreateChecklistRuleResponseBodyDataRule) SetStandpoint(v string) *CreateChecklistRuleResponseBodyDataRule {
	s.Standpoint = &v
	return s
}

type CreateChecklistRuleResponseBodyDataRuleItems struct {
	Criteria *string `json:"criteria,omitempty" xml:"criteria,omitempty"`
	Enabled  *bool   `json:"enabled,omitempty" xml:"enabled,omitempty"`
	Id       *string `json:"id,omitempty" xml:"id,omitempty"`
	Name     *string `json:"name,omitempty" xml:"name,omitempty"`
	Severity *string `json:"severity,omitempty" xml:"severity,omitempty"`
}

func (s CreateChecklistRuleResponseBodyDataRuleItems) String() string {
	return tea.Prettify(s)
}

func (s CreateChecklistRuleResponseBodyDataRuleItems) GoString() string {
	return s.String()
}

func (s *CreateChecklistRuleResponseBodyDataRuleItems) SetCriteria(v string) *CreateChecklistRuleResponseBodyDataRuleItems {
	s.Criteria = &v
	return s
}

func (s *CreateChecklistRuleResponseBodyDataRuleItems) SetEnabled(v bool) *CreateChecklistRuleResponseBodyDataRuleItems {
	s.Enabled = &v
	return s
}

func (s *CreateChecklistRuleResponseBodyDataRuleItems) SetId(v string) *CreateChecklistRuleResponseBodyDataRuleItems {
	s.Id = &v
	return s
}

func (s *CreateChecklistRuleResponseBodyDataRuleItems) SetName(v string) *CreateChecklistRuleResponseBodyDataRuleItems {
	s.Name = &v
	return s
}

func (s *CreateChecklistRuleResponseBodyDataRuleItems) SetSeverity(v string) *CreateChecklistRuleResponseBodyDataRuleItems {
	s.Severity = &v
	return s
}

type CreateChecklistRuleResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateChecklistRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateChecklistRuleResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateChecklistRuleResponse) GoString() string {
	return s.String()
}

func (s *CreateChecklistRuleResponse) SetHeaders(v map[string]*string) *CreateChecklistRuleResponse {
	s.Headers = v
	return s
}

func (s *CreateChecklistRuleResponse) SetStatusCode(v int32) *CreateChecklistRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateChecklistRuleResponse) SetBody(v *CreateChecklistRuleResponseBody) *CreateChecklistRuleResponse {
	s.Body = v
	return s
}

type CreateContractAppsCompareTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateContractAppsCompareTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsCompareTaskHeaders) GoString() string {
	return s.String()
}

func (s *CreateContractAppsCompareTaskHeaders) SetCommonHeaders(v map[string]*string) *CreateContractAppsCompareTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateContractAppsCompareTaskHeaders) SetXAcsDingtalkAccessToken(v string) *CreateContractAppsCompareTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateContractAppsCompareTaskRequest struct {
	ComparativeFile            *CreateContractAppsCompareTaskRequestComparativeFile `json:"comparativeFile,omitempty" xml:"comparativeFile,omitempty" type:"Struct"`
	ComparativeFileDownloadUrl *string                                              `json:"comparativeFileDownloadUrl,omitempty" xml:"comparativeFileDownloadUrl,omitempty"`
	// This parameter is required.
	ComparativeFileName *string `json:"comparativeFileName,omitempty" xml:"comparativeFileName,omitempty"`
	// This parameter is required.
	FileSource *string `json:"fileSource,omitempty" xml:"fileSource,omitempty"`
	// This parameter is required.
	RequestId               *string                                           `json:"requestId,omitempty" xml:"requestId,omitempty"`
	StandardFile            *CreateContractAppsCompareTaskRequestStandardFile `json:"standardFile,omitempty" xml:"standardFile,omitempty" type:"Struct"`
	StandardFileDownloadUrl *string                                           `json:"standardFileDownloadUrl,omitempty" xml:"standardFileDownloadUrl,omitempty"`
	// This parameter is required.
	StandardFileName *string `json:"standardFileName,omitempty" xml:"standardFileName,omitempty"`
	// This parameter is required.
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s CreateContractAppsCompareTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsCompareTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateContractAppsCompareTaskRequest) SetComparativeFile(v *CreateContractAppsCompareTaskRequestComparativeFile) *CreateContractAppsCompareTaskRequest {
	s.ComparativeFile = v
	return s
}

func (s *CreateContractAppsCompareTaskRequest) SetComparativeFileDownloadUrl(v string) *CreateContractAppsCompareTaskRequest {
	s.ComparativeFileDownloadUrl = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequest) SetComparativeFileName(v string) *CreateContractAppsCompareTaskRequest {
	s.ComparativeFileName = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequest) SetFileSource(v string) *CreateContractAppsCompareTaskRequest {
	s.FileSource = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequest) SetRequestId(v string) *CreateContractAppsCompareTaskRequest {
	s.RequestId = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequest) SetStandardFile(v *CreateContractAppsCompareTaskRequestStandardFile) *CreateContractAppsCompareTaskRequest {
	s.StandardFile = v
	return s
}

func (s *CreateContractAppsCompareTaskRequest) SetStandardFileDownloadUrl(v string) *CreateContractAppsCompareTaskRequest {
	s.StandardFileDownloadUrl = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequest) SetStandardFileName(v string) *CreateContractAppsCompareTaskRequest {
	s.StandardFileName = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequest) SetUnionId(v string) *CreateContractAppsCompareTaskRequest {
	s.UnionId = &v
	return s
}

type CreateContractAppsCompareTaskRequestComparativeFile struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s CreateContractAppsCompareTaskRequestComparativeFile) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsCompareTaskRequestComparativeFile) GoString() string {
	return s.String()
}

func (s *CreateContractAppsCompareTaskRequestComparativeFile) SetFileId(v string) *CreateContractAppsCompareTaskRequestComparativeFile {
	s.FileId = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequestComparativeFile) SetFileName(v string) *CreateContractAppsCompareTaskRequestComparativeFile {
	s.FileName = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequestComparativeFile) SetFileSize(v int64) *CreateContractAppsCompareTaskRequestComparativeFile {
	s.FileSize = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequestComparativeFile) SetFileType(v string) *CreateContractAppsCompareTaskRequestComparativeFile {
	s.FileType = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequestComparativeFile) SetSpaceId(v string) *CreateContractAppsCompareTaskRequestComparativeFile {
	s.SpaceId = &v
	return s
}

type CreateContractAppsCompareTaskRequestStandardFile struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s CreateContractAppsCompareTaskRequestStandardFile) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsCompareTaskRequestStandardFile) GoString() string {
	return s.String()
}

func (s *CreateContractAppsCompareTaskRequestStandardFile) SetFileId(v string) *CreateContractAppsCompareTaskRequestStandardFile {
	s.FileId = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequestStandardFile) SetFileName(v string) *CreateContractAppsCompareTaskRequestStandardFile {
	s.FileName = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequestStandardFile) SetFileSize(v int64) *CreateContractAppsCompareTaskRequestStandardFile {
	s.FileSize = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequestStandardFile) SetFileType(v string) *CreateContractAppsCompareTaskRequestStandardFile {
	s.FileType = &v
	return s
}

func (s *CreateContractAppsCompareTaskRequestStandardFile) SetSpaceId(v string) *CreateContractAppsCompareTaskRequestStandardFile {
	s.SpaceId = &v
	return s
}

type CreateContractAppsCompareTaskResponseBody struct {
	Result  *CreateContractAppsCompareTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                            `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateContractAppsCompareTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsCompareTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateContractAppsCompareTaskResponseBody) SetResult(v *CreateContractAppsCompareTaskResponseBodyResult) *CreateContractAppsCompareTaskResponseBody {
	s.Result = v
	return s
}

func (s *CreateContractAppsCompareTaskResponseBody) SetSuccess(v bool) *CreateContractAppsCompareTaskResponseBody {
	s.Success = &v
	return s
}

type CreateContractAppsCompareTaskResponseBodyResult struct {
	Data      *CreateContractAppsCompareTaskResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                              `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateContractAppsCompareTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsCompareTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateContractAppsCompareTaskResponseBodyResult) SetData(v *CreateContractAppsCompareTaskResponseBodyResultData) *CreateContractAppsCompareTaskResponseBodyResult {
	s.Data = v
	return s
}

func (s *CreateContractAppsCompareTaskResponseBodyResult) SetRequestId(v string) *CreateContractAppsCompareTaskResponseBodyResult {
	s.RequestId = &v
	return s
}

type CreateContractAppsCompareTaskResponseBodyResultData struct {
	CompareTaskId *string `json:"compareTaskId,omitempty" xml:"compareTaskId,omitempty"`
}

func (s CreateContractAppsCompareTaskResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsCompareTaskResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *CreateContractAppsCompareTaskResponseBodyResultData) SetCompareTaskId(v string) *CreateContractAppsCompareTaskResponseBodyResultData {
	s.CompareTaskId = &v
	return s
}

type CreateContractAppsCompareTaskResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateContractAppsCompareTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateContractAppsCompareTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsCompareTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateContractAppsCompareTaskResponse) SetHeaders(v map[string]*string) *CreateContractAppsCompareTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateContractAppsCompareTaskResponse) SetStatusCode(v int32) *CreateContractAppsCompareTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateContractAppsCompareTaskResponse) SetBody(v *CreateContractAppsCompareTaskResponseBody) *CreateContractAppsCompareTaskResponse {
	s.Body = v
	return s
}

type CreateContractAppsExtractTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateContractAppsExtractTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsExtractTaskHeaders) GoString() string {
	return s.String()
}

func (s *CreateContractAppsExtractTaskHeaders) SetCommonHeaders(v map[string]*string) *CreateContractAppsExtractTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateContractAppsExtractTaskHeaders) SetXAcsDingtalkAccessToken(v string) *CreateContractAppsExtractTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateContractAppsExtractTaskRequest struct {
	ContractFile            *CreateContractAppsExtractTaskRequestContractFile `json:"contractFile,omitempty" xml:"contractFile,omitempty" type:"Struct"`
	ContractFileDownloadUrl *string                                           `json:"contractFileDownloadUrl,omitempty" xml:"contractFileDownloadUrl,omitempty"`
	// This parameter is required.
	ContractFileName *string `json:"contractFileName,omitempty" xml:"contractFileName,omitempty"`
	// This parameter is required.
	ExtractKeys []*string `json:"extractKeys,omitempty" xml:"extractKeys,omitempty" type:"Repeated"`
	// This parameter is required.
	FileSource *string `json:"fileSource,omitempty" xml:"fileSource,omitempty"`
	// This parameter is required.
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// This parameter is required.
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s CreateContractAppsExtractTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsExtractTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateContractAppsExtractTaskRequest) SetContractFile(v *CreateContractAppsExtractTaskRequestContractFile) *CreateContractAppsExtractTaskRequest {
	s.ContractFile = v
	return s
}

func (s *CreateContractAppsExtractTaskRequest) SetContractFileDownloadUrl(v string) *CreateContractAppsExtractTaskRequest {
	s.ContractFileDownloadUrl = &v
	return s
}

func (s *CreateContractAppsExtractTaskRequest) SetContractFileName(v string) *CreateContractAppsExtractTaskRequest {
	s.ContractFileName = &v
	return s
}

func (s *CreateContractAppsExtractTaskRequest) SetExtractKeys(v []*string) *CreateContractAppsExtractTaskRequest {
	s.ExtractKeys = v
	return s
}

func (s *CreateContractAppsExtractTaskRequest) SetFileSource(v string) *CreateContractAppsExtractTaskRequest {
	s.FileSource = &v
	return s
}

func (s *CreateContractAppsExtractTaskRequest) SetRequestId(v string) *CreateContractAppsExtractTaskRequest {
	s.RequestId = &v
	return s
}

func (s *CreateContractAppsExtractTaskRequest) SetUnionId(v string) *CreateContractAppsExtractTaskRequest {
	s.UnionId = &v
	return s
}

type CreateContractAppsExtractTaskRequestContractFile struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s CreateContractAppsExtractTaskRequestContractFile) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsExtractTaskRequestContractFile) GoString() string {
	return s.String()
}

func (s *CreateContractAppsExtractTaskRequestContractFile) SetFileId(v string) *CreateContractAppsExtractTaskRequestContractFile {
	s.FileId = &v
	return s
}

func (s *CreateContractAppsExtractTaskRequestContractFile) SetFileName(v string) *CreateContractAppsExtractTaskRequestContractFile {
	s.FileName = &v
	return s
}

func (s *CreateContractAppsExtractTaskRequestContractFile) SetFileSize(v int64) *CreateContractAppsExtractTaskRequestContractFile {
	s.FileSize = &v
	return s
}

func (s *CreateContractAppsExtractTaskRequestContractFile) SetFileType(v string) *CreateContractAppsExtractTaskRequestContractFile {
	s.FileType = &v
	return s
}

func (s *CreateContractAppsExtractTaskRequestContractFile) SetSpaceId(v string) *CreateContractAppsExtractTaskRequestContractFile {
	s.SpaceId = &v
	return s
}

type CreateContractAppsExtractTaskResponseBody struct {
	Result  *CreateContractAppsExtractTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                            `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateContractAppsExtractTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsExtractTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateContractAppsExtractTaskResponseBody) SetResult(v *CreateContractAppsExtractTaskResponseBodyResult) *CreateContractAppsExtractTaskResponseBody {
	s.Result = v
	return s
}

func (s *CreateContractAppsExtractTaskResponseBody) SetSuccess(v bool) *CreateContractAppsExtractTaskResponseBody {
	s.Success = &v
	return s
}

type CreateContractAppsExtractTaskResponseBodyResult struct {
	Data      *CreateContractAppsExtractTaskResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                              `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateContractAppsExtractTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsExtractTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateContractAppsExtractTaskResponseBodyResult) SetData(v *CreateContractAppsExtractTaskResponseBodyResultData) *CreateContractAppsExtractTaskResponseBodyResult {
	s.Data = v
	return s
}

func (s *CreateContractAppsExtractTaskResponseBodyResult) SetRequestId(v string) *CreateContractAppsExtractTaskResponseBodyResult {
	s.RequestId = &v
	return s
}

type CreateContractAppsExtractTaskResponseBodyResultData struct {
	ExtractTaskId *string `json:"extractTaskId,omitempty" xml:"extractTaskId,omitempty"`
}

func (s CreateContractAppsExtractTaskResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsExtractTaskResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *CreateContractAppsExtractTaskResponseBodyResultData) SetExtractTaskId(v string) *CreateContractAppsExtractTaskResponseBodyResultData {
	s.ExtractTaskId = &v
	return s
}

type CreateContractAppsExtractTaskResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateContractAppsExtractTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateContractAppsExtractTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsExtractTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateContractAppsExtractTaskResponse) SetHeaders(v map[string]*string) *CreateContractAppsExtractTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateContractAppsExtractTaskResponse) SetStatusCode(v int32) *CreateContractAppsExtractTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateContractAppsExtractTaskResponse) SetBody(v *CreateContractAppsExtractTaskResponseBody) *CreateContractAppsExtractTaskResponse {
	s.Body = v
	return s
}

type CreateContractAppsReviewTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateContractAppsReviewTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsReviewTaskHeaders) GoString() string {
	return s.String()
}

func (s *CreateContractAppsReviewTaskHeaders) SetCommonHeaders(v map[string]*string) *CreateContractAppsReviewTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateContractAppsReviewTaskHeaders) SetXAcsDingtalkAccessToken(v string) *CreateContractAppsReviewTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateContractAppsReviewTaskRequest struct {
	ContractFile            *CreateContractAppsReviewTaskRequestContractFile `json:"contractFile,omitempty" xml:"contractFile,omitempty" type:"Struct"`
	ContractFileDownloadUrl *string                                          `json:"contractFileDownloadUrl,omitempty" xml:"contractFileDownloadUrl,omitempty"`
	// This parameter is required.
	ContractFileName *string `json:"contractFileName,omitempty" xml:"contractFileName,omitempty"`
	// This parameter is required.
	FileSource *string `json:"fileSource,omitempty" xml:"fileSource,omitempty"`
	// This parameter is required.
	RequestId         *string                                                 `json:"requestId,omitempty" xml:"requestId,omitempty"`
	ReviewCustomRules []*CreateContractAppsReviewTaskRequestReviewCustomRules `json:"reviewCustomRules,omitempty" xml:"reviewCustomRules,omitempty" type:"Repeated"`
	RuleType          *string                                                 `json:"ruleType,omitempty" xml:"ruleType,omitempty"`
	Standpoint        *string                                                 `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
	// This parameter is required.
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s CreateContractAppsReviewTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsReviewTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateContractAppsReviewTaskRequest) SetContractFile(v *CreateContractAppsReviewTaskRequestContractFile) *CreateContractAppsReviewTaskRequest {
	s.ContractFile = v
	return s
}

func (s *CreateContractAppsReviewTaskRequest) SetContractFileDownloadUrl(v string) *CreateContractAppsReviewTaskRequest {
	s.ContractFileDownloadUrl = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequest) SetContractFileName(v string) *CreateContractAppsReviewTaskRequest {
	s.ContractFileName = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequest) SetFileSource(v string) *CreateContractAppsReviewTaskRequest {
	s.FileSource = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequest) SetRequestId(v string) *CreateContractAppsReviewTaskRequest {
	s.RequestId = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequest) SetReviewCustomRules(v []*CreateContractAppsReviewTaskRequestReviewCustomRules) *CreateContractAppsReviewTaskRequest {
	s.ReviewCustomRules = v
	return s
}

func (s *CreateContractAppsReviewTaskRequest) SetRuleType(v string) *CreateContractAppsReviewTaskRequest {
	s.RuleType = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequest) SetStandpoint(v string) *CreateContractAppsReviewTaskRequest {
	s.Standpoint = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequest) SetUnionId(v string) *CreateContractAppsReviewTaskRequest {
	s.UnionId = &v
	return s
}

type CreateContractAppsReviewTaskRequestContractFile struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s CreateContractAppsReviewTaskRequestContractFile) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsReviewTaskRequestContractFile) GoString() string {
	return s.String()
}

func (s *CreateContractAppsReviewTaskRequestContractFile) SetFileId(v string) *CreateContractAppsReviewTaskRequestContractFile {
	s.FileId = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequestContractFile) SetFileName(v string) *CreateContractAppsReviewTaskRequestContractFile {
	s.FileName = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequestContractFile) SetFileSize(v int64) *CreateContractAppsReviewTaskRequestContractFile {
	s.FileSize = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequestContractFile) SetFileType(v string) *CreateContractAppsReviewTaskRequestContractFile {
	s.FileType = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequestContractFile) SetSpaceId(v string) *CreateContractAppsReviewTaskRequestContractFile {
	s.SpaceId = &v
	return s
}

type CreateContractAppsReviewTaskRequestReviewCustomRules struct {
	RiskLevel    *string `json:"riskLevel,omitempty" xml:"riskLevel,omitempty"`
	RuleDesc     *string `json:"ruleDesc,omitempty" xml:"ruleDesc,omitempty"`
	RuleSequence *string `json:"ruleSequence,omitempty" xml:"ruleSequence,omitempty"`
	RuleTag      *string `json:"ruleTag,omitempty" xml:"ruleTag,omitempty"`
	RuleTitle    *string `json:"ruleTitle,omitempty" xml:"ruleTitle,omitempty"`
}

func (s CreateContractAppsReviewTaskRequestReviewCustomRules) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsReviewTaskRequestReviewCustomRules) GoString() string {
	return s.String()
}

func (s *CreateContractAppsReviewTaskRequestReviewCustomRules) SetRiskLevel(v string) *CreateContractAppsReviewTaskRequestReviewCustomRules {
	s.RiskLevel = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequestReviewCustomRules) SetRuleDesc(v string) *CreateContractAppsReviewTaskRequestReviewCustomRules {
	s.RuleDesc = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequestReviewCustomRules) SetRuleSequence(v string) *CreateContractAppsReviewTaskRequestReviewCustomRules {
	s.RuleSequence = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequestReviewCustomRules) SetRuleTag(v string) *CreateContractAppsReviewTaskRequestReviewCustomRules {
	s.RuleTag = &v
	return s
}

func (s *CreateContractAppsReviewTaskRequestReviewCustomRules) SetRuleTitle(v string) *CreateContractAppsReviewTaskRequestReviewCustomRules {
	s.RuleTitle = &v
	return s
}

type CreateContractAppsReviewTaskResponseBody struct {
	Result  *CreateContractAppsReviewTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                           `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateContractAppsReviewTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsReviewTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateContractAppsReviewTaskResponseBody) SetResult(v *CreateContractAppsReviewTaskResponseBodyResult) *CreateContractAppsReviewTaskResponseBody {
	s.Result = v
	return s
}

func (s *CreateContractAppsReviewTaskResponseBody) SetSuccess(v bool) *CreateContractAppsReviewTaskResponseBody {
	s.Success = &v
	return s
}

type CreateContractAppsReviewTaskResponseBodyResult struct {
	Data      *CreateContractAppsReviewTaskResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                             `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateContractAppsReviewTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsReviewTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateContractAppsReviewTaskResponseBodyResult) SetData(v *CreateContractAppsReviewTaskResponseBodyResultData) *CreateContractAppsReviewTaskResponseBodyResult {
	s.Data = v
	return s
}

func (s *CreateContractAppsReviewTaskResponseBodyResult) SetRequestId(v string) *CreateContractAppsReviewTaskResponseBodyResult {
	s.RequestId = &v
	return s
}

type CreateContractAppsReviewTaskResponseBodyResultData struct {
	ReviewTaskId *string `json:"reviewTaskId,omitempty" xml:"reviewTaskId,omitempty"`
}

func (s CreateContractAppsReviewTaskResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsReviewTaskResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *CreateContractAppsReviewTaskResponseBodyResultData) SetReviewTaskId(v string) *CreateContractAppsReviewTaskResponseBodyResultData {
	s.ReviewTaskId = &v
	return s
}

type CreateContractAppsReviewTaskResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateContractAppsReviewTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateContractAppsReviewTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsReviewTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateContractAppsReviewTaskResponse) SetHeaders(v map[string]*string) *CreateContractAppsReviewTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateContractAppsReviewTaskResponse) SetStatusCode(v int32) *CreateContractAppsReviewTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateContractAppsReviewTaskResponse) SetBody(v *CreateContractAppsReviewTaskResponseBody) *CreateContractAppsReviewTaskResponse {
	s.Body = v
	return s
}

type CreateContractAppsTermsExtractEaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateContractAppsTermsExtractEaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsTermsExtractEaskHeaders) GoString() string {
	return s.String()
}

func (s *CreateContractAppsTermsExtractEaskHeaders) SetCommonHeaders(v map[string]*string) *CreateContractAppsTermsExtractEaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateContractAppsTermsExtractEaskHeaders) SetXAcsDingtalkAccessToken(v string) *CreateContractAppsTermsExtractEaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateContractAppsTermsExtractEaskRequest struct {
	ContractFile            *CreateContractAppsTermsExtractEaskRequestContractFile   `json:"contractFile,omitempty" xml:"contractFile,omitempty" type:"Struct"`
	ContractFileDownloadUrl *string                                                  `json:"contractFileDownloadUrl,omitempty" xml:"contractFileDownloadUrl,omitempty"`
	ContractFileName        *string                                                  `json:"contractFileName,omitempty" xml:"contractFileName,omitempty"`
	ExtractRules            []*CreateContractAppsTermsExtractEaskRequestExtractRules `json:"extractRules,omitempty" xml:"extractRules,omitempty" type:"Repeated"`
	FileSource              *string                                                  `json:"fileSource,omitempty" xml:"fileSource,omitempty"`
	RequestId               *string                                                  `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// This parameter is required.
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s CreateContractAppsTermsExtractEaskRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsTermsExtractEaskRequest) GoString() string {
	return s.String()
}

func (s *CreateContractAppsTermsExtractEaskRequest) SetContractFile(v *CreateContractAppsTermsExtractEaskRequestContractFile) *CreateContractAppsTermsExtractEaskRequest {
	s.ContractFile = v
	return s
}

func (s *CreateContractAppsTermsExtractEaskRequest) SetContractFileDownloadUrl(v string) *CreateContractAppsTermsExtractEaskRequest {
	s.ContractFileDownloadUrl = &v
	return s
}

func (s *CreateContractAppsTermsExtractEaskRequest) SetContractFileName(v string) *CreateContractAppsTermsExtractEaskRequest {
	s.ContractFileName = &v
	return s
}

func (s *CreateContractAppsTermsExtractEaskRequest) SetExtractRules(v []*CreateContractAppsTermsExtractEaskRequestExtractRules) *CreateContractAppsTermsExtractEaskRequest {
	s.ExtractRules = v
	return s
}

func (s *CreateContractAppsTermsExtractEaskRequest) SetFileSource(v string) *CreateContractAppsTermsExtractEaskRequest {
	s.FileSource = &v
	return s
}

func (s *CreateContractAppsTermsExtractEaskRequest) SetRequestId(v string) *CreateContractAppsTermsExtractEaskRequest {
	s.RequestId = &v
	return s
}

func (s *CreateContractAppsTermsExtractEaskRequest) SetUnionId(v string) *CreateContractAppsTermsExtractEaskRequest {
	s.UnionId = &v
	return s
}

type CreateContractAppsTermsExtractEaskRequestContractFile struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s CreateContractAppsTermsExtractEaskRequestContractFile) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsTermsExtractEaskRequestContractFile) GoString() string {
	return s.String()
}

func (s *CreateContractAppsTermsExtractEaskRequestContractFile) SetFileId(v string) *CreateContractAppsTermsExtractEaskRequestContractFile {
	s.FileId = &v
	return s
}

func (s *CreateContractAppsTermsExtractEaskRequestContractFile) SetFileName(v string) *CreateContractAppsTermsExtractEaskRequestContractFile {
	s.FileName = &v
	return s
}

func (s *CreateContractAppsTermsExtractEaskRequestContractFile) SetFileSize(v int64) *CreateContractAppsTermsExtractEaskRequestContractFile {
	s.FileSize = &v
	return s
}

func (s *CreateContractAppsTermsExtractEaskRequestContractFile) SetFileType(v string) *CreateContractAppsTermsExtractEaskRequestContractFile {
	s.FileType = &v
	return s
}

func (s *CreateContractAppsTermsExtractEaskRequestContractFile) SetSpaceId(v string) *CreateContractAppsTermsExtractEaskRequestContractFile {
	s.SpaceId = &v
	return s
}

type CreateContractAppsTermsExtractEaskRequestExtractRules struct {
	RuleCategory *string                                                           `json:"ruleCategory,omitempty" xml:"ruleCategory,omitempty"`
	TermRules    []*CreateContractAppsTermsExtractEaskRequestExtractRulesTermRules `json:"termRules,omitempty" xml:"termRules,omitempty" type:"Repeated"`
}

func (s CreateContractAppsTermsExtractEaskRequestExtractRules) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsTermsExtractEaskRequestExtractRules) GoString() string {
	return s.String()
}

func (s *CreateContractAppsTermsExtractEaskRequestExtractRules) SetRuleCategory(v string) *CreateContractAppsTermsExtractEaskRequestExtractRules {
	s.RuleCategory = &v
	return s
}

func (s *CreateContractAppsTermsExtractEaskRequestExtractRules) SetTermRules(v []*CreateContractAppsTermsExtractEaskRequestExtractRulesTermRules) *CreateContractAppsTermsExtractEaskRequestExtractRules {
	s.TermRules = v
	return s
}

type CreateContractAppsTermsExtractEaskRequestExtractRulesTermRules struct {
	Description  *string `json:"description,omitempty" xml:"description,omitempty"`
	TermCategory *string `json:"termCategory,omitempty" xml:"termCategory,omitempty"`
}

func (s CreateContractAppsTermsExtractEaskRequestExtractRulesTermRules) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsTermsExtractEaskRequestExtractRulesTermRules) GoString() string {
	return s.String()
}

func (s *CreateContractAppsTermsExtractEaskRequestExtractRulesTermRules) SetDescription(v string) *CreateContractAppsTermsExtractEaskRequestExtractRulesTermRules {
	s.Description = &v
	return s
}

func (s *CreateContractAppsTermsExtractEaskRequestExtractRulesTermRules) SetTermCategory(v string) *CreateContractAppsTermsExtractEaskRequestExtractRulesTermRules {
	s.TermCategory = &v
	return s
}

type CreateContractAppsTermsExtractEaskResponseBody struct {
	Result  *CreateContractAppsTermsExtractEaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                                 `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateContractAppsTermsExtractEaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsTermsExtractEaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateContractAppsTermsExtractEaskResponseBody) SetResult(v *CreateContractAppsTermsExtractEaskResponseBodyResult) *CreateContractAppsTermsExtractEaskResponseBody {
	s.Result = v
	return s
}

func (s *CreateContractAppsTermsExtractEaskResponseBody) SetSuccess(v bool) *CreateContractAppsTermsExtractEaskResponseBody {
	s.Success = &v
	return s
}

type CreateContractAppsTermsExtractEaskResponseBodyResult struct {
	Data      *CreateContractAppsTermsExtractEaskResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                                   `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateContractAppsTermsExtractEaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsTermsExtractEaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateContractAppsTermsExtractEaskResponseBodyResult) SetData(v *CreateContractAppsTermsExtractEaskResponseBodyResultData) *CreateContractAppsTermsExtractEaskResponseBodyResult {
	s.Data = v
	return s
}

func (s *CreateContractAppsTermsExtractEaskResponseBodyResult) SetRequestId(v string) *CreateContractAppsTermsExtractEaskResponseBodyResult {
	s.RequestId = &v
	return s
}

type CreateContractAppsTermsExtractEaskResponseBodyResultData struct {
	ExtractTaskId *string `json:"extractTaskId,omitempty" xml:"extractTaskId,omitempty"`
}

func (s CreateContractAppsTermsExtractEaskResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsTermsExtractEaskResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *CreateContractAppsTermsExtractEaskResponseBodyResultData) SetExtractTaskId(v string) *CreateContractAppsTermsExtractEaskResponseBodyResultData {
	s.ExtractTaskId = &v
	return s
}

type CreateContractAppsTermsExtractEaskResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateContractAppsTermsExtractEaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateContractAppsTermsExtractEaskResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateContractAppsTermsExtractEaskResponse) GoString() string {
	return s.String()
}

func (s *CreateContractAppsTermsExtractEaskResponse) SetHeaders(v map[string]*string) *CreateContractAppsTermsExtractEaskResponse {
	s.Headers = v
	return s
}

func (s *CreateContractAppsTermsExtractEaskResponse) SetStatusCode(v int32) *CreateContractAppsTermsExtractEaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateContractAppsTermsExtractEaskResponse) SetBody(v *CreateContractAppsTermsExtractEaskResponseBody) *CreateContractAppsTermsExtractEaskResponse {
	s.Body = v
	return s
}

type CreateContractCompareTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateContractCompareTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateContractCompareTaskHeaders) GoString() string {
	return s.String()
}

func (s *CreateContractCompareTaskHeaders) SetCommonHeaders(v map[string]*string) *CreateContractCompareTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateContractCompareTaskHeaders) SetXAcsDingtalkAccessToken(v string) *CreateContractCompareTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateContractCompareTaskRequest struct {
	ComparativeFile            *CreateContractCompareTaskRequestComparativeFile `json:"comparativeFile,omitempty" xml:"comparativeFile,omitempty" type:"Struct"`
	ComparativeFileDownloadUrl *string                                          `json:"comparativeFileDownloadUrl,omitempty" xml:"comparativeFileDownloadUrl,omitempty"`
	// This parameter is required.
	ComparativeFileName *string `json:"comparativeFileName,omitempty" xml:"comparativeFileName,omitempty"`
	// This parameter is required.
	FileSource *string `json:"fileSource,omitempty" xml:"fileSource,omitempty"`
	// This parameter is required.
	RequestId               *string                                       `json:"requestId,omitempty" xml:"requestId,omitempty"`
	StandardFile            *CreateContractCompareTaskRequestStandardFile `json:"standardFile,omitempty" xml:"standardFile,omitempty" type:"Struct"`
	StandardFileDownloadUrl *string                                       `json:"standardFileDownloadUrl,omitempty" xml:"standardFileDownloadUrl,omitempty"`
	// This parameter is required.
	StandardFileName *string `json:"standardFileName,omitempty" xml:"standardFileName,omitempty"`
}

func (s CreateContractCompareTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateContractCompareTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateContractCompareTaskRequest) SetComparativeFile(v *CreateContractCompareTaskRequestComparativeFile) *CreateContractCompareTaskRequest {
	s.ComparativeFile = v
	return s
}

func (s *CreateContractCompareTaskRequest) SetComparativeFileDownloadUrl(v string) *CreateContractCompareTaskRequest {
	s.ComparativeFileDownloadUrl = &v
	return s
}

func (s *CreateContractCompareTaskRequest) SetComparativeFileName(v string) *CreateContractCompareTaskRequest {
	s.ComparativeFileName = &v
	return s
}

func (s *CreateContractCompareTaskRequest) SetFileSource(v string) *CreateContractCompareTaskRequest {
	s.FileSource = &v
	return s
}

func (s *CreateContractCompareTaskRequest) SetRequestId(v string) *CreateContractCompareTaskRequest {
	s.RequestId = &v
	return s
}

func (s *CreateContractCompareTaskRequest) SetStandardFile(v *CreateContractCompareTaskRequestStandardFile) *CreateContractCompareTaskRequest {
	s.StandardFile = v
	return s
}

func (s *CreateContractCompareTaskRequest) SetStandardFileDownloadUrl(v string) *CreateContractCompareTaskRequest {
	s.StandardFileDownloadUrl = &v
	return s
}

func (s *CreateContractCompareTaskRequest) SetStandardFileName(v string) *CreateContractCompareTaskRequest {
	s.StandardFileName = &v
	return s
}

type CreateContractCompareTaskRequestComparativeFile struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s CreateContractCompareTaskRequestComparativeFile) String() string {
	return tea.Prettify(s)
}

func (s CreateContractCompareTaskRequestComparativeFile) GoString() string {
	return s.String()
}

func (s *CreateContractCompareTaskRequestComparativeFile) SetFileId(v string) *CreateContractCompareTaskRequestComparativeFile {
	s.FileId = &v
	return s
}

func (s *CreateContractCompareTaskRequestComparativeFile) SetFileName(v string) *CreateContractCompareTaskRequestComparativeFile {
	s.FileName = &v
	return s
}

func (s *CreateContractCompareTaskRequestComparativeFile) SetFileSize(v int64) *CreateContractCompareTaskRequestComparativeFile {
	s.FileSize = &v
	return s
}

func (s *CreateContractCompareTaskRequestComparativeFile) SetFileType(v string) *CreateContractCompareTaskRequestComparativeFile {
	s.FileType = &v
	return s
}

func (s *CreateContractCompareTaskRequestComparativeFile) SetSpaceId(v string) *CreateContractCompareTaskRequestComparativeFile {
	s.SpaceId = &v
	return s
}

type CreateContractCompareTaskRequestStandardFile struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s CreateContractCompareTaskRequestStandardFile) String() string {
	return tea.Prettify(s)
}

func (s CreateContractCompareTaskRequestStandardFile) GoString() string {
	return s.String()
}

func (s *CreateContractCompareTaskRequestStandardFile) SetFileId(v string) *CreateContractCompareTaskRequestStandardFile {
	s.FileId = &v
	return s
}

func (s *CreateContractCompareTaskRequestStandardFile) SetFileName(v string) *CreateContractCompareTaskRequestStandardFile {
	s.FileName = &v
	return s
}

func (s *CreateContractCompareTaskRequestStandardFile) SetFileSize(v int64) *CreateContractCompareTaskRequestStandardFile {
	s.FileSize = &v
	return s
}

func (s *CreateContractCompareTaskRequestStandardFile) SetFileType(v string) *CreateContractCompareTaskRequestStandardFile {
	s.FileType = &v
	return s
}

func (s *CreateContractCompareTaskRequestStandardFile) SetSpaceId(v string) *CreateContractCompareTaskRequestStandardFile {
	s.SpaceId = &v
	return s
}

type CreateContractCompareTaskResponseBody struct {
	Result  *CreateContractCompareTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                        `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateContractCompareTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateContractCompareTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateContractCompareTaskResponseBody) SetResult(v *CreateContractCompareTaskResponseBodyResult) *CreateContractCompareTaskResponseBody {
	s.Result = v
	return s
}

func (s *CreateContractCompareTaskResponseBody) SetSuccess(v bool) *CreateContractCompareTaskResponseBody {
	s.Success = &v
	return s
}

type CreateContractCompareTaskResponseBodyResult struct {
	Data      *CreateContractCompareTaskResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                          `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateContractCompareTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateContractCompareTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateContractCompareTaskResponseBodyResult) SetData(v *CreateContractCompareTaskResponseBodyResultData) *CreateContractCompareTaskResponseBodyResult {
	s.Data = v
	return s
}

func (s *CreateContractCompareTaskResponseBodyResult) SetRequestId(v string) *CreateContractCompareTaskResponseBodyResult {
	s.RequestId = &v
	return s
}

type CreateContractCompareTaskResponseBodyResultData struct {
	CompareTaskId *string `json:"compareTaskId,omitempty" xml:"compareTaskId,omitempty"`
}

func (s CreateContractCompareTaskResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s CreateContractCompareTaskResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *CreateContractCompareTaskResponseBodyResultData) SetCompareTaskId(v string) *CreateContractCompareTaskResponseBodyResultData {
	s.CompareTaskId = &v
	return s
}

type CreateContractCompareTaskResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateContractCompareTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateContractCompareTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateContractCompareTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateContractCompareTaskResponse) SetHeaders(v map[string]*string) *CreateContractCompareTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateContractCompareTaskResponse) SetStatusCode(v int32) *CreateContractCompareTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateContractCompareTaskResponse) SetBody(v *CreateContractCompareTaskResponseBody) *CreateContractCompareTaskResponse {
	s.Body = v
	return s
}

type CreateContractExtractTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateContractExtractTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateContractExtractTaskHeaders) GoString() string {
	return s.String()
}

func (s *CreateContractExtractTaskHeaders) SetCommonHeaders(v map[string]*string) *CreateContractExtractTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateContractExtractTaskHeaders) SetXAcsDingtalkAccessToken(v string) *CreateContractExtractTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateContractExtractTaskRequest struct {
	// if can be null:
	// false
	ContractFile            *CreateContractExtractTaskRequestContractFile `json:"contractFile,omitempty" xml:"contractFile,omitempty" type:"Struct"`
	ContractFileDownloadUrl *string                                       `json:"contractFileDownloadUrl,omitempty" xml:"contractFileDownloadUrl,omitempty"`
	// This parameter is required.
	ContractFileName *string `json:"contractFileName,omitempty" xml:"contractFileName,omitempty"`
	// This parameter is required.
	ExtractKeys []*string `json:"extractKeys,omitempty" xml:"extractKeys,omitempty" type:"Repeated"`
	// This parameter is required.
	FileSource *string `json:"fileSource,omitempty" xml:"fileSource,omitempty"`
	// This parameter is required.
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateContractExtractTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateContractExtractTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateContractExtractTaskRequest) SetContractFile(v *CreateContractExtractTaskRequestContractFile) *CreateContractExtractTaskRequest {
	s.ContractFile = v
	return s
}

func (s *CreateContractExtractTaskRequest) SetContractFileDownloadUrl(v string) *CreateContractExtractTaskRequest {
	s.ContractFileDownloadUrl = &v
	return s
}

func (s *CreateContractExtractTaskRequest) SetContractFileName(v string) *CreateContractExtractTaskRequest {
	s.ContractFileName = &v
	return s
}

func (s *CreateContractExtractTaskRequest) SetExtractKeys(v []*string) *CreateContractExtractTaskRequest {
	s.ExtractKeys = v
	return s
}

func (s *CreateContractExtractTaskRequest) SetFileSource(v string) *CreateContractExtractTaskRequest {
	s.FileSource = &v
	return s
}

func (s *CreateContractExtractTaskRequest) SetRequestId(v string) *CreateContractExtractTaskRequest {
	s.RequestId = &v
	return s
}

type CreateContractExtractTaskRequestContractFile struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s CreateContractExtractTaskRequestContractFile) String() string {
	return tea.Prettify(s)
}

func (s CreateContractExtractTaskRequestContractFile) GoString() string {
	return s.String()
}

func (s *CreateContractExtractTaskRequestContractFile) SetFileId(v string) *CreateContractExtractTaskRequestContractFile {
	s.FileId = &v
	return s
}

func (s *CreateContractExtractTaskRequestContractFile) SetFileName(v string) *CreateContractExtractTaskRequestContractFile {
	s.FileName = &v
	return s
}

func (s *CreateContractExtractTaskRequestContractFile) SetFileSize(v int64) *CreateContractExtractTaskRequestContractFile {
	s.FileSize = &v
	return s
}

func (s *CreateContractExtractTaskRequestContractFile) SetFileType(v string) *CreateContractExtractTaskRequestContractFile {
	s.FileType = &v
	return s
}

func (s *CreateContractExtractTaskRequestContractFile) SetSpaceId(v string) *CreateContractExtractTaskRequestContractFile {
	s.SpaceId = &v
	return s
}

type CreateContractExtractTaskResponseBody struct {
	Result  *CreateContractExtractTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                        `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateContractExtractTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateContractExtractTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateContractExtractTaskResponseBody) SetResult(v *CreateContractExtractTaskResponseBodyResult) *CreateContractExtractTaskResponseBody {
	s.Result = v
	return s
}

func (s *CreateContractExtractTaskResponseBody) SetSuccess(v bool) *CreateContractExtractTaskResponseBody {
	s.Success = &v
	return s
}

type CreateContractExtractTaskResponseBodyResult struct {
	Data      *CreateContractExtractTaskResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                          `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateContractExtractTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateContractExtractTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateContractExtractTaskResponseBodyResult) SetData(v *CreateContractExtractTaskResponseBodyResultData) *CreateContractExtractTaskResponseBodyResult {
	s.Data = v
	return s
}

func (s *CreateContractExtractTaskResponseBodyResult) SetRequestId(v string) *CreateContractExtractTaskResponseBodyResult {
	s.RequestId = &v
	return s
}

type CreateContractExtractTaskResponseBodyResultData struct {
	ExtractTaskId *string `json:"extractTaskId,omitempty" xml:"extractTaskId,omitempty"`
}

func (s CreateContractExtractTaskResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s CreateContractExtractTaskResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *CreateContractExtractTaskResponseBodyResultData) SetExtractTaskId(v string) *CreateContractExtractTaskResponseBodyResultData {
	s.ExtractTaskId = &v
	return s
}

type CreateContractExtractTaskResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateContractExtractTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateContractExtractTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateContractExtractTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateContractExtractTaskResponse) SetHeaders(v map[string]*string) *CreateContractExtractTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateContractExtractTaskResponse) SetStatusCode(v int32) *CreateContractExtractTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateContractExtractTaskResponse) SetBody(v *CreateContractExtractTaskResponseBody) *CreateContractExtractTaskResponse {
	s.Body = v
	return s
}

type CreateContractReviewHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateContractReviewHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewHeaders) GoString() string {
	return s.String()
}

func (s *CreateContractReviewHeaders) SetCommonHeaders(v map[string]*string) *CreateContractReviewHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateContractReviewHeaders) SetXAcsDingtalkAccessToken(v string) *CreateContractReviewHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateContractReviewRequest struct {
	CompanyList       []*string                            `json:"companyList,omitempty" xml:"companyList,omitempty" type:"Repeated"`
	CustomReviewRules *string                              `json:"customReviewRules,omitempty" xml:"customReviewRules,omitempty"`
	FileInfo          *CreateContractReviewRequestFileInfo `json:"fileInfo,omitempty" xml:"fileInfo,omitempty" type:"Struct"`
	OriginatorUserId  *string                              `json:"originatorUserId,omitempty" xml:"originatorUserId,omitempty"`
	ReviewPosition    *string                              `json:"reviewPosition,omitempty" xml:"reviewPosition,omitempty"`
	ReviewResultType  *string                              `json:"reviewResultType,omitempty" xml:"reviewResultType,omitempty"`
	ReviewType        *string                              `json:"reviewType,omitempty" xml:"reviewType,omitempty"`
}

func (s CreateContractReviewRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewRequest) GoString() string {
	return s.String()
}

func (s *CreateContractReviewRequest) SetCompanyList(v []*string) *CreateContractReviewRequest {
	s.CompanyList = v
	return s
}

func (s *CreateContractReviewRequest) SetCustomReviewRules(v string) *CreateContractReviewRequest {
	s.CustomReviewRules = &v
	return s
}

func (s *CreateContractReviewRequest) SetFileInfo(v *CreateContractReviewRequestFileInfo) *CreateContractReviewRequest {
	s.FileInfo = v
	return s
}

func (s *CreateContractReviewRequest) SetOriginatorUserId(v string) *CreateContractReviewRequest {
	s.OriginatorUserId = &v
	return s
}

func (s *CreateContractReviewRequest) SetReviewPosition(v string) *CreateContractReviewRequest {
	s.ReviewPosition = &v
	return s
}

func (s *CreateContractReviewRequest) SetReviewResultType(v string) *CreateContractReviewRequest {
	s.ReviewResultType = &v
	return s
}

func (s *CreateContractReviewRequest) SetReviewType(v string) *CreateContractReviewRequest {
	s.ReviewType = &v
	return s
}

type CreateContractReviewRequestFileInfo struct {
	// This parameter is required.
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *string `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	// This parameter is required.
	SpaceId *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
	Url     *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s CreateContractReviewRequestFileInfo) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewRequestFileInfo) GoString() string {
	return s.String()
}

func (s *CreateContractReviewRequestFileInfo) SetFileId(v string) *CreateContractReviewRequestFileInfo {
	s.FileId = &v
	return s
}

func (s *CreateContractReviewRequestFileInfo) SetFileName(v string) *CreateContractReviewRequestFileInfo {
	s.FileName = &v
	return s
}

func (s *CreateContractReviewRequestFileInfo) SetFileSize(v string) *CreateContractReviewRequestFileInfo {
	s.FileSize = &v
	return s
}

func (s *CreateContractReviewRequestFileInfo) SetFileType(v string) *CreateContractReviewRequestFileInfo {
	s.FileType = &v
	return s
}

func (s *CreateContractReviewRequestFileInfo) SetSpaceId(v string) *CreateContractReviewRequestFileInfo {
	s.SpaceId = &v
	return s
}

func (s *CreateContractReviewRequestFileInfo) SetUrl(v string) *CreateContractReviewRequestFileInfo {
	s.Url = &v
	return s
}

type CreateContractReviewResponseBody struct {
	Result  *CreateContractReviewResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                   `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateContractReviewResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewResponseBody) GoString() string {
	return s.String()
}

func (s *CreateContractReviewResponseBody) SetResult(v *CreateContractReviewResponseBodyResult) *CreateContractReviewResponseBody {
	s.Result = v
	return s
}

func (s *CreateContractReviewResponseBody) SetSuccess(v bool) *CreateContractReviewResponseBody {
	s.Success = &v
	return s
}

type CreateContractReviewResponseBodyResult struct {
	PlanFinishTime *int64  `json:"planFinishTime,omitempty" xml:"planFinishTime,omitempty"`
	ReviewType     *string `json:"reviewType,omitempty" xml:"reviewType,omitempty"`
	TaskId         *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s CreateContractReviewResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateContractReviewResponseBodyResult) SetPlanFinishTime(v int64) *CreateContractReviewResponseBodyResult {
	s.PlanFinishTime = &v
	return s
}

func (s *CreateContractReviewResponseBodyResult) SetReviewType(v string) *CreateContractReviewResponseBodyResult {
	s.ReviewType = &v
	return s
}

func (s *CreateContractReviewResponseBodyResult) SetTaskId(v string) *CreateContractReviewResponseBodyResult {
	s.TaskId = &v
	return s
}

type CreateContractReviewResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateContractReviewResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateContractReviewResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewResponse) GoString() string {
	return s.String()
}

func (s *CreateContractReviewResponse) SetHeaders(v map[string]*string) *CreateContractReviewResponse {
	s.Headers = v
	return s
}

func (s *CreateContractReviewResponse) SetStatusCode(v int32) *CreateContractReviewResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateContractReviewResponse) SetBody(v *CreateContractReviewResponseBody) *CreateContractReviewResponse {
	s.Body = v
	return s
}

type CreateContractReviewTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateContractReviewTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewTaskHeaders) GoString() string {
	return s.String()
}

func (s *CreateContractReviewTaskHeaders) SetCommonHeaders(v map[string]*string) *CreateContractReviewTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateContractReviewTaskHeaders) SetXAcsDingtalkAccessToken(v string) *CreateContractReviewTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateContractReviewTaskRequest struct {
	// if can be null:
	// false
	ContractFile            *CreateContractReviewTaskRequestContractFile `json:"contractFile,omitempty" xml:"contractFile,omitempty" type:"Struct"`
	ContractFileDownloadUrl *string                                      `json:"contractFileDownloadUrl,omitempty" xml:"contractFileDownloadUrl,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 采购合同.doc
	ContractFileName *string `json:"contractFileName,omitempty" xml:"contractFileName,omitempty"`
	// This parameter is required.
	FileSource *string `json:"fileSource,omitempty" xml:"fileSource,omitempty"`
	// This parameter is required.
	RequestId         *string                                             `json:"requestId,omitempty" xml:"requestId,omitempty"`
	ReviewCustomRules []*CreateContractReviewTaskRequestReviewCustomRules `json:"reviewCustomRules,omitempty" xml:"reviewCustomRules,omitempty" type:"Repeated"`
	// example:
	//
	// model
	RuleType *string `json:"ruleType,omitempty" xml:"ruleType,omitempty"`
	// example:
	//
	// 0
	Standpoint *string `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s CreateContractReviewTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateContractReviewTaskRequest) SetContractFile(v *CreateContractReviewTaskRequestContractFile) *CreateContractReviewTaskRequest {
	s.ContractFile = v
	return s
}

func (s *CreateContractReviewTaskRequest) SetContractFileDownloadUrl(v string) *CreateContractReviewTaskRequest {
	s.ContractFileDownloadUrl = &v
	return s
}

func (s *CreateContractReviewTaskRequest) SetContractFileName(v string) *CreateContractReviewTaskRequest {
	s.ContractFileName = &v
	return s
}

func (s *CreateContractReviewTaskRequest) SetFileSource(v string) *CreateContractReviewTaskRequest {
	s.FileSource = &v
	return s
}

func (s *CreateContractReviewTaskRequest) SetRequestId(v string) *CreateContractReviewTaskRequest {
	s.RequestId = &v
	return s
}

func (s *CreateContractReviewTaskRequest) SetReviewCustomRules(v []*CreateContractReviewTaskRequestReviewCustomRules) *CreateContractReviewTaskRequest {
	s.ReviewCustomRules = v
	return s
}

func (s *CreateContractReviewTaskRequest) SetRuleType(v string) *CreateContractReviewTaskRequest {
	s.RuleType = &v
	return s
}

func (s *CreateContractReviewTaskRequest) SetStandpoint(v string) *CreateContractReviewTaskRequest {
	s.Standpoint = &v
	return s
}

type CreateContractReviewTaskRequestContractFile struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s CreateContractReviewTaskRequestContractFile) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewTaskRequestContractFile) GoString() string {
	return s.String()
}

func (s *CreateContractReviewTaskRequestContractFile) SetFileId(v string) *CreateContractReviewTaskRequestContractFile {
	s.FileId = &v
	return s
}

func (s *CreateContractReviewTaskRequestContractFile) SetFileName(v string) *CreateContractReviewTaskRequestContractFile {
	s.FileName = &v
	return s
}

func (s *CreateContractReviewTaskRequestContractFile) SetFileSize(v int64) *CreateContractReviewTaskRequestContractFile {
	s.FileSize = &v
	return s
}

func (s *CreateContractReviewTaskRequestContractFile) SetFileType(v string) *CreateContractReviewTaskRequestContractFile {
	s.FileType = &v
	return s
}

func (s *CreateContractReviewTaskRequestContractFile) SetSpaceId(v string) *CreateContractReviewTaskRequestContractFile {
	s.SpaceId = &v
	return s
}

type CreateContractReviewTaskRequestReviewCustomRules struct {
	// example:
	//
	// high
	RiskLevel *string `json:"riskLevel,omitempty" xml:"riskLevel,omitempty"`
	// example:
	//
	// 审查合同金额大小，不得低于1000元
	RuleDesc *string `json:"ruleDesc,omitempty" xml:"ruleDesc,omitempty"`
	// example:
	//
	// 1.1
	RuleSequence *string `json:"ruleSequence,omitempty" xml:"ruleSequence,omitempty"`
	// example:
	//
	// 金额相关规则
	RuleTag *string `json:"ruleTag,omitempty" xml:"ruleTag,omitempty"`
	// example:
	//
	// 合同金额校验
	RuleTitle *string `json:"ruleTitle,omitempty" xml:"ruleTitle,omitempty"`
}

func (s CreateContractReviewTaskRequestReviewCustomRules) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewTaskRequestReviewCustomRules) GoString() string {
	return s.String()
}

func (s *CreateContractReviewTaskRequestReviewCustomRules) SetRiskLevel(v string) *CreateContractReviewTaskRequestReviewCustomRules {
	s.RiskLevel = &v
	return s
}

func (s *CreateContractReviewTaskRequestReviewCustomRules) SetRuleDesc(v string) *CreateContractReviewTaskRequestReviewCustomRules {
	s.RuleDesc = &v
	return s
}

func (s *CreateContractReviewTaskRequestReviewCustomRules) SetRuleSequence(v string) *CreateContractReviewTaskRequestReviewCustomRules {
	s.RuleSequence = &v
	return s
}

func (s *CreateContractReviewTaskRequestReviewCustomRules) SetRuleTag(v string) *CreateContractReviewTaskRequestReviewCustomRules {
	s.RuleTag = &v
	return s
}

func (s *CreateContractReviewTaskRequestReviewCustomRules) SetRuleTitle(v string) *CreateContractReviewTaskRequestReviewCustomRules {
	s.RuleTitle = &v
	return s
}

type CreateContractReviewTaskResponseBody struct {
	Result  *CreateContractReviewTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                       `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateContractReviewTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateContractReviewTaskResponseBody) SetResult(v *CreateContractReviewTaskResponseBodyResult) *CreateContractReviewTaskResponseBody {
	s.Result = v
	return s
}

func (s *CreateContractReviewTaskResponseBody) SetSuccess(v bool) *CreateContractReviewTaskResponseBody {
	s.Success = &v
	return s
}

type CreateContractReviewTaskResponseBodyResult struct {
	Data      *CreateContractReviewTaskResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                         `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateContractReviewTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateContractReviewTaskResponseBodyResult) SetData(v *CreateContractReviewTaskResponseBodyResultData) *CreateContractReviewTaskResponseBodyResult {
	s.Data = v
	return s
}

func (s *CreateContractReviewTaskResponseBodyResult) SetRequestId(v string) *CreateContractReviewTaskResponseBodyResult {
	s.RequestId = &v
	return s
}

type CreateContractReviewTaskResponseBodyResultData struct {
	ReviewTaskId *string `json:"reviewTaskId,omitempty" xml:"reviewTaskId,omitempty"`
}

func (s CreateContractReviewTaskResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewTaskResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *CreateContractReviewTaskResponseBodyResultData) SetReviewTaskId(v string) *CreateContractReviewTaskResponseBodyResultData {
	s.ReviewTaskId = &v
	return s
}

type CreateContractReviewTaskResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateContractReviewTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateContractReviewTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateContractReviewTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateContractReviewTaskResponse) SetHeaders(v map[string]*string) *CreateContractReviewTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateContractReviewTaskResponse) SetStatusCode(v int32) *CreateContractReviewTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateContractReviewTaskResponse) SetBody(v *CreateContractReviewTaskResponseBody) *CreateContractReviewTaskResponse {
	s.Body = v
	return s
}

type CreateReviewChecklistHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateReviewChecklistHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateReviewChecklistHeaders) GoString() string {
	return s.String()
}

func (s *CreateReviewChecklistHeaders) SetCommonHeaders(v map[string]*string) *CreateReviewChecklistHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateReviewChecklistHeaders) SetXAcsDingtalkAccessToken(v string) *CreateReviewChecklistHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateReviewChecklistRequest struct {
	CorpId *string                              `json:"corp_id,omitempty" xml:"corp_id,omitempty"`
	Name   *string                              `json:"name,omitempty" xml:"name,omitempty"`
	Rules  []*CreateReviewChecklistRequestRules `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
}

func (s CreateReviewChecklistRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateReviewChecklistRequest) GoString() string {
	return s.String()
}

func (s *CreateReviewChecklistRequest) SetCorpId(v string) *CreateReviewChecklistRequest {
	s.CorpId = &v
	return s
}

func (s *CreateReviewChecklistRequest) SetName(v string) *CreateReviewChecklistRequest {
	s.Name = &v
	return s
}

func (s *CreateReviewChecklistRequest) SetRules(v []*CreateReviewChecklistRequestRules) *CreateReviewChecklistRequest {
	s.Rules = v
	return s
}

type CreateReviewChecklistRequestRules struct {
	Custom      *bool                                     `json:"custom,omitempty" xml:"custom,omitempty"`
	Description *string                                   `json:"description,omitempty" xml:"description,omitempty"`
	Id          *string                                   `json:"id,omitempty" xml:"id,omitempty"`
	Items       []*CreateReviewChecklistRequestRulesItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	Name        *string                                   `json:"name,omitempty" xml:"name,omitempty"`
	RiskLevel   *string                                   `json:"risk_level,omitempty" xml:"risk_level,omitempty"`
	Standpoint  *string                                   `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s CreateReviewChecklistRequestRules) String() string {
	return tea.Prettify(s)
}

func (s CreateReviewChecklistRequestRules) GoString() string {
	return s.String()
}

func (s *CreateReviewChecklistRequestRules) SetCustom(v bool) *CreateReviewChecklistRequestRules {
	s.Custom = &v
	return s
}

func (s *CreateReviewChecklistRequestRules) SetDescription(v string) *CreateReviewChecklistRequestRules {
	s.Description = &v
	return s
}

func (s *CreateReviewChecklistRequestRules) SetId(v string) *CreateReviewChecklistRequestRules {
	s.Id = &v
	return s
}

func (s *CreateReviewChecklistRequestRules) SetItems(v []*CreateReviewChecklistRequestRulesItems) *CreateReviewChecklistRequestRules {
	s.Items = v
	return s
}

func (s *CreateReviewChecklistRequestRules) SetName(v string) *CreateReviewChecklistRequestRules {
	s.Name = &v
	return s
}

func (s *CreateReviewChecklistRequestRules) SetRiskLevel(v string) *CreateReviewChecklistRequestRules {
	s.RiskLevel = &v
	return s
}

func (s *CreateReviewChecklistRequestRules) SetStandpoint(v string) *CreateReviewChecklistRequestRules {
	s.Standpoint = &v
	return s
}

type CreateReviewChecklistRequestRulesItems struct {
	Criteria *string `json:"criteria,omitempty" xml:"criteria,omitempty"`
	Enabled  *bool   `json:"enabled,omitempty" xml:"enabled,omitempty"`
	Id       *string `json:"id,omitempty" xml:"id,omitempty"`
	Name     *string `json:"name,omitempty" xml:"name,omitempty"`
	Severity *string `json:"severity,omitempty" xml:"severity,omitempty"`
}

func (s CreateReviewChecklistRequestRulesItems) String() string {
	return tea.Prettify(s)
}

func (s CreateReviewChecklistRequestRulesItems) GoString() string {
	return s.String()
}

func (s *CreateReviewChecklistRequestRulesItems) SetCriteria(v string) *CreateReviewChecklistRequestRulesItems {
	s.Criteria = &v
	return s
}

func (s *CreateReviewChecklistRequestRulesItems) SetEnabled(v bool) *CreateReviewChecklistRequestRulesItems {
	s.Enabled = &v
	return s
}

func (s *CreateReviewChecklistRequestRulesItems) SetId(v string) *CreateReviewChecklistRequestRulesItems {
	s.Id = &v
	return s
}

func (s *CreateReviewChecklistRequestRulesItems) SetName(v string) *CreateReviewChecklistRequestRulesItems {
	s.Name = &v
	return s
}

func (s *CreateReviewChecklistRequestRulesItems) SetSeverity(v string) *CreateReviewChecklistRequestRulesItems {
	s.Severity = &v
	return s
}

type CreateReviewChecklistShrinkRequest struct {
	CorpId      *string `json:"corp_id,omitempty" xml:"corp_id,omitempty"`
	Name        *string `json:"name,omitempty" xml:"name,omitempty"`
	RulesShrink *string `json:"rules,omitempty" xml:"rules,omitempty"`
}

func (s CreateReviewChecklistShrinkRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateReviewChecklistShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateReviewChecklistShrinkRequest) SetCorpId(v string) *CreateReviewChecklistShrinkRequest {
	s.CorpId = &v
	return s
}

func (s *CreateReviewChecklistShrinkRequest) SetName(v string) *CreateReviewChecklistShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateReviewChecklistShrinkRequest) SetRulesShrink(v string) *CreateReviewChecklistShrinkRequest {
	s.RulesShrink = &v
	return s
}

type CreateReviewChecklistResponseBody struct {
	Data *CreateReviewChecklistResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
}

func (s CreateReviewChecklistResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateReviewChecklistResponseBody) GoString() string {
	return s.String()
}

func (s *CreateReviewChecklistResponseBody) SetData(v *CreateReviewChecklistResponseBodyData) *CreateReviewChecklistResponseBody {
	s.Data = v
	return s
}

type CreateReviewChecklistResponseBodyData struct {
	Checklist *CreateReviewChecklistResponseBodyDataChecklist `json:"checklist,omitempty" xml:"checklist,omitempty" type:"Struct"`
}

func (s CreateReviewChecklistResponseBodyData) String() string {
	return tea.Prettify(s)
}

func (s CreateReviewChecklistResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateReviewChecklistResponseBodyData) SetChecklist(v *CreateReviewChecklistResponseBodyDataChecklist) *CreateReviewChecklistResponseBodyData {
	s.Checklist = v
	return s
}

type CreateReviewChecklistResponseBodyDataChecklist struct {
	CreatedAt *string                                                `json:"created_at,omitempty" xml:"created_at,omitempty"`
	Id        *string                                                `json:"id,omitempty" xml:"id,omitempty"`
	Name      *string                                                `json:"name,omitempty" xml:"name,omitempty"`
	Rules     []*CreateReviewChecklistResponseBodyDataChecklistRules `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
	UpdatedAt *string                                                `json:"updated_at,omitempty" xml:"updated_at,omitempty"`
	Version   *int64                                                 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s CreateReviewChecklistResponseBodyDataChecklist) String() string {
	return tea.Prettify(s)
}

func (s CreateReviewChecklistResponseBodyDataChecklist) GoString() string {
	return s.String()
}

func (s *CreateReviewChecklistResponseBodyDataChecklist) SetCreatedAt(v string) *CreateReviewChecklistResponseBodyDataChecklist {
	s.CreatedAt = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklist) SetId(v string) *CreateReviewChecklistResponseBodyDataChecklist {
	s.Id = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklist) SetName(v string) *CreateReviewChecklistResponseBodyDataChecklist {
	s.Name = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklist) SetRules(v []*CreateReviewChecklistResponseBodyDataChecklistRules) *CreateReviewChecklistResponseBodyDataChecklist {
	s.Rules = v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklist) SetUpdatedAt(v string) *CreateReviewChecklistResponseBodyDataChecklist {
	s.UpdatedAt = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklist) SetVersion(v int64) *CreateReviewChecklistResponseBodyDataChecklist {
	s.Version = &v
	return s
}

type CreateReviewChecklistResponseBodyDataChecklistRules struct {
	Custom      *bool                                                       `json:"custom,omitempty" xml:"custom,omitempty"`
	Description *string                                                     `json:"description,omitempty" xml:"description,omitempty"`
	Id          *string                                                     `json:"id,omitempty" xml:"id,omitempty"`
	Items       []*CreateReviewChecklistResponseBodyDataChecklistRulesItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	Name        *string                                                     `json:"name,omitempty" xml:"name,omitempty"`
	RiskLevel   *string                                                     `json:"risk_level,omitempty" xml:"risk_level,omitempty"`
	Standpoint  *string                                                     `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s CreateReviewChecklistResponseBodyDataChecklistRules) String() string {
	return tea.Prettify(s)
}

func (s CreateReviewChecklistResponseBodyDataChecklistRules) GoString() string {
	return s.String()
}

func (s *CreateReviewChecklistResponseBodyDataChecklistRules) SetCustom(v bool) *CreateReviewChecklistResponseBodyDataChecklistRules {
	s.Custom = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklistRules) SetDescription(v string) *CreateReviewChecklistResponseBodyDataChecklistRules {
	s.Description = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklistRules) SetId(v string) *CreateReviewChecklistResponseBodyDataChecklistRules {
	s.Id = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklistRules) SetItems(v []*CreateReviewChecklistResponseBodyDataChecklistRulesItems) *CreateReviewChecklistResponseBodyDataChecklistRules {
	s.Items = v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklistRules) SetName(v string) *CreateReviewChecklistResponseBodyDataChecklistRules {
	s.Name = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklistRules) SetRiskLevel(v string) *CreateReviewChecklistResponseBodyDataChecklistRules {
	s.RiskLevel = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklistRules) SetStandpoint(v string) *CreateReviewChecklistResponseBodyDataChecklistRules {
	s.Standpoint = &v
	return s
}

type CreateReviewChecklistResponseBodyDataChecklistRulesItems struct {
	Criteria *string `json:"criteria,omitempty" xml:"criteria,omitempty"`
	Enabled  *bool   `json:"enabled,omitempty" xml:"enabled,omitempty"`
	Id       *string `json:"id,omitempty" xml:"id,omitempty"`
	Name     *string `json:"name,omitempty" xml:"name,omitempty"`
	Severity *string `json:"severity,omitempty" xml:"severity,omitempty"`
}

func (s CreateReviewChecklistResponseBodyDataChecklistRulesItems) String() string {
	return tea.Prettify(s)
}

func (s CreateReviewChecklistResponseBodyDataChecklistRulesItems) GoString() string {
	return s.String()
}

func (s *CreateReviewChecklistResponseBodyDataChecklistRulesItems) SetCriteria(v string) *CreateReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Criteria = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklistRulesItems) SetEnabled(v bool) *CreateReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Enabled = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklistRulesItems) SetId(v string) *CreateReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Id = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklistRulesItems) SetName(v string) *CreateReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Name = &v
	return s
}

func (s *CreateReviewChecklistResponseBodyDataChecklistRulesItems) SetSeverity(v string) *CreateReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Severity = &v
	return s
}

type CreateReviewChecklistResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateReviewChecklistResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateReviewChecklistResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateReviewChecklistResponse) GoString() string {
	return s.String()
}

func (s *CreateReviewChecklistResponse) SetHeaders(v map[string]*string) *CreateReviewChecklistResponse {
	s.Headers = v
	return s
}

func (s *CreateReviewChecklistResponse) SetStatusCode(v int32) *CreateReviewChecklistResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateReviewChecklistResponse) SetBody(v *CreateReviewChecklistResponseBody) *CreateReviewChecklistResponse {
	s.Body = v
	return s
}

type CreateSignFlowHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateSignFlowHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowHeaders) GoString() string {
	return s.String()
}

func (s *CreateSignFlowHeaders) SetCommonHeaders(v map[string]*string) *CreateSignFlowHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateSignFlowHeaders) SetXAcsDingtalkAccessToken(v string) *CreateSignFlowHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateSignFlowRequest struct {
	BizFlowId         *string                                 `json:"bizFlowId,omitempty" xml:"bizFlowId,omitempty"`
	RequestId         *string                                 `json:"requestId,omitempty" xml:"requestId,omitempty"`
	SignDocs          []*CreateSignFlowRequestSignDocs        `json:"signDocs,omitempty" xml:"signDocs,omitempty" type:"Repeated"`
	SignFlowConfig    *CreateSignFlowRequestSignFlowConfig    `json:"signFlowConfig,omitempty" xml:"signFlowConfig,omitempty" type:"Struct"`
	SignFlowInitiator *CreateSignFlowRequestSignFlowInitiator `json:"signFlowInitiator,omitempty" xml:"signFlowInitiator,omitempty" type:"Struct"`
	Signers           []*CreateSignFlowRequestSigners         `json:"signers,omitempty" xml:"signers,omitempty" type:"Repeated"`
}

func (s CreateSignFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowRequest) GoString() string {
	return s.String()
}

func (s *CreateSignFlowRequest) SetBizFlowId(v string) *CreateSignFlowRequest {
	s.BizFlowId = &v
	return s
}

func (s *CreateSignFlowRequest) SetRequestId(v string) *CreateSignFlowRequest {
	s.RequestId = &v
	return s
}

func (s *CreateSignFlowRequest) SetSignDocs(v []*CreateSignFlowRequestSignDocs) *CreateSignFlowRequest {
	s.SignDocs = v
	return s
}

func (s *CreateSignFlowRequest) SetSignFlowConfig(v *CreateSignFlowRequestSignFlowConfig) *CreateSignFlowRequest {
	s.SignFlowConfig = v
	return s
}

func (s *CreateSignFlowRequest) SetSignFlowInitiator(v *CreateSignFlowRequestSignFlowInitiator) *CreateSignFlowRequest {
	s.SignFlowInitiator = v
	return s
}

func (s *CreateSignFlowRequest) SetSigners(v []*CreateSignFlowRequestSigners) *CreateSignFlowRequest {
	s.Signers = v
	return s
}

type CreateSignFlowRequestSignDocs struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *int64  `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s CreateSignFlowRequestSignDocs) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowRequestSignDocs) GoString() string {
	return s.String()
}

func (s *CreateSignFlowRequestSignDocs) SetFileId(v string) *CreateSignFlowRequestSignDocs {
	s.FileId = &v
	return s
}

func (s *CreateSignFlowRequestSignDocs) SetFileName(v string) *CreateSignFlowRequestSignDocs {
	s.FileName = &v
	return s
}

func (s *CreateSignFlowRequestSignDocs) SetFileSize(v int64) *CreateSignFlowRequestSignDocs {
	s.FileSize = &v
	return s
}

func (s *CreateSignFlowRequestSignDocs) SetFileType(v string) *CreateSignFlowRequestSignDocs {
	s.FileType = &v
	return s
}

func (s *CreateSignFlowRequestSignDocs) SetSpaceId(v int64) *CreateSignFlowRequestSignDocs {
	s.SpaceId = &v
	return s
}

type CreateSignFlowRequestSignFlowConfig struct {
	AutoStart     *bool   `json:"autoStart,omitempty" xml:"autoStart,omitempty"`
	IsOrderedSign *bool   `json:"isOrderedSign,omitempty" xml:"isOrderedSign,omitempty"`
	SignFlowName  *string `json:"signFlowName,omitempty" xml:"signFlowName,omitempty"`
}

func (s CreateSignFlowRequestSignFlowConfig) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowRequestSignFlowConfig) GoString() string {
	return s.String()
}

func (s *CreateSignFlowRequestSignFlowConfig) SetAutoStart(v bool) *CreateSignFlowRequestSignFlowConfig {
	s.AutoStart = &v
	return s
}

func (s *CreateSignFlowRequestSignFlowConfig) SetIsOrderedSign(v bool) *CreateSignFlowRequestSignFlowConfig {
	s.IsOrderedSign = &v
	return s
}

func (s *CreateSignFlowRequestSignFlowConfig) SetSignFlowName(v string) *CreateSignFlowRequestSignFlowConfig {
	s.SignFlowName = &v
	return s
}

type CreateSignFlowRequestSignFlowInitiator struct {
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	OrgName   *string `json:"orgName,omitempty" xml:"orgName,omitempty"`
	UserId    *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s CreateSignFlowRequestSignFlowInitiator) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowRequestSignFlowInitiator) GoString() string {
	return s.String()
}

func (s *CreateSignFlowRequestSignFlowInitiator) SetCompanyId(v string) *CreateSignFlowRequestSignFlowInitiator {
	s.CompanyId = &v
	return s
}

func (s *CreateSignFlowRequestSignFlowInitiator) SetOrgName(v string) *CreateSignFlowRequestSignFlowInitiator {
	s.OrgName = &v
	return s
}

func (s *CreateSignFlowRequestSignFlowInitiator) SetUserId(v string) *CreateSignFlowRequestSignFlowInitiator {
	s.UserId = &v
	return s
}

type CreateSignFlowRequestSigners struct {
	BizTaskId           *string                                            `json:"bizTaskId,omitempty" xml:"bizTaskId,omitempty"`
	OrgInfo             *CreateSignFlowRequestSignersOrgInfo               `json:"orgInfo,omitempty" xml:"orgInfo,omitempty" type:"Struct"`
	SignComponentConfig []*CreateSignFlowRequestSignersSignComponentConfig `json:"signComponentConfig,omitempty" xml:"signComponentConfig,omitempty" type:"Repeated"`
	SignConfig          *CreateSignFlowRequestSignersSignConfig            `json:"signConfig,omitempty" xml:"signConfig,omitempty" type:"Struct"`
	SignerInfo          *CreateSignFlowRequestSignersSignerInfo            `json:"signerInfo,omitempty" xml:"signerInfo,omitempty" type:"Struct"`
	SignerType          *string                                            `json:"signerType,omitempty" xml:"signerType,omitempty"`
}

func (s CreateSignFlowRequestSigners) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowRequestSigners) GoString() string {
	return s.String()
}

func (s *CreateSignFlowRequestSigners) SetBizTaskId(v string) *CreateSignFlowRequestSigners {
	s.BizTaskId = &v
	return s
}

func (s *CreateSignFlowRequestSigners) SetOrgInfo(v *CreateSignFlowRequestSignersOrgInfo) *CreateSignFlowRequestSigners {
	s.OrgInfo = v
	return s
}

func (s *CreateSignFlowRequestSigners) SetSignComponentConfig(v []*CreateSignFlowRequestSignersSignComponentConfig) *CreateSignFlowRequestSigners {
	s.SignComponentConfig = v
	return s
}

func (s *CreateSignFlowRequestSigners) SetSignConfig(v *CreateSignFlowRequestSignersSignConfig) *CreateSignFlowRequestSigners {
	s.SignConfig = v
	return s
}

func (s *CreateSignFlowRequestSigners) SetSignerInfo(v *CreateSignFlowRequestSignersSignerInfo) *CreateSignFlowRequestSigners {
	s.SignerInfo = v
	return s
}

func (s *CreateSignFlowRequestSigners) SetSignerType(v string) *CreateSignFlowRequestSigners {
	s.SignerType = &v
	return s
}

type CreateSignFlowRequestSignersOrgInfo struct {
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	OrgName   *string `json:"orgName,omitempty" xml:"orgName,omitempty"`
}

func (s CreateSignFlowRequestSignersOrgInfo) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowRequestSignersOrgInfo) GoString() string {
	return s.String()
}

func (s *CreateSignFlowRequestSignersOrgInfo) SetCompanyId(v string) *CreateSignFlowRequestSignersOrgInfo {
	s.CompanyId = &v
	return s
}

func (s *CreateSignFlowRequestSignersOrgInfo) SetOrgName(v string) *CreateSignFlowRequestSignersOrgInfo {
	s.OrgName = &v
	return s
}

type CreateSignFlowRequestSignersSignComponentConfig struct {
	FileId                   *string                                                                  `json:"fileId,omitempty" xml:"fileId,omitempty"`
	SignFieldComponentConfig *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig `json:"signFieldComponentConfig,omitempty" xml:"signFieldComponentConfig,omitempty" type:"Struct"`
}

func (s CreateSignFlowRequestSignersSignComponentConfig) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowRequestSignersSignComponentConfig) GoString() string {
	return s.String()
}

func (s *CreateSignFlowRequestSignersSignComponentConfig) SetFileId(v string) *CreateSignFlowRequestSignersSignComponentConfig {
	s.FileId = &v
	return s
}

func (s *CreateSignFlowRequestSignersSignComponentConfig) SetSignFieldComponentConfig(v *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig) *CreateSignFlowRequestSignersSignComponentConfig {
	s.SignFieldComponentConfig = v
	return s
}

type CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig struct {
	AvailableOrgSealTypes []*string                                                                                  `json:"availableOrgSealTypes,omitempty" xml:"availableOrgSealTypes,omitempty" type:"Repeated"`
	AvailablePsnSealTypes []*string                                                                                  `json:"availablePsnSealTypes,omitempty" xml:"availablePsnSealTypes,omitempty" type:"Repeated"`
	CrossPageType         *string                                                                                    `json:"crossPageType,omitempty" xml:"crossPageType,omitempty"`
	SignDateConfig        *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignDateConfig     `json:"signDateConfig,omitempty" xml:"signDateConfig,omitempty" type:"Struct"`
	SignPositionConfig    *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig `json:"signPositionConfig,omitempty" xml:"signPositionConfig,omitempty" type:"Struct"`
}

func (s CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig) GoString() string {
	return s.String()
}

func (s *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig) SetAvailableOrgSealTypes(v []*string) *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig {
	s.AvailableOrgSealTypes = v
	return s
}

func (s *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig) SetAvailablePsnSealTypes(v []*string) *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig {
	s.AvailablePsnSealTypes = v
	return s
}

func (s *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig) SetCrossPageType(v string) *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig {
	s.CrossPageType = &v
	return s
}

func (s *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig) SetSignDateConfig(v *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignDateConfig) *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig {
	s.SignDateConfig = v
	return s
}

func (s *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig) SetSignPositionConfig(v *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig) *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfig {
	s.SignPositionConfig = v
	return s
}

type CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignDateConfig struct {
	DateFormat   *string `json:"dateFormat,omitempty" xml:"dateFormat,omitempty"`
	ShowSignDate *bool   `json:"showSignDate,omitempty" xml:"showSignDate,omitempty"`
}

func (s CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignDateConfig) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignDateConfig) GoString() string {
	return s.String()
}

func (s *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignDateConfig) SetDateFormat(v string) *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignDateConfig {
	s.DateFormat = &v
	return s
}

func (s *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignDateConfig) SetShowSignDate(v bool) *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignDateConfig {
	s.ShowSignDate = &v
	return s
}

type CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig struct {
	PositionPage *int64   `json:"positionPage,omitempty" xml:"positionPage,omitempty"`
	PositionX    *float64 `json:"positionX,omitempty" xml:"positionX,omitempty"`
	PositionY    *float64 `json:"positionY,omitempty" xml:"positionY,omitempty"`
}

func (s CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig) GoString() string {
	return s.String()
}

func (s *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig) SetPositionPage(v int64) *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig {
	s.PositionPage = &v
	return s
}

func (s *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig) SetPositionX(v float64) *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig {
	s.PositionX = &v
	return s
}

func (s *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig) SetPositionY(v float64) *CreateSignFlowRequestSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig {
	s.PositionY = &v
	return s
}

type CreateSignFlowRequestSignersSignConfig struct {
	SignOrder *int32 `json:"signOrder,omitempty" xml:"signOrder,omitempty"`
}

func (s CreateSignFlowRequestSignersSignConfig) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowRequestSignersSignConfig) GoString() string {
	return s.String()
}

func (s *CreateSignFlowRequestSignersSignConfig) SetSignOrder(v int32) *CreateSignFlowRequestSignersSignConfig {
	s.SignOrder = &v
	return s
}

type CreateSignFlowRequestSignersSignerInfo struct {
	PsnMobile *string `json:"psnMobile,omitempty" xml:"psnMobile,omitempty"`
	PsnName   *string `json:"psnName,omitempty" xml:"psnName,omitempty"`
	UserId    *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s CreateSignFlowRequestSignersSignerInfo) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowRequestSignersSignerInfo) GoString() string {
	return s.String()
}

func (s *CreateSignFlowRequestSignersSignerInfo) SetPsnMobile(v string) *CreateSignFlowRequestSignersSignerInfo {
	s.PsnMobile = &v
	return s
}

func (s *CreateSignFlowRequestSignersSignerInfo) SetPsnName(v string) *CreateSignFlowRequestSignersSignerInfo {
	s.PsnName = &v
	return s
}

func (s *CreateSignFlowRequestSignersSignerInfo) SetUserId(v string) *CreateSignFlowRequestSignersSignerInfo {
	s.UserId = &v
	return s
}

type CreateSignFlowResponseBody struct {
	Result  *CreateSignFlowResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                             `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateSignFlowResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSignFlowResponseBody) SetResult(v *CreateSignFlowResponseBodyResult) *CreateSignFlowResponseBody {
	s.Result = v
	return s
}

func (s *CreateSignFlowResponseBody) SetSuccess(v bool) *CreateSignFlowResponseBody {
	s.Success = &v
	return s
}

type CreateSignFlowResponseBodyResult struct {
	Data      *CreateSignFlowResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                               `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateSignFlowResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateSignFlowResponseBodyResult) SetData(v *CreateSignFlowResponseBodyResultData) *CreateSignFlowResponseBodyResult {
	s.Data = v
	return s
}

func (s *CreateSignFlowResponseBodyResult) SetRequestId(v string) *CreateSignFlowResponseBodyResult {
	s.RequestId = &v
	return s
}

type CreateSignFlowResponseBodyResultData struct {
	AutoStartErrorMsg *string `json:"autoStartErrorMsg,omitempty" xml:"autoStartErrorMsg,omitempty"`
	BizFlowId         *string `json:"bizFlowId,omitempty" xml:"bizFlowId,omitempty"`
	InitiateUrl       *string `json:"initiateUrl,omitempty" xml:"initiateUrl,omitempty"`
	SignFlowId        *string `json:"signFlowId,omitempty" xml:"signFlowId,omitempty"`
	SignFlowStatus    *string `json:"signFlowStatus,omitempty" xml:"signFlowStatus,omitempty"`
}

func (s CreateSignFlowResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *CreateSignFlowResponseBodyResultData) SetAutoStartErrorMsg(v string) *CreateSignFlowResponseBodyResultData {
	s.AutoStartErrorMsg = &v
	return s
}

func (s *CreateSignFlowResponseBodyResultData) SetBizFlowId(v string) *CreateSignFlowResponseBodyResultData {
	s.BizFlowId = &v
	return s
}

func (s *CreateSignFlowResponseBodyResultData) SetInitiateUrl(v string) *CreateSignFlowResponseBodyResultData {
	s.InitiateUrl = &v
	return s
}

func (s *CreateSignFlowResponseBodyResultData) SetSignFlowId(v string) *CreateSignFlowResponseBodyResultData {
	s.SignFlowId = &v
	return s
}

func (s *CreateSignFlowResponseBodyResultData) SetSignFlowStatus(v string) *CreateSignFlowResponseBodyResultData {
	s.SignFlowStatus = &v
	return s
}

type CreateSignFlowResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateSignFlowResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateSignFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateSignFlowResponse) GoString() string {
	return s.String()
}

func (s *CreateSignFlowResponse) SetHeaders(v map[string]*string) *CreateSignFlowResponse {
	s.Headers = v
	return s
}

func (s *CreateSignFlowResponse) SetStatusCode(v int32) *CreateSignFlowResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateSignFlowResponse) SetBody(v *CreateSignFlowResponseBody) *CreateSignFlowResponse {
	s.Body = v
	return s
}

type CreateTemplateProcessTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateTemplateProcessTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateProcessTaskHeaders) GoString() string {
	return s.String()
}

func (s *CreateTemplateProcessTaskHeaders) SetCommonHeaders(v map[string]*string) *CreateTemplateProcessTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateTemplateProcessTaskHeaders) SetXAcsDingtalkAccessToken(v string) *CreateTemplateProcessTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateTemplateProcessTaskRequest struct {
	FillData []*CreateTemplateProcessTaskRequestFillData `json:"fillData,omitempty" xml:"fillData,omitempty" type:"Repeated"`
	FormId   *string                                     `json:"formId,omitempty" xml:"formId,omitempty"`
	Mode     *string                                     `json:"mode,omitempty" xml:"mode,omitempty"`
}

func (s CreateTemplateProcessTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateProcessTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateTemplateProcessTaskRequest) SetFillData(v []*CreateTemplateProcessTaskRequestFillData) *CreateTemplateProcessTaskRequest {
	s.FillData = v
	return s
}

func (s *CreateTemplateProcessTaskRequest) SetFormId(v string) *CreateTemplateProcessTaskRequest {
	s.FormId = &v
	return s
}

func (s *CreateTemplateProcessTaskRequest) SetMode(v string) *CreateTemplateProcessTaskRequest {
	s.Mode = &v
	return s
}

type CreateTemplateProcessTaskRequestFillData struct {
	StructKey   *string `json:"structKey,omitempty" xml:"structKey,omitempty"`
	StructValue *string `json:"structValue,omitempty" xml:"structValue,omitempty"`
}

func (s CreateTemplateProcessTaskRequestFillData) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateProcessTaskRequestFillData) GoString() string {
	return s.String()
}

func (s *CreateTemplateProcessTaskRequestFillData) SetStructKey(v string) *CreateTemplateProcessTaskRequestFillData {
	s.StructKey = &v
	return s
}

func (s *CreateTemplateProcessTaskRequestFillData) SetStructValue(v string) *CreateTemplateProcessTaskRequestFillData {
	s.StructValue = &v
	return s
}

type CreateTemplateProcessTaskResponseBody struct {
	ErrorCode *string                                      `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                                      `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	Result    *CreateTemplateProcessTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success   *bool                                        `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateTemplateProcessTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateProcessTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateTemplateProcessTaskResponseBody) SetErrorCode(v string) *CreateTemplateProcessTaskResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateTemplateProcessTaskResponseBody) SetErrorMsg(v string) *CreateTemplateProcessTaskResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CreateTemplateProcessTaskResponseBody) SetResult(v *CreateTemplateProcessTaskResponseBodyResult) *CreateTemplateProcessTaskResponseBody {
	s.Result = v
	return s
}

func (s *CreateTemplateProcessTaskResponseBody) SetSuccess(v bool) *CreateTemplateProcessTaskResponseBody {
	s.Success = &v
	return s
}

type CreateTemplateProcessTaskResponseBodyResult struct {
	DownloadUrl  *string `json:"downloadUrl,omitempty" xml:"downloadUrl,omitempty"`
	FillTaskId   *string `json:"fillTaskId,omitempty" xml:"fillTaskId,omitempty"`
	Mode         *string `json:"mode,omitempty" xml:"mode,omitempty"`
	RenderTaskId *string `json:"renderTaskId,omitempty" xml:"renderTaskId,omitempty"`
}

func (s CreateTemplateProcessTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateProcessTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateTemplateProcessTaskResponseBodyResult) SetDownloadUrl(v string) *CreateTemplateProcessTaskResponseBodyResult {
	s.DownloadUrl = &v
	return s
}

func (s *CreateTemplateProcessTaskResponseBodyResult) SetFillTaskId(v string) *CreateTemplateProcessTaskResponseBodyResult {
	s.FillTaskId = &v
	return s
}

func (s *CreateTemplateProcessTaskResponseBodyResult) SetMode(v string) *CreateTemplateProcessTaskResponseBodyResult {
	s.Mode = &v
	return s
}

func (s *CreateTemplateProcessTaskResponseBodyResult) SetRenderTaskId(v string) *CreateTemplateProcessTaskResponseBodyResult {
	s.RenderTaskId = &v
	return s
}

type CreateTemplateProcessTaskResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateTemplateProcessTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateTemplateProcessTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateProcessTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateTemplateProcessTaskResponse) SetHeaders(v map[string]*string) *CreateTemplateProcessTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateTemplateProcessTaskResponse) SetStatusCode(v int32) *CreateTemplateProcessTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateTemplateProcessTaskResponse) SetBody(v *CreateTemplateProcessTaskResponseBody) *CreateTemplateProcessTaskResponse {
	s.Body = v
	return s
}

type CreateTemplateSignFlowHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s CreateTemplateSignFlowHeaders) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowHeaders) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowHeaders) SetCommonHeaders(v map[string]*string) *CreateTemplateSignFlowHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateTemplateSignFlowHeaders) SetXAcsDingtalkAccessToken(v string) *CreateTemplateSignFlowHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type CreateTemplateSignFlowRequest struct {
	// 组织内唯一的业务流程幂等键。
	//
	// This parameter is required.
	BizFlowId *string `json:"bizFlowId,omitempty" xml:"bizFlowId,omitempty"`
	// 企业ID（非必填，未传时从系统参数 orgId 转换获取）
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// 按 fillerId 分配动态填写方；固定填写方和发起人本人不允许通过该参数替换身份。
	FillerAssignments []*CreateTemplateSignFlowRequestFillerAssignments `json:"fillerAssignments,omitempty" xml:"fillerAssignments,omitempty" type:"Repeated"`
	// 普通控件预填。某填写方有任意预填时必须显式覆盖该方全部必填控件，其任务记为 SKIPPED；不支持表格组。
	PrefillData []*CreateTemplateSignFlowRequestPrefillData `json:"prefillData,omitempty" xml:"prefillData,omitempty" type:"Repeated"`
	// 请求ID（非必填，用于链路追踪。未传时由服务端自动生成）
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 名称规则为 SPECIFIED_AT_USE 时必须传入名称。
	SignFlowConfig *CreateTemplateSignFlowRequestSignFlowConfig `json:"signFlowConfig,omitempty" xml:"signFlowConfig,omitempty" type:"Struct"`
	// 实际发起人。
	//
	// This parameter is required.
	SignFlowInitiator *CreateTemplateSignFlowRequestSignFlowInitiator `json:"signFlowInitiator,omitempty" xml:"signFlowInitiator,omitempty" type:"Struct"`
	// 按 signerId 分配动态签署方；固定签署方身份继承模板。
	SignerAssignments []*CreateTemplateSignFlowRequestSignerAssignments `json:"signerAssignments,omitempty" xml:"signerAssignments,omitempty" type:"Repeated"`
	// 模板 ID。
	//
	// This parameter is required.
	TemplateId *string `json:"templateId,omitempty" xml:"templateId,omitempty"`
	// 操作人userId（非必填，用于日志追踪）
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// 调用方读取到的当前发布版本 ID。
	//
	// This parameter is required.
	VersionId *string `json:"versionId,omitempty" xml:"versionId,omitempty"`
}

func (s CreateTemplateSignFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowRequest) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowRequest) SetBizFlowId(v string) *CreateTemplateSignFlowRequest {
	s.BizFlowId = &v
	return s
}

func (s *CreateTemplateSignFlowRequest) SetCorpId(v string) *CreateTemplateSignFlowRequest {
	s.CorpId = &v
	return s
}

func (s *CreateTemplateSignFlowRequest) SetFillerAssignments(v []*CreateTemplateSignFlowRequestFillerAssignments) *CreateTemplateSignFlowRequest {
	s.FillerAssignments = v
	return s
}

func (s *CreateTemplateSignFlowRequest) SetPrefillData(v []*CreateTemplateSignFlowRequestPrefillData) *CreateTemplateSignFlowRequest {
	s.PrefillData = v
	return s
}

func (s *CreateTemplateSignFlowRequest) SetRequestId(v string) *CreateTemplateSignFlowRequest {
	s.RequestId = &v
	return s
}

func (s *CreateTemplateSignFlowRequest) SetSignFlowConfig(v *CreateTemplateSignFlowRequestSignFlowConfig) *CreateTemplateSignFlowRequest {
	s.SignFlowConfig = v
	return s
}

func (s *CreateTemplateSignFlowRequest) SetSignFlowInitiator(v *CreateTemplateSignFlowRequestSignFlowInitiator) *CreateTemplateSignFlowRequest {
	s.SignFlowInitiator = v
	return s
}

func (s *CreateTemplateSignFlowRequest) SetSignerAssignments(v []*CreateTemplateSignFlowRequestSignerAssignments) *CreateTemplateSignFlowRequest {
	s.SignerAssignments = v
	return s
}

func (s *CreateTemplateSignFlowRequest) SetTemplateId(v string) *CreateTemplateSignFlowRequest {
	s.TemplateId = &v
	return s
}

func (s *CreateTemplateSignFlowRequest) SetUserId(v string) *CreateTemplateSignFlowRequest {
	s.UserId = &v
	return s
}

func (s *CreateTemplateSignFlowRequest) SetVersionId(v string) *CreateTemplateSignFlowRequest {
	s.VersionId = &v
	return s
}

type CreateTemplateSignFlowRequestFillerAssignments struct {
	// 调用方填写任务业务 ID。
	BizFillTaskId *string `json:"bizFillTaskId,omitempty" xml:"bizFillTaskId,omitempty"`
	// 模板填写方 ID。
	FillerId *string `json:"fillerId,omitempty" xml:"fillerId,omitempty"`
	// 动态填写方未跳过时必填；预填覆盖该方全部必填控件并跳过时可省略，但仍需 fillerId。
	FillerInfo *CreateTemplateSignFlowRequestFillerAssignmentsFillerInfo `json:"fillerInfo,omitempty" xml:"fillerInfo,omitempty" type:"Struct"`
}

func (s CreateTemplateSignFlowRequestFillerAssignments) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowRequestFillerAssignments) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowRequestFillerAssignments) SetBizFillTaskId(v string) *CreateTemplateSignFlowRequestFillerAssignments {
	s.BizFillTaskId = &v
	return s
}

func (s *CreateTemplateSignFlowRequestFillerAssignments) SetFillerId(v string) *CreateTemplateSignFlowRequestFillerAssignments {
	s.FillerId = &v
	return s
}

func (s *CreateTemplateSignFlowRequestFillerAssignments) SetFillerInfo(v *CreateTemplateSignFlowRequestFillerAssignmentsFillerInfo) *CreateTemplateSignFlowRequestFillerAssignments {
	s.FillerInfo = v
	return s
}

type CreateTemplateSignFlowRequestFillerAssignmentsFillerInfo struct {
	// 个人手机号（条件必填）
	PsnMobile *string `json:"psnMobile,omitempty" xml:"psnMobile,omitempty"`
	// 个人姓名（条件必填）
	PsnName *string `json:"psnName,omitempty" xml:"psnName,omitempty"`
	// 经办人/个人的 OA 员工 UserID（条件必填，与 psnMobile + psnName 二选一）
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s CreateTemplateSignFlowRequestFillerAssignmentsFillerInfo) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowRequestFillerAssignmentsFillerInfo) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowRequestFillerAssignmentsFillerInfo) SetPsnMobile(v string) *CreateTemplateSignFlowRequestFillerAssignmentsFillerInfo {
	s.PsnMobile = &v
	return s
}

func (s *CreateTemplateSignFlowRequestFillerAssignmentsFillerInfo) SetPsnName(v string) *CreateTemplateSignFlowRequestFillerAssignmentsFillerInfo {
	s.PsnName = &v
	return s
}

func (s *CreateTemplateSignFlowRequestFillerAssignmentsFillerInfo) SetUserId(v string) *CreateTemplateSignFlowRequestFillerAssignmentsFillerInfo {
	s.UserId = &v
	return s
}

type CreateTemplateSignFlowRequestPrefillData struct {
	// 普通控件预填值。
	Components []*CreateTemplateSignFlowRequestPrefillDataComponents `json:"components,omitempty" xml:"components,omitempty" type:"Repeated"`
	// 当前发布版本引用的文件模板 ID。
	FileTemplateId *string `json:"fileTemplateId,omitempty" xml:"fileTemplateId,omitempty"`
}

func (s CreateTemplateSignFlowRequestPrefillData) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowRequestPrefillData) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowRequestPrefillData) SetComponents(v []*CreateTemplateSignFlowRequestPrefillDataComponents) *CreateTemplateSignFlowRequestPrefillData {
	s.Components = v
	return s
}

func (s *CreateTemplateSignFlowRequestPrefillData) SetFileTemplateId(v string) *CreateTemplateSignFlowRequestPrefillData {
	s.FileTemplateId = &v
	return s
}

type CreateTemplateSignFlowRequestPrefillDataComponents struct {
	// 当前发布版本的控件 ID。
	ComponentId *string `json:"componentId,omitempty" xml:"componentId,omitempty"`
	// 本注册 schema 统一使用字符串：TEXT/IMAGE 传字符串，NUMBER 传十进制字符串（如 123.45），DATE 传 yyyy-MM-dd；禁止 null、对象和数组。后端 Object 字段同时支持 NUMBER 的 JSON 数字，若需在网关保留该形式，应先确认注册平台的联合类型配置。
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CreateTemplateSignFlowRequestPrefillDataComponents) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowRequestPrefillDataComponents) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowRequestPrefillDataComponents) SetComponentId(v string) *CreateTemplateSignFlowRequestPrefillDataComponents {
	s.ComponentId = &v
	return s
}

func (s *CreateTemplateSignFlowRequestPrefillDataComponents) SetValue(v string) *CreateTemplateSignFlowRequestPrefillDataComponents {
	s.Value = &v
	return s
}

type CreateTemplateSignFlowRequestSignFlowConfig struct {
	// 兼容字段，本接口忽略；填写任务全部完成或跳过后异步启动签署。
	AutoStart *bool `json:"autoStart,omitempty" xml:"autoStart,omitempty"`
	// 兼容字段，本接口忽略；签署顺序继承模板配置。
	IsOrderedSign *bool `json:"isOrderedSign,omitempty" xml:"isOrderedSign,omitempty"`
	// 仅当模板名称规则为 SPECIFIED_AT_USE 时必填，最多 512 字符；PRESET_PATTERN 时忽略该字段。
	SignFlowName *string `json:"signFlowName,omitempty" xml:"signFlowName,omitempty"`
}

func (s CreateTemplateSignFlowRequestSignFlowConfig) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowRequestSignFlowConfig) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowRequestSignFlowConfig) SetAutoStart(v bool) *CreateTemplateSignFlowRequestSignFlowConfig {
	s.AutoStart = &v
	return s
}

func (s *CreateTemplateSignFlowRequestSignFlowConfig) SetIsOrderedSign(v bool) *CreateTemplateSignFlowRequestSignFlowConfig {
	s.IsOrderedSign = &v
	return s
}

func (s *CreateTemplateSignFlowRequestSignFlowConfig) SetSignFlowName(v string) *CreateTemplateSignFlowRequestSignFlowConfig {
	s.SignFlowName = &v
	return s
}

type CreateTemplateSignFlowRequestSignFlowInitiator struct {
	// 可选；传入时必须与模板所属主体 ID 一致。
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	// 可选；传入时必须与模板所属主体名称一致。
	OrgName *string `json:"orgName,omitempty" xml:"orgName,omitempty"`
	// 经办人/个人发起方的 OA 员工 UserID（必填）
	//
	// This parameter is required.
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s CreateTemplateSignFlowRequestSignFlowInitiator) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowRequestSignFlowInitiator) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowRequestSignFlowInitiator) SetCompanyId(v string) *CreateTemplateSignFlowRequestSignFlowInitiator {
	s.CompanyId = &v
	return s
}

func (s *CreateTemplateSignFlowRequestSignFlowInitiator) SetOrgName(v string) *CreateTemplateSignFlowRequestSignFlowInitiator {
	s.OrgName = &v
	return s
}

func (s *CreateTemplateSignFlowRequestSignFlowInitiator) SetUserId(v string) *CreateTemplateSignFlowRequestSignFlowInitiator {
	s.UserId = &v
	return s
}

type CreateTemplateSignFlowRequestSignerAssignments struct {
	// 调用方签署任务业务 ID。
	BizTaskId *string `json:"bizTaskId,omitempty" xml:"bizTaskId,omitempty"`
	// 动态企业签署方必填 orgName；可选 companyId 必须与 orgName 匹配。
	OrgInfo *CreateTemplateSignFlowRequestSignerAssignmentsOrgInfo `json:"orgInfo,omitempty" xml:"orgInfo,omitempty" type:"Struct"`
	// 模板签署方 ID。
	SignerId *string `json:"signerId,omitempty" xml:"signerId,omitempty"`
	// 动态签署方必填；OA userId 与 psnMobile + psnName 二选一。
	SignerInfo *CreateTemplateSignFlowRequestSignerAssignmentsSignerInfo `json:"signerInfo,omitempty" xml:"signerInfo,omitempty" type:"Struct"`
}

func (s CreateTemplateSignFlowRequestSignerAssignments) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowRequestSignerAssignments) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowRequestSignerAssignments) SetBizTaskId(v string) *CreateTemplateSignFlowRequestSignerAssignments {
	s.BizTaskId = &v
	return s
}

func (s *CreateTemplateSignFlowRequestSignerAssignments) SetOrgInfo(v *CreateTemplateSignFlowRequestSignerAssignmentsOrgInfo) *CreateTemplateSignFlowRequestSignerAssignments {
	s.OrgInfo = v
	return s
}

func (s *CreateTemplateSignFlowRequestSignerAssignments) SetSignerId(v string) *CreateTemplateSignFlowRequestSignerAssignments {
	s.SignerId = &v
	return s
}

func (s *CreateTemplateSignFlowRequestSignerAssignments) SetSignerInfo(v *CreateTemplateSignFlowRequestSignerAssignmentsSignerInfo) *CreateTemplateSignFlowRequestSignerAssignments {
	s.SignerInfo = v
	return s
}

type CreateTemplateSignFlowRequestSignerAssignmentsOrgInfo struct {
	// 企业ID（详情返回，创建时非必填）
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	// 企业名称（条件必填）
	OrgName *string `json:"orgName,omitempty" xml:"orgName,omitempty"`
}

func (s CreateTemplateSignFlowRequestSignerAssignmentsOrgInfo) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowRequestSignerAssignmentsOrgInfo) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowRequestSignerAssignmentsOrgInfo) SetCompanyId(v string) *CreateTemplateSignFlowRequestSignerAssignmentsOrgInfo {
	s.CompanyId = &v
	return s
}

func (s *CreateTemplateSignFlowRequestSignerAssignmentsOrgInfo) SetOrgName(v string) *CreateTemplateSignFlowRequestSignerAssignmentsOrgInfo {
	s.OrgName = &v
	return s
}

type CreateTemplateSignFlowRequestSignerAssignmentsSignerInfo struct {
	// 个人手机号（条件必填）
	PsnMobile *string `json:"psnMobile,omitempty" xml:"psnMobile,omitempty"`
	// 个人姓名（条件必填）
	PsnName *string `json:"psnName,omitempty" xml:"psnName,omitempty"`
	// 经办人/个人的 OA 员工 UserID（条件必填，与 psnMobile + psnName 二选一）
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s CreateTemplateSignFlowRequestSignerAssignmentsSignerInfo) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowRequestSignerAssignmentsSignerInfo) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowRequestSignerAssignmentsSignerInfo) SetPsnMobile(v string) *CreateTemplateSignFlowRequestSignerAssignmentsSignerInfo {
	s.PsnMobile = &v
	return s
}

func (s *CreateTemplateSignFlowRequestSignerAssignmentsSignerInfo) SetPsnName(v string) *CreateTemplateSignFlowRequestSignerAssignmentsSignerInfo {
	s.PsnName = &v
	return s
}

func (s *CreateTemplateSignFlowRequestSignerAssignmentsSignerInfo) SetUserId(v string) *CreateTemplateSignFlowRequestSignerAssignmentsSignerInfo {
	s.UserId = &v
	return s
}

type CreateTemplateSignFlowResponseBody struct {
	Result  *CreateTemplateSignFlowResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                     `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateTemplateSignFlowResponseBody) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowResponseBody) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowResponseBody) SetResult(v *CreateTemplateSignFlowResponseBodyResult) *CreateTemplateSignFlowResponseBody {
	s.Result = v
	return s
}

func (s *CreateTemplateSignFlowResponseBody) SetSuccess(v bool) *CreateTemplateSignFlowResponseBody {
	s.Success = &v
	return s
}

type CreateTemplateSignFlowResponseBodyResult struct {
	Data      *CreateTemplateSignFlowResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                       `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateTemplateSignFlowResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowResponseBodyResult) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowResponseBodyResult) SetData(v *CreateTemplateSignFlowResponseBodyResultData) *CreateTemplateSignFlowResponseBodyResult {
	s.Data = v
	return s
}

func (s *CreateTemplateSignFlowResponseBodyResult) SetRequestId(v string) *CreateTemplateSignFlowResponseBodyResult {
	s.RequestId = &v
	return s
}

type CreateTemplateSignFlowResponseBodyResultData struct {
	// 调用方业务流程 ID。
	BizFlowId *string `json:"bizFlowId,omitempty" xml:"bizFlowId,omitempty"`
	// 模板所属主体 ID。
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	// 流程创建时间，毫秒。
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// 签署流程 ID。
	SignFlowId *string `json:"signFlowId,omitempty" xml:"signFlowId,omitempty"`
	// 首次创建固定返回 filling；相同 bizFlowId 重试时返回已有流程的当前状态。
	SignFlowStatus *string `json:"signFlowStatus,omitempty" xml:"signFlowStatus,omitempty"`
	// 模板 ID。
	TemplateId *string `json:"templateId,omitempty" xml:"templateId,omitempty"`
	// 实际使用版本 ID。
	VersionId *string `json:"versionId,omitempty" xml:"versionId,omitempty"`
}

func (s CreateTemplateSignFlowResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowResponseBodyResultData) SetBizFlowId(v string) *CreateTemplateSignFlowResponseBodyResultData {
	s.BizFlowId = &v
	return s
}

func (s *CreateTemplateSignFlowResponseBodyResultData) SetCompanyId(v string) *CreateTemplateSignFlowResponseBodyResultData {
	s.CompanyId = &v
	return s
}

func (s *CreateTemplateSignFlowResponseBodyResultData) SetCreateTime(v int64) *CreateTemplateSignFlowResponseBodyResultData {
	s.CreateTime = &v
	return s
}

func (s *CreateTemplateSignFlowResponseBodyResultData) SetSignFlowId(v string) *CreateTemplateSignFlowResponseBodyResultData {
	s.SignFlowId = &v
	return s
}

func (s *CreateTemplateSignFlowResponseBodyResultData) SetSignFlowStatus(v string) *CreateTemplateSignFlowResponseBodyResultData {
	s.SignFlowStatus = &v
	return s
}

func (s *CreateTemplateSignFlowResponseBodyResultData) SetTemplateId(v string) *CreateTemplateSignFlowResponseBodyResultData {
	s.TemplateId = &v
	return s
}

func (s *CreateTemplateSignFlowResponseBodyResultData) SetVersionId(v string) *CreateTemplateSignFlowResponseBodyResultData {
	s.VersionId = &v
	return s
}

type CreateTemplateSignFlowResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateTemplateSignFlowResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateTemplateSignFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateTemplateSignFlowResponse) GoString() string {
	return s.String()
}

func (s *CreateTemplateSignFlowResponse) SetHeaders(v map[string]*string) *CreateTemplateSignFlowResponse {
	s.Headers = v
	return s
}

func (s *CreateTemplateSignFlowResponse) SetStatusCode(v int32) *CreateTemplateSignFlowResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateTemplateSignFlowResponse) SetBody(v *CreateTemplateSignFlowResponseBody) *CreateTemplateSignFlowResponse {
	s.Body = v
	return s
}

type DeleteChecklistRuleHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s DeleteChecklistRuleHeaders) String() string {
	return tea.Prettify(s)
}

func (s DeleteChecklistRuleHeaders) GoString() string {
	return s.String()
}

func (s *DeleteChecklistRuleHeaders) SetCommonHeaders(v map[string]*string) *DeleteChecklistRuleHeaders {
	s.CommonHeaders = v
	return s
}

func (s *DeleteChecklistRuleHeaders) SetXAcsDingtalkAccessToken(v string) *DeleteChecklistRuleHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type DeleteChecklistRuleRequest struct {
}

func (s DeleteChecklistRuleRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteChecklistRuleRequest) GoString() string {
	return s.String()
}

type DeleteChecklistRuleResponseBody struct {
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
}

func (s DeleteChecklistRuleResponseBody) String() string {
	return tea.Prettify(s)
}

func (s DeleteChecklistRuleResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteChecklistRuleResponseBody) SetData(v string) *DeleteChecklistRuleResponseBody {
	s.Data = &v
	return s
}

type DeleteChecklistRuleResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteChecklistRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteChecklistRuleResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteChecklistRuleResponse) GoString() string {
	return s.String()
}

func (s *DeleteChecklistRuleResponse) SetHeaders(v map[string]*string) *DeleteChecklistRuleResponse {
	s.Headers = v
	return s
}

func (s *DeleteChecklistRuleResponse) SetStatusCode(v int32) *DeleteChecklistRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteChecklistRuleResponse) SetBody(v *DeleteChecklistRuleResponseBody) *DeleteChecklistRuleResponse {
	s.Body = v
	return s
}

type DeleteReviewChecklistHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s DeleteReviewChecklistHeaders) String() string {
	return tea.Prettify(s)
}

func (s DeleteReviewChecklistHeaders) GoString() string {
	return s.String()
}

func (s *DeleteReviewChecklistHeaders) SetCommonHeaders(v map[string]*string) *DeleteReviewChecklistHeaders {
	s.CommonHeaders = v
	return s
}

func (s *DeleteReviewChecklistHeaders) SetXAcsDingtalkAccessToken(v string) *DeleteReviewChecklistHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type DeleteReviewChecklistRequest struct {
}

func (s DeleteReviewChecklistRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteReviewChecklistRequest) GoString() string {
	return s.String()
}

type DeleteReviewChecklistResponseBody struct {
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
}

func (s DeleteReviewChecklistResponseBody) String() string {
	return tea.Prettify(s)
}

func (s DeleteReviewChecklistResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteReviewChecklistResponseBody) SetData(v string) *DeleteReviewChecklistResponseBody {
	s.Data = &v
	return s
}

type DeleteReviewChecklistResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteReviewChecklistResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteReviewChecklistResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteReviewChecklistResponse) GoString() string {
	return s.String()
}

func (s *DeleteReviewChecklistResponse) SetHeaders(v map[string]*string) *DeleteReviewChecklistResponse {
	s.Headers = v
	return s
}

func (s *DeleteReviewChecklistResponse) SetStatusCode(v int32) *DeleteReviewChecklistResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteReviewChecklistResponse) SetBody(v *DeleteReviewChecklistResponseBody) *DeleteReviewChecklistResponse {
	s.Body = v
	return s
}

type EsignQueryApprovalInfoHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s EsignQueryApprovalInfoHeaders) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryApprovalInfoHeaders) GoString() string {
	return s.String()
}

func (s *EsignQueryApprovalInfoHeaders) SetCommonHeaders(v map[string]*string) *EsignQueryApprovalInfoHeaders {
	s.CommonHeaders = v
	return s
}

func (s *EsignQueryApprovalInfoHeaders) SetXAcsDingtalkAccessToken(v string) *EsignQueryApprovalInfoHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type EsignQueryApprovalInfoRequest struct {
	// example:
	//
	// dingd0c871e2dfc941a34ac5d6980864d335
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// example:
	//
	// 5556ae0359c64c4b9491c0c3c339341f
	EsignFlowId *string `json:"esignFlowId,omitempty" xml:"esignFlowId,omitempty"`
	// example:
	//
	// PbnhW6rVXRg8u6T4NiiOwwQiEiE
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s EsignQueryApprovalInfoRequest) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryApprovalInfoRequest) GoString() string {
	return s.String()
}

func (s *EsignQueryApprovalInfoRequest) SetCorpId(v string) *EsignQueryApprovalInfoRequest {
	s.CorpId = &v
	return s
}

func (s *EsignQueryApprovalInfoRequest) SetEsignFlowId(v string) *EsignQueryApprovalInfoRequest {
	s.EsignFlowId = &v
	return s
}

func (s *EsignQueryApprovalInfoRequest) SetUnionId(v string) *EsignQueryApprovalInfoRequest {
	s.UnionId = &v
	return s
}

type EsignQueryApprovalInfoResponseBody struct {
	Result  *EsignQueryApprovalInfoResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                     `json:"success,omitempty" xml:"success,omitempty"`
}

func (s EsignQueryApprovalInfoResponseBody) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryApprovalInfoResponseBody) GoString() string {
	return s.String()
}

func (s *EsignQueryApprovalInfoResponseBody) SetResult(v *EsignQueryApprovalInfoResponseBodyResult) *EsignQueryApprovalInfoResponseBody {
	s.Result = v
	return s
}

func (s *EsignQueryApprovalInfoResponseBody) SetSuccess(v bool) *EsignQueryApprovalInfoResponseBody {
	s.Success = &v
	return s
}

type EsignQueryApprovalInfoResponseBodyResult struct {
	// example:
	//
	// 202311081619000455501
	BpmsProcessBusinessId *string `json:"bpmsProcessBusinessId,omitempty" xml:"bpmsProcessBusinessId,omitempty"`
	// example:
	//
	// O6wNhB4wTMajvNW8Dc_Rjg09301699431585
	BpmsProcessInstanceId *string `json:"bpmsProcessInstanceId,omitempty" xml:"bpmsProcessInstanceId,omitempty"`
	// example:
	//
	// https://aflow.dingtalk.com/dingtalk/pc/query/pchomepage.htm?corpid=ding6c3948a9e37c439c35c2f4657eb6378f&swfrom=https://n.dingtalk.com/dingding/h5-contract/contractPC/index.html#/approval?procInstId=O6wNhB4wTMajvNW8Dc_Rjg09301699431585
	BpmsProcessInstanceUrl *string `json:"bpmsProcessInstanceUrl,omitempty" xml:"bpmsProcessInstanceUrl,omitempty"`
}

func (s EsignQueryApprovalInfoResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryApprovalInfoResponseBodyResult) GoString() string {
	return s.String()
}

func (s *EsignQueryApprovalInfoResponseBodyResult) SetBpmsProcessBusinessId(v string) *EsignQueryApprovalInfoResponseBodyResult {
	s.BpmsProcessBusinessId = &v
	return s
}

func (s *EsignQueryApprovalInfoResponseBodyResult) SetBpmsProcessInstanceId(v string) *EsignQueryApprovalInfoResponseBodyResult {
	s.BpmsProcessInstanceId = &v
	return s
}

func (s *EsignQueryApprovalInfoResponseBodyResult) SetBpmsProcessInstanceUrl(v string) *EsignQueryApprovalInfoResponseBodyResult {
	s.BpmsProcessInstanceUrl = &v
	return s
}

type EsignQueryApprovalInfoResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *EsignQueryApprovalInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EsignQueryApprovalInfoResponse) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryApprovalInfoResponse) GoString() string {
	return s.String()
}

func (s *EsignQueryApprovalInfoResponse) SetHeaders(v map[string]*string) *EsignQueryApprovalInfoResponse {
	s.Headers = v
	return s
}

func (s *EsignQueryApprovalInfoResponse) SetStatusCode(v int32) *EsignQueryApprovalInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *EsignQueryApprovalInfoResponse) SetBody(v *EsignQueryApprovalInfoResponseBody) *EsignQueryApprovalInfoResponse {
	s.Body = v
	return s
}

type EsignQueryGrantInfoHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s EsignQueryGrantInfoHeaders) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryGrantInfoHeaders) GoString() string {
	return s.String()
}

func (s *EsignQueryGrantInfoHeaders) SetCommonHeaders(v map[string]*string) *EsignQueryGrantInfoHeaders {
	s.CommonHeaders = v
	return s
}

func (s *EsignQueryGrantInfoHeaders) SetXAcsDingtalkAccessToken(v string) *EsignQueryGrantInfoHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type EsignQueryGrantInfoRequest struct {
	// example:
	//
	// dingd0c871e2dfc941a34ac5d6980864d335
	CorpId    *string            `json:"corpId,omitempty" xml:"corpId,omitempty"`
	Extension map[string]*string `json:"extension,omitempty" xml:"extension,omitempty"`
	// example:
	//
	// PbnhW6rVXRg8u6T4NiiOwwQiEiE
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s EsignQueryGrantInfoRequest) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryGrantInfoRequest) GoString() string {
	return s.String()
}

func (s *EsignQueryGrantInfoRequest) SetCorpId(v string) *EsignQueryGrantInfoRequest {
	s.CorpId = &v
	return s
}

func (s *EsignQueryGrantInfoRequest) SetExtension(v map[string]*string) *EsignQueryGrantInfoRequest {
	s.Extension = v
	return s
}

func (s *EsignQueryGrantInfoRequest) SetUnionId(v string) *EsignQueryGrantInfoRequest {
	s.UnionId = &v
	return s
}

type EsignQueryGrantInfoResponseBody struct {
	Result  *EsignQueryGrantInfoResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                  `json:"success,omitempty" xml:"success,omitempty"`
}

func (s EsignQueryGrantInfoResponseBody) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryGrantInfoResponseBody) GoString() string {
	return s.String()
}

func (s *EsignQueryGrantInfoResponseBody) SetResult(v *EsignQueryGrantInfoResponseBodyResult) *EsignQueryGrantInfoResponseBody {
	s.Result = v
	return s
}

func (s *EsignQueryGrantInfoResponseBody) SetSuccess(v bool) *EsignQueryGrantInfoResponseBody {
	s.Success = &v
	return s
}

type EsignQueryGrantInfoResponseBodyResult struct {
	// example:
	//
	// 何一兵
	LegalPerson *string `json:"legalPerson,omitempty" xml:"legalPerson,omitempty"`
	// example:
	//
	// 18667021101
	MobilePhoneNumber *string `json:"mobilePhoneNumber,omitempty" xml:"mobilePhoneNumber,omitempty"`
	// example:
	//
	// 杭州天谷信息科技有限公司
	OrgName *string `json:"orgName,omitempty" xml:"orgName,omitempty"`
	// example:
	//
	// 86
	StateCode *string `json:"stateCode,omitempty" xml:"stateCode,omitempty"`
	// example:
	//
	// 913301087458306077
	UnifiedSocialCredit *string `json:"unifiedSocialCredit,omitempty" xml:"unifiedSocialCredit,omitempty"`
	// example:
	//
	// 某人名
	UserName *string `json:"userName,omitempty" xml:"userName,omitempty"`
}

func (s EsignQueryGrantInfoResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryGrantInfoResponseBodyResult) GoString() string {
	return s.String()
}

func (s *EsignQueryGrantInfoResponseBodyResult) SetLegalPerson(v string) *EsignQueryGrantInfoResponseBodyResult {
	s.LegalPerson = &v
	return s
}

func (s *EsignQueryGrantInfoResponseBodyResult) SetMobilePhoneNumber(v string) *EsignQueryGrantInfoResponseBodyResult {
	s.MobilePhoneNumber = &v
	return s
}

func (s *EsignQueryGrantInfoResponseBodyResult) SetOrgName(v string) *EsignQueryGrantInfoResponseBodyResult {
	s.OrgName = &v
	return s
}

func (s *EsignQueryGrantInfoResponseBodyResult) SetStateCode(v string) *EsignQueryGrantInfoResponseBodyResult {
	s.StateCode = &v
	return s
}

func (s *EsignQueryGrantInfoResponseBodyResult) SetUnifiedSocialCredit(v string) *EsignQueryGrantInfoResponseBodyResult {
	s.UnifiedSocialCredit = &v
	return s
}

func (s *EsignQueryGrantInfoResponseBodyResult) SetUserName(v string) *EsignQueryGrantInfoResponseBodyResult {
	s.UserName = &v
	return s
}

type EsignQueryGrantInfoResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *EsignQueryGrantInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EsignQueryGrantInfoResponse) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryGrantInfoResponse) GoString() string {
	return s.String()
}

func (s *EsignQueryGrantInfoResponse) SetHeaders(v map[string]*string) *EsignQueryGrantInfoResponse {
	s.Headers = v
	return s
}

func (s *EsignQueryGrantInfoResponse) SetStatusCode(v int32) *EsignQueryGrantInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *EsignQueryGrantInfoResponse) SetBody(v *EsignQueryGrantInfoResponseBody) *EsignQueryGrantInfoResponse {
	s.Body = v
	return s
}

type EsignQueryIdentityByTicketHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s EsignQueryIdentityByTicketHeaders) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryIdentityByTicketHeaders) GoString() string {
	return s.String()
}

func (s *EsignQueryIdentityByTicketHeaders) SetCommonHeaders(v map[string]*string) *EsignQueryIdentityByTicketHeaders {
	s.CommonHeaders = v
	return s
}

func (s *EsignQueryIdentityByTicketHeaders) SetXAcsDingtalkAccessToken(v string) *EsignQueryIdentityByTicketHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type EsignQueryIdentityByTicketRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// dingd0c871e2dfc941a34ac5d6980864d335
	CorpId    *string            `json:"corpId,omitempty" xml:"corpId,omitempty"`
	Extension map[string]*string `json:"extension,omitempty" xml:"extension,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// feb4b8e5-d6d9-4d22-a6b8-c8e26823a73a
	Ticket *string `json:"ticket,omitempty" xml:"ticket,omitempty"`
}

func (s EsignQueryIdentityByTicketRequest) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryIdentityByTicketRequest) GoString() string {
	return s.String()
}

func (s *EsignQueryIdentityByTicketRequest) SetCorpId(v string) *EsignQueryIdentityByTicketRequest {
	s.CorpId = &v
	return s
}

func (s *EsignQueryIdentityByTicketRequest) SetExtension(v map[string]*string) *EsignQueryIdentityByTicketRequest {
	s.Extension = v
	return s
}

func (s *EsignQueryIdentityByTicketRequest) SetTicket(v string) *EsignQueryIdentityByTicketRequest {
	s.Ticket = &v
	return s
}

type EsignQueryIdentityByTicketResponseBody struct {
	Result  *EsignQueryIdentityByTicketResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                         `json:"success,omitempty" xml:"success,omitempty"`
}

func (s EsignQueryIdentityByTicketResponseBody) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryIdentityByTicketResponseBody) GoString() string {
	return s.String()
}

func (s *EsignQueryIdentityByTicketResponseBody) SetResult(v *EsignQueryIdentityByTicketResponseBodyResult) *EsignQueryIdentityByTicketResponseBody {
	s.Result = v
	return s
}

func (s *EsignQueryIdentityByTicketResponseBody) SetSuccess(v bool) *EsignQueryIdentityByTicketResponseBody {
	s.Success = &v
	return s
}

type EsignQueryIdentityByTicketResponseBodyResult struct {
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s EsignQueryIdentityByTicketResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryIdentityByTicketResponseBodyResult) GoString() string {
	return s.String()
}

func (s *EsignQueryIdentityByTicketResponseBodyResult) SetUnionId(v string) *EsignQueryIdentityByTicketResponseBodyResult {
	s.UnionId = &v
	return s
}

type EsignQueryIdentityByTicketResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *EsignQueryIdentityByTicketResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EsignQueryIdentityByTicketResponse) String() string {
	return tea.Prettify(s)
}

func (s EsignQueryIdentityByTicketResponse) GoString() string {
	return s.String()
}

func (s *EsignQueryIdentityByTicketResponse) SetHeaders(v map[string]*string) *EsignQueryIdentityByTicketResponse {
	s.Headers = v
	return s
}

func (s *EsignQueryIdentityByTicketResponse) SetStatusCode(v int32) *EsignQueryIdentityByTicketResponse {
	s.StatusCode = &v
	return s
}

func (s *EsignQueryIdentityByTicketResponse) SetBody(v *EsignQueryIdentityByTicketResponseBody) *EsignQueryIdentityByTicketResponse {
	s.Body = v
	return s
}

type EsignSyncEventHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s EsignSyncEventHeaders) String() string {
	return tea.Prettify(s)
}

func (s EsignSyncEventHeaders) GoString() string {
	return s.String()
}

func (s *EsignSyncEventHeaders) SetCommonHeaders(v map[string]*string) *EsignSyncEventHeaders {
	s.CommonHeaders = v
	return s
}

func (s *EsignSyncEventHeaders) SetXAcsDingtalkAccessToken(v string) *EsignSyncEventHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type EsignSyncEventRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// openEsign
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// example:
	//
	// dingd0c871e2dfc941a34ac5d6980864d335
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// example:
	//
	// {"name": "名字"}
	EsignData *string            `json:"esignData,omitempty" xml:"esignData,omitempty"`
	Extension map[string]*string `json:"extension,omitempty" xml:"extension,omitempty"`
	// example:
	//
	// PbnhW6rVXRg8u6T4NiiOwwQiEiE
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s EsignSyncEventRequest) String() string {
	return tea.Prettify(s)
}

func (s EsignSyncEventRequest) GoString() string {
	return s.String()
}

func (s *EsignSyncEventRequest) SetAction(v string) *EsignSyncEventRequest {
	s.Action = &v
	return s
}

func (s *EsignSyncEventRequest) SetCorpId(v string) *EsignSyncEventRequest {
	s.CorpId = &v
	return s
}

func (s *EsignSyncEventRequest) SetEsignData(v string) *EsignSyncEventRequest {
	s.EsignData = &v
	return s
}

func (s *EsignSyncEventRequest) SetExtension(v map[string]*string) *EsignSyncEventRequest {
	s.Extension = v
	return s
}

func (s *EsignSyncEventRequest) SetUnionId(v string) *EsignSyncEventRequest {
	s.UnionId = &v
	return s
}

type EsignSyncEventResponseBody struct {
	Result  *EsignSyncEventResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                             `json:"success,omitempty" xml:"success,omitempty"`
}

func (s EsignSyncEventResponseBody) String() string {
	return tea.Prettify(s)
}

func (s EsignSyncEventResponseBody) GoString() string {
	return s.String()
}

func (s *EsignSyncEventResponseBody) SetResult(v *EsignSyncEventResponseBodyResult) *EsignSyncEventResponseBody {
	s.Result = v
	return s
}

func (s *EsignSyncEventResponseBody) SetSuccess(v bool) *EsignSyncEventResponseBody {
	s.Success = &v
	return s
}

type EsignSyncEventResponseBodyResult struct {
	// example:
	//
	// 外部服务异常
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s EsignSyncEventResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s EsignSyncEventResponseBodyResult) GoString() string {
	return s.String()
}

func (s *EsignSyncEventResponseBodyResult) SetMessage(v string) *EsignSyncEventResponseBodyResult {
	s.Message = &v
	return s
}

type EsignSyncEventResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *EsignSyncEventResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EsignSyncEventResponse) String() string {
	return tea.Prettify(s)
}

func (s EsignSyncEventResponse) GoString() string {
	return s.String()
}

func (s *EsignSyncEventResponse) SetHeaders(v map[string]*string) *EsignSyncEventResponse {
	s.Headers = v
	return s
}

func (s *EsignSyncEventResponse) SetStatusCode(v int32) *EsignSyncEventResponse {
	s.StatusCode = &v
	return s
}

func (s *EsignSyncEventResponse) SetBody(v *EsignSyncEventResponseBody) *EsignSyncEventResponse {
	s.Body = v
	return s
}

type EsignUserVerifyHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s EsignUserVerifyHeaders) String() string {
	return tea.Prettify(s)
}

func (s EsignUserVerifyHeaders) GoString() string {
	return s.String()
}

func (s *EsignUserVerifyHeaders) SetCommonHeaders(v map[string]*string) *EsignUserVerifyHeaders {
	s.CommonHeaders = v
	return s
}

func (s *EsignUserVerifyHeaders) SetXAcsDingtalkAccessToken(v string) *EsignUserVerifyHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type EsignUserVerifyRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// dingbfc7ac3ddee0c1acffe93478753d9884
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 1Wgkx59vuKA8u6T4NiiOwwQiEiE
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s EsignUserVerifyRequest) String() string {
	return tea.Prettify(s)
}

func (s EsignUserVerifyRequest) GoString() string {
	return s.String()
}

func (s *EsignUserVerifyRequest) SetCorpId(v string) *EsignUserVerifyRequest {
	s.CorpId = &v
	return s
}

func (s *EsignUserVerifyRequest) SetUnionId(v string) *EsignUserVerifyRequest {
	s.UnionId = &v
	return s
}

type EsignUserVerifyResponseBody struct {
	Result *EsignUserVerifyResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	// This parameter is required.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s EsignUserVerifyResponseBody) String() string {
	return tea.Prettify(s)
}

func (s EsignUserVerifyResponseBody) GoString() string {
	return s.String()
}

func (s *EsignUserVerifyResponseBody) SetResult(v *EsignUserVerifyResponseBodyResult) *EsignUserVerifyResponseBody {
	s.Result = v
	return s
}

func (s *EsignUserVerifyResponseBody) SetSuccess(v bool) *EsignUserVerifyResponseBody {
	s.Success = &v
	return s
}

type EsignUserVerifyResponseBodyResult struct {
	CanAccess *bool `json:"canAccess,omitempty" xml:"canAccess,omitempty"`
}

func (s EsignUserVerifyResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s EsignUserVerifyResponseBodyResult) GoString() string {
	return s.String()
}

func (s *EsignUserVerifyResponseBodyResult) SetCanAccess(v bool) *EsignUserVerifyResponseBodyResult {
	s.CanAccess = &v
	return s
}

type EsignUserVerifyResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *EsignUserVerifyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EsignUserVerifyResponse) String() string {
	return tea.Prettify(s)
}

func (s EsignUserVerifyResponse) GoString() string {
	return s.String()
}

func (s *EsignUserVerifyResponse) SetHeaders(v map[string]*string) *EsignUserVerifyResponse {
	s.Headers = v
	return s
}

func (s *EsignUserVerifyResponse) SetStatusCode(v int32) *EsignUserVerifyResponse {
	s.StatusCode = &v
	return s
}

func (s *EsignUserVerifyResponse) SetBody(v *EsignUserVerifyResponseBody) *EsignUserVerifyResponse {
	s.Body = v
	return s
}

type FinishReviewOrderHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s FinishReviewOrderHeaders) String() string {
	return tea.Prettify(s)
}

func (s FinishReviewOrderHeaders) GoString() string {
	return s.String()
}

func (s *FinishReviewOrderHeaders) SetCommonHeaders(v map[string]*string) *FinishReviewOrderHeaders {
	s.CommonHeaders = v
	return s
}

func (s *FinishReviewOrderHeaders) SetXAcsDingtalkAccessToken(v string) *FinishReviewOrderHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type FinishReviewOrderRequest struct {
	EndFiles []*FinishReviewOrderRequestEndFiles `json:"endFiles,omitempty" xml:"endFiles,omitempty" type:"Repeated"`
	// example:
	//
	// {}
	Extension *string `json:"extension,omitempty" xml:"extension,omitempty"`
	// example:
	//
	// 12345678
	OrderId *string `json:"orderId,omitempty" xml:"orderId,omitempty"`
}

func (s FinishReviewOrderRequest) String() string {
	return tea.Prettify(s)
}

func (s FinishReviewOrderRequest) GoString() string {
	return s.String()
}

func (s *FinishReviewOrderRequest) SetEndFiles(v []*FinishReviewOrderRequestEndFiles) *FinishReviewOrderRequest {
	s.EndFiles = v
	return s
}

func (s *FinishReviewOrderRequest) SetExtension(v string) *FinishReviewOrderRequest {
	s.Extension = &v
	return s
}

func (s *FinishReviewOrderRequest) SetOrderId(v string) *FinishReviewOrderRequest {
	s.OrderId = &v
	return s
}

type FinishReviewOrderRequestEndFiles struct {
	// example:
	//
	// 合同文件
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// example:
	//
	// 12
	FileSize *string `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	// example:
	//
	// word
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	// example:
	//
	// 0
	FileVersion *int32 `json:"fileVersion,omitempty" xml:"fileVersion,omitempty"`
	// example:
	//
	// http://oss.com
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s FinishReviewOrderRequestEndFiles) String() string {
	return tea.Prettify(s)
}

func (s FinishReviewOrderRequestEndFiles) GoString() string {
	return s.String()
}

func (s *FinishReviewOrderRequestEndFiles) SetFileName(v string) *FinishReviewOrderRequestEndFiles {
	s.FileName = &v
	return s
}

func (s *FinishReviewOrderRequestEndFiles) SetFileSize(v string) *FinishReviewOrderRequestEndFiles {
	s.FileSize = &v
	return s
}

func (s *FinishReviewOrderRequestEndFiles) SetFileType(v string) *FinishReviewOrderRequestEndFiles {
	s.FileType = &v
	return s
}

func (s *FinishReviewOrderRequestEndFiles) SetFileVersion(v int32) *FinishReviewOrderRequestEndFiles {
	s.FileVersion = &v
	return s
}

func (s *FinishReviewOrderRequestEndFiles) SetUrl(v string) *FinishReviewOrderRequestEndFiles {
	s.Url = &v
	return s
}

type FinishReviewOrderResponseBody struct {
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s FinishReviewOrderResponseBody) String() string {
	return tea.Prettify(s)
}

func (s FinishReviewOrderResponseBody) GoString() string {
	return s.String()
}

func (s *FinishReviewOrderResponseBody) SetSuccess(v bool) *FinishReviewOrderResponseBody {
	s.Success = &v
	return s
}

type FinishReviewOrderResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *FinishReviewOrderResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s FinishReviewOrderResponse) String() string {
	return tea.Prettify(s)
}

func (s FinishReviewOrderResponse) GoString() string {
	return s.String()
}

func (s *FinishReviewOrderResponse) SetHeaders(v map[string]*string) *FinishReviewOrderResponse {
	s.Headers = v
	return s
}

func (s *FinishReviewOrderResponse) SetStatusCode(v int32) *FinishReviewOrderResponse {
	s.StatusCode = &v
	return s
}

func (s *FinishReviewOrderResponse) SetBody(v *FinishReviewOrderResponseBody) *FinishReviewOrderResponse {
	s.Body = v
	return s
}

type GetAsyncCreateContractAnalysisHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetAsyncCreateContractAnalysisHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetAsyncCreateContractAnalysisHeaders) GoString() string {
	return s.String()
}

func (s *GetAsyncCreateContractAnalysisHeaders) SetCommonHeaders(v map[string]*string) *GetAsyncCreateContractAnalysisHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetAsyncCreateContractAnalysisHeaders) SetXAcsDingtalkAccessToken(v string) *GetAsyncCreateContractAnalysisHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetAsyncCreateContractAnalysisRequest struct {
	FileInfo         *GetAsyncCreateContractAnalysisRequestFileInfo `json:"fileInfo,omitempty" xml:"fileInfo,omitempty" type:"Struct"`
	OriginatorUserId *string                                        `json:"originatorUserId,omitempty" xml:"originatorUserId,omitempty"`
}

func (s GetAsyncCreateContractAnalysisRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAsyncCreateContractAnalysisRequest) GoString() string {
	return s.String()
}

func (s *GetAsyncCreateContractAnalysisRequest) SetFileInfo(v *GetAsyncCreateContractAnalysisRequestFileInfo) *GetAsyncCreateContractAnalysisRequest {
	s.FileInfo = v
	return s
}

func (s *GetAsyncCreateContractAnalysisRequest) SetOriginatorUserId(v string) *GetAsyncCreateContractAnalysisRequest {
	s.OriginatorUserId = &v
	return s
}

type GetAsyncCreateContractAnalysisRequestFileInfo struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
	Url      *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s GetAsyncCreateContractAnalysisRequestFileInfo) String() string {
	return tea.Prettify(s)
}

func (s GetAsyncCreateContractAnalysisRequestFileInfo) GoString() string {
	return s.String()
}

func (s *GetAsyncCreateContractAnalysisRequestFileInfo) SetFileId(v string) *GetAsyncCreateContractAnalysisRequestFileInfo {
	s.FileId = &v
	return s
}

func (s *GetAsyncCreateContractAnalysisRequestFileInfo) SetFileName(v string) *GetAsyncCreateContractAnalysisRequestFileInfo {
	s.FileName = &v
	return s
}

func (s *GetAsyncCreateContractAnalysisRequestFileInfo) SetFileSize(v int64) *GetAsyncCreateContractAnalysisRequestFileInfo {
	s.FileSize = &v
	return s
}

func (s *GetAsyncCreateContractAnalysisRequestFileInfo) SetFileType(v string) *GetAsyncCreateContractAnalysisRequestFileInfo {
	s.FileType = &v
	return s
}

func (s *GetAsyncCreateContractAnalysisRequestFileInfo) SetSpaceId(v string) *GetAsyncCreateContractAnalysisRequestFileInfo {
	s.SpaceId = &v
	return s
}

func (s *GetAsyncCreateContractAnalysisRequestFileInfo) SetUrl(v string) *GetAsyncCreateContractAnalysisRequestFileInfo {
	s.Url = &v
	return s
}

type GetAsyncCreateContractAnalysisResponseBody struct {
	AnalysisStatus  *string   `json:"analysisStatus,omitempty" xml:"analysisStatus,omitempty"`
	CompanyList     []*string `json:"companyList,omitempty" xml:"companyList,omitempty" type:"Repeated"`
	ReviewPositions []*string `json:"reviewPositions,omitempty" xml:"reviewPositions,omitempty" type:"Repeated"`
	ReviewType      *string   `json:"reviewType,omitempty" xml:"reviewType,omitempty"`
	WordCount       *int32    `json:"wordCount,omitempty" xml:"wordCount,omitempty"`
}

func (s GetAsyncCreateContractAnalysisResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetAsyncCreateContractAnalysisResponseBody) GoString() string {
	return s.String()
}

func (s *GetAsyncCreateContractAnalysisResponseBody) SetAnalysisStatus(v string) *GetAsyncCreateContractAnalysisResponseBody {
	s.AnalysisStatus = &v
	return s
}

func (s *GetAsyncCreateContractAnalysisResponseBody) SetCompanyList(v []*string) *GetAsyncCreateContractAnalysisResponseBody {
	s.CompanyList = v
	return s
}

func (s *GetAsyncCreateContractAnalysisResponseBody) SetReviewPositions(v []*string) *GetAsyncCreateContractAnalysisResponseBody {
	s.ReviewPositions = v
	return s
}

func (s *GetAsyncCreateContractAnalysisResponseBody) SetReviewType(v string) *GetAsyncCreateContractAnalysisResponseBody {
	s.ReviewType = &v
	return s
}

func (s *GetAsyncCreateContractAnalysisResponseBody) SetWordCount(v int32) *GetAsyncCreateContractAnalysisResponseBody {
	s.WordCount = &v
	return s
}

type GetAsyncCreateContractAnalysisResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAsyncCreateContractAnalysisResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAsyncCreateContractAnalysisResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAsyncCreateContractAnalysisResponse) GoString() string {
	return s.String()
}

func (s *GetAsyncCreateContractAnalysisResponse) SetHeaders(v map[string]*string) *GetAsyncCreateContractAnalysisResponse {
	s.Headers = v
	return s
}

func (s *GetAsyncCreateContractAnalysisResponse) SetStatusCode(v int32) *GetAsyncCreateContractAnalysisResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAsyncCreateContractAnalysisResponse) SetBody(v *GetAsyncCreateContractAnalysisResponseBody) *GetAsyncCreateContractAnalysisResponse {
	s.Body = v
	return s
}

type GetContractAnalysisResultHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetContractAnalysisResultHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetContractAnalysisResultHeaders) GoString() string {
	return s.String()
}

func (s *GetContractAnalysisResultHeaders) SetCommonHeaders(v map[string]*string) *GetContractAnalysisResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetContractAnalysisResultHeaders) SetXAcsDingtalkAccessToken(v string) *GetContractAnalysisResultHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetContractAnalysisResultRequest struct {
	FileInfo         *GetContractAnalysisResultRequestFileInfo `json:"fileInfo,omitempty" xml:"fileInfo,omitempty" type:"Struct"`
	OriginatorUserId *string                                   `json:"originatorUserId,omitempty" xml:"originatorUserId,omitempty"`
}

func (s GetContractAnalysisResultRequest) String() string {
	return tea.Prettify(s)
}

func (s GetContractAnalysisResultRequest) GoString() string {
	return s.String()
}

func (s *GetContractAnalysisResultRequest) SetFileInfo(v *GetContractAnalysisResultRequestFileInfo) *GetContractAnalysisResultRequest {
	s.FileInfo = v
	return s
}

func (s *GetContractAnalysisResultRequest) SetOriginatorUserId(v string) *GetContractAnalysisResultRequest {
	s.OriginatorUserId = &v
	return s
}

type GetContractAnalysisResultRequestFileInfo struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
	Url      *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s GetContractAnalysisResultRequestFileInfo) String() string {
	return tea.Prettify(s)
}

func (s GetContractAnalysisResultRequestFileInfo) GoString() string {
	return s.String()
}

func (s *GetContractAnalysisResultRequestFileInfo) SetFileId(v string) *GetContractAnalysisResultRequestFileInfo {
	s.FileId = &v
	return s
}

func (s *GetContractAnalysisResultRequestFileInfo) SetFileName(v string) *GetContractAnalysisResultRequestFileInfo {
	s.FileName = &v
	return s
}

func (s *GetContractAnalysisResultRequestFileInfo) SetFileSize(v int64) *GetContractAnalysisResultRequestFileInfo {
	s.FileSize = &v
	return s
}

func (s *GetContractAnalysisResultRequestFileInfo) SetFileType(v string) *GetContractAnalysisResultRequestFileInfo {
	s.FileType = &v
	return s
}

func (s *GetContractAnalysisResultRequestFileInfo) SetSpaceId(v string) *GetContractAnalysisResultRequestFileInfo {
	s.SpaceId = &v
	return s
}

func (s *GetContractAnalysisResultRequestFileInfo) SetUrl(v string) *GetContractAnalysisResultRequestFileInfo {
	s.Url = &v
	return s
}

type GetContractAnalysisResultResponseBody struct {
	CompanyList     []*string `json:"companyList,omitempty" xml:"companyList,omitempty" type:"Repeated"`
	ReviewPositions []*string `json:"reviewPositions,omitempty" xml:"reviewPositions,omitempty" type:"Repeated"`
	ReviewType      *string   `json:"reviewType,omitempty" xml:"reviewType,omitempty"`
	WordCount       *int32    `json:"wordCount,omitempty" xml:"wordCount,omitempty"`
}

func (s GetContractAnalysisResultResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetContractAnalysisResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetContractAnalysisResultResponseBody) SetCompanyList(v []*string) *GetContractAnalysisResultResponseBody {
	s.CompanyList = v
	return s
}

func (s *GetContractAnalysisResultResponseBody) SetReviewPositions(v []*string) *GetContractAnalysisResultResponseBody {
	s.ReviewPositions = v
	return s
}

func (s *GetContractAnalysisResultResponseBody) SetReviewType(v string) *GetContractAnalysisResultResponseBody {
	s.ReviewType = &v
	return s
}

func (s *GetContractAnalysisResultResponseBody) SetWordCount(v int32) *GetContractAnalysisResultResponseBody {
	s.WordCount = &v
	return s
}

type GetContractAnalysisResultResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetContractAnalysisResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetContractAnalysisResultResponse) String() string {
	return tea.Prettify(s)
}

func (s GetContractAnalysisResultResponse) GoString() string {
	return s.String()
}

func (s *GetContractAnalysisResultResponse) SetHeaders(v map[string]*string) *GetContractAnalysisResultResponse {
	s.Headers = v
	return s
}

func (s *GetContractAnalysisResultResponse) SetStatusCode(v int32) *GetContractAnalysisResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetContractAnalysisResultResponse) SetBody(v *GetContractAnalysisResultResponseBody) *GetContractAnalysisResultResponse {
	s.Body = v
	return s
}

type GetContractReviewBenefitHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetContractReviewBenefitHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewBenefitHeaders) GoString() string {
	return s.String()
}

func (s *GetContractReviewBenefitHeaders) SetCommonHeaders(v map[string]*string) *GetContractReviewBenefitHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetContractReviewBenefitHeaders) SetXAcsDingtalkAccessToken(v string) *GetContractReviewBenefitHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetContractReviewBenefitRequest struct {
	// This parameter is required.
	ReviewType *string `json:"reviewType,omitempty" xml:"reviewType,omitempty"`
	// This parameter is required.
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s GetContractReviewBenefitRequest) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewBenefitRequest) GoString() string {
	return s.String()
}

func (s *GetContractReviewBenefitRequest) SetReviewType(v string) *GetContractReviewBenefitRequest {
	s.ReviewType = &v
	return s
}

func (s *GetContractReviewBenefitRequest) SetTaskId(v string) *GetContractReviewBenefitRequest {
	s.TaskId = &v
	return s
}

type GetContractReviewBenefitResponseBody struct {
	Result  *GetContractReviewBenefitResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                       `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetContractReviewBenefitResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewBenefitResponseBody) GoString() string {
	return s.String()
}

func (s *GetContractReviewBenefitResponseBody) SetResult(v *GetContractReviewBenefitResponseBodyResult) *GetContractReviewBenefitResponseBody {
	s.Result = v
	return s
}

func (s *GetContractReviewBenefitResponseBody) SetSuccess(v bool) *GetContractReviewBenefitResponseBody {
	s.Success = &v
	return s
}

type GetContractReviewBenefitResponseBodyResult struct {
	BenefitResponses []*GetContractReviewBenefitResponseBodyResultBenefitResponses `json:"benefitResponses,omitempty" xml:"benefitResponses,omitempty" type:"Repeated"`
}

func (s GetContractReviewBenefitResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewBenefitResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetContractReviewBenefitResponseBodyResult) SetBenefitResponses(v []*GetContractReviewBenefitResponseBodyResultBenefitResponses) *GetContractReviewBenefitResponseBodyResult {
	s.BenefitResponses = v
	return s
}

type GetContractReviewBenefitResponseBodyResultBenefitResponses struct {
	Code        *string `json:"code,omitempty" xml:"code,omitempty"`
	RestBenefit *int64  `json:"restBenefit,omitempty" xml:"restBenefit,omitempty"`
	UsedBenefit *int64  `json:"usedBenefit,omitempty" xml:"usedBenefit,omitempty"`
}

func (s GetContractReviewBenefitResponseBodyResultBenefitResponses) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewBenefitResponseBodyResultBenefitResponses) GoString() string {
	return s.String()
}

func (s *GetContractReviewBenefitResponseBodyResultBenefitResponses) SetCode(v string) *GetContractReviewBenefitResponseBodyResultBenefitResponses {
	s.Code = &v
	return s
}

func (s *GetContractReviewBenefitResponseBodyResultBenefitResponses) SetRestBenefit(v int64) *GetContractReviewBenefitResponseBodyResultBenefitResponses {
	s.RestBenefit = &v
	return s
}

func (s *GetContractReviewBenefitResponseBodyResultBenefitResponses) SetUsedBenefit(v int64) *GetContractReviewBenefitResponseBodyResultBenefitResponses {
	s.UsedBenefit = &v
	return s
}

type GetContractReviewBenefitResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetContractReviewBenefitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetContractReviewBenefitResponse) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewBenefitResponse) GoString() string {
	return s.String()
}

func (s *GetContractReviewBenefitResponse) SetHeaders(v map[string]*string) *GetContractReviewBenefitResponse {
	s.Headers = v
	return s
}

func (s *GetContractReviewBenefitResponse) SetStatusCode(v int32) *GetContractReviewBenefitResponse {
	s.StatusCode = &v
	return s
}

func (s *GetContractReviewBenefitResponse) SetBody(v *GetContractReviewBenefitResponseBody) *GetContractReviewBenefitResponse {
	s.Body = v
	return s
}

type GetContractReviewResultHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetContractReviewResultHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultHeaders) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultHeaders) SetCommonHeaders(v map[string]*string) *GetContractReviewResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetContractReviewResultHeaders) SetXAcsDingtalkAccessToken(v string) *GetContractReviewResultHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetContractReviewResultRequest struct {
	Body *GetContractReviewResultRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s GetContractReviewResultRequest) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultRequest) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultRequest) SetBody(v *GetContractReviewResultRequestBody) *GetContractReviewResultRequest {
	s.Body = v
	return s
}

type GetContractReviewResultRequestBody struct {
	// This parameter is required.
	ReviewType *string `json:"reviewType,omitempty" xml:"reviewType,omitempty"`
	// This parameter is required.
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s GetContractReviewResultRequestBody) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultRequestBody) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultRequestBody) SetReviewType(v string) *GetContractReviewResultRequestBody {
	s.ReviewType = &v
	return s
}

func (s *GetContractReviewResultRequestBody) SetTaskId(v string) *GetContractReviewResultRequestBody {
	s.TaskId = &v
	return s
}

type GetContractReviewResultShrinkRequest struct {
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetContractReviewResultShrinkRequest) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultShrinkRequest) SetBodyShrink(v string) *GetContractReviewResultShrinkRequest {
	s.BodyShrink = &v
	return s
}

type GetContractReviewResultResponseBody struct {
	Result  *GetContractReviewResultResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                      `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetContractReviewResultResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultResponseBody) SetResult(v *GetContractReviewResultResponseBodyResult) *GetContractReviewResultResponseBody {
	s.Result = v
	return s
}

func (s *GetContractReviewResultResponseBody) SetSuccess(v bool) *GetContractReviewResultResponseBody {
	s.Success = &v
	return s
}

type GetContractReviewResultResponseBodyResult struct {
	Annotations   []*GetContractReviewResultResponseBodyResultAnnotations `json:"annotations,omitempty" xml:"annotations,omitempty" type:"Repeated"`
	ClearWordPath *string                                                 `json:"clearWordPath,omitempty" xml:"clearWordPath,omitempty"`
	ReviewType    *string                                                 `json:"reviewType,omitempty" xml:"reviewType,omitempty"`
	Status        *string                                                 `json:"status,omitempty" xml:"status,omitempty"`
	Summary       *GetContractReviewResultResponseBodyResultSummary       `json:"summary,omitempty" xml:"summary,omitempty" type:"Struct"`
	WordPath      *string                                                 `json:"wordPath,omitempty" xml:"wordPath,omitempty"`
}

func (s GetContractReviewResultResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultResponseBodyResult) SetAnnotations(v []*GetContractReviewResultResponseBodyResultAnnotations) *GetContractReviewResultResponseBodyResult {
	s.Annotations = v
	return s
}

func (s *GetContractReviewResultResponseBodyResult) SetClearWordPath(v string) *GetContractReviewResultResponseBodyResult {
	s.ClearWordPath = &v
	return s
}

func (s *GetContractReviewResultResponseBodyResult) SetReviewType(v string) *GetContractReviewResultResponseBodyResult {
	s.ReviewType = &v
	return s
}

func (s *GetContractReviewResultResponseBodyResult) SetStatus(v string) *GetContractReviewResultResponseBodyResult {
	s.Status = &v
	return s
}

func (s *GetContractReviewResultResponseBodyResult) SetSummary(v *GetContractReviewResultResponseBodyResultSummary) *GetContractReviewResultResponseBodyResult {
	s.Summary = v
	return s
}

func (s *GetContractReviewResultResponseBodyResult) SetWordPath(v string) *GetContractReviewResultResponseBodyResult {
	s.WordPath = &v
	return s
}

type GetContractReviewResultResponseBodyResultAnnotations struct {
	CommentTexts []*GetContractReviewResultResponseBodyResultAnnotationsCommentTexts `json:"commentTexts,omitempty" xml:"commentTexts,omitempty" type:"Repeated"`
	Id           *int64                                                              `json:"id,omitempty" xml:"id,omitempty"`
	OriginalText *string                                                             `json:"originalText,omitempty" xml:"originalText,omitempty"`
	Paragraph    *string                                                             `json:"paragraph,omitempty" xml:"paragraph,omitempty"`
	RiskLevel    *string                                                             `json:"riskLevel,omitempty" xml:"riskLevel,omitempty"`
	Status       *bool                                                               `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetContractReviewResultResponseBodyResultAnnotations) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultResponseBodyResultAnnotations) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultResponseBodyResultAnnotations) SetCommentTexts(v []*GetContractReviewResultResponseBodyResultAnnotationsCommentTexts) *GetContractReviewResultResponseBodyResultAnnotations {
	s.CommentTexts = v
	return s
}

func (s *GetContractReviewResultResponseBodyResultAnnotations) SetId(v int64) *GetContractReviewResultResponseBodyResultAnnotations {
	s.Id = &v
	return s
}

func (s *GetContractReviewResultResponseBodyResultAnnotations) SetOriginalText(v string) *GetContractReviewResultResponseBodyResultAnnotations {
	s.OriginalText = &v
	return s
}

func (s *GetContractReviewResultResponseBodyResultAnnotations) SetParagraph(v string) *GetContractReviewResultResponseBodyResultAnnotations {
	s.Paragraph = &v
	return s
}

func (s *GetContractReviewResultResponseBodyResultAnnotations) SetRiskLevel(v string) *GetContractReviewResultResponseBodyResultAnnotations {
	s.RiskLevel = &v
	return s
}

func (s *GetContractReviewResultResponseBodyResultAnnotations) SetStatus(v bool) *GetContractReviewResultResponseBodyResultAnnotations {
	s.Status = &v
	return s
}

type GetContractReviewResultResponseBodyResultAnnotationsCommentTexts struct {
	Remark    *string `json:"remark,omitempty" xml:"remark,omitempty"`
	RiskLevel *string `json:"riskLevel,omitempty" xml:"riskLevel,omitempty"`
	Text      *string `json:"text,omitempty" xml:"text,omitempty"`
}

func (s GetContractReviewResultResponseBodyResultAnnotationsCommentTexts) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultResponseBodyResultAnnotationsCommentTexts) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultResponseBodyResultAnnotationsCommentTexts) SetRemark(v string) *GetContractReviewResultResponseBodyResultAnnotationsCommentTexts {
	s.Remark = &v
	return s
}

func (s *GetContractReviewResultResponseBodyResultAnnotationsCommentTexts) SetRiskLevel(v string) *GetContractReviewResultResponseBodyResultAnnotationsCommentTexts {
	s.RiskLevel = &v
	return s
}

func (s *GetContractReviewResultResponseBodyResultAnnotationsCommentTexts) SetText(v string) *GetContractReviewResultResponseBodyResultAnnotationsCommentTexts {
	s.Text = &v
	return s
}

type GetContractReviewResultResponseBodyResultSummary struct {
	RiskLevel *string `json:"riskLevel,omitempty" xml:"riskLevel,omitempty"`
	Summary   *string `json:"summary,omitempty" xml:"summary,omitempty"`
}

func (s GetContractReviewResultResponseBodyResultSummary) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultResponseBodyResultSummary) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultResponseBodyResultSummary) SetRiskLevel(v string) *GetContractReviewResultResponseBodyResultSummary {
	s.RiskLevel = &v
	return s
}

func (s *GetContractReviewResultResponseBodyResultSummary) SetSummary(v string) *GetContractReviewResultResponseBodyResultSummary {
	s.Summary = &v
	return s
}

type GetContractReviewResultResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetContractReviewResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetContractReviewResultResponse) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultResponse) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultResponse) SetHeaders(v map[string]*string) *GetContractReviewResultResponse {
	s.Headers = v
	return s
}

func (s *GetContractReviewResultResponse) SetStatusCode(v int32) *GetContractReviewResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetContractReviewResultResponse) SetBody(v *GetContractReviewResultResponseBody) *GetContractReviewResultResponse {
	s.Body = v
	return s
}

type GetContractReviewResultsHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetContractReviewResultsHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultsHeaders) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultsHeaders) SetCommonHeaders(v map[string]*string) *GetContractReviewResultsHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetContractReviewResultsHeaders) SetXAcsDingtalkAccessToken(v string) *GetContractReviewResultsHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetContractReviewResultsRequest struct {
	ReviewId  *string `json:"review_id,omitempty" xml:"review_id,omitempty"`
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
}

func (s GetContractReviewResultsRequest) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultsRequest) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultsRequest) SetReviewId(v string) *GetContractReviewResultsRequest {
	s.ReviewId = &v
	return s
}

func (s *GetContractReviewResultsRequest) SetSessionId(v string) *GetContractReviewResultsRequest {
	s.SessionId = &v
	return s
}

type GetContractReviewResultsResponseBody struct {
	Data *GetContractReviewResultsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
}

func (s GetContractReviewResultsResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultsResponseBody) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultsResponseBody) SetData(v *GetContractReviewResultsResponseBodyData) *GetContractReviewResultsResponseBody {
	s.Data = v
	return s
}

type GetContractReviewResultsResponseBodyData struct {
	AnnotatedExportUrl *string                                             `json:"annotated_export_url,omitempty" xml:"annotated_export_url,omitempty"`
	Message            *string                                             `json:"message,omitempty" xml:"message,omitempty"`
	Report             *GetContractReviewResultsResponseBodyDataReport     `json:"report,omitempty" xml:"report,omitempty" type:"Struct"`
	ReportExportUrl    *string                                             `json:"report_export_url,omitempty" xml:"report_export_url,omitempty"`
	ReviewId           *string                                             `json:"review_id,omitempty" xml:"review_id,omitempty"`
	RiskCounts         *GetContractReviewResultsResponseBodyDataRiskCounts `json:"risk_counts,omitempty" xml:"risk_counts,omitempty" type:"Struct"`
	Status             *string                                             `json:"status,omitempty" xml:"status,omitempty"`
	TotalRisks         *int64                                              `json:"total_risks,omitempty" xml:"total_risks,omitempty"`
	WebofficeUrl       *string                                             `json:"weboffice_url,omitempty" xml:"weboffice_url,omitempty"`
}

func (s GetContractReviewResultsResponseBodyData) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultsResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultsResponseBodyData) SetAnnotatedExportUrl(v string) *GetContractReviewResultsResponseBodyData {
	s.AnnotatedExportUrl = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyData) SetMessage(v string) *GetContractReviewResultsResponseBodyData {
	s.Message = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyData) SetReport(v *GetContractReviewResultsResponseBodyDataReport) *GetContractReviewResultsResponseBodyData {
	s.Report = v
	return s
}

func (s *GetContractReviewResultsResponseBodyData) SetReportExportUrl(v string) *GetContractReviewResultsResponseBodyData {
	s.ReportExportUrl = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyData) SetReviewId(v string) *GetContractReviewResultsResponseBodyData {
	s.ReviewId = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyData) SetRiskCounts(v *GetContractReviewResultsResponseBodyDataRiskCounts) *GetContractReviewResultsResponseBodyData {
	s.RiskCounts = v
	return s
}

func (s *GetContractReviewResultsResponseBodyData) SetStatus(v string) *GetContractReviewResultsResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyData) SetTotalRisks(v int64) *GetContractReviewResultsResponseBodyData {
	s.TotalRisks = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyData) SetWebofficeUrl(v string) *GetContractReviewResultsResponseBodyData {
	s.WebofficeUrl = &v
	return s
}

type GetContractReviewResultsResponseBodyDataReport struct {
	AllIssues             []*GetContractReviewResultsResponseBodyDataReportAllIssues `json:"all_issues,omitempty" xml:"all_issues,omitempty" type:"Repeated"`
	Conclusion            *string                                                    `json:"conclusion,omitempty" xml:"conclusion,omitempty"`
	CrossClauseFindings   []*string                                                  `json:"cross_clause_findings,omitempty" xml:"cross_clause_findings,omitempty" type:"Repeated"`
	DeterministicFindings []*string                                                  `json:"deterministic_findings,omitempty" xml:"deterministic_findings,omitempty" type:"Repeated"`
	FileName              *string                                                    `json:"file_name,omitempty" xml:"file_name,omitempty"`
	GeneratedAt           *string                                                    `json:"generated_at,omitempty" xml:"generated_at,omitempty"`
	MissingClauses        []*string                                                  `json:"missing_clauses,omitempty" xml:"missing_clauses,omitempty" type:"Repeated"`
	ReviewId              *string                                                    `json:"review_id,omitempty" xml:"review_id,omitempty"`
	RiskIssues            []*string                                                  `json:"risk_issues,omitempty" xml:"risk_issues,omitempty" type:"Repeated"`
	Summary               *GetContractReviewResultsResponseBodyDataReportSummary     `json:"summary,omitempty" xml:"summary,omitempty" type:"Struct"`
	Version               *string                                                    `json:"version,omitempty" xml:"version,omitempty"`
}

func (s GetContractReviewResultsResponseBodyDataReport) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultsResponseBodyDataReport) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultsResponseBodyDataReport) SetAllIssues(v []*GetContractReviewResultsResponseBodyDataReportAllIssues) *GetContractReviewResultsResponseBodyDataReport {
	s.AllIssues = v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReport) SetConclusion(v string) *GetContractReviewResultsResponseBodyDataReport {
	s.Conclusion = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReport) SetCrossClauseFindings(v []*string) *GetContractReviewResultsResponseBodyDataReport {
	s.CrossClauseFindings = v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReport) SetDeterministicFindings(v []*string) *GetContractReviewResultsResponseBodyDataReport {
	s.DeterministicFindings = v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReport) SetFileName(v string) *GetContractReviewResultsResponseBodyDataReport {
	s.FileName = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReport) SetGeneratedAt(v string) *GetContractReviewResultsResponseBodyDataReport {
	s.GeneratedAt = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReport) SetMissingClauses(v []*string) *GetContractReviewResultsResponseBodyDataReport {
	s.MissingClauses = v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReport) SetReviewId(v string) *GetContractReviewResultsResponseBodyDataReport {
	s.ReviewId = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReport) SetRiskIssues(v []*string) *GetContractReviewResultsResponseBodyDataReport {
	s.RiskIssues = v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReport) SetSummary(v *GetContractReviewResultsResponseBodyDataReportSummary) *GetContractReviewResultsResponseBodyDataReport {
	s.Summary = v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReport) SetVersion(v string) *GetContractReviewResultsResponseBodyDataReport {
	s.Version = &v
	return s
}

type GetContractReviewResultsResponseBodyDataReportAllIssues struct {
	Builtin           *bool   `json:"builtin,omitempty" xml:"builtin,omitempty"`
	CheckType         *string `json:"check_type,omitempty" xml:"check_type,omitempty"`
	ClauseLocation    *string `json:"clause_location,omitempty" xml:"clause_location,omitempty"`
	ClauseQuote       *string `json:"clause_quote,omitempty" xml:"clause_quote,omitempty"`
	Custom            *bool   `json:"custom,omitempty" xml:"custom,omitempty"`
	Fallback          *string `json:"fallback,omitempty" xml:"fallback,omitempty"`
	Id                *string `json:"id,omitempty" xml:"id,omitempty"`
	Impact            *string `json:"impact,omitempty" xml:"impact,omitempty"`
	LegalBasis        *string `json:"legal_basis,omitempty" xml:"legal_basis,omitempty"`
	Pack              *string `json:"pack,omitempty" xml:"pack,omitempty"`
	PracticeReference *string `json:"practice_reference,omitempty" xml:"practice_reference,omitempty"`
	Problem           *string `json:"problem,omitempty" xml:"problem,omitempty"`
	RevisionText      *string `json:"revision_text,omitempty" xml:"revision_text,omitempty"`
	RiskLevel         *string `json:"riskLevel,omitempty" xml:"riskLevel,omitempty"`
	RuleName          *string `json:"rule_name,omitempty" xml:"rule_name,omitempty"`
	Source            *string `json:"source,omitempty" xml:"source,omitempty"`
	Suggestion        *string `json:"suggestion,omitempty" xml:"suggestion,omitempty"`
	Tier              *string `json:"tier,omitempty" xml:"tier,omitempty"`
}

func (s GetContractReviewResultsResponseBodyDataReportAllIssues) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultsResponseBodyDataReportAllIssues) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetBuiltin(v bool) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.Builtin = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetCheckType(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.CheckType = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetClauseLocation(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.ClauseLocation = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetClauseQuote(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.ClauseQuote = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetCustom(v bool) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.Custom = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetFallback(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.Fallback = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetId(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.Id = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetImpact(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.Impact = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetLegalBasis(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.LegalBasis = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetPack(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.Pack = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetPracticeReference(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.PracticeReference = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetProblem(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.Problem = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetRevisionText(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.RevisionText = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetRiskLevel(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.RiskLevel = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetRuleName(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.RuleName = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetSource(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.Source = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetSuggestion(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.Suggestion = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportAllIssues) SetTier(v string) *GetContractReviewResultsResponseBodyDataReportAllIssues {
	s.Tier = &v
	return s
}

type GetContractReviewResultsResponseBodyDataReportSummary struct {
	ContractType       *string `json:"contract_type,omitempty" xml:"contract_type,omitempty"`
	CrossClauseCount   *int64  `json:"cross_clause_count,omitempty" xml:"cross_clause_count,omitempty"`
	DeterministicCount *int64  `json:"deterministic_count,omitempty" xml:"deterministic_count,omitempty"`
	FormalHintCount    *int64  `json:"formal_hint_count,omitempty" xml:"formal_hint_count,omitempty"`
	HardIssueCount     *int64  `json:"hard_issue_count,omitempty" xml:"hard_issue_count,omitempty"`
	High               *int64  `json:"high,omitempty" xml:"high,omitempty"`
	IssueCount         *int64  `json:"issue_count,omitempty" xml:"issue_count,omitempty"`
	Low                *int64  `json:"low,omitempty" xml:"low,omitempty"`
	Medium             *int64  `json:"medium,omitempty" xml:"medium,omitempty"`
	MissingClauseCount *int64  `json:"missing_clause_count,omitempty" xml:"missing_clause_count,omitempty"`
	OverallRiskLevel   *string `json:"overall_risk_level,omitempty" xml:"overall_risk_level,omitempty"`
	RiskIssueCount     *int64  `json:"risk_issue_count,omitempty" xml:"risk_issue_count,omitempty"`
	Scale              *string `json:"scale,omitempty" xml:"scale,omitempty"`
	Standpoint         *string `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s GetContractReviewResultsResponseBodyDataReportSummary) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultsResponseBodyDataReportSummary) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetContractType(v string) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.ContractType = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetCrossClauseCount(v int64) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.CrossClauseCount = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetDeterministicCount(v int64) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.DeterministicCount = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetFormalHintCount(v int64) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.FormalHintCount = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetHardIssueCount(v int64) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.HardIssueCount = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetHigh(v int64) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.High = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetIssueCount(v int64) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.IssueCount = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetLow(v int64) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.Low = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetMedium(v int64) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.Medium = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetMissingClauseCount(v int64) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.MissingClauseCount = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetOverallRiskLevel(v string) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.OverallRiskLevel = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetRiskIssueCount(v int64) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.RiskIssueCount = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetScale(v string) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.Scale = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataReportSummary) SetStandpoint(v string) *GetContractReviewResultsResponseBodyDataReportSummary {
	s.Standpoint = &v
	return s
}

type GetContractReviewResultsResponseBodyDataRiskCounts struct {
	High   *int64 `json:"high,omitempty" xml:"high,omitempty"`
	Low    *int64 `json:"low,omitempty" xml:"low,omitempty"`
	Medium *int64 `json:"medium,omitempty" xml:"medium,omitempty"`
}

func (s GetContractReviewResultsResponseBodyDataRiskCounts) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultsResponseBodyDataRiskCounts) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultsResponseBodyDataRiskCounts) SetHigh(v int64) *GetContractReviewResultsResponseBodyDataRiskCounts {
	s.High = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataRiskCounts) SetLow(v int64) *GetContractReviewResultsResponseBodyDataRiskCounts {
	s.Low = &v
	return s
}

func (s *GetContractReviewResultsResponseBodyDataRiskCounts) SetMedium(v int64) *GetContractReviewResultsResponseBodyDataRiskCounts {
	s.Medium = &v
	return s
}

type GetContractReviewResultsResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetContractReviewResultsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetContractReviewResultsResponse) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewResultsResponse) GoString() string {
	return s.String()
}

func (s *GetContractReviewResultsResponse) SetHeaders(v map[string]*string) *GetContractReviewResultsResponse {
	s.Headers = v
	return s
}

func (s *GetContractReviewResultsResponse) SetStatusCode(v int32) *GetContractReviewResultsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetContractReviewResultsResponse) SetBody(v *GetContractReviewResultsResponseBody) *GetContractReviewResultsResponse {
	s.Body = v
	return s
}

type GetContractReviewStatusHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetContractReviewStatusHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewStatusHeaders) GoString() string {
	return s.String()
}

func (s *GetContractReviewStatusHeaders) SetCommonHeaders(v map[string]*string) *GetContractReviewStatusHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetContractReviewStatusHeaders) SetXAcsDingtalkAccessToken(v string) *GetContractReviewStatusHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetContractReviewStatusRequest struct {
	ReviewId *string `json:"review_id,omitempty" xml:"review_id,omitempty"`
	// This parameter is required.
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
}

func (s GetContractReviewStatusRequest) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewStatusRequest) GoString() string {
	return s.String()
}

func (s *GetContractReviewStatusRequest) SetReviewId(v string) *GetContractReviewStatusRequest {
	s.ReviewId = &v
	return s
}

func (s *GetContractReviewStatusRequest) SetSessionId(v string) *GetContractReviewStatusRequest {
	s.SessionId = &v
	return s
}

type GetContractReviewStatusResponseBody struct {
	Data *GetContractReviewStatusResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
}

func (s GetContractReviewStatusResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewStatusResponseBody) GoString() string {
	return s.String()
}

func (s *GetContractReviewStatusResponseBody) SetData(v *GetContractReviewStatusResponseBodyData) *GetContractReviewStatusResponseBody {
	s.Data = v
	return s
}

type GetContractReviewStatusResponseBodyData struct {
	Message      *string                                            `json:"message,omitempty" xml:"message,omitempty"`
	ProgressPct  *int64                                             `json:"progress_pct,omitempty" xml:"progress_pct,omitempty"`
	ReviewId     *string                                            `json:"review_id,omitempty" xml:"review_id,omitempty"`
	RiskCounts   *GetContractReviewStatusResponseBodyDataRiskCounts `json:"risk_counts,omitempty" xml:"risk_counts,omitempty" type:"Struct"`
	Status       *string                                            `json:"status,omitempty" xml:"status,omitempty"`
	TopRisks     []*GetContractReviewStatusResponseBodyDataTopRisks `json:"top_risks,omitempty" xml:"top_risks,omitempty" type:"Repeated"`
	WebofficeUrl *string                                            `json:"weboffice_url,omitempty" xml:"weboffice_url,omitempty"`
}

func (s GetContractReviewStatusResponseBodyData) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewStatusResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetContractReviewStatusResponseBodyData) SetMessage(v string) *GetContractReviewStatusResponseBodyData {
	s.Message = &v
	return s
}

func (s *GetContractReviewStatusResponseBodyData) SetProgressPct(v int64) *GetContractReviewStatusResponseBodyData {
	s.ProgressPct = &v
	return s
}

func (s *GetContractReviewStatusResponseBodyData) SetReviewId(v string) *GetContractReviewStatusResponseBodyData {
	s.ReviewId = &v
	return s
}

func (s *GetContractReviewStatusResponseBodyData) SetRiskCounts(v *GetContractReviewStatusResponseBodyDataRiskCounts) *GetContractReviewStatusResponseBodyData {
	s.RiskCounts = v
	return s
}

func (s *GetContractReviewStatusResponseBodyData) SetStatus(v string) *GetContractReviewStatusResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetContractReviewStatusResponseBodyData) SetTopRisks(v []*GetContractReviewStatusResponseBodyDataTopRisks) *GetContractReviewStatusResponseBodyData {
	s.TopRisks = v
	return s
}

func (s *GetContractReviewStatusResponseBodyData) SetWebofficeUrl(v string) *GetContractReviewStatusResponseBodyData {
	s.WebofficeUrl = &v
	return s
}

type GetContractReviewStatusResponseBodyDataRiskCounts struct {
	High   *int64 `json:"high,omitempty" xml:"high,omitempty"`
	Low    *int64 `json:"low,omitempty" xml:"low,omitempty"`
	Medium *int64 `json:"medium,omitempty" xml:"medium,omitempty"`
}

func (s GetContractReviewStatusResponseBodyDataRiskCounts) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewStatusResponseBodyDataRiskCounts) GoString() string {
	return s.String()
}

func (s *GetContractReviewStatusResponseBodyDataRiskCounts) SetHigh(v int64) *GetContractReviewStatusResponseBodyDataRiskCounts {
	s.High = &v
	return s
}

func (s *GetContractReviewStatusResponseBodyDataRiskCounts) SetLow(v int64) *GetContractReviewStatusResponseBodyDataRiskCounts {
	s.Low = &v
	return s
}

func (s *GetContractReviewStatusResponseBodyDataRiskCounts) SetMedium(v int64) *GetContractReviewStatusResponseBodyDataRiskCounts {
	s.Medium = &v
	return s
}

type GetContractReviewStatusResponseBodyDataTopRisks struct {
	Level      *string `json:"level,omitempty" xml:"level,omitempty"`
	Suggestion *string `json:"suggestion,omitempty" xml:"suggestion,omitempty"`
	Title      *string `json:"title,omitempty" xml:"title,omitempty"`
}

func (s GetContractReviewStatusResponseBodyDataTopRisks) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewStatusResponseBodyDataTopRisks) GoString() string {
	return s.String()
}

func (s *GetContractReviewStatusResponseBodyDataTopRisks) SetLevel(v string) *GetContractReviewStatusResponseBodyDataTopRisks {
	s.Level = &v
	return s
}

func (s *GetContractReviewStatusResponseBodyDataTopRisks) SetSuggestion(v string) *GetContractReviewStatusResponseBodyDataTopRisks {
	s.Suggestion = &v
	return s
}

func (s *GetContractReviewStatusResponseBodyDataTopRisks) SetTitle(v string) *GetContractReviewStatusResponseBodyDataTopRisks {
	s.Title = &v
	return s
}

type GetContractReviewStatusResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetContractReviewStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetContractReviewStatusResponse) String() string {
	return tea.Prettify(s)
}

func (s GetContractReviewStatusResponse) GoString() string {
	return s.String()
}

func (s *GetContractReviewStatusResponse) SetHeaders(v map[string]*string) *GetContractReviewStatusResponse {
	s.Headers = v
	return s
}

func (s *GetContractReviewStatusResponse) SetStatusCode(v int32) *GetContractReviewStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *GetContractReviewStatusResponse) SetBody(v *GetContractReviewStatusResponseBody) *GetContractReviewStatusResponse {
	s.Body = v
	return s
}

type GetContractSubjectRiskResultHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetContractSubjectRiskResultHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetContractSubjectRiskResultHeaders) GoString() string {
	return s.String()
}

func (s *GetContractSubjectRiskResultHeaders) SetCommonHeaders(v map[string]*string) *GetContractSubjectRiskResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetContractSubjectRiskResultHeaders) SetXAcsDingtalkAccessToken(v string) *GetContractSubjectRiskResultHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetContractSubjectRiskResultRequest struct {
	ReviewType *string `json:"reviewType,omitempty" xml:"reviewType,omitempty"`
	TaskId     *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s GetContractSubjectRiskResultRequest) String() string {
	return tea.Prettify(s)
}

func (s GetContractSubjectRiskResultRequest) GoString() string {
	return s.String()
}

func (s *GetContractSubjectRiskResultRequest) SetReviewType(v string) *GetContractSubjectRiskResultRequest {
	s.ReviewType = &v
	return s
}

func (s *GetContractSubjectRiskResultRequest) SetTaskId(v string) *GetContractSubjectRiskResultRequest {
	s.TaskId = &v
	return s
}

type GetContractSubjectRiskResultResponseBody struct {
	SubjectRiskResponses []*GetContractSubjectRiskResultResponseBodySubjectRiskResponses `json:"subjectRiskResponses,omitempty" xml:"subjectRiskResponses,omitempty" type:"Repeated"`
	Success              *bool                                                           `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetContractSubjectRiskResultResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetContractSubjectRiskResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetContractSubjectRiskResultResponseBody) SetSubjectRiskResponses(v []*GetContractSubjectRiskResultResponseBodySubjectRiskResponses) *GetContractSubjectRiskResultResponseBody {
	s.SubjectRiskResponses = v
	return s
}

func (s *GetContractSubjectRiskResultResponseBody) SetSuccess(v bool) *GetContractSubjectRiskResultResponseBody {
	s.Success = &v
	return s
}

type GetContractSubjectRiskResultResponseBodySubjectRiskResponses struct {
	SubjectBaseInfoResponse *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse `json:"subjectBaseInfoResponse,omitempty" xml:"subjectBaseInfoResponse,omitempty" type:"Struct"`
	SubjectName             *string                                                                              `json:"subjectName,omitempty" xml:"subjectName,omitempty"`
	SubjectRiskListResponse *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse `json:"subjectRiskListResponse,omitempty" xml:"subjectRiskListResponse,omitempty" type:"Struct"`
}

func (s GetContractSubjectRiskResultResponseBodySubjectRiskResponses) String() string {
	return tea.Prettify(s)
}

func (s GetContractSubjectRiskResultResponseBodySubjectRiskResponses) GoString() string {
	return s.String()
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponses) SetSubjectBaseInfoResponse(v *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) *GetContractSubjectRiskResultResponseBodySubjectRiskResponses {
	s.SubjectBaseInfoResponse = v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponses) SetSubjectName(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponses {
	s.SubjectName = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponses) SetSubjectRiskListResponse(v *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse) *GetContractSubjectRiskResultResponseBodySubjectRiskResponses {
	s.SubjectRiskListResponse = v
	return s
}

type GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse struct {
	AboveScale            *string                                                                                         `json:"aboveScale,omitempty" xml:"aboveScale,omitempty"`
	ActualCapital         *string                                                                                         `json:"actualCapital,omitempty" xml:"actualCapital,omitempty"`
	ActualCapitalCurrency *string                                                                                         `json:"actualCapitalCurrency,omitempty" xml:"actualCapitalCurrency,omitempty"`
	Alias                 *string                                                                                         `json:"alias,omitempty" xml:"alias,omitempty"`
	ApprovedTime          *int64                                                                                          `json:"approvedTime,omitempty" xml:"approvedTime,omitempty"`
	Base                  *string                                                                                         `json:"base,omitempty" xml:"base,omitempty"`
	BenNumber             *string                                                                                         `json:"benNumber,omitempty" xml:"benNumber,omitempty"`
	BondName              *string                                                                                         `json:"bondName,omitempty" xml:"bondName,omitempty"`
	BondNum               *string                                                                                         `json:"bondNum,omitempty" xml:"bondNum,omitempty"`
	BondType              *string                                                                                         `json:"bondType,omitempty" xml:"bondType,omitempty"`
	BusinessScope         *string                                                                                         `json:"businessScope,omitempty" xml:"businessScope,omitempty"`
	CancelDate            *int64                                                                                          `json:"cancelDate,omitempty" xml:"cancelDate,omitempty"`
	CancelReason          *string                                                                                         `json:"cancelReason,omitempty" xml:"cancelReason,omitempty"`
	City                  *string                                                                                         `json:"city,omitempty" xml:"city,omitempty"`
	CompanyOrgType        *string                                                                                         `json:"companyOrgType,omitempty" xml:"companyOrgType,omitempty"`
	CreditCode            *string                                                                                         `json:"creditCode,omitempty" xml:"creditCode,omitempty"`
	District              *string                                                                                         `json:"district,omitempty" xml:"district,omitempty"`
	DistrictCode          *string                                                                                         `json:"districtCode,omitempty" xml:"districtCode,omitempty"`
	EconomicFunctionZone1 *string                                                                                         `json:"economicFunctionZone1,omitempty" xml:"economicFunctionZone1,omitempty"`
	EconomicFunctionZone2 *string                                                                                         `json:"economicFunctionZone2,omitempty" xml:"economicFunctionZone2,omitempty"`
	Email                 *string                                                                                         `json:"email,omitempty" xml:"email,omitempty"`
	EmailList             *string                                                                                         `json:"emailList,omitempty" xml:"emailList,omitempty"`
	EstablishTime         *int64                                                                                          `json:"establishTime,omitempty" xml:"establishTime,omitempty"`
	FromTime              *int64                                                                                          `json:"fromTime,omitempty" xml:"fromTime,omitempty"`
	HistoryNameList       []*string                                                                                       `json:"historyNameList,omitempty" xml:"historyNameList,omitempty" type:"Repeated"`
	HistoryNames          *string                                                                                         `json:"historyNames,omitempty" xml:"historyNames,omitempty"`
	Id                    *int64                                                                                          `json:"id,omitempty" xml:"id,omitempty"`
	Industry              *string                                                                                         `json:"industry,omitempty" xml:"industry,omitempty"`
	IndustryAll           *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll `json:"industryAll,omitempty" xml:"industryAll,omitempty" type:"Struct"`
	IsMicroEnt            *int32                                                                                          `json:"isMicroEnt,omitempty" xml:"isMicroEnt,omitempty"`
	LegalPersonName       *string                                                                                         `json:"legalPersonName,omitempty" xml:"legalPersonName,omitempty"`
	Name                  *string                                                                                         `json:"name,omitempty" xml:"name,omitempty"`
	NumberSource          *string                                                                                         `json:"numberSource,omitempty" xml:"numberSource,omitempty"`
	NumberType            *string                                                                                         `json:"numberType,omitempty" xml:"numberType,omitempty"`
	OrgNumber             *string                                                                                         `json:"orgNumber,omitempty" xml:"orgNumber,omitempty"`
	PercentileScore       *int32                                                                                          `json:"percentileScore,omitempty" xml:"percentileScore,omitempty"`
	PhoneNumber           *string                                                                                         `json:"phoneNumber,omitempty" xml:"phoneNumber,omitempty"`
	Property3             *string                                                                                         `json:"property3,omitempty" xml:"property3,omitempty"`
	RegCapital            *string                                                                                         `json:"regCapital,omitempty" xml:"regCapital,omitempty"`
	RegCapitalCurrency    *string                                                                                         `json:"regCapitalCurrency,omitempty" xml:"regCapitalCurrency,omitempty"`
	RegInstitute          *string                                                                                         `json:"regInstitute,omitempty" xml:"regInstitute,omitempty"`
	RegLocation           *string                                                                                         `json:"regLocation,omitempty" xml:"regLocation,omitempty"`
	RegLocationHalfWidth  *string                                                                                         `json:"regLocationHalfWidth,omitempty" xml:"regLocationHalfWidth,omitempty"`
	RegNumber             *string                                                                                         `json:"regNumber,omitempty" xml:"regNumber,omitempty"`
	RegStatus             *string                                                                                         `json:"regStatus,omitempty" xml:"regStatus,omitempty"`
	RevokeDate            *int64                                                                                          `json:"revokeDate,omitempty" xml:"revokeDate,omitempty"`
	RevokeReason          *string                                                                                         `json:"revokeReason,omitempty" xml:"revokeReason,omitempty"`
	SocialStaffNum        *int64                                                                                          `json:"socialStaffNum,omitempty" xml:"socialStaffNum,omitempty"`
	StaffNumRange         *string                                                                                         `json:"staffNumRange,omitempty" xml:"staffNumRange,omitempty"`
	Tags                  *string                                                                                         `json:"tags,omitempty" xml:"tags,omitempty"`
	TaxNumber             *string                                                                                         `json:"taxNumber,omitempty" xml:"taxNumber,omitempty"`
	ToTime                *int64                                                                                          `json:"toTime,omitempty" xml:"toTime,omitempty"`
	Type                  *int32                                                                                          `json:"type,omitempty" xml:"type,omitempty"`
	UpdateTimes           *int64                                                                                          `json:"updateTimes,omitempty" xml:"updateTimes,omitempty"`
	UsedBondName          *string                                                                                         `json:"usedBondName,omitempty" xml:"usedBondName,omitempty"`
	WebsiteList           *string                                                                                         `json:"websiteList,omitempty" xml:"websiteList,omitempty"`
}

func (s GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) String() string {
	return tea.Prettify(s)
}

func (s GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) GoString() string {
	return s.String()
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetAboveScale(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.AboveScale = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetActualCapital(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.ActualCapital = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetActualCapitalCurrency(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.ActualCapitalCurrency = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetAlias(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.Alias = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetApprovedTime(v int64) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.ApprovedTime = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetBase(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.Base = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetBenNumber(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.BenNumber = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetBondName(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.BondName = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetBondNum(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.BondNum = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetBondType(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.BondType = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetBusinessScope(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.BusinessScope = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetCancelDate(v int64) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.CancelDate = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetCancelReason(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.CancelReason = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetCity(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.City = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetCompanyOrgType(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.CompanyOrgType = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetCreditCode(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.CreditCode = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetDistrict(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.District = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetDistrictCode(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.DistrictCode = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetEconomicFunctionZone1(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.EconomicFunctionZone1 = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetEconomicFunctionZone2(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.EconomicFunctionZone2 = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetEmail(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.Email = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetEmailList(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.EmailList = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetEstablishTime(v int64) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.EstablishTime = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetFromTime(v int64) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.FromTime = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetHistoryNameList(v []*string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.HistoryNameList = v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetHistoryNames(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.HistoryNames = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetId(v int64) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.Id = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetIndustry(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.Industry = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetIndustryAll(v *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.IndustryAll = v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetIsMicroEnt(v int32) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.IsMicroEnt = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetLegalPersonName(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.LegalPersonName = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetName(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.Name = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetNumberSource(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.NumberSource = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetNumberType(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.NumberType = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetOrgNumber(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.OrgNumber = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetPercentileScore(v int32) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.PercentileScore = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetPhoneNumber(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.PhoneNumber = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetProperty3(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.Property3 = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetRegCapital(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.RegCapital = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetRegCapitalCurrency(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.RegCapitalCurrency = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetRegInstitute(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.RegInstitute = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetRegLocation(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.RegLocation = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetRegLocationHalfWidth(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.RegLocationHalfWidth = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetRegNumber(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.RegNumber = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetRegStatus(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.RegStatus = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetRevokeDate(v int64) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.RevokeDate = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetRevokeReason(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.RevokeReason = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetSocialStaffNum(v int64) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.SocialStaffNum = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetStaffNumRange(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.StaffNumRange = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetTags(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.Tags = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetTaxNumber(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.TaxNumber = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetToTime(v int64) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.ToTime = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetType(v int32) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.Type = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetUpdateTimes(v int64) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.UpdateTimes = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetUsedBondName(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.UsedBondName = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse) SetWebsiteList(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponse {
	s.WebsiteList = &v
	return s
}

type GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll struct {
	Category           *string `json:"category,omitempty" xml:"category,omitempty"`
	CategoryBig        *string `json:"categoryBig,omitempty" xml:"categoryBig,omitempty"`
	CategoryCodeFirst  *string `json:"categoryCodeFirst,omitempty" xml:"categoryCodeFirst,omitempty"`
	CategoryCodeFourth *string `json:"categoryCodeFourth,omitempty" xml:"categoryCodeFourth,omitempty"`
	CategoryCodeSecond *string `json:"categoryCodeSecond,omitempty" xml:"categoryCodeSecond,omitempty"`
	CategoryCodeThird  *string `json:"categoryCodeThird,omitempty" xml:"categoryCodeThird,omitempty"`
	CategoryMiddle     *string `json:"categoryMiddle,omitempty" xml:"categoryMiddle,omitempty"`
	CategorySmall      *string `json:"categorySmall,omitempty" xml:"categorySmall,omitempty"`
}

func (s GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll) String() string {
	return tea.Prettify(s)
}

func (s GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll) GoString() string {
	return s.String()
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll) SetCategory(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll {
	s.Category = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll) SetCategoryBig(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll {
	s.CategoryBig = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll) SetCategoryCodeFirst(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll {
	s.CategoryCodeFirst = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll) SetCategoryCodeFourth(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll {
	s.CategoryCodeFourth = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll) SetCategoryCodeSecond(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll {
	s.CategoryCodeSecond = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll) SetCategoryCodeThird(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll {
	s.CategoryCodeThird = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll) SetCategoryMiddle(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll {
	s.CategoryMiddle = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll) SetCategorySmall(v string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectBaseInfoResponseIndustryAll {
	s.CategorySmall = &v
	return s
}

type GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse struct {
	IsSubjectExist  *bool                  `json:"isSubjectExist,omitempty" xml:"isSubjectExist,omitempty"`
	RiskTypes       []*string              `json:"riskTypes,omitempty" xml:"riskTypes,omitempty" type:"Repeated"`
	Risks           map[string]interface{} `json:"risks,omitempty" xml:"risks,omitempty"`
	TotalRiskNumber *int32                 `json:"totalRiskNumber,omitempty" xml:"totalRiskNumber,omitempty"`
}

func (s GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse) String() string {
	return tea.Prettify(s)
}

func (s GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse) GoString() string {
	return s.String()
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse) SetIsSubjectExist(v bool) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse {
	s.IsSubjectExist = &v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse) SetRiskTypes(v []*string) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse {
	s.RiskTypes = v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse) SetRisks(v map[string]interface{}) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse {
	s.Risks = v
	return s
}

func (s *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse) SetTotalRiskNumber(v int32) *GetContractSubjectRiskResultResponseBodySubjectRiskResponsesSubjectRiskListResponse {
	s.TotalRiskNumber = &v
	return s
}

type GetContractSubjectRiskResultResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetContractSubjectRiskResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetContractSubjectRiskResultResponse) String() string {
	return tea.Prettify(s)
}

func (s GetContractSubjectRiskResultResponse) GoString() string {
	return s.String()
}

func (s *GetContractSubjectRiskResultResponse) SetHeaders(v map[string]*string) *GetContractSubjectRiskResultResponse {
	s.Headers = v
	return s
}

func (s *GetContractSubjectRiskResultResponse) SetStatusCode(v int32) *GetContractSubjectRiskResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetContractSubjectRiskResultResponse) SetBody(v *GetContractSubjectRiskResultResponseBody) *GetContractSubjectRiskResultResponse {
	s.Body = v
	return s
}

type GetFileDownloadUrlHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetFileDownloadUrlHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetFileDownloadUrlHeaders) GoString() string {
	return s.String()
}

func (s *GetFileDownloadUrlHeaders) SetCommonHeaders(v map[string]*string) *GetFileDownloadUrlHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetFileDownloadUrlHeaders) SetXAcsDingtalkAccessToken(v string) *GetFileDownloadUrlHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetFileDownloadUrlRequest struct {
	BizFlowId  *string `json:"bizFlowId,omitempty" xml:"bizFlowId,omitempty"`
	FileId     *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	RequestId  *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	SignFlowId *string `json:"signFlowId,omitempty" xml:"signFlowId,omitempty"`
}

func (s GetFileDownloadUrlRequest) String() string {
	return tea.Prettify(s)
}

func (s GetFileDownloadUrlRequest) GoString() string {
	return s.String()
}

func (s *GetFileDownloadUrlRequest) SetBizFlowId(v string) *GetFileDownloadUrlRequest {
	s.BizFlowId = &v
	return s
}

func (s *GetFileDownloadUrlRequest) SetFileId(v string) *GetFileDownloadUrlRequest {
	s.FileId = &v
	return s
}

func (s *GetFileDownloadUrlRequest) SetRequestId(v string) *GetFileDownloadUrlRequest {
	s.RequestId = &v
	return s
}

func (s *GetFileDownloadUrlRequest) SetSignFlowId(v string) *GetFileDownloadUrlRequest {
	s.SignFlowId = &v
	return s
}

type GetFileDownloadUrlResponseBody struct {
	Result  *GetFileDownloadUrlResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                 `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetFileDownloadUrlResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetFileDownloadUrlResponseBody) GoString() string {
	return s.String()
}

func (s *GetFileDownloadUrlResponseBody) SetResult(v *GetFileDownloadUrlResponseBodyResult) *GetFileDownloadUrlResponseBody {
	s.Result = v
	return s
}

func (s *GetFileDownloadUrlResponseBody) SetSuccess(v bool) *GetFileDownloadUrlResponseBody {
	s.Success = &v
	return s
}

type GetFileDownloadUrlResponseBodyResult struct {
	Data      *GetFileDownloadUrlResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                   `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetFileDownloadUrlResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s GetFileDownloadUrlResponseBodyResult) GoString() string {
	return s.String()
}

func (s *GetFileDownloadUrlResponseBodyResult) SetData(v *GetFileDownloadUrlResponseBodyResultData) *GetFileDownloadUrlResponseBodyResult {
	s.Data = v
	return s
}

func (s *GetFileDownloadUrlResponseBodyResult) SetRequestId(v string) *GetFileDownloadUrlResponseBodyResult {
	s.RequestId = &v
	return s
}

type GetFileDownloadUrlResponseBodyResultData struct {
	Attachment []*GetFileDownloadUrlResponseBodyResultDataAttachment `json:"attachment,omitempty" xml:"attachment,omitempty" type:"Repeated"`
	SignDocs   []*GetFileDownloadUrlResponseBodyResultDataSignDocs   `json:"signDocs,omitempty" xml:"signDocs,omitempty" type:"Repeated"`
	SignFlowId *string                                               `json:"signFlowId,omitempty" xml:"signFlowId,omitempty"`
}

func (s GetFileDownloadUrlResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s GetFileDownloadUrlResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *GetFileDownloadUrlResponseBodyResultData) SetAttachment(v []*GetFileDownloadUrlResponseBodyResultDataAttachment) *GetFileDownloadUrlResponseBodyResultData {
	s.Attachment = v
	return s
}

func (s *GetFileDownloadUrlResponseBodyResultData) SetSignDocs(v []*GetFileDownloadUrlResponseBodyResultDataSignDocs) *GetFileDownloadUrlResponseBodyResultData {
	s.SignDocs = v
	return s
}

func (s *GetFileDownloadUrlResponseBodyResultData) SetSignFlowId(v string) *GetFileDownloadUrlResponseBodyResultData {
	s.SignFlowId = &v
	return s
}

type GetFileDownloadUrlResponseBodyResultDataAttachment struct {
	DownloadUrl   *string `json:"downloadUrl,omitempty" xml:"downloadUrl,omitempty"`
	FileId        *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName      *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileStatus    *string `json:"fileStatus,omitempty" xml:"fileStatus,omitempty"`
	UrlExpireTime *int64  `json:"urlExpireTime,omitempty" xml:"urlExpireTime,omitempty"`
}

func (s GetFileDownloadUrlResponseBodyResultDataAttachment) String() string {
	return tea.Prettify(s)
}

func (s GetFileDownloadUrlResponseBodyResultDataAttachment) GoString() string {
	return s.String()
}

func (s *GetFileDownloadUrlResponseBodyResultDataAttachment) SetDownloadUrl(v string) *GetFileDownloadUrlResponseBodyResultDataAttachment {
	s.DownloadUrl = &v
	return s
}

func (s *GetFileDownloadUrlResponseBodyResultDataAttachment) SetFileId(v string) *GetFileDownloadUrlResponseBodyResultDataAttachment {
	s.FileId = &v
	return s
}

func (s *GetFileDownloadUrlResponseBodyResultDataAttachment) SetFileName(v string) *GetFileDownloadUrlResponseBodyResultDataAttachment {
	s.FileName = &v
	return s
}

func (s *GetFileDownloadUrlResponseBodyResultDataAttachment) SetFileStatus(v string) *GetFileDownloadUrlResponseBodyResultDataAttachment {
	s.FileStatus = &v
	return s
}

func (s *GetFileDownloadUrlResponseBodyResultDataAttachment) SetUrlExpireTime(v int64) *GetFileDownloadUrlResponseBodyResultDataAttachment {
	s.UrlExpireTime = &v
	return s
}

type GetFileDownloadUrlResponseBodyResultDataSignDocs struct {
	DownloadUrl   *string `json:"downloadUrl,omitempty" xml:"downloadUrl,omitempty"`
	FileId        *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName      *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileStatus    *string `json:"fileStatus,omitempty" xml:"fileStatus,omitempty"`
	UrlExpireTime *int64  `json:"urlExpireTime,omitempty" xml:"urlExpireTime,omitempty"`
}

func (s GetFileDownloadUrlResponseBodyResultDataSignDocs) String() string {
	return tea.Prettify(s)
}

func (s GetFileDownloadUrlResponseBodyResultDataSignDocs) GoString() string {
	return s.String()
}

func (s *GetFileDownloadUrlResponseBodyResultDataSignDocs) SetDownloadUrl(v string) *GetFileDownloadUrlResponseBodyResultDataSignDocs {
	s.DownloadUrl = &v
	return s
}

func (s *GetFileDownloadUrlResponseBodyResultDataSignDocs) SetFileId(v string) *GetFileDownloadUrlResponseBodyResultDataSignDocs {
	s.FileId = &v
	return s
}

func (s *GetFileDownloadUrlResponseBodyResultDataSignDocs) SetFileName(v string) *GetFileDownloadUrlResponseBodyResultDataSignDocs {
	s.FileName = &v
	return s
}

func (s *GetFileDownloadUrlResponseBodyResultDataSignDocs) SetFileStatus(v string) *GetFileDownloadUrlResponseBodyResultDataSignDocs {
	s.FileStatus = &v
	return s
}

func (s *GetFileDownloadUrlResponseBodyResultDataSignDocs) SetUrlExpireTime(v int64) *GetFileDownloadUrlResponseBodyResultDataSignDocs {
	s.UrlExpireTime = &v
	return s
}

type GetFileDownloadUrlResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetFileDownloadUrlResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetFileDownloadUrlResponse) String() string {
	return tea.Prettify(s)
}

func (s GetFileDownloadUrlResponse) GoString() string {
	return s.String()
}

func (s *GetFileDownloadUrlResponse) SetHeaders(v map[string]*string) *GetFileDownloadUrlResponse {
	s.Headers = v
	return s
}

func (s *GetFileDownloadUrlResponse) SetStatusCode(v int32) *GetFileDownloadUrlResponse {
	s.StatusCode = &v
	return s
}

func (s *GetFileDownloadUrlResponse) SetBody(v *GetFileDownloadUrlResponseBody) *GetFileDownloadUrlResponse {
	s.Body = v
	return s
}

type GetReviewChecklistHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s GetReviewChecklistHeaders) String() string {
	return tea.Prettify(s)
}

func (s GetReviewChecklistHeaders) GoString() string {
	return s.String()
}

func (s *GetReviewChecklistHeaders) SetCommonHeaders(v map[string]*string) *GetReviewChecklistHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetReviewChecklistHeaders) SetXAcsDingtalkAccessToken(v string) *GetReviewChecklistHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type GetReviewChecklistRequest struct {
}

func (s GetReviewChecklistRequest) String() string {
	return tea.Prettify(s)
}

func (s GetReviewChecklistRequest) GoString() string {
	return s.String()
}

type GetReviewChecklistResponseBody struct {
	Data *GetReviewChecklistResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
}

func (s GetReviewChecklistResponseBody) String() string {
	return tea.Prettify(s)
}

func (s GetReviewChecklistResponseBody) GoString() string {
	return s.String()
}

func (s *GetReviewChecklistResponseBody) SetData(v *GetReviewChecklistResponseBodyData) *GetReviewChecklistResponseBody {
	s.Data = v
	return s
}

type GetReviewChecklistResponseBodyData struct {
	Checklist *GetReviewChecklistResponseBodyDataChecklist `json:"checklist,omitempty" xml:"checklist,omitempty" type:"Struct"`
}

func (s GetReviewChecklistResponseBodyData) String() string {
	return tea.Prettify(s)
}

func (s GetReviewChecklistResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetReviewChecklistResponseBodyData) SetChecklist(v *GetReviewChecklistResponseBodyDataChecklist) *GetReviewChecklistResponseBodyData {
	s.Checklist = v
	return s
}

type GetReviewChecklistResponseBodyDataChecklist struct {
	CreatedAt *string                                             `json:"created_at,omitempty" xml:"created_at,omitempty"`
	Id        *string                                             `json:"id,omitempty" xml:"id,omitempty"`
	Name      *string                                             `json:"name,omitempty" xml:"name,omitempty"`
	Rules     []*GetReviewChecklistResponseBodyDataChecklistRules `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
	UpdatedAt *string                                             `json:"updated_at,omitempty" xml:"updated_at,omitempty"`
	Version   *int64                                              `json:"version,omitempty" xml:"version,omitempty"`
}

func (s GetReviewChecklistResponseBodyDataChecklist) String() string {
	return tea.Prettify(s)
}

func (s GetReviewChecklistResponseBodyDataChecklist) GoString() string {
	return s.String()
}

func (s *GetReviewChecklistResponseBodyDataChecklist) SetCreatedAt(v string) *GetReviewChecklistResponseBodyDataChecklist {
	s.CreatedAt = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklist) SetId(v string) *GetReviewChecklistResponseBodyDataChecklist {
	s.Id = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklist) SetName(v string) *GetReviewChecklistResponseBodyDataChecklist {
	s.Name = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklist) SetRules(v []*GetReviewChecklistResponseBodyDataChecklistRules) *GetReviewChecklistResponseBodyDataChecklist {
	s.Rules = v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklist) SetUpdatedAt(v string) *GetReviewChecklistResponseBodyDataChecklist {
	s.UpdatedAt = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklist) SetVersion(v int64) *GetReviewChecklistResponseBodyDataChecklist {
	s.Version = &v
	return s
}

type GetReviewChecklistResponseBodyDataChecklistRules struct {
	Custom      *bool                                                    `json:"custom,omitempty" xml:"custom,omitempty"`
	Description *string                                                  `json:"description,omitempty" xml:"description,omitempty"`
	Id          *string                                                  `json:"id,omitempty" xml:"id,omitempty"`
	Items       []*GetReviewChecklistResponseBodyDataChecklistRulesItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	Name        *string                                                  `json:"name,omitempty" xml:"name,omitempty"`
	RiskLevel   *string                                                  `json:"risk_level,omitempty" xml:"risk_level,omitempty"`
	Standpoint  *string                                                  `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s GetReviewChecklistResponseBodyDataChecklistRules) String() string {
	return tea.Prettify(s)
}

func (s GetReviewChecklistResponseBodyDataChecklistRules) GoString() string {
	return s.String()
}

func (s *GetReviewChecklistResponseBodyDataChecklistRules) SetCustom(v bool) *GetReviewChecklistResponseBodyDataChecklistRules {
	s.Custom = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklistRules) SetDescription(v string) *GetReviewChecklistResponseBodyDataChecklistRules {
	s.Description = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklistRules) SetId(v string) *GetReviewChecklistResponseBodyDataChecklistRules {
	s.Id = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklistRules) SetItems(v []*GetReviewChecklistResponseBodyDataChecklistRulesItems) *GetReviewChecklistResponseBodyDataChecklistRules {
	s.Items = v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklistRules) SetName(v string) *GetReviewChecklistResponseBodyDataChecklistRules {
	s.Name = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklistRules) SetRiskLevel(v string) *GetReviewChecklistResponseBodyDataChecklistRules {
	s.RiskLevel = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklistRules) SetStandpoint(v string) *GetReviewChecklistResponseBodyDataChecklistRules {
	s.Standpoint = &v
	return s
}

type GetReviewChecklistResponseBodyDataChecklistRulesItems struct {
	Criteria *string `json:"criteria,omitempty" xml:"criteria,omitempty"`
	Enabled  *bool   `json:"enabled,omitempty" xml:"enabled,omitempty"`
	Id       *string `json:"id,omitempty" xml:"id,omitempty"`
	Name     *string `json:"name,omitempty" xml:"name,omitempty"`
	Severity *string `json:"severity,omitempty" xml:"severity,omitempty"`
}

func (s GetReviewChecklistResponseBodyDataChecklistRulesItems) String() string {
	return tea.Prettify(s)
}

func (s GetReviewChecklistResponseBodyDataChecklistRulesItems) GoString() string {
	return s.String()
}

func (s *GetReviewChecklistResponseBodyDataChecklistRulesItems) SetCriteria(v string) *GetReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Criteria = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklistRulesItems) SetEnabled(v bool) *GetReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Enabled = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklistRulesItems) SetId(v string) *GetReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Id = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklistRulesItems) SetName(v string) *GetReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Name = &v
	return s
}

func (s *GetReviewChecklistResponseBodyDataChecklistRulesItems) SetSeverity(v string) *GetReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Severity = &v
	return s
}

type GetReviewChecklistResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetReviewChecklistResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetReviewChecklistResponse) String() string {
	return tea.Prettify(s)
}

func (s GetReviewChecklistResponse) GoString() string {
	return s.String()
}

func (s *GetReviewChecklistResponse) SetHeaders(v map[string]*string) *GetReviewChecklistResponse {
	s.Headers = v
	return s
}

func (s *GetReviewChecklistResponse) SetStatusCode(v int32) *GetReviewChecklistResponse {
	s.StatusCode = &v
	return s
}

func (s *GetReviewChecklistResponse) SetBody(v *GetReviewChecklistResponseBody) *GetReviewChecklistResponse {
	s.Body = v
	return s
}

type ListReviewChecklistsHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s ListReviewChecklistsHeaders) String() string {
	return tea.Prettify(s)
}

func (s ListReviewChecklistsHeaders) GoString() string {
	return s.String()
}

func (s *ListReviewChecklistsHeaders) SetCommonHeaders(v map[string]*string) *ListReviewChecklistsHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListReviewChecklistsHeaders) SetXAcsDingtalkAccessToken(v string) *ListReviewChecklistsHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type ListReviewChecklistsRequest struct {
}

func (s ListReviewChecklistsRequest) String() string {
	return tea.Prettify(s)
}

func (s ListReviewChecklistsRequest) GoString() string {
	return s.String()
}

type ListReviewChecklistsResponseBody struct {
	Data *ListReviewChecklistsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
}

func (s ListReviewChecklistsResponseBody) String() string {
	return tea.Prettify(s)
}

func (s ListReviewChecklistsResponseBody) GoString() string {
	return s.String()
}

func (s *ListReviewChecklistsResponseBody) SetData(v *ListReviewChecklistsResponseBodyData) *ListReviewChecklistsResponseBody {
	s.Data = v
	return s
}

type ListReviewChecklistsResponseBodyData struct {
	Checklists []*ListReviewChecklistsResponseBodyDataChecklists `json:"checklists,omitempty" xml:"checklists,omitempty" type:"Repeated"`
	CorpId     *string                                           `json:"corp_id,omitempty" xml:"corp_id,omitempty"`
}

func (s ListReviewChecklistsResponseBodyData) String() string {
	return tea.Prettify(s)
}

func (s ListReviewChecklistsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListReviewChecklistsResponseBodyData) SetChecklists(v []*ListReviewChecklistsResponseBodyDataChecklists) *ListReviewChecklistsResponseBodyData {
	s.Checklists = v
	return s
}

func (s *ListReviewChecklistsResponseBodyData) SetCorpId(v string) *ListReviewChecklistsResponseBodyData {
	s.CorpId = &v
	return s
}

type ListReviewChecklistsResponseBodyDataChecklists struct {
	CreatedAt *string                                                `json:"created_at,omitempty" xml:"created_at,omitempty"`
	Id        *string                                                `json:"id,omitempty" xml:"id,omitempty"`
	Name      *string                                                `json:"name,omitempty" xml:"name,omitempty"`
	Rules     []*ListReviewChecklistsResponseBodyDataChecklistsRules `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
	UpdatedAt *string                                                `json:"updated_at,omitempty" xml:"updated_at,omitempty"`
	Version   *int64                                                 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s ListReviewChecklistsResponseBodyDataChecklists) String() string {
	return tea.Prettify(s)
}

func (s ListReviewChecklistsResponseBodyDataChecklists) GoString() string {
	return s.String()
}

func (s *ListReviewChecklistsResponseBodyDataChecklists) SetCreatedAt(v string) *ListReviewChecklistsResponseBodyDataChecklists {
	s.CreatedAt = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklists) SetId(v string) *ListReviewChecklistsResponseBodyDataChecklists {
	s.Id = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklists) SetName(v string) *ListReviewChecklistsResponseBodyDataChecklists {
	s.Name = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklists) SetRules(v []*ListReviewChecklistsResponseBodyDataChecklistsRules) *ListReviewChecklistsResponseBodyDataChecklists {
	s.Rules = v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklists) SetUpdatedAt(v string) *ListReviewChecklistsResponseBodyDataChecklists {
	s.UpdatedAt = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklists) SetVersion(v int64) *ListReviewChecklistsResponseBodyDataChecklists {
	s.Version = &v
	return s
}

type ListReviewChecklistsResponseBodyDataChecklistsRules struct {
	Custom      *bool                                                       `json:"custom,omitempty" xml:"custom,omitempty"`
	Description *string                                                     `json:"description,omitempty" xml:"description,omitempty"`
	Id          *string                                                     `json:"id,omitempty" xml:"id,omitempty"`
	Items       []*ListReviewChecklistsResponseBodyDataChecklistsRulesItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	Name        *string                                                     `json:"name,omitempty" xml:"name,omitempty"`
	RiskLevel   *string                                                     `json:"risk_level,omitempty" xml:"risk_level,omitempty"`
	Standpoint  *string                                                     `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s ListReviewChecklistsResponseBodyDataChecklistsRules) String() string {
	return tea.Prettify(s)
}

func (s ListReviewChecklistsResponseBodyDataChecklistsRules) GoString() string {
	return s.String()
}

func (s *ListReviewChecklistsResponseBodyDataChecklistsRules) SetCustom(v bool) *ListReviewChecklistsResponseBodyDataChecklistsRules {
	s.Custom = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklistsRules) SetDescription(v string) *ListReviewChecklistsResponseBodyDataChecklistsRules {
	s.Description = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklistsRules) SetId(v string) *ListReviewChecklistsResponseBodyDataChecklistsRules {
	s.Id = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklistsRules) SetItems(v []*ListReviewChecklistsResponseBodyDataChecklistsRulesItems) *ListReviewChecklistsResponseBodyDataChecklistsRules {
	s.Items = v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklistsRules) SetName(v string) *ListReviewChecklistsResponseBodyDataChecklistsRules {
	s.Name = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklistsRules) SetRiskLevel(v string) *ListReviewChecklistsResponseBodyDataChecklistsRules {
	s.RiskLevel = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklistsRules) SetStandpoint(v string) *ListReviewChecklistsResponseBodyDataChecklistsRules {
	s.Standpoint = &v
	return s
}

type ListReviewChecklistsResponseBodyDataChecklistsRulesItems struct {
	Criteria *string `json:"criteria,omitempty" xml:"criteria,omitempty"`
	Enabled  *bool   `json:"enabled,omitempty" xml:"enabled,omitempty"`
	Id       *string `json:"id,omitempty" xml:"id,omitempty"`
	Name     *string `json:"name,omitempty" xml:"name,omitempty"`
	Severity *string `json:"severity,omitempty" xml:"severity,omitempty"`
}

func (s ListReviewChecklistsResponseBodyDataChecklistsRulesItems) String() string {
	return tea.Prettify(s)
}

func (s ListReviewChecklistsResponseBodyDataChecklistsRulesItems) GoString() string {
	return s.String()
}

func (s *ListReviewChecklistsResponseBodyDataChecklistsRulesItems) SetCriteria(v string) *ListReviewChecklistsResponseBodyDataChecklistsRulesItems {
	s.Criteria = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklistsRulesItems) SetEnabled(v bool) *ListReviewChecklistsResponseBodyDataChecklistsRulesItems {
	s.Enabled = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklistsRulesItems) SetId(v string) *ListReviewChecklistsResponseBodyDataChecklistsRulesItems {
	s.Id = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklistsRulesItems) SetName(v string) *ListReviewChecklistsResponseBodyDataChecklistsRulesItems {
	s.Name = &v
	return s
}

func (s *ListReviewChecklistsResponseBodyDataChecklistsRulesItems) SetSeverity(v string) *ListReviewChecklistsResponseBodyDataChecklistsRulesItems {
	s.Severity = &v
	return s
}

type ListReviewChecklistsResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListReviewChecklistsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListReviewChecklistsResponse) String() string {
	return tea.Prettify(s)
}

func (s ListReviewChecklistsResponse) GoString() string {
	return s.String()
}

func (s *ListReviewChecklistsResponse) SetHeaders(v map[string]*string) *ListReviewChecklistsResponse {
	s.Headers = v
	return s
}

func (s *ListReviewChecklistsResponse) SetStatusCode(v int32) *ListReviewChecklistsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListReviewChecklistsResponse) SetBody(v *ListReviewChecklistsResponseBody) *ListReviewChecklistsResponse {
	s.Body = v
	return s
}

type OpenEsignFreeTrailHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s OpenEsignFreeTrailHeaders) String() string {
	return tea.Prettify(s)
}

func (s OpenEsignFreeTrailHeaders) GoString() string {
	return s.String()
}

func (s *OpenEsignFreeTrailHeaders) SetCommonHeaders(v map[string]*string) *OpenEsignFreeTrailHeaders {
	s.CommonHeaders = v
	return s
}

func (s *OpenEsignFreeTrailHeaders) SetXAcsDingtalkAccessToken(v string) *OpenEsignFreeTrailHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type OpenEsignFreeTrailRequest struct {
	// This parameter is required.
	CorpId    *string            `json:"corpId,omitempty" xml:"corpId,omitempty"`
	Extension map[string]*string `json:"extension,omitempty" xml:"extension,omitempty"`
}

func (s OpenEsignFreeTrailRequest) String() string {
	return tea.Prettify(s)
}

func (s OpenEsignFreeTrailRequest) GoString() string {
	return s.String()
}

func (s *OpenEsignFreeTrailRequest) SetCorpId(v string) *OpenEsignFreeTrailRequest {
	s.CorpId = &v
	return s
}

func (s *OpenEsignFreeTrailRequest) SetExtension(v map[string]*string) *OpenEsignFreeTrailRequest {
	s.Extension = v
	return s
}

type OpenEsignFreeTrailResponseBody struct {
	// This parameter is required.
	Result *OpenEsignFreeTrailResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	// This parameter is required.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s OpenEsignFreeTrailResponseBody) String() string {
	return tea.Prettify(s)
}

func (s OpenEsignFreeTrailResponseBody) GoString() string {
	return s.String()
}

func (s *OpenEsignFreeTrailResponseBody) SetResult(v *OpenEsignFreeTrailResponseBodyResult) *OpenEsignFreeTrailResponseBody {
	s.Result = v
	return s
}

func (s *OpenEsignFreeTrailResponseBody) SetSuccess(v bool) *OpenEsignFreeTrailResponseBody {
	s.Success = &v
	return s
}

type OpenEsignFreeTrailResponseBodyResult struct {
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// This parameter is required.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s OpenEsignFreeTrailResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s OpenEsignFreeTrailResponseBodyResult) GoString() string {
	return s.String()
}

func (s *OpenEsignFreeTrailResponseBodyResult) SetMessage(v string) *OpenEsignFreeTrailResponseBodyResult {
	s.Message = &v
	return s
}

func (s *OpenEsignFreeTrailResponseBodyResult) SetSuccess(v bool) *OpenEsignFreeTrailResponseBodyResult {
	s.Success = &v
	return s
}

type OpenEsignFreeTrailResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OpenEsignFreeTrailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OpenEsignFreeTrailResponse) String() string {
	return tea.Prettify(s)
}

func (s OpenEsignFreeTrailResponse) GoString() string {
	return s.String()
}

func (s *OpenEsignFreeTrailResponse) SetHeaders(v map[string]*string) *OpenEsignFreeTrailResponse {
	s.Headers = v
	return s
}

func (s *OpenEsignFreeTrailResponse) SetStatusCode(v int32) *OpenEsignFreeTrailResponse {
	s.StatusCode = &v
	return s
}

func (s *OpenEsignFreeTrailResponse) SetBody(v *OpenEsignFreeTrailResponseBody) *OpenEsignFreeTrailResponse {
	s.Body = v
	return s
}

type QueryAdvancedContractVersionHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryAdvancedContractVersionHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryAdvancedContractVersionHeaders) GoString() string {
	return s.String()
}

func (s *QueryAdvancedContractVersionHeaders) SetCommonHeaders(v map[string]*string) *QueryAdvancedContractVersionHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryAdvancedContractVersionHeaders) SetXAcsDingtalkAccessToken(v string) *QueryAdvancedContractVersionHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryAdvancedContractVersionRequest struct {
	// example:
	//
	// dingff048f704a8b6d8e4ac5d6980864d335
	CorpId    *string            `json:"corpId,omitempty" xml:"corpId,omitempty"`
	Extension map[string]*string `json:"extension,omitempty" xml:"extension,omitempty"`
}

func (s QueryAdvancedContractVersionRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAdvancedContractVersionRequest) GoString() string {
	return s.String()
}

func (s *QueryAdvancedContractVersionRequest) SetCorpId(v string) *QueryAdvancedContractVersionRequest {
	s.CorpId = &v
	return s
}

func (s *QueryAdvancedContractVersionRequest) SetExtension(v map[string]*string) *QueryAdvancedContractVersionRequest {
	s.Extension = v
	return s
}

type QueryAdvancedContractVersionResponseBody struct {
	Result  *QueryAdvancedContractVersionResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                           `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryAdvancedContractVersionResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryAdvancedContractVersionResponseBody) GoString() string {
	return s.String()
}

func (s *QueryAdvancedContractVersionResponseBody) SetResult(v *QueryAdvancedContractVersionResponseBodyResult) *QueryAdvancedContractVersionResponseBody {
	s.Result = v
	return s
}

func (s *QueryAdvancedContractVersionResponseBody) SetSuccess(v bool) *QueryAdvancedContractVersionResponseBody {
	s.Success = &v
	return s
}

type QueryAdvancedContractVersionResponseBodyResult struct {
	EnableEsignAttachmentSign *bool              `json:"enableEsignAttachmentSign,omitempty" xml:"enableEsignAttachmentSign,omitempty"`
	Extension                 map[string]*string `json:"extension,omitempty" xml:"extension,omitempty"`
	// example:
	//
	// advanced
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s QueryAdvancedContractVersionResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryAdvancedContractVersionResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryAdvancedContractVersionResponseBodyResult) SetEnableEsignAttachmentSign(v bool) *QueryAdvancedContractVersionResponseBodyResult {
	s.EnableEsignAttachmentSign = &v
	return s
}

func (s *QueryAdvancedContractVersionResponseBodyResult) SetExtension(v map[string]*string) *QueryAdvancedContractVersionResponseBodyResult {
	s.Extension = v
	return s
}

func (s *QueryAdvancedContractVersionResponseBodyResult) SetVersion(v string) *QueryAdvancedContractVersionResponseBodyResult {
	s.Version = &v
	return s
}

type QueryAdvancedContractVersionResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryAdvancedContractVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryAdvancedContractVersionResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAdvancedContractVersionResponse) GoString() string {
	return s.String()
}

func (s *QueryAdvancedContractVersionResponse) SetHeaders(v map[string]*string) *QueryAdvancedContractVersionResponse {
	s.Headers = v
	return s
}

func (s *QueryAdvancedContractVersionResponse) SetStatusCode(v int32) *QueryAdvancedContractVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryAdvancedContractVersionResponse) SetBody(v *QueryAdvancedContractVersionResponseBody) *QueryAdvancedContractVersionResponse {
	s.Body = v
	return s
}

type QueryContractAppsCompareResultHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryContractAppsCompareResultHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsCompareResultHeaders) GoString() string {
	return s.String()
}

func (s *QueryContractAppsCompareResultHeaders) SetCommonHeaders(v map[string]*string) *QueryContractAppsCompareResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryContractAppsCompareResultHeaders) SetXAcsDingtalkAccessToken(v string) *QueryContractAppsCompareResultHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryContractAppsCompareResultRequest struct {
	// This parameter is required.
	CompareTaskId *string `json:"compareTaskId,omitempty" xml:"compareTaskId,omitempty"`
	// This parameter is required.
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// This parameter is required.
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s QueryContractAppsCompareResultRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsCompareResultRequest) GoString() string {
	return s.String()
}

func (s *QueryContractAppsCompareResultRequest) SetCompareTaskId(v string) *QueryContractAppsCompareResultRequest {
	s.CompareTaskId = &v
	return s
}

func (s *QueryContractAppsCompareResultRequest) SetRequestId(v string) *QueryContractAppsCompareResultRequest {
	s.RequestId = &v
	return s
}

func (s *QueryContractAppsCompareResultRequest) SetUnionId(v string) *QueryContractAppsCompareResultRequest {
	s.UnionId = &v
	return s
}

type QueryContractAppsCompareResultResponseBody struct {
	Result  *QueryContractAppsCompareResultResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                             `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryContractAppsCompareResultResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsCompareResultResponseBody) GoString() string {
	return s.String()
}

func (s *QueryContractAppsCompareResultResponseBody) SetResult(v *QueryContractAppsCompareResultResponseBodyResult) *QueryContractAppsCompareResultResponseBody {
	s.Result = v
	return s
}

func (s *QueryContractAppsCompareResultResponseBody) SetSuccess(v bool) *QueryContractAppsCompareResultResponseBody {
	s.Success = &v
	return s
}

type QueryContractAppsCompareResultResponseBodyResult struct {
	Data      *QueryContractAppsCompareResultResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                               `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryContractAppsCompareResultResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsCompareResultResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryContractAppsCompareResultResponseBodyResult) SetData(v *QueryContractAppsCompareResultResponseBodyResultData) *QueryContractAppsCompareResultResponseBodyResult {
	s.Data = v
	return s
}

func (s *QueryContractAppsCompareResultResponseBodyResult) SetRequestId(v string) *QueryContractAppsCompareResultResponseBodyResult {
	s.RequestId = &v
	return s
}

type QueryContractAppsCompareResultResponseBodyResultData struct {
	CompareDetail    *QueryContractAppsCompareResultResponseBodyResultDataCompareDetail `json:"compareDetail,omitempty" xml:"compareDetail,omitempty" type:"Struct"`
	CompareDetailUrl *string                                                            `json:"compareDetailUrl,omitempty" xml:"compareDetailUrl,omitempty"`
	CompareStatus    *string                                                            `json:"compareStatus,omitempty" xml:"compareStatus,omitempty"`
}

func (s QueryContractAppsCompareResultResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsCompareResultResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *QueryContractAppsCompareResultResponseBodyResultData) SetCompareDetail(v *QueryContractAppsCompareResultResponseBodyResultDataCompareDetail) *QueryContractAppsCompareResultResponseBodyResultData {
	s.CompareDetail = v
	return s
}

func (s *QueryContractAppsCompareResultResponseBodyResultData) SetCompareDetailUrl(v string) *QueryContractAppsCompareResultResponseBodyResultData {
	s.CompareDetailUrl = &v
	return s
}

func (s *QueryContractAppsCompareResultResponseBodyResultData) SetCompareStatus(v string) *QueryContractAppsCompareResultResponseBodyResultData {
	s.CompareStatus = &v
	return s
}

type QueryContractAppsCompareResultResponseBodyResultDataCompareDetail struct {
	Details         []*QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDetails       `json:"details,omitempty" xml:"details,omitempty" type:"Repeated"`
	DifferenceCount *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount `json:"differenceCount,omitempty" xml:"differenceCount,omitempty" type:"Struct"`
}

func (s QueryContractAppsCompareResultResponseBodyResultDataCompareDetail) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsCompareResultResponseBodyResultDataCompareDetail) GoString() string {
	return s.String()
}

func (s *QueryContractAppsCompareResultResponseBodyResultDataCompareDetail) SetDetails(v []*QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDetails) *QueryContractAppsCompareResultResponseBodyResultDataCompareDetail {
	s.Details = v
	return s
}

func (s *QueryContractAppsCompareResultResponseBodyResultDataCompareDetail) SetDifferenceCount(v *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount) *QueryContractAppsCompareResultResponseBodyResultDataCompareDetail {
	s.DifferenceCount = v
	return s
}

type QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDetails struct {
	CompareWords  *string `json:"compareWords,omitempty" xml:"compareWords,omitempty"`
	OriginalWords *string `json:"originalWords,omitempty" xml:"originalWords,omitempty"`
	Type          *int32  `json:"type,omitempty" xml:"type,omitempty"`
}

func (s QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDetails) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDetails) GoString() string {
	return s.String()
}

func (s *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDetails) SetCompareWords(v string) *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDetails {
	s.CompareWords = &v
	return s
}

func (s *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDetails) SetOriginalWords(v string) *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDetails {
	s.OriginalWords = &v
	return s
}

func (s *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDetails) SetType(v int32) *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDetails {
	s.Type = &v
	return s
}

type QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount struct {
	Add     *int32 `json:"add,omitempty" xml:"add,omitempty"`
	Delete  *int32 `json:"delete,omitempty" xml:"delete,omitempty"`
	Replace *int32 `json:"replace,omitempty" xml:"replace,omitempty"`
	Total   *int32 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount) GoString() string {
	return s.String()
}

func (s *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount) SetAdd(v int32) *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount {
	s.Add = &v
	return s
}

func (s *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount) SetDelete(v int32) *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount {
	s.Delete = &v
	return s
}

func (s *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount) SetReplace(v int32) *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount {
	s.Replace = &v
	return s
}

func (s *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount) SetTotal(v int32) *QueryContractAppsCompareResultResponseBodyResultDataCompareDetailDifferenceCount {
	s.Total = &v
	return s
}

type QueryContractAppsCompareResultResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryContractAppsCompareResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryContractAppsCompareResultResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsCompareResultResponse) GoString() string {
	return s.String()
}

func (s *QueryContractAppsCompareResultResponse) SetHeaders(v map[string]*string) *QueryContractAppsCompareResultResponse {
	s.Headers = v
	return s
}

func (s *QueryContractAppsCompareResultResponse) SetStatusCode(v int32) *QueryContractAppsCompareResultResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryContractAppsCompareResultResponse) SetBody(v *QueryContractAppsCompareResultResponseBody) *QueryContractAppsCompareResultResponse {
	s.Body = v
	return s
}

type QueryContractAppsExtractResultHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryContractAppsExtractResultHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsExtractResultHeaders) GoString() string {
	return s.String()
}

func (s *QueryContractAppsExtractResultHeaders) SetCommonHeaders(v map[string]*string) *QueryContractAppsExtractResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryContractAppsExtractResultHeaders) SetXAcsDingtalkAccessToken(v string) *QueryContractAppsExtractResultHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryContractAppsExtractResultRequest struct {
	// This parameter is required.
	ExtractTaskId *string `json:"extractTaskId,omitempty" xml:"extractTaskId,omitempty"`
	// This parameter is required.
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// This parameter is required.
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s QueryContractAppsExtractResultRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsExtractResultRequest) GoString() string {
	return s.String()
}

func (s *QueryContractAppsExtractResultRequest) SetExtractTaskId(v string) *QueryContractAppsExtractResultRequest {
	s.ExtractTaskId = &v
	return s
}

func (s *QueryContractAppsExtractResultRequest) SetRequestId(v string) *QueryContractAppsExtractResultRequest {
	s.RequestId = &v
	return s
}

func (s *QueryContractAppsExtractResultRequest) SetUnionId(v string) *QueryContractAppsExtractResultRequest {
	s.UnionId = &v
	return s
}

type QueryContractAppsExtractResultResponseBody struct {
	Result  *QueryContractAppsExtractResultResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                             `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryContractAppsExtractResultResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsExtractResultResponseBody) GoString() string {
	return s.String()
}

func (s *QueryContractAppsExtractResultResponseBody) SetResult(v *QueryContractAppsExtractResultResponseBodyResult) *QueryContractAppsExtractResultResponseBody {
	s.Result = v
	return s
}

func (s *QueryContractAppsExtractResultResponseBody) SetSuccess(v bool) *QueryContractAppsExtractResultResponseBody {
	s.Success = &v
	return s
}

type QueryContractAppsExtractResultResponseBodyResult struct {
	Data      *QueryContractAppsExtractResultResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                               `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryContractAppsExtractResultResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsExtractResultResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryContractAppsExtractResultResponseBodyResult) SetData(v *QueryContractAppsExtractResultResponseBodyResultData) *QueryContractAppsExtractResultResponseBodyResult {
	s.Data = v
	return s
}

func (s *QueryContractAppsExtractResultResponseBodyResult) SetRequestId(v string) *QueryContractAppsExtractResultResponseBodyResult {
	s.RequestId = &v
	return s
}

type QueryContractAppsExtractResultResponseBodyResultData struct {
	ExtractEntities []*QueryContractAppsExtractResultResponseBodyResultDataExtractEntities `json:"extractEntities,omitempty" xml:"extractEntities,omitempty" type:"Repeated"`
	ExtractStatus   *string                                                                `json:"extractStatus,omitempty" xml:"extractStatus,omitempty"`
}

func (s QueryContractAppsExtractResultResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsExtractResultResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *QueryContractAppsExtractResultResponseBodyResultData) SetExtractEntities(v []*QueryContractAppsExtractResultResponseBodyResultDataExtractEntities) *QueryContractAppsExtractResultResponseBodyResultData {
	s.ExtractEntities = v
	return s
}

func (s *QueryContractAppsExtractResultResponseBodyResultData) SetExtractStatus(v string) *QueryContractAppsExtractResultResponseBodyResultData {
	s.ExtractStatus = &v
	return s
}

type QueryContractAppsExtractResultResponseBodyResultDataExtractEntities struct {
	Key   *string `json:"key,omitempty" xml:"key,omitempty"`
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s QueryContractAppsExtractResultResponseBodyResultDataExtractEntities) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsExtractResultResponseBodyResultDataExtractEntities) GoString() string {
	return s.String()
}

func (s *QueryContractAppsExtractResultResponseBodyResultDataExtractEntities) SetKey(v string) *QueryContractAppsExtractResultResponseBodyResultDataExtractEntities {
	s.Key = &v
	return s
}

func (s *QueryContractAppsExtractResultResponseBodyResultDataExtractEntities) SetValue(v string) *QueryContractAppsExtractResultResponseBodyResultDataExtractEntities {
	s.Value = &v
	return s
}

type QueryContractAppsExtractResultResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryContractAppsExtractResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryContractAppsExtractResultResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsExtractResultResponse) GoString() string {
	return s.String()
}

func (s *QueryContractAppsExtractResultResponse) SetHeaders(v map[string]*string) *QueryContractAppsExtractResultResponse {
	s.Headers = v
	return s
}

func (s *QueryContractAppsExtractResultResponse) SetStatusCode(v int32) *QueryContractAppsExtractResultResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryContractAppsExtractResultResponse) SetBody(v *QueryContractAppsExtractResultResponseBody) *QueryContractAppsExtractResultResponse {
	s.Body = v
	return s
}

type QueryContractAppsReviewResultHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryContractAppsReviewResultHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsReviewResultHeaders) GoString() string {
	return s.String()
}

func (s *QueryContractAppsReviewResultHeaders) SetCommonHeaders(v map[string]*string) *QueryContractAppsReviewResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryContractAppsReviewResultHeaders) SetXAcsDingtalkAccessToken(v string) *QueryContractAppsReviewResultHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryContractAppsReviewResultRequest struct {
	// This parameter is required.
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// This parameter is required.
	ReviewTaskId *string `json:"reviewTaskId,omitempty" xml:"reviewTaskId,omitempty"`
	// This parameter is required.
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s QueryContractAppsReviewResultRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsReviewResultRequest) GoString() string {
	return s.String()
}

func (s *QueryContractAppsReviewResultRequest) SetRequestId(v string) *QueryContractAppsReviewResultRequest {
	s.RequestId = &v
	return s
}

func (s *QueryContractAppsReviewResultRequest) SetReviewTaskId(v string) *QueryContractAppsReviewResultRequest {
	s.ReviewTaskId = &v
	return s
}

func (s *QueryContractAppsReviewResultRequest) SetUnionId(v string) *QueryContractAppsReviewResultRequest {
	s.UnionId = &v
	return s
}

type QueryContractAppsReviewResultResponseBody struct {
	Result  *QueryContractAppsReviewResultResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                            `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryContractAppsReviewResultResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsReviewResultResponseBody) GoString() string {
	return s.String()
}

func (s *QueryContractAppsReviewResultResponseBody) SetResult(v *QueryContractAppsReviewResultResponseBodyResult) *QueryContractAppsReviewResultResponseBody {
	s.Result = v
	return s
}

func (s *QueryContractAppsReviewResultResponseBody) SetSuccess(v bool) *QueryContractAppsReviewResultResponseBody {
	s.Success = &v
	return s
}

type QueryContractAppsReviewResultResponseBodyResult struct {
	Data      *QueryContractAppsReviewResultResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                              `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryContractAppsReviewResultResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsReviewResultResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryContractAppsReviewResultResponseBodyResult) SetData(v *QueryContractAppsReviewResultResponseBodyResultData) *QueryContractAppsReviewResultResponseBodyResult {
	s.Data = v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResult) SetRequestId(v string) *QueryContractAppsReviewResultResponseBodyResult {
	s.RequestId = &v
	return s
}

type QueryContractAppsReviewResultResponseBodyResultData struct {
	ReviewDetailUrl    *string                                                                `json:"reviewDetailUrl,omitempty" xml:"reviewDetailUrl,omitempty"`
	ReviewRiskDetail   []*QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail `json:"reviewRiskDetail,omitempty" xml:"reviewRiskDetail,omitempty" type:"Repeated"`
	ReviewRiskOverview *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview `json:"reviewRiskOverview,omitempty" xml:"reviewRiskOverview,omitempty" type:"Struct"`
	ReviewStatus       *QueryContractAppsReviewResultResponseBodyResultDataReviewStatus       `json:"reviewStatus,omitempty" xml:"reviewStatus,omitempty" type:"Struct"`
}

func (s QueryContractAppsReviewResultResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsReviewResultResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *QueryContractAppsReviewResultResponseBodyResultData) SetReviewDetailUrl(v string) *QueryContractAppsReviewResultResponseBodyResultData {
	s.ReviewDetailUrl = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultData) SetReviewRiskDetail(v []*QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail) *QueryContractAppsReviewResultResponseBodyResultData {
	s.ReviewRiskDetail = v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultData) SetReviewRiskOverview(v *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview) *QueryContractAppsReviewResultResponseBodyResultData {
	s.ReviewRiskOverview = v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultData) SetReviewStatus(v *QueryContractAppsReviewResultResponseBodyResultDataReviewStatus) *QueryContractAppsReviewResultResponseBodyResultData {
	s.ReviewStatus = v
	return s
}

type QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail struct {
	ExamineBrief  *string                                                                        `json:"examineBrief,omitempty" xml:"examineBrief,omitempty"`
	ExamineResult *string                                                                        `json:"examineResult,omitempty" xml:"examineResult,omitempty"`
	ExamineStatus *string                                                                        `json:"examineStatus,omitempty" xml:"examineStatus,omitempty"`
	RiskLevel     *string                                                                        `json:"riskLevel,omitempty" xml:"riskLevel,omitempty"`
	RuleSequence  *string                                                                        `json:"ruleSequence,omitempty" xml:"ruleSequence,omitempty"`
	RuleTag       *string                                                                        `json:"ruleTag,omitempty" xml:"ruleTag,omitempty"`
	RuleTitle     *string                                                                        `json:"ruleTitle,omitempty" xml:"ruleTitle,omitempty"`
	SubRisks      []*QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks `json:"subRisks,omitempty" xml:"subRisks,omitempty" type:"Repeated"`
}

func (s QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail) GoString() string {
	return s.String()
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail) SetExamineBrief(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail {
	s.ExamineBrief = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail) SetExamineResult(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail {
	s.ExamineResult = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail) SetExamineStatus(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail {
	s.ExamineStatus = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail) SetRiskLevel(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail {
	s.RiskLevel = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail) SetRuleSequence(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail {
	s.RuleSequence = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail) SetRuleTag(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail {
	s.RuleTag = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail) SetRuleTitle(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail {
	s.RuleTitle = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail) SetSubRisks(v []*QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetail {
	s.SubRisks = v
	return s
}

type QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks struct {
	OriginalContent *string `json:"originalContent,omitempty" xml:"originalContent,omitempty"`
	ResultContent   *string `json:"resultContent,omitempty" xml:"resultContent,omitempty"`
	ResultType      *string `json:"resultType,omitempty" xml:"resultType,omitempty"`
	RiskBrief       *string `json:"riskBrief,omitempty" xml:"riskBrief,omitempty"`
	RiskClause      *string `json:"riskClause,omitempty" xml:"riskClause,omitempty"`
	RiskExplain     *string `json:"riskExplain,omitempty" xml:"riskExplain,omitempty"`
}

func (s QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) GoString() string {
	return s.String()
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) SetOriginalContent(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks {
	s.OriginalContent = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) SetResultContent(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks {
	s.ResultContent = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) SetResultType(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks {
	s.ResultType = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) SetRiskBrief(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks {
	s.RiskBrief = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) SetRiskClause(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks {
	s.RiskClause = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) SetRiskExplain(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskDetailSubRisks {
	s.RiskExplain = &v
	return s
}

type QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview struct {
	HasRisk    *bool  `json:"hasRisk,omitempty" xml:"hasRisk,omitempty"`
	HighRisk   *int32 `json:"highRisk,omitempty" xml:"highRisk,omitempty"`
	LowRisk    *int32 `json:"lowRisk,omitempty" xml:"lowRisk,omitempty"`
	MediumRisk *int32 `json:"mediumRisk,omitempty" xml:"mediumRisk,omitempty"`
}

func (s QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview) GoString() string {
	return s.String()
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview) SetHasRisk(v bool) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview {
	s.HasRisk = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview) SetHighRisk(v int32) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview {
	s.HighRisk = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview) SetLowRisk(v int32) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview {
	s.LowRisk = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview) SetMediumRisk(v int32) *QueryContractAppsReviewResultResponseBodyResultDataReviewRiskOverview {
	s.MediumRisk = &v
	return s
}

type QueryContractAppsReviewResultResponseBodyResultDataReviewStatus struct {
	Overview *string `json:"overview,omitempty" xml:"overview,omitempty"`
	Result   *string `json:"result,omitempty" xml:"result,omitempty"`
	Rule     *string `json:"rule,omitempty" xml:"rule,omitempty"`
	Stage    *string `json:"stage,omitempty" xml:"stage,omitempty"`
}

func (s QueryContractAppsReviewResultResponseBodyResultDataReviewStatus) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsReviewResultResponseBodyResultDataReviewStatus) GoString() string {
	return s.String()
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewStatus) SetOverview(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewStatus {
	s.Overview = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewStatus) SetResult(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewStatus {
	s.Result = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewStatus) SetRule(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewStatus {
	s.Rule = &v
	return s
}

func (s *QueryContractAppsReviewResultResponseBodyResultDataReviewStatus) SetStage(v string) *QueryContractAppsReviewResultResponseBodyResultDataReviewStatus {
	s.Stage = &v
	return s
}

type QueryContractAppsReviewResultResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryContractAppsReviewResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryContractAppsReviewResultResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsReviewResultResponse) GoString() string {
	return s.String()
}

func (s *QueryContractAppsReviewResultResponse) SetHeaders(v map[string]*string) *QueryContractAppsReviewResultResponse {
	s.Headers = v
	return s
}

func (s *QueryContractAppsReviewResultResponse) SetStatusCode(v int32) *QueryContractAppsReviewResultResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryContractAppsReviewResultResponse) SetBody(v *QueryContractAppsReviewResultResponseBody) *QueryContractAppsReviewResultResponse {
	s.Body = v
	return s
}

type QueryContractAppsTermsExtractResultHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryContractAppsTermsExtractResultHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsTermsExtractResultHeaders) GoString() string {
	return s.String()
}

func (s *QueryContractAppsTermsExtractResultHeaders) SetCommonHeaders(v map[string]*string) *QueryContractAppsTermsExtractResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryContractAppsTermsExtractResultHeaders) SetXAcsDingtalkAccessToken(v string) *QueryContractAppsTermsExtractResultHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryContractAppsTermsExtractResultRequest struct {
	// This parameter is required.
	ExtractTaskId *string `json:"extractTaskId,omitempty" xml:"extractTaskId,omitempty"`
	// This parameter is required.
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// This parameter is required.
	UnionId *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s QueryContractAppsTermsExtractResultRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsTermsExtractResultRequest) GoString() string {
	return s.String()
}

func (s *QueryContractAppsTermsExtractResultRequest) SetExtractTaskId(v string) *QueryContractAppsTermsExtractResultRequest {
	s.ExtractTaskId = &v
	return s
}

func (s *QueryContractAppsTermsExtractResultRequest) SetRequestId(v string) *QueryContractAppsTermsExtractResultRequest {
	s.RequestId = &v
	return s
}

func (s *QueryContractAppsTermsExtractResultRequest) SetUnionId(v string) *QueryContractAppsTermsExtractResultRequest {
	s.UnionId = &v
	return s
}

type QueryContractAppsTermsExtractResultResponseBody struct {
	Result  *QueryContractAppsTermsExtractResultResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                                  `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryContractAppsTermsExtractResultResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsTermsExtractResultResponseBody) GoString() string {
	return s.String()
}

func (s *QueryContractAppsTermsExtractResultResponseBody) SetResult(v *QueryContractAppsTermsExtractResultResponseBodyResult) *QueryContractAppsTermsExtractResultResponseBody {
	s.Result = v
	return s
}

func (s *QueryContractAppsTermsExtractResultResponseBody) SetSuccess(v bool) *QueryContractAppsTermsExtractResultResponseBody {
	s.Success = &v
	return s
}

type QueryContractAppsTermsExtractResultResponseBodyResult struct {
	Data      *QueryContractAppsTermsExtractResultResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                                    `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryContractAppsTermsExtractResultResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsTermsExtractResultResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryContractAppsTermsExtractResultResponseBodyResult) SetData(v *QueryContractAppsTermsExtractResultResponseBodyResultData) *QueryContractAppsTermsExtractResultResponseBodyResult {
	s.Data = v
	return s
}

func (s *QueryContractAppsTermsExtractResultResponseBodyResult) SetRequestId(v string) *QueryContractAppsTermsExtractResultResponseBodyResult {
	s.RequestId = &v
	return s
}

type QueryContractAppsTermsExtractResultResponseBodyResultData struct {
	ExtractedContents []*QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContents `json:"extractedContents,omitempty" xml:"extractedContents,omitempty" type:"Repeated"`
	Status            *string                                                                       `json:"status,omitempty" xml:"status,omitempty"`
}

func (s QueryContractAppsTermsExtractResultResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsTermsExtractResultResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *QueryContractAppsTermsExtractResultResponseBodyResultData) SetExtractedContents(v []*QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContents) *QueryContractAppsTermsExtractResultResponseBodyResultData {
	s.ExtractedContents = v
	return s
}

func (s *QueryContractAppsTermsExtractResultResponseBodyResultData) SetStatus(v string) *QueryContractAppsTermsExtractResultResponseBodyResultData {
	s.Status = &v
	return s
}

type QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContents struct {
	RuleCategory *string                                                                                   `json:"ruleCategory,omitempty" xml:"ruleCategory,omitempty"`
	TermContents []*QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents `json:"termContents,omitempty" xml:"termContents,omitempty" type:"Repeated"`
}

func (s QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContents) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContents) GoString() string {
	return s.String()
}

func (s *QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContents) SetRuleCategory(v string) *QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContents {
	s.RuleCategory = &v
	return s
}

func (s *QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContents) SetTermContents(v []*QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents) *QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContents {
	s.TermContents = v
	return s
}

type QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents struct {
	DetailTerm   *string `json:"detailTerm,omitempty" xml:"detailTerm,omitempty"`
	Exist        *string `json:"exist,omitempty" xml:"exist,omitempty"`
	ShortTerm    *string `json:"shortTerm,omitempty" xml:"shortTerm,omitempty"`
	TermCategory *string `json:"termCategory,omitempty" xml:"termCategory,omitempty"`
}

func (s QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents) GoString() string {
	return s.String()
}

func (s *QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents) SetDetailTerm(v string) *QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents {
	s.DetailTerm = &v
	return s
}

func (s *QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents) SetExist(v string) *QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents {
	s.Exist = &v
	return s
}

func (s *QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents) SetShortTerm(v string) *QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents {
	s.ShortTerm = &v
	return s
}

func (s *QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents) SetTermCategory(v string) *QueryContractAppsTermsExtractResultResponseBodyResultDataExtractedContentsTermContents {
	s.TermCategory = &v
	return s
}

type QueryContractAppsTermsExtractResultResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryContractAppsTermsExtractResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryContractAppsTermsExtractResultResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryContractAppsTermsExtractResultResponse) GoString() string {
	return s.String()
}

func (s *QueryContractAppsTermsExtractResultResponse) SetHeaders(v map[string]*string) *QueryContractAppsTermsExtractResultResponse {
	s.Headers = v
	return s
}

func (s *QueryContractAppsTermsExtractResultResponse) SetStatusCode(v int32) *QueryContractAppsTermsExtractResultResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryContractAppsTermsExtractResultResponse) SetBody(v *QueryContractAppsTermsExtractResultResponseBody) *QueryContractAppsTermsExtractResultResponse {
	s.Body = v
	return s
}

type QueryContractCompareListHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryContractCompareListHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareListHeaders) GoString() string {
	return s.String()
}

func (s *QueryContractCompareListHeaders) SetCommonHeaders(v map[string]*string) *QueryContractCompareListHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryContractCompareListHeaders) SetXAcsDingtalkAccessToken(v string) *QueryContractCompareListHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryContractCompareListRequest struct {
	EndTime   *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	PageNum   *int32  `json:"pageNum,omitempty" xml:"pageNum,omitempty"`
	PageSize  *int32  `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	Status    *string `json:"status,omitempty" xml:"status,omitempty"`
	UnionId   *string `json:"unionId,omitempty" xml:"unionId,omitempty"`
}

func (s QueryContractCompareListRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareListRequest) GoString() string {
	return s.String()
}

func (s *QueryContractCompareListRequest) SetEndTime(v string) *QueryContractCompareListRequest {
	s.EndTime = &v
	return s
}

func (s *QueryContractCompareListRequest) SetPageNum(v int32) *QueryContractCompareListRequest {
	s.PageNum = &v
	return s
}

func (s *QueryContractCompareListRequest) SetPageSize(v int32) *QueryContractCompareListRequest {
	s.PageSize = &v
	return s
}

func (s *QueryContractCompareListRequest) SetRequestId(v string) *QueryContractCompareListRequest {
	s.RequestId = &v
	return s
}

func (s *QueryContractCompareListRequest) SetStartTime(v string) *QueryContractCompareListRequest {
	s.StartTime = &v
	return s
}

func (s *QueryContractCompareListRequest) SetStatus(v string) *QueryContractCompareListRequest {
	s.Status = &v
	return s
}

func (s *QueryContractCompareListRequest) SetUnionId(v string) *QueryContractCompareListRequest {
	s.UnionId = &v
	return s
}

type QueryContractCompareListResponseBody struct {
	ErrorCode *string                                     `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                                     `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	Result    *QueryContractCompareListResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success   *bool                                       `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryContractCompareListResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareListResponseBody) GoString() string {
	return s.String()
}

func (s *QueryContractCompareListResponseBody) SetErrorCode(v string) *QueryContractCompareListResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *QueryContractCompareListResponseBody) SetErrorMsg(v string) *QueryContractCompareListResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *QueryContractCompareListResponseBody) SetResult(v *QueryContractCompareListResponseBodyResult) *QueryContractCompareListResponseBody {
	s.Result = v
	return s
}

func (s *QueryContractCompareListResponseBody) SetSuccess(v bool) *QueryContractCompareListResponseBody {
	s.Success = &v
	return s
}

type QueryContractCompareListResponseBodyResult struct {
	CurrentPage *int32                                            `json:"currentPage,omitempty" xml:"currentPage,omitempty"`
	Data        []*QueryContractCompareListResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	TotalCount  *int32                                            `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s QueryContractCompareListResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareListResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryContractCompareListResponseBodyResult) SetCurrentPage(v int32) *QueryContractCompareListResponseBodyResult {
	s.CurrentPage = &v
	return s
}

func (s *QueryContractCompareListResponseBodyResult) SetData(v []*QueryContractCompareListResponseBodyResultData) *QueryContractCompareListResponseBodyResult {
	s.Data = v
	return s
}

func (s *QueryContractCompareListResponseBodyResult) SetTotalCount(v int32) *QueryContractCompareListResponseBodyResult {
	s.TotalCount = &v
	return s
}

type QueryContractCompareListResponseBodyResultData struct {
	ComparativeFileName *string `json:"comparativeFileName,omitempty" xml:"comparativeFileName,omitempty"`
	CompareStatus       *string `json:"compareStatus,omitempty" xml:"compareStatus,omitempty"`
	CompareTaskId       *string `json:"compareTaskId,omitempty" xml:"compareTaskId,omitempty"`
	GmtCreate           *string `json:"gmtCreate,omitempty" xml:"gmtCreate,omitempty"`
	GmtModified         *string `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	InitiatorUid        *string `json:"initiatorUid,omitempty" xml:"initiatorUid,omitempty"`
	RequestId           *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	Result              *string `json:"result,omitempty" xml:"result,omitempty"`
	StandardFileName    *string `json:"standardFileName,omitempty" xml:"standardFileName,omitempty"`
}

func (s QueryContractCompareListResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareListResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *QueryContractCompareListResponseBodyResultData) SetComparativeFileName(v string) *QueryContractCompareListResponseBodyResultData {
	s.ComparativeFileName = &v
	return s
}

func (s *QueryContractCompareListResponseBodyResultData) SetCompareStatus(v string) *QueryContractCompareListResponseBodyResultData {
	s.CompareStatus = &v
	return s
}

func (s *QueryContractCompareListResponseBodyResultData) SetCompareTaskId(v string) *QueryContractCompareListResponseBodyResultData {
	s.CompareTaskId = &v
	return s
}

func (s *QueryContractCompareListResponseBodyResultData) SetGmtCreate(v string) *QueryContractCompareListResponseBodyResultData {
	s.GmtCreate = &v
	return s
}

func (s *QueryContractCompareListResponseBodyResultData) SetGmtModified(v string) *QueryContractCompareListResponseBodyResultData {
	s.GmtModified = &v
	return s
}

func (s *QueryContractCompareListResponseBodyResultData) SetInitiatorUid(v string) *QueryContractCompareListResponseBodyResultData {
	s.InitiatorUid = &v
	return s
}

func (s *QueryContractCompareListResponseBodyResultData) SetRequestId(v string) *QueryContractCompareListResponseBodyResultData {
	s.RequestId = &v
	return s
}

func (s *QueryContractCompareListResponseBodyResultData) SetResult(v string) *QueryContractCompareListResponseBodyResultData {
	s.Result = &v
	return s
}

func (s *QueryContractCompareListResponseBodyResultData) SetStandardFileName(v string) *QueryContractCompareListResponseBodyResultData {
	s.StandardFileName = &v
	return s
}

type QueryContractCompareListResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryContractCompareListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryContractCompareListResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareListResponse) GoString() string {
	return s.String()
}

func (s *QueryContractCompareListResponse) SetHeaders(v map[string]*string) *QueryContractCompareListResponse {
	s.Headers = v
	return s
}

func (s *QueryContractCompareListResponse) SetStatusCode(v int32) *QueryContractCompareListResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryContractCompareListResponse) SetBody(v *QueryContractCompareListResponseBody) *QueryContractCompareListResponse {
	s.Body = v
	return s
}

type QueryContractCompareResultHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryContractCompareResultHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareResultHeaders) GoString() string {
	return s.String()
}

func (s *QueryContractCompareResultHeaders) SetCommonHeaders(v map[string]*string) *QueryContractCompareResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryContractCompareResultHeaders) SetXAcsDingtalkAccessToken(v string) *QueryContractCompareResultHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryContractCompareResultRequest struct {
	// This parameter is required.
	CompareTaskId *string `json:"compareTaskId,omitempty" xml:"compareTaskId,omitempty"`
	// This parameter is required.
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryContractCompareResultRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareResultRequest) GoString() string {
	return s.String()
}

func (s *QueryContractCompareResultRequest) SetCompareTaskId(v string) *QueryContractCompareResultRequest {
	s.CompareTaskId = &v
	return s
}

func (s *QueryContractCompareResultRequest) SetRequestId(v string) *QueryContractCompareResultRequest {
	s.RequestId = &v
	return s
}

type QueryContractCompareResultResponseBody struct {
	Result  *QueryContractCompareResultResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                         `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryContractCompareResultResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareResultResponseBody) GoString() string {
	return s.String()
}

func (s *QueryContractCompareResultResponseBody) SetResult(v *QueryContractCompareResultResponseBodyResult) *QueryContractCompareResultResponseBody {
	s.Result = v
	return s
}

func (s *QueryContractCompareResultResponseBody) SetSuccess(v bool) *QueryContractCompareResultResponseBody {
	s.Success = &v
	return s
}

type QueryContractCompareResultResponseBodyResult struct {
	Data      *QueryContractCompareResultResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                           `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryContractCompareResultResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareResultResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryContractCompareResultResponseBodyResult) SetData(v *QueryContractCompareResultResponseBodyResultData) *QueryContractCompareResultResponseBodyResult {
	s.Data = v
	return s
}

func (s *QueryContractCompareResultResponseBodyResult) SetRequestId(v string) *QueryContractCompareResultResponseBodyResult {
	s.RequestId = &v
	return s
}

type QueryContractCompareResultResponseBodyResultData struct {
	CompareDetail    *QueryContractCompareResultResponseBodyResultDataCompareDetail `json:"compareDetail,omitempty" xml:"compareDetail,omitempty" type:"Struct"`
	CompareDetailUrl *string                                                        `json:"compareDetailUrl,omitempty" xml:"compareDetailUrl,omitempty"`
	CompareStatus    *string                                                        `json:"compareStatus,omitempty" xml:"compareStatus,omitempty"`
}

func (s QueryContractCompareResultResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareResultResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *QueryContractCompareResultResponseBodyResultData) SetCompareDetail(v *QueryContractCompareResultResponseBodyResultDataCompareDetail) *QueryContractCompareResultResponseBodyResultData {
	s.CompareDetail = v
	return s
}

func (s *QueryContractCompareResultResponseBodyResultData) SetCompareDetailUrl(v string) *QueryContractCompareResultResponseBodyResultData {
	s.CompareDetailUrl = &v
	return s
}

func (s *QueryContractCompareResultResponseBodyResultData) SetCompareStatus(v string) *QueryContractCompareResultResponseBodyResultData {
	s.CompareStatus = &v
	return s
}

type QueryContractCompareResultResponseBodyResultDataCompareDetail struct {
	Details         []*QueryContractCompareResultResponseBodyResultDataCompareDetailDetails       `json:"details,omitempty" xml:"details,omitempty" type:"Repeated"`
	DifferenceCount *QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount `json:"differenceCount,omitempty" xml:"differenceCount,omitempty" type:"Struct"`
}

func (s QueryContractCompareResultResponseBodyResultDataCompareDetail) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareResultResponseBodyResultDataCompareDetail) GoString() string {
	return s.String()
}

func (s *QueryContractCompareResultResponseBodyResultDataCompareDetail) SetDetails(v []*QueryContractCompareResultResponseBodyResultDataCompareDetailDetails) *QueryContractCompareResultResponseBodyResultDataCompareDetail {
	s.Details = v
	return s
}

func (s *QueryContractCompareResultResponseBodyResultDataCompareDetail) SetDifferenceCount(v *QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount) *QueryContractCompareResultResponseBodyResultDataCompareDetail {
	s.DifferenceCount = v
	return s
}

type QueryContractCompareResultResponseBodyResultDataCompareDetailDetails struct {
	CompareWords  *string `json:"compareWords,omitempty" xml:"compareWords,omitempty"`
	OriginalWords *string `json:"originalWords,omitempty" xml:"originalWords,omitempty"`
	Type          *int32  `json:"type,omitempty" xml:"type,omitempty"`
}

func (s QueryContractCompareResultResponseBodyResultDataCompareDetailDetails) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareResultResponseBodyResultDataCompareDetailDetails) GoString() string {
	return s.String()
}

func (s *QueryContractCompareResultResponseBodyResultDataCompareDetailDetails) SetCompareWords(v string) *QueryContractCompareResultResponseBodyResultDataCompareDetailDetails {
	s.CompareWords = &v
	return s
}

func (s *QueryContractCompareResultResponseBodyResultDataCompareDetailDetails) SetOriginalWords(v string) *QueryContractCompareResultResponseBodyResultDataCompareDetailDetails {
	s.OriginalWords = &v
	return s
}

func (s *QueryContractCompareResultResponseBodyResultDataCompareDetailDetails) SetType(v int32) *QueryContractCompareResultResponseBodyResultDataCompareDetailDetails {
	s.Type = &v
	return s
}

type QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount struct {
	Add     *int32 `json:"add,omitempty" xml:"add,omitempty"`
	Delete  *int32 `json:"delete,omitempty" xml:"delete,omitempty"`
	Replace *int32 `json:"replace,omitempty" xml:"replace,omitempty"`
	Total   *int32 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount) GoString() string {
	return s.String()
}

func (s *QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount) SetAdd(v int32) *QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount {
	s.Add = &v
	return s
}

func (s *QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount) SetDelete(v int32) *QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount {
	s.Delete = &v
	return s
}

func (s *QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount) SetReplace(v int32) *QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount {
	s.Replace = &v
	return s
}

func (s *QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount) SetTotal(v int32) *QueryContractCompareResultResponseBodyResultDataCompareDetailDifferenceCount {
	s.Total = &v
	return s
}

type QueryContractCompareResultResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryContractCompareResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryContractCompareResultResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryContractCompareResultResponse) GoString() string {
	return s.String()
}

func (s *QueryContractCompareResultResponse) SetHeaders(v map[string]*string) *QueryContractCompareResultResponse {
	s.Headers = v
	return s
}

func (s *QueryContractCompareResultResponse) SetStatusCode(v int32) *QueryContractCompareResultResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryContractCompareResultResponse) SetBody(v *QueryContractCompareResultResponseBody) *QueryContractCompareResultResponse {
	s.Body = v
	return s
}

type QueryContractExtractResultHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryContractExtractResultHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryContractExtractResultHeaders) GoString() string {
	return s.String()
}

func (s *QueryContractExtractResultHeaders) SetCommonHeaders(v map[string]*string) *QueryContractExtractResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryContractExtractResultHeaders) SetXAcsDingtalkAccessToken(v string) *QueryContractExtractResultHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryContractExtractResultRequest struct {
	// This parameter is required.
	ExtractTaskId *string `json:"extractTaskId,omitempty" xml:"extractTaskId,omitempty"`
	// This parameter is required.
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryContractExtractResultRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryContractExtractResultRequest) GoString() string {
	return s.String()
}

func (s *QueryContractExtractResultRequest) SetExtractTaskId(v string) *QueryContractExtractResultRequest {
	s.ExtractTaskId = &v
	return s
}

func (s *QueryContractExtractResultRequest) SetRequestId(v string) *QueryContractExtractResultRequest {
	s.RequestId = &v
	return s
}

type QueryContractExtractResultResponseBody struct {
	Result  *QueryContractExtractResultResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                         `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryContractExtractResultResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryContractExtractResultResponseBody) GoString() string {
	return s.String()
}

func (s *QueryContractExtractResultResponseBody) SetResult(v *QueryContractExtractResultResponseBodyResult) *QueryContractExtractResultResponseBody {
	s.Result = v
	return s
}

func (s *QueryContractExtractResultResponseBody) SetSuccess(v bool) *QueryContractExtractResultResponseBody {
	s.Success = &v
	return s
}

type QueryContractExtractResultResponseBodyResult struct {
	Data      *QueryContractExtractResultResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                           `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryContractExtractResultResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryContractExtractResultResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryContractExtractResultResponseBodyResult) SetData(v *QueryContractExtractResultResponseBodyResultData) *QueryContractExtractResultResponseBodyResult {
	s.Data = v
	return s
}

func (s *QueryContractExtractResultResponseBodyResult) SetRequestId(v string) *QueryContractExtractResultResponseBodyResult {
	s.RequestId = &v
	return s
}

type QueryContractExtractResultResponseBodyResultData struct {
	ExtractEntities []*QueryContractExtractResultResponseBodyResultDataExtractEntities `json:"extractEntities,omitempty" xml:"extractEntities,omitempty" type:"Repeated"`
	ExtractStatus   *string                                                            `json:"extractStatus,omitempty" xml:"extractStatus,omitempty"`
}

func (s QueryContractExtractResultResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s QueryContractExtractResultResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *QueryContractExtractResultResponseBodyResultData) SetExtractEntities(v []*QueryContractExtractResultResponseBodyResultDataExtractEntities) *QueryContractExtractResultResponseBodyResultData {
	s.ExtractEntities = v
	return s
}

func (s *QueryContractExtractResultResponseBodyResultData) SetExtractStatus(v string) *QueryContractExtractResultResponseBodyResultData {
	s.ExtractStatus = &v
	return s
}

type QueryContractExtractResultResponseBodyResultDataExtractEntities struct {
	Key   *string `json:"key,omitempty" xml:"key,omitempty"`
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s QueryContractExtractResultResponseBodyResultDataExtractEntities) String() string {
	return tea.Prettify(s)
}

func (s QueryContractExtractResultResponseBodyResultDataExtractEntities) GoString() string {
	return s.String()
}

func (s *QueryContractExtractResultResponseBodyResultDataExtractEntities) SetKey(v string) *QueryContractExtractResultResponseBodyResultDataExtractEntities {
	s.Key = &v
	return s
}

func (s *QueryContractExtractResultResponseBodyResultDataExtractEntities) SetValue(v string) *QueryContractExtractResultResponseBodyResultDataExtractEntities {
	s.Value = &v
	return s
}

type QueryContractExtractResultResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryContractExtractResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryContractExtractResultResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryContractExtractResultResponse) GoString() string {
	return s.String()
}

func (s *QueryContractExtractResultResponse) SetHeaders(v map[string]*string) *QueryContractExtractResultResponse {
	s.Headers = v
	return s
}

func (s *QueryContractExtractResultResponse) SetStatusCode(v int32) *QueryContractExtractResultResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryContractExtractResultResponse) SetBody(v *QueryContractExtractResultResponseBody) *QueryContractExtractResultResponse {
	s.Body = v
	return s
}

type QueryContractReviewResultHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryContractReviewResultHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryContractReviewResultHeaders) GoString() string {
	return s.String()
}

func (s *QueryContractReviewResultHeaders) SetCommonHeaders(v map[string]*string) *QueryContractReviewResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryContractReviewResultHeaders) SetXAcsDingtalkAccessToken(v string) *QueryContractReviewResultHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryContractReviewResultRequest struct {
	// This parameter is required.
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// This parameter is required.
	ReviewTaskId *string `json:"reviewTaskId,omitempty" xml:"reviewTaskId,omitempty"`
}

func (s QueryContractReviewResultRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryContractReviewResultRequest) GoString() string {
	return s.String()
}

func (s *QueryContractReviewResultRequest) SetRequestId(v string) *QueryContractReviewResultRequest {
	s.RequestId = &v
	return s
}

func (s *QueryContractReviewResultRequest) SetReviewTaskId(v string) *QueryContractReviewResultRequest {
	s.ReviewTaskId = &v
	return s
}

type QueryContractReviewResultResponseBody struct {
	Result  *QueryContractReviewResultResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                        `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryContractReviewResultResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryContractReviewResultResponseBody) GoString() string {
	return s.String()
}

func (s *QueryContractReviewResultResponseBody) SetResult(v *QueryContractReviewResultResponseBodyResult) *QueryContractReviewResultResponseBody {
	s.Result = v
	return s
}

func (s *QueryContractReviewResultResponseBody) SetSuccess(v bool) *QueryContractReviewResultResponseBody {
	s.Success = &v
	return s
}

type QueryContractReviewResultResponseBodyResult struct {
	Data      *QueryContractReviewResultResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                          `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryContractReviewResultResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryContractReviewResultResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryContractReviewResultResponseBodyResult) SetData(v *QueryContractReviewResultResponseBodyResultData) *QueryContractReviewResultResponseBodyResult {
	s.Data = v
	return s
}

func (s *QueryContractReviewResultResponseBodyResult) SetRequestId(v string) *QueryContractReviewResultResponseBodyResult {
	s.RequestId = &v
	return s
}

type QueryContractReviewResultResponseBodyResultData struct {
	ReviewRiskDetail   []*QueryContractReviewResultResponseBodyResultDataReviewRiskDetail `json:"reviewRiskDetail,omitempty" xml:"reviewRiskDetail,omitempty" type:"Repeated"`
	ReviewRiskOverview *QueryContractReviewResultResponseBodyResultDataReviewRiskOverview `json:"reviewRiskOverview,omitempty" xml:"reviewRiskOverview,omitempty" type:"Struct"`
	ReviewStatus       *QueryContractReviewResultResponseBodyResultDataReviewStatus       `json:"reviewStatus,omitempty" xml:"reviewStatus,omitempty" type:"Struct"`
}

func (s QueryContractReviewResultResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s QueryContractReviewResultResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *QueryContractReviewResultResponseBodyResultData) SetReviewRiskDetail(v []*QueryContractReviewResultResponseBodyResultDataReviewRiskDetail) *QueryContractReviewResultResponseBodyResultData {
	s.ReviewRiskDetail = v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultData) SetReviewRiskOverview(v *QueryContractReviewResultResponseBodyResultDataReviewRiskOverview) *QueryContractReviewResultResponseBodyResultData {
	s.ReviewRiskOverview = v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultData) SetReviewStatus(v *QueryContractReviewResultResponseBodyResultDataReviewStatus) *QueryContractReviewResultResponseBodyResultData {
	s.ReviewStatus = v
	return s
}

type QueryContractReviewResultResponseBodyResultDataReviewRiskDetail struct {
	ExamineBrief  *string                                                                    `json:"examineBrief,omitempty" xml:"examineBrief,omitempty"`
	ExamineResult *string                                                                    `json:"examineResult,omitempty" xml:"examineResult,omitempty"`
	ExamineStatus *string                                                                    `json:"examineStatus,omitempty" xml:"examineStatus,omitempty"`
	RiskLevel     *string                                                                    `json:"riskLevel,omitempty" xml:"riskLevel,omitempty"`
	RuleSequence  *string                                                                    `json:"ruleSequence,omitempty" xml:"ruleSequence,omitempty"`
	RuleTag       *string                                                                    `json:"ruleTag,omitempty" xml:"ruleTag,omitempty"`
	RuleTitle     *string                                                                    `json:"ruleTitle,omitempty" xml:"ruleTitle,omitempty"`
	SubRisks      []*QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks `json:"subRisks,omitempty" xml:"subRisks,omitempty" type:"Repeated"`
}

func (s QueryContractReviewResultResponseBodyResultDataReviewRiskDetail) String() string {
	return tea.Prettify(s)
}

func (s QueryContractReviewResultResponseBodyResultDataReviewRiskDetail) GoString() string {
	return s.String()
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail) SetExamineBrief(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail {
	s.ExamineBrief = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail) SetExamineResult(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail {
	s.ExamineResult = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail) SetExamineStatus(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail {
	s.ExamineStatus = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail) SetRiskLevel(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail {
	s.RiskLevel = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail) SetRuleSequence(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail {
	s.RuleSequence = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail) SetRuleTag(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail {
	s.RuleTag = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail) SetRuleTitle(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail {
	s.RuleTitle = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail) SetSubRisks(v []*QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetail {
	s.SubRisks = v
	return s
}

type QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks struct {
	OriginalContent *string `json:"originalContent,omitempty" xml:"originalContent,omitempty"`
	ResultContent   *string `json:"resultContent,omitempty" xml:"resultContent,omitempty"`
	ResultType      *string `json:"resultType,omitempty" xml:"resultType,omitempty"`
	RiskBrief       *string `json:"riskBrief,omitempty" xml:"riskBrief,omitempty"`
	RiskClause      *string `json:"riskClause,omitempty" xml:"riskClause,omitempty"`
	RiskExplain     *string `json:"riskExplain,omitempty" xml:"riskExplain,omitempty"`
}

func (s QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) String() string {
	return tea.Prettify(s)
}

func (s QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) GoString() string {
	return s.String()
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) SetOriginalContent(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks {
	s.OriginalContent = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) SetResultContent(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks {
	s.ResultContent = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) SetResultType(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks {
	s.ResultType = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) SetRiskBrief(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks {
	s.RiskBrief = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) SetRiskClause(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks {
	s.RiskClause = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks) SetRiskExplain(v string) *QueryContractReviewResultResponseBodyResultDataReviewRiskDetailSubRisks {
	s.RiskExplain = &v
	return s
}

type QueryContractReviewResultResponseBodyResultDataReviewRiskOverview struct {
	HasRisk    *bool  `json:"hasRisk,omitempty" xml:"hasRisk,omitempty"`
	HighRisk   *int32 `json:"highRisk,omitempty" xml:"highRisk,omitempty"`
	LowRisk    *int32 `json:"lowRisk,omitempty" xml:"lowRisk,omitempty"`
	MediumRisk *int32 `json:"mediumRisk,omitempty" xml:"mediumRisk,omitempty"`
}

func (s QueryContractReviewResultResponseBodyResultDataReviewRiskOverview) String() string {
	return tea.Prettify(s)
}

func (s QueryContractReviewResultResponseBodyResultDataReviewRiskOverview) GoString() string {
	return s.String()
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskOverview) SetHasRisk(v bool) *QueryContractReviewResultResponseBodyResultDataReviewRiskOverview {
	s.HasRisk = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskOverview) SetHighRisk(v int32) *QueryContractReviewResultResponseBodyResultDataReviewRiskOverview {
	s.HighRisk = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskOverview) SetLowRisk(v int32) *QueryContractReviewResultResponseBodyResultDataReviewRiskOverview {
	s.LowRisk = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewRiskOverview) SetMediumRisk(v int32) *QueryContractReviewResultResponseBodyResultDataReviewRiskOverview {
	s.MediumRisk = &v
	return s
}

type QueryContractReviewResultResponseBodyResultDataReviewStatus struct {
	Overview *string `json:"overview,omitempty" xml:"overview,omitempty"`
	Result   *string `json:"result,omitempty" xml:"result,omitempty"`
	Rule     *string `json:"rule,omitempty" xml:"rule,omitempty"`
	Stage    *string `json:"stage,omitempty" xml:"stage,omitempty"`
}

func (s QueryContractReviewResultResponseBodyResultDataReviewStatus) String() string {
	return tea.Prettify(s)
}

func (s QueryContractReviewResultResponseBodyResultDataReviewStatus) GoString() string {
	return s.String()
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewStatus) SetOverview(v string) *QueryContractReviewResultResponseBodyResultDataReviewStatus {
	s.Overview = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewStatus) SetResult(v string) *QueryContractReviewResultResponseBodyResultDataReviewStatus {
	s.Result = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewStatus) SetRule(v string) *QueryContractReviewResultResponseBodyResultDataReviewStatus {
	s.Rule = &v
	return s
}

func (s *QueryContractReviewResultResponseBodyResultDataReviewStatus) SetStage(v string) *QueryContractReviewResultResponseBodyResultDataReviewStatus {
	s.Stage = &v
	return s
}

type QueryContractReviewResultResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryContractReviewResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryContractReviewResultResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryContractReviewResultResponse) GoString() string {
	return s.String()
}

func (s *QueryContractReviewResultResponse) SetHeaders(v map[string]*string) *QueryContractReviewResultResponse {
	s.Headers = v
	return s
}

func (s *QueryContractReviewResultResponse) SetStatusCode(v int32) *QueryContractReviewResultResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryContractReviewResultResponse) SetBody(v *QueryContractReviewResultResponseBody) *QueryContractReviewResultResponse {
	s.Body = v
	return s
}

type QueryContractSignInfoHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryContractSignInfoHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryContractSignInfoHeaders) GoString() string {
	return s.String()
}

func (s *QueryContractSignInfoHeaders) SetCommonHeaders(v map[string]*string) *QueryContractSignInfoHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryContractSignInfoHeaders) SetXAcsDingtalkAccessToken(v string) *QueryContractSignInfoHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryContractSignInfoRequest struct {
	ContractBizId *string `json:"contractBizId,omitempty" xml:"contractBizId,omitempty"`
	CorpId        *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	StaffId       *string `json:"staffId,omitempty" xml:"staffId,omitempty"`
}

func (s QueryContractSignInfoRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryContractSignInfoRequest) GoString() string {
	return s.String()
}

func (s *QueryContractSignInfoRequest) SetContractBizId(v string) *QueryContractSignInfoRequest {
	s.ContractBizId = &v
	return s
}

func (s *QueryContractSignInfoRequest) SetCorpId(v string) *QueryContractSignInfoRequest {
	s.CorpId = &v
	return s
}

func (s *QueryContractSignInfoRequest) SetStaffId(v string) *QueryContractSignInfoRequest {
	s.StaffId = &v
	return s
}

type QueryContractSignInfoResponseBody struct {
	Result  *QueryContractSignInfoResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                    `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryContractSignInfoResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryContractSignInfoResponseBody) GoString() string {
	return s.String()
}

func (s *QueryContractSignInfoResponseBody) SetResult(v *QueryContractSignInfoResponseBodyResult) *QueryContractSignInfoResponseBody {
	s.Result = v
	return s
}

func (s *QueryContractSignInfoResponseBody) SetSuccess(v bool) *QueryContractSignInfoResponseBody {
	s.Success = &v
	return s
}

type QueryContractSignInfoResponseBodyResult struct {
	ActualOriginator        *QueryContractSignInfoResponseBodyResultActualOriginator          `json:"actualOriginator,omitempty" xml:"actualOriginator,omitempty" type:"Struct"`
	AmountType              *string                                                           `json:"amountType,omitempty" xml:"amountType,omitempty"`
	ApplicantDate           *int64                                                            `json:"applicantDate,omitempty" xml:"applicantDate,omitempty"`
	ApproveTime             *int64                                                            `json:"approveTime,omitempty" xml:"approveTime,omitempty"`
	BizId                   *string                                                           `json:"bizId,omitempty" xml:"bizId,omitempty"`
	ContractAmount          *string                                                           `json:"contractAmount,omitempty" xml:"contractAmount,omitempty"`
	ContractAmountMethod    *string                                                           `json:"contractAmountMethod,omitempty" xml:"contractAmountMethod,omitempty"`
	ContractAttachmentFiles []*QueryContractSignInfoResponseBodyResultContractAttachmentFiles `json:"contractAttachmentFiles,omitempty" xml:"contractAttachmentFiles,omitempty" type:"Repeated"`
	ContractContentFiles    []*QueryContractSignInfoResponseBodyResultContractContentFiles    `json:"contractContentFiles,omitempty" xml:"contractContentFiles,omitempty" type:"Repeated"`
	ContractEndDate         *int64                                                            `json:"contractEndDate,omitempty" xml:"contractEndDate,omitempty"`
	ContractId              *int32                                                            `json:"contractId,omitempty" xml:"contractId,omitempty"`
	ContractName            *string                                                           `json:"contractName,omitempty" xml:"contractName,omitempty"`
	ContractNo              *string                                                           `json:"contractNo,omitempty" xml:"contractNo,omitempty"`
	ContractRemark          *string                                                           `json:"contractRemark,omitempty" xml:"contractRemark,omitempty"`
	ContractStartDate       *int64                                                            `json:"contractStartDate,omitempty" xml:"contractStartDate,omitempty"`
	ContractStatus          *string                                                           `json:"contractStatus,omitempty" xml:"contractStatus,omitempty"`
	ContractTermType        *string                                                           `json:"contractTermType,omitempty" xml:"contractTermType,omitempty"`
	CurrencyCode            *string                                                           `json:"currencyCode,omitempty" xml:"currencyCode,omitempty"`
	DeptName                *string                                                           `json:"deptName,omitempty" xml:"deptName,omitempty"`
	DirectoryName           *string                                                           `json:"directoryName,omitempty" xml:"directoryName,omitempty"`
	EffectiveStatus         *string                                                           `json:"effectiveStatus,omitempty" xml:"effectiveStatus,omitempty"`
	GmtCreate               *int64                                                            `json:"gmtCreate,omitempty" xml:"gmtCreate,omitempty"`
	GmtModified             *int64                                                            `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	OppositeParties         []*QueryContractSignInfoResponseBodyResultOppositeParties         `json:"oppositeParties,omitempty" xml:"oppositeParties,omitempty" type:"Repeated"`
	OurParties              []*QueryContractSignInfoResponseBodyResultOurParties              `json:"ourParties,omitempty" xml:"ourParties,omitempty" type:"Repeated"`
	OwnerName               *string                                                           `json:"ownerName,omitempty" xml:"ownerName,omitempty"`
	OwnerStaffId            *string                                                           `json:"ownerStaffId,omitempty" xml:"ownerStaffId,omitempty"`
	ProcessInstanceId       *string                                                           `json:"processInstanceId,omitempty" xml:"processInstanceId,omitempty"`
	Signers                 []*QueryContractSignInfoResponseBodyResultSigners                 `json:"signers,omitempty" xml:"signers,omitempty" type:"Repeated"`
}

func (s QueryContractSignInfoResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryContractSignInfoResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryContractSignInfoResponseBodyResult) SetActualOriginator(v *QueryContractSignInfoResponseBodyResultActualOriginator) *QueryContractSignInfoResponseBodyResult {
	s.ActualOriginator = v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetAmountType(v string) *QueryContractSignInfoResponseBodyResult {
	s.AmountType = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetApplicantDate(v int64) *QueryContractSignInfoResponseBodyResult {
	s.ApplicantDate = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetApproveTime(v int64) *QueryContractSignInfoResponseBodyResult {
	s.ApproveTime = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetBizId(v string) *QueryContractSignInfoResponseBodyResult {
	s.BizId = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetContractAmount(v string) *QueryContractSignInfoResponseBodyResult {
	s.ContractAmount = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetContractAmountMethod(v string) *QueryContractSignInfoResponseBodyResult {
	s.ContractAmountMethod = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetContractAttachmentFiles(v []*QueryContractSignInfoResponseBodyResultContractAttachmentFiles) *QueryContractSignInfoResponseBodyResult {
	s.ContractAttachmentFiles = v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetContractContentFiles(v []*QueryContractSignInfoResponseBodyResultContractContentFiles) *QueryContractSignInfoResponseBodyResult {
	s.ContractContentFiles = v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetContractEndDate(v int64) *QueryContractSignInfoResponseBodyResult {
	s.ContractEndDate = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetContractId(v int32) *QueryContractSignInfoResponseBodyResult {
	s.ContractId = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetContractName(v string) *QueryContractSignInfoResponseBodyResult {
	s.ContractName = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetContractNo(v string) *QueryContractSignInfoResponseBodyResult {
	s.ContractNo = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetContractRemark(v string) *QueryContractSignInfoResponseBodyResult {
	s.ContractRemark = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetContractStartDate(v int64) *QueryContractSignInfoResponseBodyResult {
	s.ContractStartDate = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetContractStatus(v string) *QueryContractSignInfoResponseBodyResult {
	s.ContractStatus = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetContractTermType(v string) *QueryContractSignInfoResponseBodyResult {
	s.ContractTermType = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetCurrencyCode(v string) *QueryContractSignInfoResponseBodyResult {
	s.CurrencyCode = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetDeptName(v string) *QueryContractSignInfoResponseBodyResult {
	s.DeptName = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetDirectoryName(v string) *QueryContractSignInfoResponseBodyResult {
	s.DirectoryName = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetEffectiveStatus(v string) *QueryContractSignInfoResponseBodyResult {
	s.EffectiveStatus = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetGmtCreate(v int64) *QueryContractSignInfoResponseBodyResult {
	s.GmtCreate = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetGmtModified(v int64) *QueryContractSignInfoResponseBodyResult {
	s.GmtModified = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetOppositeParties(v []*QueryContractSignInfoResponseBodyResultOppositeParties) *QueryContractSignInfoResponseBodyResult {
	s.OppositeParties = v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetOurParties(v []*QueryContractSignInfoResponseBodyResultOurParties) *QueryContractSignInfoResponseBodyResult {
	s.OurParties = v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetOwnerName(v string) *QueryContractSignInfoResponseBodyResult {
	s.OwnerName = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetOwnerStaffId(v string) *QueryContractSignInfoResponseBodyResult {
	s.OwnerStaffId = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetProcessInstanceId(v string) *QueryContractSignInfoResponseBodyResult {
	s.ProcessInstanceId = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResult) SetSigners(v []*QueryContractSignInfoResponseBodyResultSigners) *QueryContractSignInfoResponseBodyResult {
	s.Signers = v
	return s
}

type QueryContractSignInfoResponseBodyResultActualOriginator struct {
	Name    *string `json:"name,omitempty" xml:"name,omitempty"`
	StaffId *string `json:"staffId,omitempty" xml:"staffId,omitempty"`
}

func (s QueryContractSignInfoResponseBodyResultActualOriginator) String() string {
	return tea.Prettify(s)
}

func (s QueryContractSignInfoResponseBodyResultActualOriginator) GoString() string {
	return s.String()
}

func (s *QueryContractSignInfoResponseBodyResultActualOriginator) SetName(v string) *QueryContractSignInfoResponseBodyResultActualOriginator {
	s.Name = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultActualOriginator) SetStaffId(v string) *QueryContractSignInfoResponseBodyResultActualOriginator {
	s.StaffId = &v
	return s
}

type QueryContractSignInfoResponseBodyResultContractAttachmentFiles struct {
	FileDownloadUrl *string `json:"fileDownloadUrl,omitempty" xml:"fileDownloadUrl,omitempty"`
	FileId          *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName        *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize        *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType        *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId         *int64  `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s QueryContractSignInfoResponseBodyResultContractAttachmentFiles) String() string {
	return tea.Prettify(s)
}

func (s QueryContractSignInfoResponseBodyResultContractAttachmentFiles) GoString() string {
	return s.String()
}

func (s *QueryContractSignInfoResponseBodyResultContractAttachmentFiles) SetFileDownloadUrl(v string) *QueryContractSignInfoResponseBodyResultContractAttachmentFiles {
	s.FileDownloadUrl = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultContractAttachmentFiles) SetFileId(v string) *QueryContractSignInfoResponseBodyResultContractAttachmentFiles {
	s.FileId = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultContractAttachmentFiles) SetFileName(v string) *QueryContractSignInfoResponseBodyResultContractAttachmentFiles {
	s.FileName = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultContractAttachmentFiles) SetFileSize(v int64) *QueryContractSignInfoResponseBodyResultContractAttachmentFiles {
	s.FileSize = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultContractAttachmentFiles) SetFileType(v string) *QueryContractSignInfoResponseBodyResultContractAttachmentFiles {
	s.FileType = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultContractAttachmentFiles) SetSpaceId(v int64) *QueryContractSignInfoResponseBodyResultContractAttachmentFiles {
	s.SpaceId = &v
	return s
}

type QueryContractSignInfoResponseBodyResultContractContentFiles struct {
	FileDownloadUrl *string `json:"fileDownloadUrl,omitempty" xml:"fileDownloadUrl,omitempty"`
	FileId          *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName        *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize        *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType        *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId         *int64  `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s QueryContractSignInfoResponseBodyResultContractContentFiles) String() string {
	return tea.Prettify(s)
}

func (s QueryContractSignInfoResponseBodyResultContractContentFiles) GoString() string {
	return s.String()
}

func (s *QueryContractSignInfoResponseBodyResultContractContentFiles) SetFileDownloadUrl(v string) *QueryContractSignInfoResponseBodyResultContractContentFiles {
	s.FileDownloadUrl = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultContractContentFiles) SetFileId(v string) *QueryContractSignInfoResponseBodyResultContractContentFiles {
	s.FileId = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultContractContentFiles) SetFileName(v string) *QueryContractSignInfoResponseBodyResultContractContentFiles {
	s.FileName = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultContractContentFiles) SetFileSize(v int64) *QueryContractSignInfoResponseBodyResultContractContentFiles {
	s.FileSize = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultContractContentFiles) SetFileType(v string) *QueryContractSignInfoResponseBodyResultContractContentFiles {
	s.FileType = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultContractContentFiles) SetSpaceId(v int64) *QueryContractSignInfoResponseBodyResultContractContentFiles {
	s.SpaceId = &v
	return s
}

type QueryContractSignInfoResponseBodyResultOppositeParties struct {
	Code        *string `json:"code,omitempty" xml:"code,omitempty"`
	Name        *string `json:"name,omitempty" xml:"name,omitempty"`
	Owner       *string `json:"owner,omitempty" xml:"owner,omitempty"`
	PhoneNumber *string `json:"phoneNumber,omitempty" xml:"phoneNumber,omitempty"`
	Type        *string `json:"type,omitempty" xml:"type,omitempty"`
	UniqueCode  *string `json:"uniqueCode,omitempty" xml:"uniqueCode,omitempty"`
}

func (s QueryContractSignInfoResponseBodyResultOppositeParties) String() string {
	return tea.Prettify(s)
}

func (s QueryContractSignInfoResponseBodyResultOppositeParties) GoString() string {
	return s.String()
}

func (s *QueryContractSignInfoResponseBodyResultOppositeParties) SetCode(v string) *QueryContractSignInfoResponseBodyResultOppositeParties {
	s.Code = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultOppositeParties) SetName(v string) *QueryContractSignInfoResponseBodyResultOppositeParties {
	s.Name = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultOppositeParties) SetOwner(v string) *QueryContractSignInfoResponseBodyResultOppositeParties {
	s.Owner = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultOppositeParties) SetPhoneNumber(v string) *QueryContractSignInfoResponseBodyResultOppositeParties {
	s.PhoneNumber = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultOppositeParties) SetType(v string) *QueryContractSignInfoResponseBodyResultOppositeParties {
	s.Type = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultOppositeParties) SetUniqueCode(v string) *QueryContractSignInfoResponseBodyResultOppositeParties {
	s.UniqueCode = &v
	return s
}

type QueryContractSignInfoResponseBodyResultOurParties struct {
	Code        *string `json:"code,omitempty" xml:"code,omitempty"`
	Name        *string `json:"name,omitempty" xml:"name,omitempty"`
	Owner       *string `json:"owner,omitempty" xml:"owner,omitempty"`
	PhoneNumber *string `json:"phoneNumber,omitempty" xml:"phoneNumber,omitempty"`
	Type        *string `json:"type,omitempty" xml:"type,omitempty"`
	UniqueCode  *string `json:"uniqueCode,omitempty" xml:"uniqueCode,omitempty"`
}

func (s QueryContractSignInfoResponseBodyResultOurParties) String() string {
	return tea.Prettify(s)
}

func (s QueryContractSignInfoResponseBodyResultOurParties) GoString() string {
	return s.String()
}

func (s *QueryContractSignInfoResponseBodyResultOurParties) SetCode(v string) *QueryContractSignInfoResponseBodyResultOurParties {
	s.Code = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultOurParties) SetName(v string) *QueryContractSignInfoResponseBodyResultOurParties {
	s.Name = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultOurParties) SetOwner(v string) *QueryContractSignInfoResponseBodyResultOurParties {
	s.Owner = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultOurParties) SetPhoneNumber(v string) *QueryContractSignInfoResponseBodyResultOurParties {
	s.PhoneNumber = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultOurParties) SetType(v string) *QueryContractSignInfoResponseBodyResultOurParties {
	s.Type = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultOurParties) SetUniqueCode(v string) *QueryContractSignInfoResponseBodyResultOurParties {
	s.UniqueCode = &v
	return s
}

type QueryContractSignInfoResponseBodyResultSigners struct {
	Name    *string `json:"name,omitempty" xml:"name,omitempty"`
	StaffId *string `json:"staffId,omitempty" xml:"staffId,omitempty"`
}

func (s QueryContractSignInfoResponseBodyResultSigners) String() string {
	return tea.Prettify(s)
}

func (s QueryContractSignInfoResponseBodyResultSigners) GoString() string {
	return s.String()
}

func (s *QueryContractSignInfoResponseBodyResultSigners) SetName(v string) *QueryContractSignInfoResponseBodyResultSigners {
	s.Name = &v
	return s
}

func (s *QueryContractSignInfoResponseBodyResultSigners) SetStaffId(v string) *QueryContractSignInfoResponseBodyResultSigners {
	s.StaffId = &v
	return s
}

type QueryContractSignInfoResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryContractSignInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryContractSignInfoResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryContractSignInfoResponse) GoString() string {
	return s.String()
}

func (s *QueryContractSignInfoResponse) SetHeaders(v map[string]*string) *QueryContractSignInfoResponse {
	s.Headers = v
	return s
}

func (s *QueryContractSignInfoResponse) SetStatusCode(v int32) *QueryContractSignInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryContractSignInfoResponse) SetBody(v *QueryContractSignInfoResponseBody) *QueryContractSignInfoResponse {
	s.Body = v
	return s
}

type QueryFileProcessResultHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryFileProcessResultHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryFileProcessResultHeaders) GoString() string {
	return s.String()
}

func (s *QueryFileProcessResultHeaders) SetCommonHeaders(v map[string]*string) *QueryFileProcessResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryFileProcessResultHeaders) SetXAcsDingtalkAccessToken(v string) *QueryFileProcessResultHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryFileProcessResultRequest struct {
	RenderTaskId *string `json:"renderTaskId,omitempty" xml:"renderTaskId,omitempty"`
}

func (s QueryFileProcessResultRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryFileProcessResultRequest) GoString() string {
	return s.String()
}

func (s *QueryFileProcessResultRequest) SetRenderTaskId(v string) *QueryFileProcessResultRequest {
	s.RenderTaskId = &v
	return s
}

type QueryFileProcessResultResponseBody struct {
	ErrorCode *string                                   `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                                   `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	Result    *QueryFileProcessResultResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success   *bool                                     `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryFileProcessResultResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryFileProcessResultResponseBody) GoString() string {
	return s.String()
}

func (s *QueryFileProcessResultResponseBody) SetErrorCode(v string) *QueryFileProcessResultResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *QueryFileProcessResultResponseBody) SetErrorMsg(v string) *QueryFileProcessResultResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *QueryFileProcessResultResponseBody) SetResult(v *QueryFileProcessResultResponseBodyResult) *QueryFileProcessResultResponseBody {
	s.Result = v
	return s
}

func (s *QueryFileProcessResultResponseBody) SetSuccess(v bool) *QueryFileProcessResultResponseBody {
	s.Success = &v
	return s
}

type QueryFileProcessResultResponseBodyResult struct {
	DownloadUrl  *string `json:"downloadUrl,omitempty" xml:"downloadUrl,omitempty"`
	PdfStatus    *string `json:"pdfStatus,omitempty" xml:"pdfStatus,omitempty"`
	RenderTaskId *string `json:"renderTaskId,omitempty" xml:"renderTaskId,omitempty"`
}

func (s QueryFileProcessResultResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryFileProcessResultResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryFileProcessResultResponseBodyResult) SetDownloadUrl(v string) *QueryFileProcessResultResponseBodyResult {
	s.DownloadUrl = &v
	return s
}

func (s *QueryFileProcessResultResponseBodyResult) SetPdfStatus(v string) *QueryFileProcessResultResponseBodyResult {
	s.PdfStatus = &v
	return s
}

func (s *QueryFileProcessResultResponseBodyResult) SetRenderTaskId(v string) *QueryFileProcessResultResponseBodyResult {
	s.RenderTaskId = &v
	return s
}

type QueryFileProcessResultResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryFileProcessResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryFileProcessResultResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryFileProcessResultResponse) GoString() string {
	return s.String()
}

func (s *QueryFileProcessResultResponse) SetHeaders(v map[string]*string) *QueryFileProcessResultResponse {
	s.Headers = v
	return s
}

func (s *QueryFileProcessResultResponse) SetStatusCode(v int32) *QueryFileProcessResultResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryFileProcessResultResponse) SetBody(v *QueryFileProcessResultResponseBody) *QueryFileProcessResultResponse {
	s.Body = v
	return s
}

type QuerySignFlowDetailHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QuerySignFlowDetailHeaders) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailHeaders) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailHeaders) SetCommonHeaders(v map[string]*string) *QuerySignFlowDetailHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QuerySignFlowDetailHeaders) SetXAcsDingtalkAccessToken(v string) *QuerySignFlowDetailHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QuerySignFlowDetailRequest struct {
	BizFlowId  *string `json:"bizFlowId,omitempty" xml:"bizFlowId,omitempty"`
	RequestId  *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	SignFlowId *string `json:"signFlowId,omitempty" xml:"signFlowId,omitempty"`
}

func (s QuerySignFlowDetailRequest) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailRequest) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailRequest) SetBizFlowId(v string) *QuerySignFlowDetailRequest {
	s.BizFlowId = &v
	return s
}

func (s *QuerySignFlowDetailRequest) SetRequestId(v string) *QuerySignFlowDetailRequest {
	s.RequestId = &v
	return s
}

func (s *QuerySignFlowDetailRequest) SetSignFlowId(v string) *QuerySignFlowDetailRequest {
	s.SignFlowId = &v
	return s
}

type QuerySignFlowDetailResponseBody struct {
	Result  *QuerySignFlowDetailResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                  `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QuerySignFlowDetailResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBody) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBody) SetResult(v *QuerySignFlowDetailResponseBodyResult) *QuerySignFlowDetailResponseBody {
	s.Result = v
	return s
}

func (s *QuerySignFlowDetailResponseBody) SetSuccess(v bool) *QuerySignFlowDetailResponseBody {
	s.Success = &v
	return s
}

type QuerySignFlowDetailResponseBodyResult struct {
	Data      *QuerySignFlowDetailResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                    `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResult) SetData(v *QuerySignFlowDetailResponseBodyResultData) *QuerySignFlowDetailResponseBodyResult {
	s.Data = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResult) SetRequestId(v string) *QuerySignFlowDetailResponseBodyResult {
	s.RequestId = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultData struct {
	BizFlowId  *string                                               `json:"bizFlowId,omitempty" xml:"bizFlowId,omitempty"`
	CreateTime *int64                                                `json:"createTime,omitempty" xml:"createTime,omitempty"`
	FillTasks  []*QuerySignFlowDetailResponseBodyResultDataFillTasks `json:"fillTasks,omitempty" xml:"fillTasks,omitempty" type:"Repeated"`
	FinishTime *int64                                                `json:"finishTime,omitempty" xml:"finishTime,omitempty"`
	// 流程类型：TEMPLATE / NORMAL。
	FlowType          *string                                                     `json:"flowType,omitempty" xml:"flowType,omitempty"`
	InitiateUrl       *string                                                     `json:"initiateUrl,omitempty" xml:"initiateUrl,omitempty"`
	SignDocs          []*QuerySignFlowDetailResponseBodyResultDataSignDocs        `json:"signDocs,omitempty" xml:"signDocs,omitempty" type:"Repeated"`
	SignFlowConfig    *QuerySignFlowDetailResponseBodyResultDataSignFlowConfig    `json:"signFlowConfig,omitempty" xml:"signFlowConfig,omitempty" type:"Struct"`
	SignFlowId        *string                                                     `json:"signFlowId,omitempty" xml:"signFlowId,omitempty"`
	SignFlowInitiator *QuerySignFlowDetailResponseBodyResultDataSignFlowInitiator `json:"signFlowInitiator,omitempty" xml:"signFlowInitiator,omitempty" type:"Struct"`
	SignFlowStatus    *string                                                     `json:"signFlowStatus,omitempty" xml:"signFlowStatus,omitempty"`
	SignTasks         []*QuerySignFlowDetailResponseBodyResultDataSignTasks       `json:"signTasks,omitempty" xml:"signTasks,omitempty" type:"Repeated"`
	Signers           []*QuerySignFlowDetailResponseBodyResultDataSigners         `json:"signers,omitempty" xml:"signers,omitempty" type:"Repeated"`
	StartTime         *int64                                                      `json:"startTime,omitempty" xml:"startTime,omitempty"`
	TemplateInfo      *QuerySignFlowDetailResponseBodyResultDataTemplateInfo      `json:"templateInfo,omitempty" xml:"templateInfo,omitempty" type:"Struct"`
}

func (s QuerySignFlowDetailResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetBizFlowId(v string) *QuerySignFlowDetailResponseBodyResultData {
	s.BizFlowId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetCreateTime(v int64) *QuerySignFlowDetailResponseBodyResultData {
	s.CreateTime = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetFillTasks(v []*QuerySignFlowDetailResponseBodyResultDataFillTasks) *QuerySignFlowDetailResponseBodyResultData {
	s.FillTasks = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetFinishTime(v int64) *QuerySignFlowDetailResponseBodyResultData {
	s.FinishTime = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetFlowType(v string) *QuerySignFlowDetailResponseBodyResultData {
	s.FlowType = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetInitiateUrl(v string) *QuerySignFlowDetailResponseBodyResultData {
	s.InitiateUrl = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetSignDocs(v []*QuerySignFlowDetailResponseBodyResultDataSignDocs) *QuerySignFlowDetailResponseBodyResultData {
	s.SignDocs = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetSignFlowConfig(v *QuerySignFlowDetailResponseBodyResultDataSignFlowConfig) *QuerySignFlowDetailResponseBodyResultData {
	s.SignFlowConfig = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetSignFlowId(v string) *QuerySignFlowDetailResponseBodyResultData {
	s.SignFlowId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetSignFlowInitiator(v *QuerySignFlowDetailResponseBodyResultDataSignFlowInitiator) *QuerySignFlowDetailResponseBodyResultData {
	s.SignFlowInitiator = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetSignFlowStatus(v string) *QuerySignFlowDetailResponseBodyResultData {
	s.SignFlowStatus = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetSignTasks(v []*QuerySignFlowDetailResponseBodyResultDataSignTasks) *QuerySignFlowDetailResponseBodyResultData {
	s.SignTasks = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetSigners(v []*QuerySignFlowDetailResponseBodyResultDataSigners) *QuerySignFlowDetailResponseBodyResultData {
	s.Signers = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetStartTime(v int64) *QuerySignFlowDetailResponseBodyResultData {
	s.StartTime = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultData) SetTemplateInfo(v *QuerySignFlowDetailResponseBodyResultDataTemplateInfo) *QuerySignFlowDetailResponseBodyResultData {
	s.TemplateInfo = v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataFillTasks struct {
	// 激活时间，毫秒；跳过或未激活时为空。
	ActivateTime *int64 `json:"activateTime,omitempty" xml:"activateTime,omitempty"`
	// 调用方填写任务业务 ID。
	BizFillTaskId *string `json:"bizFillTaskId,omitempty" xml:"bizFillTaskId,omitempty"`
	// 创建时间，毫秒。
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// 填写顺序。
	FillOrder *int32 `json:"fillOrder,omitempty" xml:"fillOrder,omitempty"`
	// 填写任务 ID。
	FillTaskId *string `json:"fillTaskId,omitempty" xml:"fillTaskId,omitempty"`
	// 模板填写方 ID。
	FillerId *string `json:"fillerId,omitempty" xml:"fillerId,omitempty"`
	// 填写人信息，手机号脱敏。
	FillerInfo *QuerySignFlowDetailResponseBodyResultDataFillTasksFillerInfo `json:"fillerInfo,omitempty" xml:"fillerInfo,omitempty" type:"Struct"`
	// 填写方名称快照。
	FillerName *string `json:"fillerName,omitempty" xml:"fillerName,omitempty"`
	// 完成或跳过时间，毫秒。
	FinishTime *int64 `json:"finishTime,omitempty" xml:"finishTime,omitempty"`
	// 发起时预填控件数。
	PrefilledComponentCount *int32 `json:"prefilledComponentCount,omitempty" xml:"prefilledComponentCount,omitempty"`
	// WAITING / RUNNING / FINISHED / SKIPPED / CANCELED。
	TaskStatus *string `json:"taskStatus,omitempty" xml:"taskStatus,omitempty"`
	// 负责控件总数。
	TotalComponentCount *int32 `json:"totalComponentCount,omitempty" xml:"totalComponentCount,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataFillTasks) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataFillTasks) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasks) SetActivateTime(v int64) *QuerySignFlowDetailResponseBodyResultDataFillTasks {
	s.ActivateTime = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasks) SetBizFillTaskId(v string) *QuerySignFlowDetailResponseBodyResultDataFillTasks {
	s.BizFillTaskId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasks) SetCreateTime(v int64) *QuerySignFlowDetailResponseBodyResultDataFillTasks {
	s.CreateTime = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasks) SetFillOrder(v int32) *QuerySignFlowDetailResponseBodyResultDataFillTasks {
	s.FillOrder = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasks) SetFillTaskId(v string) *QuerySignFlowDetailResponseBodyResultDataFillTasks {
	s.FillTaskId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasks) SetFillerId(v string) *QuerySignFlowDetailResponseBodyResultDataFillTasks {
	s.FillerId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasks) SetFillerInfo(v *QuerySignFlowDetailResponseBodyResultDataFillTasksFillerInfo) *QuerySignFlowDetailResponseBodyResultDataFillTasks {
	s.FillerInfo = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasks) SetFillerName(v string) *QuerySignFlowDetailResponseBodyResultDataFillTasks {
	s.FillerName = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasks) SetFinishTime(v int64) *QuerySignFlowDetailResponseBodyResultDataFillTasks {
	s.FinishTime = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasks) SetPrefilledComponentCount(v int32) *QuerySignFlowDetailResponseBodyResultDataFillTasks {
	s.PrefilledComponentCount = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasks) SetTaskStatus(v string) *QuerySignFlowDetailResponseBodyResultDataFillTasks {
	s.TaskStatus = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasks) SetTotalComponentCount(v int32) *QuerySignFlowDetailResponseBodyResultDataFillTasks {
	s.TotalComponentCount = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataFillTasksFillerInfo struct {
	// 脱敏手机号，可为空。
	PsnMobile *string `json:"psnMobile,omitempty" xml:"psnMobile,omitempty"`
	// 填写人姓名，可为空。
	PsnName *string `json:"psnName,omitempty" xml:"psnName,omitempty"`
	// OA 员工 userId，可为空。
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataFillTasksFillerInfo) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataFillTasksFillerInfo) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasksFillerInfo) SetPsnMobile(v string) *QuerySignFlowDetailResponseBodyResultDataFillTasksFillerInfo {
	s.PsnMobile = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasksFillerInfo) SetPsnName(v string) *QuerySignFlowDetailResponseBodyResultDataFillTasksFillerInfo {
	s.PsnName = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataFillTasksFillerInfo) SetUserId(v string) *QuerySignFlowDetailResponseBodyResultDataFillTasksFillerInfo {
	s.UserId = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignDocs struct {
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId  *int64  `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignDocs) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignDocs) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignDocs) SetFileId(v string) *QuerySignFlowDetailResponseBodyResultDataSignDocs {
	s.FileId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignDocs) SetFileName(v string) *QuerySignFlowDetailResponseBodyResultDataSignDocs {
	s.FileName = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignDocs) SetFileSize(v int64) *QuerySignFlowDetailResponseBodyResultDataSignDocs {
	s.FileSize = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignDocs) SetFileType(v string) *QuerySignFlowDetailResponseBodyResultDataSignDocs {
	s.FileType = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignDocs) SetSpaceId(v int64) *QuerySignFlowDetailResponseBodyResultDataSignDocs {
	s.SpaceId = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignFlowConfig struct {
	AutoStart     *bool   `json:"autoStart,omitempty" xml:"autoStart,omitempty"`
	IsOrderedSign *bool   `json:"isOrderedSign,omitempty" xml:"isOrderedSign,omitempty"`
	SignFlowName  *string `json:"signFlowName,omitempty" xml:"signFlowName,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignFlowConfig) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignFlowConfig) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignFlowConfig) SetAutoStart(v bool) *QuerySignFlowDetailResponseBodyResultDataSignFlowConfig {
	s.AutoStart = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignFlowConfig) SetIsOrderedSign(v bool) *QuerySignFlowDetailResponseBodyResultDataSignFlowConfig {
	s.IsOrderedSign = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignFlowConfig) SetSignFlowName(v string) *QuerySignFlowDetailResponseBodyResultDataSignFlowConfig {
	s.SignFlowName = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignFlowInitiator struct {
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	OrgName   *string `json:"orgName,omitempty" xml:"orgName,omitempty"`
	UserId    *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignFlowInitiator) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignFlowInitiator) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignFlowInitiator) SetCompanyId(v string) *QuerySignFlowDetailResponseBodyResultDataSignFlowInitiator {
	s.CompanyId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignFlowInitiator) SetOrgName(v string) *QuerySignFlowDetailResponseBodyResultDataSignFlowInitiator {
	s.OrgName = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignFlowInitiator) SetUserId(v string) *QuerySignFlowDetailResponseBodyResultDataSignFlowInitiator {
	s.UserId = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignTasks struct {
	ActivateTime      *int64                                                        `json:"activateTime,omitempty" xml:"activateTime,omitempty"`
	ActualOrgSealType *string                                                       `json:"actualOrgSealType,omitempty" xml:"actualOrgSealType,omitempty"`
	ActualPsnSealType *string                                                       `json:"actualPsnSealType,omitempty" xml:"actualPsnSealType,omitempty"`
	BizTaskId         *string                                                       `json:"bizTaskId,omitempty" xml:"bizTaskId,omitempty"`
	CreateTime        *int64                                                        `json:"createTime,omitempty" xml:"createTime,omitempty"`
	FinishTime        *int64                                                        `json:"finishTime,omitempty" xml:"finishTime,omitempty"`
	OrgInfo           *QuerySignFlowDetailResponseBodyResultDataSignTasksOrgInfo    `json:"orgInfo,omitempty" xml:"orgInfo,omitempty" type:"Struct"`
	SignOrder         *int32                                                        `json:"signOrder,omitempty" xml:"signOrder,omitempty"`
	SignTaskId        *string                                                       `json:"signTaskId,omitempty" xml:"signTaskId,omitempty"`
	SignUrl           *string                                                       `json:"signUrl,omitempty" xml:"signUrl,omitempty"`
	SignerInfo        *QuerySignFlowDetailResponseBodyResultDataSignTasksSignerInfo `json:"signerInfo,omitempty" xml:"signerInfo,omitempty" type:"Struct"`
	SignerType        *string                                                       `json:"signerType,omitempty" xml:"signerType,omitempty"`
	TaskStatus        *string                                                       `json:"taskStatus,omitempty" xml:"taskStatus,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignTasks) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignTasks) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetActivateTime(v int64) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.ActivateTime = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetActualOrgSealType(v string) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.ActualOrgSealType = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetActualPsnSealType(v string) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.ActualPsnSealType = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetBizTaskId(v string) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.BizTaskId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetCreateTime(v int64) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.CreateTime = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetFinishTime(v int64) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.FinishTime = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetOrgInfo(v *QuerySignFlowDetailResponseBodyResultDataSignTasksOrgInfo) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.OrgInfo = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetSignOrder(v int32) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.SignOrder = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetSignTaskId(v string) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.SignTaskId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetSignUrl(v string) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.SignUrl = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetSignerInfo(v *QuerySignFlowDetailResponseBodyResultDataSignTasksSignerInfo) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.SignerInfo = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetSignerType(v string) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.SignerType = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasks) SetTaskStatus(v string) *QuerySignFlowDetailResponseBodyResultDataSignTasks {
	s.TaskStatus = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignTasksOrgInfo struct {
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	OrgName   *string `json:"orgName,omitempty" xml:"orgName,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignTasksOrgInfo) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignTasksOrgInfo) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasksOrgInfo) SetCompanyId(v string) *QuerySignFlowDetailResponseBodyResultDataSignTasksOrgInfo {
	s.CompanyId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasksOrgInfo) SetOrgName(v string) *QuerySignFlowDetailResponseBodyResultDataSignTasksOrgInfo {
	s.OrgName = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignTasksSignerInfo struct {
	PsnMobile *string `json:"psnMobile,omitempty" xml:"psnMobile,omitempty"`
	PsnName   *string `json:"psnName,omitempty" xml:"psnName,omitempty"`
	UserId    *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignTasksSignerInfo) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignTasksSignerInfo) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasksSignerInfo) SetPsnMobile(v string) *QuerySignFlowDetailResponseBodyResultDataSignTasksSignerInfo {
	s.PsnMobile = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasksSignerInfo) SetPsnName(v string) *QuerySignFlowDetailResponseBodyResultDataSignTasksSignerInfo {
	s.PsnName = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignTasksSignerInfo) SetUserId(v string) *QuerySignFlowDetailResponseBodyResultDataSignTasksSignerInfo {
	s.UserId = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSigners struct {
	BizTaskId           *string                                                                `json:"bizTaskId,omitempty" xml:"bizTaskId,omitempty"`
	OrgInfo             *QuerySignFlowDetailResponseBodyResultDataSignersOrgInfo               `json:"orgInfo,omitempty" xml:"orgInfo,omitempty" type:"Struct"`
	SignComponentConfig []*QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfig `json:"signComponentConfig,omitempty" xml:"signComponentConfig,omitempty" type:"Repeated"`
	SignConfig          *QuerySignFlowDetailResponseBodyResultDataSignersSignConfig            `json:"signConfig,omitempty" xml:"signConfig,omitempty" type:"Struct"`
	SignerInfo          *QuerySignFlowDetailResponseBodyResultDataSignersSignerInfo            `json:"signerInfo,omitempty" xml:"signerInfo,omitempty" type:"Struct"`
	SignerType          *string                                                                `json:"signerType,omitempty" xml:"signerType,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSigners) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSigners) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSigners) SetBizTaskId(v string) *QuerySignFlowDetailResponseBodyResultDataSigners {
	s.BizTaskId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSigners) SetOrgInfo(v *QuerySignFlowDetailResponseBodyResultDataSignersOrgInfo) *QuerySignFlowDetailResponseBodyResultDataSigners {
	s.OrgInfo = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSigners) SetSignComponentConfig(v []*QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfig) *QuerySignFlowDetailResponseBodyResultDataSigners {
	s.SignComponentConfig = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSigners) SetSignConfig(v *QuerySignFlowDetailResponseBodyResultDataSignersSignConfig) *QuerySignFlowDetailResponseBodyResultDataSigners {
	s.SignConfig = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSigners) SetSignerInfo(v *QuerySignFlowDetailResponseBodyResultDataSignersSignerInfo) *QuerySignFlowDetailResponseBodyResultDataSigners {
	s.SignerInfo = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSigners) SetSignerType(v string) *QuerySignFlowDetailResponseBodyResultDataSigners {
	s.SignerType = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignersOrgInfo struct {
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	OrgName   *string `json:"orgName,omitempty" xml:"orgName,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersOrgInfo) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersOrgInfo) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersOrgInfo) SetCompanyId(v string) *QuerySignFlowDetailResponseBodyResultDataSignersOrgInfo {
	s.CompanyId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersOrgInfo) SetOrgName(v string) *QuerySignFlowDetailResponseBodyResultDataSignersOrgInfo {
	s.OrgName = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfig struct {
	FileId                   *string                                                                                      `json:"fileId,omitempty" xml:"fileId,omitempty"`
	SignFieldComponentConfig *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig `json:"signFieldComponentConfig,omitempty" xml:"signFieldComponentConfig,omitempty" type:"Struct"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfig) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfig) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfig) SetFileId(v string) *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfig {
	s.FileId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfig) SetSignFieldComponentConfig(v *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig) *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfig {
	s.SignFieldComponentConfig = v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig struct {
	AvailableOrgSealTypes []*string                                                                                                      `json:"availableOrgSealTypes,omitempty" xml:"availableOrgSealTypes,omitempty" type:"Repeated"`
	AvailablePsnSealTypes []*string                                                                                                      `json:"availablePsnSealTypes,omitempty" xml:"availablePsnSealTypes,omitempty" type:"Repeated"`
	CrossPageType         *string                                                                                                        `json:"crossPageType,omitempty" xml:"crossPageType,omitempty"`
	SignDateConfig        *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignDateConfig     `json:"signDateConfig,omitempty" xml:"signDateConfig,omitempty" type:"Struct"`
	SignPositionConfig    *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig `json:"signPositionConfig,omitempty" xml:"signPositionConfig,omitempty" type:"Struct"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig) SetAvailableOrgSealTypes(v []*string) *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig {
	s.AvailableOrgSealTypes = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig) SetAvailablePsnSealTypes(v []*string) *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig {
	s.AvailablePsnSealTypes = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig) SetCrossPageType(v string) *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig {
	s.CrossPageType = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig) SetSignDateConfig(v *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignDateConfig) *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig {
	s.SignDateConfig = v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig) SetSignPositionConfig(v *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig) *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfig {
	s.SignPositionConfig = v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignDateConfig struct {
	DateFormat   *string `json:"dateFormat,omitempty" xml:"dateFormat,omitempty"`
	ShowSignDate *bool   `json:"showSignDate,omitempty" xml:"showSignDate,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignDateConfig) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignDateConfig) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignDateConfig) SetDateFormat(v string) *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignDateConfig {
	s.DateFormat = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignDateConfig) SetShowSignDate(v bool) *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignDateConfig {
	s.ShowSignDate = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig struct {
	PositionPage *int64   `json:"positionPage,omitempty" xml:"positionPage,omitempty"`
	PositionX    *float64 `json:"positionX,omitempty" xml:"positionX,omitempty"`
	PositionY    *float64 `json:"positionY,omitempty" xml:"positionY,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig) SetPositionPage(v int64) *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig {
	s.PositionPage = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig) SetPositionX(v float64) *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig {
	s.PositionX = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig) SetPositionY(v float64) *QuerySignFlowDetailResponseBodyResultDataSignersSignComponentConfigSignFieldComponentConfigSignPositionConfig {
	s.PositionY = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignersSignConfig struct {
	SignOrder *int64 `json:"signOrder,omitempty" xml:"signOrder,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersSignConfig) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersSignConfig) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignConfig) SetSignOrder(v int64) *QuerySignFlowDetailResponseBodyResultDataSignersSignConfig {
	s.SignOrder = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataSignersSignerInfo struct {
	PsnMobile *string `json:"psnMobile,omitempty" xml:"psnMobile,omitempty"`
	PsnName   *string `json:"psnName,omitempty" xml:"psnName,omitempty"`
	UserId    *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersSignerInfo) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataSignersSignerInfo) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignerInfo) SetPsnMobile(v string) *QuerySignFlowDetailResponseBodyResultDataSignersSignerInfo {
	s.PsnMobile = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignerInfo) SetPsnName(v string) *QuerySignFlowDetailResponseBodyResultDataSignersSignerInfo {
	s.PsnName = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataSignersSignerInfo) SetUserId(v string) *QuerySignFlowDetailResponseBodyResultDataSignersSignerInfo {
	s.UserId = &v
	return s
}

type QuerySignFlowDetailResponseBodyResultDataTemplateInfo struct {
	// 模板所属主体 ID。
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	// 发起时主体名称快照。
	CompanyName *string `json:"companyName,omitempty" xml:"companyName,omitempty"`
	// 模板 ID。
	TemplateId *string `json:"templateId,omitempty" xml:"templateId,omitempty"`
	// 发起时模板名称快照。
	TemplateName *string `json:"templateName,omitempty" xml:"templateName,omitempty"`
	// 本次锁定版本 ID。
	VersionId *string `json:"versionId,omitempty" xml:"versionId,omitempty"`
}

func (s QuerySignFlowDetailResponseBodyResultDataTemplateInfo) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponseBodyResultDataTemplateInfo) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponseBodyResultDataTemplateInfo) SetCompanyId(v string) *QuerySignFlowDetailResponseBodyResultDataTemplateInfo {
	s.CompanyId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataTemplateInfo) SetCompanyName(v string) *QuerySignFlowDetailResponseBodyResultDataTemplateInfo {
	s.CompanyName = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataTemplateInfo) SetTemplateId(v string) *QuerySignFlowDetailResponseBodyResultDataTemplateInfo {
	s.TemplateId = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataTemplateInfo) SetTemplateName(v string) *QuerySignFlowDetailResponseBodyResultDataTemplateInfo {
	s.TemplateName = &v
	return s
}

func (s *QuerySignFlowDetailResponseBodyResultDataTemplateInfo) SetVersionId(v string) *QuerySignFlowDetailResponseBodyResultDataTemplateInfo {
	s.VersionId = &v
	return s
}

type QuerySignFlowDetailResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QuerySignFlowDetailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QuerySignFlowDetailResponse) String() string {
	return tea.Prettify(s)
}

func (s QuerySignFlowDetailResponse) GoString() string {
	return s.String()
}

func (s *QuerySignFlowDetailResponse) SetHeaders(v map[string]*string) *QuerySignFlowDetailResponse {
	s.Headers = v
	return s
}

func (s *QuerySignFlowDetailResponse) SetStatusCode(v int32) *QuerySignFlowDetailResponse {
	s.StatusCode = &v
	return s
}

func (s *QuerySignFlowDetailResponse) SetBody(v *QuerySignFlowDetailResponseBody) *QuerySignFlowDetailResponse {
	s.Body = v
	return s
}

type QuerySignTaskHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QuerySignTaskHeaders) String() string {
	return tea.Prettify(s)
}

func (s QuerySignTaskHeaders) GoString() string {
	return s.String()
}

func (s *QuerySignTaskHeaders) SetCommonHeaders(v map[string]*string) *QuerySignTaskHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QuerySignTaskHeaders) SetXAcsDingtalkAccessToken(v string) *QuerySignTaskHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QuerySignTaskRequest struct {
	BizFlowId  *string `json:"bizFlowId,omitempty" xml:"bizFlowId,omitempty"`
	RequestId  *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	SignFlowId *string `json:"signFlowId,omitempty" xml:"signFlowId,omitempty"`
}

func (s QuerySignTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s QuerySignTaskRequest) GoString() string {
	return s.String()
}

func (s *QuerySignTaskRequest) SetBizFlowId(v string) *QuerySignTaskRequest {
	s.BizFlowId = &v
	return s
}

func (s *QuerySignTaskRequest) SetRequestId(v string) *QuerySignTaskRequest {
	s.RequestId = &v
	return s
}

func (s *QuerySignTaskRequest) SetSignFlowId(v string) *QuerySignTaskRequest {
	s.SignFlowId = &v
	return s
}

type QuerySignTaskResponseBody struct {
	Result  *QuerySignTaskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                            `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QuerySignTaskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QuerySignTaskResponseBody) GoString() string {
	return s.String()
}

func (s *QuerySignTaskResponseBody) SetResult(v *QuerySignTaskResponseBodyResult) *QuerySignTaskResponseBody {
	s.Result = v
	return s
}

func (s *QuerySignTaskResponseBody) SetSuccess(v bool) *QuerySignTaskResponseBody {
	s.Success = &v
	return s
}

type QuerySignTaskResponseBodyResult struct {
	Data      *QuerySignTaskResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                              `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QuerySignTaskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QuerySignTaskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QuerySignTaskResponseBodyResult) SetData(v *QuerySignTaskResponseBodyResultData) *QuerySignTaskResponseBodyResult {
	s.Data = v
	return s
}

func (s *QuerySignTaskResponseBodyResult) SetRequestId(v string) *QuerySignTaskResponseBodyResult {
	s.RequestId = &v
	return s
}

type QuerySignTaskResponseBodyResultData struct {
	BizFlowId      *string                                         `json:"bizFlowId,omitempty" xml:"bizFlowId,omitempty"`
	SignFlowId     *string                                         `json:"signFlowId,omitempty" xml:"signFlowId,omitempty"`
	SignFlowStatus *string                                         `json:"signFlowStatus,omitempty" xml:"signFlowStatus,omitempty"`
	SignTasks      []*QuerySignTaskResponseBodyResultDataSignTasks `json:"signTasks,omitempty" xml:"signTasks,omitempty" type:"Repeated"`
}

func (s QuerySignTaskResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s QuerySignTaskResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *QuerySignTaskResponseBodyResultData) SetBizFlowId(v string) *QuerySignTaskResponseBodyResultData {
	s.BizFlowId = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultData) SetSignFlowId(v string) *QuerySignTaskResponseBodyResultData {
	s.SignFlowId = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultData) SetSignFlowStatus(v string) *QuerySignTaskResponseBodyResultData {
	s.SignFlowStatus = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultData) SetSignTasks(v []*QuerySignTaskResponseBodyResultDataSignTasks) *QuerySignTaskResponseBodyResultData {
	s.SignTasks = v
	return s
}

type QuerySignTaskResponseBodyResultDataSignTasks struct {
	ActivateTime      *int64                                                  `json:"activateTime,omitempty" xml:"activateTime,omitempty"`
	ActualOrgSealType *string                                                 `json:"actualOrgSealType,omitempty" xml:"actualOrgSealType,omitempty"`
	ActualPsnSealType *string                                                 `json:"actualPsnSealType,omitempty" xml:"actualPsnSealType,omitempty"`
	BizTaskId         *string                                                 `json:"bizTaskId,omitempty" xml:"bizTaskId,omitempty"`
	CreateTime        *int64                                                  `json:"createTime,omitempty" xml:"createTime,omitempty"`
	FinishTime        *int64                                                  `json:"finishTime,omitempty" xml:"finishTime,omitempty"`
	OrgInfo           *QuerySignTaskResponseBodyResultDataSignTasksOrgInfo    `json:"orgInfo,omitempty" xml:"orgInfo,omitempty" type:"Struct"`
	SignOrder         *int32                                                  `json:"signOrder,omitempty" xml:"signOrder,omitempty"`
	SignTaskId        *string                                                 `json:"signTaskId,omitempty" xml:"signTaskId,omitempty"`
	SignUrl           *string                                                 `json:"signUrl,omitempty" xml:"signUrl,omitempty"`
	SignerInfo        *QuerySignTaskResponseBodyResultDataSignTasksSignerInfo `json:"signerInfo,omitempty" xml:"signerInfo,omitempty" type:"Struct"`
	SignerType        *string                                                 `json:"signerType,omitempty" xml:"signerType,omitempty"`
	TaskStatus        *string                                                 `json:"taskStatus,omitempty" xml:"taskStatus,omitempty"`
}

func (s QuerySignTaskResponseBodyResultDataSignTasks) String() string {
	return tea.Prettify(s)
}

func (s QuerySignTaskResponseBodyResultDataSignTasks) GoString() string {
	return s.String()
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetActivateTime(v int64) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.ActivateTime = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetActualOrgSealType(v string) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.ActualOrgSealType = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetActualPsnSealType(v string) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.ActualPsnSealType = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetBizTaskId(v string) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.BizTaskId = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetCreateTime(v int64) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.CreateTime = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetFinishTime(v int64) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.FinishTime = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetOrgInfo(v *QuerySignTaskResponseBodyResultDataSignTasksOrgInfo) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.OrgInfo = v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetSignOrder(v int32) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.SignOrder = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetSignTaskId(v string) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.SignTaskId = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetSignUrl(v string) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.SignUrl = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetSignerInfo(v *QuerySignTaskResponseBodyResultDataSignTasksSignerInfo) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.SignerInfo = v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetSignerType(v string) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.SignerType = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasks) SetTaskStatus(v string) *QuerySignTaskResponseBodyResultDataSignTasks {
	s.TaskStatus = &v
	return s
}

type QuerySignTaskResponseBodyResultDataSignTasksOrgInfo struct {
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	OrgName   *string `json:"orgName,omitempty" xml:"orgName,omitempty"`
}

func (s QuerySignTaskResponseBodyResultDataSignTasksOrgInfo) String() string {
	return tea.Prettify(s)
}

func (s QuerySignTaskResponseBodyResultDataSignTasksOrgInfo) GoString() string {
	return s.String()
}

func (s *QuerySignTaskResponseBodyResultDataSignTasksOrgInfo) SetCompanyId(v string) *QuerySignTaskResponseBodyResultDataSignTasksOrgInfo {
	s.CompanyId = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasksOrgInfo) SetOrgName(v string) *QuerySignTaskResponseBodyResultDataSignTasksOrgInfo {
	s.OrgName = &v
	return s
}

type QuerySignTaskResponseBodyResultDataSignTasksSignerInfo struct {
	PsnMobile *string `json:"psnMobile,omitempty" xml:"psnMobile,omitempty"`
	PsnName   *string `json:"psnName,omitempty" xml:"psnName,omitempty"`
	UserId    *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QuerySignTaskResponseBodyResultDataSignTasksSignerInfo) String() string {
	return tea.Prettify(s)
}

func (s QuerySignTaskResponseBodyResultDataSignTasksSignerInfo) GoString() string {
	return s.String()
}

func (s *QuerySignTaskResponseBodyResultDataSignTasksSignerInfo) SetPsnMobile(v string) *QuerySignTaskResponseBodyResultDataSignTasksSignerInfo {
	s.PsnMobile = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasksSignerInfo) SetPsnName(v string) *QuerySignTaskResponseBodyResultDataSignTasksSignerInfo {
	s.PsnName = &v
	return s
}

func (s *QuerySignTaskResponseBodyResultDataSignTasksSignerInfo) SetUserId(v string) *QuerySignTaskResponseBodyResultDataSignTasksSignerInfo {
	s.UserId = &v
	return s
}

type QuerySignTaskResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QuerySignTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QuerySignTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s QuerySignTaskResponse) GoString() string {
	return s.String()
}

func (s *QuerySignTaskResponse) SetHeaders(v map[string]*string) *QuerySignTaskResponse {
	s.Headers = v
	return s
}

func (s *QuerySignTaskResponse) SetStatusCode(v int32) *QuerySignTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *QuerySignTaskResponse) SetBody(v *QuerySignTaskResponseBody) *QuerySignTaskResponse {
	s.Body = v
	return s
}

type QuerySubjectPublicRiskRequest struct {
	BizId          *string `json:"bizId,omitempty" xml:"bizId,omitempty"`
	CompanyId      *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	ContractAmount *int64  `json:"contractAmount,omitempty" xml:"contractAmount,omitempty"`
	ContractType   *string `json:"contractType,omitempty" xml:"contractType,omitempty"`
	// This parameter is required.
	CorpId             *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	CreditCode         *string `json:"creditCode,omitempty" xml:"creditCode,omitempty"`
	From               *string `json:"from,omitempty" xml:"from,omitempty"`
	RegistrationNumber *string `json:"registrationNumber,omitempty" xml:"registrationNumber,omitempty"`
	// This parameter is required.
	StaffId     *string `json:"staffId,omitempty" xml:"staffId,omitempty"`
	SubjectName *string `json:"subjectName,omitempty" xml:"subjectName,omitempty"`
}

func (s QuerySubjectPublicRiskRequest) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskRequest) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskRequest) SetBizId(v string) *QuerySubjectPublicRiskRequest {
	s.BizId = &v
	return s
}

func (s *QuerySubjectPublicRiskRequest) SetCompanyId(v string) *QuerySubjectPublicRiskRequest {
	s.CompanyId = &v
	return s
}

func (s *QuerySubjectPublicRiskRequest) SetContractAmount(v int64) *QuerySubjectPublicRiskRequest {
	s.ContractAmount = &v
	return s
}

func (s *QuerySubjectPublicRiskRequest) SetContractType(v string) *QuerySubjectPublicRiskRequest {
	s.ContractType = &v
	return s
}

func (s *QuerySubjectPublicRiskRequest) SetCorpId(v string) *QuerySubjectPublicRiskRequest {
	s.CorpId = &v
	return s
}

func (s *QuerySubjectPublicRiskRequest) SetCreditCode(v string) *QuerySubjectPublicRiskRequest {
	s.CreditCode = &v
	return s
}

func (s *QuerySubjectPublicRiskRequest) SetFrom(v string) *QuerySubjectPublicRiskRequest {
	s.From = &v
	return s
}

func (s *QuerySubjectPublicRiskRequest) SetRegistrationNumber(v string) *QuerySubjectPublicRiskRequest {
	s.RegistrationNumber = &v
	return s
}

func (s *QuerySubjectPublicRiskRequest) SetStaffId(v string) *QuerySubjectPublicRiskRequest {
	s.StaffId = &v
	return s
}

func (s *QuerySubjectPublicRiskRequest) SetSubjectName(v string) *QuerySubjectPublicRiskRequest {
	s.SubjectName = &v
	return s
}

type QuerySubjectPublicRiskResponseBody struct {
	Result  *QuerySubjectPublicRiskResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                     `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QuerySubjectPublicRiskResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBody) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBody) SetResult(v *QuerySubjectPublicRiskResponseBodyResult) *QuerySubjectPublicRiskResponseBody {
	s.Result = v
	return s
}

func (s *QuerySubjectPublicRiskResponseBody) SetSuccess(v bool) *QuerySubjectPublicRiskResponseBody {
	s.Success = &v
	return s
}

type QuerySubjectPublicRiskResponseBodyResult struct {
	AiRiskSummary         *string                                              `json:"aiRiskSummary,omitempty" xml:"aiRiskSummary,omitempty"`
	AiSampleRiskCount     *int64                                               `json:"aiSampleRiskCount,omitempty" xml:"aiSampleRiskCount,omitempty"`
	AiSummaryStatus       *string                                              `json:"aiSummaryStatus,omitempty" xml:"aiSummaryStatus,omitempty"`
	BizId                 *string                                              `json:"bizId,omitempty" xml:"bizId,omitempty"`
	CompanyInfo           *QuerySubjectPublicRiskResponseBodyResultCompanyInfo `json:"companyInfo,omitempty" xml:"companyInfo,omitempty" type:"Struct"`
	DataStatus            *string                                              `json:"dataStatus,omitempty" xml:"dataStatus,omitempty"`
	DataUpdatedAt         *int64                                               `json:"dataUpdatedAt,omitempty" xml:"dataUpdatedAt,omitempty"`
	FreeBenefitRestEnough *bool                                                `json:"freeBenefitRestEnough,omitempty" xml:"freeBenefitRestEnough,omitempty"`
	RiskTypes             []*string                                            `json:"riskTypes,omitempty" xml:"riskTypes,omitempty" type:"Repeated"`
	Risks                 *QuerySubjectPublicRiskResponseBodyResultRisks       `json:"risks,omitempty" xml:"risks,omitempty" type:"Struct"`
	SubjectExist          *bool                                                `json:"subjectExist,omitempty" xml:"subjectExist,omitempty"`
	TotalRiskNumber       *int64                                               `json:"totalRiskNumber,omitempty" xml:"totalRiskNumber,omitempty"`
}

func (s QuerySubjectPublicRiskResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResult) SetAiRiskSummary(v string) *QuerySubjectPublicRiskResponseBodyResult {
	s.AiRiskSummary = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResult) SetAiSampleRiskCount(v int64) *QuerySubjectPublicRiskResponseBodyResult {
	s.AiSampleRiskCount = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResult) SetAiSummaryStatus(v string) *QuerySubjectPublicRiskResponseBodyResult {
	s.AiSummaryStatus = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResult) SetBizId(v string) *QuerySubjectPublicRiskResponseBodyResult {
	s.BizId = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResult) SetCompanyInfo(v *QuerySubjectPublicRiskResponseBodyResultCompanyInfo) *QuerySubjectPublicRiskResponseBodyResult {
	s.CompanyInfo = v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResult) SetDataStatus(v string) *QuerySubjectPublicRiskResponseBodyResult {
	s.DataStatus = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResult) SetDataUpdatedAt(v int64) *QuerySubjectPublicRiskResponseBodyResult {
	s.DataUpdatedAt = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResult) SetFreeBenefitRestEnough(v bool) *QuerySubjectPublicRiskResponseBodyResult {
	s.FreeBenefitRestEnough = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResult) SetRiskTypes(v []*string) *QuerySubjectPublicRiskResponseBodyResult {
	s.RiskTypes = v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResult) SetRisks(v *QuerySubjectPublicRiskResponseBodyResultRisks) *QuerySubjectPublicRiskResponseBodyResult {
	s.Risks = v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResult) SetSubjectExist(v bool) *QuerySubjectPublicRiskResponseBodyResult {
	s.SubjectExist = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResult) SetTotalRiskNumber(v int64) *QuerySubjectPublicRiskResponseBodyResult {
	s.TotalRiskNumber = &v
	return s
}

type QuerySubjectPublicRiskResponseBodyResultCompanyInfo struct {
	BankAccountName   *string `json:"bankAccountName,omitempty" xml:"bankAccountName,omitempty"`
	BankAccountNumber *string `json:"bankAccountNumber,omitempty" xml:"bankAccountNumber,omitempty"`
	BankName          *string `json:"bankName,omitempty" xml:"bankName,omitempty"`
	CompanyName       *string `json:"companyName,omitempty" xml:"companyName,omitempty"`
	CreditCode        *string `json:"creditCode,omitempty" xml:"creditCode,omitempty"`
	LegalPersonName   *string `json:"legalPersonName,omitempty" xml:"legalPersonName,omitempty"`
	PhoneNumber       *string `json:"phoneNumber,omitempty" xml:"phoneNumber,omitempty"`
	RegLocation       *string `json:"regLocation,omitempty" xml:"regLocation,omitempty"`
	Remark            *string `json:"remark,omitempty" xml:"remark,omitempty"`
	TaxNumber         *string `json:"taxNumber,omitempty" xml:"taxNumber,omitempty"`
}

func (s QuerySubjectPublicRiskResponseBodyResultCompanyInfo) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResultCompanyInfo) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResultCompanyInfo) SetBankAccountName(v string) *QuerySubjectPublicRiskResponseBodyResultCompanyInfo {
	s.BankAccountName = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultCompanyInfo) SetBankAccountNumber(v string) *QuerySubjectPublicRiskResponseBodyResultCompanyInfo {
	s.BankAccountNumber = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultCompanyInfo) SetBankName(v string) *QuerySubjectPublicRiskResponseBodyResultCompanyInfo {
	s.BankName = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultCompanyInfo) SetCompanyName(v string) *QuerySubjectPublicRiskResponseBodyResultCompanyInfo {
	s.CompanyName = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultCompanyInfo) SetCreditCode(v string) *QuerySubjectPublicRiskResponseBodyResultCompanyInfo {
	s.CreditCode = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultCompanyInfo) SetLegalPersonName(v string) *QuerySubjectPublicRiskResponseBodyResultCompanyInfo {
	s.LegalPersonName = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultCompanyInfo) SetPhoneNumber(v string) *QuerySubjectPublicRiskResponseBodyResultCompanyInfo {
	s.PhoneNumber = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultCompanyInfo) SetRegLocation(v string) *QuerySubjectPublicRiskResponseBodyResultCompanyInfo {
	s.RegLocation = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultCompanyInfo) SetRemark(v string) *QuerySubjectPublicRiskResponseBodyResultCompanyInfo {
	s.Remark = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultCompanyInfo) SetTaxNumber(v string) *QuerySubjectPublicRiskResponseBodyResultCompanyInfo {
	s.TaxNumber = &v
	return s
}

type QuerySubjectPublicRiskResponseBodyResultRisks struct {
	BusinessRisk *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk `json:"business_risk,omitempty" xml:"business_risk,omitempty" type:"Struct"`
	JusticeRisk  *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk  `json:"justice_risk,omitempty" xml:"justice_risk,omitempty" type:"Struct"`
}

func (s QuerySubjectPublicRiskResponseBodyResultRisks) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResultRisks) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisks) SetBusinessRisk(v *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk) *QuerySubjectPublicRiskResponseBodyResultRisks {
	s.BusinessRisk = v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisks) SetJusticeRisk(v *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk) *QuerySubjectPublicRiskResponseBodyResultRisks {
	s.JusticeRisk = v
	return s
}

type QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk struct {
	RiskName     *string                                                            `json:"riskName,omitempty" xml:"riskName,omitempty"`
	RiskNumber   *int64                                                             `json:"riskNumber,omitempty" xml:"riskNumber,omitempty"`
	RiskType     *string                                                            `json:"riskType,omitempty" xml:"riskType,omitempty"`
	SubRiskTypes []*string                                                          `json:"subRiskTypes,omitempty" xml:"subRiskTypes,omitempty" type:"Repeated"`
	SubRisks     *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisks `json:"subRisks,omitempty" xml:"subRisks,omitempty" type:"Struct"`
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk) SetRiskName(v string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk {
	s.RiskName = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk) SetRiskNumber(v int64) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk {
	s.RiskNumber = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk) SetRiskType(v string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk {
	s.RiskType = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk) SetSubRiskTypes(v []*string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk {
	s.SubRiskTypes = v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk) SetSubRisks(v *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisks) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRisk {
	s.SubRisks = v
	return s
}

type QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisks struct {
	AdministrativePunishment *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment `json:"administrative_punishment,omitempty" xml:"administrative_punishment,omitempty" type:"Struct"`
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisks) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisks) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisks) SetAdministrativePunishment(v *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisks {
	s.AdministrativePunishment = v
	return s
}

type QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment struct {
	Columns       []*QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentColumns `json:"columns,omitempty" xml:"columns,omitempty" type:"Repeated"`
	Items         []*QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems   `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	NoticeText    *string                                                                                             `json:"noticeText,omitempty" xml:"noticeText,omitempty"`
	SubRiskName   *string                                                                                             `json:"subRiskName,omitempty" xml:"subRiskName,omitempty"`
	SubRiskNumber *int64                                                                                              `json:"subRiskNumber,omitempty" xml:"subRiskNumber,omitempty"`
	SubRiskType   *string                                                                                             `json:"subRiskType,omitempty" xml:"subRiskType,omitempty"`
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment) SetColumns(v []*QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentColumns) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment {
	s.Columns = v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment) SetItems(v []*QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment {
	s.Items = v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment) SetNoticeText(v string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment {
	s.NoticeText = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment) SetSubRiskName(v string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment {
	s.SubRiskName = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment) SetSubRiskNumber(v int64) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment {
	s.SubRiskNumber = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment) SetSubRiskType(v string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishment {
	s.SubRiskType = &v
	return s
}

type QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentColumns struct {
	ColumnName *string `json:"columnName,omitempty" xml:"columnName,omitempty"`
	ColumnType *string `json:"columnType,omitempty" xml:"columnType,omitempty"`
	IsDate     *bool   `json:"isDate,omitempty" xml:"isDate,omitempty"`
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentColumns) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentColumns) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentColumns) SetColumnName(v string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentColumns {
	s.ColumnName = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentColumns) SetColumnType(v string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentColumns {
	s.ColumnType = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentColumns) SetIsDate(v bool) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentColumns {
	s.IsDate = &v
	return s
}

type QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems struct {
	Content        *string `json:"content,omitempty" xml:"content,omitempty"`
	DecisionDate   *string `json:"decisionDate,omitempty" xml:"decisionDate,omitempty"`
	DepartmentName *string `json:"departmentName,omitempty" xml:"departmentName,omitempty"`
	PunishNumber   *string `json:"punishNumber,omitempty" xml:"punishNumber,omitempty"`
	Reason         *string `json:"reason,omitempty" xml:"reason,omitempty"`
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems) SetContent(v string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems {
	s.Content = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems) SetDecisionDate(v string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems {
	s.DecisionDate = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems) SetDepartmentName(v string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems {
	s.DepartmentName = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems) SetPunishNumber(v string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems {
	s.PunishNumber = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems) SetReason(v string) *QuerySubjectPublicRiskResponseBodyResultRisksBusinessRiskSubRisksAdministrativePunishmentItems {
	s.Reason = &v
	return s
}

type QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk struct {
	RiskName     *string                                                           `json:"riskName,omitempty" xml:"riskName,omitempty"`
	RiskNumber   *int64                                                            `json:"riskNumber,omitempty" xml:"riskNumber,omitempty"`
	RiskType     *string                                                           `json:"riskType,omitempty" xml:"riskType,omitempty"`
	SubRiskTypes []*string                                                         `json:"subRiskTypes,omitempty" xml:"subRiskTypes,omitempty" type:"Repeated"`
	SubRisks     *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisks `json:"subRisks,omitempty" xml:"subRisks,omitempty" type:"Struct"`
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk) SetRiskName(v string) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk {
	s.RiskName = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk) SetRiskNumber(v int64) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk {
	s.RiskNumber = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk) SetRiskType(v string) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk {
	s.RiskType = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk) SetSubRiskTypes(v []*string) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk {
	s.SubRiskTypes = v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk) SetSubRisks(v *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisks) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRisk {
	s.SubRisks = v
	return s
}

type QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisks struct {
	CourtOpeningAnnouncement *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement `json:"court_opening_announcement,omitempty" xml:"court_opening_announcement,omitempty" type:"Struct"`
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisks) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisks) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisks) SetCourtOpeningAnnouncement(v *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisks {
	s.CourtOpeningAnnouncement = v
	return s
}

type QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement struct {
	Columns       []*QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementColumns `json:"columns,omitempty" xml:"columns,omitempty" type:"Repeated"`
	Items         []*QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems   `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	NoticeText    *string                                                                                            `json:"noticeText,omitempty" xml:"noticeText,omitempty"`
	SubRiskName   *string                                                                                            `json:"subRiskName,omitempty" xml:"subRiskName,omitempty"`
	SubRiskNumber *int64                                                                                             `json:"subRiskNumber,omitempty" xml:"subRiskNumber,omitempty"`
	SubRiskType   *string                                                                                            `json:"subRiskType,omitempty" xml:"subRiskType,omitempty"`
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement) SetColumns(v []*QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementColumns) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement {
	s.Columns = v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement) SetItems(v []*QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement {
	s.Items = v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement) SetNoticeText(v string) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement {
	s.NoticeText = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement) SetSubRiskName(v string) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement {
	s.SubRiskName = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement) SetSubRiskNumber(v int64) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement {
	s.SubRiskNumber = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement) SetSubRiskType(v string) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncement {
	s.SubRiskType = &v
	return s
}

type QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementColumns struct {
	ColumnName *string `json:"columnName,omitempty" xml:"columnName,omitempty"`
	ColumnType *string `json:"columnType,omitempty" xml:"columnType,omitempty"`
	IsDate     *bool   `json:"isDate,omitempty" xml:"isDate,omitempty"`
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementColumns) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementColumns) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementColumns) SetColumnName(v string) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementColumns {
	s.ColumnName = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementColumns) SetColumnType(v string) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementColumns {
	s.ColumnType = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementColumns) SetIsDate(v bool) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementColumns {
	s.IsDate = &v
	return s
}

type QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems struct {
	CaseNo     *string `json:"caseNo,omitempty" xml:"caseNo,omitempty"`
	CaseReason *string `json:"caseReason,omitempty" xml:"caseReason,omitempty"`
	Court      *string `json:"court,omitempty" xml:"court,omitempty"`
	StartDate  *string `json:"startDate,omitempty" xml:"startDate,omitempty"`
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems) SetCaseNo(v string) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems {
	s.CaseNo = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems) SetCaseReason(v string) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems {
	s.CaseReason = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems) SetCourt(v string) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems {
	s.Court = &v
	return s
}

func (s *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems) SetStartDate(v string) *QuerySubjectPublicRiskResponseBodyResultRisksJusticeRiskSubRisksCourtOpeningAnnouncementItems {
	s.StartDate = &v
	return s
}

type QuerySubjectPublicRiskResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QuerySubjectPublicRiskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QuerySubjectPublicRiskResponse) String() string {
	return tea.Prettify(s)
}

func (s QuerySubjectPublicRiskResponse) GoString() string {
	return s.String()
}

func (s *QuerySubjectPublicRiskResponse) SetHeaders(v map[string]*string) *QuerySubjectPublicRiskResponse {
	s.Headers = v
	return s
}

func (s *QuerySubjectPublicRiskResponse) SetStatusCode(v int32) *QuerySubjectPublicRiskResponse {
	s.StatusCode = &v
	return s
}

func (s *QuerySubjectPublicRiskResponse) SetBody(v *QuerySubjectPublicRiskResponseBody) *QuerySubjectPublicRiskResponse {
	s.Body = v
	return s
}

type QueryTemplateDetailHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryTemplateDetailHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailHeaders) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailHeaders) SetCommonHeaders(v map[string]*string) *QueryTemplateDetailHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryTemplateDetailHeaders) SetXAcsDingtalkAccessToken(v string) *QueryTemplateDetailHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryTemplateDetailRequest struct {
	// 企业ID（非必填，未传时从系统参数 orgId 转换获取）
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// 请求ID（非必填，用于链路追踪。未传时由服务端自动生成）
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 模板 ID。
	//
	// This parameter is required.
	TemplateId *string `json:"templateId,omitempty" xml:"templateId,omitempty"`
	// 操作人userId（非必填，用于日志追踪）
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QueryTemplateDetailRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailRequest) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailRequest) SetCorpId(v string) *QueryTemplateDetailRequest {
	s.CorpId = &v
	return s
}

func (s *QueryTemplateDetailRequest) SetRequestId(v string) *QueryTemplateDetailRequest {
	s.RequestId = &v
	return s
}

func (s *QueryTemplateDetailRequest) SetTemplateId(v string) *QueryTemplateDetailRequest {
	s.TemplateId = &v
	return s
}

func (s *QueryTemplateDetailRequest) SetUserId(v string) *QueryTemplateDetailRequest {
	s.UserId = &v
	return s
}

type QueryTemplateDetailResponseBody struct {
	Result  *QueryTemplateDetailResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                  `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryTemplateDetailResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailResponseBody) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailResponseBody) SetResult(v *QueryTemplateDetailResponseBodyResult) *QueryTemplateDetailResponseBody {
	s.Result = v
	return s
}

func (s *QueryTemplateDetailResponseBody) SetSuccess(v bool) *QueryTemplateDetailResponseBody {
	s.Success = &v
	return s
}

type QueryTemplateDetailResponseBodyResult struct {
	Data      *QueryTemplateDetailResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                    `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryTemplateDetailResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailResponseBodyResult) SetData(v *QueryTemplateDetailResponseBodyResultData) *QueryTemplateDetailResponseBodyResult {
	s.Data = v
	return s
}

func (s *QueryTemplateDetailResponseBodyResult) SetRequestId(v string) *QueryTemplateDetailResponseBodyResult {
	s.RequestId = &v
	return s
}

type QueryTemplateDetailResponseBodyResultData struct {
	// 模板所属主体 ID。
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	// 模板所属主体名称。
	CompanyName *string `json:"companyName,omitempty" xml:"companyName,omitempty"`
	// 合同名称规则。
	ContractNameRule *QueryTemplateDetailResponseBodyResultDataContractNameRule `json:"contractNameRule,omitempty" xml:"contractNameRule,omitempty" type:"Struct"`
	// 专属外部数据源类型，无时为空。
	ExternalDataSourceType *string `json:"externalDataSourceType,omitempty" xml:"externalDataSourceType,omitempty"`
	// 实际文件来源类型。
	FileSourceType *string `json:"fileSourceType,omitempty" xml:"fileSourceType,omitempty"`
	// 文件和普通控件。
	Files []*QueryTemplateDetailResponseBodyResultDataFiles `json:"files,omitempty" xml:"files,omitempty" type:"Repeated"`
	// 填写方定义。
	Fillers []*QueryTemplateDetailResponseBodyResultDataFillers `json:"fillers,omitempty" xml:"fillers,omitempty" type:"Repeated"`
	// 当前发布版本发布时间，毫秒。
	PublishedTime *int64 `json:"publishedTime,omitempty" xml:"publishedTime,omitempty"`
	// 签署方定义。
	Signers []*QueryTemplateDetailResponseBodyResultDataSigners `json:"signers,omitempty" xml:"signers,omitempty" type:"Repeated"`
	// 模板 ID。
	TemplateId *string `json:"templateId,omitempty" xml:"templateId,omitempty"`
	// 模板名称。
	TemplateName *string `json:"templateName,omitempty" xml:"templateName,omitempty"`
	// 模板实际状态。
	TemplateStatus *string `json:"templateStatus,omitempty" xml:"templateStatus,omitempty"`
	// 当前发布版本 ID，无发布版本时为空。
	VersionId *string `json:"versionId,omitempty" xml:"versionId,omitempty"`
}

func (s QueryTemplateDetailResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailResponseBodyResultData) SetCompanyId(v string) *QueryTemplateDetailResponseBodyResultData {
	s.CompanyId = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultData) SetCompanyName(v string) *QueryTemplateDetailResponseBodyResultData {
	s.CompanyName = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultData) SetContractNameRule(v *QueryTemplateDetailResponseBodyResultDataContractNameRule) *QueryTemplateDetailResponseBodyResultData {
	s.ContractNameRule = v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultData) SetExternalDataSourceType(v string) *QueryTemplateDetailResponseBodyResultData {
	s.ExternalDataSourceType = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultData) SetFileSourceType(v string) *QueryTemplateDetailResponseBodyResultData {
	s.FileSourceType = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultData) SetFiles(v []*QueryTemplateDetailResponseBodyResultDataFiles) *QueryTemplateDetailResponseBodyResultData {
	s.Files = v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultData) SetFillers(v []*QueryTemplateDetailResponseBodyResultDataFillers) *QueryTemplateDetailResponseBodyResultData {
	s.Fillers = v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultData) SetPublishedTime(v int64) *QueryTemplateDetailResponseBodyResultData {
	s.PublishedTime = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultData) SetSigners(v []*QueryTemplateDetailResponseBodyResultDataSigners) *QueryTemplateDetailResponseBodyResultData {
	s.Signers = v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultData) SetTemplateId(v string) *QueryTemplateDetailResponseBodyResultData {
	s.TemplateId = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultData) SetTemplateName(v string) *QueryTemplateDetailResponseBodyResultData {
	s.TemplateName = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultData) SetTemplateStatus(v string) *QueryTemplateDetailResponseBodyResultData {
	s.TemplateStatus = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultData) SetVersionId(v string) *QueryTemplateDetailResponseBodyResultData {
	s.VersionId = &v
	return s
}

type QueryTemplateDetailResponseBodyResultDataContractNameRule struct {
	// 可选规则说明；当前实现不返回内部表达式，该字段通常为空。
	Pattern *string `json:"pattern,omitempty" xml:"pattern,omitempty"`
	// SPECIFIED_AT_USE / PRESET_PATTERN。
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s QueryTemplateDetailResponseBodyResultDataContractNameRule) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailResponseBodyResultDataContractNameRule) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailResponseBodyResultDataContractNameRule) SetPattern(v string) *QueryTemplateDetailResponseBodyResultDataContractNameRule {
	s.Pattern = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataContractNameRule) SetType(v string) *QueryTemplateDetailResponseBodyResultDataContractNameRule {
	s.Type = &v
	return s
}

type QueryTemplateDetailResponseBodyResultDataFiles struct {
	// 可通过接口预填的普通控件。
	Components []*QueryTemplateDetailResponseBodyResultDataFilesComponents `json:"components,omitempty" xml:"components,omitempty" type:"Repeated"`
	// 不含扩展名的文件名称。
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// 文件模板 ID。
	FileTemplateId *string `json:"fileTemplateId,omitempty" xml:"fileTemplateId,omitempty"`
}

func (s QueryTemplateDetailResponseBodyResultDataFiles) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailResponseBodyResultDataFiles) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailResponseBodyResultDataFiles) SetComponents(v []*QueryTemplateDetailResponseBodyResultDataFilesComponents) *QueryTemplateDetailResponseBodyResultDataFiles {
	s.Components = v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataFiles) SetFileName(v string) *QueryTemplateDetailResponseBodyResultDataFiles {
	s.FileName = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataFiles) SetFileTemplateId(v string) *QueryTemplateDetailResponseBodyResultDataFiles {
	s.FileTemplateId = &v
	return s
}

type QueryTemplateDetailResponseBodyResultDataFilesComponents struct {
	// 模板控件 ID。
	ComponentId *string `json:"componentId,omitempty" xml:"componentId,omitempty"`
	// 控件名称。
	ComponentName *string `json:"componentName,omitempty" xml:"componentName,omitempty"`
	// 模板实际控件类型。
	ComponentType *string `json:"componentType,omitempty" xml:"componentType,omitempty"`
	// 模板默认值。
	DefaultValue *string `json:"defaultValue,omitempty" xml:"defaultValue,omitempty"`
	// 负责该控件的填写方。
	FillerId *string `json:"fillerId,omitempty" xml:"fillerId,omitempty"`
	// 是否必填。
	Required *bool `json:"required,omitempty" xml:"required,omitempty"`
}

func (s QueryTemplateDetailResponseBodyResultDataFilesComponents) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailResponseBodyResultDataFilesComponents) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailResponseBodyResultDataFilesComponents) SetComponentId(v string) *QueryTemplateDetailResponseBodyResultDataFilesComponents {
	s.ComponentId = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataFilesComponents) SetComponentName(v string) *QueryTemplateDetailResponseBodyResultDataFilesComponents {
	s.ComponentName = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataFilesComponents) SetComponentType(v string) *QueryTemplateDetailResponseBodyResultDataFilesComponents {
	s.ComponentType = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataFilesComponents) SetDefaultValue(v string) *QueryTemplateDetailResponseBodyResultDataFilesComponents {
	s.DefaultValue = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataFilesComponents) SetFillerId(v string) *QueryTemplateDetailResponseBodyResultDataFilesComponents {
	s.FillerId = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataFilesComponents) SetRequired(v bool) *QueryTemplateDetailResponseBodyResultDataFilesComponents {
	s.Required = &v
	return s
}

type QueryTemplateDetailResponseBodyResultDataFillers struct {
	// 负责的普通控件总数。
	ComponentCount *int32 `json:"componentCount,omitempty" xml:"componentCount,omitempty"`
	// 填写顺序。
	FillOrder *int32 `json:"fillOrder,omitempty" xml:"fillOrder,omitempty"`
	// 填写方 ID。
	FillerId *string `json:"fillerId,omitempty" xml:"fillerId,omitempty"`
	// 填写方类型；历史固定类型统一返回 FIXED_FILLER。
	FillerType *string `json:"fillerType,omitempty" xml:"fillerType,omitempty"`
}

func (s QueryTemplateDetailResponseBodyResultDataFillers) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailResponseBodyResultDataFillers) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailResponseBodyResultDataFillers) SetComponentCount(v int32) *QueryTemplateDetailResponseBodyResultDataFillers {
	s.ComponentCount = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataFillers) SetFillOrder(v int32) *QueryTemplateDetailResponseBodyResultDataFillers {
	s.FillOrder = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataFillers) SetFillerId(v string) *QueryTemplateDetailResponseBodyResultDataFillers {
	s.FillerId = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataFillers) SetFillerType(v string) *QueryTemplateDetailResponseBodyResultDataFillers {
	s.FillerType = &v
	return s
}

type QueryTemplateDetailResponseBodyResultDataSigners struct {
	// 模板允许的企业印章类型。
	AvailableOrgSealTypes []*string `json:"availableOrgSealTypes,omitempty" xml:"availableOrgSealTypes,omitempty" type:"Repeated"`
	// 模板允许的个人签名类型。
	AvailablePsnSealTypes []*string `json:"availablePsnSealTypes,omitempty" xml:"availablePsnSealTypes,omitempty" type:"Repeated"`
	// 固定企业信息。
	OrgInfo *QueryTemplateDetailResponseBodyResultDataSignersOrgInfo `json:"orgInfo,omitempty" xml:"orgInfo,omitempty" type:"Struct"`
	// 签署顺序。
	SignOrder *int32 `json:"signOrder,omitempty" xml:"signOrder,omitempty"`
	// FIXED_SIGNER / SPECIFIED_AT_USE。
	SignerConfigType *string `json:"signerConfigType,omitempty" xml:"signerConfigType,omitempty"`
	// 签署方 ID。
	SignerId *string `json:"signerId,omitempty" xml:"signerId,omitempty"`
	// 固定个人或经办人信息，手机号脱敏。
	SignerInfo *QueryTemplateDetailResponseBodyResultDataSignersSignerInfo `json:"signerInfo,omitempty" xml:"signerInfo,omitempty" type:"Struct"`
	// PERSONAL / ORGANIZATION。
	SignerType *string `json:"signerType,omitempty" xml:"signerType,omitempty"`
}

func (s QueryTemplateDetailResponseBodyResultDataSigners) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailResponseBodyResultDataSigners) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailResponseBodyResultDataSigners) SetAvailableOrgSealTypes(v []*string) *QueryTemplateDetailResponseBodyResultDataSigners {
	s.AvailableOrgSealTypes = v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataSigners) SetAvailablePsnSealTypes(v []*string) *QueryTemplateDetailResponseBodyResultDataSigners {
	s.AvailablePsnSealTypes = v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataSigners) SetOrgInfo(v *QueryTemplateDetailResponseBodyResultDataSignersOrgInfo) *QueryTemplateDetailResponseBodyResultDataSigners {
	s.OrgInfo = v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataSigners) SetSignOrder(v int32) *QueryTemplateDetailResponseBodyResultDataSigners {
	s.SignOrder = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataSigners) SetSignerConfigType(v string) *QueryTemplateDetailResponseBodyResultDataSigners {
	s.SignerConfigType = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataSigners) SetSignerId(v string) *QueryTemplateDetailResponseBodyResultDataSigners {
	s.SignerId = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataSigners) SetSignerInfo(v *QueryTemplateDetailResponseBodyResultDataSignersSignerInfo) *QueryTemplateDetailResponseBodyResultDataSigners {
	s.SignerInfo = v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataSigners) SetSignerType(v string) *QueryTemplateDetailResponseBodyResultDataSigners {
	s.SignerType = &v
	return s
}

type QueryTemplateDetailResponseBodyResultDataSignersOrgInfo struct {
	// 固定企业签署方主体 ID，可为空。
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	// 固定企业签署方名称。
	OrgName *string `json:"orgName,omitempty" xml:"orgName,omitempty"`
}

func (s QueryTemplateDetailResponseBodyResultDataSignersOrgInfo) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailResponseBodyResultDataSignersOrgInfo) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailResponseBodyResultDataSignersOrgInfo) SetCompanyId(v string) *QueryTemplateDetailResponseBodyResultDataSignersOrgInfo {
	s.CompanyId = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataSignersOrgInfo) SetOrgName(v string) *QueryTemplateDetailResponseBodyResultDataSignersOrgInfo {
	s.OrgName = &v
	return s
}

type QueryTemplateDetailResponseBodyResultDataSignersSignerInfo struct {
	// 固定签署人或经办人的脱敏手机号。
	PsnMobile *string `json:"psnMobile,omitempty" xml:"psnMobile,omitempty"`
	// 固定签署人或经办人的姓名。
	PsnName *string `json:"psnName,omitempty" xml:"psnName,omitempty"`
	// OA 员工 userId，未提供时为空。
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QueryTemplateDetailResponseBodyResultDataSignersSignerInfo) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailResponseBodyResultDataSignersSignerInfo) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailResponseBodyResultDataSignersSignerInfo) SetPsnMobile(v string) *QueryTemplateDetailResponseBodyResultDataSignersSignerInfo {
	s.PsnMobile = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataSignersSignerInfo) SetPsnName(v string) *QueryTemplateDetailResponseBodyResultDataSignersSignerInfo {
	s.PsnName = &v
	return s
}

func (s *QueryTemplateDetailResponseBodyResultDataSignersSignerInfo) SetUserId(v string) *QueryTemplateDetailResponseBodyResultDataSignersSignerInfo {
	s.UserId = &v
	return s
}

type QueryTemplateDetailResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryTemplateDetailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryTemplateDetailResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplateDetailResponse) GoString() string {
	return s.String()
}

func (s *QueryTemplateDetailResponse) SetHeaders(v map[string]*string) *QueryTemplateDetailResponse {
	s.Headers = v
	return s
}

func (s *QueryTemplateDetailResponse) SetStatusCode(v int32) *QueryTemplateDetailResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryTemplateDetailResponse) SetBody(v *QueryTemplateDetailResponseBody) *QueryTemplateDetailResponse {
	s.Body = v
	return s
}

type QueryTemplatesHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s QueryTemplatesHeaders) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplatesHeaders) GoString() string {
	return s.String()
}

func (s *QueryTemplatesHeaders) SetCommonHeaders(v map[string]*string) *QueryTemplatesHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryTemplatesHeaders) SetXAcsDingtalkAccessToken(v string) *QueryTemplatesHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type QueryTemplatesRequest struct {
	// 按模板主体 ID 筛选。
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	// 按模板主体名称精确筛选。
	CompanyName *string `json:"companyName,omitempty" xml:"companyName,omitempty"`
	// 企业ID（非必填，未传时从系统参数 orgId 转换获取）
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// 页码，默认 1。
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// 每页数量，默认 20，范围 1 至 100。
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// 请求ID（非必填，用于链路追踪。未传时由服务端自动生成）
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 可选，按该 OA 员工 userId 对应人员的模板可见范围筛选；不传时不按人员筛选。
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s QueryTemplatesRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplatesRequest) GoString() string {
	return s.String()
}

func (s *QueryTemplatesRequest) SetCompanyId(v string) *QueryTemplatesRequest {
	s.CompanyId = &v
	return s
}

func (s *QueryTemplatesRequest) SetCompanyName(v string) *QueryTemplatesRequest {
	s.CompanyName = &v
	return s
}

func (s *QueryTemplatesRequest) SetCorpId(v string) *QueryTemplatesRequest {
	s.CorpId = &v
	return s
}

func (s *QueryTemplatesRequest) SetPageNumber(v int32) *QueryTemplatesRequest {
	s.PageNumber = &v
	return s
}

func (s *QueryTemplatesRequest) SetPageSize(v int32) *QueryTemplatesRequest {
	s.PageSize = &v
	return s
}

func (s *QueryTemplatesRequest) SetRequestId(v string) *QueryTemplatesRequest {
	s.RequestId = &v
	return s
}

func (s *QueryTemplatesRequest) SetUserId(v string) *QueryTemplatesRequest {
	s.UserId = &v
	return s
}

type QueryTemplatesResponseBody struct {
	Result  *QueryTemplatesResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                             `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryTemplatesResponseBody) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplatesResponseBody) GoString() string {
	return s.String()
}

func (s *QueryTemplatesResponseBody) SetResult(v *QueryTemplatesResponseBodyResult) *QueryTemplatesResponseBody {
	s.Result = v
	return s
}

func (s *QueryTemplatesResponseBody) SetSuccess(v bool) *QueryTemplatesResponseBody {
	s.Success = &v
	return s
}

type QueryTemplatesResponseBodyResult struct {
	Data      *QueryTemplatesResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                               `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryTemplatesResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplatesResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryTemplatesResponseBodyResult) SetData(v *QueryTemplatesResponseBodyResultData) *QueryTemplatesResponseBodyResult {
	s.Data = v
	return s
}

func (s *QueryTemplatesResponseBodyResult) SetRequestId(v string) *QueryTemplatesResponseBodyResult {
	s.RequestId = &v
	return s
}

type QueryTemplatesResponseBodyResultData struct {
	// 模板列表。
	List []*QueryTemplatesResponseBodyResultDataList `json:"list,omitempty" xml:"list,omitempty" type:"Repeated"`
	// 当前页码。
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// 每页数量。
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// 满足查询条件的总数。
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s QueryTemplatesResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplatesResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *QueryTemplatesResponseBodyResultData) SetList(v []*QueryTemplatesResponseBodyResultDataList) *QueryTemplatesResponseBodyResultData {
	s.List = v
	return s
}

func (s *QueryTemplatesResponseBodyResultData) SetPageNumber(v int32) *QueryTemplatesResponseBodyResultData {
	s.PageNumber = &v
	return s
}

func (s *QueryTemplatesResponseBodyResultData) SetPageSize(v int32) *QueryTemplatesResponseBodyResultData {
	s.PageSize = &v
	return s
}

func (s *QueryTemplatesResponseBodyResultData) SetTotal(v int64) *QueryTemplatesResponseBodyResultData {
	s.Total = &v
	return s
}

type QueryTemplatesResponseBodyResultDataList struct {
	// 模板所属主体 ID。
	CompanyId *string `json:"companyId,omitempty" xml:"companyId,omitempty"`
	// 模板所属主体名称。
	CompanyName *string `json:"companyName,omitempty" xml:"companyName,omitempty"`
	// 专属外部数据源类型，无时为空。
	ExternalDataSourceType *string `json:"externalDataSourceType,omitempty" xml:"externalDataSourceType,omitempty"`
	// 实际文件来源类型。
	FileSourceType *string `json:"fileSourceType,omitempty" xml:"fileSourceType,omitempty"`
	// 模板 ID。
	TemplateId *string `json:"templateId,omitempty" xml:"templateId,omitempty"`
	// 模板名称。
	TemplateName *string `json:"templateName,omitempty" xml:"templateName,omitempty"`
	// 模板实际状态。
	TemplateStatus *string `json:"templateStatus,omitempty" xml:"templateStatus,omitempty"`
	// 当前发布版本 ID，无发布版本时为空。
	VersionId *string `json:"versionId,omitempty" xml:"versionId,omitempty"`
}

func (s QueryTemplatesResponseBodyResultDataList) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplatesResponseBodyResultDataList) GoString() string {
	return s.String()
}

func (s *QueryTemplatesResponseBodyResultDataList) SetCompanyId(v string) *QueryTemplatesResponseBodyResultDataList {
	s.CompanyId = &v
	return s
}

func (s *QueryTemplatesResponseBodyResultDataList) SetCompanyName(v string) *QueryTemplatesResponseBodyResultDataList {
	s.CompanyName = &v
	return s
}

func (s *QueryTemplatesResponseBodyResultDataList) SetExternalDataSourceType(v string) *QueryTemplatesResponseBodyResultDataList {
	s.ExternalDataSourceType = &v
	return s
}

func (s *QueryTemplatesResponseBodyResultDataList) SetFileSourceType(v string) *QueryTemplatesResponseBodyResultDataList {
	s.FileSourceType = &v
	return s
}

func (s *QueryTemplatesResponseBodyResultDataList) SetTemplateId(v string) *QueryTemplatesResponseBodyResultDataList {
	s.TemplateId = &v
	return s
}

func (s *QueryTemplatesResponseBodyResultDataList) SetTemplateName(v string) *QueryTemplatesResponseBodyResultDataList {
	s.TemplateName = &v
	return s
}

func (s *QueryTemplatesResponseBodyResultDataList) SetTemplateStatus(v string) *QueryTemplatesResponseBodyResultDataList {
	s.TemplateStatus = &v
	return s
}

func (s *QueryTemplatesResponseBodyResultDataList) SetVersionId(v string) *QueryTemplatesResponseBodyResultDataList {
	s.VersionId = &v
	return s
}

type QueryTemplatesResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryTemplatesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryTemplatesResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryTemplatesResponse) GoString() string {
	return s.String()
}

func (s *QueryTemplatesResponse) SetHeaders(v map[string]*string) *QueryTemplatesResponse {
	s.Headers = v
	return s
}

func (s *QueryTemplatesResponse) SetStatusCode(v int32) *QueryTemplatesResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryTemplatesResponse) SetBody(v *QueryTemplatesResponseBody) *QueryTemplatesResponse {
	s.Body = v
	return s
}

type SearchFileKeywordPositionsHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s SearchFileKeywordPositionsHeaders) String() string {
	return tea.Prettify(s)
}

func (s SearchFileKeywordPositionsHeaders) GoString() string {
	return s.String()
}

func (s *SearchFileKeywordPositionsHeaders) SetCommonHeaders(v map[string]*string) *SearchFileKeywordPositionsHeaders {
	s.CommonHeaders = v
	return s
}

func (s *SearchFileKeywordPositionsHeaders) SetXAcsDingtalkAccessToken(v string) *SearchFileKeywordPositionsHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type SearchFileKeywordPositionsRequest struct {
	// This parameter is required.
	FileId   *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	// This parameter is required.
	Keyword   *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// This parameter is required.
	SpaceId *int64 `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
	// This parameter is required.
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s SearchFileKeywordPositionsRequest) String() string {
	return tea.Prettify(s)
}

func (s SearchFileKeywordPositionsRequest) GoString() string {
	return s.String()
}

func (s *SearchFileKeywordPositionsRequest) SetFileId(v string) *SearchFileKeywordPositionsRequest {
	s.FileId = &v
	return s
}

func (s *SearchFileKeywordPositionsRequest) SetFileName(v string) *SearchFileKeywordPositionsRequest {
	s.FileName = &v
	return s
}

func (s *SearchFileKeywordPositionsRequest) SetFileSize(v int64) *SearchFileKeywordPositionsRequest {
	s.FileSize = &v
	return s
}

func (s *SearchFileKeywordPositionsRequest) SetFileType(v string) *SearchFileKeywordPositionsRequest {
	s.FileType = &v
	return s
}

func (s *SearchFileKeywordPositionsRequest) SetKeyword(v string) *SearchFileKeywordPositionsRequest {
	s.Keyword = &v
	return s
}

func (s *SearchFileKeywordPositionsRequest) SetRequestId(v string) *SearchFileKeywordPositionsRequest {
	s.RequestId = &v
	return s
}

func (s *SearchFileKeywordPositionsRequest) SetSpaceId(v int64) *SearchFileKeywordPositionsRequest {
	s.SpaceId = &v
	return s
}

func (s *SearchFileKeywordPositionsRequest) SetUserId(v string) *SearchFileKeywordPositionsRequest {
	s.UserId = &v
	return s
}

type SearchFileKeywordPositionsResponseBody struct {
	Result  *SearchFileKeywordPositionsResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                                         `json:"success,omitempty" xml:"success,omitempty"`
}

func (s SearchFileKeywordPositionsResponseBody) String() string {
	return tea.Prettify(s)
}

func (s SearchFileKeywordPositionsResponseBody) GoString() string {
	return s.String()
}

func (s *SearchFileKeywordPositionsResponseBody) SetResult(v *SearchFileKeywordPositionsResponseBodyResult) *SearchFileKeywordPositionsResponseBody {
	s.Result = v
	return s
}

func (s *SearchFileKeywordPositionsResponseBody) SetSuccess(v bool) *SearchFileKeywordPositionsResponseBody {
	s.Success = &v
	return s
}

type SearchFileKeywordPositionsResponseBodyResult struct {
	Data      *SearchFileKeywordPositionsResponseBodyResultData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	RequestId *string                                           `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s SearchFileKeywordPositionsResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s SearchFileKeywordPositionsResponseBodyResult) GoString() string {
	return s.String()
}

func (s *SearchFileKeywordPositionsResponseBodyResult) SetData(v *SearchFileKeywordPositionsResponseBodyResultData) *SearchFileKeywordPositionsResponseBodyResult {
	s.Data = v
	return s
}

func (s *SearchFileKeywordPositionsResponseBodyResult) SetRequestId(v string) *SearchFileKeywordPositionsResponseBodyResult {
	s.RequestId = &v
	return s
}

type SearchFileKeywordPositionsResponseBodyResultData struct {
	FileId     *string                                                      `json:"fileId,omitempty" xml:"fileId,omitempty"`
	Keyword    *string                                                      `json:"keyword,omitempty" xml:"keyword,omitempty"`
	Positions  []*SearchFileKeywordPositionsResponseBodyResultDataPositions `json:"positions,omitempty" xml:"positions,omitempty" type:"Repeated"`
	TotalCount *int32                                                       `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s SearchFileKeywordPositionsResponseBodyResultData) String() string {
	return tea.Prettify(s)
}

func (s SearchFileKeywordPositionsResponseBodyResultData) GoString() string {
	return s.String()
}

func (s *SearchFileKeywordPositionsResponseBodyResultData) SetFileId(v string) *SearchFileKeywordPositionsResponseBodyResultData {
	s.FileId = &v
	return s
}

func (s *SearchFileKeywordPositionsResponseBodyResultData) SetKeyword(v string) *SearchFileKeywordPositionsResponseBodyResultData {
	s.Keyword = &v
	return s
}

func (s *SearchFileKeywordPositionsResponseBodyResultData) SetPositions(v []*SearchFileKeywordPositionsResponseBodyResultDataPositions) *SearchFileKeywordPositionsResponseBodyResultData {
	s.Positions = v
	return s
}

func (s *SearchFileKeywordPositionsResponseBodyResultData) SetTotalCount(v int32) *SearchFileKeywordPositionsResponseBodyResultData {
	s.TotalCount = &v
	return s
}

type SearchFileKeywordPositionsResponseBodyResultDataPositions struct {
	Index        *int32   `json:"index,omitempty" xml:"index,omitempty"`
	PositionPage *int32   `json:"positionPage,omitempty" xml:"positionPage,omitempty"`
	PositionX    *float64 `json:"positionX,omitempty" xml:"positionX,omitempty"`
	PositionY    *float64 `json:"positionY,omitempty" xml:"positionY,omitempty"`
}

func (s SearchFileKeywordPositionsResponseBodyResultDataPositions) String() string {
	return tea.Prettify(s)
}

func (s SearchFileKeywordPositionsResponseBodyResultDataPositions) GoString() string {
	return s.String()
}

func (s *SearchFileKeywordPositionsResponseBodyResultDataPositions) SetIndex(v int32) *SearchFileKeywordPositionsResponseBodyResultDataPositions {
	s.Index = &v
	return s
}

func (s *SearchFileKeywordPositionsResponseBodyResultDataPositions) SetPositionPage(v int32) *SearchFileKeywordPositionsResponseBodyResultDataPositions {
	s.PositionPage = &v
	return s
}

func (s *SearchFileKeywordPositionsResponseBodyResultDataPositions) SetPositionX(v float64) *SearchFileKeywordPositionsResponseBodyResultDataPositions {
	s.PositionX = &v
	return s
}

func (s *SearchFileKeywordPositionsResponseBodyResultDataPositions) SetPositionY(v float64) *SearchFileKeywordPositionsResponseBodyResultDataPositions {
	s.PositionY = &v
	return s
}

type SearchFileKeywordPositionsResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SearchFileKeywordPositionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SearchFileKeywordPositionsResponse) String() string {
	return tea.Prettify(s)
}

func (s SearchFileKeywordPositionsResponse) GoString() string {
	return s.String()
}

func (s *SearchFileKeywordPositionsResponse) SetHeaders(v map[string]*string) *SearchFileKeywordPositionsResponse {
	s.Headers = v
	return s
}

func (s *SearchFileKeywordPositionsResponse) SetStatusCode(v int32) *SearchFileKeywordPositionsResponse {
	s.StatusCode = &v
	return s
}

func (s *SearchFileKeywordPositionsResponse) SetBody(v *SearchFileKeywordPositionsResponseBody) *SearchFileKeywordPositionsResponse {
	s.Body = v
	return s
}

type SendContractCardHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s SendContractCardHeaders) String() string {
	return tea.Prettify(s)
}

func (s SendContractCardHeaders) GoString() string {
	return s.String()
}

func (s *SendContractCardHeaders) SetCommonHeaders(v map[string]*string) *SendContractCardHeaders {
	s.CommonHeaders = v
	return s
}

func (s *SendContractCardHeaders) SetXAcsDingtalkAccessToken(v string) *SendContractCardHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type SendContractCardRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// signing
	CardType     *string                              `json:"cardType,omitempty" xml:"cardType,omitempty"`
	ContractInfo *SendContractCardRequestContractInfo `json:"contractInfo,omitempty" xml:"contractInfo,omitempty" type:"Struct"`
	// This parameter is required.
	//
	// example:
	//
	// ding5f62ac8a3c24952ebc961a6cb783455b
	CorpId    *string            `json:"corpId,omitempty" xml:"corpId,omitempty"`
	Extension map[string]*string `json:"extension,omitempty" xml:"extension,omitempty"`
	// example:
	//
	// PROC_Xxxxxxxx
	ProcessInstanceId *string   `json:"processInstanceId,omitempty" xml:"processInstanceId,omitempty"`
	ReceiveGroups     []*string `json:"receiveGroups,omitempty" xml:"receiveGroups,omitempty" type:"Repeated"`
	// This parameter is required.
	Receivers []*SendContractCardRequestReceivers `json:"receivers,omitempty" xml:"receivers,omitempty" type:"Repeated"`
	// This parameter is required.
	Sender *SendContractCardRequestSender `json:"sender,omitempty" xml:"sender,omitempty" type:"Struct"`
	// This parameter is required.
	//
	// example:
	//
	// true
	SyncSingleChat *bool `json:"syncSingleChat,omitempty" xml:"syncSingleChat,omitempty"`
}

func (s SendContractCardRequest) String() string {
	return tea.Prettify(s)
}

func (s SendContractCardRequest) GoString() string {
	return s.String()
}

func (s *SendContractCardRequest) SetCardType(v string) *SendContractCardRequest {
	s.CardType = &v
	return s
}

func (s *SendContractCardRequest) SetContractInfo(v *SendContractCardRequestContractInfo) *SendContractCardRequest {
	s.ContractInfo = v
	return s
}

func (s *SendContractCardRequest) SetCorpId(v string) *SendContractCardRequest {
	s.CorpId = &v
	return s
}

func (s *SendContractCardRequest) SetExtension(v map[string]*string) *SendContractCardRequest {
	s.Extension = v
	return s
}

func (s *SendContractCardRequest) SetProcessInstanceId(v string) *SendContractCardRequest {
	s.ProcessInstanceId = &v
	return s
}

func (s *SendContractCardRequest) SetReceiveGroups(v []*string) *SendContractCardRequest {
	s.ReceiveGroups = v
	return s
}

func (s *SendContractCardRequest) SetReceivers(v []*SendContractCardRequestReceivers) *SendContractCardRequest {
	s.Receivers = v
	return s
}

func (s *SendContractCardRequest) SetSender(v *SendContractCardRequestSender) *SendContractCardRequest {
	s.Sender = v
	return s
}

func (s *SendContractCardRequest) SetSyncSingleChat(v bool) *SendContractCardRequest {
	s.SyncSingleChat = &v
	return s
}

type SendContractCardRequestContractInfo struct {
	// example:
	//
	// HT_xxxxxxx
	ContractCode *string `json:"contractCode,omitempty" xml:"contractCode,omitempty"`
	// example:
	//
	// 合同
	ContractName *string `json:"contractName,omitempty" xml:"contractName,omitempty"`
	// example:
	//
	// 1242153453
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// example:
	//
	// 张三
	SignUserName *string `json:"signUserName,omitempty" xml:"signUserName,omitempty"`
}

func (s SendContractCardRequestContractInfo) String() string {
	return tea.Prettify(s)
}

func (s SendContractCardRequestContractInfo) GoString() string {
	return s.String()
}

func (s *SendContractCardRequestContractInfo) SetContractCode(v string) *SendContractCardRequestContractInfo {
	s.ContractCode = &v
	return s
}

func (s *SendContractCardRequestContractInfo) SetContractName(v string) *SendContractCardRequestContractInfo {
	s.ContractName = &v
	return s
}

func (s *SendContractCardRequestContractInfo) SetCreateTime(v int64) *SendContractCardRequestContractInfo {
	s.CreateTime = &v
	return s
}

func (s *SendContractCardRequestContractInfo) SetSignUserName(v string) *SendContractCardRequestContractInfo {
	s.SignUserName = &v
	return s
}

type SendContractCardRequestReceivers struct {
	// example:
	//
	// ding5f62ac8a3c24952ebc961a6cb783455b
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// example:
	//
	// 1622265907855672
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// example:
	//
	// 可以为空
	UserType *string `json:"userType,omitempty" xml:"userType,omitempty"`
}

func (s SendContractCardRequestReceivers) String() string {
	return tea.Prettify(s)
}

func (s SendContractCardRequestReceivers) GoString() string {
	return s.String()
}

func (s *SendContractCardRequestReceivers) SetCorpId(v string) *SendContractCardRequestReceivers {
	s.CorpId = &v
	return s
}

func (s *SendContractCardRequestReceivers) SetUserId(v string) *SendContractCardRequestReceivers {
	s.UserId = &v
	return s
}

func (s *SendContractCardRequestReceivers) SetUserType(v string) *SendContractCardRequestReceivers {
	s.UserType = &v
	return s
}

type SendContractCardRequestSender struct {
	// example:
	//
	// ding5f62ac8a3c24952ebc961a6cb783455b
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// example:
	//
	// 1622265907855672
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// example:
	//
	// 可以为空
	UserType *string `json:"userType,omitempty" xml:"userType,omitempty"`
}

func (s SendContractCardRequestSender) String() string {
	return tea.Prettify(s)
}

func (s SendContractCardRequestSender) GoString() string {
	return s.String()
}

func (s *SendContractCardRequestSender) SetCorpId(v string) *SendContractCardRequestSender {
	s.CorpId = &v
	return s
}

func (s *SendContractCardRequestSender) SetUserId(v string) *SendContractCardRequestSender {
	s.UserId = &v
	return s
}

func (s *SendContractCardRequestSender) SetUserType(v string) *SendContractCardRequestSender {
	s.UserType = &v
	return s
}

type SendContractCardResponseBody struct {
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s SendContractCardResponseBody) String() string {
	return tea.Prettify(s)
}

func (s SendContractCardResponseBody) GoString() string {
	return s.String()
}

func (s *SendContractCardResponseBody) SetSuccess(v bool) *SendContractCardResponseBody {
	s.Success = &v
	return s
}

type SendContractCardResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SendContractCardResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SendContractCardResponse) String() string {
	return tea.Prettify(s)
}

func (s SendContractCardResponse) GoString() string {
	return s.String()
}

func (s *SendContractCardResponse) SetHeaders(v map[string]*string) *SendContractCardResponse {
	s.Headers = v
	return s
}

func (s *SendContractCardResponse) SetStatusCode(v int32) *SendContractCardResponse {
	s.StatusCode = &v
	return s
}

func (s *SendContractCardResponse) SetBody(v *SendContractCardResponseBody) *SendContractCardResponse {
	s.Body = v
	return s
}

type SyncSignEventHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s SyncSignEventHeaders) String() string {
	return tea.Prettify(s)
}

func (s SyncSignEventHeaders) GoString() string {
	return s.String()
}

func (s *SyncSignEventHeaders) SetCommonHeaders(v map[string]*string) *SyncSignEventHeaders {
	s.CommonHeaders = v
	return s
}

func (s *SyncSignEventHeaders) SetXAcsDingtalkAccessToken(v string) *SyncSignEventHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type SyncSignEventRequest struct {
	ContractBizId *string                             `json:"contractBizId,omitempty" xml:"contractBizId,omitempty"`
	CorpId        *string                             `json:"corpId,omitempty" xml:"corpId,omitempty"`
	ExtInfo       map[string]*string                  `json:"extInfo,omitempty" xml:"extInfo,omitempty"`
	SealType      []*string                           `json:"sealType,omitempty" xml:"sealType,omitempty" type:"Repeated"`
	SignDate      *int64                              `json:"signDate,omitempty" xml:"signDate,omitempty"`
	SignFileList  []*SyncSignEventRequestSignFileList `json:"signFileList,omitempty" xml:"signFileList,omitempty" type:"Repeated"`
	StaffId       *string                             `json:"staffId,omitempty" xml:"staffId,omitempty"`
}

func (s SyncSignEventRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncSignEventRequest) GoString() string {
	return s.String()
}

func (s *SyncSignEventRequest) SetContractBizId(v string) *SyncSignEventRequest {
	s.ContractBizId = &v
	return s
}

func (s *SyncSignEventRequest) SetCorpId(v string) *SyncSignEventRequest {
	s.CorpId = &v
	return s
}

func (s *SyncSignEventRequest) SetExtInfo(v map[string]*string) *SyncSignEventRequest {
	s.ExtInfo = v
	return s
}

func (s *SyncSignEventRequest) SetSealType(v []*string) *SyncSignEventRequest {
	s.SealType = v
	return s
}

func (s *SyncSignEventRequest) SetSignDate(v int64) *SyncSignEventRequest {
	s.SignDate = &v
	return s
}

func (s *SyncSignEventRequest) SetSignFileList(v []*SyncSignEventRequestSignFileList) *SyncSignEventRequest {
	s.SignFileList = v
	return s
}

func (s *SyncSignEventRequest) SetStaffId(v string) *SyncSignEventRequest {
	s.StaffId = &v
	return s
}

type SyncSignEventRequestSignFileList struct {
	FileDownloadUrl *string `json:"fileDownloadUrl,omitempty" xml:"fileDownloadUrl,omitempty"`
	FileId          *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	FileName        *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	FileSize        *int64  `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	FileType        *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	SpaceId         *string `json:"spaceId,omitempty" xml:"spaceId,omitempty"`
}

func (s SyncSignEventRequestSignFileList) String() string {
	return tea.Prettify(s)
}

func (s SyncSignEventRequestSignFileList) GoString() string {
	return s.String()
}

func (s *SyncSignEventRequestSignFileList) SetFileDownloadUrl(v string) *SyncSignEventRequestSignFileList {
	s.FileDownloadUrl = &v
	return s
}

func (s *SyncSignEventRequestSignFileList) SetFileId(v string) *SyncSignEventRequestSignFileList {
	s.FileId = &v
	return s
}

func (s *SyncSignEventRequestSignFileList) SetFileName(v string) *SyncSignEventRequestSignFileList {
	s.FileName = &v
	return s
}

func (s *SyncSignEventRequestSignFileList) SetFileSize(v int64) *SyncSignEventRequestSignFileList {
	s.FileSize = &v
	return s
}

func (s *SyncSignEventRequestSignFileList) SetFileType(v string) *SyncSignEventRequestSignFileList {
	s.FileType = &v
	return s
}

func (s *SyncSignEventRequestSignFileList) SetSpaceId(v string) *SyncSignEventRequestSignFileList {
	s.SpaceId = &v
	return s
}

type SyncSignEventShrinkRequest struct {
	ContractBizId      *string `json:"contractBizId,omitempty" xml:"contractBizId,omitempty"`
	CorpId             *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	ExtInfoShrink      *string `json:"extInfo,omitempty" xml:"extInfo,omitempty"`
	SealTypeShrink     *string `json:"sealType,omitempty" xml:"sealType,omitempty"`
	SignDate           *int64  `json:"signDate,omitempty" xml:"signDate,omitempty"`
	SignFileListShrink *string `json:"signFileList,omitempty" xml:"signFileList,omitempty"`
	StaffId            *string `json:"staffId,omitempty" xml:"staffId,omitempty"`
}

func (s SyncSignEventShrinkRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncSignEventShrinkRequest) GoString() string {
	return s.String()
}

func (s *SyncSignEventShrinkRequest) SetContractBizId(v string) *SyncSignEventShrinkRequest {
	s.ContractBizId = &v
	return s
}

func (s *SyncSignEventShrinkRequest) SetCorpId(v string) *SyncSignEventShrinkRequest {
	s.CorpId = &v
	return s
}

func (s *SyncSignEventShrinkRequest) SetExtInfoShrink(v string) *SyncSignEventShrinkRequest {
	s.ExtInfoShrink = &v
	return s
}

func (s *SyncSignEventShrinkRequest) SetSealTypeShrink(v string) *SyncSignEventShrinkRequest {
	s.SealTypeShrink = &v
	return s
}

func (s *SyncSignEventShrinkRequest) SetSignDate(v int64) *SyncSignEventShrinkRequest {
	s.SignDate = &v
	return s
}

func (s *SyncSignEventShrinkRequest) SetSignFileListShrink(v string) *SyncSignEventShrinkRequest {
	s.SignFileListShrink = &v
	return s
}

func (s *SyncSignEventShrinkRequest) SetStaffId(v string) *SyncSignEventShrinkRequest {
	s.StaffId = &v
	return s
}

type SyncSignEventResponseBody struct {
	Result  *SyncSignEventResponseBodyResult `json:"result,omitempty" xml:"result,omitempty" type:"Struct"`
	Success *bool                            `json:"success,omitempty" xml:"success,omitempty"`
}

func (s SyncSignEventResponseBody) String() string {
	return tea.Prettify(s)
}

func (s SyncSignEventResponseBody) GoString() string {
	return s.String()
}

func (s *SyncSignEventResponseBody) SetResult(v *SyncSignEventResponseBodyResult) *SyncSignEventResponseBody {
	s.Result = v
	return s
}

func (s *SyncSignEventResponseBody) SetSuccess(v bool) *SyncSignEventResponseBody {
	s.Success = &v
	return s
}

type SyncSignEventResponseBodyResult struct {
	Result *bool `json:"result,omitempty" xml:"result,omitempty"`
}

func (s SyncSignEventResponseBodyResult) String() string {
	return tea.Prettify(s)
}

func (s SyncSignEventResponseBodyResult) GoString() string {
	return s.String()
}

func (s *SyncSignEventResponseBodyResult) SetResult(v bool) *SyncSignEventResponseBodyResult {
	s.Result = &v
	return s
}

type SyncSignEventResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SyncSignEventResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SyncSignEventResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncSignEventResponse) GoString() string {
	return s.String()
}

func (s *SyncSignEventResponse) SetHeaders(v map[string]*string) *SyncSignEventResponse {
	s.Headers = v
	return s
}

func (s *SyncSignEventResponse) SetStatusCode(v int32) *SyncSignEventResponse {
	s.StatusCode = &v
	return s
}

func (s *SyncSignEventResponse) SetBody(v *SyncSignEventResponseBody) *SyncSignEventResponse {
	s.Body = v
	return s
}

type UpdateChecklistRuleHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s UpdateChecklistRuleHeaders) String() string {
	return tea.Prettify(s)
}

func (s UpdateChecklistRuleHeaders) GoString() string {
	return s.String()
}

func (s *UpdateChecklistRuleHeaders) SetCommonHeaders(v map[string]*string) *UpdateChecklistRuleHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UpdateChecklistRuleHeaders) SetXAcsDingtalkAccessToken(v string) *UpdateChecklistRuleHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type UpdateChecklistRuleRequest struct {
	CorpId      *string `json:"corp_id,omitempty" xml:"corp_id,omitempty"`
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	Name        *string `json:"name,omitempty" xml:"name,omitempty"`
	RiskLevel   *string `json:"risk_level,omitempty" xml:"risk_level,omitempty"`
	Standpoint  *string `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s UpdateChecklistRuleRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateChecklistRuleRequest) GoString() string {
	return s.String()
}

func (s *UpdateChecklistRuleRequest) SetCorpId(v string) *UpdateChecklistRuleRequest {
	s.CorpId = &v
	return s
}

func (s *UpdateChecklistRuleRequest) SetDescription(v string) *UpdateChecklistRuleRequest {
	s.Description = &v
	return s
}

func (s *UpdateChecklistRuleRequest) SetName(v string) *UpdateChecklistRuleRequest {
	s.Name = &v
	return s
}

func (s *UpdateChecklistRuleRequest) SetRiskLevel(v string) *UpdateChecklistRuleRequest {
	s.RiskLevel = &v
	return s
}

func (s *UpdateChecklistRuleRequest) SetStandpoint(v string) *UpdateChecklistRuleRequest {
	s.Standpoint = &v
	return s
}

type UpdateChecklistRuleResponseBody struct {
	Data *UpdateChecklistRuleResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
}

func (s UpdateChecklistRuleResponseBody) String() string {
	return tea.Prettify(s)
}

func (s UpdateChecklistRuleResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateChecklistRuleResponseBody) SetData(v *UpdateChecklistRuleResponseBodyData) *UpdateChecklistRuleResponseBody {
	s.Data = v
	return s
}

type UpdateChecklistRuleResponseBodyData struct {
	Rule *UpdateChecklistRuleResponseBodyDataRule `json:"rule,omitempty" xml:"rule,omitempty" type:"Struct"`
}

func (s UpdateChecklistRuleResponseBodyData) String() string {
	return tea.Prettify(s)
}

func (s UpdateChecklistRuleResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateChecklistRuleResponseBodyData) SetRule(v *UpdateChecklistRuleResponseBodyDataRule) *UpdateChecklistRuleResponseBodyData {
	s.Rule = v
	return s
}

type UpdateChecklistRuleResponseBodyDataRule struct {
	Custom      *bool                                           `json:"custom,omitempty" xml:"custom,omitempty"`
	Description *string                                         `json:"description,omitempty" xml:"description,omitempty"`
	Id          *string                                         `json:"id,omitempty" xml:"id,omitempty"`
	Items       []*UpdateChecklistRuleResponseBodyDataRuleItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	Name        *string                                         `json:"name,omitempty" xml:"name,omitempty"`
	RiskLevel   *string                                         `json:"risk_level,omitempty" xml:"risk_level,omitempty"`
	Standpoint  *string                                         `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s UpdateChecklistRuleResponseBodyDataRule) String() string {
	return tea.Prettify(s)
}

func (s UpdateChecklistRuleResponseBodyDataRule) GoString() string {
	return s.String()
}

func (s *UpdateChecklistRuleResponseBodyDataRule) SetCustom(v bool) *UpdateChecklistRuleResponseBodyDataRule {
	s.Custom = &v
	return s
}

func (s *UpdateChecklistRuleResponseBodyDataRule) SetDescription(v string) *UpdateChecklistRuleResponseBodyDataRule {
	s.Description = &v
	return s
}

func (s *UpdateChecklistRuleResponseBodyDataRule) SetId(v string) *UpdateChecklistRuleResponseBodyDataRule {
	s.Id = &v
	return s
}

func (s *UpdateChecklistRuleResponseBodyDataRule) SetItems(v []*UpdateChecklistRuleResponseBodyDataRuleItems) *UpdateChecklistRuleResponseBodyDataRule {
	s.Items = v
	return s
}

func (s *UpdateChecklistRuleResponseBodyDataRule) SetName(v string) *UpdateChecklistRuleResponseBodyDataRule {
	s.Name = &v
	return s
}

func (s *UpdateChecklistRuleResponseBodyDataRule) SetRiskLevel(v string) *UpdateChecklistRuleResponseBodyDataRule {
	s.RiskLevel = &v
	return s
}

func (s *UpdateChecklistRuleResponseBodyDataRule) SetStandpoint(v string) *UpdateChecklistRuleResponseBodyDataRule {
	s.Standpoint = &v
	return s
}

type UpdateChecklistRuleResponseBodyDataRuleItems struct {
	Criteria *string `json:"criteria,omitempty" xml:"criteria,omitempty"`
	Enabled  *bool   `json:"enabled,omitempty" xml:"enabled,omitempty"`
	Id       *string `json:"id,omitempty" xml:"id,omitempty"`
	Name     *string `json:"name,omitempty" xml:"name,omitempty"`
	Severity *string `json:"severity,omitempty" xml:"severity,omitempty"`
}

func (s UpdateChecklistRuleResponseBodyDataRuleItems) String() string {
	return tea.Prettify(s)
}

func (s UpdateChecklistRuleResponseBodyDataRuleItems) GoString() string {
	return s.String()
}

func (s *UpdateChecklistRuleResponseBodyDataRuleItems) SetCriteria(v string) *UpdateChecklistRuleResponseBodyDataRuleItems {
	s.Criteria = &v
	return s
}

func (s *UpdateChecklistRuleResponseBodyDataRuleItems) SetEnabled(v bool) *UpdateChecklistRuleResponseBodyDataRuleItems {
	s.Enabled = &v
	return s
}

func (s *UpdateChecklistRuleResponseBodyDataRuleItems) SetId(v string) *UpdateChecklistRuleResponseBodyDataRuleItems {
	s.Id = &v
	return s
}

func (s *UpdateChecklistRuleResponseBodyDataRuleItems) SetName(v string) *UpdateChecklistRuleResponseBodyDataRuleItems {
	s.Name = &v
	return s
}

func (s *UpdateChecklistRuleResponseBodyDataRuleItems) SetSeverity(v string) *UpdateChecklistRuleResponseBodyDataRuleItems {
	s.Severity = &v
	return s
}

type UpdateChecklistRuleResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateChecklistRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateChecklistRuleResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateChecklistRuleResponse) GoString() string {
	return s.String()
}

func (s *UpdateChecklistRuleResponse) SetHeaders(v map[string]*string) *UpdateChecklistRuleResponse {
	s.Headers = v
	return s
}

func (s *UpdateChecklistRuleResponse) SetStatusCode(v int32) *UpdateChecklistRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateChecklistRuleResponse) SetBody(v *UpdateChecklistRuleResponseBody) *UpdateChecklistRuleResponse {
	s.Body = v
	return s
}

type UpdateReviewChecklistHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s UpdateReviewChecklistHeaders) String() string {
	return tea.Prettify(s)
}

func (s UpdateReviewChecklistHeaders) GoString() string {
	return s.String()
}

func (s *UpdateReviewChecklistHeaders) SetCommonHeaders(v map[string]*string) *UpdateReviewChecklistHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UpdateReviewChecklistHeaders) SetXAcsDingtalkAccessToken(v string) *UpdateReviewChecklistHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type UpdateReviewChecklistRequest struct {
	CorpId *string                              `json:"corp_id,omitempty" xml:"corp_id,omitempty"`
	Name   *string                              `json:"name,omitempty" xml:"name,omitempty"`
	Rules  []*UpdateReviewChecklistRequestRules `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
}

func (s UpdateReviewChecklistRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateReviewChecklistRequest) GoString() string {
	return s.String()
}

func (s *UpdateReviewChecklistRequest) SetCorpId(v string) *UpdateReviewChecklistRequest {
	s.CorpId = &v
	return s
}

func (s *UpdateReviewChecklistRequest) SetName(v string) *UpdateReviewChecklistRequest {
	s.Name = &v
	return s
}

func (s *UpdateReviewChecklistRequest) SetRules(v []*UpdateReviewChecklistRequestRules) *UpdateReviewChecklistRequest {
	s.Rules = v
	return s
}

type UpdateReviewChecklistRequestRules struct {
	Custom      *bool                                     `json:"custom,omitempty" xml:"custom,omitempty"`
	Description *string                                   `json:"description,omitempty" xml:"description,omitempty"`
	Id          *string                                   `json:"id,omitempty" xml:"id,omitempty"`
	Items       []*UpdateReviewChecklistRequestRulesItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	Name        *string                                   `json:"name,omitempty" xml:"name,omitempty"`
	RiskLevel   *string                                   `json:"risk_level,omitempty" xml:"risk_level,omitempty"`
	Standpoint  *string                                   `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s UpdateReviewChecklistRequestRules) String() string {
	return tea.Prettify(s)
}

func (s UpdateReviewChecklistRequestRules) GoString() string {
	return s.String()
}

func (s *UpdateReviewChecklistRequestRules) SetCustom(v bool) *UpdateReviewChecklistRequestRules {
	s.Custom = &v
	return s
}

func (s *UpdateReviewChecklistRequestRules) SetDescription(v string) *UpdateReviewChecklistRequestRules {
	s.Description = &v
	return s
}

func (s *UpdateReviewChecklistRequestRules) SetId(v string) *UpdateReviewChecklistRequestRules {
	s.Id = &v
	return s
}

func (s *UpdateReviewChecklistRequestRules) SetItems(v []*UpdateReviewChecklistRequestRulesItems) *UpdateReviewChecklistRequestRules {
	s.Items = v
	return s
}

func (s *UpdateReviewChecklistRequestRules) SetName(v string) *UpdateReviewChecklistRequestRules {
	s.Name = &v
	return s
}

func (s *UpdateReviewChecklistRequestRules) SetRiskLevel(v string) *UpdateReviewChecklistRequestRules {
	s.RiskLevel = &v
	return s
}

func (s *UpdateReviewChecklistRequestRules) SetStandpoint(v string) *UpdateReviewChecklistRequestRules {
	s.Standpoint = &v
	return s
}

type UpdateReviewChecklistRequestRulesItems struct {
	Criteria *string `json:"criteria,omitempty" xml:"criteria,omitempty"`
	Enabled  *bool   `json:"enabled,omitempty" xml:"enabled,omitempty"`
	Id       *string `json:"id,omitempty" xml:"id,omitempty"`
	Name     *string `json:"name,omitempty" xml:"name,omitempty"`
	Severity *string `json:"severity,omitempty" xml:"severity,omitempty"`
}

func (s UpdateReviewChecklistRequestRulesItems) String() string {
	return tea.Prettify(s)
}

func (s UpdateReviewChecklistRequestRulesItems) GoString() string {
	return s.String()
}

func (s *UpdateReviewChecklistRequestRulesItems) SetCriteria(v string) *UpdateReviewChecklistRequestRulesItems {
	s.Criteria = &v
	return s
}

func (s *UpdateReviewChecklistRequestRulesItems) SetEnabled(v bool) *UpdateReviewChecklistRequestRulesItems {
	s.Enabled = &v
	return s
}

func (s *UpdateReviewChecklistRequestRulesItems) SetId(v string) *UpdateReviewChecklistRequestRulesItems {
	s.Id = &v
	return s
}

func (s *UpdateReviewChecklistRequestRulesItems) SetName(v string) *UpdateReviewChecklistRequestRulesItems {
	s.Name = &v
	return s
}

func (s *UpdateReviewChecklistRequestRulesItems) SetSeverity(v string) *UpdateReviewChecklistRequestRulesItems {
	s.Severity = &v
	return s
}

type UpdateReviewChecklistShrinkRequest struct {
	CorpId      *string `json:"corp_id,omitempty" xml:"corp_id,omitempty"`
	Name        *string `json:"name,omitempty" xml:"name,omitempty"`
	RulesShrink *string `json:"rules,omitempty" xml:"rules,omitempty"`
}

func (s UpdateReviewChecklistShrinkRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateReviewChecklistShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateReviewChecklistShrinkRequest) SetCorpId(v string) *UpdateReviewChecklistShrinkRequest {
	s.CorpId = &v
	return s
}

func (s *UpdateReviewChecklistShrinkRequest) SetName(v string) *UpdateReviewChecklistShrinkRequest {
	s.Name = &v
	return s
}

func (s *UpdateReviewChecklistShrinkRequest) SetRulesShrink(v string) *UpdateReviewChecklistShrinkRequest {
	s.RulesShrink = &v
	return s
}

type UpdateReviewChecklistResponseBody struct {
	Data *UpdateReviewChecklistResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
}

func (s UpdateReviewChecklistResponseBody) String() string {
	return tea.Prettify(s)
}

func (s UpdateReviewChecklistResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateReviewChecklistResponseBody) SetData(v *UpdateReviewChecklistResponseBodyData) *UpdateReviewChecklistResponseBody {
	s.Data = v
	return s
}

type UpdateReviewChecklistResponseBodyData struct {
	Checklist *UpdateReviewChecklistResponseBodyDataChecklist `json:"checklist,omitempty" xml:"checklist,omitempty" type:"Struct"`
}

func (s UpdateReviewChecklistResponseBodyData) String() string {
	return tea.Prettify(s)
}

func (s UpdateReviewChecklistResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateReviewChecklistResponseBodyData) SetChecklist(v *UpdateReviewChecklistResponseBodyDataChecklist) *UpdateReviewChecklistResponseBodyData {
	s.Checklist = v
	return s
}

type UpdateReviewChecklistResponseBodyDataChecklist struct {
	CreatedAt *string                                                `json:"created_at,omitempty" xml:"created_at,omitempty"`
	Id        *string                                                `json:"id,omitempty" xml:"id,omitempty"`
	Name      *string                                                `json:"name,omitempty" xml:"name,omitempty"`
	Rules     []*UpdateReviewChecklistResponseBodyDataChecklistRules `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
	UpdatedAt *string                                                `json:"updated_at,omitempty" xml:"updated_at,omitempty"`
	Version   *int64                                                 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s UpdateReviewChecklistResponseBodyDataChecklist) String() string {
	return tea.Prettify(s)
}

func (s UpdateReviewChecklistResponseBodyDataChecklist) GoString() string {
	return s.String()
}

func (s *UpdateReviewChecklistResponseBodyDataChecklist) SetCreatedAt(v string) *UpdateReviewChecklistResponseBodyDataChecklist {
	s.CreatedAt = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklist) SetId(v string) *UpdateReviewChecklistResponseBodyDataChecklist {
	s.Id = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklist) SetName(v string) *UpdateReviewChecklistResponseBodyDataChecklist {
	s.Name = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklist) SetRules(v []*UpdateReviewChecklistResponseBodyDataChecklistRules) *UpdateReviewChecklistResponseBodyDataChecklist {
	s.Rules = v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklist) SetUpdatedAt(v string) *UpdateReviewChecklistResponseBodyDataChecklist {
	s.UpdatedAt = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklist) SetVersion(v int64) *UpdateReviewChecklistResponseBodyDataChecklist {
	s.Version = &v
	return s
}

type UpdateReviewChecklistResponseBodyDataChecklistRules struct {
	Custom      *bool                                                       `json:"custom,omitempty" xml:"custom,omitempty"`
	Description *string                                                     `json:"description,omitempty" xml:"description,omitempty"`
	Id          *string                                                     `json:"id,omitempty" xml:"id,omitempty"`
	Items       []*UpdateReviewChecklistResponseBodyDataChecklistRulesItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	Name        *string                                                     `json:"name,omitempty" xml:"name,omitempty"`
	RiskLevel   *string                                                     `json:"risk_level,omitempty" xml:"risk_level,omitempty"`
	Standpoint  *string                                                     `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s UpdateReviewChecklistResponseBodyDataChecklistRules) String() string {
	return tea.Prettify(s)
}

func (s UpdateReviewChecklistResponseBodyDataChecklistRules) GoString() string {
	return s.String()
}

func (s *UpdateReviewChecklistResponseBodyDataChecklistRules) SetCustom(v bool) *UpdateReviewChecklistResponseBodyDataChecklistRules {
	s.Custom = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklistRules) SetDescription(v string) *UpdateReviewChecklistResponseBodyDataChecklistRules {
	s.Description = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklistRules) SetId(v string) *UpdateReviewChecklistResponseBodyDataChecklistRules {
	s.Id = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklistRules) SetItems(v []*UpdateReviewChecklistResponseBodyDataChecklistRulesItems) *UpdateReviewChecklistResponseBodyDataChecklistRules {
	s.Items = v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklistRules) SetName(v string) *UpdateReviewChecklistResponseBodyDataChecklistRules {
	s.Name = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklistRules) SetRiskLevel(v string) *UpdateReviewChecklistResponseBodyDataChecklistRules {
	s.RiskLevel = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklistRules) SetStandpoint(v string) *UpdateReviewChecklistResponseBodyDataChecklistRules {
	s.Standpoint = &v
	return s
}

type UpdateReviewChecklistResponseBodyDataChecklistRulesItems struct {
	Criteria *string `json:"criteria,omitempty" xml:"criteria,omitempty"`
	Enabled  *bool   `json:"enabled,omitempty" xml:"enabled,omitempty"`
	Id       *string `json:"id,omitempty" xml:"id,omitempty"`
	Name     *string `json:"name,omitempty" xml:"name,omitempty"`
	Severity *string `json:"severity,omitempty" xml:"severity,omitempty"`
}

func (s UpdateReviewChecklistResponseBodyDataChecklistRulesItems) String() string {
	return tea.Prettify(s)
}

func (s UpdateReviewChecklistResponseBodyDataChecklistRulesItems) GoString() string {
	return s.String()
}

func (s *UpdateReviewChecklistResponseBodyDataChecklistRulesItems) SetCriteria(v string) *UpdateReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Criteria = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklistRulesItems) SetEnabled(v bool) *UpdateReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Enabled = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklistRulesItems) SetId(v string) *UpdateReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Id = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklistRulesItems) SetName(v string) *UpdateReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Name = &v
	return s
}

func (s *UpdateReviewChecklistResponseBodyDataChecklistRulesItems) SetSeverity(v string) *UpdateReviewChecklistResponseBodyDataChecklistRulesItems {
	s.Severity = &v
	return s
}

type UpdateReviewChecklistResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateReviewChecklistResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateReviewChecklistResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateReviewChecklistResponse) GoString() string {
	return s.String()
}

func (s *UpdateReviewChecklistResponse) SetHeaders(v map[string]*string) *UpdateReviewChecklistResponse {
	s.Headers = v
	return s
}

func (s *UpdateReviewChecklistResponse) SetStatusCode(v int32) *UpdateReviewChecklistResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateReviewChecklistResponse) SetBody(v *UpdateReviewChecklistResponseBody) *UpdateReviewChecklistResponse {
	s.Body = v
	return s
}

type UploadContractReviewByUrlHeaders struct {
	CommonHeaders           map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	XAcsDingtalkAccessToken *string            `json:"x-acs-dingtalk-access-token,omitempty" xml:"x-acs-dingtalk-access-token,omitempty"`
}

func (s UploadContractReviewByUrlHeaders) String() string {
	return tea.Prettify(s)
}

func (s UploadContractReviewByUrlHeaders) GoString() string {
	return s.String()
}

func (s *UploadContractReviewByUrlHeaders) SetCommonHeaders(v map[string]*string) *UploadContractReviewByUrlHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UploadContractReviewByUrlHeaders) SetXAcsDingtalkAccessToken(v string) *UploadContractReviewByUrlHeaders {
	s.XAcsDingtalkAccessToken = &v
	return s
}

type UploadContractReviewByUrlRequest struct {
	FileUrl   *string `json:"file_url,omitempty" xml:"file_url,omitempty"`
	Filename  *string `json:"filename,omitempty" xml:"filename,omitempty"`
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
}

func (s UploadContractReviewByUrlRequest) String() string {
	return tea.Prettify(s)
}

func (s UploadContractReviewByUrlRequest) GoString() string {
	return s.String()
}

func (s *UploadContractReviewByUrlRequest) SetFileUrl(v string) *UploadContractReviewByUrlRequest {
	s.FileUrl = &v
	return s
}

func (s *UploadContractReviewByUrlRequest) SetFilename(v string) *UploadContractReviewByUrlRequest {
	s.Filename = &v
	return s
}

func (s *UploadContractReviewByUrlRequest) SetSessionId(v string) *UploadContractReviewByUrlRequest {
	s.SessionId = &v
	return s
}

type UploadContractReviewByUrlResponseBody struct {
	Data *UploadContractReviewByUrlResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
}

func (s UploadContractReviewByUrlResponseBody) String() string {
	return tea.Prettify(s)
}

func (s UploadContractReviewByUrlResponseBody) GoString() string {
	return s.String()
}

func (s *UploadContractReviewByUrlResponseBody) SetData(v *UploadContractReviewByUrlResponseBodyData) *UploadContractReviewByUrlResponseBody {
	s.Data = v
	return s
}

type UploadContractReviewByUrlResponseBodyData struct {
	OverviewSummary        *string                                               `json:"overview_summary,omitempty" xml:"overview_summary,omitempty"`
	RecommendationFallback *bool                                                 `json:"recommendation_fallback,omitempty" xml:"recommendation_fallback,omitempty"`
	Recommended            *UploadContractReviewByUrlResponseBodyDataRecommended `json:"recommended,omitempty" xml:"recommended,omitempty" type:"Struct"`
	ReviewId               *string                                               `json:"review_id,omitempty" xml:"review_id,omitempty"`
	Weboffice              *UploadContractReviewByUrlResponseBodyDataWeboffice   `json:"weboffice,omitempty" xml:"weboffice,omitempty" type:"Struct"`
}

func (s UploadContractReviewByUrlResponseBodyData) String() string {
	return tea.Prettify(s)
}

func (s UploadContractReviewByUrlResponseBodyData) GoString() string {
	return s.String()
}

func (s *UploadContractReviewByUrlResponseBodyData) SetOverviewSummary(v string) *UploadContractReviewByUrlResponseBodyData {
	s.OverviewSummary = &v
	return s
}

func (s *UploadContractReviewByUrlResponseBodyData) SetRecommendationFallback(v bool) *UploadContractReviewByUrlResponseBodyData {
	s.RecommendationFallback = &v
	return s
}

func (s *UploadContractReviewByUrlResponseBodyData) SetRecommended(v *UploadContractReviewByUrlResponseBodyDataRecommended) *UploadContractReviewByUrlResponseBodyData {
	s.Recommended = v
	return s
}

func (s *UploadContractReviewByUrlResponseBodyData) SetReviewId(v string) *UploadContractReviewByUrlResponseBodyData {
	s.ReviewId = &v
	return s
}

func (s *UploadContractReviewByUrlResponseBodyData) SetWeboffice(v *UploadContractReviewByUrlResponseBodyDataWeboffice) *UploadContractReviewByUrlResponseBodyData {
	s.Weboffice = v
	return s
}

type UploadContractReviewByUrlResponseBodyDataRecommended struct {
	ContractType *string `json:"contract_type,omitempty" xml:"contract_type,omitempty"`
	Scale        *string `json:"scale,omitempty" xml:"scale,omitempty"`
	Standpoint   *string `json:"standpoint,omitempty" xml:"standpoint,omitempty"`
}

func (s UploadContractReviewByUrlResponseBodyDataRecommended) String() string {
	return tea.Prettify(s)
}

func (s UploadContractReviewByUrlResponseBodyDataRecommended) GoString() string {
	return s.String()
}

func (s *UploadContractReviewByUrlResponseBodyDataRecommended) SetContractType(v string) *UploadContractReviewByUrlResponseBodyDataRecommended {
	s.ContractType = &v
	return s
}

func (s *UploadContractReviewByUrlResponseBodyDataRecommended) SetScale(v string) *UploadContractReviewByUrlResponseBodyDataRecommended {
	s.Scale = &v
	return s
}

func (s *UploadContractReviewByUrlResponseBodyDataRecommended) SetStandpoint(v string) *UploadContractReviewByUrlResponseBodyDataRecommended {
	s.Standpoint = &v
	return s
}

type UploadContractReviewByUrlResponseBodyDataWeboffice struct {
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s UploadContractReviewByUrlResponseBodyDataWeboffice) String() string {
	return tea.Prettify(s)
}

func (s UploadContractReviewByUrlResponseBodyDataWeboffice) GoString() string {
	return s.String()
}

func (s *UploadContractReviewByUrlResponseBodyDataWeboffice) SetUrl(v string) *UploadContractReviewByUrlResponseBodyDataWeboffice {
	s.Url = &v
	return s
}

type UploadContractReviewByUrlResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UploadContractReviewByUrlResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UploadContractReviewByUrlResponse) String() string {
	return tea.Prettify(s)
}

func (s UploadContractReviewByUrlResponse) GoString() string {
	return s.String()
}

func (s *UploadContractReviewByUrlResponse) SetHeaders(v map[string]*string) *UploadContractReviewByUrlResponse {
	s.Headers = v
	return s
}

func (s *UploadContractReviewByUrlResponse) SetStatusCode(v int32) *UploadContractReviewByUrlResponse {
	s.StatusCode = &v
	return s
}

func (s *UploadContractReviewByUrlResponse) SetBody(v *UploadContractReviewByUrlResponseBody) *UploadContractReviewByUrlResponse {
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
// 相对方交易风险分析
//
// @param request - AnalyzeSubjectTransactionRiskRequest
//
// @param headers - AnalyzeSubjectTransactionRiskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AnalyzeSubjectTransactionRiskResponse
func (client *Client) AnalyzeSubjectTransactionRiskWithOptions(request *AnalyzeSubjectTransactionRiskRequest, headers *AnalyzeSubjectTransactionRiskHeaders, runtime *util.RuntimeOptions) (_result *AnalyzeSubjectTransactionRiskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ContractId)) {
		query["contractId"] = request.ContractId
	}

	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		query["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.HistoryEndTime)) {
		query["historyEndTime"] = request.HistoryEndTime
	}

	if !tea.BoolValue(util.IsUnset(request.HistoryStartTime)) {
		query["historyStartTime"] = request.HistoryStartTime
	}

	if !tea.BoolValue(util.IsUnset(request.StaffId)) {
		query["staffId"] = request.StaffId
	}

	if !tea.BoolValue(util.IsUnset(request.SubjectUniqueCode)) {
		query["subjectUniqueCode"] = request.SubjectUniqueCode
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
		Action:      tea.String("AnalyzeSubjectTransactionRisk"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/subjects/transaction-risks/analyze"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &AnalyzeSubjectTransactionRiskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 相对方交易风险分析
//
// @param request - AnalyzeSubjectTransactionRiskRequest
//
// @return AnalyzeSubjectTransactionRiskResponse
func (client *Client) AnalyzeSubjectTransactionRisk(request *AnalyzeSubjectTransactionRiskRequest) (_result *AnalyzeSubjectTransactionRiskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &AnalyzeSubjectTransactionRiskHeaders{}
	_result = &AnalyzeSubjectTransactionRiskResponse{}
	_body, _err := client.AnalyzeSubjectTransactionRiskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 异步发起合同解析
//
// @param request - AsyncCreateContractAnalysisRequest
//
// @param headers - AsyncCreateContractAnalysisHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AsyncCreateContractAnalysisResponse
func (client *Client) AsyncCreateContractAnalysisWithOptions(request *AsyncCreateContractAnalysisRequest, headers *AsyncCreateContractAnalysisHeaders, runtime *util.RuntimeOptions) (_result *AsyncCreateContractAnalysisResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.FileInfo)) {
		body["fileInfo"] = request.FileInfo
	}

	if !tea.BoolValue(util.IsUnset(request.OriginatorUserId)) {
		body["originatorUserId"] = request.OriginatorUserId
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
		Action:      tea.String("AsyncCreateContractAnalysis"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/review/asyncCreateContractAnalysis"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &AsyncCreateContractAnalysisResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 异步发起合同解析
//
// @param request - AsyncCreateContractAnalysisRequest
//
// @return AsyncCreateContractAnalysisResponse
func (client *Client) AsyncCreateContractAnalysis(request *AsyncCreateContractAnalysisRequest) (_result *AsyncCreateContractAnalysisResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &AsyncCreateContractAnalysisHeaders{}
	_result = &AsyncCreateContractAnalysisResponse{}
	_body, _err := client.AsyncCreateContractAnalysisWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 智能法务取消合同审查
//
// @param request - CancelContractReviewRequest
//
// @param headers - CancelContractReviewHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelContractReviewResponse
func (client *Client) CancelContractReviewWithOptions(request *CancelContractReviewRequest, headers *CancelContractReviewHeaders, runtime *util.RuntimeOptions) (_result *CancelContractReviewResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ReviewType)) {
		body["reviewType"] = request.ReviewType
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
		Action:      tea.String("CancelContractReview"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/review/cancel"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CancelContractReviewResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 智能法务取消合同审查
//
// @param request - CancelContractReviewRequest
//
// @return CancelContractReviewResponse
func (client *Client) CancelContractReview(request *CancelContractReviewRequest) (_result *CancelContractReviewResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CancelContractReviewHeaders{}
	_result = &CancelContractReviewResponse{}
	_body, _err := client.CancelContractReviewWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 取消审查工单接口
//
// @param request - CancelReviewOrderRequest
//
// @param headers - CancelReviewOrderHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelReviewOrderResponse
func (client *Client) CancelReviewOrderWithOptions(request *CancelReviewOrderRequest, headers *CancelReviewOrderHeaders, runtime *util.RuntimeOptions) (_result *CancelReviewOrderResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.EndFiles)) {
		body["endFiles"] = request.EndFiles
	}

	if !tea.BoolValue(util.IsUnset(request.Extension)) {
		body["extension"] = request.Extension
	}

	if !tea.BoolValue(util.IsUnset(request.OrderId)) {
		body["orderId"] = request.OrderId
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
		Action:      tea.String("CancelReviewOrder"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/reviews/cancel"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CancelReviewOrderResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 取消审查工单接口
//
// @param request - CancelReviewOrderRequest
//
// @return CancelReviewOrderResponse
func (client *Client) CancelReviewOrder(request *CancelReviewOrderRequest) (_result *CancelReviewOrderResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CancelReviewOrderHeaders{}
	_result = &CancelReviewOrderResponse{}
	_body, _err := client.CancelReviewOrderWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询esign文件是否正常
//
// @param request - CheckEsignFileRequest
//
// @param headers - CheckEsignFileHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckEsignFileResponse
func (client *Client) CheckEsignFileWithOptions(request *CheckEsignFileRequest, headers *CheckEsignFileHeaders, runtime *util.RuntimeOptions) (_result *CheckEsignFileResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.FileId)) {
		body["fileId"] = request.FileId
	}

	if !tea.BoolValue(util.IsUnset(request.SpaceId)) {
		body["spaceId"] = request.SpaceId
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
		Action:      tea.String("CheckEsignFile"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/esignFiles/check"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CheckEsignFileResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询esign文件是否正常
//
// @param request - CheckEsignFileRequest
//
// @return CheckEsignFileResponse
func (client *Client) CheckEsignFile(request *CheckEsignFileRequest) (_result *CheckEsignFileResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CheckEsignFileHeaders{}
	_result = &CheckEsignFileResponse{}
	_body, _err := client.CheckEsignFileWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 确认发起合同审查
//
// @param tmpReq - ConfirmContractReviewRequest
//
// @param headers - ConfirmContractReviewHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConfirmContractReviewResponse
func (client *Client) ConfirmContractReviewWithOptions(tmpReq *ConfirmContractReviewRequest, headers *ConfirmContractReviewHeaders, runtime *util.RuntimeOptions) (_result *ConfirmContractReviewResponse, _err error) {
	_err = util.ValidateModel(tmpReq)
	if _err != nil {
		return _result, _err
	}
	request := &ConfirmContractReviewShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !tea.BoolValue(util.IsUnset(tmpReq.CustomRules)) {
		request.CustomRulesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CustomRules, tea.String("custom_rules"), tea.String("json"))
	}

	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Action)) {
		body["action"] = request.Action
	}

	if !tea.BoolValue(util.IsUnset(request.ChecklistId)) {
		body["checklist_id"] = request.ChecklistId
	}

	if !tea.BoolValue(util.IsUnset(request.ContractType)) {
		body["contract_type"] = request.ContractType
	}

	if !tea.BoolValue(util.IsUnset(request.CustomRulesShrink)) {
		body["custom_rules"] = request.CustomRulesShrink
	}

	if !tea.BoolValue(util.IsUnset(request.ReviewId)) {
		body["review_id"] = request.ReviewId
	}

	if !tea.BoolValue(util.IsUnset(request.Scale)) {
		body["scale"] = request.Scale
	}

	if !tea.BoolValue(util.IsUnset(request.SessionId)) {
		body["session_id"] = request.SessionId
	}

	if !tea.BoolValue(util.IsUnset(request.Standpoint)) {
		body["standpoint"] = request.Standpoint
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
		Action:      tea.String("ConfirmContractReview"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/api/review/confirm"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ConfirmContractReviewResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 确认发起合同审查
//
// @param request - ConfirmContractReviewRequest
//
// @return ConfirmContractReviewResponse
func (client *Client) ConfirmContractReview(request *ConfirmContractReviewRequest) (_result *ConfirmContractReviewResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ConfirmContractReviewHeaders{}
	_result = &ConfirmContractReviewResponse{}
	_body, _err := client.ConfirmContractReviewWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// ai合同审查结果回调
//
// @param request - ContractAiReviewResultNotifyRequest
//
// @param headers - ContractAiReviewResultNotifyHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ContractAiReviewResultNotifyResponse
func (client *Client) ContractAiReviewResultNotifyWithOptions(request *ContractAiReviewResultNotifyRequest, headers *ContractAiReviewResultNotifyHeaders, runtime *util.RuntimeOptions) (_result *ContractAiReviewResultNotifyResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Annotations)) {
		body["annotations"] = request.Annotations
	}

	if !tea.BoolValue(util.IsUnset(request.ContractAiReviewCorpId)) {
		body["contractAiReviewCorpId"] = request.ContractAiReviewCorpId
	}

	if !tea.BoolValue(util.IsUnset(request.ContractAiReviewId)) {
		body["contractAiReviewId"] = request.ContractAiReviewId
	}

	if !tea.BoolValue(util.IsUnset(request.ErrorCode)) {
		body["errorCode"] = request.ErrorCode
	}

	if !tea.BoolValue(util.IsUnset(request.ErrorMsg)) {
		body["errorMsg"] = request.ErrorMsg
	}

	if !tea.BoolValue(util.IsUnset(request.Extension)) {
		body["extension"] = request.Extension
	}

	if !tea.BoolValue(util.IsUnset(request.Success)) {
		body["success"] = request.Success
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
		Action:      tea.String("ContractAiReviewResultNotify"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/aiReviews/results/notify"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ContractAiReviewResultNotifyResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// ai合同审查结果回调
//
// @param request - ContractAiReviewResultNotifyRequest
//
// @return ContractAiReviewResultNotifyResponse
func (client *Client) ContractAiReviewResultNotify(request *ContractAiReviewResultNotifyRequest) (_result *ContractAiReviewResultNotifyResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ContractAiReviewResultNotifyHeaders{}
	_result = &ContractAiReviewResultNotifyResponse{}
	_body, _err := client.ContractAiReviewResultNotifyWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 合同权益核销
//
// @param request - ContractBenefitConsumeRequest
//
// @param headers - ContractBenefitConsumeHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ContractBenefitConsumeResponse
func (client *Client) ContractBenefitConsumeWithOptions(request *ContractBenefitConsumeRequest, headers *ContractBenefitConsumeHeaders, runtime *util.RuntimeOptions) (_result *ContractBenefitConsumeResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.BenefitPoint)) {
		body["benefitPoint"] = request.BenefitPoint
	}

	if !tea.BoolValue(util.IsUnset(request.BizRequestId)) {
		body["bizRequestId"] = request.BizRequestId
	}

	if !tea.BoolValue(util.IsUnset(request.ConsumeQuota)) {
		body["consumeQuota"] = request.ConsumeQuota
	}

	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.ExtParams)) {
		body["extParams"] = request.ExtParams
	}

	if !tea.BoolValue(util.IsUnset(request.IsvCorpId)) {
		body["isvCorpId"] = request.IsvCorpId
	}

	if !tea.BoolValue(util.IsUnset(request.OptUnionId)) {
		body["optUnionId"] = request.OptUnionId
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
		Action:      tea.String("ContractBenefitConsume"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/benefits/consume"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ContractBenefitConsumeResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 合同权益核销
//
// @param request - ContractBenefitConsumeRequest
//
// @return ContractBenefitConsumeResponse
func (client *Client) ContractBenefitConsume(request *ContractBenefitConsumeRequest) (_result *ContractBenefitConsumeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ContractBenefitConsumeHeaders{}
	_result = &ContractBenefitConsumeResponse{}
	_body, _err := client.ContractBenefitConsumeWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 在审查清单里创建自定义规则
//
// @param tmpReq - CreateChecklistRuleRequest
//
// @param headers - CreateChecklistRuleHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateChecklistRuleResponse
func (client *Client) CreateChecklistRuleWithOptions(checklistId *string, tmpReq *CreateChecklistRuleRequest, headers *CreateChecklistRuleHeaders, runtime *util.RuntimeOptions) (_result *CreateChecklistRuleResponse, _err error) {
	_err = util.ValidateModel(tmpReq)
	if _err != nil {
		return _result, _err
	}
	request := &CreateChecklistRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !tea.BoolValue(util.IsUnset(tmpReq.Items)) {
		request.ItemsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Items, tea.String("items"), tea.String("json"))
	}

	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ContractType)) {
		body["contract_type"] = request.ContractType
	}

	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corp_id"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.Description)) {
		body["description"] = request.Description
	}

	if !tea.BoolValue(util.IsUnset(request.ItemsShrink)) {
		body["items"] = request.ItemsShrink
	}

	if !tea.BoolValue(util.IsUnset(request.Name)) {
		body["name"] = request.Name
	}

	if !tea.BoolValue(util.IsUnset(request.RiskLevel)) {
		body["risk_level"] = request.RiskLevel
	}

	if !tea.BoolValue(util.IsUnset(request.Standpoint)) {
		body["standpoint"] = request.Standpoint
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
		Action:      tea.String("CreateChecklistRule"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/api/review-rules/checklists/" + tea.StringValue(checklistId) + "/rules"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateChecklistRuleResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 在审查清单里创建自定义规则
//
// @param request - CreateChecklistRuleRequest
//
// @return CreateChecklistRuleResponse
func (client *Client) CreateChecklistRule(checklistId *string, request *CreateChecklistRuleRequest) (_result *CreateChecklistRuleResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateChecklistRuleHeaders{}
	_result = &CreateChecklistRuleResponse{}
	_body, _err := client.CreateChecklistRuleWithOptions(checklistId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建合同比对任务
//
// @param request - CreateContractAppsCompareTaskRequest
//
// @param headers - CreateContractAppsCompareTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateContractAppsCompareTaskResponse
func (client *Client) CreateContractAppsCompareTaskWithOptions(request *CreateContractAppsCompareTaskRequest, headers *CreateContractAppsCompareTaskHeaders, runtime *util.RuntimeOptions) (_result *CreateContractAppsCompareTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ComparativeFile)) {
		body["comparativeFile"] = request.ComparativeFile
	}

	if !tea.BoolValue(util.IsUnset(request.ComparativeFileDownloadUrl)) {
		body["comparativeFileDownloadUrl"] = request.ComparativeFileDownloadUrl
	}

	if !tea.BoolValue(util.IsUnset(request.ComparativeFileName)) {
		body["comparativeFileName"] = request.ComparativeFileName
	}

	if !tea.BoolValue(util.IsUnset(request.FileSource)) {
		body["fileSource"] = request.FileSource
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.StandardFile)) {
		body["standardFile"] = request.StandardFile
	}

	if !tea.BoolValue(util.IsUnset(request.StandardFileDownloadUrl)) {
		body["standardFileDownloadUrl"] = request.StandardFileDownloadUrl
	}

	if !tea.BoolValue(util.IsUnset(request.StandardFileName)) {
		body["standardFileName"] = request.StandardFileName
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
		Action:      tea.String("CreateContractAppsCompareTask"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/apps/comparisonTasks"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateContractAppsCompareTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建合同比对任务
//
// @param request - CreateContractAppsCompareTaskRequest
//
// @return CreateContractAppsCompareTaskResponse
func (client *Client) CreateContractAppsCompareTask(request *CreateContractAppsCompareTaskRequest) (_result *CreateContractAppsCompareTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateContractAppsCompareTaskHeaders{}
	_result = &CreateContractAppsCompareTaskResponse{}
	_body, _err := client.CreateContractAppsCompareTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建合同提取任务
//
// @param request - CreateContractAppsExtractTaskRequest
//
// @param headers - CreateContractAppsExtractTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateContractAppsExtractTaskResponse
func (client *Client) CreateContractAppsExtractTaskWithOptions(request *CreateContractAppsExtractTaskRequest, headers *CreateContractAppsExtractTaskHeaders, runtime *util.RuntimeOptions) (_result *CreateContractAppsExtractTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ContractFile)) {
		body["contractFile"] = request.ContractFile
	}

	if !tea.BoolValue(util.IsUnset(request.ContractFileDownloadUrl)) {
		body["contractFileDownloadUrl"] = request.ContractFileDownloadUrl
	}

	if !tea.BoolValue(util.IsUnset(request.ContractFileName)) {
		body["contractFileName"] = request.ContractFileName
	}

	if !tea.BoolValue(util.IsUnset(request.ExtractKeys)) {
		body["extractKeys"] = request.ExtractKeys
	}

	if !tea.BoolValue(util.IsUnset(request.FileSource)) {
		body["fileSource"] = request.FileSource
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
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
		Action:      tea.String("CreateContractAppsExtractTask"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/apps/extractTasks"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateContractAppsExtractTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建合同提取任务
//
// @param request - CreateContractAppsExtractTaskRequest
//
// @return CreateContractAppsExtractTaskResponse
func (client *Client) CreateContractAppsExtractTask(request *CreateContractAppsExtractTaskRequest) (_result *CreateContractAppsExtractTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateContractAppsExtractTaskHeaders{}
	_result = &CreateContractAppsExtractTaskResponse{}
	_body, _err := client.CreateContractAppsExtractTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建合同审查任务
//
// @param request - CreateContractAppsReviewTaskRequest
//
// @param headers - CreateContractAppsReviewTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateContractAppsReviewTaskResponse
func (client *Client) CreateContractAppsReviewTaskWithOptions(request *CreateContractAppsReviewTaskRequest, headers *CreateContractAppsReviewTaskHeaders, runtime *util.RuntimeOptions) (_result *CreateContractAppsReviewTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ContractFile)) {
		body["contractFile"] = request.ContractFile
	}

	if !tea.BoolValue(util.IsUnset(request.ContractFileDownloadUrl)) {
		body["contractFileDownloadUrl"] = request.ContractFileDownloadUrl
	}

	if !tea.BoolValue(util.IsUnset(request.ContractFileName)) {
		body["contractFileName"] = request.ContractFileName
	}

	if !tea.BoolValue(util.IsUnset(request.FileSource)) {
		body["fileSource"] = request.FileSource
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.ReviewCustomRules)) {
		body["reviewCustomRules"] = request.ReviewCustomRules
	}

	if !tea.BoolValue(util.IsUnset(request.RuleType)) {
		body["ruleType"] = request.RuleType
	}

	if !tea.BoolValue(util.IsUnset(request.Standpoint)) {
		body["standpoint"] = request.Standpoint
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
		Action:      tea.String("CreateContractAppsReviewTask"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/apps/reviewTasks"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateContractAppsReviewTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建合同审查任务
//
// @param request - CreateContractAppsReviewTaskRequest
//
// @return CreateContractAppsReviewTaskResponse
func (client *Client) CreateContractAppsReviewTask(request *CreateContractAppsReviewTaskRequest) (_result *CreateContractAppsReviewTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateContractAppsReviewTaskHeaders{}
	_result = &CreateContractAppsReviewTaskResponse{}
	_body, _err := client.CreateContractAppsReviewTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建合同条款抽取任务
//
// @param request - CreateContractAppsTermsExtractEaskRequest
//
// @param headers - CreateContractAppsTermsExtractEaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateContractAppsTermsExtractEaskResponse
func (client *Client) CreateContractAppsTermsExtractEaskWithOptions(request *CreateContractAppsTermsExtractEaskRequest, headers *CreateContractAppsTermsExtractEaskHeaders, runtime *util.RuntimeOptions) (_result *CreateContractAppsTermsExtractEaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ContractFile)) {
		body["contractFile"] = request.ContractFile
	}

	if !tea.BoolValue(util.IsUnset(request.ContractFileDownloadUrl)) {
		body["contractFileDownloadUrl"] = request.ContractFileDownloadUrl
	}

	if !tea.BoolValue(util.IsUnset(request.ContractFileName)) {
		body["contractFileName"] = request.ContractFileName
	}

	if !tea.BoolValue(util.IsUnset(request.ExtractRules)) {
		body["extractRules"] = request.ExtractRules
	}

	if !tea.BoolValue(util.IsUnset(request.FileSource)) {
		body["fileSource"] = request.FileSource
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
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
		Action:      tea.String("CreateContractAppsTermsExtractEask"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/apps/termsExtractTasks"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateContractAppsTermsExtractEaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建合同条款抽取任务
//
// @param request - CreateContractAppsTermsExtractEaskRequest
//
// @return CreateContractAppsTermsExtractEaskResponse
func (client *Client) CreateContractAppsTermsExtractEask(request *CreateContractAppsTermsExtractEaskRequest) (_result *CreateContractAppsTermsExtractEaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateContractAppsTermsExtractEaskHeaders{}
	_result = &CreateContractAppsTermsExtractEaskResponse{}
	_body, _err := client.CreateContractAppsTermsExtractEaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建合同比对任务
//
// @param request - CreateContractCompareTaskRequest
//
// @param headers - CreateContractCompareTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateContractCompareTaskResponse
func (client *Client) CreateContractCompareTaskWithOptions(request *CreateContractCompareTaskRequest, headers *CreateContractCompareTaskHeaders, runtime *util.RuntimeOptions) (_result *CreateContractCompareTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ComparativeFile)) {
		body["comparativeFile"] = request.ComparativeFile
	}

	if !tea.BoolValue(util.IsUnset(request.ComparativeFileDownloadUrl)) {
		body["comparativeFileDownloadUrl"] = request.ComparativeFileDownloadUrl
	}

	if !tea.BoolValue(util.IsUnset(request.ComparativeFileName)) {
		body["comparativeFileName"] = request.ComparativeFileName
	}

	if !tea.BoolValue(util.IsUnset(request.FileSource)) {
		body["fileSource"] = request.FileSource
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.StandardFile)) {
		body["standardFile"] = request.StandardFile
	}

	if !tea.BoolValue(util.IsUnset(request.StandardFileDownloadUrl)) {
		body["standardFileDownloadUrl"] = request.StandardFileDownloadUrl
	}

	if !tea.BoolValue(util.IsUnset(request.StandardFileName)) {
		body["standardFileName"] = request.StandardFileName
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
		Action:      tea.String("CreateContractCompareTask"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/comparisonTasks"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateContractCompareTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建合同比对任务
//
// @param request - CreateContractCompareTaskRequest
//
// @return CreateContractCompareTaskResponse
func (client *Client) CreateContractCompareTask(request *CreateContractCompareTaskRequest) (_result *CreateContractCompareTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateContractCompareTaskHeaders{}
	_result = &CreateContractCompareTaskResponse{}
	_body, _err := client.CreateContractCompareTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建合同提取任务
//
// @param request - CreateContractExtractTaskRequest
//
// @param headers - CreateContractExtractTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateContractExtractTaskResponse
func (client *Client) CreateContractExtractTaskWithOptions(request *CreateContractExtractTaskRequest, headers *CreateContractExtractTaskHeaders, runtime *util.RuntimeOptions) (_result *CreateContractExtractTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ContractFile)) {
		body["contractFile"] = request.ContractFile
	}

	if !tea.BoolValue(util.IsUnset(request.ContractFileDownloadUrl)) {
		body["contractFileDownloadUrl"] = request.ContractFileDownloadUrl
	}

	if !tea.BoolValue(util.IsUnset(request.ContractFileName)) {
		body["contractFileName"] = request.ContractFileName
	}

	if !tea.BoolValue(util.IsUnset(request.ExtractKeys)) {
		body["extractKeys"] = request.ExtractKeys
	}

	if !tea.BoolValue(util.IsUnset(request.FileSource)) {
		body["fileSource"] = request.FileSource
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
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
		Action:      tea.String("CreateContractExtractTask"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/extractTasks"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateContractExtractTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建合同提取任务
//
// @param request - CreateContractExtractTaskRequest
//
// @return CreateContractExtractTaskResponse
func (client *Client) CreateContractExtractTask(request *CreateContractExtractTaskRequest) (_result *CreateContractExtractTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateContractExtractTaskHeaders{}
	_result = &CreateContractExtractTaskResponse{}
	_body, _err := client.CreateContractExtractTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 智能法务发起合同审查
//
// @param request - CreateContractReviewRequest
//
// @param headers - CreateContractReviewHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateContractReviewResponse
func (client *Client) CreateContractReviewWithOptions(request *CreateContractReviewRequest, headers *CreateContractReviewHeaders, runtime *util.RuntimeOptions) (_result *CreateContractReviewResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CompanyList)) {
		body["companyList"] = request.CompanyList
	}

	if !tea.BoolValue(util.IsUnset(request.CustomReviewRules)) {
		body["customReviewRules"] = request.CustomReviewRules
	}

	if !tea.BoolValue(util.IsUnset(request.FileInfo)) {
		body["fileInfo"] = request.FileInfo
	}

	if !tea.BoolValue(util.IsUnset(request.OriginatorUserId)) {
		body["originatorUserId"] = request.OriginatorUserId
	}

	if !tea.BoolValue(util.IsUnset(request.ReviewPosition)) {
		body["reviewPosition"] = request.ReviewPosition
	}

	if !tea.BoolValue(util.IsUnset(request.ReviewResultType)) {
		body["reviewResultType"] = request.ReviewResultType
	}

	if !tea.BoolValue(util.IsUnset(request.ReviewType)) {
		body["reviewType"] = request.ReviewType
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
		Action:      tea.String("CreateContractReview"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/review/create"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateContractReviewResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 智能法务发起合同审查
//
// @param request - CreateContractReviewRequest
//
// @return CreateContractReviewResponse
func (client *Client) CreateContractReview(request *CreateContractReviewRequest) (_result *CreateContractReviewResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateContractReviewHeaders{}
	_result = &CreateContractReviewResponse{}
	_body, _err := client.CreateContractReviewWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建合同审查任务
//
// @param request - CreateContractReviewTaskRequest
//
// @param headers - CreateContractReviewTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateContractReviewTaskResponse
func (client *Client) CreateContractReviewTaskWithOptions(request *CreateContractReviewTaskRequest, headers *CreateContractReviewTaskHeaders, runtime *util.RuntimeOptions) (_result *CreateContractReviewTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ContractFile)) {
		body["contractFile"] = request.ContractFile
	}

	if !tea.BoolValue(util.IsUnset(request.ContractFileDownloadUrl)) {
		body["contractFileDownloadUrl"] = request.ContractFileDownloadUrl
	}

	if !tea.BoolValue(util.IsUnset(request.ContractFileName)) {
		body["contractFileName"] = request.ContractFileName
	}

	if !tea.BoolValue(util.IsUnset(request.FileSource)) {
		body["fileSource"] = request.FileSource
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.ReviewCustomRules)) {
		body["reviewCustomRules"] = request.ReviewCustomRules
	}

	if !tea.BoolValue(util.IsUnset(request.RuleType)) {
		body["ruleType"] = request.RuleType
	}

	if !tea.BoolValue(util.IsUnset(request.Standpoint)) {
		body["standpoint"] = request.Standpoint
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
		Action:      tea.String("CreateContractReviewTask"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/reviewTasks"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateContractReviewTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建合同审查任务
//
// @param request - CreateContractReviewTaskRequest
//
// @return CreateContractReviewTaskResponse
func (client *Client) CreateContractReviewTask(request *CreateContractReviewTaskRequest) (_result *CreateContractReviewTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateContractReviewTaskHeaders{}
	_result = &CreateContractReviewTaskResponse{}
	_body, _err := client.CreateContractReviewTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建自定义审查清单
//
// @param tmpReq - CreateReviewChecklistRequest
//
// @param headers - CreateReviewChecklistHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateReviewChecklistResponse
func (client *Client) CreateReviewChecklistWithOptions(tmpReq *CreateReviewChecklistRequest, headers *CreateReviewChecklistHeaders, runtime *util.RuntimeOptions) (_result *CreateReviewChecklistResponse, _err error) {
	_err = util.ValidateModel(tmpReq)
	if _err != nil {
		return _result, _err
	}
	request := &CreateReviewChecklistShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !tea.BoolValue(util.IsUnset(tmpReq.Rules)) {
		request.RulesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Rules, tea.String("rules"), tea.String("json"))
	}

	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corp_id"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.Name)) {
		body["name"] = request.Name
	}

	if !tea.BoolValue(util.IsUnset(request.RulesShrink)) {
		body["rules"] = request.RulesShrink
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
		Action:      tea.String("CreateReviewChecklist"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/api/review-rules/checklists"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateReviewChecklistResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建自定义审查清单
//
// @param request - CreateReviewChecklistRequest
//
// @return CreateReviewChecklistResponse
func (client *Client) CreateReviewChecklist(request *CreateReviewChecklistRequest) (_result *CreateReviewChecklistResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateReviewChecklistHeaders{}
	_result = &CreateReviewChecklistResponse{}
	_body, _err := client.CreateReviewChecklistWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建签署流程
//
// @param request - CreateSignFlowRequest
//
// @param headers - CreateSignFlowHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSignFlowResponse
func (client *Client) CreateSignFlowWithOptions(request *CreateSignFlowRequest, headers *CreateSignFlowHeaders, runtime *util.RuntimeOptions) (_result *CreateSignFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.BizFlowId)) {
		body["bizFlowId"] = request.BizFlowId
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.SignDocs)) {
		body["signDocs"] = request.SignDocs
	}

	if !tea.BoolValue(util.IsUnset(request.SignFlowConfig)) {
		body["signFlowConfig"] = request.SignFlowConfig
	}

	if !tea.BoolValue(util.IsUnset(request.SignFlowInitiator)) {
		body["signFlowInitiator"] = request.SignFlowInitiator
	}

	if !tea.BoolValue(util.IsUnset(request.Signers)) {
		body["signers"] = request.Signers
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
		Action:      tea.String("CreateSignFlow"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/dingEsign/signFlow"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateSignFlowResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建签署流程
//
// @param request - CreateSignFlowRequest
//
// @return CreateSignFlowResponse
func (client *Client) CreateSignFlow(request *CreateSignFlowRequest) (_result *CreateSignFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateSignFlowHeaders{}
	_result = &CreateSignFlowResponse{}
	_body, _err := client.CreateSignFlowWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 模版合成文件任务创建接口
//
// @param request - CreateTemplateProcessTaskRequest
//
// @param headers - CreateTemplateProcessTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTemplateProcessTaskResponse
func (client *Client) CreateTemplateProcessTaskWithOptions(request *CreateTemplateProcessTaskRequest, headers *CreateTemplateProcessTaskHeaders, runtime *util.RuntimeOptions) (_result *CreateTemplateProcessTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.FillData)) {
		body["fillData"] = request.FillData
	}

	if !tea.BoolValue(util.IsUnset(request.FormId)) {
		body["formId"] = request.FormId
	}

	if !tea.BoolValue(util.IsUnset(request.Mode)) {
		body["mode"] = request.Mode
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
		Action:      tea.String("CreateTemplateProcessTask"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/template/file/createTask"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateTemplateProcessTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 模版合成文件任务创建接口
//
// @param request - CreateTemplateProcessTaskRequest
//
// @return CreateTemplateProcessTaskResponse
func (client *Client) CreateTemplateProcessTask(request *CreateTemplateProcessTaskRequest) (_result *CreateTemplateProcessTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateTemplateProcessTaskHeaders{}
	_result = &CreateTemplateProcessTaskResponse{}
	_body, _err := client.CreateTemplateProcessTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 通过模板发起电子签署流程
//
// @param request - CreateTemplateSignFlowRequest
//
// @param headers - CreateTemplateSignFlowHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTemplateSignFlowResponse
func (client *Client) CreateTemplateSignFlowWithOptions(request *CreateTemplateSignFlowRequest, headers *CreateTemplateSignFlowHeaders, runtime *util.RuntimeOptions) (_result *CreateTemplateSignFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.BizFlowId)) {
		body["bizFlowId"] = request.BizFlowId
	}

	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.FillerAssignments)) {
		body["fillerAssignments"] = request.FillerAssignments
	}

	if !tea.BoolValue(util.IsUnset(request.PrefillData)) {
		body["prefillData"] = request.PrefillData
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.SignFlowConfig)) {
		body["signFlowConfig"] = request.SignFlowConfig
	}

	if !tea.BoolValue(util.IsUnset(request.SignFlowInitiator)) {
		body["signFlowInitiator"] = request.SignFlowInitiator
	}

	if !tea.BoolValue(util.IsUnset(request.SignerAssignments)) {
		body["signerAssignments"] = request.SignerAssignments
	}

	if !tea.BoolValue(util.IsUnset(request.TemplateId)) {
		body["templateId"] = request.TemplateId
	}

	if !tea.BoolValue(util.IsUnset(request.UserId)) {
		body["userId"] = request.UserId
	}

	if !tea.BoolValue(util.IsUnset(request.VersionId)) {
		body["versionId"] = request.VersionId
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
		Action:      tea.String("CreateTemplateSignFlow"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/dingEsign/templateSignFlow"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &CreateTemplateSignFlowResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 通过模板发起电子签署流程
//
// @param request - CreateTemplateSignFlowRequest
//
// @return CreateTemplateSignFlowResponse
func (client *Client) CreateTemplateSignFlow(request *CreateTemplateSignFlowRequest) (_result *CreateTemplateSignFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &CreateTemplateSignFlowHeaders{}
	_result = &CreateTemplateSignFlowResponse{}
	_body, _err := client.CreateTemplateSignFlowWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 删除审查清单里的自定义规则
//
// @param request - DeleteChecklistRuleRequest
//
// @param headers - DeleteChecklistRuleHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteChecklistRuleResponse
func (client *Client) DeleteChecklistRuleWithOptions(ruleId *string, checklistId *string, request *DeleteChecklistRuleRequest, headers *DeleteChecklistRuleHeaders, runtime *util.RuntimeOptions) (_result *DeleteChecklistRuleResponse, _err error) {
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
		Action:      tea.String("DeleteChecklistRule"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/api/review-rules/checklists/" + tea.StringValue(checklistId) + "/rules/" + tea.StringValue(ruleId)),
		Method:      tea.String("DELETE"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &DeleteChecklistRuleResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 删除审查清单里的自定义规则
//
// @param request - DeleteChecklistRuleRequest
//
// @return DeleteChecklistRuleResponse
func (client *Client) DeleteChecklistRule(ruleId *string, checklistId *string, request *DeleteChecklistRuleRequest) (_result *DeleteChecklistRuleResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &DeleteChecklistRuleHeaders{}
	_result = &DeleteChecklistRuleResponse{}
	_body, _err := client.DeleteChecklistRuleWithOptions(ruleId, checklistId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 删除自定义审查清单
//
// @param request - DeleteReviewChecklistRequest
//
// @param headers - DeleteReviewChecklistHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteReviewChecklistResponse
func (client *Client) DeleteReviewChecklistWithOptions(checklistId *string, request *DeleteReviewChecklistRequest, headers *DeleteReviewChecklistHeaders, runtime *util.RuntimeOptions) (_result *DeleteReviewChecklistResponse, _err error) {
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
		Action:      tea.String("DeleteReviewChecklist"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/api/review-rules/checklists/" + tea.StringValue(checklistId)),
		Method:      tea.String("DELETE"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &DeleteReviewChecklistResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 删除自定义审查清单
//
// @param request - DeleteReviewChecklistRequest
//
// @return DeleteReviewChecklistResponse
func (client *Client) DeleteReviewChecklist(checklistId *string, request *DeleteReviewChecklistRequest) (_result *DeleteReviewChecklistResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &DeleteReviewChecklistHeaders{}
	_result = &DeleteReviewChecklistResponse{}
	_body, _err := client.DeleteReviewChecklistWithOptions(checklistId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 天谷侧查询审批单
//
// @param request - EsignQueryApprovalInfoRequest
//
// @param headers - EsignQueryApprovalInfoHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EsignQueryApprovalInfoResponse
func (client *Client) EsignQueryApprovalInfoWithOptions(request *EsignQueryApprovalInfoRequest, headers *EsignQueryApprovalInfoHeaders, runtime *util.RuntimeOptions) (_result *EsignQueryApprovalInfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.EsignFlowId)) {
		body["esignFlowId"] = request.EsignFlowId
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
		Action:      tea.String("EsignQueryApprovalInfo"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/esign/approvalInfos/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &EsignQueryApprovalInfoResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 天谷侧查询审批单
//
// @param request - EsignQueryApprovalInfoRequest
//
// @return EsignQueryApprovalInfoResponse
func (client *Client) EsignQueryApprovalInfo(request *EsignQueryApprovalInfoRequest) (_result *EsignQueryApprovalInfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &EsignQueryApprovalInfoHeaders{}
	_result = &EsignQueryApprovalInfoResponse{}
	_body, _err := client.EsignQueryApprovalInfoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 天谷侧查询授权信息接口
//
// @param request - EsignQueryGrantInfoRequest
//
// @param headers - EsignQueryGrantInfoHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EsignQueryGrantInfoResponse
func (client *Client) EsignQueryGrantInfoWithOptions(request *EsignQueryGrantInfoRequest, headers *EsignQueryGrantInfoHeaders, runtime *util.RuntimeOptions) (_result *EsignQueryGrantInfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.Extension)) {
		body["extension"] = request.Extension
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
		Action:      tea.String("EsignQueryGrantInfo"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/esign/anthInfos/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &EsignQueryGrantInfoResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 天谷侧查询授权信息接口
//
// @param request - EsignQueryGrantInfoRequest
//
// @return EsignQueryGrantInfoResponse
func (client *Client) EsignQueryGrantInfo(request *EsignQueryGrantInfoRequest) (_result *EsignQueryGrantInfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &EsignQueryGrantInfoHeaders{}
	_result = &EsignQueryGrantInfoResponse{}
	_body, _err := client.EsignQueryGrantInfoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 天谷侧查询获取免登信息
//
// @param request - EsignQueryIdentityByTicketRequest
//
// @param headers - EsignQueryIdentityByTicketHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EsignQueryIdentityByTicketResponse
func (client *Client) EsignQueryIdentityByTicketWithOptions(request *EsignQueryIdentityByTicketRequest, headers *EsignQueryIdentityByTicketHeaders, runtime *util.RuntimeOptions) (_result *EsignQueryIdentityByTicketResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.Extension)) {
		body["extension"] = request.Extension
	}

	if !tea.BoolValue(util.IsUnset(request.Ticket)) {
		body["ticket"] = request.Ticket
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
		Action:      tea.String("EsignQueryIdentityByTicket"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/esign/tickets/identities/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &EsignQueryIdentityByTicketResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 天谷侧查询获取免登信息
//
// @param request - EsignQueryIdentityByTicketRequest
//
// @return EsignQueryIdentityByTicketResponse
func (client *Client) EsignQueryIdentityByTicket(request *EsignQueryIdentityByTicketRequest) (_result *EsignQueryIdentityByTicketResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &EsignQueryIdentityByTicketHeaders{}
	_result = &EsignQueryIdentityByTicketResponse{}
	_body, _err := client.EsignQueryIdentityByTicketWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// e签宝电子签事件同步回传接口
//
// @param request - EsignSyncEventRequest
//
// @param headers - EsignSyncEventHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EsignSyncEventResponse
func (client *Client) EsignSyncEventWithOptions(request *EsignSyncEventRequest, headers *EsignSyncEventHeaders, runtime *util.RuntimeOptions) (_result *EsignSyncEventResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.Action)) {
		body["action"] = request.Action
	}

	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.EsignData)) {
		body["esignData"] = request.EsignData
	}

	if !tea.BoolValue(util.IsUnset(request.Extension)) {
		body["extension"] = request.Extension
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
		Action:      tea.String("EsignSyncEvent"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/esign/events/sync"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &EsignSyncEventResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// e签宝电子签事件同步回传接口
//
// @param request - EsignSyncEventRequest
//
// @return EsignSyncEventResponse
func (client *Client) EsignSyncEvent(request *EsignSyncEventRequest) (_result *EsignSyncEventResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &EsignSyncEventHeaders{}
	_result = &EsignSyncEventResponse{}
	_body, _err := client.EsignSyncEventWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 校验钉钉用户能否访问e签宝页面接口
//
// @param request - EsignUserVerifyRequest
//
// @param headers - EsignUserVerifyHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EsignUserVerifyResponse
func (client *Client) EsignUserVerifyWithOptions(request *EsignUserVerifyRequest, headers *EsignUserVerifyHeaders, runtime *util.RuntimeOptions) (_result *EsignUserVerifyResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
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
		Action:      tea.String("EsignUserVerify"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/esign/user/verify"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &EsignUserVerifyResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 校验钉钉用户能否访问e签宝页面接口
//
// @param request - EsignUserVerifyRequest
//
// @return EsignUserVerifyResponse
func (client *Client) EsignUserVerify(request *EsignUserVerifyRequest) (_result *EsignUserVerifyResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &EsignUserVerifyHeaders{}
	_result = &EsignUserVerifyResponse{}
	_body, _err := client.EsignUserVerifyWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 完成工单审查接口
//
// @param request - FinishReviewOrderRequest
//
// @param headers - FinishReviewOrderHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FinishReviewOrderResponse
func (client *Client) FinishReviewOrderWithOptions(request *FinishReviewOrderRequest, headers *FinishReviewOrderHeaders, runtime *util.RuntimeOptions) (_result *FinishReviewOrderResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.EndFiles)) {
		body["endFiles"] = request.EndFiles
	}

	if !tea.BoolValue(util.IsUnset(request.Extension)) {
		body["extension"] = request.Extension
	}

	if !tea.BoolValue(util.IsUnset(request.OrderId)) {
		body["orderId"] = request.OrderId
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
		Action:      tea.String("FinishReviewOrder"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/reviews/finish"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &FinishReviewOrderResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 完成工单审查接口
//
// @param request - FinishReviewOrderRequest
//
// @return FinishReviewOrderResponse
func (client *Client) FinishReviewOrder(request *FinishReviewOrderRequest) (_result *FinishReviewOrderResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &FinishReviewOrderHeaders{}
	_result = &FinishReviewOrderResponse{}
	_body, _err := client.FinishReviewOrderWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 异步发起合同解析结果
//
// @param request - GetAsyncCreateContractAnalysisRequest
//
// @param headers - GetAsyncCreateContractAnalysisHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAsyncCreateContractAnalysisResponse
func (client *Client) GetAsyncCreateContractAnalysisWithOptions(request *GetAsyncCreateContractAnalysisRequest, headers *GetAsyncCreateContractAnalysisHeaders, runtime *util.RuntimeOptions) (_result *GetAsyncCreateContractAnalysisResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.FileInfo)) {
		body["fileInfo"] = request.FileInfo
	}

	if !tea.BoolValue(util.IsUnset(request.OriginatorUserId)) {
		body["originatorUserId"] = request.OriginatorUserId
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
		Action:      tea.String("GetAsyncCreateContractAnalysis"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/review/getAsyncContractAnalysisResult"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetAsyncCreateContractAnalysisResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 异步发起合同解析结果
//
// @param request - GetAsyncCreateContractAnalysisRequest
//
// @return GetAsyncCreateContractAnalysisResponse
func (client *Client) GetAsyncCreateContractAnalysis(request *GetAsyncCreateContractAnalysisRequest) (_result *GetAsyncCreateContractAnalysisResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetAsyncCreateContractAnalysisHeaders{}
	_result = &GetAsyncCreateContractAnalysisResponse{}
	_body, _err := client.GetAsyncCreateContractAnalysisWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取合同解析结果
//
// @param request - GetContractAnalysisResultRequest
//
// @param headers - GetContractAnalysisResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetContractAnalysisResultResponse
func (client *Client) GetContractAnalysisResultWithOptions(request *GetContractAnalysisResultRequest, headers *GetContractAnalysisResultHeaders, runtime *util.RuntimeOptions) (_result *GetContractAnalysisResultResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.FileInfo)) {
		body["fileInfo"] = request.FileInfo
	}

	if !tea.BoolValue(util.IsUnset(request.OriginatorUserId)) {
		body["originatorUserId"] = request.OriginatorUserId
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
		Action:      tea.String("GetContractAnalysisResult"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/review/getContractAnalysisResult"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetContractAnalysisResultResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取合同解析结果
//
// @param request - GetContractAnalysisResultRequest
//
// @return GetContractAnalysisResultResponse
func (client *Client) GetContractAnalysisResult(request *GetContractAnalysisResultRequest) (_result *GetContractAnalysisResultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetContractAnalysisResultHeaders{}
	_result = &GetContractAnalysisResultResponse{}
	_body, _err := client.GetContractAnalysisResultWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 智能法务查询合同审查权益
//
// @param request - GetContractReviewBenefitRequest
//
// @param headers - GetContractReviewBenefitHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetContractReviewBenefitResponse
func (client *Client) GetContractReviewBenefitWithOptions(request *GetContractReviewBenefitRequest, headers *GetContractReviewBenefitHeaders, runtime *util.RuntimeOptions) (_result *GetContractReviewBenefitResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ReviewType)) {
		body["reviewType"] = request.ReviewType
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
		Action:      tea.String("GetContractReviewBenefit"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/review/getBenefit"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetContractReviewBenefitResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 智能法务查询合同审查权益
//
// @param request - GetContractReviewBenefitRequest
//
// @return GetContractReviewBenefitResponse
func (client *Client) GetContractReviewBenefit(request *GetContractReviewBenefitRequest) (_result *GetContractReviewBenefitResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetContractReviewBenefitHeaders{}
	_result = &GetContractReviewBenefitResponse{}
	_body, _err := client.GetContractReviewBenefitWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 智能法务查询合同审查结果
//
// @param tmpReq - GetContractReviewResultRequest
//
// @param headers - GetContractReviewResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetContractReviewResultResponse
func (client *Client) GetContractReviewResultWithOptions(tmpReq *GetContractReviewResultRequest, headers *GetContractReviewResultHeaders, runtime *util.RuntimeOptions) (_result *GetContractReviewResultResponse, _err error) {
	_err = util.ValidateModel(tmpReq)
	if _err != nil {
		return _result, _err
	}
	request := &GetContractReviewResultShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !tea.BoolValue(util.IsUnset(tmpReq.Body)) {
		request.BodyShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Body, tea.String("body"), tea.String("json"))
	}

	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.BodyShrink)) {
		query["body"] = request.BodyShrink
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
		Action:      tea.String("GetContractReviewResult"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/review/getResult"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetContractReviewResultResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 智能法务查询合同审查结果
//
// @param request - GetContractReviewResultRequest
//
// @return GetContractReviewResultResponse
func (client *Client) GetContractReviewResult(request *GetContractReviewResultRequest) (_result *GetContractReviewResultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetContractReviewResultHeaders{}
	_result = &GetContractReviewResultResponse{}
	_body, _err := client.GetContractReviewResultWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取合同的审查结果
//
// @param request - GetContractReviewResultsRequest
//
// @param headers - GetContractReviewResultsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetContractReviewResultsResponse
func (client *Client) GetContractReviewResultsWithOptions(request *GetContractReviewResultsRequest, headers *GetContractReviewResultsHeaders, runtime *util.RuntimeOptions) (_result *GetContractReviewResultsResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ReviewId)) {
		query["review_id"] = request.ReviewId
	}

	if !tea.BoolValue(util.IsUnset(request.SessionId)) {
		query["session_id"] = request.SessionId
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
		Action:      tea.String("GetContractReviewResults"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/api/review/result"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetContractReviewResultsResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取合同的审查结果
//
// @param request - GetContractReviewResultsRequest
//
// @return GetContractReviewResultsResponse
func (client *Client) GetContractReviewResults(request *GetContractReviewResultsRequest) (_result *GetContractReviewResultsResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetContractReviewResultsHeaders{}
	_result = &GetContractReviewResultsResponse{}
	_body, _err := client.GetContractReviewResultsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取合同的审查状态
//
// @param request - GetContractReviewStatusRequest
//
// @param headers - GetContractReviewStatusHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetContractReviewStatusResponse
func (client *Client) GetContractReviewStatusWithOptions(request *GetContractReviewStatusRequest, headers *GetContractReviewStatusHeaders, runtime *util.RuntimeOptions) (_result *GetContractReviewStatusResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ReviewId)) {
		query["review_id"] = request.ReviewId
	}

	if !tea.BoolValue(util.IsUnset(request.SessionId)) {
		query["session_id"] = request.SessionId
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
		Action:      tea.String("GetContractReviewStatus"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/api/review/status"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetContractReviewStatusResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取合同的审查状态
//
// @param request - GetContractReviewStatusRequest
//
// @return GetContractReviewStatusResponse
func (client *Client) GetContractReviewStatus(request *GetContractReviewStatusRequest) (_result *GetContractReviewStatusResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetContractReviewStatusHeaders{}
	_result = &GetContractReviewStatusResponse{}
	_body, _err := client.GetContractReviewStatusWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取合同主体风险结果
//
// @param request - GetContractSubjectRiskResultRequest
//
// @param headers - GetContractSubjectRiskResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetContractSubjectRiskResultResponse
func (client *Client) GetContractSubjectRiskResultWithOptions(request *GetContractSubjectRiskResultRequest, headers *GetContractSubjectRiskResultHeaders, runtime *util.RuntimeOptions) (_result *GetContractSubjectRiskResultResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ReviewType)) {
		body["reviewType"] = request.ReviewType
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
		Action:      tea.String("GetContractSubjectRiskResult"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/review/getSubjectRiskResult"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetContractSubjectRiskResultResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取合同主体风险结果
//
// @param request - GetContractSubjectRiskResultRequest
//
// @return GetContractSubjectRiskResultResponse
func (client *Client) GetContractSubjectRiskResult(request *GetContractSubjectRiskResultRequest) (_result *GetContractSubjectRiskResultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetContractSubjectRiskResultHeaders{}
	_result = &GetContractSubjectRiskResultResponse{}
	_body, _err := client.GetContractSubjectRiskResultWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取流程文件下载地址
//
// @param request - GetFileDownloadUrlRequest
//
// @param headers - GetFileDownloadUrlHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFileDownloadUrlResponse
func (client *Client) GetFileDownloadUrlWithOptions(request *GetFileDownloadUrlRequest, headers *GetFileDownloadUrlHeaders, runtime *util.RuntimeOptions) (_result *GetFileDownloadUrlResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.BizFlowId)) {
		body["bizFlowId"] = request.BizFlowId
	}

	if !tea.BoolValue(util.IsUnset(request.FileId)) {
		body["fileId"] = request.FileId
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.SignFlowId)) {
		body["signFlowId"] = request.SignFlowId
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
		Action:      tea.String("GetFileDownloadUrl"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/dingEsign/signFlow/files/downloadUrls"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetFileDownloadUrlResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取流程文件下载地址
//
// @param request - GetFileDownloadUrlRequest
//
// @return GetFileDownloadUrlResponse
func (client *Client) GetFileDownloadUrl(request *GetFileDownloadUrlRequest) (_result *GetFileDownloadUrlResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetFileDownloadUrlHeaders{}
	_result = &GetFileDownloadUrlResponse{}
	_body, _err := client.GetFileDownloadUrlWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取自定义审查清单
//
// @param request - GetReviewChecklistRequest
//
// @param headers - GetReviewChecklistHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetReviewChecklistResponse
func (client *Client) GetReviewChecklistWithOptions(checklistId *string, request *GetReviewChecklistRequest, headers *GetReviewChecklistHeaders, runtime *util.RuntimeOptions) (_result *GetReviewChecklistResponse, _err error) {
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
		Action:      tea.String("GetReviewChecklist"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/api/review-rules/checklists/" + tea.StringValue(checklistId)),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &GetReviewChecklistResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取自定义审查清单
//
// @param request - GetReviewChecklistRequest
//
// @return GetReviewChecklistResponse
func (client *Client) GetReviewChecklist(checklistId *string, request *GetReviewChecklistRequest) (_result *GetReviewChecklistResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &GetReviewChecklistHeaders{}
	_result = &GetReviewChecklistResponse{}
	_body, _err := client.GetReviewChecklistWithOptions(checklistId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 列出企业审查清单
//
// @param request - ListReviewChecklistsRequest
//
// @param headers - ListReviewChecklistsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListReviewChecklistsResponse
func (client *Client) ListReviewChecklistsWithOptions(request *ListReviewChecklistsRequest, headers *ListReviewChecklistsHeaders, runtime *util.RuntimeOptions) (_result *ListReviewChecklistsResponse, _err error) {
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
		Action:      tea.String("ListReviewChecklists"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/api/review-rules/checklists"),
		Method:      tea.String("GET"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &ListReviewChecklistsResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 列出企业审查清单
//
// @param request - ListReviewChecklistsRequest
//
// @return ListReviewChecklistsResponse
func (client *Client) ListReviewChecklists(request *ListReviewChecklistsRequest) (_result *ListReviewChecklistsResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &ListReviewChecklistsHeaders{}
	_result = &ListReviewChecklistsResponse{}
	_body, _err := client.ListReviewChecklistsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 开通电子签免费试用
//
// @param request - OpenEsignFreeTrailRequest
//
// @param headers - OpenEsignFreeTrailHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OpenEsignFreeTrailResponse
func (client *Client) OpenEsignFreeTrailWithOptions(request *OpenEsignFreeTrailRequest, headers *OpenEsignFreeTrailHeaders, runtime *util.RuntimeOptions) (_result *OpenEsignFreeTrailResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.Extension)) {
		body["extension"] = request.Extension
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
		Action:      tea.String("OpenEsignFreeTrail"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/openEsignFreeTrail"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &OpenEsignFreeTrailResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 开通电子签免费试用
//
// @param request - OpenEsignFreeTrailRequest
//
// @return OpenEsignFreeTrailResponse
func (client *Client) OpenEsignFreeTrail(request *OpenEsignFreeTrailRequest) (_result *OpenEsignFreeTrailResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &OpenEsignFreeTrailHeaders{}
	_result = &OpenEsignFreeTrailResponse{}
	_body, _err := client.OpenEsignFreeTrailWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// e签宝查询智能合同版本接口
//
// @param request - QueryAdvancedContractVersionRequest
//
// @param headers - QueryAdvancedContractVersionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryAdvancedContractVersionResponse
func (client *Client) QueryAdvancedContractVersionWithOptions(request *QueryAdvancedContractVersionRequest, headers *QueryAdvancedContractVersionHeaders, runtime *util.RuntimeOptions) (_result *QueryAdvancedContractVersionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.Extension)) {
		body["extension"] = request.Extension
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
		Action:      tea.String("QueryAdvancedContractVersion"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/versions/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryAdvancedContractVersionResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// e签宝查询智能合同版本接口
//
// @param request - QueryAdvancedContractVersionRequest
//
// @return QueryAdvancedContractVersionResponse
func (client *Client) QueryAdvancedContractVersion(request *QueryAdvancedContractVersionRequest) (_result *QueryAdvancedContractVersionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryAdvancedContractVersionHeaders{}
	_result = &QueryAdvancedContractVersionResponse{}
	_body, _err := client.QueryAdvancedContractVersionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询合同比对结果
//
// @param request - QueryContractAppsCompareResultRequest
//
// @param headers - QueryContractAppsCompareResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryContractAppsCompareResultResponse
func (client *Client) QueryContractAppsCompareResultWithOptions(request *QueryContractAppsCompareResultRequest, headers *QueryContractAppsCompareResultHeaders, runtime *util.RuntimeOptions) (_result *QueryContractAppsCompareResultResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CompareTaskId)) {
		body["compareTaskId"] = request.CompareTaskId
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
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
		Action:      tea.String("QueryContractAppsCompareResult"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/apps/comparisonResults/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryContractAppsCompareResultResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询合同比对结果
//
// @param request - QueryContractAppsCompareResultRequest
//
// @return QueryContractAppsCompareResultResponse
func (client *Client) QueryContractAppsCompareResult(request *QueryContractAppsCompareResultRequest) (_result *QueryContractAppsCompareResultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryContractAppsCompareResultHeaders{}
	_result = &QueryContractAppsCompareResultResponse{}
	_body, _err := client.QueryContractAppsCompareResultWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询合同提取结果
//
// @param request - QueryContractAppsExtractResultRequest
//
// @param headers - QueryContractAppsExtractResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryContractAppsExtractResultResponse
func (client *Client) QueryContractAppsExtractResultWithOptions(request *QueryContractAppsExtractResultRequest, headers *QueryContractAppsExtractResultHeaders, runtime *util.RuntimeOptions) (_result *QueryContractAppsExtractResultResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ExtractTaskId)) {
		body["extractTaskId"] = request.ExtractTaskId
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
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
		Action:      tea.String("QueryContractAppsExtractResult"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/apps/extractResults/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryContractAppsExtractResultResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询合同提取结果
//
// @param request - QueryContractAppsExtractResultRequest
//
// @return QueryContractAppsExtractResultResponse
func (client *Client) QueryContractAppsExtractResult(request *QueryContractAppsExtractResultRequest) (_result *QueryContractAppsExtractResultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryContractAppsExtractResultHeaders{}
	_result = &QueryContractAppsExtractResultResponse{}
	_body, _err := client.QueryContractAppsExtractResultWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询合同审查结果
//
// @param request - QueryContractAppsReviewResultRequest
//
// @param headers - QueryContractAppsReviewResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryContractAppsReviewResultResponse
func (client *Client) QueryContractAppsReviewResultWithOptions(request *QueryContractAppsReviewResultRequest, headers *QueryContractAppsReviewResultHeaders, runtime *util.RuntimeOptions) (_result *QueryContractAppsReviewResultResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.ReviewTaskId)) {
		body["reviewTaskId"] = request.ReviewTaskId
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
		Action:      tea.String("QueryContractAppsReviewResult"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/apps/reviewResults/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryContractAppsReviewResultResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询合同审查结果
//
// @param request - QueryContractAppsReviewResultRequest
//
// @return QueryContractAppsReviewResultResponse
func (client *Client) QueryContractAppsReviewResult(request *QueryContractAppsReviewResultRequest) (_result *QueryContractAppsReviewResultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryContractAppsReviewResultHeaders{}
	_result = &QueryContractAppsReviewResultResponse{}
	_body, _err := client.QueryContractAppsReviewResultWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询合同条款抽取结果
//
// @param request - QueryContractAppsTermsExtractResultRequest
//
// @param headers - QueryContractAppsTermsExtractResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryContractAppsTermsExtractResultResponse
func (client *Client) QueryContractAppsTermsExtractResultWithOptions(request *QueryContractAppsTermsExtractResultRequest, headers *QueryContractAppsTermsExtractResultHeaders, runtime *util.RuntimeOptions) (_result *QueryContractAppsTermsExtractResultResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ExtractTaskId)) {
		body["extractTaskId"] = request.ExtractTaskId
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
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
		Action:      tea.String("QueryContractAppsTermsExtractResult"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/apps/termsExtractResults/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryContractAppsTermsExtractResultResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询合同条款抽取结果
//
// @param request - QueryContractAppsTermsExtractResultRequest
//
// @return QueryContractAppsTermsExtractResultResponse
func (client *Client) QueryContractAppsTermsExtractResult(request *QueryContractAppsTermsExtractResultRequest) (_result *QueryContractAppsTermsExtractResultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryContractAppsTermsExtractResultHeaders{}
	_result = &QueryContractAppsTermsExtractResultResponse{}
	_body, _err := client.QueryContractAppsTermsExtractResultWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询合同比对任务列表
//
// @param request - QueryContractCompareListRequest
//
// @param headers - QueryContractCompareListHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryContractCompareListResponse
func (client *Client) QueryContractCompareListWithOptions(request *QueryContractCompareListRequest, headers *QueryContractCompareListHeaders, runtime *util.RuntimeOptions) (_result *QueryContractCompareListResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.EndTime)) {
		body["endTime"] = request.EndTime
	}

	if !tea.BoolValue(util.IsUnset(request.PageNum)) {
		body["pageNum"] = request.PageNum
	}

	if !tea.BoolValue(util.IsUnset(request.PageSize)) {
		body["pageSize"] = request.PageSize
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.StartTime)) {
		body["startTime"] = request.StartTime
	}

	if !tea.BoolValue(util.IsUnset(request.Status)) {
		body["status"] = request.Status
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
		Action:      tea.String("QueryContractCompareList"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/comparisonResults/queryList"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryContractCompareListResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询合同比对任务列表
//
// @param request - QueryContractCompareListRequest
//
// @return QueryContractCompareListResponse
func (client *Client) QueryContractCompareList(request *QueryContractCompareListRequest) (_result *QueryContractCompareListResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryContractCompareListHeaders{}
	_result = &QueryContractCompareListResponse{}
	_body, _err := client.QueryContractCompareListWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询合同比对结果
//
// @param request - QueryContractCompareResultRequest
//
// @param headers - QueryContractCompareResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryContractCompareResultResponse
func (client *Client) QueryContractCompareResultWithOptions(request *QueryContractCompareResultRequest, headers *QueryContractCompareResultHeaders, runtime *util.RuntimeOptions) (_result *QueryContractCompareResultResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CompareTaskId)) {
		body["compareTaskId"] = request.CompareTaskId
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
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
		Action:      tea.String("QueryContractCompareResult"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/comparisonResults/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryContractCompareResultResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询合同比对结果
//
// @param request - QueryContractCompareResultRequest
//
// @return QueryContractCompareResultResponse
func (client *Client) QueryContractCompareResult(request *QueryContractCompareResultRequest) (_result *QueryContractCompareResultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryContractCompareResultHeaders{}
	_result = &QueryContractCompareResultResponse{}
	_body, _err := client.QueryContractCompareResultWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询合同提取结果
//
// @param request - QueryContractExtractResultRequest
//
// @param headers - QueryContractExtractResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryContractExtractResultResponse
func (client *Client) QueryContractExtractResultWithOptions(request *QueryContractExtractResultRequest, headers *QueryContractExtractResultHeaders, runtime *util.RuntimeOptions) (_result *QueryContractExtractResultResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ExtractTaskId)) {
		body["extractTaskId"] = request.ExtractTaskId
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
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
		Action:      tea.String("QueryContractExtractResult"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/extractResults/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryContractExtractResultResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询合同提取结果
//
// @param request - QueryContractExtractResultRequest
//
// @return QueryContractExtractResultResponse
func (client *Client) QueryContractExtractResult(request *QueryContractExtractResultRequest) (_result *QueryContractExtractResultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryContractExtractResultHeaders{}
	_result = &QueryContractExtractResultResponse{}
	_body, _err := client.QueryContractExtractResultWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询合同审查结果
//
// @param request - QueryContractReviewResultRequest
//
// @param headers - QueryContractReviewResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryContractReviewResultResponse
func (client *Client) QueryContractReviewResultWithOptions(request *QueryContractReviewResultRequest, headers *QueryContractReviewResultHeaders, runtime *util.RuntimeOptions) (_result *QueryContractReviewResultResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.ReviewTaskId)) {
		body["reviewTaskId"] = request.ReviewTaskId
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
		Action:      tea.String("QueryContractReviewResult"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/reviewResults/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryContractReviewResultResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询合同审查结果
//
// @param request - QueryContractReviewResultRequest
//
// @return QueryContractReviewResultResponse
func (client *Client) QueryContractReviewResult(request *QueryContractReviewResultRequest) (_result *QueryContractReviewResultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryContractReviewResultHeaders{}
	_result = &QueryContractReviewResultResponse{}
	_body, _err := client.QueryContractReviewResultWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询合同电子签相关信息
//
// @param request - QueryContractSignInfoRequest
//
// @param headers - QueryContractSignInfoHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryContractSignInfoResponse
func (client *Client) QueryContractSignInfoWithOptions(request *QueryContractSignInfoRequest, headers *QueryContractSignInfoHeaders, runtime *util.RuntimeOptions) (_result *QueryContractSignInfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ContractBizId)) {
		query["contractBizId"] = request.ContractBizId
	}

	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		query["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.StaffId)) {
		query["staffId"] = request.StaffId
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
		Action:      tea.String("QueryContractSignInfo"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/queryContractSignInfo"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryContractSignInfoResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询合同电子签相关信息
//
// @param request - QueryContractSignInfoRequest
//
// @return QueryContractSignInfoResponse
func (client *Client) QueryContractSignInfo(request *QueryContractSignInfoRequest) (_result *QueryContractSignInfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryContractSignInfoHeaders{}
	_result = &QueryContractSignInfoResponse{}
	_body, _err := client.QueryContractSignInfoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询文件合成结果
//
// @param request - QueryFileProcessResultRequest
//
// @param headers - QueryFileProcessResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFileProcessResultResponse
func (client *Client) QueryFileProcessResultWithOptions(request *QueryFileProcessResultRequest, headers *QueryFileProcessResultHeaders, runtime *util.RuntimeOptions) (_result *QueryFileProcessResultResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.RenderTaskId)) {
		body["renderTaskId"] = request.RenderTaskId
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
		Action:      tea.String("QueryFileProcessResult"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/template/file/queryResult"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryFileProcessResultResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询文件合成结果
//
// @param request - QueryFileProcessResultRequest
//
// @return QueryFileProcessResultResponse
func (client *Client) QueryFileProcessResult(request *QueryFileProcessResultRequest) (_result *QueryFileProcessResultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryFileProcessResultHeaders{}
	_result = &QueryFileProcessResultResponse{}
	_body, _err := client.QueryFileProcessResultWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询签署流程详情
//
// @param request - QuerySignFlowDetailRequest
//
// @param headers - QuerySignFlowDetailHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySignFlowDetailResponse
func (client *Client) QuerySignFlowDetailWithOptions(request *QuerySignFlowDetailRequest, headers *QuerySignFlowDetailHeaders, runtime *util.RuntimeOptions) (_result *QuerySignFlowDetailResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.BizFlowId)) {
		body["bizFlowId"] = request.BizFlowId
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.SignFlowId)) {
		body["signFlowId"] = request.SignFlowId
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
		Action:      tea.String("QuerySignFlowDetail"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/dingEsign/signFlow/detail"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QuerySignFlowDetailResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询签署流程详情
//
// @param request - QuerySignFlowDetailRequest
//
// @return QuerySignFlowDetailResponse
func (client *Client) QuerySignFlowDetail(request *QuerySignFlowDetailRequest) (_result *QuerySignFlowDetailResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QuerySignFlowDetailHeaders{}
	_result = &QuerySignFlowDetailResponse{}
	_body, _err := client.QuerySignFlowDetailWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询签署任务
//
// @param request - QuerySignTaskRequest
//
// @param headers - QuerySignTaskHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySignTaskResponse
func (client *Client) QuerySignTaskWithOptions(request *QuerySignTaskRequest, headers *QuerySignTaskHeaders, runtime *util.RuntimeOptions) (_result *QuerySignTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.BizFlowId)) {
		body["bizFlowId"] = request.BizFlowId
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.SignFlowId)) {
		body["signFlowId"] = request.SignFlowId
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
		Action:      tea.String("QuerySignTask"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/dingEsign/signTask/detail"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QuerySignTaskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询签署任务
//
// @param request - QuerySignTaskRequest
//
// @return QuerySignTaskResponse
func (client *Client) QuerySignTask(request *QuerySignTaskRequest) (_result *QuerySignTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QuerySignTaskHeaders{}
	_result = &QuerySignTaskResponse{}
	_body, _err := client.QuerySignTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 相对方企业风险查询
//
// @param request - QuerySubjectPublicRiskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySubjectPublicRiskResponse
func (client *Client) QuerySubjectPublicRiskWithOptions(request *QuerySubjectPublicRiskRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QuerySubjectPublicRiskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.BizId)) {
		query["bizId"] = request.BizId
	}

	if !tea.BoolValue(util.IsUnset(request.CompanyId)) {
		query["companyId"] = request.CompanyId
	}

	if !tea.BoolValue(util.IsUnset(request.ContractAmount)) {
		query["contractAmount"] = request.ContractAmount
	}

	if !tea.BoolValue(util.IsUnset(request.ContractType)) {
		query["contractType"] = request.ContractType
	}

	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		query["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.CreditCode)) {
		query["creditCode"] = request.CreditCode
	}

	if !tea.BoolValue(util.IsUnset(request.From)) {
		query["from"] = request.From
	}

	if !tea.BoolValue(util.IsUnset(request.RegistrationNumber)) {
		query["registrationNumber"] = request.RegistrationNumber
	}

	if !tea.BoolValue(util.IsUnset(request.StaffId)) {
		query["staffId"] = request.StaffId
	}

	if !tea.BoolValue(util.IsUnset(request.SubjectName)) {
		query["subjectName"] = request.SubjectName
	}

	req := &openapi.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapi.Params{
		Action:      tea.String("QuerySubjectPublicRisk"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/subjects/risks/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("Anonymous"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QuerySubjectPublicRiskResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 相对方企业风险查询
//
// @param request - QuerySubjectPublicRiskRequest
//
// @return QuerySubjectPublicRiskResponse
func (client *Client) QuerySubjectPublicRisk(request *QuerySubjectPublicRiskRequest) (_result *QuerySubjectPublicRiskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QuerySubjectPublicRiskResponse{}
	_body, _err := client.QuerySubjectPublicRiskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询电子签模板详情
//
// @param request - QueryTemplateDetailRequest
//
// @param headers - QueryTemplateDetailHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryTemplateDetailResponse
func (client *Client) QueryTemplateDetailWithOptions(request *QueryTemplateDetailRequest, headers *QueryTemplateDetailHeaders, runtime *util.RuntimeOptions) (_result *QueryTemplateDetailResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.TemplateId)) {
		body["templateId"] = request.TemplateId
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
		Action:      tea.String("QueryTemplateDetail"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/dingEsign/templates/detail"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryTemplateDetailResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询电子签模板详情
//
// @param request - QueryTemplateDetailRequest
//
// @return QueryTemplateDetailResponse
func (client *Client) QueryTemplateDetail(request *QueryTemplateDetailRequest) (_result *QueryTemplateDetailResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryTemplateDetailHeaders{}
	_result = &QueryTemplateDetailResponse{}
	_body, _err := client.QueryTemplateDetailWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询电子签模板列表
//
// @param request - QueryTemplatesRequest
//
// @param headers - QueryTemplatesHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryTemplatesResponse
func (client *Client) QueryTemplatesWithOptions(request *QueryTemplatesRequest, headers *QueryTemplatesHeaders, runtime *util.RuntimeOptions) (_result *QueryTemplatesResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CompanyId)) {
		body["companyId"] = request.CompanyId
	}

	if !tea.BoolValue(util.IsUnset(request.CompanyName)) {
		body["companyName"] = request.CompanyName
	}

	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.PageNumber)) {
		body["pageNumber"] = request.PageNumber
	}

	if !tea.BoolValue(util.IsUnset(request.PageSize)) {
		body["pageSize"] = request.PageSize
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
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
		Action:      tea.String("QueryTemplates"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/dingEsign/templates/query"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &QueryTemplatesResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询电子签模板列表
//
// @param request - QueryTemplatesRequest
//
// @return QueryTemplatesResponse
func (client *Client) QueryTemplates(request *QueryTemplatesRequest) (_result *QueryTemplatesResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &QueryTemplatesHeaders{}
	_result = &QueryTemplatesResponse{}
	_body, _err := client.QueryTemplatesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询文件关键字位置
//
// @param request - SearchFileKeywordPositionsRequest
//
// @param headers - SearchFileKeywordPositionsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchFileKeywordPositionsResponse
func (client *Client) SearchFileKeywordPositionsWithOptions(request *SearchFileKeywordPositionsRequest, headers *SearchFileKeywordPositionsHeaders, runtime *util.RuntimeOptions) (_result *SearchFileKeywordPositionsResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.FileId)) {
		body["fileId"] = request.FileId
	}

	if !tea.BoolValue(util.IsUnset(request.FileName)) {
		body["fileName"] = request.FileName
	}

	if !tea.BoolValue(util.IsUnset(request.FileSize)) {
		body["fileSize"] = request.FileSize
	}

	if !tea.BoolValue(util.IsUnset(request.FileType)) {
		body["fileType"] = request.FileType
	}

	if !tea.BoolValue(util.IsUnset(request.Keyword)) {
		body["keyword"] = request.Keyword
	}

	if !tea.BoolValue(util.IsUnset(request.RequestId)) {
		body["requestId"] = request.RequestId
	}

	if !tea.BoolValue(util.IsUnset(request.SpaceId)) {
		body["spaceId"] = request.SpaceId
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
		Action:      tea.String("SearchFileKeywordPositions"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/dingEsign/files/keywordPositions"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &SearchFileKeywordPositionsResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询文件关键字位置
//
// @param request - SearchFileKeywordPositionsRequest
//
// @return SearchFileKeywordPositionsResponse
func (client *Client) SearchFileKeywordPositions(request *SearchFileKeywordPositionsRequest) (_result *SearchFileKeywordPositionsResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &SearchFileKeywordPositionsHeaders{}
	_result = &SearchFileKeywordPositionsResponse{}
	_body, _err := client.SearchFileKeywordPositionsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 发送合同相关卡片
//
// @param request - SendContractCardRequest
//
// @param headers - SendContractCardHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendContractCardResponse
func (client *Client) SendContractCardWithOptions(request *SendContractCardRequest, headers *SendContractCardHeaders, runtime *util.RuntimeOptions) (_result *SendContractCardResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CardType)) {
		body["cardType"] = request.CardType
	}

	if !tea.BoolValue(util.IsUnset(request.ContractInfo)) {
		body["contractInfo"] = request.ContractInfo
	}

	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.Extension)) {
		body["extension"] = request.Extension
	}

	if !tea.BoolValue(util.IsUnset(request.ProcessInstanceId)) {
		body["processInstanceId"] = request.ProcessInstanceId
	}

	if !tea.BoolValue(util.IsUnset(request.ReceiveGroups)) {
		body["receiveGroups"] = request.ReceiveGroups
	}

	if !tea.BoolValue(util.IsUnset(request.Receivers)) {
		body["receivers"] = request.Receivers
	}

	if !tea.BoolValue(util.IsUnset(request.Sender)) {
		body["sender"] = request.Sender
	}

	if !tea.BoolValue(util.IsUnset(request.SyncSingleChat)) {
		body["syncSingleChat"] = request.SyncSingleChat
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
		Action:      tea.String("SendContractCard"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/cards/send"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &SendContractCardResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 发送合同相关卡片
//
// @param request - SendContractCardRequest
//
// @return SendContractCardResponse
func (client *Client) SendContractCard(request *SendContractCardRequest) (_result *SendContractCardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &SendContractCardHeaders{}
	_result = &SendContractCardResponse{}
	_body, _err := client.SendContractCardWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 同步签署事件
//
// @param tmpReq - SyncSignEventRequest
//
// @param headers - SyncSignEventHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SyncSignEventResponse
func (client *Client) SyncSignEventWithOptions(tmpReq *SyncSignEventRequest, headers *SyncSignEventHeaders, runtime *util.RuntimeOptions) (_result *SyncSignEventResponse, _err error) {
	_err = util.ValidateModel(tmpReq)
	if _err != nil {
		return _result, _err
	}
	request := &SyncSignEventShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !tea.BoolValue(util.IsUnset(tmpReq.ExtInfo)) {
		request.ExtInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExtInfo, tea.String("extInfo"), tea.String("json"))
	}

	if !tea.BoolValue(util.IsUnset(tmpReq.SealType)) {
		request.SealTypeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SealType, tea.String("sealType"), tea.String("json"))
	}

	if !tea.BoolValue(util.IsUnset(tmpReq.SignFileList)) {
		request.SignFileListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SignFileList, tea.String("signFileList"), tea.String("json"))
	}

	query := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.ContractBizId)) {
		query["contractBizId"] = request.ContractBizId
	}

	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		query["corpId"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.ExtInfoShrink)) {
		query["extInfo"] = request.ExtInfoShrink
	}

	if !tea.BoolValue(util.IsUnset(request.SealTypeShrink)) {
		query["sealType"] = request.SealTypeShrink
	}

	if !tea.BoolValue(util.IsUnset(request.SignDate)) {
		query["signDate"] = request.SignDate
	}

	if !tea.BoolValue(util.IsUnset(request.SignFileListShrink)) {
		query["signFileList"] = request.SignFileListShrink
	}

	if !tea.BoolValue(util.IsUnset(request.StaffId)) {
		query["staffId"] = request.StaffId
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
		Action:      tea.String("SyncSignEvent"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/syncSignEvent"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &SyncSignEventResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 同步签署事件
//
// @param request - SyncSignEventRequest
//
// @return SyncSignEventResponse
func (client *Client) SyncSignEvent(request *SyncSignEventRequest) (_result *SyncSignEventResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &SyncSignEventHeaders{}
	_result = &SyncSignEventResponse{}
	_body, _err := client.SyncSignEventWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 修改更新审查清单里的自定义规则
//
// @param request - UpdateChecklistRuleRequest
//
// @param headers - UpdateChecklistRuleHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateChecklistRuleResponse
func (client *Client) UpdateChecklistRuleWithOptions(checklistId *string, ruleId *string, request *UpdateChecklistRuleRequest, headers *UpdateChecklistRuleHeaders, runtime *util.RuntimeOptions) (_result *UpdateChecklistRuleResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corp_id"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.Description)) {
		body["description"] = request.Description
	}

	if !tea.BoolValue(util.IsUnset(request.Name)) {
		body["name"] = request.Name
	}

	if !tea.BoolValue(util.IsUnset(request.RiskLevel)) {
		body["risk_level"] = request.RiskLevel
	}

	if !tea.BoolValue(util.IsUnset(request.Standpoint)) {
		body["standpoint"] = request.Standpoint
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
		Action:      tea.String("UpdateChecklistRule"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/api/review-rules/checklists/" + tea.StringValue(checklistId) + "/rules/" + tea.StringValue(ruleId)),
		Method:      tea.String("PUT"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &UpdateChecklistRuleResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 修改更新审查清单里的自定义规则
//
// @param request - UpdateChecklistRuleRequest
//
// @return UpdateChecklistRuleResponse
func (client *Client) UpdateChecklistRule(checklistId *string, ruleId *string, request *UpdateChecklistRuleRequest) (_result *UpdateChecklistRuleResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &UpdateChecklistRuleHeaders{}
	_result = &UpdateChecklistRuleResponse{}
	_body, _err := client.UpdateChecklistRuleWithOptions(checklistId, ruleId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 更新修改自定义审查清单
//
// @param tmpReq - UpdateReviewChecklistRequest
//
// @param headers - UpdateReviewChecklistHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateReviewChecklistResponse
func (client *Client) UpdateReviewChecklistWithOptions(checklistId *string, tmpReq *UpdateReviewChecklistRequest, headers *UpdateReviewChecklistHeaders, runtime *util.RuntimeOptions) (_result *UpdateReviewChecklistResponse, _err error) {
	_err = util.ValidateModel(tmpReq)
	if _err != nil {
		return _result, _err
	}
	request := &UpdateReviewChecklistShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !tea.BoolValue(util.IsUnset(tmpReq.Rules)) {
		request.RulesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Rules, tea.String("rules"), tea.String("json"))
	}

	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.CorpId)) {
		body["corp_id"] = request.CorpId
	}

	if !tea.BoolValue(util.IsUnset(request.Name)) {
		body["name"] = request.Name
	}

	if !tea.BoolValue(util.IsUnset(request.RulesShrink)) {
		body["rules"] = request.RulesShrink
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
		Action:      tea.String("UpdateReviewChecklist"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/api/review-rules/checklists/" + tea.StringValue(checklistId)),
		Method:      tea.String("PUT"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &UpdateReviewChecklistResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 更新修改自定义审查清单
//
// @param request - UpdateReviewChecklistRequest
//
// @return UpdateReviewChecklistResponse
func (client *Client) UpdateReviewChecklist(checklistId *string, request *UpdateReviewChecklistRequest) (_result *UpdateReviewChecklistResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &UpdateReviewChecklistHeaders{}
	_result = &UpdateReviewChecklistResponse{}
	_body, _err := client.UpdateReviewChecklistWithOptions(checklistId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 用户上传合同文件，发起解析
//
// @param request - UploadContractReviewByUrlRequest
//
// @param headers - UploadContractReviewByUrlHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UploadContractReviewByUrlResponse
func (client *Client) UploadContractReviewByUrlWithOptions(request *UploadContractReviewByUrlRequest, headers *UploadContractReviewByUrlHeaders, runtime *util.RuntimeOptions) (_result *UploadContractReviewByUrlResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	body := map[string]interface{}{}
	if !tea.BoolValue(util.IsUnset(request.FileUrl)) {
		body["file_url"] = request.FileUrl
	}

	if !tea.BoolValue(util.IsUnset(request.Filename)) {
		body["filename"] = request.Filename
	}

	if !tea.BoolValue(util.IsUnset(request.SessionId)) {
		body["session_id"] = request.SessionId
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
		Action:      tea.String("UploadContractReviewByUrl"),
		Version:     tea.String("contract_1.0"),
		Protocol:    tea.String("HTTP"),
		Pathname:    tea.String("/v1.0/contract/api/review/upload-by-url"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("ROA"),
		ReqBodyType: tea.String("none"),
		BodyType:    tea.String("json"),
	}
	_result = &UploadContractReviewByUrlResponse{}
	_body, _err := client.Execute(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 用户上传合同文件，发起解析
//
// @param request - UploadContractReviewByUrlRequest
//
// @return UploadContractReviewByUrlResponse
func (client *Client) UploadContractReviewByUrl(request *UploadContractReviewByUrlRequest) (_result *UploadContractReviewByUrlResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := &UploadContractReviewByUrlHeaders{}
	_result = &UploadContractReviewByUrlResponse{}
	_body, _err := client.UploadContractReviewByUrlWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
