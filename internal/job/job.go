package job

import (
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/logger"
)

// JobManager 任务管理器
type JobManager struct {
	ticketJob   service.TicketJobService
	taskCallJob service.TaskCallJobService
}

// NewJobManager 创建任务管理器
func NewJobManager() *JobManager {
	return &JobManager{
		ticketJob:   service.GetTicketJobService(),
		taskCallJob: service.GetTaskCallJobService(),
	}
}

// Start 启动所有定时任务
func (m *JobManager) Start() {
	// 启动工单自动分配定时任务
	m.ticketJob.Start()
	// 启动首呼未接通（呼损）监控定时任务
	m.taskCallJob.Start()

	logger.Infof(nil, "所有定时任务已启动")
}

// Stop 停止所有定时任务
func (m *JobManager) Stop() {
	// 停止工单自动分配定时任务
	m.ticketJob.Stop()
	// 停止首呼未接通监控定时任务
	m.taskCallJob.Stop()

	logger.Infof(nil, "所有定时任务已停止")
}
