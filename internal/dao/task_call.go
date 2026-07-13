package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"fmt"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

const (
	requiredRiskTagCategoryCount = 2
	inboundCallType              = 1
	answeredCallStatus           = 2
	callDataPageNonTransfer      = 1
	callDataPageTransfer         = 2
	stateActionBusyTransfer      = "busyTransfer"
)

type TaskCallLossCdrDetailsQuery struct {
	CustomerNumber string
	MainUniqueID   string
	DepartCode     string
	StatusResult   []string
	Hotline        string
	SeatID         string
	SeatName       string
	FirstCallQno   []string
	StartTimeFrom  *time.Time
	StartTimeTo    *time.Time
	HandleStatus   []int
	Page           int
	PageSize       int
}

type TaskCallTransferSeatRoute struct {
	MainID       string `gorm:"column:main_id"`
	FromSeatName string `gorm:"column:from_seat_name"`
	ToSeatName   string `gorm:"column:to_seat_name"`
}

type TaskCallRepository interface {
	AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error
	FindLatestTiCallRecordByMainUniqueID(ctx context.Context, mainUniqueID string) (*model.TiCallRecord, bool, error)
	CountTaskCallTransfer(ctx context.Context, mainID, fromCno, toCno string, eventTime time.Time) (int64, error)
	GetMaxTaskCallTransferRound(ctx context.Context, mainID string) (int, error)
	CreateTaskCallTransfer(ctx context.Context, data model.TaskCallTransfer) error
	FindTaskCallByMainUniqueId(ctx context.Context, callId string) (*model.TaskCall, bool, error)
	CreateTaskCall(ctx context.Context, data model.TaskCall) error
	CreateTaskCallLossCdrDetail(ctx context.Context, data model.TaskCallLossCdrDetail) error
	GetNextCallMissCountByCustomerPhone(ctx context.Context, customerPhone string) (int, error)
	UpdateTaskCallLossCdrHandleStatusByCustomerPhone(ctx context.Context, customerPhone string) (int64, error)
	FindTaskCallLossCdrDetails(ctx context.Context, query TaskCallLossCdrDetailsQuery) ([]model.TaskCallLossCdrDetail, int64, error)
	FindTaskCallLossCdrDetailIDs(ctx context.Context, query TaskCallLossCdrDetailsQuery) ([]uint64, error)
	BatchUpdateTaskCallLossCdrSeatIDByIDs(ctx context.Context, ids []uint64, seatID, seatName string) (int64, error)
	FindTaskCallByCallId(ctx context.Context, callId string) (*model.TaskCall, bool, error)
	FindIncomingNumberTrunkByMainID(ctx context.Context, mainID string) (string, bool, error)
	UpdateTaskCall(ctx context.Context, mainId string, data map[string]interface{}) (int64, error)
	CreateIncomingCallBackRaw(ctx context.Context, data model.IncomingCallCallbackRaw) error
	CreateTiChildCallBackRaw(ctx context.Context, data model.TiChildCallBackRaw) error
	CreateTiRealtimeTranscribeCallBackRaw(ctx context.Context, data model.TiRealtimeTranscribeCallBackRaw) error
	CreateLLMAnalysisResult(ctx context.Context, data model.LLMAnalysisResult) error
	CreateLLMAnalysisHitResult(ctx context.Context, data model.LLMAnalysisHitResult) error
	CountLLMAnalysisResultsByMainID(ctx context.Context, mainID string) (int64, error)
	CountLLMAnalysisResultsByMainIDs(ctx context.Context, mainIDs []string) (map[string]int64, error)
	HasComplaintThreatAndPaymentCategoryByMainID(ctx context.Context, mainID, complaintCategory, paymentCategory, excludedSubType string) (bool, error)
	UpdateTaskCallTrunkNumberByMainID(ctx context.Context, mainID, numberTrunk string, ringingTime *time.Time) (int64, error)
	FindCallsByFilters(ctx context.Context, customerPhone string, userId uint, startTime, endTime *time.Time, page, pageSize int) ([]model.TaskCall, int64, error)
	FindCallsByFiltersV2(ctx context.Context, customerPhone string, userId uint, startTime, endTime *time.Time, page, pageSize int) ([]model.TaskCall, int64, error)
	FindCallsByMainIDs(ctx context.Context, mainIDs []string) ([]model.TaskCall, error)
	ListTransferSeatRoutesByMainIDs(ctx context.Context, mainIDs []string) ([]TaskCallTransferSeatRoute, error)
	ListTransferRecordsByMainIDs(ctx context.Context, mainIDs []string) ([]model.TaskCallTransfer, error)
	//nolint:lll
	FindCallsForCallDataPage(ctx context.Context, customerPhone, relatedPhone, templateID, seatID, trunkNumber, mainID string, callType, callStatus int, isTransfer *int, departCodes []string, startTime, endTime *time.Time, page, pageSize int) ([]model.TaskCall, int64, error)
	FindCallsByPhones(ctx context.Context, phones []string, page, pageSize int) ([]model.TaskCall, int64, error)
	FindCallsByPhonesWithMainID(ctx context.Context, phones []string, mainID string, page, pageSize int) ([]model.TaskCall, int64, error)
	FindLatestByCustomerPhone(ctx context.Context, customerPhone string) (*model.TaskCall, bool, error)
	FindLatestPendingMainIDBySeatID(ctx context.Context, seatID uint, since time.Time) (string, bool, error)
	CountInboundByPhone(ctx context.Context, phone string, since time.Time) (int, error)
	CountAnsweredInboundByPhones(ctx context.Context, phones []string) (int64, error)
	CountInboundByPhoneAndTime(ctx context.Context, phone string, startTime time.Time) (int64, error)
	CountUnansweredWithFirstCallByTimeRange(ctx context.Context, startTime, endTime time.Time) (int64, error)
	// FindLatestMainIDBySeatCode 根据 cno 查询最新通话的 main_unique_id
	FindLatestMainIDBySeatCode(ctx context.Context, seatCode string) (string, bool, error)
	// FindTranscribeRecordsByMainID 根据 main_id 查询实时转写记录
	FindTranscribeRecordsByMainID(ctx context.Context, mainID string) ([]model.TiRealtimeTranscribeCallBackRaw, error)
	// FindLLMAnalysisResultsByMainIDAndBeginTimestamps 根据 main_id 和句子开始时间批量查询 LLM 分析结果
	FindLLMAnalysisResultsByMainIDAndBeginTimestamps(ctx context.Context, mainID string, beginTimestamps []int64) ([]model.LLMAnalysisResult, error)
	FindRealtimeTranscribeRawCleanupCutoffID(ctx context.Context, cutoffTime time.Time) (uint64, error)
	DeleteRealtimeTranscribeRawBeforeID(ctx context.Context, cutoffID uint64, cutoffTime time.Time, batchSize int) (int64, error)
}

