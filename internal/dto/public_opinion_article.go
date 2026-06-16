package dto

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// PublicOpinionArticleReceiveRequest 舆情文章接收请求。
//
// 所有字段都允许缺失、null 或空字符串，按第三方原始值落库。
type PublicOpinionArticleReceiveRequest struct {
	MD5DocID         *string `json:"md5_doc_id"`
	Headline         *string `json:"headline"`
	Content          *string `json:"content"`
	PubTime          *string `json:"pub_time"`
	AlertSummary     *string `json:"alert_summary"`
	Source           *string `json:"source"`
	Author           *string `json:"author"`
	DocURL           *string `json:"doc_url"`
	ProfileURL       *string `json:"profile_url"`
	SubjectSentiment *string `json:"subject_sentiment"`
	Keyword          *string `json:"keyword"`
	IsOCR            *string `json:"is_ocr"`
	OCRContent       *string `json:"ocr_content"`
	Region           *string `json:"region"`
	PushTime         *string `json:"push_time"`
	FansCnt          *int    `json:"fans_cnt"`
	LikeCnt          *int    `json:"like_cnt"`
	ReplyCnt         *int    `json:"reply_cnt"`
	ForwardCnt       *int    `json:"forward_cnt"`
	ShareCnt         *int    `json:"share_cnt"`
	CollectCnt       *int    `json:"collect_cnt"`
	ViewCnt          *int    `json:"view_cnt"`
	DataSource       *int    `json:"data_source"`
}

func (r *PublicOpinionArticleReceiveRequest) UnmarshalJSON(data []byte) error {
	type rawRequest struct {
		MD5DocID         *string     `json:"md5_doc_id"`
		Headline         *string     `json:"headline"`
		Content          *string     `json:"content"`
		PubTime          *string     `json:"pub_time"`
		AlertSummary     *string     `json:"alert_summary"`
		Source           *string     `json:"source"`
		Author           *string     `json:"author"`
		DocURL           *string     `json:"doc_url"`
		ProfileURL       *string     `json:"profile_url"`
		SubjectSentiment *string     `json:"subject_sentiment"`
		Keyword          *string     `json:"keyword"`
		IsOCR            *string     `json:"is_ocr"`
		OCRContent       *string     `json:"ocr_content"`
		Region           *string     `json:"region"`
		PushTime         *string     `json:"push_time"`
		FansCnt          flexibleInt `json:"fans_cnt"`
		LikeCnt          flexibleInt `json:"like_cnt"`
		ReplyCnt         flexibleInt `json:"reply_cnt"`
		ForwardCnt       flexibleInt `json:"forward_cnt"`
		ShareCnt         flexibleInt `json:"share_cnt"`
		CollectCnt       flexibleInt `json:"collect_cnt"`
		ViewCnt          flexibleInt `json:"view_cnt"`
		DataSource       flexibleInt `json:"data_source"`
	}

	var raw rawRequest
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	*r = PublicOpinionArticleReceiveRequest{
		MD5DocID:         raw.MD5DocID,
		Headline:         raw.Headline,
		Content:          raw.Content,
		PubTime:          raw.PubTime,
		AlertSummary:     raw.AlertSummary,
		Source:           raw.Source,
		Author:           raw.Author,
		DocURL:           raw.DocURL,
		ProfileURL:       raw.ProfileURL,
		SubjectSentiment: raw.SubjectSentiment,
		Keyword:          raw.Keyword,
		IsOCR:            raw.IsOCR,
		OCRContent:       raw.OCRContent,
		Region:           raw.Region,
		PushTime:         raw.PushTime,
		FansCnt:          raw.FansCnt.Value,
		LikeCnt:          raw.LikeCnt.Value,
		ReplyCnt:         raw.ReplyCnt.Value,
		ForwardCnt:       raw.ForwardCnt.Value,
		ShareCnt:         raw.ShareCnt.Value,
		CollectCnt:       raw.CollectCnt.Value,
		ViewCnt:          raw.ViewCnt.Value,
		DataSource:       raw.DataSource.Value,
	}
	return nil
}

type flexibleInt struct {
	Value *int
}

func (i *flexibleInt) UnmarshalJSON(data []byte) error {
	if string(data) == "null" || string(data) == `""` {
		i.Value = nil
		return nil
	}

	var value int
	if err := json.Unmarshal(data, &value); err == nil {
		i.Value = &value
		return nil
	}

	var valueString string
	if err := json.Unmarshal(data, &valueString); err != nil {
		return err
	}
	if valueString == "" {
		i.Value = nil
		return nil
	}
	parsed, err := strconv.Atoi(valueString)
	if err != nil {
		return fmt.Errorf("parse int value %q: %w", valueString, err)
	}
	i.Value = &parsed
	return nil
}
