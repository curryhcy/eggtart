package req

import (
	"encoding/json"
	"strings"
)

// LLMAnalysisRequest 接收 LLM 分析结果请求
type LLMAnalysisRequest struct {
	Cno                    string            `json:"cno"`
	SentenceBeginTimestamp int64             `json:"sentenceBeginTimestamp"`
	MonitorSide            int               `json:"monitorSide"`
	SentenceIndex          int               `json:"sentenceIndex"`
	SentenceID             string            `json:"sentenceId"`
	MainUniqueID           string            `json:"mainUniqueId"`
	Finish                 int               `json:"finish"`
	EnterpriseID           int64             `json:"enterpriseId"`
	Text                   string            `json:"text"`
	BeginTime              int               `json:"beginTime"`
	EndTime                int               `json:"endTime"`
	SentenceType           string            `json:"sentenceType"`
	UniqueID               string            `json:"uniqueId"`
	LLMResult              LLMAnalysisResult `json:"llm_result"`
	RecognizedCorrect      *bool             `json:"recognizedCorrect"`
}

type LLMAnalysisResult struct {
	Hit      bool            `json:"hit"`
	Category string          `json:"category"`
	SubType  string          `json:"sub_type"`
	Reason   string          `json:"reason"`
	Extra    json.RawMessage `json:"extra"`
}

func (r LLMAnalysisRequest) GetMainUniqueID() string {
	return strings.TrimSpace(r.MainUniqueID)
}
