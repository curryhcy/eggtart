package service

import (
	"testing"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/model"
)

func TestDetermineLLMRiskTrigger(t *testing.T) {
	tests := []struct {
		name   string
		counts []dao.LLMRiskTagCount
		want   string
	}{
		{name: "empty"},
		{name: "single occurrence", counts: []dao.LLMRiskTagCount{{Tag: "LEGAL_ACTION", Count: 1}}},
		{name: "same tag twice", counts: []dao.LLMRiskTagCount{{Tag: "LEGAL_ACTION", Count: 2}}},
		{name: "same tag three times", counts: []dao.LLMRiskTagCount{{Tag: "LEGAL_ACTION", Count: 3}}, want: model.LLMRiskTriggerSameTag},
		{name: "four distinct", counts: []dao.LLMRiskTagCount{{Count: 1}, {Count: 1}, {Count: 1}, {Count: 1}}},
		{name: "five distinct", counts: []dao.LLMRiskTagCount{{Count: 1}, {Count: 1}, {Count: 1}, {Count: 1}, {Count: 1}}, want: model.LLMRiskTriggerDistinctTags},
		{name: "same tag takes precedence", counts: []dao.LLMRiskTagCount{{Count: 1}, {Count: 3}, {Count: 1}, {Count: 1}, {Count: 1}}, want: model.LLMRiskTriggerSameTag},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := determineLLMRiskTrigger(tt.counts); got != tt.want {
				t.Fatalf("determineLLMRiskTrigger() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHasRole(t *testing.T) {
	if !hasRole([]model.Role{{Code: "ADMIN", Status: 0}}, "admin") {
		t.Fatal("admin role should match case-insensitively regardless of legacy status")
	}
	if hasRole([]model.Role{{Code: "yxgl", Status: 1}}, "admin") {
		t.Fatal("non-admin role should not match")
	}
}
