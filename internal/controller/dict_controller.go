package controller

import (
	"net/http"
	"strconv"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/errno"

	"github.com/gin-gonic/gin"
)

// DictController 字典控制器
type DictController struct {
	dictRepo dao.DictRepository
}

// NewDictController 创建字典控制器
func NewDictController() *DictController {
	return &DictController{
		dictRepo: dao.NewDictRepository(database.GetDB()),
	}
}

// TypeList 获取字典类型列表
func (c *DictController) TypeList(ctx *gin.Context) {
	dicts, err := c.dictRepo.ListTypes(ctx)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	list := make([]dto.DictTypeItem, 0, len(dicts))
	for _, dict := range dicts {
		list = append(list, dto.DictTypeItem{
			DictKey:  dict.DictKey,
			DictName: dict.Name,
		})
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.DictTypeListResp{List: list}))
}

// Data 获取字典数据
func (c *DictController) Data(ctx *gin.Context) {
	var req dto.DictDataReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	items, err := c.dictRepo.ListByDictKeyAndGroup(ctx, req.DictKey, req.Group)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	list := make([]dto.DictDataItem, 0, len(items))
	for _, item := range items {
		list = append(list, dto.DictDataItem{
			Value: item.Value,
			Label: item.Label,
			Sort:  item.Sort,
		})
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.DictDataResp{List: list}))
}

// Cascade 获取级联字典
func (c *DictController) Cascade(ctx *gin.Context) {
	var req dto.DictCascadeReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	// 获取父级数据
	parentItems, err := c.dictRepo.ListByDictKey(ctx, req.ParentKey)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	list := make([]dto.DictCascadeItem, 0, len(parentItems))
	for _, parent := range parentItems {
		// 获取子级数据
		childItems, err := c.dictRepo.ListByDictKeyAndGroup(ctx, req.ChildKey, parent.Value)
		if err != nil {
			continue
		}

		children := make([]dto.DictDataItem, 0, len(childItems))
		for _, child := range childItems {
			children = append(children, dto.DictDataItem{
				Value: child.Value,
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
			Value:    parent.Value,
			Label:    parent.Label,
			Children: children,
		})
	}

	// 按sort排序
	for i := 0; i < len(list); i++ {
		for j := i + 1; j < len(list); j++ {
			pi, _ := strconv.Atoi(parentItems[i].Value)
			pj, _ := strconv.Atoi(parentItems[j].Value)
			if pi > pj {
				list[i], list[j] = list[j], list[i]
			}
		}
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.DictCascadeResp{List: list}))
}