type taskCallRepository struct {
	db *gorm.DB
}

func NewTaskCallRepository(db *gorm.DB) TaskCallRepository {
	return &taskCallRepository{db: db}
}

func (t *taskCallRepository) AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

func (t *taskCallRepository) CountTaskCallTransfer(ctx context.Context, mainID, fromCno, toCno string, eventTime time.Time) (int64, error) {
	var count int64
	err := t.db.WithContext(ctx).
		Model(&model.TaskCallTransfer{}).
		Where("main_id = ? AND from_cno = ? AND to_cno = ? AND event_time = ?", mainID, fromCno, toCno, eventTime).
		Count(&count).Error
	return count, err
}

func (t *taskCallRepository) GetMaxTaskCallTransferRound(ctx context.Context, mainID string) (int, error) {
	var maxRound int
	err := t.db.WithContext(ctx).
		Model(&model.TaskCallTransfer{}).
		Select("COALESCE(MAX(transfer_round), 0)").
		Where("main_id = ?", mainID).
		Scan(&maxRound).Error
	return maxRound, err
}

func (t *taskCallRepository) CreateTaskCallTransfer(ctx context.Context, data model.TaskCallTransfer) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

// 根据 main_unique_id 查询最新的cno
func (t *taskCallRepository) FindLatestTiCallRecordByMainUniqueID(ctx context.Context, mainUniqueID string) (*model.TiCallRecord, bool, error) {
	mainUniqueID = strings.TrimSpace(mainUniqueID)
	if mainUniqueID == "" {
		return nil, false, nil
	}

	var data model.TiCallRecord
	err := t.db.WithContext(ctx).
		Where("main_unique_id = ?", mainUniqueID).
		Order("id DESC").
		First(&data).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &data, true, nil
}

// UpdateTaskCall 根据 main_id 更新任务通话记录，返回影响的行数和错误
func (t *taskCallRepository) UpdateTaskCall(ctx context.Context, mainId string, data map[string]interface{}) (int64, error) {
	if mainId == "" {
		return 0, nil
	}

	// 如果更新数据为空，直接返回
	if len(data) == 0 {
		return 0, nil
	}

	// 执行更新操作
	result := t.db.WithContext(ctx).
		Model(&model.TaskCall{}).
		Where("main_id = ?", mainId).
		Updates(data)

	if result.Error != nil {
		return 0, result.Error
	}

	return result.RowsAffected, nil
}

func (t *taskCallRepository) FindTaskCallByCallId(ctx context.Context, callId string) (*model.TaskCall, bool, error) {
	var data model.TaskCall
	err := t.db.WithContext(ctx).Where("call_id = ?", callId).First(&data).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &data, true, nil
}

