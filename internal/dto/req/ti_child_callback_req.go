package req

import (
	"fmt"
	"strings"
)

// TiChildCallBackReq 子话单回调请求（字段使用 any，兼容第三方 string/number 混传）
type TiChildCallBackReq struct {
	MainUniqueID   any `json:"mainUniqueId"`
	UniqueID       any `json:"uniqueId"`
	EnterpriseID   any `json:"enterpriseId"`
	CallType       any `json:"callType"`
	DetailCallType any `json:"detailCallType"`
	StartTime      any `json:"startTime"`
	AnswerTime     any `json:"answerTime"`
	EndTime        any `json:"endTime"`
	CustomerNumber any `json:"customerNumber"`
	Cno            any `json:"cno"`
	RecordFile     any `json:"recordFile"`
	ObSipCause     any `json:"obSipCause"`
	ObSipCauseRaw  any `json:"obSipCauseRaw"`
}

func TiChildValueToString(v any) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprintf("%v", v))
}
