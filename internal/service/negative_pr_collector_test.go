package service

import (
	"strconv"
	"testing"
	"time"

	"eggtart-backend/pkg/client/feishuopen"
)

func TestParseAlertSample(t *testing.T) {
	sample := `【【敏感信息】
标题：安行天下保险经纪(上海)有限公司恶意扣款
时间：2026-06-16 16:59:18
来源:黑猫投诉
作者:机灵喵
摘要:用户投诉星火保在未明确知情、未主动投保的情况下每月自动扣款147元,属于负面舆情
链接:https://tousu.sina.com.cn/complaint/view/17398660500/?sld=e6bf75a59c0f7bb51fe36bd2fca5cdce
涉及关键词:星火保】`

	got := ParseAlert(sample)
	if got == nil {
		t.Fatal("ParseAlert returned nil")
	}
	if got.Title != "安行天下保险经纪(上海)有限公司恶意扣款" {
		t.Fatalf("Title=%q", got.Title)
	}
	if got.PubTime.Format("2006-01-02 15:04:05") != "2026-06-16 16:59:18" {
		t.Fatalf("PubTime=%s", got.PubTime.Format("2006-01-02 15:04:05"))
	}
	if got.Source != "黑猫投诉" || got.Author != "机灵喵" {
		t.Fatalf("Source/Author=%q/%q", got.Source, got.Author)
	}
	if got.Summary == "" || got.URL == "" {
		t.Fatalf("Summary/URL should not be empty")
	}
	if len(got.Keywords) != 1 || got.Keywords[0] != "星火保" {
		t.Fatalf("Keywords=%v", got.Keywords)
	}
}

func TestParseAlertKeywordsAndInvalidCases(t *testing.T) {
	text := `标题:负面舆情
时间:2026/06/16 16:59:18
涉及关键词:星火保、扣款,投诉;保险 用户`
	got := ParseAlert(text)
	if got == nil {
		t.Fatal("ParseAlert returned nil")
	}
	want := []string{"星火保", "扣款", "投诉", "保险", "用户"}
	if len(got.Keywords) != len(want) {
		t.Fatalf("Keywords=%v", got.Keywords)
	}
	for i := range want {
		if got.Keywords[i] != want[i] {
			t.Fatalf("Keywords=%v", got.Keywords)
		}
	}

	if ParseAlert("时间:2026-06-16 16:59:18") != nil {
		t.Fatal("missing title should return nil")
	}
	if ParseAlert("标题:负面舆情\n时间:not-a-time") != nil {
		t.Fatal("invalid time should return nil")
	}
}

func TestExtractText(t *testing.T) {
	tests := []struct {
		name string
		msg  feishuopen.Message
		want string
	}{
		{
			name: "text",
			msg: feishuopen.Message{
				MsgType: "text",
				Body:    feishuopen.MessageBody{Content: `{"text":"标题:负面舆情"}`},
			},
			want: "标题:负面舆情",
		},
		{
			name: "post",
			msg: feishuopen.Message{
				MsgType: "post",
				Body:    feishuopen.MessageBody{Content: `{"zh_cn":{"title":"敏感信息","content":[[{"tag":"text","text":"标题:负面舆情"}],[{"tag":"a","text":"原文","href":"https://example.com"}],[{"tag":"md","text":"摘要:内容"}]]}}`},
			},
			want: "敏感信息\n标题:负面舆情\nhttps://example.com\n摘要:内容",
		},
		{
			name: "interactive",
			msg: feishuopen.Message{
				MsgType: "interactive",
				Body:    feishuopen.MessageBody{Content: `{"body":{"elements":[{"text":{"content":"标题:负面舆情"}},{"content":"时间:2026-06-16 16:59:18"}]}}`},
			},
			want: "标题:负面舆情\n时间:2026-06-16 16:59:18",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExtractText(tt.msg); got != tt.want {
				t.Fatalf("ExtractText()=%q want %q", got, tt.want)
			}
		})
	}
}

func TestBuildNegativePRRecord(t *testing.T) {
	pubTime := time.Date(2026, 6, 16, 16, 59, 18, 0, time.Local)
	msgTime := pubTime.Add(90 * time.Second)
	msg := feishuopen.Message{
		MessageID:  "om_123",
		CreateTime: formatUnixMilli(msgTime),
		Sender:     feishuopen.Sender{ID: "cli_123"},
	}
	record := BuildNegativePRRecord(ParsedAlert{
		Title:    "负面舆情",
		PubTime:  pubTime,
		Source:   "黑猫投诉",
		Author:   "作者",
		Summary:  "摘要",
		URL:      "https://example.com",
		Keywords: []string{"星火保", "扣款"},
	}, msg, "测试群")

	assertRecordValue(t, record, "标题", "负面舆情")
	assertRecordValue(t, record, "发文时间", "2026-06-16 16:59:18")
	assertRecordValue(t, record, "群聊名称", "测试群")
	assertRecordValue(t, record, "消息时间", msgTime.Format("2006-01-02 15:04:05"))
	assertRecordValue(t, record, "时间差", "00:01:30")
	assertRecordValue(t, record, "关键词", "星火保、扣款")
	assertRecordValue(t, record, "message_id", "om_123")
	assertRecordValue(t, record, "sender_app_id", "cli_123")
}

func formatUnixMilli(t time.Time) string {
	return strconv.FormatInt(t.UnixMilli(), 10)
}

func assertRecordValue(t *testing.T, record map[string]any, key, want string) {
	t.Helper()
	if got, ok := record[key].(string); !ok || got != want {
		t.Fatalf("record[%s]=%#v want %q", key, record[key], want)
	}
}
