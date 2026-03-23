package dto

// DictTypeListResp 字典类型列表响应
type DictTypeListResp struct {
	List []DictTypeItem `json:"list"`
}

// DictTypeItem 字典类型项
type DictTypeItem struct {
	DictKey  string `json:"dictKey"`
	DictName string `json:"dictName"`
}

// DictDataReq 字典数据请求
type DictDataReq struct {
	DictKey string `form:"dictKey" binding:"required"`
	Group   string `form:"group"`
}

// DictDataResp 字典数据响应
type DictDataResp struct {
	List []DictDataItem `json:"list"`
}

// DictDataItem 字典数据项
type DictDataItem struct {
	Value interface{} `json:"value"`
	Label string      `json:"label"`
	Sort  int         `json:"sort"`
}

// DictCascadeReq 级联字典请求
type DictCascadeReq struct {
	ParentKey string `form:"parentKey" binding:"required"`
	ChildKey  string `form:"childKey" binding:"required"`
}

// DictCascadeResp 级联字典响应
type DictCascadeResp struct {
	List []DictCascadeItem `json:"list"`
}

// DictCascadeItem 级联字典项
type DictCascadeItem struct {
	Value    interface{}    `json:"value"`
	Label    string         `json:"label"`
	Sort     int            `json:"sort"`
	Children []DictDataItem `json:"children"`
}
