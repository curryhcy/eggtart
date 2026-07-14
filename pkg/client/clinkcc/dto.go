package clinkcc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// FlexibleString 兼容 string/number/null 三种 JSON 形态。
type FlexibleString string

func (s *FlexibleString) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*s = ""
		return nil
	}

	var strVal string
	if err := json.Unmarshal(trimmed, &strVal); err == nil {
		*s = FlexibleString(strVal)
		return nil
	}

	var raw any
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return err
	}
	*s = FlexibleString(fmt.Sprintf("%v", raw))
	return nil
}

// FlexibleInt64 兼容 number/string/null 三种 JSON 形态。
type FlexibleInt64 int64

func (i *FlexibleInt64) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*i = 0
		return nil
	}

	var numVal int64
	if err := json.Unmarshal(trimmed, &numVal); err == nil {
		*i = FlexibleInt64(numVal)
		return nil
	}

	var strVal string
	if err := json.Unmarshal(trimmed, &strVal); err == nil {
		if strVal == "" {
			*i = 0
			return nil
		}
		parsed, err := strconv.ParseInt(strVal, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid int64 string: %s", strVal)
		}
		*i = FlexibleInt64(parsed)
		return nil
	}

	return fmt.Errorf("invalid int64 payload: %s", string(trimmed))
}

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

// 新队列统计
type StatNewQueueRequest struct {
	Date            string   `json:"date"`
	DateEnd         string   `json:"dateEnd,omitempty"`
	StatisticMethod *int     `json:"statisticMethod,omitempty"`
	Cnos            []string `json:"cnos,omitempty"`
	Qnos            []string `json:"qnos,omitempty"`
}

type StatNewQueueResponse map[string]any

// 座席统计
type StatClientRequest struct {
	Date            string   `json:"date"`
	DateEnd         string   `json:"dateEnd,omitempty"`
	StatisticMethod *int     `json:"statisticMethod,omitempty"`
	Cnos            []string `json:"cnos,omitempty"`
}

type StatClientResponse struct {
	RequestID  string           `json:"requestId"`
	StatClient []map[string]any `json:"statClient"`
}

// 座席状态统计
type StatClientStatusRequest struct {
	Date      string   `json:"date"`
	Fields    []string `json:"fields,omitempty"`
	StartHour *int     `json:"startHour,omitempty"`
	EndHour   *int     `json:"endHour,omitempty"`
}

