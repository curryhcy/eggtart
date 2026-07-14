package service

import (
	"context"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// 这批测试覆盖本次新增的「命中未关闭工单则追加反馈」逻辑中可纯单测的部分：
// appendFeedbackByReqSource（按本次 req.Source 分流落库）与 appendToExistingTicket（追加 + 组装响应）。
//
// 注意：Create 顶层查重分流（FindLatestOpenByPhones + 提前 return）依赖 s.initRepos()（懒加载覆盖注入的 mock）
// 与 generateTicketNo（硬依赖全局 redis client），难以在不引入 miniredis / 改造注入的前提下纯单测，
// 其正确性由代码审查 + 端到端接口验证保证。

// MockTicketFeedbackFirstLineRepository 一线升级反馈 repo 的 mock
type MockTicketFeedbackFirstLineRepository struct{ mock.Mock }

func (m *MockTicketFeedbackFirstLineRepository) Create(ctx context.Context, feedback *model.TicketFeedbackFirstLine) error {
	return m.Called(ctx, feedback).Error(0)
}

func (m *MockTicketFeedbackFirstLineRepository) ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketFeedbackFirstLine, error) {
	args := m.Called(ctx, ticketID)
	if v := args.Get(0); v != nil {
		return v.([]*model.TicketFeedbackFirstLine), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockTicketFeedbackFirstLineRepository) ListByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64][]*model.TicketFeedbackFirstLine, error) {
	args := m.Called(ctx, ticketIDs)
	if v := args.Get(0); v != nil {
		return v.(map[uint64][]*model.TicketFeedbackFirstLine), args.Error(1)
	}
	return map[uint64][]*model.TicketFeedbackFirstLine{}, args.Error(1)
}

func (m *MockTicketFeedbackFirstLineRepository) FindLatestByMainID(ctx context.Context, mainID string) (*model.TicketFeedbackFirstLine, error) {
	args := m.Called(ctx, mainID)
	if v := args.Get(0); v != nil {
		return v.(*model.TicketFeedbackFirstLine), args.Error(1)
	}
	return nil, args.Error(1)
}

// MockTicketFeedbackTextRepository 文本反馈 repo 的 mock
type MockTicketFeedbackTextRepository struct{ mock.Mock }

func (m *MockTicketFeedbackTextRepository) Create(ctx context.Context, feedback *model.TicketFeedbackText) error {
	return m.Called(ctx, feedback).Error(0)
}

func (m *MockTicketFeedbackTextRepository) ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketFeedbackText, error) {
	args := m.Called(ctx, ticketID)
	if v := args.Get(0); v != nil {
		return v.([]*model.TicketFeedbackText), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockTicketFeedbackTextRepository) ListByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64][]*model.TicketFeedbackText, error) {
	args := m.Called(ctx, ticketIDs)
	if v := args.Get(0); v != nil {
		return v.(map[uint64][]*model.TicketFeedbackText), args.Error(1)
	}
	return map[uint64][]*model.TicketFeedbackText{}, args.Error(1)
}

// TestAppendFeedbackByReqSource_FirstLine source=1（一线升级）应写入一线反馈表，且不触碰文本反馈表
func TestAppendFeedbackByReqSource_FirstLine(t *testing.T) {
	firstLineRepo := new(MockTicketFeedbackFirstLineRepository)
	textRepo := new(MockTicketFeedbackTextRepository)
	svc := &ticketService{
		feedbackFirstLineRepo: firstLineRepo,
		feedbackTextRepo:      textRepo,
	}

	const ticketID uint64 = 42
	req := dto.CreateTicketReq{
		Source:        int(model.TicketSourceFirstLine),
		MainID:        "main_1",
		CallTime:      "2026-06-23 10:00:00",
		CallPhone:     "13800000001",
		UpgradeReason: "reason",
		SeatName:      "seat",
	}

	firstLineRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
		fb := args.Get(1).(*model.TicketFeedbackFirstLine)
		assert.Equal(t, ticketID, fb.TicketID)
		assert.Equal(t, "main_1", fb.MainID)
	})

	err := svc.appendFeedbackByReqSource(context.Background(), ticketID, req, 7)

	assert.NoError(t, err)
	firstLineRepo.AssertExpectations(t)
	textRepo.AssertNotCalled(t, "Create")
}

