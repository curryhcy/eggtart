package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestDetermineInitiator 覆盖「3.3 完整枚举判定规则」6 条规则及边界。
func TestDetermineInitiator(t *testing.T) {
	cases := []struct {
		name      string
		source    TicketSource
		category1 string
		want      Initiator
	}{
		// 规则1：一线升级 → 内部-一线升级
		{"一线升级", TicketSourceFirstLine, "official_call", InitiatorInternalFirstLine},
		{"一线升级-任意分类", TicketSourceFirstLine, "claim", InitiatorInternalFirstLine},
		// 规则2：二线升级 → 内部-二线升级
		{"二线升级", TicketSourceSecondLine, "official_call", InitiatorInternalSecondLine},
		{"二线升级-任意分类", TicketSourceSecondLine, "claim", InitiatorInternalSecondLine},
		// 规则3：机器人 → 外部-AI升级
		{"机器人", TicketSourceRobot, "", InitiatorExternalAI},
		// 规则4：调单 → 外部-邮件
		{"调单邮件", TicketSourceRefunder, "", InitiatorExternalEmail},
		// 规则5：其余来源且 category1 命中 AI 升级集合 → 内部-AI升级
		{"手动+官方来电", TicketSourceManual, "official_call", InitiatorInternalAI},
		{"手动+退款异常", TicketSourceManual, "refund_err", InitiatorInternalAI},
		{"手动+AI问题回访", TicketSourceManual, "ai_question_callback", InitiatorInternalAI},
		{"系统+官方来电", TicketSourceSystem, "official_call", InitiatorInternalAI},
		{"退款异常来源+官方来电", TicketSourceRefundException, "official_call", InitiatorInternalAI},
		// 规则6：系统/手动且未命中集合 → 内部-其他
		{"手动+理赔", TicketSourceManual, "claim", InitiatorInternalOther},
		{"系统+监管反馈", TicketSourceSystem, "regulatory_feedback", InitiatorInternalOther},
		{"手动+空分类", TicketSourceManual, "", InitiatorInternalOther},
		// 规则7：兜底 → 外部-其他
		{"退款异常来源+理赔", TicketSourceRefundException, "claim", InitiatorExternalOther},
		{"退款异常来源+空分类", TicketSourceRefundException, "", InitiatorExternalOther},
		// 边界：category1 含前后空格仍命中
		{"手动+官方来电带空格", TicketSourceManual, "  official_call  ", InitiatorInternalAI},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, DetermineInitiator(c.source, c.category1))
		})
	}
}

// TestInitiatorNames 验证二级全名与一级派生。
func TestInitiatorNames(t *testing.T) {
	cases := []struct {
		v        Initiator
		fullName string
		level1   int
		l1Name   string
	}{
		{InitiatorInternalFirstLine, "内部-一线升级", 1, "内部"},
		{InitiatorInternalSecondLine, "内部-二线升级", 1, "内部"},
		{InitiatorInternalAI, "内部-AI升级", 1, "内部"},
		{InitiatorInternalOther, "内部-其他", 1, "内部"},
		{InitiatorExternalAI, "外部-AI升级", 2, "外部"},
		{InitiatorExternalEmail, "外部-邮件", 2, "外部"},
		{InitiatorExternalOther, "外部-其他", 2, "外部"},
	}
	for _, c := range cases {
		t.Run(c.fullName, func(t *testing.T) {
			assert.Equal(t, c.fullName, c.v.GetInitiatorName())
			assert.Equal(t, c.level1, c.v.Level1())
			assert.Equal(t, c.l1Name, c.v.GetInitiatorLevel1Name())
		})
	}
}
