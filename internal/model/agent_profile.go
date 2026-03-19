package model

// AgentProfile 客服坐席档案表
// 存储客服角色的专属配置字段
type AgentProfile struct {
	AuditModel
	UserID               uint `json:"user_id" gorm:"type:bigint unsigned;not null;uniqueIndex:idx_user_id;comment:用户ID"`
	AcceptOrderSwitch    int  `json:"accept_order_switch" gorm:"type:tinyint(1);default:0;comment:接单开关 0=关闭 1=开启"`
	MaxUnfinishedTickets int  `json:"max_unfinished_tickets" gorm:"type:int;default:10;comment:单人未完结工单上限"`
	EmergencyPriority    int  `json:"emergency_priority" gorm:"type:tinyint(1);default:1;comment:紧急程度优先级 1=普通 2=高 3=紧急"`
	DailyMaxTickets      int  `json:"daily_max_tickets" gorm:"type:int;default:50;comment:每日接单上限"`
	AutoAssignEnabled    int  `json:"auto_assign_enabled" gorm:"type:tinyint(1);default:1;comment:自动分配开关 0=关闭 1=开启"`
}

// TableName 指定表名
func (AgentProfile) TableName() string {
	return "agent_profiles"
}
