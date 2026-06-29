//nolint:all
package dao

import (
	"context"
	"errors"
	"fmt"
	"time"

	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"

	"gorm.io/gorm"
)

type OperationEffectivenessDorisRepository interface {
	FindByAgentEmailAndStartRange(ctx context.Context, agentEmail string, start, end time.Time) ([]model.PayCustomServiceOperationEffectivenessInfoDWS, error)
	FindComplaintUserByEmailAndOperateRange(ctx context.Context, userEmail string, start, end time.Time) ([]model.AdsCustomerOperationIncallComplaintUser, error)
	FindComplaintUserCallConnectStatByOperateDateAndEmail(ctx context.Context, startDate, endDateExclusive, userEmail string) (*OperationEffectivenessComplaintCallConnectStatRow, error)
	FindComplaintDepartmentReportByOperateDate(ctx context.Context, startDate, endDateExclusive string, departmentIDs []int64, seatLevels []string) ([]OperationEffectivenessComplaintDepartmentReportRow, int64, error)
	FindComplaintSeatReportByOperateDate(ctx context.Context, startDate, endDateExclusive string, departmentIDs []int64, seatLevels []string) ([]OperationEffectivenessComplaintSeatReportRow, int64, error)
	FindComplaintSeatReportSummaryByOperateDate(ctx context.Context, startDate, endDateExclusive string, departmentIDs []int64, seatLevels []string) (*OperationEffectivenessComplaintSeatReportSummaryRow, error)
	FindComplaintUserMetricByOperateDate(ctx context.Context, startDate, endDateExclusive, metricType, userEmail string) (float64, error)
	FindComplaintUserMetricRankByOperateDate(ctx context.Context, startDate, endDateExclusive, metricType, userEmail string) (*OperationEffectivenessMetricRankRow, error)
	FindComplaintUserMetricRankByOperateDateInDepartment(ctx context.Context, startDate, endDateExclusive, metricType, userEmail string) (*OperationEffectivenessMetricRankRow, error)
	FindComplaintUserTopRankByOperateDate(ctx context.Context, startDate, endDateExclusive string, limit int) ([]OperationEffectivenessComplaintRankRow, error)
	FindComplaintUserMyRankByOperateDate(ctx context.Context, startDate, endDateExclusive, userEmail string) (*OperationEffectivenessMyRankRow, error)
	FindComplaintInfoRecordsByOperateDateWithScope(ctx context.Context, startDate, endDateExclusive string, userEmails []string, departmentIDs []int64) ([]OperationEffectivenessComplaintInfoRecord, error)
	FindComplaintInfoByOperateDateWithScope(ctx context.Context, startDate, endDateExclusive string, userEmails []string, departmentIDs []int64) ([]string, error)
	FindComplaintInfoByOperateDateAndUserEmail(ctx context.Context, startDate, endDateExclusive, userEmail string) ([]string, error)
	FindTopRankByStartRange(ctx context.Context, start, end time.Time, rankType string, limit int) ([]model.PayCustomServiceOperationEffectivenessInfoDWS, error)
	FindMyRankByStartRange(ctx context.Context, start, end time.Time, rankType, agentEmail string) (*OperationEffectivenessMyRankRow, error)
	FindMyMetricRankByStartRange(ctx context.Context, start, end time.Time, metricType, agentEmail string) (*OperationEffectivenessMetricRankRow, error)
	FindMyRankByStartRangeInDepartment(ctx context.Context, start, end time.Time, rankType, agentEmail, agentName string) (*OperationEffectivenessMyRankRow, error)
	FindMyMetricRankByStartRangeInDepartment(ctx context.Context, start, end time.Time, metricType, agentEmail, agentName string) (*OperationEffectivenessMetricRankRow, error)
}

type operationEffectivenessComplaintInfoRow struct {
	ComplaintInfo string `gorm:"column:complaint_info"`
}

