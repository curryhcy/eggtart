package service

import "strings"

// upgradeReasonCategory 一线升级原因映射的工单分类（字典 value）
type upgradeReasonCategory struct {
	Category1 string
	Category2 string
}

// upgradeReasonCategoryMap 一线升级工单（source=1）「升级原因」→ 工单一、二级分类映射。
// Category1/Category2 存储的是 serviceCategoryL1 / serviceCategoryL2 字典的 value（编码），
// 与 docs/ticket_sql.sql 中的字典 seed 保持一致；字典调整时需同步更新本映射。
// 未命中映射的 reason 一律返回空，由调用方决定分类留空。
var upgradeReasonCategoryMap = map[string]upgradeReasonCategory{
	"退保未到账": {Category1: "refund_err"},
	"未查到保单": {Category1: "refund_err"},
	"投诉客服":  {Category1: "complaint_issue", Category2: "complaint_service"},
	"不认可投诉": {Category1: "complaint_issue", Category2: "not_recognize"},
	"官方来电":  {Category1: "official_call", Category2: "default_official"},
	"媒体来电":  {Category1: "media_call", Category2: "media_interview"},
	"理赔咨询":  {Category1: "claim", Category2: "claim_consult"},
	"理赔申请":  {Category1: "claim", Category2: "claim_apply"},
	"产品咨询":  {Category1: "cooperation", Category2: "default_cooperation"},
}

// mapUpgradeReasonToCategory 根据升级原因返回工单一、二级分类（字典 value）。
// reason 未命中映射时返回两个空串，调用方应允许此时分类留空。
func mapUpgradeReasonToCategory(reason string) (category1, category2 string) {
	if cat, ok := upgradeReasonCategoryMap[strings.TrimSpace(reason)]; ok {
		return cat.Category1, cat.Category2
	}
	return "", ""
}
