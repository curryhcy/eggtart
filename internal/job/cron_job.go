package job

import (
	"context"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
	"log"
	"os"
	"time"

	"github.com/libi/dcron"
	cronv2 "github.com/libi/dcron/cron"
	"github.com/libi/dcron/dlog"
	"github.com/libi/dcron/driver"
	"github.com/redis/go-redis/v9"
)

type ShutdownTaskFunc func(ctx, pauseCtx context.Context)

type CronJob struct {
	ctx   context.Context
	dCron *dcron.Dcron

	taskCallJob service.TaskCallJobService
	clinkSvc    service.ClinkService
	negativePR  service.NegativePRCollectorService
	callAutoSvc service.CallAutoService
}

func NewCronJob() *CronJob {
	rdb := database.GetCronRedis()
	if rdb == nil {
		logger.Infof(nil, "Cron job skipped: cron redis client is nil")
		return &CronJob{}
	}

	dCron := dCronNew(rdb)
	ctx := context.Background()

	return &CronJob{
		ctx:   ctx,
		dCron: dCron,

		taskCallJob: service.GetTaskCallJobService(),
		clinkSvc:    service.GetClinkService(),
		negativePR:  service.GetNegativePRCollectorService(),
		callAutoSvc: service.GetCallAutoService(),
	}
}

func dCronNew(configRedisCli *redis.Client) *dcron.Dcron {
	drv := driver.NewRedisZSetDriver(configRedisCli)
	serviceName := "eggtart_task"

	return dcron.NewDcron(serviceName, drv,
		cronv2.WithChain(cronv2.SkipIfStillRunning(
			dlog.DefaultPrintfLogger(log.New(os.Stdout, "", log.LstdFlags)))),
		cronv2.WithSeconds(),
	)
}

func (j *CronJob) addTask(name, schedule string, taskFunc func()) {
	err := j.dCron.AddFunc(name, schedule, func() {
		taskFunc()
	})

	if err != nil {
		logger.ErrorCtx2f(j.ctx, err, "add task %s error", name)
	}
}

func (j *CronJob) Stop() {
	if j.dCron == nil {
		return
	}
	j.dCron.Stop()
}

func (j *CronJob) Run() {
	if j.dCron == nil {
		logger.InfofCtxf(j.ctx, "Cron job not started: dCron is nil")
		return
	}

	// 定时检查呼损数量，每10分钟执行一次
	j.addTask("taskCallLossAlert", "17 */10 * * * *", j.taskCallLossAlert)
	// 定时同步座席统计，每1小时执行一次
	j.addTask("syncStatClient", "0 0 * * * *", j.syncStatClient)
	// 定时重试录音拉取并上传OSS，每15分钟执行一次
	j.addTask("retryUploadFailedRecordings", "5 */15 * * * *", j.retryUploadFailedRecordings)
	// 定时导入自动外呼任务号码并触发任务启动，每10分钟执行一次
	j.addTask("importAutoTaskFileTel", "0 */40 * * * *", j.importAutoTaskFileTel)
	// if cfg := databaseConfig(); cfg != nil && cfg.NegativePRCollector.Enabled {
	// 	j.addTask("negativePRCollector", service.NegativePRCollectorSchedule(cfg.NegativePRCollector), j.negativePRCollectorTick)
	// 	go j.negativePRCollectorTick()
	// }
	//if cfg := databaseConfig(); cfg != nil && cfg.TranscribeRawCleanup.Enabled {
	//	schedule := cfg.TranscribeRawCleanup.Schedule
	//	if schedule == "" {
	//		schedule = "0 30 2 * * *"
	//	}
	//	j.addTask("cleanupRealtimeTranscribeRaw", schedule, j.cleanupRealtimeTranscribeRaw)
	//}

	j.dCron.Start()
}

