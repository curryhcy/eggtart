package dto

// ClinkStatClientStatusRequest is the request payload for /cc/stat_client_status.
type ClinkStatClientStatusRequest struct {
	Date      string   `json:"date"`
	Fields    []string `json:"fields"`
	StartHour *int     `json:"startHour,omitempty"`
	EndHour   *int     `json:"endHour,omitempty"`
}

// StatClientStatusResponse wraps /cc/stat_client_status response data.
type StatClientStatusResponse struct {
	RequestID        string           `json:"requestId"`
	StatClientStatus []map[string]any `json:"statClientStatus"`
}
