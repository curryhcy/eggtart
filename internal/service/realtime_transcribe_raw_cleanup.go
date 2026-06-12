package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"eggtart-backend/internal/dto"
	"eggtart-backend/pkg/config"
	"eggtart-backend/pkg/logger"
)

const (
	cleanupStatusIdle      = "idle"
	cleanupStatusRunning   = "running"
	cleanupStatusStopping  = "stopping"
	cleanupStatusStopped   = "stopped"
	cleanupStatusSucceeded = "succeeded"
	cleanupStatusFailed    = "failed"

	defaultCleanupBatchSize       = 5000
	defaultCleanupBatchIntervalMS = 200
	defaultCleanupMaxBatches      = 10000
)

var errCleanupAlreadyRunning = errors.New("已有清理任务正在执行")

type realtimeTranscribeRawCleanupManager struct {
	svc *taskCallService

	mu     sync.Mutex
	status realtimeTranscribeRawCleanupStatus
	cancel context.CancelFunc
}

type realtimeTranscribeRawCleanupStatus struct {
	TaskID      string
	Status      string
	CutoffTime  time.Time
	CutoffID    uint64
	DeletedRows int64
	Batches     int
	StartedAt   time.Time
	FinishedAt  *time.Time
	Error       string
}

type realtimeTranscribeRawCleanupOptions struct {
	BatchSize     int
	BatchInterval time.Duration
	MaxBatches    int
	TaskID        string
	CutoffTime    time.Time
	RunAsync      bool
}

func newRealtimeTranscribeRawCleanupManager(svc *taskCallService) *realtimeTranscribeRawCleanupManager {
	return &realtimeTranscribeRawCleanupManager{
		svc: svc,
		status: realtimeTranscribeRawCleanupStatus{
			Status: cleanupStatusIdle,
		},
	}
}

func (s *taskCallService) StartRealtimeTranscribeRawCleanup(ctx context.Context, req dto.RealtimeTranscribeRawCleanupStartReq) (*dto.RealtimeTranscribeRawCleanupStartResp, error) {
	opts := buildRealtimeTranscribeRawCleanupOptions(req)
	opts.RunAsync = true

	status, err := s.getCleanupManager().start(ctx, opts)
	if err != nil {
		return nil, err
	}

	return &dto.RealtimeTranscribeRawCleanupStartResp{
		TaskID:     status.TaskID,
		Status:     status.Status,
		CutoffTime: formatCleanupTime(status.CutoffTime),
	}, nil
}

func (s *taskCallService) StopRealtimeTranscribeRawCleanup(ctx context.Context) (*dto.RealtimeTranscribeRawCleanupStopResp, error) {
	status, stopped := s.getCleanupManager().stop(ctx)
	message := "cleanup task will stop after current batch"
	if !stopped {
		message = "no cleanup task is running"
	}
	return &dto.RealtimeTranscribeRawCleanupStopResp{
		TaskID:  status.TaskID,
		Status:  status.Status,
		Message: message,
	}, nil
}

func (s *taskCallService) GetRealtimeTranscribeRawCleanupStatus(ctx context.Context) dto.RealtimeTranscribeRawCleanupStatusResp {
	return s.getCleanupManager().dtoStatus()
}

func (s *taskCallService) RunRealtimeTranscribeRawCleanup(ctx context.Context) error {
	opts := buildRealtimeTranscribeRawCleanupOptions(dto.RealtimeTranscribeRawCleanupStartReq{})
	opts.RunAsync = false
	_, err := s.getCleanupManager().start(ctx, opts)
	if errors.Is(err, errCleanupAlreadyRunning) {
		logger.InfofCtxf(ctx, "Realtime transcribe raw cleanup skipped: task is already running")
		return nil
	}
	return err
}

