package model

// DepartmentLoginIPConfig stores the exact login IP addresses allowed for one department.
type DepartmentLoginIPConfig struct {
	BaseModel
	DepartmentID uint   `json:"department_id" gorm:"not null;uniqueIndex:uk_department_login_ip_department;comment:部门ID"`
	IPList       string `json:"ip_list" gorm:"type:text;not null;comment:允许登录的IP列表，英文逗号分隔"`
}

// TableName specifies the database table name.
func (DepartmentLoginIPConfig) TableName() string {
	return "department_login_ip_configs"
}
