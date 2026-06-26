package model

type UserRole struct {
	BaseModel
	UserID uint `json:"user_id" gorm:"index:idx_user_roles_user_deleted,priority:1;index:idx_user_roles_role_user_deleted,priority:2;comment:用户ID"`
	RoleID uint `json:"role_id" gorm:"index:idx_user_roles_role_user_deleted,priority:1;comment:角色ID"`
}

// TableName 指定表名
func (UserRole) TableName() string {
	return "user_roles"
}