// TestAppendFeedbackByReqSource_SecondLine source=7（二线升级）应写入一线反馈表，且不触碰文本反馈表
func TestAppendFeedbackByReqSource_SecondLine(t *testing.T) {
	firstLineRepo := new(MockTicketFeedbackFirstLineRepository)
	textRepo := new(MockTicketFeedbackTextRepository)
	svc := &ticketService{
		feedbackFirstLineRepo: firstLineRepo,
		feedbackTextRepo:      textRepo,
	}

	const ticketID uint64 = 42
	req := dto.CreateTicketReq{
		Source:        int(model.TicketSourceSecondLine),
		MainID:        "main_2",
		CallTime:      "2026-06-23 10:00:00",
		CallPhone:     "13800000002",
		UpgradeReason: "reason2",
		SeatName:      "seat2",
	}

	firstLineRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
		fb := args.Get(1).(*model.TicketFeedbackFirstLine)
		assert.Equal(t, ticketID, fb.TicketID)
		assert.Equal(t, "main_2", fb.MainID)
	})

	err := svc.appendFeedbackByReqSource(context.Background(), ticketID, req, 7)

	assert.NoError(t, err)
	firstLineRepo.AssertExpectations(t)
	textRepo.AssertNotCalled(t, "Create")
}

// TestAppendFeedbackByReqSource_Text 非一线/二线升级应写入文本反馈表，且不触碰一线反馈表
func TestAppendFeedbackByReqSource_Text(t *testing.T) {
	firstLineRepo := new(MockTicketFeedbackFirstLineRepository)
	textRepo := new(MockTicketFeedbackTextRepository)
	svc := &ticketService{
		feedbackFirstLineRepo: firstLineRepo,
		feedbackTextRepo:      textRepo,
	}

	const ticketID uint64 = 42
	req := dto.CreateTicketReq{
		Source:          int(model.TicketSourceManual),
		FeedbackContent: "hello",
	}

	textRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
		fb := args.Get(1).(*model.TicketFeedbackText)
		assert.Equal(t, ticketID, fb.TicketID)
		assert.Equal(t, "hello", fb.Content)
	})

	err := svc.appendFeedbackByReqSource(context.Background(), ticketID, req, 7)

	assert.NoError(t, err)
	textRepo.AssertExpectations(t)
	firstLineRepo.AssertNotCalled(t, "Create")
}

// TestAppendToExistingTicket_Text 命中未关闭工单（文本来源）：追加文本反馈，响应主体为老工单信息
func TestAppendToExistingTicket_Text(t *testing.T) {
	textRepo := new(MockTicketFeedbackTextRepository)
	svc := &ticketService{feedbackTextRepo: textRepo}

	existing := &model.Ticket{
		BusinessType:      "车险业务",
		Source:            model.TicketSourceManual,
		CreateType:        model.TicketCreateTypeManual,
		Status:            model.TicketStatusProcessing,
		PriorityLevel:     priorityLevelCritical,
		ComplaintPhone:    "13800000001",
		PolicyholderPhone: "13800000002",
		Category1:         "c1",
		Category2:         "c2",
		Remark:            "remark",
		TicketNo:          "20260623000001",
	}
	existing.ID = 42

	req := dto.CreateTicketReq{
		Source:          int(model.TicketSourceManual),
		FeedbackContent: "new feedback",
	}

	textRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	resp, err := svc.appendToExistingTicket(context.Background(), existing, req, "alice", 7)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	// 响应主体取自老工单
	assert.Equal(t, uint64(42), resp.TicketID)
	assert.Equal(t, "20260623000001", resp.TicketNo)
	assert.Equal(t, int(model.TicketSourceManual), resp.Source)
	assert.Equal(t, int(model.TicketStatusProcessing), resp.Status)
	assert.Equal(t, "车险业务", resp.BusinessType)
	assert.Equal(t, "c1", resp.Category1)
	// 反馈反映本次追加
	assert.Equal(t, "new feedback", resp.FeedbackContent)
	assert.Empty(t, resp.FeedbackList)
	textRepo.AssertExpectations(t)
}