type StatClientStatusResponse struct {
	RequestID        string           `json:"requestId"`
	StatClientStatus []map[string]any `json:"statClientStatus"`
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

type TransferRequest struct {
	Cno            string `json:"cno"`
	TransferType   int    `json:"transferType"`
	TransferNumber string `json:"transferNumber"`
}

type TransferResponse struct {
	RequestID string `json:"requestId"`
}

// AutoTaskRequest 自动外呼任务操作请求。
type AutoTaskRequest struct {
	TaskID        int  `json:"taskId"`
	PauseDuration *int `json:"pauseDuration,omitempty"`
}

// AutoTaskResponse 自动外呼任务操作响应。
type AutoTaskResponse struct {
	Result      int    `json:"result"`
	RequestID   string `json:"requestId"`
	Description string `json:"description"`
}

// AutoTaskTel 任务号码。
type AutoTaskTel struct {
	Tel      string `json:"tel"`
	Priority *int   `json:"priority,omitempty"`
	Property string `json:"property,omitempty"`
}

// ImportAutoTaskFileTelRequest 导入任务号码请求。
type ImportAutoTaskFileTelRequest struct {
	Name               string        `json:"name"`
	TaskID             int           `json:"taskId"`
	FileID             *int          `json:"fileId,omitempty"`
	Priority           *int          `json:"priority,omitempty"`
	IsRepeat           *int          `json:"isRepeat,omitempty"`
	BridgeVoicePath    string        `json:"bridgeVoicePath,omitempty"`
	BridgeVoiceType    *int          `json:"bridgeVoiceType,omitempty"`
	TaskTelList        []AutoTaskTel `json:"taskTelList"`
	ImportTelAutoStart *int          `json:"importTelAutoStart,omitempty"`
}

// ImportAutoTaskFileTelData 导入任务号码响应数据体。
type ImportAutoTaskFileTelData struct {
	FileID       int            `json:"fileId"`
	SuccessTotal FlexibleString `json:"successTotal"`
	InvalidTotal FlexibleString `json:"invalidTotal"`
	TaskID       FlexibleString `json:"taskId"`
	ImportTotal  int            `json:"importTotal"`
}

// ImportAutoTaskFileTelResponse 导入任务号码响应。
type ImportAutoTaskFileTelResponse struct {
	Result      int                       `json:"result"`
	Data        ImportAutoTaskFileTelData `json:"data"`
	RequestID   string                    `json:"requestId"`
	Description string                    `json:"description"`
}

// GetAutoTaskFileRequest 获取任务批次信息请求。
type GetAutoTaskFileRequest struct {
	TaskID int `json:"taskId"`
	FileID int `json:"fileId"`
}

// AutoTaskFile 批次详情。
type AutoTaskFile struct {
	ID                int    `json:"id"`
	TaskID            int    `json:"taskId"`
	Name              string `json:"name"`
	ImportTotalCount  int    `json:"importTotalCount"`
	ImportCount       int    `json:"importCount"`
	ImportFailCount   int    `json:"importFailCount"`
	RepeatCount       int    `json:"repeatCount"`
	RestrictCount     int    `json:"restrictCount"`
	Status            int    `json:"status"`
	Priority          int    `json:"priority"`
	Property          any    `json:"property"`
	CurrentCount      any    `json:"currentCount"`
	CalledCount       any    `json:"calledCount"`
	UnCallCount       any    `json:"unCallCount"`
	DeleteCount       any    `json:"deleteCount"`
	DeleteCalledCount int    `json:"deleteCalledCount"`
	DeleteUnCallCount int    `json:"deleteUnCallCount"`
	CreateTime        string `json:"createTime"`
	UpdateTime        string `json:"updateTime"`
}

type AutoTaskFileResponseData struct {
	TaskFile        AutoTaskFile `json:"taskFile"`
	RestrictTelList []any        `json:"restrictTelList"`
}

type AutoTaskFileResponseWrap struct {
	TaskFileResponse AutoTaskFileResponseData `json:"taskFileResponse"`
}

// GetAutoTaskFileResponse 获取任务批次信息响应。
type GetAutoTaskFileResponse struct {
	Result      int                      `json:"result"`
	Data        AutoTaskFileResponseWrap `json:"data"`
	RequestID   string                   `json:"requestId"`
	Description string                   `json:"description"`
}

// 查询队列列表
type ListQueuesResponse struct {
	RequestID  string  `json:"requestId"`
	Queues     []Queue `json:"queues"`
	PageNumber int     `json:"pageNumber"`
	PageSize   int     `json:"pageSize"`
	TotalCount int     `json:"totalCount"`
}

type Queue struct {
	ID            int    `json:"id"`
	QNo           string `json:"qno"`
	Name          string `json:"name"`
	OmniClientNum int    `json:"omniClientNum"`
	CallClientNum int    `json:"callClientNum"`
	ChatClientNum int    `json:"chatClientNum"`
}

// ListIVRNodesRequest 查询 IVR 节点请求。
type ListIVRNodesRequest struct {
	IVRName string `json:"ivrName"`
}

// ListIVRNodesResponse 查询 IVR 节点响应。
type ListIVRNodesResponse struct {
	RequestID string    `json:"requestId"`
	IVRNodes  []IVRNode `json:"ivrNodes"`
}

type IVRNode struct {
	Endpoint       string `json:"endpoint"`
	FrequentlyPath string `json:"frequentlyPath"`
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Statistic      int    `json:"statistic"`
}

// 查询队列状态
type QueueStatusRequest struct {
	Qnos        []string `json:"qnos,omitempty"`
	StatusScope *string  `json:"statusScope,omitempty"`
}

type QueueIdleCountRequest struct {
	Qno string `json:"qno"`
}

type QueueStatusResponse struct {
	QueueStatus []QueueStatusItem `json:"queueStatus"`
	RequestID   string            `json:"requestId"`
}

type QueueStatusItem struct {
	Qno          string                 `json:"qno"`
	Qname        string                 `json:"qname"`
	QueueParams  *QueueParams           `json:"queueParams"`
	AgentStatus  []QueueAgentStatusItem `json:"agentStatus"`
	QueueEntries []QueueEntry           `json:"queueEntries"`
}

type QueueParams struct {
	MaxWait          *int   `json:"maxWait"`
	AvailableCount   *int   `json:"availableCount"`
	IdleCount        *int   `json:"idleCount"`
	Completed        *int   `json:"completed"`
	Abandoned        *int   `json:"abandoned"`
	Calls            *int   `json:"calls"`
	ServiceLevel     *int   `json:"serviceLevel"`
	ServiceLevelPerf string `json:"serviceLevelPerf"`
	Weight           *int   `json:"weight"`
	Strategy         *int   `json:"strategy"`
	QueueTimeout     *int   `json:"queueTimeout"`
	MemberTimeout    *int   `json:"memberTimeout"`
}

type QueueAgentStatusItem struct {
	Cno                   string         `json:"cno"`
	ClientName            string         `json:"clientName"`
	BindType              *int           `json:"bindType"`
	BindTel               string         `json:"bindTel"`
	CustomerNumber        string         `json:"customerNumber"`
	CustomerNumberEncrypt FlexibleString `json:"customerNumberEncrypt"`
	PauseType             *int           `json:"pauseType"`
	PauseDescription      string         `json:"pauseDescription"`
	AgentStatus           string         `json:"agentStatus"`
	IncomingCallCount     *int           `json:"incomingCallCount"`
	BridgeCallCount       *int           `json:"bridgeCallCount"`
	StateDuration         FlexibleInt64  `json:"stateDuration"`
	LoginDuration         FlexibleInt64  `json:"loginDuration"`
}

type QueueEntry struct {
	UniqueID              string         `json:"uniqueId"`
	CustomerNumber        string         `json:"customerNumber"`
	CustomerNumberEncrypt FlexibleString `json:"customerNumberEncrypt"`
	StartTime             FlexibleInt64  `json:"startTime"`
	JoinTime              FlexibleInt64  `json:"joinTime"`
	WaitTime              FlexibleInt64  `json:"waitTime"`
	Priority              *int           `json:"priority"`
	Overflow              *int           `json:"overflow"`
	Position              *int           `json:"position"`
}

// 新增话机
type CreateExtenRequest struct {
	ExtenNumber string `json:"extenNumber"` // 话机号码
	Password    string `json:"password"`    // 话机密码
	AreaCode    string `json:"areaCode"`    // 区号
	Type        int    `json:"type"`        // 话机类型，1：IP话机、2：软电话
	Allow       int    `json:"allow"`       // 话机权限，写死6,详见https://develop.clink.cn/develop/api/cc.html#%E6%96%B0%E5%A2%9E%E8%AF%9D%E6%9C%BA
}

type CreateExtenResponse struct {
	RequestID string `json:"requestId"`
	Exten     Exten  `json:"exten"`
}

type Exten struct {
	ExtenNumber string `json:"extenNumber"`
	Password    string `json:"password"`
	AreaCode    string `json:"areaCode"`
	Allow       int    `json:"allow"`
	Type        int    `json:"type"`
	IsDirect    int    `json:"isDirect"`
	JittBuffer  int    `json:"jittBuffer"`
}

// DescribeRecordFileURLRequest 获取录音地址请求
// mainUniqueId 必填；其余为可选参数
type DescribeRecordFileURLRequest struct {
	MainUniqueID string  `json:"mainUniqueId"`
	RecordSide   int     `json:"recordSide,omitempty"`
	Timeout      int64   `json:"timeout,omitempty"`
	Download     *int    `json:"download,omitempty"`
	RecordType   *string `json:"recordType,omitempty"`
}

// DescribeRecordFileURLResponse 获取录音地址响应
type DescribeRecordFileURLResponse struct {
	RequestID     string           `json:"requestId"`
	RecordFileURL string           `json:"recordFileUrl"`
	AudioFlows    []map[string]any `json:"audioFlows,omitempty"`
}

// DetailCdrIbRequest 呼入话单详情请求参数
type DetailCdrIbRequest struct {
	MainUniqueID string `json:"mainUniqueId"`
}

// CdrIbDetailItem 呼入话单详情单条记录
type CdrIbDetailItem struct {
	CustomerNumber        string        `json:"customerNumber"`
	CustomerNumberEncrypt string        `json:"customerNumberEncrypt"`
	CustomerProvince      string        `json:"customerProvince"`
	CustomerCity          string        `json:"customerCity"`
	FirstCallNumber       string        `json:"firstCallNumber"`
	FirstCallCno          string        `json:"firstCallCno"`
	FirstCallCname        string        `json:"firstCallCname"`
	FirstCallQno          string        `json:"firstCallQno"`
	FirstCallQname        string        `json:"firstCallQname"`
	IvrName               string        `json:"ivrName"`
	Hotline               string        `json:"hotline"`
	HotlineName           string        `json:"hotlineName"`
	Xnumber               string        `json:"xnumber"`
	Status                string        `json:"status"`
	StatusResult          string        `json:"statusResult"`
	StatusRobot           string        `json:"statusRobot"`
	MainUniqueID          string        `json:"mainUniqueId"`
	TagNames              []string      `json:"tagNames"`
	CallID                string        `json:"callId"`
	WebrtcCallID          string        `json:"webrtcCallId"`
	RecordFile            string        `json:"recordFile"`
	OnHookSource          string        `json:"onHookSource"`
	InvestigationKeys     int           `json:"investigationKeys"`
	AgentAnswerInTime     string        `json:"agentAnswerInTime"`
	Evaluation            string        `json:"evaluation"`
	UserField             string        `json:"userField"`
	StartTime             int           `json:"startTime"`
	EndTime               int64         `json:"endTime"`
	BridgeTime            int64         `json:"bridgeTime"`
	BridgeDuration        int           `json:"bridgeDuration"`
	TotalDuration         int           `json:"totalDuration"`
	FirstJoinQueueTime    int64         `json:"firstJoinQueueTime"`
	FirstLeaveQueueTime   int64         `json:"firstLeaveQueueTime"`
	FirstQueueDuration    int64         `json:"firstQueueDuration"`
	SayVoiceDuration      int           `json:"sayVoiceDuration"`
	MarkData              string        `json:"markData"`
	RtcUID                string        `json:"rtcUid"`
	BindType              int           `json:"bindType"`
	IvrFlows              []IvrFlow     `json:"ivrFlows"`
	Investigation         Investigation `json:"investigation"`
}

// CdrIbDetailList 兼容三方返回 cdrIbDetail 为 object 或 []object 两种形态。
type CdrIbDetailList []CdrIbDetailItem

func (l *CdrIbDetailList) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*l = nil
		return nil
	}

	switch trimmed[0] {
	case '[':
		var items []CdrIbDetailItem
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return err
		}
		*l = items
		return nil
	case '{':
		var item CdrIbDetailItem
		if err := json.Unmarshal(trimmed, &item); err != nil {
			return err
		}
		*l = []CdrIbDetailItem{item}
		return nil
	default:
		return fmt.Errorf("invalid cdrIbDetail payload: %s", string(trimmed))
	}
}

