package model

import "time"

// RecordingRetryTask 录音拉取/上传失败后的补偿任务。
type RecordingRetryTask struct {
	ID            uint64     `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	MainID        string     `json:"main_id" gorm:"column:main_id;type:varchar(64);not null;default:'';uniqueIndex:uk_main_id"`
	RecordFile    string     `json:"record_file" gorm:"column:record_file;type:varchar(512);not null;default:''"`
	Status        int8       `json:"status" gorm:"column:status;type:tinyint;not null;default:0"`
	LastErrorCode string     `json:"last_error_code" gorm:"column:last_error_code;type:varchar(64);not null;default:''"`
	LastErrorMsg  string     `json:"last_error_msg" gorm:"column:last_error_msg;type:varchar(1024);not null;default:''"`
	LastErrorAt   *time.Time `json:"last_error_at" gorm:"column:last_error_at"`
	Payload       *string    `json:"payload" gorm:"column:payload;type:json"`
	CreatedAt     time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time  `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func (RecordingRetryTask) TableName() string {
	return "t_recording_retry_task"
}
