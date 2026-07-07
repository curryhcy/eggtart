package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"time"

	"gorm.io/gorm"
)

var unfinishedTicketStatuses = []model.TicketStatus{
	model.TicketStatusPendingAssign,
	model.TicketStatusPending,
	model.TicketStatusProcessing,
	model.TicketStatusSuspended,
	model.TicketStatusHandover,
}

// TicketMonitorSummaryMetrics 看板汇总指标。
type TicketMonitorSummaryMetrics struct {
	TodayTotal       int64   `gorm:"column:today_total"`
	YesterdayTotal   int64   `gorm:"column:yesterday_total"`
	AvgHandleSeconds float64 `gorm:"column:avg_handle_seconds"`
}

// TicketMonitorDailyCategoryRow 按日+分类统计行。
type TicketMonitorDailyCategoryRow struct {
	StatDate  time.Time `gorm:"column:stat_date"`
	Category1 string    `gorm:"column:category_1"`
	Count     int64     `gorm:"column:count"`
}

// TicketMonitorAgentStatsRow 座席维度工单统计行。
type TicketMonitorAgentStatsRow struct {
	UserID           uint    `gorm:"column:user_id"`
	TodayTotal       int64   `gorm:"column:today_total"`
	UnfinishedCount  int64   `gorm:"column:unfinished_count"`
	AvgHandleSeconds float64 `gorm:"column:avg_handle_seconds"`
}

// TicketMonitorRepository 工单监控数据访问接口。
type TicketMonitorRepository interface {
	GetSummaryMetrics(ctx context.Context, yesterdayStart, todayStart, todayEnd time.Time) (*TicketMonitorSummaryMetrics, error)
	CountUnfinishedTickets(ctx context.Context) (int64, error)
	DailyCategoryCountsBetween(ctx context.Context, start, end time.Time) ([]TicketMonitorDailyCategoryRow, error)
	AgentStatsByUserIDs(ctx context.Context, userIDs []uint, dayStart, dayEnd time.Time) ([]TicketMonitorAgentStatsRow, error)
}

type ticketMonitorRepository struct {
	db *gorm.DB
}

// NewTicketMonitorRepository 创建工单监控仓库实例。
func NewTicketMonitorRepository(db *gorm.DB) TicketMonitorRepository {
	return &ticketMonitorRepository{db: db}
}

// GetSummaryMetrics 一次扫描获取今日/昨日新建量与今日平均处理时长。
func (r *ticketMonitorRepository) GetSummaryMetrics(ctx context.Context, yesterdayStart, todayStart, todayEnd time.Time) (*TicketMonitorSummaryMetrics, error) {
	var metrics TicketMonitorSummaryMetrics
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			SUM(CASE WHEN created_at >= ? AND created_at < ? THEN 1 ELSE 0 END) AS today_total,
			SUM(CASE WHEN created_at >= ? AND created_at < ? THEN 1 ELSE 0 END) AS yesterday_total,
			COALESCE(AVG(CASE
				WHEN status = ?
					AND close_time >= ? AND close_time < ?
					AND first_handle_time IS NOT NULL
				THEN TIMESTAMPDIFF(SECOND, first_handle_time, close_time)
			END), 0) AS avg_handle_seconds
		FROM t_ticket
		WHERE is_deleted = 0
		  AND (
			(created_at >= ? AND created_at < ?)
			OR (status = ? AND close_time >= ? AND close_time < ? AND first_handle_time IS NOT NULL)
		  )
	`, todayStart, todayEnd,
		yesterdayStart, todayStart,
		model.TicketStatusClosed, todayStart, todayEnd,
		yesterdayStart, todayEnd,
		model.TicketStatusClosed, todayStart, todayEnd,
	).Scan(&metrics).Error
	if err != nil {
		return nil, err
	}
	return &metrics, nil
}

func (r *ticketMonitorRepository) CountUnfinishedTickets(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Ticket{}).
		Where("is_deleted = ?", 0).
		Where("status IN ?", unfinishedTicketStatuses).
		Count(&count).Error
	return count, err
}

func (r *ticketMonitorRepository) DailyCategoryCountsBetween(ctx context.Context, start, end time.Time) ([]TicketMonitorDailyCategoryRow, error) {
	var rows []TicketMonitorDailyCategoryRow
	err := r.db.WithContext(ctx).
		Model(&model.Ticket{}).
		Select("DATE(created_at) AS stat_date, category_1, COUNT(*) AS count").
		Where("is_deleted = ?", 0).
		Where("created_at >= ? AND created_at < ?", start, end).
		Group("DATE(created_at), category_1").
		Order("stat_date ASC, count DESC").
		Scan(&rows).Error
	return rows, err
}

func (r *ticketMonitorRepository) AgentStatsByUserIDs(ctx context.Context, userIDs []uint, dayStart, dayEnd time.Time) ([]TicketMonitorAgentStatsRow, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}

	assigneeIDs := make([]uint64, 0, len(userIDs))
	for _, id := range userIDs {
		assigneeIDs = append(assigneeIDs, uint64(id))
	}

	var rows []TicketMonitorAgentStatsRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			assignee_id AS user_id,
			SUM(CASE WHEN created_at >= ? AND created_at < ? THEN 1 ELSE 0 END) AS today_total,
			SUM(CASE WHEN status IN ? THEN 1 ELSE 0 END) AS unfinished_count,
			COALESCE(AVG(CASE
				WHEN status = ?
					AND close_time >= ? AND close_time < ?
					AND first_handle_time IS NOT NULL
				THEN TIMESTAMPDIFF(SECOND, first_handle_time, close_time)
			END), 0) AS avg_handle_seconds
		FROM t_ticket
		WHERE is_deleted = 0
		  AND assignee_id IN ?
		  AND (
			(created_at >= ? AND created_at < ?)
			OR status IN ?
			OR (status = ? AND close_time >= ? AND close_time < ?)
		  )
		GROUP BY assignee_id
	`, dayStart, dayEnd,
		unfinishedTicketStatuses,
		model.TicketStatusClosed, dayStart, dayEnd,
		assigneeIDs,
		dayStart, dayEnd,
		unfinishedTicketStatuses,
		model.TicketStatusClosed, dayStart, dayEnd,
	).Scan(&rows).Error
	return rows, err
}
