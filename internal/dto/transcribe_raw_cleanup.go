package dto

type RealtimeTranscribeRawCleanupStartReq struct {
	BatchSize       int `json:"batchSize"`
	BatchIntervalMS int `json:"batchIntervalMs"`
	MaxBatches      int `json:"maxBatches"`
}

type RealtimeTranscribeRawCleanupStartResp struct {
	TaskID     string `json:"taskId"`
	Status     string `json:"status"`
	CutoffTime string `json:"cutoffTime"`
	Message    string `json:"message,omitempty"`
}

type RealtimeTranscribeRawCleanupStopResp struct {
	TaskID  string `json:"taskId"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

type RealtimeTranscribeRawCleanupStatusResp struct {
	TaskID      string  `json:"taskId"`
	Status      string  `json:"status"`
	CutoffTime  string  `json:"cutoffTime"`
	CutoffID    uint64  `json:"cutoffId"`
	DeletedRows int64   `json:"deletedRows"`
	Batches     int     `json:"batches"`
	StartedAt   string  `json:"startedAt"`
	FinishedAt  *string `json:"finishedAt"`
	Error       string  `json:"error"`
}
