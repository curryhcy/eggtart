package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ClinkCdrIbAgentDetailRepository 呼入记录明细仓储。
type ClinkCdrIbAgentDetailRepository interface {
	BatchUpsert(ctx context.Context, rows []model.ClinkCdrIbAgentDetail) error
}

type clinkCdrIbAgentDetailRepository struct {
	db *gorm.DB
}

func NewClinkCdrIbAgentDetailRepository(db *gorm.DB) ClinkCdrIbAgentDetailRepository {
	return &clinkCdrIbAgentDetailRepository{db: db}
}

func (r *clinkCdrIbAgentDetailRepository) BatchUpsert(ctx context.Context, rows []model.ClinkCdrIbAgentDetail) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "unique_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"main_unique_id",
			"qno",
			"qname",
			"cno",
			"client_name",
			"client_number",
			"client_number_area_code",
			"client_number_region",
			"bridge_status",
			"bridge_status_detail",
			"sip_cause_desc",
			"on_hook_source",
			"agent_answer_in_time",
			"detail_call_type",
			"call_id",
			"webrtc_call_id",
			"record_file",
			"start_time",
			"ring_time",
			"ib_ringing_duration",
			"answer_time",
			"offhook_time",
			"say_voice_duration",
			"ivr_name",
			"end_time",
			"bridge_duration",
			"customer_number",
			"customer_number_encrypt",
			"customer_province",
			"customer_city",
			"display_number",
			"display_number_area_code",
			"display_number_region",
			"hotline",
			"hotline_name",
			"remember",
			"bind_type",
			"updated_at",
		}),
	}).Create(&rows).Error
}
