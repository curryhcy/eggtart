package model

import (
	"encoding/json"
	"fmt"
	"time"
)

// TicketAttachment 工单附件
// 注意：该表不含 updated_at / updated_by 字段，因此不嵌入 AuditModel/BaseModel。
type TicketAttachment struct {
	ID         uint64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键ID"`
	TicketID   uint64     `json:"ticket_id" gorm:"not null;index:idx_ticket_id_deleted;comment:工单ID，关联 t_ticket.id"`
	FileName   string     `json:"file_name" gorm:"type:varchar(255);not null;comment:附件原始名称"`
	FileURL    string     `json:"file_url" gorm:"type:varchar(1024);not null;comment:附件URL（如腾讯云COS地址）"`
	FileURLMD5 string     `json:"file_url_md5" gorm:"type:varchar(32);not null;comment:file_url 的 MD5，用于快速比对/去重查询"`
	FileSize   int64      `json:"file_size" gorm:"not null;default:0;comment:文件大小（字节）"`
	CreatedBy  uint64     `json:"created_by" gorm:"comment:上传人ID"`
	CreatedAt  time.Time  `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	IsDeleted  bool       `json:"-" gorm:"column:is_deleted;default:0;index:idx_ticket_id_deleted;comment:是否删除：0=否 1=是"`
	DeletedAt  *time.Time `json:"-" gorm:"column:deleted_at;comment:删除时间"`
}

// TableName 指定表名
func (TicketAttachment) TableName() string {
	return "t_ticket_attachment"
}

// ==================== 实现 Loggable 接口 ====================

// GetBizID 获取业务ID
func (a *TicketAttachment) GetBizID() string {
	return fmt.Sprintf("%d", a.ID)
}

// GetBizNo 获取业务编号（关联工单ID，便于按工单查询操作日志）
func (a *TicketAttachment) GetBizNo() string {
	return fmt.Sprintf("%d", a.TicketID)
}

// GetModule 获取业务模块
func (a *TicketAttachment) GetModule() LogModule {
	return LogModuleTicketAttachment
}

// ToJSON 转换为JSON
func (a *TicketAttachment) ToJSON() (string, error) {
	bytes, err := json.Marshal(a)
	if err != nil {
		return "", fmt.Errorf("marshal ticket attachment to json failed: %w", err)
	}
	return string(bytes), nil
}
