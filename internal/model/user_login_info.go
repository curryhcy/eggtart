package model

import "time"

// UserLoginInfo 用户登录心跳快照（每个用户一条，持续覆盖最后一次 poll 信息）
type UserLoginInfo struct {
	ID             uint64    `json:"id" gorm:"primaryKey;autoIncrement;comment:主键ID"`
	UserID         uint64    `json:"userId" gorm:"column:user_id;not null;uniqueIndex:uk_user_id;comment:用户ID"`
	Username       string    `json:"username" gorm:"column:username;type:varchar(64);not null;default:'';comment:用户名"`
	DepartmentID   uint      `json:"departmentId" gorm:"column:department_id;not null;default:0;index:idx_department_id;comment:部门ID"`
	DepartmentName string    `json:"departmentName" gorm:"column:department_name;type:varchar(100);not null;default:'';comment:部门名称"`
	LastLoginIP    string    `json:"lastLoginIp" gorm:"column:last_login_ip;type:varchar(64);not null;default:'';comment:最后一次登录IP(轮询IP)"`
	LastLoginAt    time.Time `json:"lastLoginAt" gorm:"column:last_login_at;type:datetime;not null;index:idx_last_login_at;comment:最后一次登录时间(轮询时间)"`
	CreatedAt      time.Time `json:"createdAt" gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt      time.Time `json:"updatedAt" gorm:"column:updated_at;type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
}

func (UserLoginInfo) TableName() string {
	return "t_user_login_info"
}
