package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"eggtart-backend/internal/dao"
)

const (
	ticketDictConditionFieldWorkType        = "work_type"
	ticketDictConditionFieldCategory1       = "category_1"
	ticketDictConditionFieldCategory2       = "category_2"
	ticketDictConditionFieldComplaintSource = "complaint_source"
)

func extractTicketDictConditionValues(raw json.RawMessage) map[string]map[string]struct{} {
	out := map[string]map[string]struct{}{}
	if len(raw) == 0 {
		return out
	}
	var payload any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return out
	}
	walkTicketDictConditions(payload, out)
	return out
}

func walkTicketDictConditions(v any, out map[string]map[string]struct{}) {
	switch x := v.(type) {
	case map[string]any:
		if rawField, ok := x["field"].(string); ok {
			field, supported := normalizeTicketDictConditionField(rawField)
			if supported {
				if out[field] == nil {
					out[field] = map[string]struct{}{}
				}
				collectStringValues(x["value"], out[field])
				collectStringValues(x["values"], out[field])
			}
		}
		for _, child := range x {
			walkTicketDictConditions(child, out)
		}
	case []any:
		for _, child := range x {
			walkTicketDictConditions(child, out)
		}
	}
}

func collectStringValues(v any, out map[string]struct{}) {
	switch x := v.(type) {
	case string:
		if s := strings.TrimSpace(x); s != "" {
			out[s] = struct{}{}
		}
	case []any:
		for _, item := range x {
			collectStringValues(item, out)
		}
	}
}

func normalizeTicketDictConditionField(field string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(field)) {
	case ticketDictConditionFieldWorkType:
		return ticketDictConditionFieldWorkType, true
	case "category1", ticketDictConditionFieldCategory1:
		return ticketDictConditionFieldCategory1, true
	case "category2", ticketDictConditionFieldCategory2:
		return ticketDictConditionFieldCategory2, true
	case ticketDictConditionFieldComplaintSource:
		return ticketDictConditionFieldComplaintSource, true
	default:
		return "", false
	}
}

func normalizeDispatchConditionField(field string) string {
	if normalized, ok := normalizeTicketDictConditionField(field); ok {
		return normalized
	}
	return strings.ToLower(strings.TrimSpace(field))
}

func diffNewDictValues(oldValues, newValues map[string]map[string]struct{}) map[string][]string {
	diff := map[string][]string{}
	for field, values := range newValues {
		for value := range values {
			if _, ok := oldValues[field][value]; ok {
				continue
			}
			diff[field] = append(diff[field], value)
		}
		sort.Strings(diff[field])
	}
	return diff
}

func ticketDictConditionValueSlices(values map[string]map[string]struct{}) map[string][]string {
	out := map[string][]string{}
	for field, fieldValues := range values {
		for value := range fieldValues {
			out[field] = append(out[field], value)
		}
		sort.Strings(out[field])
	}
	return out
}

func validateTicketDictConditionValues(ctx context.Context, repo dao.DictRepository, values map[string][]string) error {
	if repo == nil {
		return fmt.Errorf("字典服务未初始化")
	}
	for field, fieldValues := range values {
		fieldValues = compactConditionValues(fieldValues)
		if len(fieldValues) == 0 {
			continue
		}
		allowed, label, err := ticketDictConditionValues(ctx, repo, field)
		if err != nil {
			return err
		}
		for _, value := range fieldValues {
			if _, ok := allowed[value]; !ok {
				return fmt.Errorf("%s包含不可用字典值: %s", label, value)
			}
		}
	}
	return nil
}

func ticketDictConditionValues(ctx context.Context, repo dao.DictRepository, field string) (map[string]struct{}, string, error) {
	allowed := map[string]struct{}{}
	switch field {
	case ticketDictConditionFieldWorkType:
		if err := fillAllDictValues(ctx, repo, ticketDictKeyCategoryL1, allowed); err != nil {
			return nil, "", err
		}
		if err := fillCategoryL2ValuesWithExistingParent(ctx, repo, allowed); err != nil {
			return nil, "", err
		}
		return allowed, "工单分类", nil
	case ticketDictConditionFieldCategory1:
		if err := fillAllDictValues(ctx, repo, ticketDictKeyCategoryL1, allowed); err != nil {
			return nil, "", err
		}
		return allowed, "一级分类", nil
	case ticketDictConditionFieldCategory2:
		if err := fillCategoryL2ValuesWithExistingParent(ctx, repo, allowed); err != nil {
			return nil, "", err
		}
		return allowed, "二级分类", nil
	case ticketDictConditionFieldComplaintSource:
		items, err := listComplaintSourceItems(ctx, repo, true)
		if err != nil {
			return nil, "", err
		}
		for _, item := range items {
			if item != nil {
				allowed[strings.TrimSpace(item.Value)] = struct{}{}
			}
		}
		return allowed, "投诉来源", nil
	default:
		return allowed, field, nil
	}
}

func fillAllDictValues(ctx context.Context, repo dao.DictRepository, dictKey string, out map[string]struct{}) error {
	items, err := repo.ListAllByDictKey(ctx, dictKey)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item == nil {
			continue
		}
		if value := strings.TrimSpace(item.Value); value != "" {
			out[value] = struct{}{}
		}
	}
	return nil
}

func fillCategoryL2ValuesWithExistingParent(ctx context.Context, repo dao.DictRepository, out map[string]struct{}) error {
	parents, err := repo.ListAllByDictKey(ctx, ticketDictKeyCategoryL1)
	if err != nil {
		return err
	}
	parentValues := make(map[string]struct{}, len(parents))
	for _, parent := range parents {
		if parent == nil {
			continue
		}
		value := strings.TrimSpace(parent.Value)
		if value != "" {
			parentValues[value] = struct{}{}
		}
	}

	children, err := repo.ListAllByDictKey(ctx, ticketDictKeyCategoryL2)
	if err != nil {
		return err
	}
	for _, child := range children {
		if child == nil {
			continue
		}
		if _, ok := parentValues[strings.TrimSpace(child.Group)]; !ok {
			continue
		}
		value := strings.TrimSpace(child.Value)
		if value != "" {
			out[value] = struct{}{}
		}
	}
	return nil
}

func compactConditionValues(values []string) []string {
	out := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}
