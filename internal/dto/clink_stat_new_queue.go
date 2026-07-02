package dto

type ClinkStatNewQueueRequest struct {
	Date            string   `json:"date"`
	Qnos            []string `json:"qnos"`
	Cnos            []string `json:"cnos"`
	StatisticMethod *int     `json:"statisticMethod,omitempty"`
}

// StatNewQueueResponse wraps stat_new_queue response data.
type StatNewQueueResponse struct {
	RequestID       string               `json:"requestId"`
	StatNewQueue    []StatNewQueueReport `json:"statNewQueue"`
	AllStatNewQueue StatNewQueueReport   `json:"allStatNewQueue"`
}

// StatNewQueueReport represents a single stat row.
type StatNewQueueReport struct {
	Date                        string       `json:"date"`
	DateEnd                     string       `json:"dateEnd"`
	Qno                         string       `json:"qno"`
	Qname                       string       `json:"qname"`
	EnterCount                  int          `json:"enterCount"`
	AnsweredCount               int          `json:"answeredCount"`
	NoAnsweredCount             int          `json:"noAnsweredCount"`
	TelEnterCount               int          `json:"telEnterCount"`
	TelAnsweredCount            int          `json:"telAnsweredCount"`
	TelNoAnsweredCount          int          `json:"telNoAnsweredCount"`
	BotQueueCount               int          `json:"botQueueCount"`
	BotQueueAnsweredCount       int          `json:"botQueueAnsweredCount"`
	BotQueueUnansweredCount     int          `json:"botQueueUnansweredCount"`
	OverflowCount               int          `json:"overflowCount"`
	OverflowAnsweredCount       int          `json:"overflowAnsweredCount"`
	OverflowNoAnsweredCount     int          `json:"overflowNoAnsweredCount"`
	TransferredCount            int          `json:"transferredCount"`
	TransferredSelfCount        int          `json:"transferredSelfCount"`
	TransferredOtherCount       int          `json:"transferredOtherCount"`
	TransferredAnsweredCount    int          `json:"transferredAnsweredCount"`
	TransferredNoAnsweredCount  int          `json:"transferredNoAnsweredCount"`
	TransferCount               int          `json:"transferCount"`
	TransferAnsweredCount       int          `json:"transferAnsweredCount"`
	TransferNoAnsweredCount     int          `json:"transferNoAnsweredCount"`
	QuickUnlinkCount            int          `json:"quickUnlinkCount"`
	JoinQueueCount              int          `json:"joinQueueCount"`
	CompleteCount               int          `json:"completeCount"`
	QueueFailCount              int          `json:"queueFailCount"`
	QueueFailAssignedCount      int          `json:"queueFailAssignedCount"`
	QueueFailUnassignedCount    int          `json:"queueFailUnassignedCount"`
	AbandonCount                int          `json:"abandonCount"`
	EmptyCount                  int          `json:"emptyCount"`
	QueueOverflowCount          int          `json:"queueOverflowCount"`
	JoinEmptyCount              int          `json:"joinEmptyCount"`
	TimeoutCount                int          `json:"timeoutCount"`
	JoinFullCount               int          `json:"joinFullCount"`
	BridgeDuration              int          `json:"bridgeDuration"`
	AvgBridgeDuration           int          `json:"avgBridgeDuration"`
	WrapUpDuration              int          `json:"wrapUpDuration"`
	AvgWrapUpDuration           int          `json:"avgWrapUpDuration"`
	QueueTotalDuration          int          `json:"queueTotalDuration"`
	AbandonWaitDuration         int          `json:"abandonWaitDuration"`
	AvgAbandonWaitDuration      int          `json:"avgAbandonWaitDuration"`
	MaxAbandonWaitDuration      int          `json:"maxAbandonWaitDuration"`
	CompleteWaitDuration        int          `json:"completeWaitDuration"`
	AvgCompleteWaitDuration     int          `json:"avgCompleteWaitDuration"`
	MaxCompleteWaitDuration     int          `json:"maxCompleteWaitDuration"`
	TimeoutWaitDuration         int          `json:"timeoutWaitDuration"`
	EmptyWaitDuration           int          `json:"emptyWaitDuration"`
	AnsweredRate                float64      `json:"answeredRate"`
	ServiceLevelRate            float64      `json:"serviceLevelRate"`
	ServiceLevelCount           int          `json:"serviceLevelCount"`
	TelAnsweredRate             float64      `json:"telAnsweredRate"`
	AgentHangupCount            int          `json:"agentHangupCount"`
	CustomerHangupCount         int          `json:"customerHangupCount"`
	OrderCallBackTotalCount     int          `json:"orderCallBackTotalCount"`
	OrderCallBackUntreatedCount int          `json:"orderCallBackUntreatedCount"`
	OrderCallBackProcessedCount int          `json:"orderCallBackProcessedCount"`
	IbRingingRangeCount10       int          `json:"ibRingingRangeCount10"`
	IbRingingRangeCount15       int          `json:"ibRingingRangeCount15"`
	IbRingingRangeCount20       int          `json:"ibRingingRangeCount20"`
	IbRingingRangeRate10        float64      `json:"ibRingingRangeRate10"`
	IbRingingRangeRate15        float64      `json:"ibRingingRangeRate15"`
	IbRingingRangeRate20        float64      `json:"ibRingingRangeRate20"`
	QueueParams                 *QueueParams `json:"queueParams"`
}

// QueueParams holds queue configuration stats from queue_status.
type QueueParams struct {
	MaxWait          int    `json:"maxWait"`
	AvailableCount   int    `json:"availableCount"`
	IdleCount        int    `json:"idleCount"`
	CallingCount     int    `json:"callingCount"`
	PauseCount       int    `json:"pauseCount"`
	Idle1Count       int    `json:"idle1Count"`
	Completed        int    `json:"completed"`
	Abandoned        int    `json:"abandoned"`
	Calls            int    `json:"calls"`
	ServiceLevel     int    `json:"serviceLevel"`
	ServiceLevelPerf string `json:"serviceLevelPerf"`
	Weight           int    `json:"weight"`
	Strategy         int    `json:"strategy"`
	QueueTimeout     int    `json:"queueTimeout"`
	MemberTimeout    int    `json:"memberTimeout"`
}
