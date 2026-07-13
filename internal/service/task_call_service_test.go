package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/dto/req"
	"eggtart-backend/internal/model"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockTaskCallRepository 任务通话Repository的mock
type MockTaskCallRepository struct {
	mock.Mock
}

func (m *MockTaskCallRepository) FindCallsByPhonesWithMainID(ctx context.Context, phones []string, mainID string, page, pageSize int) ([]model.TaskCall, int64, error) {
	args := m.Called(ctx, phones, mainID, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]model.TaskCall), args.Get(1).(int64), args.Error(2)
}

// todo 临时
func (m *MockTaskCallRepository) CountInboundByPhone(ctx context.Context, phone string, since time.Time) (int, error) {
	args := m.Called(ctx, phone, since)
	return args.Int(0), args.Error(1)
}

func (m *MockTaskCallRepository) CountAnsweredInboundByPhones(ctx context.Context, phones []string) (int64, error) {
	args := m.Called(ctx, phones)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskCallRepository) CountInboundByPhoneAndTime(ctx context.Context, phone string, startTime time.Time) (int64, error) {
	args := m.Called(ctx, phone, startTime)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskCallRepository) CountUnansweredWithFirstCallByTimeRange(ctx context.Context, startTime time.Time, endTime time.Time) (int64, error) {
	args := m.Called(ctx, startTime, endTime)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskCallRepository) FindLatestMainIDBySeatCode(ctx context.Context, seatCode string) (string, bool, error) {
	args := m.Called(ctx, seatCode)
	return args.String(0), args.Bool(1), args.Error(2)
}

func (m *MockTaskCallRepository) FindTranscribeRecordsByMainID(ctx context.Context, mainID string) ([]model.TiRealtimeTranscribeCallBackRaw, error) {
	args := m.Called(ctx, mainID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.TiRealtimeTranscribeCallBackRaw), args.Error(1)
}

func (m *MockTaskCallRepository) FindLLMAnalysisResultsByMainIDAndBeginTimestamps(ctx context.Context, mainID string, beginTimestamps []int64) ([]model.LLMAnalysisResult, error) {
	args := m.Called(ctx, mainID, beginTimestamps)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.LLMAnalysisResult), args.Error(1)
}

func (m *MockTaskCallRepository) FindRealtimeTranscribeRawCleanupCutoffID(ctx context.Context, cutoffTime time.Time) (uint64, error) {
	args := m.Called(ctx, cutoffTime)
	return args.Get(0).(uint64), args.Error(1)
}

func (m *MockTaskCallRepository) DeleteRealtimeTranscribeRawBeforeID(ctx context.Context, cutoffID uint64, cutoffTime time.Time, batchSize int) (int64, error) {
	args := m.Called(ctx, cutoffID, cutoffTime, batchSize)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskCallRepository) AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockTaskCallRepository) FindLatestTiCallRecordByMainUniqueID(ctx context.Context, mainUniqueID string) (*model.TiCallRecord, bool, error) {
	args := m.Called(ctx, mainUniqueID)
	if args.Get(0) == nil {
		return nil, args.Bool(1), args.Error(2)
	}
	return args.Get(0).(*model.TiCallRecord), args.Bool(1), args.Error(2)
}

func (m *MockTaskCallRepository) CountTaskCallTransfer(ctx context.Context, mainID, fromCno, toCno string, eventTime time.Time) (int64, error) {
	args := m.Called(ctx, mainID, fromCno, toCno, eventTime)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskCallRepository) GetMaxTaskCallTransferRound(ctx context.Context, mainID string) (int, error) {
	args := m.Called(ctx, mainID)
	return args.Int(0), args.Error(1)
}

func (m *MockTaskCallRepository) CreateTaskCallTransfer(ctx context.Context, data model.TaskCallTransfer) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockTaskCallRepository) FindTaskCallByMainUniqueId(ctx context.Context, callId string) (*model.TaskCall, bool, error) {
	args := m.Called(ctx, callId)
	if args.Get(0) == nil {
		return nil, args.Bool(1), args.Error(2)
	}
	return args.Get(0).(*model.TaskCall), args.Bool(1), args.Error(2)
}

func (m *MockTaskCallRepository) CreateTaskCall(ctx context.Context, data model.TaskCall) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockTaskCallRepository) CreateTaskCallLossCdrDetail(ctx context.Context, data model.TaskCallLossCdrDetail) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockTaskCallRepository) GetNextCallMissCountByCustomerPhone(ctx context.Context, customerPhone string) (int, error) {
	args := m.Called(ctx, customerPhone)
	return args.Int(0), args.Error(1)
}

