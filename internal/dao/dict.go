package dao

import (
	"context"
	"strings"

	"gorm.io/gorm"
)

// SysDict 系统字典表
type SysDict struct {
	ID       int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name     string `json:"name" gorm:"type:varchar(128);not null"`
	DictKey  string `json:"dict_key" gorm:"type:varchar(128);not null;index:idx_dict_key"`
	DataType string `json:"data_type" gorm:"type:varchar(255);not null"`
	Status   int    `json:"status" gorm:"type:tinyint"`
	Operator int64  `json:"operator" gorm:"default:0"`
}

// TableName 指定表名
func (SysDict) TableName() string {
	return "sys_dict"
}

// SysDictItem 系统字典项表
type SysDictItem struct {
	ID       int    `json:"id" gorm:"primaryKey;autoIncrement"`
	DictKey  string `json:"dict_key" gorm:"type:varchar(64);not null;index:idx_dict_key"`
	Label    string `json:"label" gorm:"type:varchar(128);not null"`
	Value    string `json:"value" gorm:"type:varchar(255);not null"`
	Group    string `json:"group" gorm:"column:group;type:varchar(128);not null;default:''"`
	Sort     int    `json:"sorts" gorm:"column:sorts;not null;default:0"`
	Operator int    `json:"operator" gorm:"default:0"`
	Enable   int    `json:"enable" gorm:"default:1"`
}

// TableName 指定表名
func (SysDictItem) TableName() string {
	return "sys_dict_items"
}

// DictRepository 字典数据访问接口
type DictRepository interface {
	ListTypes(ctx context.Context) ([]*SysDict, error)
	GetDictType(ctx context.Context, dictKey string) (*SysDict, error)
	ListByDictKey(ctx context.Context, dictKey string) ([]*SysDictItem, error)
	ListByDictKeyAndGroup(ctx context.Context, dictKey, group string) ([]*SysDictItem, error)
	ListAllByDictKey(ctx context.Context, dictKey string) ([]*SysDictItem, error)
	ListAllByDictKeyAndGroup(ctx context.Context, dictKey, group string) ([]*SysDictItem, error)
	FindByDictKeyValues(ctx context.Context, dictKey string, values []string) ([]*SysDictItem, error)
	ExistsEnabledValue(ctx context.Context, dictKey, value string) (bool, error)
}

// dictRepository 字典数据访问实现
type dictRepository struct {
	db *gorm.DB
}

// NewDictRepository 创建字典数据访问实例
func NewDictRepository(db *gorm.DB) DictRepository {
	return &dictRepository{db: db}
}

// ListTypes 查询字典类型列表
func (r *dictRepository) ListTypes(ctx context.Context) ([]*SysDict, error) {
	var dicts []*SysDict
	err := r.db.WithContext(ctx).
		Where("status = ?", 1).
		Find(&dicts).Error
	if err != nil {
		return nil, err
	}
	return dicts, nil
}

// GetDictType 根据字典key获取字典类型信息
func (r *dictRepository) GetDictType(ctx context.Context, dictKey string) (*SysDict, error) {
	var dict SysDict
	err := r.db.WithContext(ctx).
		Where("dict_key = ?", dictKey).
		Where("status = ?", 1).
		First(&dict).Error
	if err != nil {
		return nil, err
	}
	return &dict, nil
}

// ListByDictKey 根据字典类型查询字典项
func (r *dictRepository) ListByDictKey(ctx context.Context, dictKey string) ([]*SysDictItem, error) {
	var items []*SysDictItem
	err := r.db.WithContext(ctx).
		Where("dict_key = ?", dictKey).
		Where("enable = ?", 1).
		Order("sorts ASC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// ListByDictKeyAndGroup 根据字典类型和分组查询字典项
func (r *dictRepository) ListByDictKeyAndGroup(ctx context.Context, dictKey, group string) ([]*SysDictItem, error) {
	var items []*SysDictItem
	db := r.db.WithContext(ctx).
		Where("dict_key = ?", dictKey).
		Where("enable = ?", 1)

	if group != "" {
		db = db.Where("`group` = ?", group)
	}

	err := db.Order("sorts ASC").Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// ListAllByDictKey 根据字典类型查询全部字典项，包含禁用项
func (r *dictRepository) ListAllByDictKey(ctx context.Context, dictKey string) ([]*SysDictItem, error) {
	var items []*SysDictItem
	err := r.db.WithContext(ctx).
		Where("dict_key = ?", dictKey).
		Order("sorts ASC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// ListAllByDictKeyAndGroup 根据字典类型和分组查询全部字典项，包含禁用项
func (r *dictRepository) ListAllByDictKeyAndGroup(ctx context.Context, dictKey, group string) ([]*SysDictItem, error) {
	var items []*SysDictItem
	db := r.db.WithContext(ctx).
		Where("dict_key = ?", dictKey)

	if group != "" {
		db = db.Where("`group` = ?", group)
	}

	err := db.Order("sorts ASC").Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// FindByDictKeyValues 根据字典类型和 value 列表查询字典项
func (r *dictRepository) FindByDictKeyValues(ctx context.Context, dictKey string, values []string) ([]*SysDictItem, error) {
	values = compactStrings(values)
	if len(values) == 0 {
		return []*SysDictItem{}, nil
	}

	var items []*SysDictItem
	err := r.db.WithContext(ctx).
		Where("dict_key = ?", dictKey).
		Where("value IN ?", values).
		Order("sorts ASC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// ExistsEnabledValue 判断启用的字典项中是否存在指定 value
func (r *dictRepository) ExistsEnabledValue(ctx context.Context, dictKey, value string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&SysDictItem{}).
		Where("dict_key = ?", dictKey).
		Where("value = ?", value).
		Where("enable = ?", 1).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func compactStrings(values []string) []string {
	result := make([]string, 0, len(values))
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
		result = append(result, value)
	}
	return result
}