// DetailCdrIbResponse 呼入话单详情响应
type DetailCdrIbResponse struct {
	RequestID   string          `json:"requestId"`
	CdrIbDetail CdrIbDetailList `json:"cdrIbDetail"`
}

// CdrObDetailsRequest 外呼话单详情请求参数
type CdrObDetailsRequest struct {
	MainUniqueID string `json:"mainUniqueId"`
}

// CdrObDetailsResponse 外呼话单详情响应
// 目前与呼入详情单条记录字段兼容，后续如有差异可按需拆分。
type CdrObDetailsResponse = CdrIbDetailItem

// IvrFlow IVR流程信息
type IvrFlow struct {
	PathName        FlexibleString `json:"pathName,omitempty"`
	Path            FlexibleString `json:"path,omitempty"`
	RouterStartTime FlexibleInt64  `json:"routerStartTime,omitempty"`
	RouterEndTime   FlexibleInt64  `json:"routerEndTime,omitempty"`
	RouterName      FlexibleString `json:"routerName,omitempty"`
	Name            FlexibleString `json:"name,omitempty"`
	Action          FlexibleString `json:"action,omitempty"`
	PressKey        FlexibleString `json:"pressKey,omitempty"`
	PressTime       FlexibleInt64  `json:"pressTime,omitempty"`
	StartTime       FlexibleInt64  `json:"startTime,omitempty"`
	EndTime         FlexibleInt64  `json:"endTime,omitempty"`
}