func (m *MockTaskCallRepository) UpdateTaskCallLossCdrHandleStatusByCustomerPhone(ctx context.Context, customerPhone string) (int64, error) {
	args := m.Called(ctx, customerPhone)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskCallRepository) FindTaskCallLossCdrDetails(ctx context.Context, query dao.TaskCallLossCdrDetailsQuery) ([]model.TaskCallLossCdrDetail, int64, error) {
	args := m.Called(ctx, query)
	return args.Get(0).([]model.TaskCallLossCdrDetail), args.Get(1).(int64), args.Error(2)
}

func (m *MockTaskCallRepository) FindTaskCallLossCdrDetailIDs(ctx context.Context, query dao.TaskCallLossCdrDetailsQuery) ([]uint64, error) {
	args := m.Called(ctx, query)
	return args.Get(0).([]uint64), args.Error(1)
}

func (m *MockTaskCallRepository) BatchUpdateTaskCallLossCdrSeatIDByIDs(ctx context.Context, ids []uint64, seatID, seatName string) (int64, error) {
	args := m.Called(ctx, ids, seatID, seatName)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskCallRepository) FindTaskCallByCallId(ctx context.Context, callId string) (*model.TaskCall, bool, error) {
	args := m.Called(ctx, callId)
	if args.Get(0) == nil {
		return nil, args.Bool(1), args.Error(2)
	}
	return args.Get(0).(*model.TaskCall), args.Bool(1), args.Error(2)
}

func (m *MockTaskCallRepository) FindIncomingNumberTrunkByMainID(ctx context.Context, mainID string) (string, bool, error) {
	args := m.Called(ctx, mainID)
	return args.String(0), args.Bool(1), args.Error(2)
}

func (m *MockTaskCallRepository) UpdateTaskCall(ctx context.Context, mainId string, data map[string]interface{}) (int64, error) {
	args := m.Called(ctx, mainId, data)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskCallRepository) CreateIncomingCallBackRaw(ctx context.Context, data model.IncomingCallCallbackRaw) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockTaskCallRepository) CreateTiChildCallBackRaw(ctx context.Context, data model.TiChildCallBackRaw) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockTaskCallRepository) CreateTiRealtimeTranscribeCallBackRaw(ctx context.Context, data model.TiRealtimeTranscribeCallBackRaw) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockTaskCallRepository) CreateLLMAnalysisResult(ctx context.Context, data model.LLMAnalysisResult) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockTaskCallRepository) CreateLLMAnalysisHitResult(ctx context.Context, data model.LLMAnalysisHitResult) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockTaskCallRepository) CountLLMAnalysisResultsByMainID(ctx context.Context, mainID string) (int64, error) {
	args := m.Called(ctx, mainID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskCallRepository) CountLLMAnalysisResultsByMainIDs(ctx context.Context, mainIDs []string) (map[string]int64, error) {
	args := m.Called(ctx, mainIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]int64), args.Error(1)
}

func (m *MockTaskCallRepository) HasComplaintThreatAndPaymentCategoryByMainID(ctx context.Context, mainID, complaintCategory, paymentCategory, excludedSubType string) (bool, error) {
	args := m.Called(ctx, mainID, complaintCategory, paymentCategory, excludedSubType)
	return args.Bool(0), args.Error(1)
}

func (m *MockTaskCallRepository) UpdateTaskCallTrunkNumberByMainID(ctx context.Context, mainID, numberTrunk string, ringingTime *time.Time) (int64, error) {
	args := m.Called(ctx, mainID, numberTrunk, ringingTime)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskCallRepository) FindCallsByFilters(ctx context.Context, customerPhone string, userId uint, startTime, endTime *time.Time, page, pageSize int) ([]model.TaskCall, int64, error) {
	args := m.Called(ctx, customerPhone, userId, startTime, endTime, page, pageSize)
	return args.Get(0).([]model.TaskCall), args.Get(1).(int64), args.Error(2)
}

func (m *MockTaskCallRepository) FindCallsByFiltersV2(ctx context.Context, customerPhone string, userId uint, startTime, endTime *time.Time, page, pageSize int) ([]model.TaskCall, int64, error) {
	args := m.Called(ctx, customerPhone, userId, startTime, endTime, page, pageSize)
	return args.Get(0).([]model.TaskCall), args.Get(1).(int64), args.Error(2)
}

func (m *MockTaskCallRepository) FindCallsForCallDataPage(ctx context.Context, customerPhone, relatedPhone, templateID, seatID, trunkNumber, mainID string, callType, callStatus int, isTransfer *int, departCodes []string, startTime, endTime *time.Time, page, pageSize int) ([]model.TaskCall, int64, error) {
	args := m.Called(ctx, customerPhone, relatedPhone, templateID, seatID, trunkNumber, mainID, callType, callStatus, isTransfer, departCodes, startTime, endTime, page, pageSize)
	return args.Get(0).([]model.TaskCall), args.Get(1).(int64), args.Error(2)
}

