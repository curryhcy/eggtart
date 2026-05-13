package job

import (
	"context"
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
}

func NewCronJob() *CronJob {
	rdb := database.GetCronRedis()
	if rdb == nil {
		return &CronJob{}
	}

	dCron := dCronNew(rdb)
	ctx := context.Background()

	return &CronJob{
		ctx:   ctx,
		dCron: dCron,

		taskCallJob: service.GetTaskCallJobService(),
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
		return
	}

	// 定时检查呼损数量，每10分钟执行一次
	j.addTask("taskCallLossAlert", "17 */10 * * * *", j.taskCallLossAlert)

	j.dCron.Start()
}

func (j *CronJob) taskCallLossAlert() {
	ctx, cf := context.WithTimeout(j.ctx, 5*time.Minute) //nolint:mnd
	defer cf()

	logger.InfofCtxf(ctx, "taskCallLossAlert start")
	j.taskCallJob.CheckUnansweredCalls(ctx)
	logger.InfofCtxf(ctx, "taskCallLossAlert end")
}