type OperationEffectivenessComplaintInfoRecord struct {
	ComplaintInfo       string `gorm:"column:complaint_info"`
	UserEmail           string `gorm:"column:user_email"`
	EggtartDepartmentID int64  `gorm:"column:eggtart_department_id"`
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

type OperationEffectivenessComplaintRankRow struct {
	EggtartUserID       int64   `gorm:"column:eggtart_user_id"`
	EggtartDepartmentID int64   `gorm:"column:eggtart_department_id"`
	UserEmail           string  `gorm:"column:user_email"`
	RemainAmount        float64 `gorm:"column:remain_amount"`
	CallNum             int64   `gorm:"column:call_num"`
}

type OperationEffectivenessComplaintDepartmentReportRow struct {
	OperateDate             string  `gorm:"column:operate_date"`
	EggtartDepartmentID     int64   `gorm:"column:eggtart_department_id"`
	RemainAmount            float64 `gorm:"column:remain_amount"`
	StayPolicyRemainAmount  float64 `gorm:"column:stay_policy_remain_amount"`
	CloseRemainAmount       float64 `gorm:"column:close_remain_amount"`
	RefundPartRemainAmount  float64 `gorm:"column:refund_part_remain_amount"`
	OperateAmount           float64 `gorm:"column:operate_amount"`
	TotalInboundCount       int64   `gorm:"column:total_inbound_count"`
	SaveEfficiency          float64 `gorm:"column:save_efficiency"`
	StayPolicyRate          float64 `gorm:"column:stay_policy_rate"`
	CloseRemainRate         float64 `gorm:"column:close_remain_rate"`
	RefundPartRemainRate    float64 `gorm:"column:refund_part_remain_rate"`
	ComplaintPolicyPhoneNum int64   `gorm:"column:complaint_policy_phone_num"`
	ComplaintRate           float64 `gorm:"column:complaint_rate"`
}

type OperationEffectivenessComplaintSeatReportRow struct {
	OperateDate             string  `gorm:"column:operate_date"`
	EggtartUserID           int64   `gorm:"column:eggtart_user_id"`
	EggtartDepartmentID     int64   `gorm:"column:eggtart_department_id"`
	EggtartSeatLevel        string  `gorm:"column:eggtart_seat_level"`
	UserName                string  `gorm:"column:user_name"`
	UserEmail               string  `gorm:"column:user_email"`
	RemainAmount            float64 `gorm:"column:remain_amount"`
	StayPolicyRemainAmount  float64 `gorm:"column:stay_policy_remain_amount"`
	CloseRemainAmount       float64 `gorm:"column:close_remain_amount"`
	RefundPartRemainAmount  float64 `gorm:"column:refund_part_remain_amount"`
	OperateAmount           float64 `gorm:"column:operate_amount"`
	TotalInboundCount       int64   `gorm:"column:total_inbound_count"`
	SaveEfficiency          float64 `gorm:"column:save_efficiency"`
	StayPolicyRate          float64 `gorm:"column:stay_policy_rate"`
	CloseRemainRate         float64 `gorm:"column:close_remain_rate"`
	RefundPartRemainRate    float64 `gorm:"column:refund_part_remain_rate"`
	ComplaintPolicyPhoneNum int64   `gorm:"column:complaint_policy_phone_num"`
	ComplaintRate           float64 `gorm:"column:complaint_rate"`
}

type OperationEffectivenessComplaintSeatReportSummaryRow struct {
	RemainAmount            float64 `gorm:"column:remain_amount"`
	StayPolicyRemainAmount  float64 `gorm:"column:stay_policy_remain_amount"`
	CloseRemainAmount       float64 `gorm:"column:close_remain_amount"`
	RefundPartRemainAmount  float64 `gorm:"column:refund_part_remain_amount"`
	OperateAmount           float64 `gorm:"column:operate_amount"`
	TotalInboundCount       int64   `gorm:"column:total_inbound_count"`
	SaveEfficiency          float64 `gorm:"column:save_efficiency"`
	StayPolicyRate          float64 `gorm:"column:stay_policy_rate"`
	CloseRemainRate         float64 `gorm:"column:close_remain_rate"`
	RefundPartRemainRate    float64 `gorm:"column:refund_part_remain_rate"`
	ComplaintPolicyPhoneNum int64   `gorm:"column:complaint_policy_phone_num"`
	ComplaintRate           float64 `gorm:"column:complaint_rate"`
}

type OperationEffectivenessComplaintCallConnectStatRow struct {
	CallNum    int64 `gorm:"column:call_num"`
	AllCallNum int64 `gorm:"column:all_call_num"`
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

func getComplaintMetricQueryParts(metricType string) (metricExpr, havingExpr, orderExpr string, err error) {
	switch metricType {
	case "saved_amount":
		return "SUM(remain_amount)",
			"SUM(remain_amount) > 0",
			"metric_value DESC, user_email ASC", nil
	case "save_efficiency":
		return "CASE WHEN SUM(operate_amount) > 0 THEN SUM(remain_amount) / SUM(operate_amount) ELSE 0 END",
			"SUM(operate_amount) > 0",
			"metric_value DESC, user_email ASC", nil
	case "regret_rate":
		return "CASE WHEN SUM(close_remain_amount) > 0 THEN SUM(regret_refund_amount) / SUM(close_remain_amount) ELSE 0 END",
			"SUM(close_remain_amount) > 0",
			"metric_value ASC, user_email ASC", nil
	case "inbound":
		return "SUM(call_num)",
			"SUM(call_num) > 0",
			"metric_value DESC, user_email ASC", nil
	case "hourly":
		return "MAX(call_average)",
			"MAX(call_average) > 0",
			"metric_value DESC, user_email ASC", nil
	case "complaint":
		return "SUM(complaint_policy_phone_num)",
			"SUM(complaint_policy_phone_num) > 0",
			"metric_value DESC, user_email ASC", nil
	default:
		return "", "", "", errors.New("invalid complaint metric type")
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

func (r *operationEffectivenessDorisRepository) FindComplaintUserByEmailAndOperateRange(ctx context.Context, userEmail string, start, end time.Time) ([]model.AdsCustomerOperationIncallComplaintUser, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}

	logger.InfofCtxf(ctx, "FindComplaintUserByEmailAndOperateRange start: email=%s start=%s end=%s", userEmail, start.Format("2006-01-02 15:04:05"), end.Format("2006-01-02 15:04:05"))

	var rows []model.AdsCustomerOperationIncallComplaintUser
	err := r.db.WithContext(ctx).
		Table((model.AdsCustomerOperationIncallComplaintUser{}).TableName()).
		Where("user_email = ?", userEmail).
		Where("operate_dt >= ? AND operate_dt <= ?", start, end).
		Order("operate_dt DESC").
		Find(&rows).Error
	if err != nil {
		logger.ErrorfCtxf(ctx, "FindComplaintUserByEmailAndOperateRange failed: email=%s err=%v", userEmail, err)
		return nil, err
	}

	logger.InfofCtxf(ctx, "FindComplaintUserByEmailAndOperateRange done: email=%s count=%d", userEmail, len(rows))
	return rows, nil
}

func (r *operationEffectivenessDorisRepository) FindComplaintDepartmentReportByOperateDate(ctx context.Context, startDate, endDateExclusive string, departmentIDs []int64, seatLevels []string) ([]OperationEffectivenessComplaintDepartmentReportRow, int64, error) {
	if r.db == nil {
		return nil, 0, errors.New("doris db is not initialized")
	}

	baseQuery := r.db.WithContext(ctx).
		Table((model.AdsCustomerOperationIncallComplaintUser{}).TableName()).
		Where("date_time = CURDATE()").
		Where("operate_dt >= CONCAT(?, ' 00:00:00') AND operate_dt < CONCAT(?, ' 00:00:00')", startDate, endDateExclusive).
		Where("eggtart_user_id IS NOT NULL")

	if len(departmentIDs) > 0 {
		baseQuery = baseQuery.Where("eggtart_department_id IN ?", departmentIDs)
	}
	if len(seatLevels) > 0 {
		baseQuery = baseQuery.Where("eggtart_seat_level IN ?", seatLevels)
	}

	query := baseQuery.Session(&gorm.Session{}).
		Table((model.AdsCustomerOperationIncallComplaintUser{}).TableName()).
		Select(`
			DATE_FORMAT(operate_dt, '%Y-%m-%d') AS operate_date,
			eggtart_department_id,
			SUM(COALESCE(remain_amount, 0)) AS remain_amount,
			SUM(COALESCE(stay_policy_remain_amount, 0)) AS stay_policy_remain_amount,
			SUM(COALESCE(close_remain_amount, 0)) AS close_remain_amount,
			SUM(COALESCE(refund_part_remain_amount, 0)) AS refund_part_remain_amount,
			SUM(COALESCE(operate_amount, 0)) AS operate_amount,
			SUM(COALESCE(call_num, 0)) AS total_inbound_count,
			CASE WHEN SUM(COALESCE(operate_amount, 0)) > 0 THEN SUM(COALESCE(remain_amount, 0)) / SUM(COALESCE(operate_amount, 0)) ELSE 0 END AS save_efficiency,
			CASE WHEN SUM(COALESCE(operate_amount, 0)) > 0 THEN SUM(COALESCE(stay_policy_remain_amount, 0)) / SUM(COALESCE(operate_amount, 0)) ELSE 0 END AS stay_policy_rate,
			CASE WHEN SUM(COALESCE(operate_amount, 0)) > 0 THEN SUM(COALESCE(close_remain_amount, 0)) / SUM(COALESCE(operate_amount, 0)) ELSE 0 END AS close_remain_rate,
			CASE WHEN SUM(COALESCE(operate_amount, 0)) > 0 THEN SUM(COALESCE(refund_part_remain_amount, 0)) / SUM(COALESCE(operate_amount, 0)) ELSE 0 END AS refund_part_remain_rate,
			SUM(COALESCE(complaint_policy_phone_num, 0)) AS complaint_policy_phone_num,
			CASE WHEN SUM(COALESCE(call_num, 0)) > 0 THEN SUM(COALESCE(complaint_policy_phone_num, 0)) / SUM(COALESCE(call_num, 0)) ELSE 0 END AS complaint_rate
		`)

	rows := make([]OperationEffectivenessComplaintDepartmentReportRow, 0)
	err := query.Group("DATE_FORMAT(operate_dt, '%Y-%m-%d'), eggtart_department_id").Order("operate_date ASC, eggtart_department_id ASC").Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, int64(len(rows)), nil
}

func (r *operationEffectivenessDorisRepository) FindComplaintSeatReportByOperateDate(ctx context.Context, startDate, endDateExclusive string, departmentIDs []int64, seatLevels []string) ([]OperationEffectivenessComplaintSeatReportRow, int64, error) {
	if r.db == nil {
		return nil, 0, errors.New("doris db is not initialized")
	}

	query := r.db.WithContext(ctx).
		Table((model.AdsCustomerOperationIncallComplaintUser{}).TableName()).
		Where("date_time = CURDATE()").
		Where("operate_dt >= CONCAT(?, ' 00:00:00') AND operate_dt < CONCAT(?, ' 00:00:00')", startDate, endDateExclusive).
		Where("eggtart_user_id IS NOT NULL").
		Select(`
			DATE_FORMAT(operate_dt, '%Y-%m-%d') AS operate_date,
			eggtart_user_id,
			eggtart_department_id,
			eggtart_seat_level,
			user_name,
			user_email,
			COALESCE(remain_amount, 0) AS remain_amount,
			COALESCE(stay_policy_remain_amount, 0) AS stay_policy_remain_amount,
			COALESCE(close_remain_amount, 0) AS close_remain_amount,
			COALESCE(refund_part_remain_amount, 0) AS refund_part_remain_amount,
			COALESCE(operate_amount, 0) AS operate_amount,
			COALESCE(call_num, 0) AS total_inbound_count,
			CASE WHEN COALESCE(operate_amount, 0) > 0 THEN COALESCE(remain_amount, 0) / COALESCE(operate_amount, 0) ELSE 0 END AS save_efficiency,
			CASE WHEN COALESCE(operate_amount, 0) > 0 THEN COALESCE(stay_policy_remain_amount, 0) / COALESCE(operate_amount, 0) ELSE 0 END AS stay_policy_rate,
			CASE WHEN COALESCE(operate_amount, 0) > 0 THEN COALESCE(close_remain_amount, 0) / COALESCE(operate_amount, 0) ELSE 0 END AS close_remain_rate,
			CASE WHEN COALESCE(operate_amount, 0) > 0 THEN COALESCE(refund_part_remain_amount, 0) / COALESCE(operate_amount, 0) ELSE 0 END AS refund_part_remain_rate,
			COALESCE(complaint_policy_phone_num, 0) AS complaint_policy_phone_num,
			CASE WHEN COALESCE(call_num, 0) > 0 THEN COALESCE(complaint_policy_phone_num, 0) / COALESCE(call_num, 0) ELSE 0 END AS complaint_rate
		`)

	if len(departmentIDs) > 0 {
		query = query.Where("eggtart_department_id IN ?", departmentIDs)
	}
	if len(seatLevels) > 0 {
		query = query.Where("eggtart_seat_level IN ?", seatLevels)
	}

	rows := make([]OperationEffectivenessComplaintSeatReportRow, 0)
	err := query.Order("operate_date ASC, eggtart_user_id ASC").Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, int64(len(rows)), nil
}

func (r *operationEffectivenessDorisRepository) FindComplaintSeatReportSummaryByOperateDate(ctx context.Context, startDate, endDateExclusive string, departmentIDs []int64, seatLevels []string) (*OperationEffectivenessComplaintSeatReportSummaryRow, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}

	query := r.db.WithContext(ctx).
		Table((model.AdsCustomerOperationIncallComplaintUser{}).TableName()).
		Select(`
			SUM(COALESCE(remain_amount, 0)) AS remain_amount,
			SUM(COALESCE(stay_policy_remain_amount, 0)) AS stay_policy_remain_amount,
			SUM(COALESCE(close_remain_amount, 0)) AS close_remain_amount,
			SUM(COALESCE(refund_part_remain_amount, 0)) AS refund_part_remain_amount,
			SUM(COALESCE(operate_amount, 0)) AS operate_amount,
			SUM(COALESCE(call_num, 0)) AS total_inbound_count,
			CASE WHEN SUM(COALESCE(operate_amount, 0)) > 0 THEN SUM(COALESCE(remain_amount, 0)) / SUM(COALESCE(operate_amount, 0)) ELSE 0 END AS save_efficiency,
			CASE WHEN SUM(COALESCE(operate_amount, 0)) > 0 THEN SUM(COALESCE(stay_policy_remain_amount, 0)) / SUM(COALESCE(operate_amount, 0)) ELSE 0 END AS stay_policy_rate,
			CASE WHEN SUM(COALESCE(operate_amount, 0)) > 0 THEN SUM(COALESCE(close_remain_amount, 0)) / SUM(COALESCE(operate_amount, 0)) ELSE 0 END AS close_remain_rate,
			CASE WHEN SUM(COALESCE(operate_amount, 0)) > 0 THEN SUM(COALESCE(refund_part_remain_amount, 0)) / SUM(COALESCE(operate_amount, 0)) ELSE 0 END AS refund_part_remain_rate,
			SUM(COALESCE(complaint_policy_phone_num, 0)) AS complaint_policy_phone_num,
			CASE WHEN SUM(COALESCE(call_num, 0)) > 0 THEN SUM(COALESCE(complaint_policy_phone_num, 0)) / SUM(COALESCE(call_num, 0)) ELSE 0 END AS complaint_rate
		`).
		Where("date_time = CURDATE()").
		Where("operate_dt >= CONCAT(?, ' 00:00:00') AND operate_dt < CONCAT(?, ' 00:00:00')", startDate, endDateExclusive).
		Where("eggtart_user_id IS NOT NULL")

	if len(departmentIDs) > 0 {
		query = query.Where("eggtart_department_id IN ?", departmentIDs)
	}
	if len(seatLevels) > 0 {
		query = query.Where("eggtart_seat_level IN ?", seatLevels)
	}

	var row OperationEffectivenessComplaintSeatReportSummaryRow
	if err := query.Scan(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *operationEffectivenessDorisRepository) FindComplaintUserMetricByOperateDate(ctx context.Context, startDate, endDateExclusive, metricType, userEmail string) (float64, error) {
	if r.db == nil {
		return 0, errors.New("doris db is not initialized")
	}
	if userEmail == "" {
		return 0, errors.New("user email is required")
	}

	metricExpr, havingExpr, _, err := getComplaintMetricQueryParts(metricType)
	if err != nil {
		return 0, err
	}

	query := fmt.Sprintf(`
WITH filtered AS (
	SELECT
		user_email,
		eggtart_department_id,
		COALESCE(close_remain_amount, 0) AS close_remain_amount,
		COALESCE(operate_amount, 0) AS operate_amount,
		COALESCE(regret_refund_amount, 0) AS regret_refund_amount,
		COALESCE(remain_amount, 0) AS remain_amount,
		COALESCE(call_num, 0) AS call_num,
		COALESCE(call_average, 0) AS call_average,
		COALESCE(complaint_policy_phone_num, 0) AS complaint_policy_phone_num
	FROM %s
	WHERE date_time = CURDATE()
	  AND operate_dt >= CONCAT(?, ' 00:00:00')
	  AND operate_dt < CONCAT(?, ' 00:00:00')
	  AND eggtart_user_id IS NOT NULL
	  AND user_email IS NOT NULL
	  AND user_email <> ''
), agg AS (
	SELECT
		user_email,
		MAX(eggtart_department_id) AS eggtart_department_id,
		%s AS metric_value
	FROM filtered
	GROUP BY user_email
	HAVING %s
)
SELECT metric_value
FROM agg
WHERE user_email = ?
LIMIT 1
`, (model.AdsCustomerOperationIncallComplaintUser{}).TableName(), metricExpr, havingExpr)

	type metricRow struct {
		MetricValue float64 `gorm:"column:metric_value"`
	}

	var row metricRow
	err = r.db.WithContext(ctx).Raw(query, startDate, endDateExclusive, userEmail).Scan(&row).Error
	if err != nil {
		return 0, err
	}
	return row.MetricValue, nil
}

func (r *operationEffectivenessDorisRepository) FindComplaintUserMetricRankByOperateDate(ctx context.Context, startDate, endDateExclusive, metricType, userEmail string) (*OperationEffectivenessMetricRankRow, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}
	if userEmail == "" {
		return nil, errors.New("user email is required")
	}

	metricExpr, havingExpr, orderExpr, err := getComplaintMetricQueryParts(metricType)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
WITH filtered AS (
	SELECT
		user_email,
		eggtart_department_id,
		COALESCE(close_remain_amount, 0) AS close_remain_amount,
		COALESCE(operate_amount, 0) AS operate_amount,
		COALESCE(regret_refund_amount, 0) AS regret_refund_amount,
		COALESCE(remain_amount, 0) AS remain_amount,
		COALESCE(call_num, 0) AS call_num,
		COALESCE(call_average, 0) AS call_average,
		COALESCE(complaint_policy_phone_num, 0) AS complaint_policy_phone_num
	FROM %s
	WHERE date_time = CURDATE()
	  AND operate_dt >= CONCAT(?, ' 00:00:00')
	  AND operate_dt < CONCAT(?, ' 00:00:00')
	  AND eggtart_user_id IS NOT NULL
	  AND user_email IS NOT NULL
	  AND user_email <> ''
), agg AS (
	SELECT
		user_email,
		MAX(eggtart_department_id) AS eggtart_department_id,
		%s AS metric_value
	FROM filtered
	GROUP BY user_email
	HAVING %s
), ranked AS (
	SELECT
		user_email,
		metric_value,
		ROW_NUMBER() OVER (ORDER BY %s) AS rank_no,
		COUNT(1) OVER () AS total_count
	FROM agg
)
SELECT rank_no, total_count, metric_value
FROM ranked
WHERE user_email = ?
LIMIT 1
`, (model.AdsCustomerOperationIncallComplaintUser{}).TableName(), metricExpr, havingExpr, orderExpr)

	var row OperationEffectivenessMetricRankRow
	err = r.db.WithContext(ctx).Raw(query, startDate, endDateExclusive, userEmail).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.Total == 0 {
		return nil, nil
	}
	return &row, nil
}

func (r *operationEffectivenessDorisRepository) FindComplaintUserMetricRankByOperateDateInDepartment(ctx context.Context, startDate, endDateExclusive, metricType, userEmail string) (*OperationEffectivenessMetricRankRow, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}
	if userEmail == "" {
		return nil, errors.New("user email is required")
	}

	metricExpr, havingExpr, orderExpr, err := getComplaintMetricQueryParts(metricType)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
WITH filtered AS (
	SELECT
		user_email,
		eggtart_department_id,
		COALESCE(close_remain_amount, 0) AS close_remain_amount,
		COALESCE(operate_amount, 0) AS operate_amount,
		COALESCE(regret_refund_amount, 0) AS regret_refund_amount,
		COALESCE(remain_amount, 0) AS remain_amount,
		COALESCE(call_num, 0) AS call_num,
		COALESCE(call_average, 0) AS call_average,
		COALESCE(complaint_policy_phone_num, 0) AS complaint_policy_phone_num
	FROM %s
	WHERE date_time = CURDATE()
	  AND operate_dt >= CONCAT(?, ' 00:00:00')
	  AND operate_dt < CONCAT(?, ' 00:00:00')
	  AND eggtart_user_id IS NOT NULL
	  AND user_email IS NOT NULL
	  AND user_email <> ''
), agg AS (
	SELECT
		user_email,
		MAX(eggtart_department_id) AS eggtart_department_id,
		%s AS metric_value
	FROM filtered
	GROUP BY user_email
	HAVING %s
), my_dept AS (
	SELECT eggtart_department_id
	FROM agg
	WHERE user_email = ?
	LIMIT 1
), ranked AS (
	SELECT
		user_email,
		metric_value,
		ROW_NUMBER() OVER (ORDER BY %s) AS rank_no,
		COUNT(1) OVER () AS total_count
	FROM agg
	WHERE eggtart_department_id = (SELECT eggtart_department_id FROM my_dept)
)
SELECT rank_no, total_count, metric_value
FROM ranked
WHERE user_email = ?
LIMIT 1
`, (model.AdsCustomerOperationIncallComplaintUser{}).TableName(), metricExpr, havingExpr, orderExpr)

	var row OperationEffectivenessMetricRankRow
	err = r.db.WithContext(ctx).Raw(query, startDate, endDateExclusive, userEmail, userEmail).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.Total == 0 {
		return nil, nil
	}
	return &row, nil
}

func (r *operationEffectivenessDorisRepository) FindComplaintUserTopRankByOperateDate(ctx context.Context, startDate, endDateExclusive string, limit int) ([]OperationEffectivenessComplaintRankRow, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}
	if limit <= 0 {
		limit = 20
	}

	logger.InfofCtxf(ctx, "FindComplaintUserTopRankByOperateDate start: startDate=%s endDateExclusive=%s limit=%d", startDate, endDateExclusive, limit)

	query := fmt.Sprintf(`
WITH filtered AS (
	SELECT
		eggtart_user_id,
		eggtart_department_id,
		user_email,
		COALESCE(remain_amount, 0) AS remain_amount,
		COALESCE(call_num, 0) AS call_num
	FROM %s
	WHERE date_time = CURDATE()
	  AND operate_dt >= CONCAT(?, ' 00:00:00')
	  AND operate_dt < CONCAT(?, ' 00:00:00')
	  AND eggtart_user_id IS NOT NULL
	  AND user_email IS NOT NULL
	  AND user_email <> ''
), agg AS (
	SELECT
		MAX(eggtart_user_id) AS eggtart_user_id,
		MAX(eggtart_department_id) AS eggtart_department_id,
		user_email,
		SUM(remain_amount) AS remain_amount,
		SUM(call_num) AS call_num
	FROM filtered
	GROUP BY user_email
)
SELECT
	eggtart_user_id,
	eggtart_department_id,
	user_email,
	remain_amount,
	call_num
FROM agg
ORDER BY remain_amount DESC, call_num ASC, user_email ASC
LIMIT %d
`, (model.AdsCustomerOperationIncallComplaintUser{}).TableName(), limit)

	rows := make([]OperationEffectivenessComplaintRankRow, 0)
	err := r.db.WithContext(ctx).Raw(query, startDate, endDateExclusive).Scan(&rows).Error
	if err != nil {
		logger.ErrorfCtxf(ctx, "FindComplaintUserTopRankByOperateDate failed: startDate=%s endDateExclusive=%s limit=%d err=%v", startDate, endDateExclusive, limit, err)
		return nil, err
	}

	logger.InfofCtxf(ctx, "FindComplaintUserTopRankByOperateDate done: startDate=%s endDateExclusive=%s limit=%d count=%d", startDate, endDateExclusive, limit, len(rows))
	return rows, nil
}

