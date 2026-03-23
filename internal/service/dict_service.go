package service

import (
	"context"
	"strconv"
	"sync"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/pkg/database"
)

// DictService 字典服务接口
type DictService interface {
	ListTypes(ctx context.Context) (*dto.DictTypeListResp, error)
	GetDictData(ctx context.Context, dictKey, group string) (*dto.DictDataResp, error)
	GetCascadeData(ctx context.Context, parentKey, childKey string) (*dto.DictCascadeResp, error)
}

// dictService 字典服务实现
type dictService struct {
	dictRepo dao.DictRepository
	once     sync.Once
}

var (
	dictServiceInstance DictService
	dictServiceOnce     sync.Once
)

// GetDictService 获取字典服务实例
func GetDictService() DictService {
	dictServiceOnce.Do(func() {
		dictServiceInstance = &dictService{}
	})
	return dictServiceInstance
}

// initRepos 初始化仓库
func (s *dictService) initRepos() {
	s.once.Do(func() {
		db := database.GetDB()
		s.dictRepo = dao.NewDictRepository(db)
	})
}

// convertDictValue 根据data_type转换字典value
func (s *dictService) convertDictValue(value, dataType string) interface{} {
	switch dataType {
	case "int", "integer", "number":
		// 尝试转换为整数
		if iv, err := strconv.Atoi(value); err == nil {
			return iv
		}
		// 转换失败返回原值
		return value
	case "bool", "boolean":
		// 尝试转换为布尔值
		if bv, err := strconv.ParseBool(value); err == nil {
			return bv
		}
		return value
	default:
		// 默认返回字符串
		return value
	}
}

// ListTypes 获取字典类型列表
func (s *dictService) ListTypes(ctx context.Context) (*dto.DictTypeListResp, error) {
	s.initRepos()

	dicts, err := s.dictRepo.ListTypes(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]dto.DictTypeItem, 0, len(dicts))
	for _, dict := range dicts {
		list = append(list, dto.DictTypeItem{
			DictKey:  dict.DictKey,
			DictName: dict.Name,
		})
	}

	return &dto.DictTypeListResp{List: list}, nil
}

// GetDictData 获取字典数据
func (s *dictService) GetDictData(ctx context.Context, dictKey, group string) (*dto.DictDataResp, error) {
	s.initRepos()

	// 获取字典类型信息（用于data_type判断）
	dictType, err := s.dictRepo.GetDictType(ctx, dictKey)
	if err != nil {
		return nil, err
	}

	items, err := s.dictRepo.ListByDictKeyAndGroup(ctx, dictKey, group)
	if err != nil {
		return nil, err
	}

	list := make([]dto.DictDataItem, 0, len(items))
	for _, item := range items {
		list = append(list, dto.DictDataItem{
			Value: s.convertDictValue(item.Value, dictType.DataType),
			Label: item.Label,
			Sort:  item.Sort,
		})
	}

	return &dto.DictDataResp{List: list}, nil
}

// GetCascadeData 获取级联字典数据
func (s *dictService) GetCascadeData(ctx context.Context, parentKey, childKey string) (*dto.DictCascadeResp, error) {
	s.initRepos()

	// 获取父级和子级字典类型信息
	parentDictType, err := s.dictRepo.GetDictType(ctx, parentKey)
	if err != nil {
		return nil, err
	}
	childDictType, err := s.dictRepo.GetDictType(ctx, childKey)
	if err != nil {
		return nil, err
	}

	// 获取父级数据
	parentItems, err := s.dictRepo.ListByDictKey(ctx, parentKey)
	if err != nil {
		return nil, err
	}

	list := make([]dto.DictCascadeItem, 0, len(parentItems))
	for _, parent := range parentItems {
		// 获取子级数据
		childItems, err := s.dictRepo.ListByDictKeyAndGroup(ctx, childKey, parent.Value)
		if err != nil {
			continue
		}

		children := make([]dto.DictDataItem, 0, len(childItems))
		for _, child := range childItems {
			children = append(children, dto.DictDataItem{
				Value: s.convertDictValue(child.Value, childDictType.DataType),
				Label: child.Label,
				Sort:  child.Sort,
			})
		}

		// 按sort排序
		for i := 0; i < len(children); i++ {
			for j := i + 1; j < len(children); j++ {
				if children[i].Sort > children[j].Sort {
					children[i], children[j] = children[j], children[i]
				}
			}
		}

		list = append(list, dto.DictCascadeItem{
			Value:    s.convertDictValue(parent.Value, parentDictType.DataType),
			Label:    parent.Label,
			Sort:     parent.Sort,
			Children: children,
		})
	}

	// 按sort排序
	for i := 0; i < len(list); i++ {
		for j := i + 1; j < len(list); j++ {
			if list[i].Sort > list[j].Sort {
				list[i], list[j] = list[j], list[i]
			}
		}
	}

	return &dto.DictCascadeResp{List: list}, nil
}
