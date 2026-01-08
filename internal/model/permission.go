package model

type Permission struct {
	BaseModel
	Name     string `json:"name" gorm:"type:varchar(50);not null;comment:权限名称"`
	Type     string `json:"type" gorm:"type:varchar(20);not null;comment:权限类型: route/permission"`
	Code     string `json:"code" gorm:"type:varchar(50);unique;not null;comment:权限唯一标识"`
	URL      string `json:"url" gorm:"type:varchar(255);comment:路由地址或接口路径"`
	Icon     string `json:"icon" gorm:"type:varchar(50);comment:菜单图标"`
	ParentID uint   `json:"parent_id" gorm:"comment:父级权限ID"`
	Status   int    `json:"status" gorm:"default:1;comment:状态 0=禁用 1=启用"`
}

// TableName 指定表名
func (Permission) TableName() string {
	return "permissions"
}
