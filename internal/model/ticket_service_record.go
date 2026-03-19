package model

import (
	"encoding/json"
	"fmt"
	"time"
)

// ServiceRecordType 服务记录类型
type ServiceRecordType int

const (
	ServiceRecordTypeManual   ServiceRecordType = 1 // 手动记录
	ServiceRecordTypeUpload   ServiceRecordType = 2 // 上传录音
	ServiceRecordTypeOutbound ServiceRecordType = 3 // 外呼记录
)

// TicketServiceRecord 工单服务记录表
type TicketServiceRecord struct {
	ID uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`

	// 服务记录编号：SR + 时间戳 + 随机数
	RecordNo string `json:"record_no" gorm:"type:varchar(32);not null;uniqueIndex:idx_record_no;comment:服务记录编号"`

	// 关联工单
	TicketID uint64 `json:"ticket_id" gorm:"not null;index:idx_ticket_id;comment:关联工单ID"`

	// 关联通话ID（外呼记录时使用）
	CallID string `json:"call_id" gorm:"type:varchar(64);comment:关联通话ID"`

	// 记录类型
	RecordType ServiceRecordType `json:"record_type" gorm:"type:tinyint;not null;comment:记录类型:1-手动记录,2-上传录音,3-外呼记录"`

	// 通话信息
	IsAnswered int `json:"is_answered" gorm:"type:tinyint;default:1;comment:是否接听:0-否,1-是"`
	Duration   int `json:"duration" gorm:"comment:通话时长(秒)"`

	// 录音信息
	RecordingURL  string `json:"recording_url" gorm:"type:varchar(512);comment:录音URL"`
	RecordingName string `json:"recording_name" gorm:"type:varchar(255);comment:录音文件名"`

	// 备注
	Remark string `json:"remark" gorm:"type:text;comment:备注"`

	// 操作人信息（创建和更新都记录）
	OperatorName string    `json:"operator_name" gorm:"type:varchar(64);not null;comment:操作人姓名"`
	OperatorID   uint64    `json:"operator_id" gorm:"comment:操作人ID"`
	CreatedAt    time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;comment:更新时间"`
}

// TableName 指定表名
func (TicketServiceRecord) TableName() string {
	return "t_ticket_service_record"
}

// GetRecordTypeName 获取记录类型名称
func (t ServiceRecordType) GetRecordTypeName() string {
	switch t {
	case ServiceRecordTypeManual:
		return "手动记录"
	case ServiceRecordTypeUpload:
		return "上传录音"
	case ServiceRecordTypeOutbound:
		return "外呼记录"
	default:
		return "未知"
	}
}

// IsAnsweredBool 获取是否接听布尔值
func (r *TicketServiceRecord) IsAnsweredBool() bool {
	return r.IsAnswered == 1
}

// ==================== 实现 Loggable 接口 ====================

// GetBizID 获取业务ID
func (t *TicketServiceRecord) GetBizID() string {
	return fmt.Sprintf("%d", t.ID)
}

// GetBizNo 获取业务编号
func (t *TicketServiceRecord) GetBizNo() string {
	return t.RecordNo
}

// GetModule 获取业务模块
func (t *TicketServiceRecord) GetModule() LogModule {
	return LogModuleServiceRecord
}

// ToJSON 转换为JSON
func (t *TicketServiceRecord) ToJSON() (string, error) {
	bytes, err := json.Marshal(t)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