func (t *taskCallRepository) FindIncomingNumberTrunkByMainID(ctx context.Context, mainID string) (string, bool, error) {
	if mainID == "" {
		return "", false, nil
	}

	var row model.IncomingCallCallbackRaw
	err := t.db.WithContext(ctx).
		Model(&model.IncomingCallCallbackRaw{}).
		Where("main_unique_id = ?", mainID).
		Order("id DESC").
		First(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", false, nil
		}
		return "", false, err
	}

	return row.NumberTrunk, true, nil
}

func (t *taskCallRepository) FindTaskCallByMainUniqueId(ctx context.Context, mainId string) (*model.TaskCall, bool, error) {
	var data model.TaskCall
	err := t.db.WithContext(ctx).Where("main_id = ?", mainId).First(&data).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &data, true, nil
}

func (t *taskCallRepository) CreateIncomingCallBackRaw(ctx context.Context, data model.IncomingCallCallbackRaw) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

func (t *taskCallRepository) CreateTiChildCallBackRaw(ctx context.Context, data model.TiChildCallBackRaw) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

func (t *taskCallRepository) CreateTiRealtimeTranscribeCallBackRaw(ctx context.Context, data model.TiRealtimeTranscribeCallBackRaw) error {
	// 直接存储，不做sentenceId唯一性校验，允许重复记录
	return t.db.WithContext(ctx).Create(&data).Error
}

func (t *taskCallRepository) FindRealtimeTranscribeRawCleanupCutoffID(ctx context.Context, cutoffTime time.Time) (uint64, error) {
	var cutoffID uint64
	err := t.db.WithContext(ctx).
		Table(model.TiRealtimeTranscribeCallBackRaw{}.TableName()).
		Where("created_at < ?", cutoffTime).
		Select("COALESCE(MAX(id), 0)").
		Scan(&cutoffID).Error
	if err != nil {
		return 0, err
	}
	return cutoffID, nil
}

func (t *taskCallRepository) DeleteRealtimeTranscribeRawBeforeID(ctx context.Context, cutoffID uint64, cutoffTime time.Time, batchSize int) (int64, error) {
	if cutoffID == 0 || batchSize <= 0 {
		return 0, nil
	}
	result := t.db.WithContext(ctx).Exec(
		"DELETE FROM t_ti_realtime_transcribe_callback_raw WHERE id <= ? AND created_at < ? ORDER BY id LIMIT ?",
		cutoffID,
		cutoffTime,
		batchSize,
	)
	return result.RowsAffected, result.Error
}

func (t *taskCallRepository) CreateLLMAnalysisResult(ctx context.Context, data model.LLMAnalysisResult) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

func (t *taskCallRepository) CreateLLMAnalysisHitResult(ctx context.Context, data model.LLMAnalysisHitResult) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