func (r *operationEffectivenessDorisRepository) FindComplaintUserMyRankByOperateDate(ctx context.Context, startDate, endDateExclusive, userEmail string) (*OperationEffectivenessMyRankRow, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}
	if userEmail == "" {
		return nil, errors.New("user email is required")
	}

	logger.InfofCtxf(ctx, "FindComplaintUserMyRankByOperateDate start: startDate=%s endDateExclusive=%s userEmail=%s", startDate, endDateExclusive, userEmail)

	query := fmt.Sprintf(`
WITH filtered AS (
	SELECT
		user_email,
		COALESCE(remain_amount, 0) AS remain_amount,
		COALESCE(call_num, 0) AS call_num
	FROM %s
	WHERE date_time = CURDATE()
	  AND operate_dt >= CONCAT(?, ' 00:00:00')
	  AND operate_dt < CONCAT(?, ' 00:00:00')
	  AND eggtart_user_id IS NOT NULL
  AND user_email IS NOT NULL
  AND user_email <> ''
), agg AS (
	SELECT
		user_email,
		SUM(remain_amount) AS saved_amount,
		SUM(call_num) AS inbound_cnt
	FROM filtered
	GROUP BY user_email
), ranked AS (
	SELECT
		user_email,
		saved_amount,
		inbound_cnt,
		ROW_NUMBER() OVER (ORDER BY saved_amount DESC, inbound_cnt ASC, user_email ASC) AS rank_no,
		COUNT(1) OVER () AS total_count
	FROM agg
)
SELECT rank_no, total_count, saved_amount, inbound_cnt
FROM ranked
WHERE user_email = ?
ORDER BY rank_no ASC
LIMIT 1
`, (model.AdsCustomerOperationIncallComplaintUser{}).TableName())

	var row OperationEffectivenessMyRankRow
	err := r.db.WithContext(ctx).Raw(query, startDate, endDateExclusive, userEmail).Scan(&row).Error
	if err != nil {
		logger.ErrorfCtxf(ctx, "FindComplaintUserMyRankByOperateDate failed: startDate=%s endDateExclusive=%s userEmail=%s err=%v", startDate, endDateExclusive, userEmail, err)
		return nil, err
	}
	if row.Total == 0 {
		logger.InfofCtxf(ctx, "FindComplaintUserMyRankByOperateDate done: userEmail=%s found=false", userEmail)
		return nil, nil
	}

	logger.InfofCtxf(ctx, "FindComplaintUserMyRankByOperateDate done: userEmail=%s rank=%d total=%d savedAmount=%.2f inboundCnt=%d", userEmail, row.Rank, row.Total, row.SavedAmount, row.InboundCnt)
	return &row, nil
}