func (m *MockTaskCallRepository) FindCallsByPhone(ctx context.Context, phone string, page, pageSize int) ([]model.TaskCall, int64, error) {
	args := m.Called(ctx, phone, page, pageSize)
	return args.Get(0).([]model.TaskCall), args.Get(1).(int64), args.Error(2)
}

func (m *MockTaskCallRepository) FindCallsByPhones(ctx context.Context, phones []string, page, pageSize int) ([]model.TaskCall, int64, error) {
	args := m.Called(ctx, phones, page, pageSize)
	return args.Get(0).([]model.TaskCall), args.Get(1).(int64), args.Error(2)
}

func (m *MockTaskCallRepository) FindCallsByMainIDs(ctx context.Context, mainIDs []string) ([]model.TaskCall, error) {
	args := m.Called(ctx, mainIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.TaskCall), args.Error(1)
}

func (m *MockTaskCallRepository) ListTransferSeatRoutesByMainIDs(ctx context.Context, mainIDs []string) ([]dao.TaskCallTransferSeatRoute, error) {
	args := m.Called(ctx, mainIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]dao.TaskCallTransferSeatRoute), args.Error(1)
}

func (m *MockTaskCallRepository) ListTransferRecordsByMainIDs(ctx context.Context, mainIDs []string) ([]model.TaskCallTransfer, error) {
	args := m.Called(ctx, mainIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.TaskCallTransfer), args.Error(1)
}

func (m *MockTaskCallRepository) FindLatestByCustomerPhone(ctx context.Context, customerPhone string) (*model.TaskCall, bool, error) {
	args := m.Called(ctx, customerPhone)
	if args.Get(0) == nil {
		return nil, args.Bool(1), args.Error(2)
	}
	return args.Get(0).(*model.TaskCall), args.Bool(1), args.Error(2)
}

func (m *MockTaskCallRepository) FindLatestPendingMainIDBySeatID(ctx context.Context, seatID uint, since time.Time) (string, bool, error) {
	args := m.Called(ctx, seatID, since)
	return args.String(0), args.Bool(1), args.Error(2)
}

// MockTicketRecordRepository 工单记录Repository的mock
type MockTicketRecordRepository struct {
	mock.Mock
}

func (m *MockTicketRecordRepository) Create(ctx context.Context, record *model.TicketRecord) error {
	args := m.Called(ctx, record)
	return args.Error(0)
}

func (m *MockTicketRecordRepository) Update(ctx context.Context, record *model.TicketRecord) error {
	args := m.Called(ctx, record)
	return args.Error(0)
}

func (m *MockTicketRecordRepository) Delete(ctx context.Context, id uint64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTicketRecordRepository) FindByID(ctx context.Context, id uint64) (*model.TicketRecord, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.TicketRecord), args.Error(1)
}

func (m *MockTicketRecordRepository) ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketRecord, error) {
	args := m.Called(ctx, ticketID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.TicketRecord), args.Error(1)
}

func (m *MockTicketRecordRepository) LastByTicketIDs(ctx context.Context, ticketIDs []uint64, seatVisibleOnly *bool) (map[uint64]*model.TicketRecord, error) {
	args := m.Called(ctx, ticketIDs, seatVisibleOnly)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[uint64]*model.TicketRecord), args.Error(1)
}

func (m *MockTicketRecordRepository) UpdateCallID(ctx context.Context, id uint64, callID string) error {
	args := m.Called(ctx, id, callID)
	return args.Error(0)
}

// setupTestService 创建测试用的service实例
func setupTestService() (*taskCallService, *MockTaskCallRepository, *MockTicketRecordRepository) {
	mockTaskCallRepo := new(MockTaskCallRepository)
	mockTicketRecordRepo := new(MockTicketRecordRepository)

	service := &taskCallService{
		repo:             mockTaskCallRepo,
		readRepo:         mockTaskCallRepo,
		ticketRecordRepo: mockTicketRecordRepo,
	}

	return service, mockTaskCallRepo, mockTicketRecordRepo
}

