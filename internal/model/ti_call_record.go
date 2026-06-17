package model

import (
	"time"
)

type TiCallRecord struct {
	ID                      uint64  `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`
	Code                    string  `json:"code"`                    // 状态码，标识座席当前状态（如：OFFLINE、IDLE、BUSY等）
	StartTimeMillis         int64   `json:"startTimeMillis"`         // 事件开始时间戳（毫秒）
	ClientName              string  `json:"clientName"`              // 客户端名称
	Type                    string  `json:"type"`                    // 消息类型，始终为"event"
	UUID                    string  `json:"uuid"`                    // 唯一标识符
	CallType                *int    `json:"callType,omitempty"`      // 呼叫类型（可选），当设备状态为请求、响铃、使用中时传递
	DeviceStatus            int     `json:"deviceStatus"`            // 设备状态：0-空闲,1-锁定,2-请求,3-响铃,4-使用中
	IbClientAnsweredRate    float64 `json:"ibClientAnsweredRate"`    // 呼入客户接听率
	BindTel                 string  `json:"bindTel"`                 // 绑定号码
	IbClientUnansweredCount int     `json:"ibClientUnansweredCount"` // 呼入客户未接听数量
	Scope                   string  `json:"scope"`                   // 作用范围
	Action                  string  `json:"action"`                  // 状态动作（如：offline、idle、pause等）
	StartTime               int     `json:"startTime"`               // 开始时间
	Event                   string  `json:"event"`                   // 事件名称（如：status、ringing、previewOutcallBridge等）
	QuickUnlinkCount        int     `json:"quickUnlinkCount"`        // 快速挂断次数
	Cno                     string  `json:"cno"`                     // 座席工号
	BridgeCallCount         int     `json:"bridgeCallCount"`         // 桥接通话次数
	BindType                int     `json:"bindType"`                // 绑定类型：1-普通电话,2-IP话机号,3-软电话
	LoginDuration           int     `json:"loginDuration"`           // 登录时长（秒）
	IncomingCallCount       int     `json:"incomingCallCount"`       // 呼入电话数量
	LoginStatus             int     `json:"loginStatus"`             // 登录状态：0-离线,1-空闲,2-忙碌,3-整理
	AgentStatus             string  `json:"agentStatus"`             // 座席状态描述
	StateDuration           int     `json:"stateDuration"`           // 状态持续时间（秒）
	StatusMonitorValue      string  `json:"statusMonitorValue"`      // 状态监控值
	MainUniqueId            string  `json:"mainUniqueId"`            // 主通话唯一标识（弹屏事件中传递）
	EnterpriseId            int64   `json:"enterpriseId"`            // 企业ID
	IbClientTotalCount      int     `json:"ibClientTotalCount"`      // 呼入客户总数量
	IbClientAnsweredCount   int     `json:"ibClientAnsweredCount"`   // 呼入客户接听数量

	// 以下为根据不同事件可能存在的字段
	CustomerNumber        string `json:"customerNumber,omitempty"`        // 客户号码（弹屏、预览外呼等事件中传递）
	CustomerNumberEncrypt string `json:"customerNumberEncrypt,omitempty"` // 加密的客户号码
	WrapupTime            *int   `json:"wrapupTime,omitempty"`            // 整理时间（WRAPUP状态时）
	IsHangup              *int   `json:"isHangup,omitempty"`              // 是否挂断
	DisplayBusinessTag    *int   `json:"displayBusinessTag,omitempty"`    // 显示业务标签
	DisplayTicketTag      *int   `json:"displayTicketTag,omitempty"`      // 显示工单标签
	Remark                string `json:"remark" gorm:"type:text;comment:备注"`
	NumberTrunk           string `json:"numberTrunk"  gorm:"-"` //中继号

	StateAction string `json:"stateAction,omitempty"` // 状态动作（与action可能不同，如busyTransfer）
	State       string `json:"state,omitempty"`       // 状态描述（如：通话、空闲等）
	TransferCno string `json:"transferCno,omitempty"` // 转接座席工号

	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdatedAt time.Time `json:"updated_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;comment:更新时间"`
}

// TableName 指定表名
func (TiCallRecord) TableName() string {
	return "t_ti_call_record"
}
