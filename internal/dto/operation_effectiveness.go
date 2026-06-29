package dto

// OperationEffectivenessTodayItem 坐席运营效能单条数据。
type OperationEffectivenessTodayItem struct {
	StartDT                             string  `json:"startDt"`
	Name                                string  `json:"name"`
	AgentEmail                          string  `json:"agentEmail"`
	AgentName                           string  `json:"agentName"`
	TotalOpedPolicyCnt                  int64   `json:"totalOpedPolicyCnt"`
	TotalOpedAmount                     float64 `json:"totalOpedAmount"`
	UsersCnt                            int64   `json:"usersCnt"`
	ShutDeductionPolicyCnt              int64   `json:"shutDeductionPolicyCnt"`
	ShutDeductionAmount                 float64 `json:"shutDeductionAmount"`
	ShutDeductionAmountMinusRefund      float64 `json:"shutDeductionAmountMinusRefund"`
	KeepPolicyPolicyCnt                 int64   `json:"keepPolicyPolicyCnt"`
	KeepPolicyAmount                    float64 `json:"keepPolicyAmount"`
	KeepPolicyAmountMinusRefund         float64 `json:"keepPolicyAmountMinusRefund"`
	KeepPolicySequenceAmountMinusRefund float64 `json:"keepPolicySequenceAmountMinusRefund"`
	PrivilegeSavePolicyCount            int64   `json:"privilegeSavePolicyCount"`
	PrivilegeSaveAmount                 float64 `json:"privilegeSaveAmount"`
	TotalRefundPolicyCnt                int64   `json:"totalRefundPolicyCnt"`
	TotalRefundAmount                   float64 `json:"totalRefundAmount"`
	PartialRefundPolicyCnt              int64   `json:"partialRefundPolicyCnt"`
	PartialRefundRefundAmount           float64 `json:"partialRefundRefundAmount"`
	PartialRefundDeductAmount           float64 `json:"partialRefundDeductAmount"`
	ShutDeductSequenceAmount            float64 `json:"shutDeductSequenceAmount"`
	KeepPolicySequenceAmount            float64 `json:"keepPolicySequenceAmount"`
	RegretAmount                        float64 `json:"regretAmount"`
	TotalLoginDuration                  float64 `json:"totalLoginDuration"`
	InboundCnt                          int64   `json:"inboundCnt"`
	BasicWage                           float64 `json:"basicWage"`
	TotalSavedAmount                    float64 `json:"totalSavedAmount"`
	FinalSavedSequenceAmount            float64 `json:"finalSavedSequenceAmount"`
	Percentage                          float64 `json:"percentage"`
	ComplainCnt                         int64   `json:"complainCnt"`
	DeductUserCnt                       int64   `json:"deductUserCnt"`
	DeductInboundSameDayUserCnt         int64   `json:"deductInboundSameDayUserCnt"`
	ShutDeductSequenceAmountMinusRefund float64 `json:"shutDeductSequenceAmountMinusRefund"`
	WeeklyTotalOpedPolicyCnt            int64   `json:"weeklyTotalOpedPolicyCnt"`
	DailyTotalSavedAmount               float64 `json:"dailyTotalSavedAmount"`
	DailyTotalOpedAmount                float64 `json:"dailyTotalOpedAmount"`
	WeeklyTotalSavedAmount              float64 `json:"weeklyTotalSavedAmount"`
	WeeklyTotalOpedAmount               float64 `json:"weeklyTotalOpedAmount"`
	DailyRankingOperators               int64   `json:"dailyRankingOperators"`
	WeeklyRankingOperators              int64   `json:"weeklyRankingOperators"`
	DailyRank                           int64   `json:"dailyRank"`
	WeeklyRank                          int64   `json:"weeklyRank"`
	BPORank                             int64   `json:"bpoRank"`
	YesterdayRank                       int64   `json:"yesterdayRank"`
}

// OperationEffectivenessTodayResponse 坐席运营效能接口响应数据。
type OperationEffectivenessTodayResponse struct {
	List  []OperationEffectivenessTodayItem `json:"list"`
	Total int                               `json:"total"`
}