// TestTiCallHangUpHandle_WorkOrderOutCall_Success 测试工单外呼场景 - 成功
func TestTiCallHangUpHandle_WorkOrderOutCall_Success(t *testing.T) {
	service, mockTaskCallRepo, mockTicketRecordRepo := setupTestService()
	ctx := context.Background()

	// 构造请求参数（URL decode后的extend_params: {"ticket_record_id":59}）
	callHangUpData := req.TiCallHangUpReq{
		CallBackType:       "1",
		ChannalType:        "WORK_ORDER_OUTCALL",
		ExtendParams:       `{"ticket_record_id":59}`,
		MainUniqueId:       "medias_2-1774406775.27698",
		CallId:             "97eff9f7-3dbc-470e-92ff-e8abc310d31c",
		CustomerNumber:     "13800138001",
		CustomerProvince:   "北京",
		CustomerCity:       "北京",
		CustomerAreaCode:   "010",
		Status:             30,
		CallType:           "4",
		EnterpriseId:       "8014636",
		Clid:               "02168628999",
		Cno:                "0005",
		AgentNumber:        "0005",
		StartTime:          "1774406775",
		EndTime:            "1774406776",
		EndReason:          "1000",
		CustomerNumberType: "2",
	}

	// 设置mock期望
	// 1. 更新工单记录的call_id
	mockTicketRecordRepo.On("UpdateCallID", ctx, uint64(59), "97eff9f7-3dbc-470e-92ff-e8abc310d31c").Return(nil)

	// 2. 检查任务通话记录是否存在
	mockTaskCallRepo.On("FindTaskCallByMainUniqueId", ctx, "medias_2-1774406775.27698").
		Return(&model.TaskCall{MainID: "medias_2-1774406775.27698"}, true, nil)

	// 3. 更新任务通话记录
	mockTaskCallRepo.On("UpdateTaskCall", ctx, "medias_2-1774406775.27698", mock.Anything).
		Return(int64(1), nil)

	// 执行测试
	result := service.TiCallHangUpHandle(ctx, callHangUpData)

	// 验证结果
	assert.Nil(t, result)
	mockTicketRecordRepo.AssertExpectations(t)
	mockTaskCallRepo.AssertExpectations(t)
}

// TestTiCallHangUpHandle_NotWorkOrderOutCall 测试非工单外呼场景
func TestTiCallHangUpHandle_NotWorkOrderOutCall(t *testing.T) {
	service, mockTaskCallRepo, mockTicketRecordRepo := setupTestService()
	ctx := context.Background()

	// 构造请求参数 - 非工单外呼（call_back_type不为1）
	callHangUpData := req.TiCallHangUpReq{
		CallBackType:   "2", // 不是1，不处理工单外呼
		ChannalType:    "WORK_ORDER_OUTCALL",
		ExtendParams:   `{"ticket_record_id":59}`,
		MainUniqueId:   "medias_2-1774406775.27698",
		CallId:         "97eff9f7-3dbc-470e-92ff-e8abc310d31c",
		CustomerNumber: "13800138001",
		Status:         30,
		CallType:       "4",
		EnterpriseId:   "8014636",
		StartTime:      "1774406775",
		EndTime:        "1774406776",
	}

	// 设置mock期望 - 不调用工单记录更新
	// 1. 检查任务通话记录是否存在
	mockTaskCallRepo.On("FindTaskCallByMainUniqueId", ctx, "medias_2-1774406775.27698").
		Return(&model.TaskCall{MainID: "medias_2-1774406775.27698"}, true, nil)

	// 2. 更新任务通话记录
	mockTaskCallRepo.On("UpdateTaskCall", ctx, "medias_2-1774406775.27698", mock.Anything).
		Return(int64(1), nil)

	// 执行测试
	result := service.TiCallHangUpHandle(ctx, callHangUpData)

	// 验证结果
	assert.Nil(t, result)
	// 验证没有调用工单记录相关方法
	mockTicketRecordRepo.AssertNotCalled(t, "UpdateCallID")
	mockTaskCallRepo.AssertExpectations(t)
}