func (j *CronJob) taskCallLossAlert() {
	ctx, cf := context.WithTimeout(j.ctx, 5*time.Minute) //nolint:mnd
	defer cf()

	logger.InfofCtxf(ctx, "taskCallLossAlert start")
	j.taskCallJob.CheckUnansweredCalls(ctx)
	logger.InfofCtxf(ctx, "taskCallLossAlert end")
}

func (j *CronJob) syncStatClient() {
	ctx, cf := context.WithTimeout(j.ctx, 9*time.Minute) //nolint:mnd
	defer cf()

	if j.clinkSvc == nil {
		logger.ErrorfCtxf(ctx, "syncStatClient skipped: clink service is nil")
		return
	}

	date := time.Now().Format("20060102")
	defaultMethod := 2
	req := &dto.ClinkStatClientRequest{
		Date:            date,
		DateEnd:         date,
		StatisticMethod: &defaultMethod,
	}

	logger.InfofCtxf(ctx, "syncStatClient start, date=%s", date)
	resp, err := j.clinkSvc.StatClient(ctx, req)
	if err != nil {
		logger.ErrorCtx2f(ctx, err, "syncStatClient failed")
		return
	}
	logger.InfofCtxf(ctx, "syncStatClient end, count=%d", len(resp.StatClient))
}

func (j *CronJob) retryUploadFailedRecordings() {
	ctx, cf := context.WithTimeout(j.ctx, 9*time.Minute) //nolint:mnd
	defer cf()

	if j.taskCallJob == nil {
		logger.ErrorfCtxf(ctx, "retryUploadFailedRecordings skipped: taskCallJob is nil")
		return
	}

	logger.InfofCtxf(ctx, "retryUploadFailedRecordings start")
	j.taskCallJob.RetryUploadFailedRecordings(ctx)
	logger.InfofCtxf(ctx, "retryUploadFailedRecordings end")
}

func (j *CronJob) importAutoTaskFileTel() {
	ctx, cf := context.WithTimeout(j.ctx, 9*time.Minute) //nolint:mnd
	defer cf()

	if j.callAutoSvc == nil {
		logger.ErrorfCtxf(ctx, "importAutoTaskFileTel skipped: callAuto service is nil")
		return
	}

	logger.InfofCtxf(ctx, "importAutoTaskFileTel start")
	resp, err := j.callAutoSvc.ImportAutoTaskFileTel(ctx, &dto.CallAutoImportTaskFileTelRequest{})
	if err != nil {
		logger.ErrorCtx2f(ctx, err, "importAutoTaskFileTel failed")
		return
	}

	logger.InfofCtxf(ctx, "importAutoTaskFileTel end, task_id=%s", string(resp.TaskID))
}

//func (j *CronJob) negativePRCollectorTick() {
//	ctx, cf := context.WithTimeout(j.ctx, 10*time.Minute) //nolint:mnd
//	defer cf()
//
//	if j.negativePR == nil {
//		logger.ErrorfCtxf(ctx, "negativePRCollector skipped: service is nil")
//		return
//	}
//
//	logger.InfofCtxf(ctx, "negativePRCollector start")
//	j.negativePR.Tick(ctx)
//	logger.InfofCtxf(ctx, "negativePRCollector end")
//}

//	func (j *CronJob) cleanupRealtimeTranscribeRaw() {
//		ctx, cf := context.WithTimeout(j.ctx, 6*time.Hour) //nolint:mnd
//		defer cf()
//
//		logger.InfofCtxf(ctx, "cleanupRealtimeTranscribeRaw start")
//		if err := service.GetTaskCallService().RunRealtimeTranscribeRawCleanup(ctx); err != nil {
//			logger.ErrorCtx2f(ctx, err, "cleanupRealtimeTranscribeRaw failed")
//			return
//		}
//		logger.InfofCtxf(ctx, "cleanupRealtimeTranscribeRaw end")
//	}
//func databaseConfig() *config.Config {
//	return config.GlobalConfig
//}