// OperationEffectivenessRankingRequest 排行榜查询参数。
type OperationEffectivenessRankingRequest struct {
	RankType string `json:"rankType"` // today | week | month
	Email    string `json:"email"`
}

// OperationEffectivenessUserCaliberRequest 用户口径查询参数。
type OperationEffectivenessUserCaliberRequest struct {
	Email string `json:"email"`
}

// OperationEffectivenessComplaintInfoRequest 投诉明细查询参数。
type OperationEffectivenessComplaintInfoRequest struct {
	Email string `json:"email"`
}

// OperationEffectivenessCallConnectRateRequest 接通数据查询参数。
type OperationEffectivenessCallConnectRateRequest struct {
	Email string `json:"email"`
}

// OperationEffectivenessComplaintInfoPageRequest 投诉明细分页查询参数。
type OperationEffectivenessComplaintInfoPageRequest struct {
	Email         string  `json:"email"`
	DepartmentIDs []int64 `json:"departmentIds"`
	StartDate     string  `json:"startDate"` // yyyy-MM-dd，默认当天
	EndDate       string  `json:"endDate"`   // yyyy-MM-dd，默认当天
	Page          int     `json:"page"`
	PageSize      int     `json:"pageSize"`
}

// OperationEffectivenessDepartmentReportRequest 部门报表查询参数。
type OperationEffectivenessDepartmentReportRequest struct {
	DepartmentIDs []int64  `json:"departmentIds"`
	SeatLevels    []string `json:"seatLevels"`
	StartDate     string   `json:"startDate"` // yyyy-MM-dd，默认当天
	EndDate       string   `json:"endDate"`   // yyyy-MM-dd，默认当天
	Page          int      `json:"page"`
	PageSize      int      `json:"pageSize"`
}

// OperationEffectivenessRankingItem 排行榜单条数据。
type OperationEffectivenessRankingItem struct {
	Rank             int64   `json:"rank"`
	Name             string  `json:"name"`
	AgentName        string  `json:"agentName"`
	AgentEmail       string  `json:"agentEmail"`
	TotalSavedAmount float64 `json:"totalSavedAmount"`
	InboundCnt       int64   `json:"inboundCnt"`
}

// OperationEffectivenessRankingResponse 排行榜响应。
type OperationEffectivenessRankingResponse struct {
	RankType string                              `json:"rankType"`
	List     []OperationEffectivenessRankingItem `json:"list"`
	Total    int                                 `json:"total"`
	MyRank   OperationEffectivenessMyRank        `json:"myRank"`
}

// OperationEffectivenessMyRank 当前登录人排名信息。
type OperationEffectivenessMyRank struct {
	Rank        int64   `json:"rank"`
	Total       int64   `json:"total"`
	SavedAmount float64 `json:"savedAmount"`
	InboundCnt  int64   `json:"inboundCnt"`
	IsBottom20  bool    `json:"isBottom20"`
}

// OperationEffectivenessCaliberMetric 口径指标卡片。
type OperationEffectivenessCaliberMetric struct {
	Value float64 `json:"value"` // 挽单金额
	// CompareValue 对比周期值（如昨日/上周/上月）。
	CompareValue float64 `json:"compareValue"`
	MoM          string  `json:"mom"`   // 环比百分比，保留两位小数并拼接%
	Trend        string  `json:"trend"` // 变化趋势：up/down/flat
	// DepartmentRank 部门内排名（同部门口径）。
	DepartmentRank       int64 `json:"departmentRank"`       // 部门排名
	DepartmentTotalCount int64 `json:"departmentTotalCount"` // 部门参与排名总人数
	TotalRank            int64 `json:"totalRank"`            // 全量总排名
	TotalCount           int64 `json:"totalCount"`           // 全量参与排名总人数
}

// OperationEffectivenessSavedAmountMetrics 挽单金额口径。
type OperationEffectivenessSavedAmountMetrics struct {
	Today OperationEffectivenessCaliberMetric `json:"today"`
	Week  OperationEffectivenessCaliberMetric `json:"week"`
	Month OperationEffectivenessCaliberMetric `json:"month"`
}

