package clinkcc

type CreateClientRequest struct {
	Cno      string   `json:"cno"`
	Name     string   `json:"name"`
	AreaCode string   `json:"areaCode"`
	Password string   `json:"password"`
	Role     *int     `json:"role,omitempty"`
	Active   *int     `json:"active,omitempty"`
	Qnos     []string `json:"qnos,omitempty"`
}

type CreateClientResponse struct {
	RequestId     string         `json:"requestId"`
	OtherSettings map[string]any `json:"otherSettings,omitempty"`
}

type ListClientsRequest struct {
	Qno             *string `json:"qno,omitempty"`             // 队列号
	Active          *int    `json:"active,omitempty"`          // 是否激活，1: 激活；0: 未激活
	Clid            *string `json:"clid,omitempty"`            // 外显号码
	BindTel         *string `json:"bindTel,omitempty"`         // 绑定电话
	StartTime       *int64  `json:"startTime,omitempty"`       // 创建时间查询范围-开始时间,秒级时间戳
	EndTime         *int64  `json:"endTime,omitempty"`         // 创建时间查询范围-结束时间,秒级时间戳
	UpdateStartTime *int64  `json:"updateStartTime,omitempty"` // 修改时间查询范围-开始时间,秒级时间戳
	UpdateEndTime   *int64  `json:"updateEndTime,omitempty"`   // 修改时间查询范围-结束时间,秒级时间戳
	Offset          *int    `json:"offset,omitempty"`          // 偏移量，默认值为 0，最大 10000
	Limit           *int    `json:"limit,omitempty"`           // 查询记录条数，默认值为 10，最大 100
}

type ClientInfo struct {
	ID         int      `json:"id"`         // 座席 Id
	Cno        string   `json:"cno"`        // 座席号
	Name       string   `json:"name"`       // 座席名称
	AreaCode   string   `json:"areaCode"`   // 区号
	Role       int      `json:"role"`       // 座席角色，0: 普通座席；1: 班长座席
	BindTel    string   `json:"bindTel"`    // 座席绑定电话
	Active     int      `json:"active"`     // 是否激活，0: 否；1: 是
	Status     int      `json:"status"`     // 座席状态，0: 离线；1: 在线
	HiddenTel  int      `json:"hiddenTel"`  // 号码隐藏类型，0: 不隐藏；1: 隐藏规则与全局设置保持一致
	Type       int      `json:"type"`       // 座席类型，1：全渠道、2：呼叫中心、3：在线客服
	CreateTime int64    `json:"createTime"` // 创建时间
	UpdateTime int64    `json:"updateTime"` // 修改时间
	CrmID      string   `json:"crmId"`      // 座席 crm id
	Qnos       []string `json:"qnos"`       // 座席所属队列的队列号数组
}

// 返回数据封装
type ListClientsResponse struct {
	RequestId string       `json:"requestId"`
	Clients   []ClientInfo `json:"clients"` // 座席列表
}

// 获取authToken请求参数
type GetAuthTokenRequest struct {
	Username string `json:"username"` // 座席用户名
}

// 获取authToken返回参数
type GetAuthTokenResponse struct {
	RequestId string `json:"requestId"`
	AuthToken string `json:"authToken"` // 鉴权令牌
}

// 获取AgentToken请求参数
type GetAgentTokenRequest struct {
	Cno       string `json:"cno"`       // 座席号
	AuthToken string `json:"authToken"` // 鉴权令牌
}

// 获取AgentToken返回参数
type GetAgentTokenResponse struct {
	RequestId  string `json:"requestId"`
	AgentToken string `json:"agentToken"`
}
