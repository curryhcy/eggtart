package job

import (
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/logger"
)

// JobManager 任务管理器
type JobManager struct {
	ticketJob            service.TicketJobService
	ticketSlaMatchJob    service.TicketSlaMatchJobService
	ticketSlaReminderJob service.TicketSlaReminderJobService
}

// NewJobManager 创建任务管理器
func NewJobManager() *JobManager {
	return &JobManager{
		ticketJob:            service.GetTicketJobService(),
		ticketSlaMatchJob:    service.GetTicketSlaMatchJobService(),
		ticketSlaReminderJob: service.GetTicketSlaReminderJobService(),
	}
}

// Start 启动所有定时任务
func (m *JobManager) Start() {
	// 启动工单自动分配定时任务
	m.ticketJob.Start()
	m.ticketSlaMatchJob.Start()
	m.ticketSlaReminderJob.Start()

	logger.Infof(nil, "所有定时任务已启动")
}

// Stop 停止所有定时任务
func (m *JobManager) Stop() {
	// 停止工单自动分配定时任务
	m.ticketJob.Stop()
	m.ticketSlaMatchJob.Stop()
	m.ticketSlaReminderJob.Stop()

	logger.Infof(nil, "所有定时任务已停止")
}
