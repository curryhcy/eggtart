package model

type UserRole struct {
	BaseModel
	UserID uint `json:"user_id" gorm:"comment:用户ID"`
	RoleID uint `json:"role_id" gorm:"comment:角色ID"`
}

// TableName 指定表名
func (UserRole) TableName() string {
	return "user_roles"
}
