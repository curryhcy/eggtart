//nolint:all
package dao

import (
	"context"
	"errors"
	"fmt"
	"time"

	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"

	"gorm.io/gorm"
)

type OperationEffectivenessDorisRepository interface {
	FindByAgentEmailAndStartRange(ctx context.Context, agentEmail string, start, end time.Time) ([]model.PayCustomServiceOperationEffectivenessInfoDWS, error)
	FindTopRankByStartRange(ctx context.Context, start, end time.Time, rankType string, limit int) ([]model.PayCustomServiceOperationEffectivenessInfoDWS, error)
	FindMyRankByStartRange(ctx context.Context, start, end time.Time, rankType, agentEmail string) (*OperationEffectivenessMyRankRow, error)
	FindMyMetricRankByStartRange(ctx context.Context, start, end time.Time, metricType, agentEmail string) (*OperationEffectivenessMetricRankRow, error)
	FindMyRankByStartRangeInDepartment(ctx context.Context, start, end time.Time, rankType, agentEmail, agentName string) (*OperationEffectivenessMyRankRow, error)
	FindMyMetricRankByStartRangeInDepartment(ctx context.Context, start, end time.Time, metricType, agentEmail, agentName string) (*OperationEffectivenessMetricRankRow, error)
}

type OperationEffectivenessMyRankRow struct {
	Rank        int64   `gorm:"column:rank_no"`
	Total       int64   `gorm:"column:total_count"`
	SavedAmount float64 `gorm:"column:saved_amount"`
	InboundCnt  int64   `gorm:"column:inbound_cnt"`
}

type OperationEffectivenessMetricRankRow struct {
	Rank        int64   `gorm:"column:rank_no"`
	Total       int64   `gorm:"column:total_count"`
	MetricValue float64 `gorm:"column:metric_value"`
}

type operationEffectivenessDorisRepository struct {
	db *gorm.DB
}

func getMetricQueryParts(metricType string) (metricExpr, havingExpr, orderExpr string, err error) {
	switch metricType {
	case "inbound":
		return "SUM(picked_up_calls)", "SUM(picked_up_calls) > 0", "metric_value DESC, agent_email ASC", nil
	case "hourly":
		return "CASE WHEN SUM(total_duration) > 0 THEN SUM(picked_up_calls) / (SUM(total_duration) / 3600.0) ELSE 0 END",
			"CASE WHEN SUM(total_duration) > 0 THEN SUM(picked_up_calls) / (SUM(total_duration) / 3600.0) ELSE 0 END > 0",
			"metric_value DESC, agent_email ASC", nil
	case "complaint":
		return "SUM(complain_cnt)", "SUM(complain_cnt) > 0", "metric_value DESC, agent_email ASC", nil
	case "save_efficiency":
		return "CASE WHEN SUM(daily_total_oped_amount) > 0 THEN SUM(daily_total_saved_amount) / SUM(daily_total_oped_amount) ELSE 0 END",
			"CASE WHEN SUM(daily_total_oped_amount) > 0 THEN SUM(daily_total_saved_amount) / SUM(daily_total_oped_amount) ELSE 0 END > 0",
			"metric_value DESC, agent_email ASC", nil
	case "regret_rate":
		return "CASE WHEN SUM(daily_total_saved_amount) > 0 THEN SUM(regret_amount) / SUM(daily_total_saved_amount) ELSE 0 END",
			"SUM(daily_total_saved_amount) > 0",
			"metric_value ASC, agent_email ASC", nil
	default:
		return "", "", "", errors.New("invalid metric type")
	}
}

func NewOperationEffectivenessDorisRepository() OperationEffectivenessDorisRepository {
	return &operationEffectivenessDorisRepository{db: database.GetDorisDB()}
}

