package model

type Department struct {
	BaseModel
	Name        string `json:"name" gorm:"type:varchar(100);not null;comment:部门名称"`
	ParentID    uint   `json:"parent_id" gorm:"comment:上级部门ID"`
	Description string `json:"description" gorm:"type:varchar(255);comment:描述"`
}

// TableName 指定表名
func (Department) TableName() string {
	return "departments"
}
