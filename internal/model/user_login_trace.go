package model

import "time"

// UserLoginTrace 用户登录轨迹（记录初始化与IP变更，便于排查异地登录）
type UserLoginTrace struct {
	ID             uint64    `json:"id" gorm:"primaryKey;autoIncrement;comment:主键ID"`
	UserID         uint64    `json:"userId" gorm:"column:user_id;not null;index:idx_user_time,priority:1;comment:用户ID"`
	Username       string    `json:"username" gorm:"column:username;type:varchar(64);not null;default:'';comment:用户名"`
	DepartmentID   uint      `json:"departmentId" gorm:"column:department_id;not null;default:0;index:idx_dept_time,priority:1;comment:部门ID"`
	DepartmentName string    `json:"departmentName" gorm:"column:department_name;type:varchar(100);not null;default:'';comment:部门名称"`
	FromIP         string    `json:"fromIp" gorm:"column:from_ip;type:varchar(64);not null;default:'';comment:变更前IP"`
	ToIP           string    `json:"toIp" gorm:"column:to_ip;type:varchar(64);not null;default:'';comment:变更后IP"`
	EventType      string    `json:"eventType" gorm:"column:event_type;type:varchar(32);not null;default:'poll';comment:事件类型:init/ip_change"`
	LoginAt        time.Time `json:"loginAt" gorm:"column:login_at;type:datetime;not null;index:idx_user_time,priority:2;index:idx_dept_time,priority:2;comment:触发时间"`
	CreatedAt      time.Time `json:"createdAt" gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP"`
}

func (UserLoginTrace) TableName() string {
	return "t_user_login_trace"
}
