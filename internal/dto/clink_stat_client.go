package dto

// StatNewQueueResponse wraps stat_client response data.
type StatNewQueueResponse struct {
	RequestID       string               `json:"requestId"`       // 请求ID
	StatNewQueue    []StatNewQueueReport `json:"statNewQueue"`    // 报表数据
	AllStatNewQueue StatNewQueueReport   `json:"allStatNewQueue"` // 全部数据汇总
}

// StatNewQueueReport represents a single stat row.
type StatNewQueueReport struct {
	Date                        string       `json:"date"`                        // 日期/分时
	DateEnd                     string       `json:"dateEnd"`                     // 结束日期
	Qno                         string       `json:"qno"`                         // 队列编号
	Qname                       string       `json:"qname"`                       // 队列名称
	EnterCount                  int          `json:"enterCount"`                  // 队列来电总次数
	AnsweredCount               int          `json:"answeredCount"`               // 队列来电接听次数
	NoAnsweredCount             int          `json:"noAnsweredCount"`             // 队列来电未接听次数
	TelEnterCount               int          `json:"telEnterCount"`               // 客户呼入队列电话通数
	TelAnsweredCount            int          `json:"telAnsweredCount"`            // 客户呼入队列接听通数
	TelNoAnsweredCount          int          `json:"telNoAnsweredCount"`          // 客户呼入队列未接听通数
	BotQueueCount               int          `json:"botQueueCount"`               // 机器人转移至队列数
	BotQueueAnsweredCount       int          `json:"botQueueAnsweredCount"`       // 机器人转移至队列接听数
	BotQueueUnansweredCount     int          `json:"botQueueUnansweredCount"`     // 机器人转移至队列未接听数
	OverflowCount               int          `json:"overflowCount"`               // 溢入到队列次数
	OverflowAnsweredCount       int          `json:"overflowAnsweredCount"`       // 溢入到队列接听次数
	OverflowNoAnsweredCount     int          `json:"overflowNoAnsweredCount"`     // 溢入到队列未接听次数
	TransferredCount            int          `json:"transferredCount"`            // 转移到本队列次数
	TransferredSelfCount        int          `json:"transferredSelfCount"`        // 本队列转移到本队列次数
	TransferredOtherCount       int          `json:"transferredOtherCount"`       // 其他队列转移到本队列次数
	TransferredAnsweredCount    int          `json:"transferredAnsweredCount"`    // 转移到本队列接听次数
	TransferredNoAnsweredCount  int          `json:"transferredNoAnsweredCount"`  // 转移到本队列未接听次数
	TransferCount               int          `json:"transferCount"`               // 转移至其他队列次数
	TransferAnsweredCount       int          `json:"transferAnsweredCount"`       // 转移至其他队列接听次数
	TransferNoAnsweredCount     int          `json:"transferNoAnsweredCount"`     // 转移至其他队列未接听次数
	QuickUnlinkCount            int          `json:"quickUnlinkCount"`            // 队列来电客户速挂数
	JoinQueueCount              int          `json:"joinQueueCount"`              // 排队数
	CompleteCount               int          `json:"completeCount"`               // 排队成功数
	QueueFailCount              int          `json:"queueFailCount"`              // 排队失败数
	QueueFailAssignedCount      int          `json:"queueFailAssignedCount"`      // 排队失败：已分配座席
	QueueFailUnassignedCount    int          `json:"queueFailUnassignedCount"`    // 排队失败：未分配座席
	AbandonCount                int          `json:"abandonCount"`                // 排队放弃数
	EmptyCount                  int          `json:"emptyCount"`                  // 排队无可用座席溢出数
	QueueOverflowCount          int          `json:"queueOverflowCount"`          // 队列溢出数
	JoinEmptyCount              int          `json:"joinEmptyCount"`              // 进队列前无座席溢出数
	TimeoutCount                int          `json:"timeoutCount"`                // 排队超时溢出数
	JoinFullCount               int          `json:"joinFullCount"`               // 进队列前排队上限溢出数
	BridgeDuration              int          `json:"bridgeDuration"`              // 通话总时长
	AvgBridgeDuration           int          `json:"avgBridgeDuration"`           // 平均通话时长
	WrapUpDuration              int          `json:"wrapUpDuration"`              // 整理总时长
	AvgWrapUpDuration           int          `json:"avgWrapUpDuration"`           // 平均整理时长
	QueueTotalDuration          int          `json:"queueTotalDuration"`          // 排队总时长
	AbandonWaitDuration         int          `json:"abandonWaitDuration"`         // 排队放弃总时长
	AvgAbandonWaitDuration      int          `json:"avgAbandonWaitDuration"`      // 排队放弃平均时长
	MaxAbandonWaitDuration      int          `json:"maxAbandonWaitDuration"`      // 排队放弃最大时长
	CompleteWaitDuration        int          `json:"completeWaitDuration"`        // 排队成功总时长
	AvgCompleteWaitDuration     int          `json:"avgCompleteWaitDuration"`     // 排队成功平均时长
	MaxCompleteWaitDuration     int          `json:"maxCompleteWaitDuration"`     // 排队成功最大时长
	TimeoutWaitDuration         int          `json:"timeoutWaitDuration"`         // 排队超时时长
	EmptyWaitDuration           int          `json:"emptyWaitDuration"`           // 排队无可用座席总时长
	AnsweredRate                float64      `json:"answeredRate"`                // 队列来电接听率
	ServiceLevelRate            float64      `json:"serviceLevelRate"`            // 队列服务水平
	ServiceLevelCount           int          `json:"serviceLevelCount"`           // 服务水平数
	TelAnsweredRate             float64      `json:"telAnsweredRate"`             // 客户呼入队列接通率
	AgentHangupCount            int          `json:"agentHangupCount"`            // 座席挂机通数
	CustomerHangupCount         int          `json:"customerHangupCount"`         // 客户挂机通数
	OrderCallBackTotalCount     int          `json:"orderCallBackTotalCount"`     // 预约回呼数
	OrderCallBackUntreatedCount int          `json:"orderCallBackUntreatedCount"` // 未回呼数
	OrderCallBackProcessedCount int          `json:"orderCallBackProcessedCount"` // 已回呼数
	IbRingingRangeCount10       int          `json:"ibRingingRangeCount10"`       // 10秒接听数
	IbRingingRangeCount15       int          `json:"ibRingingRangeCount15"`       // 15秒接听数
	IbRingingRangeCount20       int          `json:"ibRingingRangeCount20"`       // 20秒接听数
	IbRingingRangeRate10        float64      `json:"ibRingingRangeRate10"`        // 10秒接听率
	IbRingingRangeRate15        float64      `json:"ibRingingRangeRate15"`        // 15秒接听率
	IbRingingRangeRate20        float64      `json:"ibRingingRangeRate20"`        // 20秒接听率
	QueueParams                 *QueueParams `json:"queueParams"`                 // 队列参数
}

// QueueParams holds queue configuration stats from queue_status.
type QueueParams struct {
	MaxWait          int    `json:"maxWait"`          // 最大等待座席数
	AvailableCount   int    `json:"availableCount"`   // 可用座席数
	IdleCount        int    `json:"idleCount"`        // 空闲座席数
	CallingCount     int    `json:"callingCount"`     // 忙碌座席数（agentStatus=BUSY）
	PauseCount       int    `json:"pauseCount"`       // 置忙座席数（agentStatus=PAUSE）
	Idle1Count       int    `json:"idle1Count"`       // 空闲座席数（agentStatus=IDLE）
	Completed        int    `json:"completed"`        // 接通电话数
	Abandoned        int    `json:"abandoned"`        // 放弃电话数
	Calls            int    `json:"calls"`            // 等待电话数
	ServiceLevel     int    `json:"serviceLevel"`     // 服务水平描述
	ServiceLevelPerf string `json:"serviceLevelPerf"` // 服务水平
	Weight           int    `json:"weight"`           // 队列优先级
	Strategy         int    `json:"strategy"`         // 排队策略
	QueueTimeout     int    `json:"queueTimeout"`     // 队列超时时长
	MemberTimeout    int    `json:"memberTimeout"`    // 座席超时时长
}
