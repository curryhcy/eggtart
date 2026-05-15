package dto

// ClinkStatClientRequest is the request payload for syncing /cc/stat_client.
type ClinkStatClientRequest struct {
	Date            string   `json:"date"`
	DateEnd         string   `json:"dateEnd"`
	Cnos            []string `json:"cnos"`
	StatisticMethod *int     `json:"statisticMethod,omitempty"`
	TatisticMethod  *int     `json:"tatisticMethod,omitempty"`
}

// NormalizeStatisticMethod supports both statisticMethod and tatisticMethod.
func (r *ClinkStatClientRequest) NormalizeStatisticMethod() {
	if r == nil {
		return
	}
	if r.StatisticMethod == nil && r.TatisticMethod != nil {
		r.StatisticMethod = r.TatisticMethod
	}
}

// StatClientResponse wraps /cc/stat_client response data.
type StatClientResponse struct {
	RequestID  string           `json:"requestId"`
	StatClient []map[string]any `json:"statClient"`
}
