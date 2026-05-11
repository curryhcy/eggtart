package dto

type ClinkQueueStatusQuery struct {
	Qnos        []string `json:"qnos"`
	StatusScope *string  `json:"statusScope"`
}
