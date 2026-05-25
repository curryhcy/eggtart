package model

import "time"

type DepartmentSettlementPolicy struct {
	BaseModel
	DepartmentIDs  string     `json:"department_ids" gorm:"column:department_ids;type:json;not null;comment:部门ID列表JSON"`
	SupplierName   string     `json:"supplier_name" gorm:"type:varchar(128);comment:供应商名称"`
	SettlementMode int        `json:"settlement_mode" gorm:"type:tinyint;not null;comment:结算模式:1-时薪,2-月薪,3-混合"`
	MonthlySalary  *float64   `json:"monthly_salary" gorm:"type:decimal(12,2);comment:月薪(元/月)"`
	DailySalary    *float64   `json:"daily_salary" gorm:"type:decimal(12,2);comment:日薪(元/天)"`
	HourlySalary   *float64   `json:"hourly_salary" gorm:"type:decimal(12,2);comment:时薪(元/小时)"`
	SupplierJSON   string     `json:"supplier_json" gorm:"type:json;not null;comment:供应商结算策略JSON"`
	EffectiveStart time.Time  `json:"effective_start" gorm:"type:date;not null;comment:生效开始日期"`
	EffectiveEnd   *time.Time `json:"effective_end" gorm:"type:date;comment:生效结束日期"`
	Status         int        `json:"status" gorm:"type:tinyint;default:1;comment:状态:0-草稿,1-生效,2-停用"`
	VersionNo      int        `json:"version_no" gorm:"not null;comment:版本号"`
	Remark         string     `json:"remark" gorm:"type:varchar(255);comment:备注"`
	CreatedBy      uint       `json:"created_by" gorm:"not null;comment:创建人ID"`
	CreatedByName  string     `json:"created_by_name" gorm:"type:varchar(64);comment:创建人名称"`
	UpdatedBy      uint       `json:"updated_by" gorm:"not null;comment:更新人ID"`
	UpdatedByName  string     `json:"updated_by_name" gorm:"type:varchar(64);comment:更新人名称"`
}

func (DepartmentSettlementPolicy) TableName() string {
	return "department_settlement_policy"
}

type DepartmentSettlementPolicyLog struct {
	ID            uint       `json:"id" gorm:"primaryKey"`
	SettlementID  uint       `json:"settlement_id" gorm:"column:settlement_id;not null;index;comment:策略ID"`
	DepartmentIDs string     `json:"department_ids" gorm:"column:department_ids;type:json;not null;comment:部门ID列表JSON"`
	OpType        int        `json:"op_type" gorm:"type:tinyint;not null;comment:操作类型:1-创建,2-修改,3-停用,4-删除"`
	BeforeJSON    *string    `json:"before_json" gorm:"type:json;comment:修改前快照"`
	AfterJSON     *string    `json:"after_json" gorm:"type:json;comment:修改后快照"`
	ChangeReason  string     `json:"change_reason" gorm:"type:varchar(255);comment:变更原因"`
	OperatorID    uint       `json:"operator_id" gorm:"not null;index;comment:操作人ID"`
	OperatorName  string     `json:"operator_name" gorm:"type:varchar(64);comment:操作人名称"`
	TraceID       string     `json:"trace_id" gorm:"type:varchar(64);comment:链路追踪ID"`
	OperatedAt    time.Time  `json:"operated_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP"`
	CreatedAt     time.Time  `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP"`
	IsDeleted     bool       `json:"-" gorm:"column:is_deleted;default:0;index"`
	DeletedAt     *time.Time `json:"-" gorm:"column:deleted_at;index"`
}

func (DepartmentSettlementPolicyLog) TableName() string {
	return "department_settlement_policy_log"
}