func (r *operationEffectivenessDorisRepository) FindComplaintInfoByOperateDateAndUserEmail(ctx context.Context, startDate, endDateExclusive, userEmail string) ([]string, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}
	if userEmail == "" {
		return nil, errors.New("user email is required")
	}
	return r.FindComplaintInfoByOperateDateWithScope(ctx, startDate, endDateExclusive, []string{userEmail}, nil)
}

func (r *operationEffectivenessDorisRepository) FindComplaintInfoRecordsByOperateDateWithScope(ctx context.Context, startDate, endDateExclusive string, userEmails []string, departmentIDs []int64) ([]OperationEffectivenessComplaintInfoRecord, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}

	rows := make([]OperationEffectivenessComplaintInfoRecord, 0)
	query := r.db.WithContext(ctx).
		Table((model.AdsCustomerOperationIncallComplaintUser{}).TableName()).
		Select("complaint_info, user_email, eggtart_department_id").
		Where("date_time = CURDATE()").
		Where("operate_dt >= CONCAT(?, ' 00:00:00') AND operate_dt < CONCAT(?, ' 00:00:00')", startDate, endDateExclusive).
		Where("complaint_info IS NOT NULL AND complaint_info <> ''")

	if len(userEmails) > 0 {
		query = query.Where("user_email IN ?", userEmails)
	}
	if len(departmentIDs) > 0 {
		query = query.Where("eggtart_department_id IN ?", departmentIDs)
	}

	err := query.Order("operate_dt DESC").Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func (r *operationEffectivenessDorisRepository) FindComplaintInfoByOperateDateWithScope(ctx context.Context, startDate, endDateExclusive string, userEmails []string, departmentIDs []int64) ([]string, error) {
	records, err := r.FindComplaintInfoRecordsByOperateDateWithScope(ctx, startDate, endDateExclusive, userEmails, departmentIDs)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(records))
	for _, row := range records {
		out = append(out, row.ComplaintInfo)
	}
	return out, nil
}

func (r *operationEffectivenessDorisRepository) FindComplaintUserCallConnectStatByOperateDateAndEmail(ctx context.Context, startDate, endDateExclusive, userEmail string) (*OperationEffectivenessComplaintCallConnectStatRow, error) {
	if r.db == nil {
		return nil, errors.New("doris db is not initialized")
	}
	if userEmail == "" {
		return nil, errors.New("user email is required")
	}

	var row OperationEffectivenessComplaintCallConnectStatRow
	err := r.db.WithContext(ctx).
		Table((model.AdsCustomerOperationIncallComplaintUser{}).TableName()).
		Select(`
			SUM(COALESCE(call_num, 0)) AS call_num,
			SUM(COALESCE(all_call_num, 0)) AS all_call_num
		`).
		Where("date_time = CURDATE()").
		Where("operate_dt >= CONCAT(?, ' 00:00:00') AND operate_dt < CONCAT(?, ' 00:00:00')", startDate, endDateExclusive).
		Where("user_email = ?", userEmail).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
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
