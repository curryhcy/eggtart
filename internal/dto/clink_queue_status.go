package dto

type ClinkQueueStatusQuery struct {
	Qnos        []string `json:"qnos"`
	StatusScope *string  `json:"statusScope"`
}

type ClinkQueueIdleCountQuery struct {
	Qno string `form:"qno" json:"qno"`
}

type ClinkQueueIdleCountResponse struct {
	RequestID    string `json:"requestId"`
	Qno          string `json:"qno"`
	IdleCount    int    `json:"idleCount"`
	HasAvailable bool   `json:"hasAvailable"`
}