func buildRealtimeTranscribeRawCleanupOptions(req dto.RealtimeTranscribeRawCleanupStartReq) realtimeTranscribeRawCleanupOptions {
	cfg := config.GlobalConfig
	batchSize := defaultCleanupBatchSize
	batchIntervalMS := defaultCleanupBatchIntervalMS
	maxBatches := defaultCleanupMaxBatches
	if cfg != nil {
		if cfg.TranscribeRawCleanup.BatchSize > 0 {
			batchSize = cfg.TranscribeRawCleanup.BatchSize
		}
		if cfg.TranscribeRawCleanup.BatchIntervalMS > 0 {
			batchIntervalMS = cfg.TranscribeRawCleanup.BatchIntervalMS
		}
		if cfg.TranscribeRawCleanup.MaxBatches > 0 {
			maxBatches = cfg.TranscribeRawCleanup.MaxBatches
		}
	}
	if req.BatchSize > 0 {
		batchSize = req.BatchSize
	}
	if req.BatchIntervalMS > 0 {
		batchIntervalMS = req.BatchIntervalMS
	}
	if req.MaxBatches > 0 {
		maxBatches = req.MaxBatches
	}

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	cutoffTime := todayStart.AddDate(0, 0, -1)

	return realtimeTranscribeRawCleanupOptions{
		BatchSize:     batchSize,
		BatchInterval: time.Duration(batchIntervalMS) * time.Millisecond,
		MaxBatches:    maxBatches,
		TaskID:        fmt.Sprintf("rt_raw_cleanup_%s", now.Format("20060102150405")),
		CutoffTime:    cutoffTime,
	}
}

func (m *realtimeTranscribeRawCleanupManager) start(ctx context.Context, opts realtimeTranscribeRawCleanupOptions) (realtimeTranscribeRawCleanupStatus, error) {
	if opts.BatchSize <= 0 {
		opts.BatchSize = defaultCleanupBatchSize
	}
	if opts.MaxBatches <= 0 {
		opts.MaxBatches = defaultCleanupMaxBatches
	}
	if opts.BatchInterval < 0 {
		opts.BatchInterval = 0
	}

	parentCtx := ctx
	if opts.RunAsync {
		parentCtx = context.WithoutCancel(ctx)
	}
	runCtx, cancel := context.WithCancel(parentCtx)

	m.mu.Lock()
	if m.status.Status == cleanupStatusRunning || m.status.Status == cleanupStatusStopping {
		m.mu.Unlock()
		cancel()
		return realtimeTranscribeRawCleanupStatus{}, errCleanupAlreadyRunning
	}

	m.cancel = cancel
	m.status = realtimeTranscribeRawCleanupStatus{
		TaskID:     opts.TaskID,
		Status:     cleanupStatusRunning,
		CutoffTime: opts.CutoffTime,
		StartedAt:  time.Now(),
	}
	startStatus := m.status
	m.mu.Unlock()

	run := func() {
		m.run(runCtx, opts)
	}
	if opts.RunAsync {
		go run()
	} else {
		run()
	}
	return startStatus, nil
}

func (m *realtimeTranscribeRawCleanupManager) stop(ctx context.Context) (realtimeTranscribeRawCleanupStatus, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.status.Status != cleanupStatusRunning {
		return m.status, false
	}
	m.status.Status = cleanupStatusStopping
	if m.cancel != nil {
		m.cancel()
	}
	return m.status, true
}