func (r *operationEffectivenessDorisRepository) FindByAgentEmailAndStartRange(ctx context.Context, agentEmail string, start, end time.Time) ([]model.PayCustomServiceOperationEffectivenessInfoDWS, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}

	var rows []model.PayCustomServiceOperationEffectivenessInfoDWS
	err := r.db.WithContext(ctx).
		Table((model.PayCustomServiceOperationEffectivenessInfoDWS{}).TableName()).
		Where("agent_email = ?", agentEmail).
		Where("start_dt >= ? AND start_dt <= ?", start, end).
		Order("start_dt DESC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *operationEffectivenessDorisRepository) FindTopRankByStartRange(ctx context.Context, start, end time.Time, rankType string, limit int) ([]model.PayCustomServiceOperationEffectivenessInfoDWS, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}

	if limit <= 0 {
		limit = 20
	}

	if rankType != "today" && rankType != "week" && rankType != "month" {
		return nil, errors.New("invalid rank type")
	}

	savedAmountExpr := "MAX(daily_total_saved_amount)"
	finalSavedSeqExpr := "MAX(final_saved_sequence_amount)"
	if rankType == "week" {
		savedAmountExpr = "MAX(weekly_total_saved_amount)"
		finalSavedSeqExpr = "MAX(final_saved_sequence_amount)"
	}
	if rankType == "month" {
		savedAmountExpr = "SUM(daily_total_saved_amount)"
		finalSavedSeqExpr = "SUM(final_saved_sequence_amount)"
	}

	var rows []model.PayCustomServiceOperationEffectivenessInfoDWS
	query := fmt.Sprintf(`
	WITH base AS (
		SELECT
			start_dt,
			name,
			agent_email,
			agent_name,
			daily_total_saved_amount,
			weekly_total_saved_amount,
			final_saved_sequence_amount,
			inbound_cnt,
			COALESCE(NULLIF(agent_email, ''), NULLIF(agent_name, ''), NULLIF(name, '')) AS rank_key
		FROM %s
		WHERE start_dt >= ? AND start_dt <= ?
	), agg AS (
		SELECT
			MAX(start_dt) AS start_dt,
			MAX(name) AS name,
			MAX(agent_email) AS agent_email,
			MAX(agent_name) AS agent_name,
			%s AS total_saved_amount,
			%s AS final_saved_sequence_amount,
			SUM(inbound_cnt) AS inbound_cnt,
			rank_key
		FROM base
		WHERE rank_key IS NOT NULL
		GROUP BY rank_key
	)
	SELECT
		start_dt,
		name,
		agent_email,
		agent_name,
		total_saved_amount,
		final_saved_sequence_amount,
		inbound_cnt
	FROM agg
	WHERE total_saved_amount > 0
	ORDER BY total_saved_amount DESC, inbound_cnt ASC, total_saved_amount DESC, agent_email ASC
	LIMIT %d
	`, (model.PayCustomServiceOperationEffectivenessInfoDWS{}).TableName(), savedAmountExpr, finalSavedSeqExpr, limit)

	err := r.db.WithContext(ctx).Raw(query, start, end).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *operationEffectivenessDorisRepository) FindMyRankByStartRange(ctx context.Context, start, end time.Time, rankType, agentEmail string) (*OperationEffectivenessMyRankRow, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}
	if rankType != "today" && rankType != "week" && rankType != "month" {
		return nil, errors.New("invalid rank type")
	}
	if agentEmail == "" {
		return nil, errors.New("agent email is required")
	}

	savedAmountExpr := "MAX(daily_total_saved_amount)"
	if rankType == "week" {
		savedAmountExpr = "MAX(weekly_total_saved_amount)"
	}
	if rankType == "month" {
		savedAmountExpr = "SUM(daily_total_saved_amount)"
	}

	query := fmt.Sprintf(`
		WITH base AS (
			SELECT
				start_dt,
				agent_email,
				agent_name,
				name,
				daily_total_saved_amount,
				weekly_total_saved_amount,
				inbound_cnt,
				COALESCE(NULLIF(agent_email, ''), NULLIF(agent_name, ''), NULLIF(name, '')) AS rank_key
			FROM %s
			WHERE start_dt >= ? AND start_dt <= ?
		), agg AS (
			SELECT
				MAX(agent_email) AS agent_email,
				%s AS saved_amount,
				SUM(inbound_cnt) AS inbound_cnt
			FROM base
			WHERE rank_key IS NOT NULL
			GROUP BY rank_key
			HAVING %s > 0
		), ranked AS (
    SELECT
        agent_email,
        saved_amount,
        inbound_cnt,
        ROW_NUMBER() OVER (ORDER BY saved_amount DESC, inbound_cnt ASC, saved_amount DESC, agent_email ASC) AS rank_no,
        COUNT(1) OVER () AS total_count
    FROM agg
)
SELECT rank_no, total_count, saved_amount, inbound_cnt
FROM ranked
WHERE agent_email = ?
LIMIT 1
`, (model.PayCustomServiceOperationEffectivenessInfoDWS{}).TableName(), savedAmountExpr, savedAmountExpr)

	var row OperationEffectivenessMyRankRow
	err := r.db.WithContext(ctx).Raw(query, start, end, agentEmail).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.Total == 0 {
		return nil, nil
	}
	return &row, nil
}

func (r *operationEffectivenessDorisRepository) FindMyMetricRankByStartRange(ctx context.Context, start, end time.Time, metricType, agentEmail string) (*OperationEffectivenessMetricRankRow, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}
	if agentEmail == "" {
		return nil, errors.New("agent email is required")
	}

	metricExpr, havingExpr, orderExpr, err := getMetricQueryParts(metricType)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