// Investigation 满意度记录
type Investigation struct {
	// 根据实际返回结构补充字段
	Score   int    `json:"score,omitempty"`
	Comment string `json:"comment,omitempty"`
}

type AgentStatusRequest struct {
	Qnos               []string `json:"qnos,omitempty"`
	Cnos               []string `json:"cnos,omitempty"`
	AgentStatus        []string `json:"agentStatus,omitempty"`
	AgentStatusDetails []string `json:"agentStatusDetails,omitempty"`
	PauseTypes         []int    `json:"pauseTypes,omitempty"`
	Offset             *int     `json:"offset,omitempty"`
	Limit              *int     `json:"limit,omitempty"`
}

type AgentStatusResponse struct {
	RequestID   string            `json:"requestId"`
	AgentStatus []AgentStatusItem `json:"agentStatus"`
	PageNumber  int               `json:"pageNumber"`
	PageSize    int               `json:"pageSize"`
	TotalCount  int               `json:"totalCount"`
}

// AgentStatusItem 座席状态详情
type AgentStatusItem struct {
	Cno                       string            `json:"cno"`
	ClientName                string            `json:"clientName"`
	BindType                  *int              `json:"bindType"`
	BindTel                   string            `json:"bindTel"`
	CustomerNumber            string            `json:"customerNumber"`
	CustomerNumberEncrypt     string            `json:"customerNumberEncrypt"`
	PauseType                 *int              `json:"pauseType"`
	PauseDescription          string            `json:"pauseDescription"`
	AgentStatus               string            `json:"agentStatus"`
	CustomerStatus            string            `json:"customerStatus"`
	AgentStatusDetail         string            `json:"agentStatusDetail"`
	IdleTimeOut               *int              `json:"idleTimeOut"`
	IncomingCallCount         *int              `json:"incomingCallCount"`
	QueueIncomingCallCount    *int              `json:"queueIncomingCallCount"`
	BridgeCallCount           *int              `json:"bridgeCallCount"`
	StateDuration             FlexibleInt64     `json:"stateDuration"`
	StateDurationDesc         string            `json:"stateDurationDesc"`
	LoginDuration             FlexibleInt64     `json:"loginDuration"`
	LoginDurationDesc         string            `json:"loginDurationDesc"`
	IbAnsweredRingingDuration FlexibleInt64     `json:"ibAnsweredRingingDuration"`
	Code                      string            `json:"code"`
	QueueInfo                 string            `json:"queueInfo"`
	Queues                    string            `json:"queues"`
	ObCallCount               *int              `json:"obCallCount"`
	ObClientUnbridgeCount     *int              `json:"obClientUnbridgeCount"`
	ObCustomerBridgeCount     *int              `json:"obCustomerBridgeCount"`
	ObCustomerUnbridgeCount   *int              `json:"obCustomerUnbridgeCount"`
	ObBridgeRate              *float64          `json:"obBridgeRate"`
	ObBridgeDuration          FlexibleInt64     `json:"obBridgeDuration"`
	ObAvgBridgeDuration       FlexibleInt64     `json:"obAvgBridgeDuration"`
	TagNames                  []string          `json:"tagNames"`
	IbClientAnsweredCount     *int              `json:"ibClientAnsweredCount"`
	IbClientUnansweredCount   *int              `json:"ibClientUnansweredCount"`
	QuickUnlinkCount          *int              `json:"quickUnlinkCount"`
	IbClientTotalCount        *int              `json:"ibClientTotalCount"`
	IbClientAnsweredRate      *float64          `json:"ibClientAnsweredRate"`
	PredictToCall             *int              `json:"predictToCall"`
	QueuesMap                 map[string]string `json:"queuesMap"`
}