// OperationEffectivenessPercentMetric 百分比展示口径卡片。
type OperationEffectivenessPercentMetric struct {
	Value                string `json:"value"`
	CompareValue         string `json:"compareValue"`
	MoM                  string `json:"mom"`
	Trend                string `json:"trend"`
	DepartmentRank       int64  `json:"departmentRank"`
	DepartmentTotalCount int64  `json:"departmentTotalCount"`
	TotalRank            int64  `json:"totalRank"`
	TotalCount           int64  `json:"totalCount"`
}

// OperationEffectivenessUserCaliberResponse 用户口径数据响应。
type OperationEffectivenessUserCaliberResponse struct {
	SavedAmount    OperationEffectivenessSavedAmountMetrics `json:"savedAmount"`
	SaveEfficiency OperationEffectivenessPercentMetric      `json:"saveEfficiency"`
	RegretRate     OperationEffectivenessPercentMetric      `json:"regretRate"`
	InboundCount   OperationEffectivenessCaliberMetric      `json:"inboundCount"`
	HourlyAnswer   OperationEffectivenessCaliberMetric      `json:"hourlyAnswer"`
	ComplaintCnt   OperationEffectivenessCaliberMetric      `json:"complaintCnt"`
}

// OperationEffectivenessDepartmentReportDayItem 部门报表单天数据。
type OperationEffectivenessDepartmentReportDayItem struct {
	OperateDate             string  `json:"operateDate"`
	RemainAmount            float64 `json:"remainAmount"`
	StayPolicyRemainAmount  float64 `json:"stayPolicyRemainAmount"`
	CloseRemainAmount       float64 `json:"closeRemainAmount"`
	RefundPartRemainAmount  float64 `json:"refundPartRemainAmount"`
	TotalInboundCount       int64   `json:"totalInboundCount"`
	SaveEfficiency          string  `json:"saveEfficiency"`
	StayPolicyRate          string  `json:"stayPolicyRate"`
	CloseRemainRate         string  `json:"closeRemainRate"`
	RefundPartRemainRate    string  `json:"refundPartRemainRate"`
	ComplaintPolicyPhoneNum int64   `json:"complaintPolicyPhoneNum"`
	ComplaintRate           string  `json:"complaintRate"`
	TotalLoginDuration      string  `json:"totalLoginDuration"`
	TotalCallDuration       string  `json:"totalCallDuration"`
	TotalIdleDuration       string  `json:"totalIdleDuration"`
	TotalBusyDuration       string  `json:"totalBusyDuration"`
}

// OperationEffectivenessDepartmentReportItem 部门报表分组数据（部门下按天）。
type OperationEffectivenessDepartmentReportItem struct {
	DepartmentID      int64                                           `json:"departmentId"`
	DepartmentIDNames string                                          `json:"departmentIdNames"`
	Days              []OperationEffectivenessDepartmentReportDayItem `json:"days"`
}

// OperationEffectivenessDepartmentReportSummary 部门报表汇总数据。
type OperationEffectivenessDepartmentReportSummary struct {
	RemainAmount            float64 `json:"remainAmount"`
	StayPolicyRemainAmount  float64 `json:"stayPolicyRemainAmount"`
	CloseRemainAmount       float64 `json:"closeRemainAmount"`
	RefundPartRemainAmount  float64 `json:"refundPartRemainAmount"`
	SaveEfficiency          string  `json:"saveEfficiency"`
	StayPolicyRate          string  `json:"stayPolicyRate"`
	CloseRemainRate         string  `json:"closeRemainRate"`
	RefundPartRemainRate    string  `json:"refundPartRemainRate"`
	ComplaintPolicyPhoneNum int64   `json:"complaintPolicyPhoneNum"`
	ComplaintRate           string  `json:"complaintRate"`
	TotalInboundCount       int64   `json:"totalInboundCount"`
}

// OperationEffectivenessDepartmentReportResponse 部门报表响应。
type OperationEffectivenessDepartmentReportResponse struct {
	List    []OperationEffectivenessDepartmentReportItem  `json:"list"`
	Total   int                                           `json:"total"`
	Summary OperationEffectivenessDepartmentReportSummary `json:"summary"`
}