WITH base AS (
    SELECT
        start_dt,
        agent_email,
        agent_name,
        name,
		daily_total_saved_amount,
		daily_total_oped_amount,
		regret_amount,
		picked_up_calls,
		complain_cnt,
		total_duration,
        COALESCE(NULLIF(agent_email, ''), NULLIF(agent_name, ''), NULLIF(name, '')) AS rank_key
    FROM %s
    WHERE start_dt >= ? AND start_dt <= ?
), agg AS (
    SELECT
        MAX(agent_email) AS agent_email,
        %s AS metric_value
    FROM base
    WHERE rank_key IS NOT NULL
    GROUP BY rank_key
	HAVING %s
), ranked AS (
    SELECT
        agent_email,
        metric_value,
		ROW_NUMBER() OVER (ORDER BY %s) AS rank_no,
        COUNT(1) OVER () AS total_count
    FROM agg
)
SELECT rank_no, total_count, metric_value
FROM ranked
WHERE agent_email = ?
LIMIT 1
`, (model.PayCustomServiceOperationEffectivenessInfoDWS{}).TableName(), metricExpr, havingExpr, orderExpr)

	var row OperationEffectivenessMetricRankRow
	err = r.db.WithContext(ctx).Raw(query, start, end, agentEmail).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.Total == 0 {
		return nil, nil
	}
	return &row, nil
}

func (r *operationEffectivenessDorisRepository) FindMyMetricRankByStartRangeInDepartment(ctx context.Context, start, end time.Time, metricType, agentEmail, agentName string) (*OperationEffectivenessMetricRankRow, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}
	if agentEmail == "" {
		return nil, errors.New("agent email is required")
	}
	if agentName == "" {
		return nil, nil
	}

	metricExpr, havingExpr, orderExpr, err := getMetricQueryParts(metricType)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
WITH base AS (
    SELECT
        start_dt,
        agent_email,
        agent_name,
        name,
		daily_total_saved_amount,
		daily_total_oped_amount,
		regret_amount,
        picked_up_calls,
		complain_cnt,
        total_duration,
        COALESCE(NULLIF(agent_email, ''), NULLIF(agent_name, ''), NULLIF(name, '')) AS rank_key
    FROM %s
    WHERE start_dt >= ? AND start_dt <= ?
), agg AS (
    SELECT
        MAX(agent_email) AS agent_email,
        MAX(agent_name) AS agent_name,
        %s AS metric_value
    FROM base
    WHERE rank_key IS NOT NULL
    GROUP BY rank_key
	HAVING %s
), ranked AS (
    SELECT
        agent_email,
        metric_value,
		ROW_NUMBER() OVER (ORDER BY %s) AS rank_no,
        COUNT(1) OVER () AS total_count
    FROM agg
    WHERE agent_name = ?
)
SELECT rank_no, total_count, metric_value
FROM ranked
WHERE agent_email = ?
LIMIT 1
`, (model.PayCustomServiceOperationEffectivenessInfoDWS{}).TableName(), metricExpr, havingExpr, orderExpr)

	var row OperationEffectivenessMetricRankRow
	err = r.db.WithContext(ctx).Raw(query, start, end, agentName, agentEmail).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.Total == 0 {
		return nil, nil
	}
	return &row, nil
}

func (r *operationEffectivenessDorisRepository) FindMyRankByStartRangeInDepartment(ctx context.Context, start, end time.Time, rankType, agentEmail, agentName string) (*OperationEffectivenessMyRankRow, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}
	if rankType != "today" && rankType != "week" && rankType != "month" {
		return nil, errors.New("invalid rank type")
	}
	if agentEmail == "" {
		return nil, errors.New("agent email is required")
	}
	if agentName == "" {
		return nil, nil
	}

	savedAmountExpr := "MAX(daily_total_saved_amount)"
	if rankType == "week" {
		savedAmountExpr = "MAX(weekly_total_saved_amount)"
	}
	if rankType == "month" {
		savedAmountExpr = "SUM(daily_total_saved_amount)"
	}

	query := fmt.Sprintf(`
WITH base AS (
    SELECT
        start_dt,
        agent_email,
        agent_name,
        name,
        daily_total_saved_amount,
        weekly_total_saved_amount,
        inbound_cnt,
        COALESCE(NULLIF(agent_email, ''), NULLIF(agent_name, ''), NULLIF(name, '')) AS rank_key
    FROM %s
    WHERE start_dt >= ? AND start_dt <= ?
), agg AS (
    SELECT
        MAX(agent_email) AS agent_email,
        MAX(agent_name) AS agent_name,
        %s AS saved_amount,
        SUM(inbound_cnt) AS inbound_cnt
    FROM base
    WHERE rank_key IS NOT NULL
    GROUP BY rank_key
    HAVING %s > 0
), ranked AS (
    SELECT
        agent_email,
        saved_amount,
        inbound_cnt,
        ROW_NUMBER() OVER (ORDER BY saved_amount DESC, inbound_cnt ASC, saved_amount DESC, agent_email ASC) AS rank_no,
        COUNT(1) OVER () AS total_count
    FROM agg
    WHERE agent_name = ?
)
SELECT rank_no, total_count, saved_amount, inbound_cnt
FROM ranked
WHERE agent_email = ?
LIMIT 1
`, (model.PayCustomServiceOperationEffectivenessInfoDWS{}).TableName(), savedAmountExpr, savedAmountExpr)

	var row OperationEffectivenessMyRankRow
	err := r.db.WithContext(ctx).Raw(query, start, end, agentName, agentEmail).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.Total == 0 {
		return nil, nil
	}
	return &row, nil
}