// AgentStatusDetailRequest 查询座席电话条状态请求
type AgentStatusDetailRequest struct {
	Cno string `json:"cno"` // 座席号
}

// AgentStatusDetailResponse 查询座席电话条状态响应
type AgentStatusDetailResponse struct {
	RequestID         string                  `json:"requestId"`
	AgentStatusDetail AgentStatusDetailDetail `json:"agentStatusDetail"`
}

type AgentStatusDetailDetail struct {
	EnterpriseID  int    `json:"enterpriseId"`  // 企业id
	Cno           string `json:"cno"`           // 座席号
	Name          string `json:"name"`          // 座席名称
	LoginType     int    `json:"loginType"`     // 登录终端
	BindType      int    `json:"bindType"`      // 电话类型
	BindTel       string `json:"bindTel"`       // 绑定号码
	Status        string `json:"status"`        // 座席状态
	StatusDetails string `json:"statusDetails"` // 座席状态详情
}

// ListCdrObRequest 外呼记录列表请求
type ListCdrObRequest struct {
	StartTime    *int64   `json:"startTime,omitempty"`
	StartTimeEnd *int64   `json:"startTimeEnd,omitempty"`
	Cnos         []string `json:"cnos,omitempty"`
}

// ListCdrObResponse 外呼记录列表响应
type ListCdrObResponse struct {
	RequestID  string           `json:"requestId"`
	PageNumber int              `json:"pageNumber"`
	PageSize   int              `json:"pageSize"`
	TotalCount int              `json:"totalCount"`
	ScrollID   string           `json:"scrollId"`
	CdrOb      []map[string]any `json:"cdrOb"`
}