// CountLLMAnalysisResultsByMainID 根据 main_id 统计 LLM 分析结果数量。
func (t *taskCallRepository) CountLLMAnalysisResultsByMainID(ctx context.Context, mainID string) (int64, error) {
	if mainID == "" {
		return 0, nil
	}
	var count int64
	err := t.db.WithContext(ctx).
		Model(&model.LLMAnalysisResult{}).
		Where("main_unique_id = ?", mainID).
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

// CountLLMAnalysisResultsByMainIDs 根据 main_id 批量统计 LLM 分析结果数量。
func (t *taskCallRepository) CountLLMAnalysisResultsByMainIDs(ctx context.Context, mainIDs []string) (map[string]int64, error) {
	countByMainID := make(map[string]int64)
	if len(mainIDs) == 0 {
		return countByMainID, nil
	}

	cleaned := make([]string, 0, len(mainIDs))
	seen := make(map[string]struct{}, len(mainIDs))
	for _, id := range mainIDs {
		mainID := strings.TrimSpace(id)
		if mainID == "" {
			continue
		}
		if _, ok := seen[mainID]; ok {
			continue
		}
		seen[mainID] = struct{}{}
		cleaned = append(cleaned, mainID)
	}
	if len(cleaned) == 0 {
		return countByMainID, nil
	}

	type row struct {
		MainUniqueID string `gorm:"column:main_unique_id"`
		Total        int64  `gorm:"column:total"`
	}
	var rows []row
	err := t.db.WithContext(ctx).
		Table(model.LLMAnalysisResult{}.TableName()).
		Select("main_unique_id, COUNT(*) AS total").
		Where("main_unique_id IN ?", cleaned).
		Group("main_unique_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, item := range rows {
		mainID := strings.TrimSpace(item.MainUniqueID)
		if mainID == "" {
			continue
		}
		countByMainID[mainID] = item.Total
	}
	return countByMainID, nil
}

// HasComplaintThreatAndPaymentCategoryByMainID 校验 main_id 下是否同时存在投诉威胁(排除指定 sub_type)和支付通道两类记录。
func (t *taskCallRepository) HasComplaintThreatAndPaymentCategoryByMainID(ctx context.Context, mainID, complaintCategory, paymentCategory, excludedSubType string) (bool, error) {
	mainID = strings.TrimSpace(mainID)
	complaintCategory = strings.TrimSpace(complaintCategory)
	paymentCategory = strings.TrimSpace(paymentCategory)
	excludedSubType = strings.TrimSpace(excludedSubType)
	if mainID == "" || complaintCategory == "" || paymentCategory == "" {
		return false, nil
	}

	var categoryCount int64
	err := t.db.WithContext(ctx).
		Model(&model.LLMAnalysisResult{}).
		Where("main_unique_id = ?", mainID).
		Where("(category = ? AND (sub_type IS NULL OR sub_type = '' OR sub_type <> ?)) OR category = ?", complaintCategory, excludedSubType, paymentCategory).
		Distinct("category").
		Count(&categoryCount).Error
	if err != nil {
		return false, err
	}

	return categoryCount >= requiredRiskTagCategoryCount, nil
}

func (t *taskCallRepository) UpdateTaskCallTrunkNumberByMainID(ctx context.Context, mainID, numberTrunk string, ringingTime *time.Time) (int64, error) {
	if mainID == "" || numberTrunk == "" {
		return 0, nil
	}
	updates := map[string]any{"trunk_number": numberTrunk}
	if ringingTime != nil {
		updates["ringing_time"] = *ringingTime
	}
	result := t.db.WithContext(ctx).
		Model(&model.TaskCall{}).
		Where("main_id = ?", mainID).
		Updates(updates)
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

func (t *taskCallRepository) CreateTaskCall(ctx context.Context, data model.TaskCall) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

func (t *taskCallRepository) CreateTaskCallLossCdrDetail(ctx context.Context, data model.TaskCallLossCdrDetail) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

func (t *taskCallRepository) GetNextCallMissCountByCustomerPhone(ctx context.Context, customerPhone string) (int, error) {
	customerPhone = strings.TrimSpace(customerPhone)
	if customerPhone == "" {
		return 1, nil
	}

	var nextCount int
	err := t.db.WithContext(ctx).Raw(`
		SELECT COUNT(1) + 1 AS next_count
		FROM t_task_call_loss_cdr_detail
		WHERE customer_number = ?
		  AND id > COALESCE((
			SELECT MAX(id)
			FROM t_task_call_loss_cdr_detail
			WHERE customer_number = ? AND handle_status = 1
		  ), 0)
	`, customerPhone, customerPhone).Scan(&nextCount).Error
	if err != nil {
		return 0, err
	}
	if nextCount <= 0 {
		return 1, nil
	}

	return nextCount, nil
}

func (t *taskCallRepository) UpdateTaskCallLossCdrHandleStatusByCustomerPhone(ctx context.Context, customerPhone string) (int64, error) {
	customerPhone = strings.TrimSpace(customerPhone)
	if customerPhone == "" {
		return 0, nil
	}

	result := t.db.WithContext(ctx).
		Model(&model.TaskCallLossCdrDetail{}).
		Where("customer_number = ?", customerPhone).
		Update("handle_status", 1)
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

//nolint:lll
func (t *taskCallRepository) FindTaskCallLossCdrDetails(ctx context.Context, query TaskCallLossCdrDetailsQuery) ([]model.TaskCallLossCdrDetail, int64, error) {
	var list []model.TaskCallLossCdrDetail
	db := t.db.WithContext(ctx).
		Model(&model.TaskCallLossCdrDetail{}).
		Select("id, main_unique_id, depart_code, customer_number, hotline, ivr_flows, ivr_name, status_result, call_start_time, handle_seconds, first_call_qname, first_call_qno, first_call_cname, first_call_cno, call_miss_count, handle_status, seat_name, remark")
	db = applyTaskCallLossCdrDetailsFilters(db, query)

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}
	offset := (query.Page - 1) * query.PageSize

	if err := db.Order("id DESC").Limit(query.PageSize).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (t *taskCallRepository) FindTaskCallLossCdrDetailIDs(ctx context.Context, query TaskCallLossCdrDetailsQuery) ([]uint64, error) {
	var ids []uint64
	db := t.db.WithContext(ctx).
		Model(&model.TaskCallLossCdrDetail{}).
		Select("id")
	db = applyTaskCallLossCdrDetailsFilters(db, query)

	if err := db.Order("id DESC").Pluck("id", &ids).Error; err != nil {
		return nil, err
	}

	return ids, nil
}

//nolint:mnd
func (t *taskCallRepository) BatchUpdateTaskCallLossCdrSeatIDByIDs(ctx context.Context, ids []uint64, seatID, seatName string) (int64, error) {
	seatID = strings.TrimSpace(seatID)
	seatName = strings.TrimSpace(seatName)
	if len(ids) == 0 || seatID == "" {
		return 0, nil
	}
	updates := map[string]any{"seat_id": seatID, "seat_name": seatName, "handle_status": 2}
	result := t.db.WithContext(ctx).
		Model(&model.TaskCallLossCdrDetail{}).
		Where("id IN ?", ids).
		Updates(updates)
	if result.Error != nil {
		return 0, result.Error
	}

	return result.RowsAffected, nil
}

func applyTaskCallLossCdrDetailsFilters(db *gorm.DB, query TaskCallLossCdrDetailsQuery) *gorm.DB {
	if query.CustomerNumber = strings.TrimSpace(query.CustomerNumber); query.CustomerNumber != "" {
		db = db.Where("customer_number LIKE ?", "%"+query.CustomerNumber+"%")
	}
	if query.MainUniqueID = strings.TrimSpace(query.MainUniqueID); query.MainUniqueID != "" {
		db = db.Where("main_unique_id = ?", query.MainUniqueID)
	}
	if query.DepartCode = strings.TrimSpace(query.DepartCode); query.DepartCode != "" {
		db = db.Where("depart_code = ?", query.DepartCode)
	}
	if statusResults := trimStringList(query.StatusResult); len(statusResults) > 0 {
		db = db.Where("status_result IN ?", statusResults)
	}
	if query.Hotline = strings.TrimSpace(query.Hotline); query.Hotline != "" {
		db = db.Where("hotline = ?", query.Hotline)
	}
	if query.SeatID = strings.TrimSpace(query.SeatID); query.SeatID != "" {
		db = db.Where("seat_id = ?", query.SeatID)
	}
	if query.SeatName = strings.TrimSpace(query.SeatName); query.SeatName != "" {
		db = db.Where("seat_name = ?", query.SeatName)
	}
	if firstCallQnos := trimStringList(query.FirstCallQno); len(firstCallQnos) > 0 {
		db = db.Where("first_call_qno IN ?", firstCallQnos)
	}
	if query.StartTimeFrom != nil {
		db = db.Where("call_start_time >= ?", *query.StartTimeFrom)
	}
	if query.StartTimeTo != nil {
		db = db.Where("call_start_time <= ?", *query.StartTimeTo)
	}
	if len(query.HandleStatus) > 0 {
		db = db.Where("handle_status IN ?", query.HandleStatus)
	}

	return db
}

func trimStringList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		if s := strings.TrimSpace(v); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// FindCallsByFilters 实现按条件分页查询
func (t *taskCallRepository) FindCallsByFilters(ctx context.Context, customerPhone string, userId uint, startTime, endTime *time.Time, page, pageSize int) ([]model.TaskCall, int64, error) {
	var list []model.TaskCall
	buildQuery := func() *gorm.DB {
		db := t.db.WithContext(ctx).Table("t_task_call tc")
		if userId != 0 {
			db = db.Where("tc.seat_id = ?", strconv.Itoa(int(userId)))
		}
		if startTime != nil {
			db = db.Where("tc.call_start_time >= ?", *startTime)
		}
		if endTime != nil {
			db = db.Where("tc.call_start_time <= ?", *endTime)
		}
		if customerPhone != "" {
			db = db.Where("tc.customer_phone = ?", customerPhone)
		}
		return db
	}

	var total int64
	if err := buildQuery().Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	if err := buildQuery().Order("tc.call_start_time desc").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// FindCallsByFiltersV2 在原有 allCalls 逻辑基础上，补充当前坐席参与过转接(main_id)的通话查询。
func (t *taskCallRepository) FindCallsByFiltersV2(ctx context.Context, customerPhone string, userId uint, startTime, endTime *time.Time, page, pageSize int) ([]model.TaskCall, int64, error) {
	var list []model.TaskCall
	buildQuery := func() *gorm.DB {
		db := t.db.WithContext(ctx).Table("t_task_call tc")
		if userId != 0 {
			seatID := strconv.FormatUint(uint64(userId), 10)

			directSeatWhere := "tca.seat_id = ?"
			directSeatArgs := []any{seatID}
			transferWhere := "tct.is_valid = 1 AND (tct.from_seat_id = ? OR tct.to_seat_id = ?)"
			transferArgs := []any{seatID, seatID}

			if startTime != nil {
				directSeatWhere += " AND tca.call_start_time >= ?"
				directSeatArgs = append(directSeatArgs, *startTime)
				transferWhere += " AND tc2.call_start_time >= ?"
				transferArgs = append(transferArgs, *startTime)
			}
			if endTime != nil {
				directSeatWhere += " AND tca.call_start_time <= ?"
				directSeatArgs = append(directSeatArgs, *endTime)
				transferWhere += " AND tc2.call_start_time <= ?"
				transferArgs = append(transferArgs, *endTime)
			}
			if customerPhone != "" {
				directSeatWhere += " AND tca.customer_phone = ?"
				directSeatArgs = append(directSeatArgs, customerPhone)
				transferWhere += " AND tc2.customer_phone = ?"
				transferArgs = append(transferArgs, customerPhone)
			}

			seatMainIDsSQL := `
				SELECT tca.main_id
				FROM t_task_call tca
				WHERE ` + directSeatWhere + `
				UNION DISTINCT
				SELECT tc2.main_id
				FROM t_task_call_transfer tct
				JOIN t_task_call tc2 ON tc2.main_id  = tct.main_id 
				WHERE ` + transferWhere

			joinArgs := make([]any, 0, len(directSeatArgs)+len(transferArgs))
			joinArgs = append(joinArgs, directSeatArgs...)
			joinArgs = append(joinArgs, transferArgs...)

			// 先裁剪 main_id，再回表查明细；比 OR 条件更容易命中索引。
			db = db.Joins(
				"JOIN ("+seatMainIDsSQL+") seat_main_ids ON seat_main_ids.main_id  = tc.main_id",
				joinArgs...,
			)
		}
		if startTime != nil {
			db = db.Where("tc.call_start_time >= ?", *startTime)
		}
		if endTime != nil {
			db = db.Where("tc.call_start_time <= ?", *endTime)
		}
		if customerPhone != "" {
			db = db.Where("tc.customer_phone = ?", customerPhone)
		}
		return db
	}

	var total int64
	if err := buildQuery().Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	if err := buildQuery().Order("tc.call_start_time DESC, tc.id DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (t *taskCallRepository) FindCallsByMainIDs(ctx context.Context, mainIDs []string) ([]model.TaskCall, error) {
	if len(mainIDs) == 0 {
		return []model.TaskCall{}, nil
	}

	var list []model.TaskCall
	err := t.db.WithContext(ctx).
		Table("t_task_call tc").
		Select("tc.*").
		Where("tc.main_id IN ?", mainIDs).
		Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (t *taskCallRepository) ListTransferSeatRoutesByMainIDs(ctx context.Context, mainIDs []string) ([]TaskCallTransferSeatRoute, error) {
	if len(mainIDs) == 0 {
		return []TaskCallTransferSeatRoute{}, nil
	}

	var rows []TaskCallTransferSeatRoute
	err := t.db.WithContext(ctx).
		Table("t_task_call_transfer").
		Select("main_id, from_seat_name, to_seat_name").
		Where("is_valid = 1 AND main_id IN ?", mainIDs).
		Order("main_id ASC, transfer_round ASC, event_time ASC, id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func (t *taskCallRepository) ListTransferRecordsByMainIDs(ctx context.Context, mainIDs []string) ([]model.TaskCallTransfer, error) {
	if len(mainIDs) == 0 {
		return []model.TaskCallTransfer{}, nil
	}

	var rows []model.TaskCallTransfer
	err := t.db.WithContext(ctx).
		Table("t_task_call_transfer").
		Where("is_valid = 1 AND main_id IN ?", mainIDs).
		Order("main_id ASC, transfer_round ASC, event_time ASC, id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	return rows, nil
}

// FindCallsForCallDataPage 为通话数据页提供独立分页查询。
// 支持：手机号、关联手机号、服务总结模板、部门(depart_code)、坐席(seat_id)过滤。
//
//nolint:lll
func (t *taskCallRepository) FindCallsForCallDataPage(ctx context.Context, customerPhone, relatedPhone, templateID, seatID, trunkNumber, mainID string, callType, callStatus int, isTransfer *int, departCodes []string, startTime, endTime *time.Time, page, pageSize int) ([]model.TaskCall, int64, error) {
	buildQuery := func() *gorm.DB {
		db := t.db.WithContext(ctx).
			Table("t_task_call tc").
			Select("tc.main_id, tc.call_id, tc.call_type, tc.call_status, tc.customer_phone, tc.call_start_time, tc.ringing_time, tc.connect_time, tc.call_end_time, tc.seat_id, tc.seat_name, tc.first_call_cno, tc.trunk_number, tc.recording_url, tc.duration_seconds, tc.hangup_by")

		if startTime != nil {
			db = db.Where("tc.call_start_time >= ?", *startTime)
		}
		if endTime != nil {
			db = db.Where("tc.call_start_time <= ?", *endTime)
		}
		if seatID != "" {
			db = db.Where("tc.seat_id = ?", seatID)
		}
		if customerPhone != "" {
			db = db.Where("tc.customer_phone = ?", customerPhone)
		}
		if mainID != "" {
			db = db.Where("tc.main_id = ?", mainID)
		}

		if callType == 1 || callType == 2 {
			db = db.Where("tc.call_type = ?", callType)
		}
		if callStatus == 1 || callStatus == 2 {
			db = db.Where("tc.call_status = ?", callStatus)
		}
		if len(departCodes) > 0 {
			db = db.Where("tc.depart_code IN ?", departCodes)
		}
		if trunkNumber != "" {
			db = db.Where("tc.trunk_number = ?", trunkNumber)
		}

		if isTransfer != nil {
			switch *isTransfer {
			case callDataPageNonTransfer:
				db = db.Where("(tc.state_action IS NULL OR tc.state_action = '' OR tc.state_action <> ?)", stateActionBusyTransfer)
			case callDataPageTransfer:
				db = db.Where("tc.state_action = ?", stateActionBusyTransfer)
			}
		}
		if templateID != "" {
			templateMainSub := t.db.WithContext(ctx).
				Table("t_task_call_service_summary").
				Select("DISTINCT main_id").
				Where("template_id = ? AND is_deleted = 0  ", templateID)
			db = db.Joins("JOIN (?) tss ON tss.main_id = tc.main_id", templateMainSub)
		}
		if relatedPhone != "" {
			relatedMainSub := t.db.WithContext(ctx).
				Table("t_call_phone_association").
				Select("DISTINCT main_id").
				Where("provided_phone = ? AND is_deleted = 0 ", relatedPhone)
			db = db.Joins("JOIN (?) rpa ON rpa.main_id = tc.main_id", relatedMainSub)
		}
		return db
	}

	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * pageSize

	var (
		list  []model.TaskCall
		total int64
	)
	group, _ := errgroup.WithContext(ctx)

	group.Go(func() error {
		countDB := buildQuery().Session(&gorm.Session{}).Select("tc.id")
		return countDB.Count(&total).Error
	})

	group.Go(func() error {
		listDB := buildQuery().Order("tc.call_start_time desc")
		if pageSize > 0 {
			listDB = listDB.Limit(pageSize).Offset(offset)
		}
		return listDB.Find(&list).Error
	})

	if err := group.Wait(); err != nil {
		return nil, 0, fmt.Errorf("find calls for call data page: %w", err)
	}

	return list, total, nil
}

func (t *taskCallRepository) FindCallsByPhones(ctx context.Context, phones []string, page, pageSize int) ([]model.TaskCall, int64, error) {
	if len(phones) == 0 {
		return []model.TaskCall{}, 0, nil
	}

	var list []model.TaskCall
	db := t.db.WithContext(ctx).
		Table("t_task_call tc").
		Select("tc.*, tc.seat_name AS seat_code").
		Where("tc.customer_phone IN ?", phones)

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	if err := db.Order("tc.call_start_time desc").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (t *taskCallRepository) FindCallsByPhonesWithMainID(ctx context.Context, phones []string, mainID string, page, pageSize int) ([]model.TaskCall, int64, error) {
	trimmedMainID := strings.TrimSpace(mainID)
	if len(phones) == 0 && trimmedMainID == "" {
		return []model.TaskCall{}, 0, nil
	}

	var list []model.TaskCall
	db := t.db.WithContext(ctx).
		Table("t_task_call tc").
		Select("tc.*, tc.seat_name AS seat_code")

	if len(phones) > 0 && trimmedMainID != "" {
		db = db.Where("tc.customer_phone IN ? OR tc.main_id = ?", phones, trimmedMainID)
	} else if len(phones) > 0 {
		db = db.Where("tc.customer_phone IN ?", phones)
	} else {
		db = db.Where("tc.main_id = ?", trimmedMainID)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	if err := db.Order("tc.call_start_time desc").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (t *taskCallRepository) FindLatestByCustomerPhone(ctx context.Context, customerPhone string) (*model.TaskCall, bool, error) {
	if customerPhone == "" {
		return nil, false, nil
	}

	var data model.TaskCall
	err := t.db.WithContext(ctx).
		Where("customer_phone = ?", customerPhone).
		Order("call_start_time DESC, id DESC").
		First(&data).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &data, true, nil
}

func (t *taskCallRepository) FindLatestPendingMainIDBySeatID(ctx context.Context, seatID uint, since time.Time) (string, bool, error) {
	if seatID == 0 {
		return "", false, nil
	}

	var data model.TaskCall
	err := t.db.WithContext(ctx).
		Select("main_id").
		Where("seat_id = ? AND call_status = ? AND created_at >= ?", seatID, 0, since).
		Order("created_at DESC, id DESC").
		First(&data).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", false, nil
		}
		return "", false, err
	}

	return strings.TrimSpace(data.MainID), strings.TrimSpace(data.MainID) != "", nil
}

// CountInboundByPhone 统计手机号48小时内呼入已接通次数
func (t *taskCallRepository) CountInboundByPhone(ctx context.Context, phone string, since time.Time) (int, error) {
	var count int64
	err := t.db.WithContext(ctx).
		Model(&model.TaskCall{}).
		Where("customer_phone = ? AND call_type = ? AND call_status = ? AND call_start_time >= ?", phone, inboundCallType, answeredCallStatus, since).
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	return int(count), nil
}

// CountAnsweredInboundByPhones 统计手机号集合的呼入已接通次数。
func (t *taskCallRepository) CountAnsweredInboundByPhones(ctx context.Context, phones []string) (int64, error) {
	cleanedPhones := make([]string, 0, len(phones))
	seen := make(map[string]struct{}, len(phones))
	for _, phone := range phones {
		trimmed := strings.TrimSpace(phone)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		cleanedPhones = append(cleanedPhones, trimmed)
	}
	if len(cleanedPhones) == 0 {
		return 0, nil
	}

	var count int64
	err := t.db.WithContext(ctx).
		Table("t_task_call").
		Where("customer_phone IN ?", cleanedPhones).
		Where("call_type = ?", inboundCallType).
		Where("call_status = ?", answeredCallStatus).
		Count(&count).Error
	return count, err
}

// CountInboundByPhoneAndTime 统计手机号在指定时间之后的呼入次数
func (t *taskCallRepository) CountInboundByPhoneAndTime(ctx context.Context, phone string, startTime time.Time) (int64, error) {
	var count int64
	err := t.db.WithContext(ctx).
		Table("t_task_call").
		Where("customer_phone = ?", phone).
		Where("call_type = ?", inboundCallType).
		Where("call_start_time >= ?", startTime).
		Count(&count).Error
	return count, err
}

func (t *taskCallRepository) CountUnansweredWithFirstCallByTimeRange(ctx context.Context, startTime, endTime time.Time) (int64, error) {
	var count int64
	err := t.db.WithContext(ctx).
		Model(&model.TaskCall{}).
		Where("call_start_time >= ? AND call_start_time <= ?", startTime, endTime).
		Where("call_type = ?", 1).
		Where("call_status = ?", 1).
		Where("wait_queue_duration >= ?", 4). //nolint:mnd
		Where("first_call_qno IS NOT NULL AND first_call_qno != ''").
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

// FindLatestMainIDBySeatCode 根据 cno 查询最新通话的 main_unique_id
func (t *taskCallRepository) FindLatestMainIDBySeatCode(ctx context.Context, seatCode string) (string, bool, error) {
	seatCode = strings.TrimSpace(seatCode)
	if seatCode == "" {
		return "", false, nil
	}
	var data model.TiCallRecord
	err := t.db.WithContext(ctx).
		Select("main_unique_id").
		Where("cno = ? AND main_unique_id != ?", seatCode, "").
		Order("id DESC").
		First(&data).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", false, nil
		}
		return "", false, err
	}
	mainID := strings.TrimSpace(data.MainUniqueId)
	return mainID, mainID != "", nil
}

// FindTranscribeRecordsByMainID 根据 main_id 查询实时转写记录列表（按句子序号升序）
func (t *taskCallRepository) FindTranscribeRecordsByMainID(ctx context.Context, mainID string) ([]model.TiRealtimeTranscribeCallBackRaw, error) {
	if mainID == "" {
		return nil, nil
	}
	var list []model.TiRealtimeTranscribeCallBackRaw
	err := t.db.WithContext(ctx).
		Where("main_unique_id = ?", mainID).
		Order("sentence_begin_timestamp ASC, id ASC").
		Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

// FindLLMAnalysisResultsByMainIDAndBeginTimestamps 根据 main_id 和句子开始时间批量查询 LLM 分析结果
func (t *taskCallRepository) FindLLMAnalysisResultsByMainIDAndBeginTimestamps(ctx context.Context, mainID string, beginTimestamps []int64) ([]model.LLMAnalysisResult, error) {
	if mainID == "" || len(beginTimestamps) == 0 {
		return nil, nil
	}
	var list []model.LLMAnalysisResult
	err := t.db.WithContext(ctx).
		Where("main_unique_id = ? AND sentence_begin_timestamp IN ?", mainID, beginTimestamps).
		Order("sentence_begin_timestamp ASC, id DESC").
		Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}