// TestTiCallHangUpHandle_WorkOrderOutCall_UpdateCallIDFailed 测试工单外呼 - 更新call_id失败但不影响主流程
func TestTiCallHangUpHandle_WorkOrderOutCall_UpdateCallIDFailed(t *testing.T) {
	service, mockTaskCallRepo, mockTicketRecordRepo := setupTestService()
	ctx := context.Background()

	// 构造请求参数
	callHangUpData := req.TiCallHangUpReq{
		CallBackType:   "1",
		ChannalType:    "WORK_ORDER_OUTCALL",
		ExtendParams:   `{"ticket_record_id":59}`,
		MainUniqueId:   "medias_2-1774406775.27698",
		CallId:         "97eff9f7-3dbc-470e-92ff-e8abc310d31c",
		CustomerNumber: "13800138001",
		Status:         30,
		CallType:       "4",
		EnterpriseId:   "8014636",
		StartTime:      "1774406775",
		EndTime:        "1774406776",
	}

	// 设置mock期望 - 更新call_id失败
	mockTicketRecordRepo.On("UpdateCallID", ctx, uint64(59), "97eff9f7-3dbc-470e-92ff-e8abc310d31c").
		Return(errors.New("update failed"))

	// 但主流程继续
	mockTaskCallRepo.On("FindTaskCallByMainUniqueId", ctx, "medias_2-1774406775.27698").
		Return(&model.TaskCall{MainID: "medias_2-1774406775.27698"}, true, nil)

	mockTaskCallRepo.On("UpdateTaskCall", ctx, "medias_2-1774406775.27698", mock.Anything).
		Return(int64(1), nil)

	// 执行测试
	result := service.TiCallHangUpHandle(ctx, callHangUpData)

	// 验证结果 - 即使工单记录更新失败，主流程也应该继续
	assert.Nil(t, result)
	mockTicketRecordRepo.AssertExpectations(t)
	mockTaskCallRepo.AssertExpectations(t)
}

// TestTiCallHangUpHandle_InvalidExtendParams 测试无效的extend_params
func TestTiCallHangUpHandle_InvalidExtendParams(t *testing.T) {
	service, mockTaskCallRepo, mockTicketRecordRepo := setupTestService()
	ctx := context.Background()

	// 构造请求参数 - 无效的JSON
	callHangUpData := req.TiCallHangUpReq{
		CallBackType:   "1",
		ChannalType:    "WORK_ORDER_OUTCALL",
		ExtendParams:   `invalid json`,
		MainUniqueId:   "medias_2-1774406775.27698",
		CallId:         "97eff9f7-3dbc-470e-92ff-e8abc310d31c",
		CustomerNumber: "13800138001",
		//Status:         "30",
		CallType:     "4",
		EnterpriseId: "8014636",
		StartTime:    "1774406775",
		EndTime:      "1774406776",
	}

	// 设置mock期望 - 不调用工单记录更新（因为解析失败）
	mockTaskCallRepo.On("FindTaskCallByMainUniqueId", ctx, "medias_2-1774406775.27698").
		Return(&model.TaskCall{MainID: "medias_2-1774406775.27698"}, true, nil)

	mockTaskCallRepo.On("UpdateTaskCall", ctx, "medias_2-1774406775.27698", mock.Anything).
		Return(int64(1), nil)

	// 执行测试
	result := service.TiCallHangUpHandle(ctx, callHangUpData)

	// 验证结果 - 即使extend_params解析失败，主流程也应该继续
	assert.Nil(t, result)
	mockTicketRecordRepo.AssertNotCalled(t, "UpdateCallID")
	mockTaskCallRepo.AssertExpectations(t)
}

// TestTiCallHangUpHandle_EmptyTicketRecordID 测试空的ticket_record_id
func TestTiCallHangUpHandle_EmptyTicketRecordID(t *testing.T) {
	service, mockTaskCallRepo, mockTicketRecordRepo := setupTestService()
	ctx := context.Background()

	// 构造请求参数 - ticket_record_id为0
	callHangUpData := req.TiCallHangUpReq{
		CallBackType:   "1",
		ChannalType:    "WORK_ORDER_OUTCALL",
		ExtendParams:   `{"ticket_record_id":0}`,
		MainUniqueId:   "medias_2-1774406775.27698",
		CallId:         "97eff9f7-3dbc-470e-92ff-e8abc310d31c",
		CustomerNumber: "13800138001",
		Status:         30,
		CallType:       "4",
		EnterpriseId:   "8014636",
		StartTime:      "1774406775",
		EndTime:        "1774406776",
	}

	// 设置mock期望 - 不调用工单记录更新
	mockTaskCallRepo.On("FindTaskCallByMainUniqueId", ctx, "medias_2-1774406775.27698").
		Return(&model.TaskCall{MainID: "medias_2-1774406775.27698"}, true, nil)

	mockTaskCallRepo.On("UpdateTaskCall", ctx, "medias_2-1774406775.27698", mock.Anything).
		Return(int64(1), nil)

	// 执行测试
	result := service.TiCallHangUpHandle(ctx, callHangUpData)

	// 验证结果
	assert.Nil(t, result)
	mockTicketRecordRepo.AssertNotCalled(t, "UpdateCallID")
	mockTaskCallRepo.AssertExpectations(t)
}

