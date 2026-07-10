package dao

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TicketDictRoleBinding struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"`
	DictKey   string    `gorm:"column:dict_key;type:varchar(64);not null;index:idx_ticket_dict_role_dict"`
	DictValue string    `gorm:"column:dict_value;type:varchar(255);not null;index:idx_ticket_dict_role_dict"`
	RoleID    uint      `gorm:"column:role_id;not null;index:idx_ticket_dict_role_role"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (TicketDictRoleBinding) TableName() string {
	return "sys_ticket_dict_role_bindings"
}

type TicketDictListQuery struct {
	DictKey string
	Group   string
	Keyword string
	Status  *int
}

type TicketDictRepository interface {
	ListItems(ctx context.Context, query TicketDictListQuery) ([]SysDictItem, error)
	FindItemByID(ctx context.Context, id int) (*SysDictItem, error)
	FindItemByKeyValue(ctx context.Context, dictKey, value, group string) (*SysDictItem, error)
	ExistsLabel(ctx context.Context, dictKey, group, label string, excludeID int) (bool, error)
	ExistsValue(ctx context.Context, dictKey, group, value string, excludeID int) (bool, error)
	GetMaxSort(ctx context.Context, dictKey, group string) (int, error)
	GetMaxSortByDictKey(ctx context.Context, dictKey string) (int, error)
	CreateItem(ctx context.Context, item *SysDictItem) error
	CreateItemWithRoleBindings(ctx context.Context, item *SysDictItem, roleIDs []uint) error
	UpdateItem(ctx context.Context, id int, updates map[string]any) error
	UpdateItemWithRoleBindings(ctx context.Context, id int, updates map[string]any, dictKey, value string, roleIDs []uint) error
	SetItemEnable(ctx context.Context, id int, enable int, operatorID uint) error
	SetItemEnableWithChildren(ctx context.Context, id int, enable int, childDictKey, childGroup string, operatorID uint) error
	ReorderItems(ctx context.Context, dictKey, group string, ids []int, operatorID uint) error
	ReorderItemsAcrossGroups(ctx context.Context, dictKey string, ids []int, operatorID uint) error
	ListRoleIDsByDictValue(ctx context.Context, dictKey, value string) ([]uint, error)
	ReplaceRoleBindings(ctx context.Context, dictKey, value string, roleIDs []uint) error
}

type ticketDictRepository struct {
	db *gorm.DB
}

func NewTicketDictRepository(db *gorm.DB) TicketDictRepository {
	return &ticketDictRepository{db: db}
}

func (r *ticketDictRepository) ListItems(ctx context.Context, query TicketDictListQuery) ([]SysDictItem, error) {
	var items []SysDictItem
	db := ticketDictScopedDB(r.db.WithContext(ctx), query.DictKey, query.Group)
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("(label LIKE ? OR value LIKE ?)", like, like)
	}
	if query.Status != nil {
		db = db.Where("enable = ?", *query.Status)
	}
	err := db.Order("sorts ASC").Order("id ASC").Find(&items).Error
	return items, err
}

func ticketDictScopedDB(db *gorm.DB, dictKey, group string) *gorm.DB {
	query, args := ticketDictScopeWhere(dictKey, group)
	return db.Where(query, args...)
}

func ticketDictScopeWhere(dictKey, group string) (string, []any) {
	return "dict_key = ? AND `group` = ?", []any{dictKey, group}
}

func (r *ticketDictRepository) FindItemByID(ctx context.Context, id int) (*SysDictItem, error) {
	var item SysDictItem
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ticketDictRepository) FindItemByKeyValue(ctx context.Context, dictKey, value, group string) (*SysDictItem, error) {
	var item SysDictItem
	err := r.db.WithContext(ctx).
		Where("dict_key = ?", dictKey).
		Where("value = ?", value).
		Where("`group` = ?", group).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ticketDictRepository) ExistsLabel(ctx context.Context, dictKey, group, label string, excludeID int) (bool, error) {
	var count int64
	db := r.db.WithContext(ctx).
		Model(&SysDictItem{}).
		Where("dict_key = ?", dictKey).
		Where("`group` = ?", group).
		Where("label = ?", strings.TrimSpace(label))
	if excludeID > 0 {
		db = db.Where("id <> ?", excludeID)
	}
	err := db.Count(&count).Error
	return count > 0, err
}

func (r *ticketDictRepository) ExistsValue(ctx context.Context, dictKey, group, value string, excludeID int) (bool, error) {
	var count int64
	db := r.db.WithContext(ctx).
		Model(&SysDictItem{}).
		Where("dict_key = ?", dictKey).
		Where("`group` = ?", group).
		Where("value = ?", strings.TrimSpace(value))
	if excludeID > 0 {
		db = db.Where("id <> ?", excludeID)
	}
	err := db.Count(&count).Error
	return count > 0, err
}

func (r *ticketDictRepository) GetMaxSort(ctx context.Context, dictKey, group string) (int, error) {
	var maxSort int
	err := r.db.WithContext(ctx).
		Model(&SysDictItem{}).
		Select("COALESCE(MAX(sorts), 0)").
		Where("dict_key = ?", dictKey).
		Where("`group` = ?", group).
		Scan(&maxSort).Error
	return maxSort, err
}

func (r *ticketDictRepository) GetMaxSortByDictKey(ctx context.Context, dictKey string) (int, error) {
	var maxSort int
	err := r.db.WithContext(ctx).
		Model(&SysDictItem{}).
		Select("COALESCE(MAX(sorts), 0)").
		Where("dict_key = ?", dictKey).
		Scan(&maxSort).Error
	return maxSort, err
}

func (r *ticketDictRepository) CreateItem(ctx context.Context, item *SysDictItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *ticketDictRepository) CreateItemWithRoleBindings(ctx context.Context, item *SysDictItem, roleIDs []uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(item).Error; err != nil {
			return err
		}
		return replaceTicketDictRoleBindings(tx, item.DictKey, item.Value, roleIDs)
	})
}

func (r *ticketDictRepository) UpdateItem(ctx context.Context, id int, updates map[string]any) error {
	if id <= 0 {
		return errors.New("字典项ID不能为空")
	}
	return r.db.WithContext(ctx).
		Model(&SysDictItem{}).
		Where("id = ?", id).
		Updates(updates).Error
}

func (r *ticketDictRepository) UpdateItemWithRoleBindings(ctx context.Context, id int, updates map[string]any, dictKey, value string, roleIDs []uint) error {
	if id <= 0 {
		return errors.New("字典项ID不能为空")
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&SysDictItem{}).
			Where("id = ?", id).
			Updates(updates).Error; err != nil {
			return err
		}
		return replaceTicketDictRoleBindings(tx, dictKey, value, roleIDs)
	})
}

func (r *ticketDictRepository) SetItemEnable(ctx context.Context, id int, enable int, operatorID uint) error {
	return r.UpdateItem(ctx, id, map[string]any{
		"enable":   enable,
		"operator": int(operatorID),
	})
}

func (r *ticketDictRepository) SetItemEnableWithChildren(ctx context.Context, id int, enable int, childDictKey, childGroup string, operatorID uint) error {
	childDictKey = strings.TrimSpace(childDictKey)
	childGroup = strings.TrimSpace(childGroup)
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{
			"enable":   enable,
			"operator": int(operatorID),
		}
		if err := tx.Model(&SysDictItem{}).
			Where("id = ?", id).
			Updates(updates).Error; err != nil {
			return err
		}
		if childDictKey == "" || childGroup == "" {
			return nil
		}
		return tx.Model(&SysDictItem{}).
			Where("dict_key = ?", childDictKey).
			Where("`group` = ?", childGroup).
			Where("enable <> ?", enable).
			Updates(updates).Error
	})
}

func (r *ticketDictRepository) ReorderItems(ctx context.Context, dictKey, group string, ids []int, operatorID uint) error {
	if len(ids) == 0 {
		return errors.New("排序ID不能为空")
	}
	seen := make(map[int]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return errors.New("排序ID不能为空")
		}
		if _, ok := seen[id]; ok {
			return errors.New("排序ID不能重复")
		}
		seen[id] = struct{}{}
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var items []SysDictItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("dict_key = ?", dictKey).
			Where("`group` = ?", group).
			Order("id ASC").
			Find(&items).Error; err != nil {
			return err
		}
		if len(items) != len(ids) {
			return fmt.Errorf("排序ID必须完整提交当前层级全部字典项")
		}

		scopeIDs := make(map[int]struct{}, len(items))
		for _, item := range items {
			scopeIDs[item.ID] = struct{}{}
		}
		for _, id := range ids {
			if _, ok := scopeIDs[id]; !ok {
				return fmt.Errorf("排序ID不属于当前层级: %d", id)
			}
		}

		for index, id := range ids {
			if err := tx.Model(&SysDictItem{}).
				Where("id = ?", id).
				Updates(map[string]any{
					"sorts":    index + 1,
					"operator": int(operatorID),
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *ticketDictRepository) ReorderItemsAcrossGroups(ctx context.Context, dictKey string, ids []int, operatorID uint) error {
	if len(ids) == 0 {
		return errors.New("排序ID不能为空")
	}
	seen := make(map[int]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return errors.New("排序ID不能为空")
		}
		if _, ok := seen[id]; ok {
			return errors.New("排序ID不能重复")
		}
		seen[id] = struct{}{}
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var items []SysDictItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("dict_key = ?", dictKey).
			Order("id ASC").
			Find(&items).Error; err != nil {
			return err
		}
		if len(items) != len(ids) {
			return fmt.Errorf("排序ID必须完整提交当前字典全部字典项")
		}

		scopeIDs := make(map[int]struct{}, len(items))
		for _, item := range items {
			scopeIDs[item.ID] = struct{}{}
		}
		for _, id := range ids {
			if _, ok := scopeIDs[id]; !ok {
				return fmt.Errorf("排序ID不属于当前字典: %d", id)
			}
		}

		for index, id := range ids {
			if err := tx.Model(&SysDictItem{}).
				Where("id = ?", id).
				Updates(map[string]any{
					"sorts":    index + 1,
					"operator": int(operatorID),
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *ticketDictRepository) ListRoleIDsByDictValue(ctx context.Context, dictKey, value string) ([]uint, error) {
	var bindings []TicketDictRoleBinding
	err := r.db.WithContext(ctx).
		Where("dict_key = ?", dictKey).
		Where("dict_value = ?", value).
		Order("role_id ASC").
		Find(&bindings).Error
	if err != nil {
		return nil, err
	}

	roleIDs := make([]uint, 0, len(bindings))
	for _, binding := range bindings {
		roleIDs = append(roleIDs, binding.RoleID)
	}
	return roleIDs, nil
}

func (r *ticketDictRepository) ReplaceRoleBindings(ctx context.Context, dictKey, value string, roleIDs []uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return replaceTicketDictRoleBindings(tx, dictKey, value, roleIDs)
	})
}

func replaceTicketDictRoleBindings(db *gorm.DB, dictKey, value string, roleIDs []uint) error {
	roleIDs = compactUintIDs(roleIDs)
	if err := db.Where("dict_key = ?", dictKey).
		Where("dict_value = ?", value).
		Delete(&TicketDictRoleBinding{}).Error; err != nil {
		return err
	}
	if len(roleIDs) == 0 {
		return nil
	}

	bindings := make([]TicketDictRoleBinding, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		bindings = append(bindings, TicketDictRoleBinding{
			DictKey:   dictKey,
			DictValue: value,
			RoleID:    roleID,
		})
	}
	return db.Create(&bindings).Error
}

func compactUintIDs(ids []uint) []uint {
	result := make([]uint, 0, len(ids))
	seen := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}
