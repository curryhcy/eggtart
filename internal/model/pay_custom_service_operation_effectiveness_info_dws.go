package model

import "time"

// PayCustomServiceOperationEffectivenessInfoDWS 映射 Doris 表 pay_custom_service_operation_effectiveness_info_dws。
type PayCustomServiceOperationEffectivenessInfoDWS struct {
	StartDT                             time.Time `json:"startDt" gorm:"column:start_dt"`
	Name                                string    `json:"name" gorm:"column:name"`
	AgentEmail                          string    `json:"agentEmail" gorm:"column:agent_email"`
	AgentName                           string    `json:"agentName" gorm:"column:agent_name"`
	DepartID                            string    `json:"departId" gorm:"column:depart_id"`
	DepartName                          string    `json:"departName" gorm:"column:depart_name"`
	TotalOpedPolicyCnt                  int64     `json:"totalOpedPolicyCnt" gorm:"column:total_oped_policy_cnt"`
	TotalOpedAmount                     float64   `json:"totalOpedAmount" gorm:"column:total_oped_amount"`
	UsersCnt                            int64     `json:"usersCnt" gorm:"column:users_cnt"`
	ShutDeductionPolicyCnt              int64     `json:"shutDeductionPolicyCnt" gorm:"column:shut_deduction_policy_cnt"`
	ShutDeductionAmount                 float64   `json:"shutDeductionAmount" gorm:"column:shut_deduction_amount"`
	ShutDeductionAmountMinusRefund      float64   `json:"shutDeductionAmountMinusRefund" gorm:"column:shut_deduction_amount_minus_refund"`
	KeepPolicyPolicyCnt                 int64     `json:"keepPolicyPolicyCnt" gorm:"column:keep_policy_policy_cnt"`
	KeepPolicyAmount                    float64   `json:"keepPolicyAmount" gorm:"column:keep_policy_amount"`
	KeepPolicyAmountMinusRefund         float64   `json:"keepPolicyAmountMinusRefund" gorm:"column:keep_policy_amount_minus_refund"`
	KeepPolicySequenceAmountMinusRefund float64   `json:"keepPolicySequenceAmountMinusRefund" gorm:"column:keep_policy_sequence_amount_minus_refund"`
	PrivilegeSavePolicyCount            int64     `json:"privilegeSavePolicyCount" gorm:"column:privilege_save_policy_count"`
	PrivilegeSaveAmount                 float64   `json:"privilegeSaveAmount" gorm:"column:privilege_save_amount"`
	TotalRefundPolicyCnt                int64     `json:"totalRefundPolicyCnt" gorm:"column:total_refund_policy_cnt"`
	TotalRefundAmount                   float64   `json:"totalRefundAmount" gorm:"column:total_refund_amount"`
	PartialRefundPolicyCnt              int64     `json:"partialRefundPolicyCnt" gorm:"column:partial_refund_policy_cnt"`
	PartialRefundRefundAmount           float64   `json:"partialRefundRefundAmount" gorm:"column:partial_refund_refund_amount"`
	PartialRefundDeductAmount           float64   `json:"partialRefundDeductAmount" gorm:"column:partial_refund_deduct_amount"`
	ShutDeductSequenceAmount            float64   `json:"shutDeductSequenceAmount" gorm:"column:shut_deduct_sequence_amount"`
	KeepPolicySequenceAmount            float64   `json:"keepPolicySequenceAmount" gorm:"column:keep_policy_sequence_amount"`
	RegretAmount                        float64   `json:"regretAmount" gorm:"column:regret_amount"`
	TotalLoginDuration                  float64   `json:"totalLoginDuration" gorm:"column:total_login_duration"`
	InboundCnt                          int64     `json:"inboundCnt" gorm:"column:inbound_cnt"`
	BasicWage                           float64   `json:"basicWage" gorm:"column:basic_wage"`
	TotalSavedAmount                    float64   `json:"totalSavedAmount" gorm:"column:total_saved_amount"`
	FinalSavedSequenceAmount            float64   `json:"finalSavedSequenceAmount" gorm:"column:final_saved_sequence_amount"`
	Percentage                          float64   `json:"percentage" gorm:"column:percentage"`
	ComplainCnt                         int64     `json:"complainCnt" gorm:"column:complain_cnt"`
	DeductUserCnt                       int64     `json:"deductUserCnt" gorm:"column:deduct_user_cnt"`
	DeductInboundSameDayUserCnt         int64     `json:"deductInboundSameDayUserCnt" gorm:"column:deduct_inbound_same_day_user_cnt"`
	ShutDeductSequenceAmountMinusRefund float64   `json:"shutDeductSequenceAmountMinusRefund" gorm:"column:shut_deduct_sequence_amount_minus_refund"`
	WeeklyTotalOpedPolicyCnt            int64     `json:"weeklyTotalOpedPolicyCnt" gorm:"column:weekly_total_oped_policy_cnt"`
	DailyTotalSavedAmount               float64   `json:"dailyTotalSavedAmount" gorm:"column:daily_total_saved_amount"`
	DailyTotalOpedAmount                float64   `json:"dailyTotalOpedAmount" gorm:"column:daily_total_oped_amount"`
	WeeklyTotalSavedAmount              float64   `json:"weeklyTotalSavedAmount" gorm:"column:weekly_total_saved_amount"`
	WeeklyTotalOpedAmount               float64   `json:"weeklyTotalOpedAmount" gorm:"column:weekly_total_oped_amount"`
	DailyRankingOperators               int64     `json:"dailyRankingOperators" gorm:"column:daily_ranking_operators"`
	WeeklyRankingOperators              int64     `json:"weeklyRankingOperators" gorm:"column:weekly_ranking_operators"`
	DailyRank                           int64     `json:"dailyRank" gorm:"column:daily_rank"`
	WeeklyRank                          int64     `json:"weeklyRank" gorm:"column:weekly_rank"`
	BPORank                             int64     `json:"bpoRank" gorm:"column:bpo_rank"`
	YesterdayRank                       int64     `json:"yesterdayRank" gorm:"column:yesterday_rank"`
	TotalDuration                       float64   `json:"totalDuration" gorm:"column:total_duration"`
	PickedUpCalls                       int64     `json:"pickedUpCalls" gorm:"column:picked_up_calls"`
}

func (PayCustomServiceOperationEffectivenessInfoDWS) TableName() string {
	return "pay_custom_service_operation_effectiveness_info_dws"
}
