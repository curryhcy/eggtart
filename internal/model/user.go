package model

type User struct {
	BaseModel
	Username      string   `json:"username" gorm:"type:varchar(50);not null;unique;comment:登录用户名"`
	Password      string   `json:"password" gorm:"type:varchar(255);not null;comment:加密后的密码"`
	Nickname      string   `json:"nickname" gorm:"type:varchar(50);comment:昵称"`
	Email         string   `json:"email" gorm:"type:varchar(100);comment:邮箱"`
	Phone         string   `json:"phone" gorm:"type:varchar(20);comment:手机号"`
	UserIDCard    string   `json:"user_id_card" gorm:"column:user_id_card;type:varchar(64);not null;default:'';comment:用户身份证"`
	SeatLevel     string   `json:"seat_level" gorm:"type:varchar(16);comment:坐席等级"`
	DepartmentID  uint     `json:"department_id" gorm:"index:idx_users_department_status,priority:1;comment:所属部门ID"`
	Status        int      `json:"status" gorm:"type:tinyint(1);default:1;index:idx_users_department_status,priority:2;comment:状态 0=禁用 1=启用"`
	Qnos          []string `json:"qnos" gorm:"type:json;serializer:json;comment:员工组"`
	UserPhoto     string   `json:"user_photo" gorm:"column:user_photo;type:varchar(255);comment:用户相片URL"`
	SyncToMilkTea bool     `json:"sync_to_milk_tea" gorm:"type:tinyint(1);default:0;comment:是否已同步奶茶 0=否 1=是"`
	IsTeamLeader  int      `json:"is_team_leader" gorm:"type:tinyint(1);default:0;comment:是否为班组长 0=否 1=是"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}
