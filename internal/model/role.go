package model

type Role struct {
	BaseModel
	Name        string `json:"name" gorm:"type:varchar(50);not null;comment:角色名称"`
	Code        string `json:"code" gorm:"type:varchar(50);unique;not null;comment:角色标识"`
	Description string `json:"description" gorm:"type:varchar(255);comment:角色描述"`
	Status      int    `json:"status" gorm:"default:1;comment:状态 0=禁用 1=启用"`
}

// TableName 指定表名
func (Role) TableName() string {
	return "roles"
}
