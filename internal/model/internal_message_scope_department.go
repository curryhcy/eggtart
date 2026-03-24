package model

import "time"

// InternalMessageScopeDepartment 站内信播报范围-部门关联表
// message_id 关联 t_internal_message.message_id。
type InternalMessageScopeDepartment struct {
	ID           uint64    `json:"id" gorm:"primaryKey;autoIncrement;comment:主键ID"`
	MessageID    string    `json:"messageId" gorm:"column:message_id;type:varchar(64);not null;index:idx_message_id;comment:消息ID"`
	DepartmentID uint      `json:"departmentId" gorm:"column:department_id;not null;index:idx_department_id;comment:部门ID"`
	CreatedAt    time.Time `json:"createdAt" gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt    time.Time `json:"updatedAt" gorm:"column:updated_at;type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
	IsDeleted    int8      `json:"isDeleted" gorm:"column:is_deleted;type:tinyint;not null;default:0;index:idx_is_deleted;comment:软删除"`
}

func (InternalMessageScopeDepartment) TableName() string {
	return "t_internal_message_scope_department"
}
