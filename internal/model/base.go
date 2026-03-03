package model

import (
	"time"

	"gorm.io/gorm"
)

type BaseModel struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	IsDeleted bool           `json:"-" gorm:"column:is_deleted;default:0;index;comment:软删除标志：0-未删除，1-已删除"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

func (b *BaseModel) BeforeUpdate(tx *gorm.DB) (err error) {
	tx.Statement.Omit("created_at")
	return
}
