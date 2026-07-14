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

type TransferToIdleManagerResponse struct {
	RequestID string           `json:"requestId"`
	SourceCno string           `json:"sourceCno"`
	TargetCno string           `json:"targetCno"`
	Manager   *AgentStatusUser `json:"manager"`
}

type ClinkListQueuesResponse struct {
	RequestID string          `json:"requestId"`
	List      []clinkcc.Queue `json:"list"`
	Page      int             `json:"page"`
	PageSize  int             `json:"pageSize"`
	Total     int             `json:"total"`
}

type ClinkListIVRNodesRequest struct {
	IVRName string `form:"ivrName" json:"ivrName"`
}

type ClinkListIVRNodesResponse struct {
	RequestID string            `json:"requestId"`
	IVRNodes  []clinkcc.IVRNode `json:"ivrNodes"`
}

// AgentStatusDetail 坐席电话条状态
type AgentStatusDetail struct {
	EnterpriseID  int    `json:"enterpriseId"`  // 企业id
	DepartmentID  uint   `json:"departmentId"`  // 部门ID
	Cno           string `json:"cno"`           // 座席号
	Name          string `json:"name"`          // 座席名称
	Nickname      string `json:"nickname"`      // 用户昵称
	LoginType     int    `json:"loginType"`     // 登录终端：1-工具条 2-座席 3-管理员 4-接口 6-APP 9-移动SDK
	BindType      int    `json:"bindType"`      // 电话类型：1-电话 2-IP话机 3-软电话
	BindTel       string `json:"bindTel"`       // 绑定号码
	Status        string `json:"status"`        // 座席状态：IDLE-空闲 PAUSE-置忙 WRAPUP-整理 CALLING-呼叫中 RINGING-响铃 BUSY-通话
	StatusDetails string `json:"statusDetails"` // 座席状态详情：空闲、忙碌、整理、呼叫中、响铃、呼入振铃、外呼振铃、通话、呼入通话、外呼通话、自定义置忙状态
}

type AgentStatusDetailDepartmentGroup struct {
	DepartmentID   uint                `json:"departmentId"`
	DepartmentName string              `json:"departmentName"`
	List           []AgentStatusDetail `json:"agentStatusDetailList"`
	Count          int                 `json:"count"`
	TotalUsers     int                 `json:"totalUsers"`
	OnlineSeats    int                 `json:"onlineSeats"`
	AvailableSeats int                 `json:"availableSeats"`
	InCallCount    int                 `json:"inCallCount"`
	BusyCount      int                 `json:"busyCount"`
	MealCount      int                 `json:"mealCount"`
	TrainingCount  int                 `json:"trainingCount"`
}

type AgentStatusDetailCategory struct {
	StatusDetails string `json:"statusDetails"`
	Count         int    `json:"count"`
}

type AgentStatusDetailSummaryResponse struct {
	List       []AgentStatusDetailDepartmentGroup `json:"list"`
	Categories []AgentStatusDetailCategory        `json:"categories"`
	Total      int                                `json:"total"`
}

// ClinkListCdrObRequest 外呼记录列表查询参数
type ClinkListCdrObRequest struct {
	StartTime    int64    `json:"startTime"`
	StartTimeEnd int64    `json:"startTimeEnd"`
	Cnos         []string `json:"cnos"`
}

// ClinkListCdrObResponse 外呼记录列表响应
type ClinkListCdrObResponse struct {
	RequestID  string           `json:"requestId"`
	PageNumber int              `json:"pageNumber"`
	PageSize   int              `json:"pageSize"`
	TotalCount int              `json:"totalCount"`
	ScrollID   string           `json:"scrollId"`
	CdrOb      []map[string]any `json:"cdrOb"`
}

// ClinkListCdrIbAgentRequest 呼入记录列表查询参数
type ClinkListCdrIbAgentRequest struct {
	Offset       int    `json:"offset"`
	Limit        int    `json:"limit"`
	MainUniqueID string `json:"mainUniqueId"`
	StartTime    int64  `json:"startTime"`
	StartTimeEnd int64  `json:"startTimeEnd"`
}

// ClinkListCdrIbAgentResponse 呼入记录列表响应
type ClinkListCdrIbAgentResponse struct {
	RequestID  string           `json:"requestId"`
	PageNumber int              `json:"pageNumber"`
	PageSize   int              `json:"pageSize"`
	TotalCount int              `json:"totalCount"`
	ScrollID   string           `json:"scrollId"`
	CdrIb      []map[string]any `json:"cdrIb"`
}
