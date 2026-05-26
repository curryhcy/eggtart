package model

import "time"

// WorkbenchCallFavorite 工作台通话收藏记录
// 同一个用户+main_id 仅保留一条记录，取消收藏通过软删除实现。
type WorkbenchCallFavorite struct {
	ID        uint64     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	UserID    uint       `json:"user_id" gorm:"column:user_id;not null;index:idx_user_deleted_updated,priority:1;index:uk_user_main,unique,priority:1;comment:收藏用户ID"`
	MainID    string     `json:"main_id" gorm:"column:main_id;type:varchar(128);not null;index:idx_main_deleted,priority:1;index:uk_user_main,unique,priority:2;comment:通话主ID"`
	CreatedAt time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time  `json:"updated_at" gorm:"column:updated_at;autoUpdateTime;index:idx_user_deleted_updated,priority:3,sort:desc"`
	IsDeleted int8       `json:"-" gorm:"column:is_deleted;type:tinyint;default:0;index:idx_user_deleted_updated,priority:2;index:idx_main_deleted,priority:2;comment:是否删除：0=否 1=是"`
	DeletedAt *time.Time `json:"-" gorm:"column:deleted_at"`
}

func (WorkbenchCallFavorite) TableName() string {
	return "t_workbench_call_favorite"
}
