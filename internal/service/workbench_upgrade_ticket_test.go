package service

import "testing"

func TestMapUpgradeReasonToCategory(t *testing.T) {
	cases := []struct {
		reason   string
		wantCat1 string
		wantCat2 string
	}{
		{"退保未到账", "refund_err", ""},
		{"未查到保单", "refund_err", ""},
		{"投诉客服", "complaint_issue", "complaint_service"},
		{"不认可投诉", "complaint_issue", "not_recognize"},
		{"官方来电", "official_call", "default_official"},
		{"媒体来电", "media_call", "media_interview"},
		{"理赔咨询", "claim", "claim_consult"},
		{"理赔申请", "claim", "claim_apply"},
		{"产品咨询", "cooperation", "default_cooperation"},
		{"未知原因", "", ""},
		{"", "", ""},
		{"  投诉客服  ", "complaint_issue", "complaint_service"}, // 两端空白会被 TrimSpace
	}
	for _, c := range cases {
		got1, got2 := mapUpgradeReasonToCategory(c.reason)
		if got1 != c.wantCat1 || got2 != c.wantCat2 {
			t.Errorf("reason=%q got(%q,%q) want(%q,%q)", c.reason, got1, got2, c.wantCat1, c.wantCat2)
		}
	}
}
