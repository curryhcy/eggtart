package model

import "time"

// AbnormalLoginIP records a successful login from an IP outside the department allowlist.
type AbnormalLoginIP struct {
	ID                uint64    `json:"id" gorm:"primaryKey;autoIncrement;comment:主键ID"`
	UserID            uint      `json:"userId" gorm:"column:user_id;not null;index:idx_user_login_at,priority:1;comment:用户ID"`
	Username          string    `json:"username" gorm:"column:username;type:varchar(64);not null;default:'';comment:登录账号"`
	AgentName         string    `json:"agentName" gorm:"column:agent_name;type:varchar(64);not null;default:'';comment:坐席姓名"`
	DepartmentID      uint      `json:"departmentId" gorm:"column:department_id;not null;default:0;index:idx_department_login_at,priority:1;comment:部门ID"`
	DepartmentName    string    `json:"departmentName" gorm:"column:department_name;type:varchar(100);not null;default:'';comment:部门名称"`
	IPAddress         string    `json:"ipAddress" gorm:"column:ip_address;type:varchar(64);not null;default:'';comment:异常IP地址"`
	IPAddressLocation string    `json:"ipAddressLocation" gorm:"column:ip_address_location;type:varchar(255);not null;default:'';comment:IP归属地"`
	RoleNames         string    `json:"-" gorm:"column:role_names;type:json;not null;comment:角色名称JSON"`
	LoginAt           time.Time `json:"loginAt" gorm:"column:login_at;type:datetime;not null;index:idx_user_login_at,priority:2;index:idx_department_login_at,priority:2;comment:登录时间"`
	CreatedAt         time.Time `json:"createdAt" gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP"`
}

func (AbnormalLoginIP) TableName() string { return "t_abnormal_login_ip" }
