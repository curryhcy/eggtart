package dto

import "eggtart-backend/pkg/client/clinkcc"

type GetClinkAuthTokenRequest struct {
	Username string `json:"username"` // 座席用户名
}

type GetClinkAuthTokenResponse struct {
	RequestId string `json:"requestId"`
	AuthToken string `json:"authToken"` // 鉴权令牌
}

type GetClinkAgentTokenRequest struct {
	Cno string `json:"cno"` // 座席号
}

type GetClinkAgentTokenResponse struct {
	RequestId  string `json:"requestId"`
	AgentToken string `json:"agentToken"` // 座席令牌
}

type ClinkListQueuesResponse struct {
	RequestID string          `json:"requestId"`
	List      []clinkcc.Queue `json:"list"`
	Page      int             `json:"page"`
	PageSize  int             `json:"pageSize"`
	Total     int             `json:"total"`
}