// TestTiCallHangUpHandle_URLEncodedExtendParams 测试URL编码格式的extend_params（非标准JSON格式）
func TestTiCallHangUpHandle_URLEncodedExtendParams(t *testing.T) {
	service, mockTaskCallRepo, mockTicketRecordRepo := setupTestService()
	ctx := context.Background()

	// 构造请求参数 - URL编码格式的extend_params（非标准JSON：键名无引号）
	callHangUpData := req.TiCallHangUpReq{
		CallBackType:       "1",
		ChannalType:        "WORK_ORDER_OUTCALL",
		ExtendParams:       "%7Bticket_record_id%3A60%7D", // URL编码的 {ticket_record_id:60}（非标准JSON）
		MainUniqueId:       "medias_2-1774406775.27698",
		CallId:             "97eff9f7-3dbc-470e-92ff-e8abc310d31c",
		CustomerNumber:     "13800138001",
		CustomerProvince:   "北京",
		CustomerCity:       "北京",
		CustomerAreaCode:   "010",
		Status:             30,
		CallType:           "4",
		EnterpriseId:       "8014636",
		Clid:               "02168628999",
		Cno:                "0005",
		AgentNumber:        "0005",
		StartTime:          "1774406775",
		EndTime:            "1774406776",
		EndReason:          "1000",
		CustomerNumberType: "2",
	}

	// 设置mock期望
	// 1. 更新工单记录的call_id（使用正则提取的ID：60）
	mockTicketRecordRepo.On("UpdateCallID", ctx, uint64(60), "97eff9f7-3dbc-470e-92ff-e8abc310d31c").Return(nil)

	// 2. 检查任务通话记录是否存在
	mockTaskCallRepo.On("FindTaskCallByMainUniqueId", ctx, "medias_2-1774406775.27698").
		Return(&model.TaskCall{MainID: "medias_2-1774406775.27698"}, true, nil)

	// 3. 更新任务通话记录
	mockTaskCallRepo.On("UpdateTaskCall", ctx, "medias_2-1774406775.27698", mock.Anything).
		Return(int64(1), nil)

	// 执行测试
	result := service.TiCallHangUpHandle(ctx, callHangUpData)

	// 验证结果
	assert.Nil(t, result)
	mockTicketRecordRepo.AssertExpectations(t)
	mockTaskCallRepo.AssertExpectations(t)
}

// TestTiCallHangUpHandle_TaskCallNotExists 测试任务通话记录不存在
func TestTiCallHangUpHandle_TaskCallNotExists(t *testing.T) {
	service, mockTaskCallRepo, mockTicketRecordRepo := setupTestService()
	ctx := context.Background()

	// 构造请求参数
	callHangUpData := req.TiCallHangUpReq{
		CallBackType:   "1",
		ChannalType:    "WORK_ORDER_OUTCALL",
		ExtendParams:   `{"ticket_record_id":59}`,
		MainUniqueId:   "medias_2-1774406775.27698",
		CallId:         "97eff9f7-3dbc-470e-92ff-e8abc310d31c",
		CustomerNumber: "13800138001",
		Status:         30,
		CallType:       "4",
		EnterpriseId:   "8014636",
		StartTime:      "1774406775",
		EndTime:        "1774406776",
	}

	// 设置mock期望
	mockTicketRecordRepo.On("UpdateCallID", ctx, uint64(59), "97eff9f7-3dbc-470e-92ff-e8abc310d31c").Return(nil)

	// 任务通话记录不存在
	mockTaskCallRepo.On("FindTaskCallByMainUniqueId", ctx, "medias_2-1774406775.27698").
		Return(nil, false, nil)

	// 不存在时走兜底新建
	mockTaskCallRepo.On("CreateTaskCall", ctx, mock.Anything).
		Return(nil)

	// 执行测试
	result := service.TiCallHangUpHandle(ctx, callHangUpData)

	// 验证结果 - 应该兜底创建成功
	assert.Nil(t, result)
	mockTicketRecordRepo.AssertExpectations(t)
	mockTaskCallRepo.AssertExpectations(t)
}

// TestTiCallHangUpHandle_CheckExistsError 测试检查任务通话记录时出错
func TestTiCallHangUpHandle_CheckExistsError(t *testing.T) {
	service, mockTaskCallRepo, mockTicketRecordRepo := setupTestService()
	ctx := context.Background()

	// 构造请求参数
	callHangUpData := req.TiCallHangUpReq{
		CallBackType:   "1",
		ChannalType:    "WORK_ORDER_OUTCALL",
		ExtendParams:   `{"ticket_record_id":59}`,
		MainUniqueId:   "medias_2-1774406775.27698",
		CallId:         "97eff9f7-3dbc-470e-92ff-e8abc310d31c",
		CustomerNumber: "13800138001",
		Status:         30,
		CallType:       "4",
		EnterpriseId:   "8014636",
		StartTime:      "1774406775",
		EndTime:        "1774406776",
	}

	// 设置mock期望
	mockTicketRecordRepo.On("UpdateCallID", ctx, uint64(59), "97eff9f7-3dbc-470e-92ff-e8abc310d31c").Return(nil)

	// 检查任务通话记录时出错
	mockTaskCallRepo.On("FindTaskCallByMainUniqueId", ctx, "medias_2-1774406775.27698").
		Return(nil, false, errors.New("database error"))

	// 执行测试
	result := service.TiCallHangUpHandle(ctx, callHangUpData)

	// 验证结果 - 应该返回错误
	assert.NotNil(t, result)
	assert.Contains(t, result.(error).Error(), "检查任务通话记录失败")
	mockTicketRecordRepo.AssertExpectations(t)
	mockTaskCallRepo.AssertExpectations(t)
}