// TestAppendToExistingTicket_FirstLine 命中未关闭工单（一线来源）：按 req.Source 写一线反馈，响应带 feedbackList
func TestAppendToExistingTicket_FirstLine(t *testing.T) {
	firstLineRepo := new(MockTicketFeedbackFirstLineRepository)
	svc := &ticketService{feedbackFirstLineRepo: firstLineRepo}

	existing := &model.Ticket{
		BusinessType:  "环平经纪",
		Source:        model.TicketSourceManual, // 老工单来源与本次不同，验证响应仍按老工单
		Status:        model.TicketStatusPending,
		PriorityLevel: priorityLevelCritical,
		TicketNo:      "20260623000002",
	}
	existing.ID = 88

	req := dto.CreateTicketReq{
		Source:        int(model.TicketSourceFirstLine), // 本次一线，应写一线反馈表
		MainID:        "main_9",
		CallTime:      "2026-06-23 11:00:00",
		CallPhone:     "13800000003",
		UpgradeReason: "ur",
		SeatName:      "seat",
	}

	firstLineRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	resp, err := svc.appendToExistingTicket(context.Background(), existing, req, "bob", 9)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint64(88), resp.TicketID)
	assert.Equal(t, "20260623000002", resp.TicketNo)
	// 响应 Source 跟随老工单
	assert.Equal(t, int(model.TicketSourceManual), resp.Source)
	// 本次追加的一线反馈进入 feedbackList
	assert.Len(t, resp.FeedbackList, 1)
	assert.Equal(t, "main_9", resp.FeedbackList[0].MainID)
	firstLineRepo.AssertExpectations(t)
}

// TestAppendToExistingTicket_SecondLine 命中未关闭工单（二线来源）：按 req.Source 写一线反馈，响应带 feedbackList
func TestAppendToExistingTicket_SecondLine(t *testing.T) {
	firstLineRepo := new(MockTicketFeedbackFirstLineRepository)
	svc := &ticketService{feedbackFirstLineRepo: firstLineRepo}

	existing := &model.Ticket{
		BusinessType:  "环平经纪",
		Source:        model.TicketSourceManual, // 老工单来源与本次不同，验证响应仍按老工单
		Status:        model.TicketStatusPending,
		PriorityLevel: priorityLevelCritical,
		TicketNo:      "20260623000003",
	}
	existing.ID = 99

	req := dto.CreateTicketReq{
		Source:        int(model.TicketSourceSecondLine), // 本次二线，应写一线反馈表
		MainID:        "main_10",
		CallTime:      "2026-06-23 12:00:00",
		CallPhone:     "13800000004",
		UpgradeReason: "ur2",
		SeatName:      "seat2",
	}

	firstLineRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	resp, err := svc.appendToExistingTicket(context.Background(), existing, req, "carol", 10)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint64(99), resp.TicketID)
	assert.Equal(t, "20260623000003", resp.TicketNo)
	// 响应 Source 跟随老工单
	assert.Equal(t, int(model.TicketSourceManual), resp.Source)
	// 本次追加的二线反馈进入 feedbackList
	assert.Len(t, resp.FeedbackList, 1)
	assert.Equal(t, "main_10", resp.FeedbackList[0].MainID)
	firstLineRepo.AssertExpectations(t)
}

// TestCanAppendToExisting 覆盖查重分流的来源判断：
// source 必须完全相同才能追加；即使同属一线升级类（一线 1 vs 二线 7）也不可互相追加。
func TestCanAppendToExisting(t *testing.T) {
	tests := []struct {
		name     string
		a        model.TicketSource
		b        model.TicketSource
		expected bool
	}{
		{"一线 + 一线 (可追加)", model.TicketSourceFirstLine, model.TicketSourceFirstLine, true},
		{"二线 + 二线 (可追加)", model.TicketSourceSecondLine, model.TicketSourceSecondLine, true},
		{"手动 + 手动 (可追加)", model.TicketSourceManual, model.TicketSourceManual, true},
		{"系统 + 系统 (可追加)", model.TicketSourceSystem, model.TicketSourceSystem, true},
		{"一线 + 二线 (须新建)", model.TicketSourceFirstLine, model.TicketSourceSecondLine, false},
		{"二线 + 一线 (须新建)", model.TicketSourceSecondLine, model.TicketSourceFirstLine, false},
		{"一线 + 手动 (须新建)", model.TicketSourceFirstLine, model.TicketSourceManual, false},
		{"手动 + 系统 (须新建)", model.TicketSourceManual, model.TicketSourceSystem, false},
		{"系统 + 机器人 (须新建)", model.TicketSourceSystem, model.TicketSourceRobot, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, canAppendToExisting(tt.a, tt.b))
		})
	}
}


