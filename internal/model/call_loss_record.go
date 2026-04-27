package model

import "time"

// CallLossRecord 呼损通话记录
// 对应表：t_call_loss_record
type CallLossRecord struct {
	ID               uint64     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	MainID           string     `json:"main_id" gorm:"column:main_id;type:varchar(128);not null;comment:主通话ID"`
	CustomerPhone    string     `json:"customer_phone" gorm:"column:customer_phone;type:varchar(32);not null;comment:客户号"`
	TrunkNumber      string     `json:"trunk_number" gorm:"column:trunk_number;type:varchar(64);comment:中继号"`
	InboundIVR       string     `json:"inbound_ivr" gorm:"column:inbound_ivr;type:varchar(128);comment:呼入IVR（名称分类）"`
	LastCallResult   int8       `json:"last_call_result" gorm:"column:last_call_result;type:tinyint;not null;default:0;comment:最近呼叫结果：1-接通，2-未接通，3-IVR放弃，4-其他"`
	StartTime        time.Time  `json:"start_time" gorm:"column:start_time;not null;comment:开始时间"`
	TotalDuration    int        `json:"total_duration" gorm:"column:total_duration;type:int;not null;default:0;comment:累计时长（秒）"`
	CalledSkillGroup string     `json:"called_skill_group" gorm:"column:called_skill_group;type:varchar(128);comment:被呼叫技能组"`
	CalledSeat       string     `json:"called_seat" gorm:"column:called_seat;type:varchar(128);comment:被呼叫坐席"`
	CallLossCount    int        `json:"call_loss_count" gorm:"column:call_loss_count;type:int;not null;default:0;comment:呼损次数"`
	FollowStatus     int8       `json:"follow_status" gorm:"column:follow_status;type:tinyint;not null;default:0;comment:跟进状态：0-未跟进，1-跟进中，2-已完成"`
	FollowUserID     *uint64    `json:"follow_user_id" gorm:"column:follow_user_id;comment:跟进人ID（分配后才有）"`
	FollowUserName   string     `json:"follow_user_name" gorm:"column:follow_user_name;type:varchar(64);comment:跟进人姓名"`
	Remark           string     `json:"remark" gorm:"column:remark;type:varchar(512);comment:备注"`
	CreatedAt        time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt        time.Time  `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
	IsDeleted        int8       `json:"-" gorm:"column:is_deleted;type:tinyint;default:0;index;comment:软删除标志：0-未删除，1-已删除"`
	DeletedAt        *time.Time `json:"-" gorm:"column:deleted_at;index"`
}

func (CallLossRecord) TableName() string {
	return "t_call_loss_record"
}
