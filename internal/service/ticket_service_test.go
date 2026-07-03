package service

import (
	"context"
	"eggtart-backend/internal/model"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPageSourceMyTicketPtr(t *testing.T) {
	t.Run("myticket 返回 true 指针", func(t *testing.T) {
		p := pageSourceMyTicketPtr("myticket")
		assert.NotNil(t, p)
		assert.True(t, *p)
	})

	t.Run("MYTICKET 大小写不敏感", func(t *testing.T) {
		p := pageSourceMyTicketPtr("MYTICKET")
		assert.NotNil(t, p)
		assert.True(t, *p)
	})

	t.Run("空字符串返回 nil", func(t *testing.T) {
		assert.Nil(t, pageSourceMyTicketPtr(""))
	})

	t.Run("其他值返回 nil", func(t *testing.T) {
		assert.Nil(t, pageSourceMyTicketPtr("all"))
	})
}

func TestLoadListLastTicketRecords_SeatVisibleOnly(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTicketRecordRepository)
	svc := &ticketService{ticketRecordRepo: mockRepo}

	tickets := []*model.Ticket{{}}
	tickets[0].ID = 100

	visibleTrue := true
	expected := map[uint64]*model.TicketRecord{
		100: {AuditModel: model.AuditModel{CreatedBy: 1}, TicketID: 100},
	}

	mockRepo.On("LastByTicketIDs", ctx, []uint64{100}, &visibleTrue).Return(expected, nil).Once()

	result := svc.loadListLastTicketRecords(ctx, tickets, &visibleTrue)

	assert.Equal(t, expected, result)
	mockRepo.AssertExpectations(t)
}

func TestLoadListLastTicketRecords_NoSeatVisibleFilter(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTicketRecordRepository)
	svc := &ticketService{ticketRecordRepo: mockRepo}

	tickets := []*model.Ticket{{}}
	tickets[0].ID = 200

	expected := map[uint64]*model.TicketRecord{
		200: {AuditModel: model.AuditModel{CreatedBy: 1}, TicketID: 200},
	}

	mockRepo.On("LastByTicketIDs", ctx, []uint64{200}, (*bool)(nil)).Return(expected, nil).Once()

	result := svc.loadListLastTicketRecords(ctx, tickets, nil)

	assert.Equal(t, expected, result)
	mockRepo.AssertExpectations(t)
}

func TestLoadExportLastTicketRecords_SeatVisibleOnly(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTicketRecordRepository)
	svc := &ticketService{ticketRecordRepo: mockRepo}

	tickets := []*model.Ticket{{}}
	tickets[0].ID = 300

	visibleFalse := false
	records := map[uint64]*model.TicketRecord{
		300: {AuditModel: model.AuditModel{CreatedBy: 1}, TicketID: 300},
	}

	mockRepo.On("LastByTicketIDs", ctx, []uint64{300}, &visibleFalse).Return(records, nil).Once()

	resultRecords, updaterNames := svc.loadExportLastTicketRecords(ctx, tickets, &visibleFalse)

	assert.Equal(t, records, resultRecords)
	assert.Empty(t, updaterNames)
	mockRepo.AssertExpectations(t)
}
