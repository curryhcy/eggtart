package dto

type TicketDictKind string

const (
	TicketDictKindCategory        TicketDictKind = "category"
	TicketDictKindComplaintSource TicketDictKind = "complaint_source"
)

type TicketDictListReq struct {
	Type    TicketDictKind `form:"type" binding:"required,oneof=category complaint_source"`
	Keyword string         `form:"keyword"`
	Status  *int           `form:"status" binding:"omitempty,oneof=0 1"`
}

type TicketDictCategoryItem struct {
	ID          int      `json:"id"`
	Level       int      `json:"level"`
	ParentValue string   `json:"parentValue,omitempty"`
	ParentLabel string   `json:"parentLabel,omitempty"`
	Value       string   `json:"value"`
	Label       string   `json:"label"`
	Sort        int      `json:"sort"`
	Enable      int      `json:"enable"`
	RoleIDs     []uint   `json:"roleIds,omitempty"`
	RoleNames   []string `json:"roleNames,omitempty"`
}

type TicketDictComplaintSourceItem struct {
	ID         int    `json:"id"`
	Value      string `json:"value"`
	Label      string `json:"label"`
	Group      string `json:"group"`
	GroupLabel string `json:"groupLabel"`
	Sort       int    `json:"sort"`
	Enable     int    `json:"enable"`
}

type TicketDictListResp struct {
	Type             TicketDictKind                  `json:"type"`
	Categories       []TicketDictCategoryItem        `json:"categories,omitempty"`
	ComplaintSources []TicketDictComplaintSourceItem `json:"complaintSources,omitempty"`
}

type TicketDictCategoryCreateReq struct {
	Level       int    `json:"level" binding:"required,oneof=1 2"`
	ParentValue string `json:"parentValue"`
	Label       string `json:"label" binding:"required"`
	RoleIDs     []uint `json:"roleIds"`
}

type TicketDictCategoryUpdateReq struct {
	ID      int     `json:"id" binding:"required"`
	Label   string  `json:"label" binding:"required"`
	RoleIDs *[]uint `json:"roleIds"`
}

type TicketDictStatusReq struct {
	ID     int  `json:"id" binding:"required"`
	Enable *int `json:"enable" binding:"required,oneof=0 1"`
}

type TicketDictReorderReq struct {
	ParentValue string `json:"parentValue"`
	IDs         []int  `json:"ids" binding:"required,min=1"`
}

type TicketDictComplaintSourceCreateReq struct {
	Label     string `json:"label" binding:"required"`
	Category1 string `json:"category1"`
}

type TicketDictComplaintSourceUpdateReq struct {
	ID        int     `json:"id" binding:"required"`
	Label     string  `json:"label" binding:"required"`
	Category1 *string `json:"category1"`
}

type TicketDictFormOptionsReq struct {
	Category1       string `form:"category1"`
	Category2       string `form:"category2"`
	ComplaintSource string `form:"complaintSource"`
}

type TicketDictOption struct {
	Value       string             `json:"value"`
	Label       string             `json:"label"`
	Disabled    bool               `json:"disabled,omitempty"`
	CurrentOnly bool               `json:"currentOnly,omitempty"`
	Reason      string             `json:"reason,omitempty"`
	Children    []TicketDictOption `json:"children,omitempty"`
}

type TicketDictCurrentLabels struct {
	Category1       *TicketDictOption `json:"category1,omitempty"`
	Category2       *TicketDictOption `json:"category2,omitempty"`
	ComplaintSource *TicketDictOption `json:"complaintSource,omitempty"`
}

type TicketDictFormOptionsResp struct {
	Categories       []TicketDictOption      `json:"categories"`
	ComplaintSources []TicketDictOption      `json:"complaintSources"`
	CurrentLabels    TicketDictCurrentLabels `json:"currentLabels"`
}

type TicketDictFilterOption struct {
	Value    string                   `json:"value"`
	Label    string                   `json:"label"`
	Enable   int                      `json:"enable"`
	Children []TicketDictFilterOption `json:"children,omitempty"`
}

type TicketDictFilterOptionsResp struct {
	Categories       []TicketDictFilterOption `json:"categories"`
	ComplaintSources []TicketDictFilterOption `json:"complaintSources"`
}