// OperationEffectivenessSeatReportItem 坐席报表单条数据。
type OperationEffectivenessSeatReportItem struct {
	OperateDate             string  `json:"operateDate"`
	EggtartUserID           int64   `json:"eggtartUserId"`
	EggtartDepartmentID     int64   `json:"eggtartDepartmentId"`
	EggtartDepartmentName   string  `json:"eggtartDepartmentName"`
	EggtartSeatLevel        string  `json:"eggtartSeatLevel"`
	UserName                string  `json:"userName"`
	UserEmail               string  `json:"userEmail"`
	RemainAmount            float64 `json:"remainAmount"`
	StayPolicyRemainAmount  float64 `json:"stayPolicyRemainAmount"`
	CloseRemainAmount       float64 `json:"closeRemainAmount"`
	RefundPartRemainAmount  float64 `json:"refundPartRemainAmount"`
	TotalInboundCount       int64   `json:"totalInboundCount"`
	SaveEfficiency          string  `json:"saveEfficiency"`
	StayPolicyRate          string  `json:"stayPolicyRate"`
	CloseRemainRate         string  `json:"closeRemainRate"`
	RefundPartRemainRate    string  `json:"refundPartRemainRate"`
	ComplaintPolicyPhoneNum int64   `json:"complaintPolicyPhoneNum"`
	ComplaintRate           string  `json:"complaintRate"`
	TotalLoginDuration      string  `json:"totalLoginDuration"`
	TotalCallDuration       string  `json:"totalCallDuration"`
	TotalIdleDuration       string  `json:"totalIdleDuration"`
	TotalBusyDuration       string  `json:"totalBusyDuration"`
}

// OperationEffectivenessSeatReportSummary 坐席报表汇总数据。
type OperationEffectivenessSeatReportSummary struct {
	RemainAmount            float64 `json:"remainAmount"`
	StayPolicyRemainAmount  float64 `json:"stayPolicyRemainAmount"`
	CloseRemainAmount       float64 `json:"closeRemainAmount"`
	RefundPartRemainAmount  float64 `json:"refundPartRemainAmount"`
	SaveEfficiency          string  `json:"saveEfficiency"`
	StayPolicyRate          string  `json:"stayPolicyRate"`
	CloseRemainRate         string  `json:"closeRemainRate"`
	RefundPartRemainRate    string  `json:"refundPartRemainRate"`
	ComplaintPolicyPhoneNum int64   `json:"complaintPolicyPhoneNum"`
	ComplaintRate           string  `json:"complaintRate"`
	TotalInboundCount       int64   `json:"totalInboundCount"`
}

// OperationEffectivenessSeatReportResponse 坐席报表响应。
type OperationEffectivenessSeatReportResponse struct {
	List     []OperationEffectivenessSeatReportItem  `json:"list"`
	Total    int                                     `json:"total"`
	Page     int                                     `json:"page"`
	PageSize int                                     `json:"pageSize"`
	Summary  OperationEffectivenessSeatReportSummary `json:"summary"`
}

// OperationEffectivenessComplaintInfoItem 投诉明细项。
type OperationEffectivenessComplaintInfoItem struct {
	Phone                 string `json:"phone"`
	RelatedID             string `json:"relatedId"`
	PrimaryClassification string `json:"primaryClassification"`
	Source                string `json:"source"`
	Department            string `json:"department"`
	Seat                  string `json:"seat"`
}

// OperationEffectivenessComplaintInfoResponse 投诉明细列表响应。
type OperationEffectivenessComplaintInfoResponse struct {
	List  []OperationEffectivenessComplaintInfoItem `json:"list"`
	Total int                                       `json:"total"`
}

// OperationEffectivenessComplaintInfoPageResponse 投诉明细分页响应。
type OperationEffectivenessComplaintInfoPageResponse struct {
	List     []OperationEffectivenessComplaintInfoItem `json:"list"`
	Total    int                                       `json:"total"`
	Page     int                                       `json:"page"`
	PageSize int                                       `json:"pageSize"`
}

// OperationEffectivenessCallConnectRateResponse 接通数据响应。
type OperationEffectivenessCallConnectRateResponse struct {
	CallNum         int64   `json:"callNum"`
	AllCallNum      int64   `json:"allCallNum"`
	CallConnectRate float64 `json:"callConnectRate"`
}