func (m *realtimeTranscribeRawCleanupManager) run(ctx context.Context, opts realtimeTranscribeRawCleanupOptions) {
	logger.InfofCtxf(ctx, "Realtime transcribe raw cleanup start: taskID=%s cutoff=%s batchSize=%d interval=%s maxBatches=%d",
		opts.TaskID, formatCleanupTime(opts.CutoffTime), opts.BatchSize, opts.BatchInterval, opts.MaxBatches)

	cutoffID, err := m.svc.repo.FindRealtimeTranscribeRawCleanupCutoffID(ctx, opts.CutoffTime)
	if err != nil {
		m.finish(cleanupStatusFailed, err)
		logger.ErrorCtx2f(ctx, err, "Realtime transcribe raw cleanup cutoff query failed: taskID=%s", opts.TaskID)
		return
	}
	m.setCutoffID(cutoffID)
	if cutoffID == 0 {
		m.finish(cleanupStatusSucceeded, nil)
		logger.InfofCtxf(ctx, "Realtime transcribe raw cleanup no rows: taskID=%s", opts.TaskID)
		return
	}

	for batch := 0; batch < opts.MaxBatches; batch++ {
		if ctx.Err() != nil {
			m.finish(cleanupStatusStopped, nil)
			logger.InfofCtxf(ctx, "Realtime transcribe raw cleanup stopped before batch: taskID=%s deletedRows=%d batches=%d",
				opts.TaskID, m.deletedRows(), m.batches())
			return
		}

		rows, deleteErr := m.svc.repo.DeleteRealtimeTranscribeRawBeforeID(context.WithoutCancel(ctx), cutoffID, opts.CutoffTime, opts.BatchSize)
		if deleteErr != nil {
			if ctx.Err() != nil {
				m.finish(cleanupStatusStopped, nil)
				return
			}
			m.finish(cleanupStatusFailed, deleteErr)
			logger.ErrorCtx2f(ctx, deleteErr, "Realtime transcribe raw cleanup delete failed: taskID=%s", opts.TaskID)
			return
		}

		m.addProgress(rows)
		logger.InfofCtxf(ctx, "Realtime transcribe raw cleanup batch done: taskID=%s batch=%d rows=%d",
			opts.TaskID, batch+1, rows)
		if rows == 0 {
			m.finish(cleanupStatusSucceeded, nil)
			logger.InfofCtxf(ctx, "Realtime transcribe raw cleanup succeeded: taskID=%s deletedRows=%d batches=%d",
				opts.TaskID, m.deletedRows(), m.batches())
			return
		}

		if opts.BatchInterval > 0 {
			timer := time.NewTimer(opts.BatchInterval)
			select {
			case <-ctx.Done():
				timer.Stop()
				m.finish(cleanupStatusStopped, nil)
				return
			case <-timer.C:
			}
		}
	}

	err = fmt.Errorf("cleanup reached maxBatches=%d", opts.MaxBatches)
	m.finish(cleanupStatusFailed, err)
	logger.ErrorCtx2f(ctx, err, "Realtime transcribe raw cleanup stopped by maxBatches: taskID=%s", opts.TaskID)
}

func (m *realtimeTranscribeRawCleanupManager) setCutoffID(cutoffID uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.status.CutoffID = cutoffID
}

func (m *realtimeTranscribeRawCleanupManager) addProgress(rows int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.status.DeletedRows += rows
	m.status.Batches++
}

func (m *realtimeTranscribeRawCleanupManager) finish(status string, err error) {
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.status.Status == cleanupStatusStopping && status == cleanupStatusSucceeded {
		status = cleanupStatusStopped
	}
	m.status.Status = status
	m.status.FinishedAt = &now
	if err != nil {
		m.status.Error = err.Error()
	}
	m.cancel = nil
}

func (m *realtimeTranscribeRawCleanupManager) deletedRows() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status.DeletedRows
}

func (m *realtimeTranscribeRawCleanupManager) batches() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status.Batches
}

func (m *realtimeTranscribeRawCleanupManager) dtoStatus() dto.RealtimeTranscribeRawCleanupStatusResp {
	m.mu.Lock()
	status := m.status
	m.mu.Unlock()

	var finishedAt *string
	if status.FinishedAt != nil {
		formatted := formatCleanupTime(*status.FinishedAt)
		finishedAt = &formatted
	}
	return dto.RealtimeTranscribeRawCleanupStatusResp{
		TaskID:      status.TaskID,
		Status:      status.Status,
		CutoffTime:  formatCleanupTime(status.CutoffTime),
		CutoffID:    status.CutoffID,
		DeletedRows: status.DeletedRows,
		Batches:     status.Batches,
		StartedAt:   formatCleanupTime(status.StartedAt),
		FinishedAt:  finishedAt,
		Error:       status.Error,
	}
}

func formatCleanupTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}
