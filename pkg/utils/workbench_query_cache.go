package utils

import (
	"context"
	"fmt"
	"strings"

	"eggtart-backend/internal/model"
)

const (
	cacheKeyFindActiveByMainID = "cache:workbench:assoc:main_id:%s"
	cacheKeyFindLatestByMainID = "cache:workbench:summary:latest_main_id:%s"
	cacheKeyFindByTemplateID   = "cache:workbench:template:template_id:%s"
)

// CachedFindActiveByMainID 缓存包装：FindActiveByMainID。
func CachedFindActiveByMainID(
	ctx context.Context,
	mainID string,
	loader func(context.Context, string) ([]model.CallPhoneAssociation, error),
) ([]model.CallPhoneAssociation, error) {
	mainID = strings.TrimSpace(mainID)
	if mainID == "" {
		return []model.CallPhoneAssociation{}, nil
	}
	key := fmt.Sprintf(cacheKeyFindActiveByMainID, mainID)
	return RedisGetOrLoadJSON(ctx, key, OneWeekTTL, func(c context.Context) ([]model.CallPhoneAssociation, error) {
		return loader(c, mainID)
	})
}

// CachedFindLatestByMainID 缓存包装：FindLatestByMainID。
func CachedFindLatestByMainID(
	ctx context.Context,
	mainID string,
	loader func(context.Context, string) (*model.TaskCallServiceSummary, error),
) (*model.TaskCallServiceSummary, error) {
	mainID = strings.TrimSpace(mainID)
	if mainID == "" {
		return nil, nil //nolint:nilnil
	}
	key := fmt.Sprintf(cacheKeyFindLatestByMainID, mainID)
	return RedisGetOrLoadJSON(ctx, key, OneWeekTTL, func(c context.Context) (*model.TaskCallServiceSummary, error) {
		return loader(c, mainID)
	})
}

// CachedFindByTemplateID 缓存包装：FindByTemplateID。
func CachedFindByTemplateID(
	ctx context.Context,
	templateID string,
	loader func(context.Context, string) (*model.ServiceSummaryTemplate, error),
) (*model.ServiceSummaryTemplate, error) {
	templateID = strings.TrimSpace(templateID)
	if templateID == "" {
		return nil, nil //nolint:nilnil
	}
	key := fmt.Sprintf(cacheKeyFindByTemplateID, templateID)
	return RedisGetOrLoadJSON(ctx, key, OneWeekTTL, func(c context.Context) (*model.ServiceSummaryTemplate, error) {
		return loader(c, templateID)
	})
}
