package req

import "strings"

// TiRealtimeTranscribeCallBackReq 实时转写回调请求（兼容第三方 string/number 混传）
type TiRealtimeTranscribeCallBackReq struct {
	Cno                    string `json:"cno"`
	SentenceBeginTimestamp int64  `json:"sentenceBeginTimestamp"`
	MonitorSide            int    `json:"monitorSide"`
	SentenceIndex          int    `json:"sentenceIndex"`
	SentenceID             string `json:"sentenceId"`
	MainUniqueID           string `json:"mainUniqueId"`
	Finish                 int    `json:"finish"`
	EnterpriseID           int64  `json:"enterpriseId"`
	Text                   string `json:"text"`
	BeginTime              int    `json:"beginTime"`
	EndTime                int    `json:"endTime"`
	SentenceType           string `json:"sentenceType"`
	UniqueID               string `json:"uniqueId"`
}

func (r TiRealtimeTranscribeCallBackReq) GetMainUniqueID() string {
	return strings.TrimSpace(r.MainUniqueID)
}

func (r TiRealtimeTranscribeCallBackReq) GetSentenceID() string {
	return strings.TrimSpace(r.SentenceID)
}
