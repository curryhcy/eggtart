package model

import "time"

// AdsCustomerOperationIncallComplaintUser 映射 Doris 表 ads_customer_operation_incall_complaint_user。
type AdsCustomerOperationIncallComplaintUser struct {
	OperatorUserID          int64     `gorm:"column:operator_user_id"`
	OperateDT               time.Time `gorm:"column:operate_dt"`
	DateTime                time.Time `gorm:"column:date_time"`
	EggtartUserID           int64     `gorm:"column:eggtart_user_id"`
	EggtartDepartmentID     int64     `gorm:"column:eggtart_department_id"`
	EggtartSeatLevel        string    `gorm:"column:eggtart_seat_level"`
	UserName                string    `gorm:"column:user_name"`
	UserEmail               string    `gorm:"column:user_email"`
	OperateAmount           float64   `gorm:"column:operate_amount"`
	RemainAmount            float64   `gorm:"column:remain_amount"`
	StayPolicyRemainAmount  float64   `gorm:"column:stay_policy_remain_amount"`
	CloseRemainAmount       float64   `gorm:"column:close_remain_amount"`
	RefundPartRemainAmount  float64   `gorm:"column:refund_part_remain_amount"`
	ComplaintPolicyPhoneNum int64     `gorm:"column:complaint_policy_phone_num"`
	RegretRefundAmount      float64   `gorm:"column:regret_refund_amount"`
	CallNum                 int64     `gorm:"column:call_num"`
	AllCallNum              int64     `gorm:"column:all_call_num"`
	CallAverage             int64     `gorm:"column:call_average"`
	ComplaintInfo           string    `gorm:"column:complaint_info"`
}

func (AdsCustomerOperationIncallComplaintUser) TableName() string {
	return "ads_customer_operation_incall_complaint_user"
}
