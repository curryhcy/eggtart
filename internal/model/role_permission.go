package model

type RolePermission struct {
	BaseModel
	RoleID       uint `json:"role_id" gorm:"comment:角色ID"`
	PermissionID uint `json:"permission_id" gorm:"comment:权限ID"`
}

// TableName 指定表名
func (RolePermission) TableName() string {
	return "role_permissions"
}
