package service

import (
	"context"
	"sort"

	"eggtart-backend/internal/dao"
)

func getComplaintSourceDictType(ctx context.Context, repo dao.DictRepository) (*dao.SysDict, error) {
	dictType, err := repo.GetDictType(ctx, ticketDictKeyComplaintSourceStandard)
	if err == nil {
		return dictType, nil
	}
	return repo.GetDictType(ctx, ticketDictKeyComplaintSource)
}

func listDictItemsByScope(ctx context.Context, repo dao.DictRepository, dictKey string, includeDisabled bool) ([]*dao.SysDictItem, error) {
	if includeDisabled {
		return repo.ListAllByDictKey(ctx, dictKey)
	}
	return repo.ListByDictKey(ctx, dictKey)
}

func listComplaintSourceItems(ctx context.Context, repo dao.DictRepository, includeDisabled bool) ([]*dao.SysDictItem, error) {
	standardItems, standardErr := listDictItemsByScope(ctx, repo, ticketDictKeyComplaintSourceStandard, includeDisabled)
	oldItems, oldErr := listDictItemsByScope(ctx, repo, ticketDictKeyComplaintSource, includeDisabled)
	if standardErr != nil && oldErr != nil {
		return nil, standardErr
	}

	merged := make([]*dao.SysDictItem, 0, len(standardItems)+len(oldItems))
	seen := make(map[string]struct{}, len(standardItems)+len(oldItems))
	standardValues := make(map[string]struct{}, len(standardItems))
	if !includeDisabled && standardErr == nil {
		allStandardItems, err := repo.ListAllByDictKey(ctx, ticketDictKeyComplaintSourceStandard)
		if err == nil {
			for _, item := range allStandardItems {
				if item == nil {
					continue
				}
				standardValues[item.Value] = struct{}{}
			}
		}
	}
	for _, item := range standardItems {
		if item == nil {
			continue
		}
		seen[item.Value] = struct{}{}
		merged = append(merged, item)
	}
	for _, item := range oldItems {
		if item == nil {
			continue
		}
		if _, ok := standardValues[item.Value]; ok {
			continue
		}
		if _, ok := seen[item.Value]; ok {
			continue
		}
		seen[item.Value] = struct{}{}
		merged = append(merged, item)
	}
	sort.SliceStable(merged, func(i, j int) bool {
		if merged[i].Sort == merged[j].Sort {
			return merged[i].ID < merged[j].ID
		}
		return merged[i].Sort < merged[j].Sort
	})
	return merged, nil
}
