package dto

type ClinkStatNewQueueRequest struct {
	Date            string   `json:"date"`
	Cnos            []string `json:"cnos"`
	StatisticMethod *int     `json:"statisticMethod,omitempty"`
}
