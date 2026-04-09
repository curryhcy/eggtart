package gormplugin

import (
	"context"
	"sync"
	"time"

	"eggtart-backend/internal/model"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

// GormLogInserter 基于 GORM 的日志插入器
type GormLogInserter struct {
	db *gorm.DB
}

// NewGormLogInserter 创建 GORM 日志插入器
func NewGormLogInserter(db *gorm.DB) *GormLogInserter {
	return &GormLogInserter{db: db}
}

// Insert 插入单条日志
//
//nolint:mnd
func (g *GormLogInserter) Insert(log *model.OperationLog) {
	// 使用新的 context，避免被父 context 取消影响
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	//nolint:staticcheck
	if err := g.db.WithContext(ctx).Create(log).Error; err != nil {
		// 记录失败，可以写入文件或发送告警
		// TODO: 实现失败日志的兜底方案
	}
}

// InsertBatch 批量插入日志
//
//nolint:mnd
func (g *GormLogInserter) InsertBatch(logs []*model.OperationLog) {
	if len(logs) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := g.db.WithContext(ctx).CreateInBatches(logs, 100).Error; err != nil {
		// 批量插入失败，尝试逐条插入
		for _, log := range logs {
			g.Insert(log)
		}
	}
}

// ==================== 批量异步日志插入器 ====================

// AsyncLogInserter 异步批量日志插入器
type AsyncLogInserter struct {
	db            *gorm.DB
	buffer        []*model.OperationLog
	bufferSize    int
	flushInterval time.Duration
	mutex         sync.Mutex
	ticker        *time.Ticker
	stopChan      chan struct{}
	wg            sync.WaitGroup
}

// NewAsyncLogInserter 创建异步日志插入器
//
//nolint:mnd
func NewAsyncLogInserter(db *gorm.DB) *AsyncLogInserter {
	inserter := &AsyncLogInserter{
		db:            db,
		buffer:        make([]*model.OperationLog, 0, 100),
		bufferSize:    100,
		flushInterval: 5 * time.Second,
		stopChan:      make(chan struct{}),
	}

	inserter.ticker = time.NewTicker(inserter.flushInterval)
	inserter.wg.Add(1)
	go inserter.run()

	return inserter
}

// Insert 插入日志（异步缓冲）
func (a *AsyncLogInserter) Insert(log *model.OperationLog) {
	a.mutex.Lock()
	a.buffer = append(a.buffer, log)
	shouldFlush := len(a.buffer) >= a.bufferSize
	a.mutex.Unlock()

	if shouldFlush {
		a.Flush()
	}
}

// run 后台刷新协程
func (a *AsyncLogInserter) run() {
	defer a.wg.Done()

	for {
		select {
		case <-a.ticker.C:
			a.Flush()
		case <-a.stopChan:
			a.ticker.Stop()
			a.Flush()
			return
		}
	}
}

// Flush 立即刷新缓冲区
//
//nolint:mnd
func (a *AsyncLogInserter) Flush() {
	a.mutex.Lock()
	if len(a.buffer) == 0 {
		a.mutex.Unlock()
		return
	}

	logs := make([]*model.OperationLog, len(a.buffer))
	copy(logs, a.buffer)
	a.buffer = a.buffer[:0]
	a.mutex.Unlock()

	log.Debug().Int("count", len(logs)).Msg("operation_log flush start")

	// 批量插入
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := a.db.WithContext(ctx).CreateInBatches(logs, 100).Error; err != nil {
		log.Error().Err(err).Int("count", len(logs)).Msg("operation_log flush batch failed")
		// 批量失败，逐条尝试
		for _, operationLog := range logs {
			//nolint:staticcheck
			if err := a.db.WithContext(ctx).Create(operationLog).Error; err != nil {
				log.Error().Err(err).Str("biz_id", operationLog.BizID).Msg("operation_log flush single failed")
			}
		}
	} else {
		log.Debug().Int("count", len(logs)).Msg("operation_log flush success")
	}
}

// Stop 停止异步插入器
func (a *AsyncLogInserter) Stop() {
	close(a.stopChan)
	a.wg.Wait()
}