// TestTiCallHangUpHandle_UpdateTaskCallError 测试更新任务通话记录时出错
func TestTiCallHangUpHandle_UpdateTaskCallError(t *testing.T) {
	service, mockTaskCallRepo, mockTicketRecordRepo := setupTestService()
	ctx := context.Background()

	// 构造请求参数
	callHangUpData := req.TiCallHangUpReq{
		CallBackType:   "1",
		ChannalType:    "WORK_ORDER_OUTCALL",
		ExtendParams:   `{"ticket_record_id":59}`,
		MainUniqueId:   "medias_2-1774406775.27698",
		CallId:         "97eff9f7-3dbc-470e-92ff-e8abc310d31c",
		CustomerNumber: "13800138001",
		Status:         30,
		CallType:       "4",
		EnterpriseId:   "8014636",
		StartTime:      "1774406775",
		EndTime:        "1774406776",
	}

	// 设置mock期望
	mockTicketRecordRepo.On("UpdateCallID", ctx, uint64(59), "97eff9f7-3dbc-470e-92ff-e8abc310d31c").Return(nil)

	mockTaskCallRepo.On("FindTaskCallByMainUniqueId", ctx, "medias_2-1774406775.27698").
		Return(&model.TaskCall{MainID: "medias_2-1774406775.27698"}, true, nil)

	// 更新任务通话记录时出错
	mockTaskCallRepo.On("UpdateTaskCall", ctx, "medias_2-1774406775.27698", mock.Anything).
		Return(int64(0), errors.New("update error"))

	// 执行测试
	result := service.TiCallHangUpHandle(ctx, callHangUpData)

	// 验证结果 - ��该返回错误
	assert.NotNil(t, result)
	assert.Contains(t, result.(error).Error(), "更新任务通话记录失败")
	mockTicketRecordRepo.AssertExpectations(t)
	mockTaskCallRepo.AssertExpectations(t)
}

// TestTiCallHangUpHandle_EmptyExtendParams 测试空的extend_params
func TestTiCallHangUpHandle_EmptyExtendParams(t *testing.T) {
	service, mockTaskCallRepo, mockTicketRecordRepo := setupTestService()
	ctx := context.Background()

	// 构造请求参数 - 空的extend_params
	callHangUpData := req.TiCallHangUpReq{
		CallBackType:   "1",
		ChannalType:    "WORK_ORDER_OUTCALL",
		ExtendParams:   "",
		MainUniqueId:   "medias_2-1774406775.27698",
		CallId:         "97eff9f7-3dbc-470e-92ff-e8abc310d31c",
		CustomerNumber: "13800138001",
		Status:         30,
		CallType:       "4",
		EnterpriseId:   "8014636",
		StartTime:      "1774406775",
		EndTime:        "1774406776",
	}

	// 设置mock期望 - 不调用工单记录更新
	mockTaskCallRepo.On("FindTaskCallByMainUniqueId", ctx, "medias_2-1774406775.27698").
		Return(&model.TaskCall{MainID: "medias_2-1774406775.27698"}, true, nil)

	mockTaskCallRepo.On("UpdateTaskCall", ctx, "medias_2-1774406775.27698", mock.Anything).
		Return(int64(1), nil)

	// 执行测试
	result := service.TiCallHangUpHandle(ctx, callHangUpData)

	// 验证结果
	assert.Nil(t, result)
	mockTicketRecordRepo.AssertNotCalled(t, "UpdateCallID")
	mockTaskCallRepo.AssertExpectations(t)
}

