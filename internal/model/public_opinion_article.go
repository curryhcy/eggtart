package model

import "time"

// PublicOpinionArticle 舆情文章接收表。
type PublicOpinionArticle struct {
	ID uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键ID"`

	MD5DocID         *string `json:"md5_doc_id" gorm:"column:md5_doc_id;type:varchar(64);index:idx_md5_doc_id;comment:文章ID"`
	Headline         *string `json:"headline" gorm:"column:headline;type:text;comment:文章标题"`
	Content          *string `json:"content" gorm:"column:content;type:longtext;comment:文章内容"`
	PubTime          *string `json:"pub_time" gorm:"column:pub_time;type:varchar(32);comment:发文时间"`
	AlertSummary     *string `json:"alert_summary" gorm:"column:alert_summary;type:text;comment:摘要"`
	Source           *string `json:"source" gorm:"column:source;type:varchar(128);index:idx_source;comment:媒体名称"`
	Author           *string `json:"author" gorm:"column:author;type:varchar(255);comment:作者名称"`
	DocURL           *string `json:"doc_url" gorm:"column:doc_url;type:text;comment:文章链接"`
	ProfileURL       *string `json:"profile_url" gorm:"column:profile_url;type:text;comment:作者主页链接"`
	SubjectSentiment *string `json:"subject_sentiment" gorm:"column:subject_sentiment;type:varchar(32);comment:主体情感"`
	Keyword          *string `json:"keyword" gorm:"column:keyword;type:varchar(255);index:idx_keyword;comment:命中关键词"`
	IsOCR            *string `json:"is_ocr" gorm:"column:is_ocr;type:varchar(16);comment:是否含OCR"`
	OCRContent       *string `json:"ocr_content" gorm:"column:ocr_content;type:longtext;comment:OCR内容"`
	Region           *string `json:"region" gorm:"column:region;type:varchar(128);comment:作者地区"`
	PushTime         *string `json:"push_time" gorm:"column:push_time;type:varchar(32);comment:文章推送时间"`
	FansCnt          *int    `json:"fans_cnt" gorm:"column:fans_cnt;type:int;comment:粉丝数"`
	LikeCnt          *int    `json:"like_cnt" gorm:"column:like_cnt;type:int;comment:点赞数"`
	ReplyCnt         *int    `json:"reply_cnt" gorm:"column:reply_cnt;type:int;comment:评论数"`
	ForwardCnt       *int    `json:"forward_cnt" gorm:"column:forward_cnt;type:int;comment:转发数"`
	ShareCnt         *int    `json:"share_cnt" gorm:"column:share_cnt;type:int;comment:分享数"`
	CollectCnt       *int    `json:"collect_cnt" gorm:"column:collect_cnt;type:int;comment:收藏数"`
	ViewCnt          *int    `json:"view_cnt" gorm:"column:view_cnt;type:int;comment:阅读数"`
	DataSource       *int    `json:"data_source" gorm:"column:data_source;type:int;index:idx_data_source;comment:数据来源"`
	RawBody          *string `json:"raw_body" gorm:"column:raw_body;type:longtext;comment:原始请求体"`

	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;index:idx_created_at;comment:创建时间"`
}

func (PublicOpinionArticle) TableName() string {
	return "t_public_opinion_article"
}
