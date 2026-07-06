package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"eggtart-backend/pkg/logger"
)

type TicketSlaReminderJobService interface {
	Start()
	Stop()
	ProcessOnce(ctx context.Context) error
}

type ticketSlaReminderJobService struct {
	reminderService TicketSlaReminderService
	ticker          *time.Ticker
	stopChan        chan bool
	once            sync.Once
	workerName      string
}

const ticketSlaReminderJobBatchSize = 100

var (
	ticketSlaReminderJobServiceInstance TicketSlaReminderJobService
	ticketSlaReminderJobServiceOnce     sync.Once
)

func GetTicketSlaReminderJobService() TicketSlaReminderJobService {
	ticketSlaReminderJobServiceOnce.Do(func() {
		ticketSlaReminderJobServiceInstance = &ticketSlaReminderJobService{
			stopChan:   make(chan bool),
			workerName: fmt.Sprintf("sla-reminder-%d", time.Now().UnixNano()),
		}
	})
	return ticketSlaReminderJobServiceInstance
}

func (s *ticketSlaReminderJobService) initDeps() {
	s.once.Do(func() {
		s.reminderService = GetTicketSlaReminderService()
	})
}

func (s *ticketSlaReminderJobService) Start() {
	s.initDeps()
	s.ticker = time.NewTicker(1 * time.Minute)

	go func() {
		for {
			select {
			case <-s.ticker.C:
				if err := s.ProcessOnce(context.Background()); err != nil {
					logger.Errorf(nil, "[SLA提醒任务] 执行失败: %v", err)
				}
			case <-s.stopChan:
				return
			}
		}
	}()

	logger.Infof(nil, "SLA提醒任务已启动")
}

func (s *ticketSlaReminderJobService) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
		close(s.stopChan)
		logger.Infof(nil, "SLA提醒任务已停止")
	}
}

func (s *ticketSlaReminderJobService) ProcessOnce(ctx context.Context) error {
	s.initDeps()
	now := time.Now()
	if err := s.reminderService.ReleaseStale(ctx, now, ticketSlaReminderJobBatchSize); err != nil {
		return err
	}
	if err := s.reminderService.ProcessRunnablePlans(ctx, now, ticketSlaReminderJobBatchSize, s.workerName); err != nil {
		return err
	}
	return s.reminderService.CompensateMissingPlans(ctx, ticketSlaReminderJobBatchSize)
}
