package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"eggtart-backend/pkg/logger"
)

type TicketSlaMatchJobService interface {
	Start()
	Stop()
	ProcessOnce(ctx context.Context) error
}

type ticketSlaMatchJobService struct {
	ticketSlaService TicketSlaService
	ticker           *time.Ticker
	stopChan         chan bool
	once             sync.Once
	workerName       string
}

const ticketSlaMatchJobBatchSize = 100

var (
	ticketSlaMatchJobServiceInstance TicketSlaMatchJobService
	ticketSlaMatchJobServiceOnce     sync.Once
)

func GetTicketSlaMatchJobService() TicketSlaMatchJobService {
	ticketSlaMatchJobServiceOnce.Do(func() {
		ticketSlaMatchJobServiceInstance = &ticketSlaMatchJobService{
			stopChan:   make(chan bool),
			workerName: fmt.Sprintf("sla-match-%d", time.Now().UnixNano()),
		}
	})
	return ticketSlaMatchJobServiceInstance
}

func (s *ticketSlaMatchJobService) initDeps() {
	s.once.Do(func() {
		s.ticketSlaService = GetTicketSlaService()
	})
}

func (s *ticketSlaMatchJobService) Start() {
	s.initDeps()
	s.ticker = time.NewTicker(1 * time.Minute)

	go func() {
		for {
			select {
			case <-s.ticker.C:
				if err := s.ProcessOnce(context.Background()); err != nil {
					logger.Errorf(nil, "[SLA匹配任务] 执行失败: %v", err)
				}
			case <-s.stopChan:
				return
			}
		}
	}()

	logger.Infof(nil, "SLA匹配任务已启动")
}

func (s *ticketSlaMatchJobService) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
		close(s.stopChan)
		logger.Infof(nil, "SLA匹配任务已停止")
	}
}

func (s *ticketSlaMatchJobService) ProcessOnce(ctx context.Context) error {
	s.initDeps()
	if err := s.ticketSlaService.CompensateMissingInitialTasks(ctx, ticketSlaMatchJobBatchSize); err != nil {
		return err
	}
	if err := s.ticketSlaService.CompensateMissingRematchTasks(ctx, ticketSlaMatchJobBatchSize); err != nil {
		return err
	}
	return s.ticketSlaService.ProcessPendingTasks(ctx, ticketSlaMatchJobBatchSize, s.workerName)
}