// ListCdrIbAgentRequest 呼入记录列表请求（按坐席）
type ListCdrIbAgentRequest struct {
	Offset       *int   `json:"offset,omitempty"`
	Limit        *int   `json:"limit,omitempty"`
	MainUniqueID string `json:"mainUniqueId,omitempty"`
	StartTime    *int64 `json:"startTime,omitempty"`
	StartTimeEnd *int64 `json:"startTimeEnd,omitempty"`
}

// ListCdrIbAgentResponse 呼入记录列表响应（按坐席）
type ListCdrIbAgentResponse struct {
	RequestID  string           `json:"requestId"`
	PageNumber int              `json:"pageNumber"`
	PageSize   int              `json:"pageSize"`
	TotalCount int              `json:"totalCount"`
	ScrollID   string           `json:"scrollId"`
	CdrIbAgent []map[string]any `json:"cdrIbAgent"`
}

// DetailCdrIntelligentAgentRequest 机器人话单详情请求参数
type DetailCdrIntelligentAgentRequest struct {
	MainUniqueID string `json:"mainUniqueId"`
}

// CdrIntelligentAgentDetailItem 机器人话单详情
type CdrIntelligentAgentDetailItem struct {
	CdrStartTime       int64    `json:"cdrStartTime"`
	BridgeTime         int64    `json:"bridgeTime"`
	EndTime            int64    `json:"endTime"`
	BridgeDuration     int      `json:"bridgeDuration"`
	BotName            string   `json:"botName"`
	MainUniqueID       string   `json:"mainUniqueId"`
	CustomerNumber     string   `json:"customerNumber"`
	CustomerNumberEnc  string   `json:"customerNumberEnc"`
	Status             int      `json:"status"`
	StatusResult       int      `json:"statusResult"`
	Round              int      `json:"round"`
	InterruptCount     int      `json:"interruptCount"`
	Transfer           int      `json:"transfer"`
	CallIntention      string   `json:"callIntention"`
	FrequentIntention  string   `json:"frequentIntention"`
	IntentionTag       string   `json:"intentionTag"`
	Solve              int      `json:"solve"`
	FirstIbStatus      int      `json:"firstIbStatus"`
	FirstIbSolveStatus int      `json:"firstIbSolveStatus"`
	TransferReason     string   `json:"transferReason"`
	Info               string   `json:"info"`
	VagentRecordFile   string   `json:"vagentRecordFile"`
	TaskID             int      `json:"taskId"`
	UserField          string   `json:"userField"`
	TransferBridge     int      `json:"transferBridge"`
	GreetingEnd        int      `json:"greetingEnd"`
	EndFlow            string   `json:"endFlow"`
	Rasr               any      `json:"rasr"`
	OnHookSource       string   `json:"onHookSource"`
	ABTaskGroupName    string   `json:"abTaskGroupName"`
	BusinessTagNames   []string `json:"businessTagNames"`
	ReviewStatus       int      `json:"reviewStatus"`
}

// DetailCdrIntelligentAgentResponse 机器人话单详情响应
type DetailCdrIntelligentAgentResponse struct {
	RequestID                 string                          `json:"requestId"`
	CdrIntelligentAgentDetail []CdrIntelligentAgentDetailItem `json:"cdrIntelligentAgentDetail"`
}