// TestTiCallHangUpHandle_EmptyCallId 测试空的call_id
func TestTiCallHangUpHandle_EmptyCallId(t *testing.T) {
	service, mockTaskCallRepo, mockTicketRecordRepo := setupTestService()
	ctx := context.Background()

	// 构造请求参数 - 空的call_id
	callHangUpData := req.TiCallHangUpReq{
		CallBackType:   "1",
		ChannalType:    "WORK_ORDER_OUTCALL",
		ExtendParams:   `{"ticket_record_id":59}`,
		MainUniqueId:   "medias_2-1774406775.27698",
		CallId:         "", // 空的call_id
		CustomerNumber: "13800138001",
		Status:         30,
		CallType:       "4",
		EnterpriseId:   "8014636",
		StartTime:      "1774406775",
		EndTime:        "1774406776",
	}

	// 设置mock期望 - 不调用工单记录更新
	mockTaskCallRepo.On("FindTaskCallByMainUniqueId", ctx, "medias_2-1774406775.27698").
		Return(&model.TaskCall{MainID: "medias_2-1774406775.27698"}, true, nil)

	mockTaskCallRepo.On("UpdateTaskCall", ctx, "medias_2-1774406775.27698", mock.Anything).
		Return(int64(1), nil)

	// 执行测试
	result := service.TiCallHangUpHandle(ctx, callHangUpData)

	// 验证结果
	assert.Nil(t, result)
	mockTicketRecordRepo.AssertNotCalled(t, "UpdateCallID")
	mockTaskCallRepo.AssertExpectations(t)
}

func TestRealtimeTranscribeRawCleanup_RunBatches(t *testing.T) {
	mockRepo := new(MockTaskCallRepository)
	svc := &taskCallService{repo: mockRepo}

	mockRepo.On("FindRealtimeTranscribeRawCleanupCutoffID", mock.Anything, mock.Anything).
		Return(uint64(10), nil).
		Once()
	mockRepo.On("DeleteRealtimeTranscribeRawBeforeID", mock.Anything, uint64(10), mock.Anything, defaultCleanupBatchSize).
		Return(int64(5), nil).
		Once()
	mockRepo.On("DeleteRealtimeTranscribeRawBeforeID", mock.Anything, uint64(10), mock.Anything, defaultCleanupBatchSize).
		Return(int64(0), nil).
		Once()

	err := svc.RunRealtimeTranscribeRawCleanup(context.Background())

	assert.NoError(t, err)
	status := svc.GetRealtimeTranscribeRawCleanupStatus(context.Background())
	assert.Equal(t, cleanupStatusSucceeded, status.Status)
	assert.Equal(t, uint64(10), status.CutoffID)
	assert.Equal(t, int64(5), status.DeletedRows)
	assert.Equal(t, 2, status.Batches)
	mockRepo.AssertExpectations(t)
}

func TestRealtimeTranscribeRawCleanup_RejectsDuplicateStart(t *testing.T) {
	mockRepo := new(MockTaskCallRepository)
	svc := &taskCallService{repo: mockRepo}
	releaseDelete := make(chan struct{})

	mockRepo.On("FindRealtimeTranscribeRawCleanupCutoffID", mock.Anything, mock.Anything).
		Return(uint64(10), nil).
		Once()
	mockRepo.On("DeleteRealtimeTranscribeRawBeforeID", mock.Anything, uint64(10), mock.Anything, defaultCleanupBatchSize).
		Run(func(args mock.Arguments) {
			<-releaseDelete
		}).
		Return(int64(0), nil).
		Once()

	resp, err := svc.StartRealtimeTranscribeRawCleanup(context.Background(), dto.RealtimeTranscribeRawCleanupStartReq{})
	assert.NoError(t, err)
	assert.Equal(t, cleanupStatusRunning, resp.Status)

	_, err = svc.StartRealtimeTranscribeRawCleanup(context.Background(), dto.RealtimeTranscribeRawCleanupStartReq{})
	assert.ErrorIs(t, err, errCleanupAlreadyRunning)

	close(releaseDelete)
	assert.Eventually(t, func() bool {
		status := svc.GetRealtimeTranscribeRawCleanupStatus(context.Background())
		return status.Status == cleanupStatusSucceeded
	}, time.Second, 10*time.Millisecond)
	mockRepo.AssertExpectations(t)
}

func TestResolveLatestTiCallRecordCnoUserID_TrimsLeadingZeros(t *testing.T) {
	mockRepo := new(MockTaskCallRepository)
	svc := &taskCallService{readRepo: mockRepo}

	mockRepo.On("FindLatestTiCallRecordByMainUniqueID", mock.Anything, "medias_5-1781690306.104556").
		Return(&model.TiCallRecord{Cno: "0049"}, true, nil).
		Once()

	userID := svc.resolveLatestTiCallRecordCnoUserID(context.Background(), "medias_5-1781690306.104556")

	assert.Equal(t, uint64(49), userID)
	mockRepo.AssertExpectations(t)
}
