package dto

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type BoolInt int

func (b *BoolInt) UnmarshalJSON(data []byte) error {
	var vb bool
	if err := json.Unmarshal(data, &vb); err == nil {
		if vb {
			*b = BoolInt(1)
		} else {
			*b = BoolInt(0)
		}
		return nil
	}

	// try int
	var vi int
	if err := json.Unmarshal(data, &vi); err == nil {
		*b = BoolInt(vi)
		return nil
	}

	var vs string
	if err := json.Unmarshal(data, &vs); err == nil {
		if vs == "true" {
			*b = BoolInt(1)
			return nil
		}
		if vs == "false" {
			*b = BoolInt(0)
			return nil
		}
		if i, err := strconv.Atoi(vs); err == nil {
			*b = BoolInt(i)
			return nil
		}
	}

	return fmt.Errorf("invalid BoolInt value: %s", string(data))
}

// MarshalJSON to produce numeric JSON
func (b BoolInt) MarshalJSON() ([]byte, error) {
	v, err := json.Marshal(int(b))
	if err != nil {
		return nil, fmt.Errorf("marshal BoolInt: %w", err)
	}
	return v, nil
}

type UserRequest struct {
	PageReq       PageReq `json:",inline"`
	UserID        uint    `form:"user_id" json:"user_id"`
	Name          string  `form:"name" json:"name"`
	Nickname      string  `form:"nickname" json:"nickname"`
	Email         string  `form:"email" json:"email"`
	SeatLevel     string  `form:"seat_level" json:"seat_level"`
	DepartmentID  uint    `form:"department_id" json:"department_id"`
	DepartmentIDs []uint  `form:"-" json:"-"`
	UserIDCard    string  `form:"user_id_card" json:"user_id_card"`
}

type UserCreateRequest struct {
	Username          string   `json:"username" binding:"required"`
	Password          string   `json:"password"`
	Phone             string   `json:"phone" binding:"required"`
	UserIDCard        string   `json:"user_id_card"`
	Nickname          string   `json:"nickname" binding:"required"`
	Email             string   `json:"email" binding:"required,email"`
	DepartmentID      uint     `json:"department_Id" binding:"required"`
	Status            BoolInt  `json:"status" binding:"required"`
	RoleIDs           []uint   `json:"role_Ids" binding:"required,dive,gt=0"`
	SyncToTi          bool     `json:"sync_to_ti"`            // 是否同步到天润系统
	Qnos              []string `gorm:"type:json" json:"qnos"` // 设置员工组
	AcceptOrderSwitch BoolInt  `json:"accept_order_switch"`   // 接单开关 0=关闭 1=开启
	SyncToMilkTea     bool     `json:"sync_to_milk_tea"`      // 是否同步到奶茶 management-be-go
	KefuLevel         int      `json:"kefu_level"`            // 奶茶客服级别（同步奶茶时使用）
}

// UserUpdateRequest 用于更新用户：ID 必填，其他字段为可选
type UserUpdateRequest struct {
	ID                uint     `json:"id" binding:"required"`
	Username          string   `json:"username"`
	Password          string   `json:"password"`
	Phone             string   `json:"phone"`
	UserIDCard        string   `json:"user_id_card"`
	Nickname          string   `json:"nickname"`
	Email             string   `json:"email"`
	DepartmentID      uint     `json:"department_id"`
	SeatLevel         string   `json:"seat_level"`
	Status            BoolInt  `json:"status"`
	RoleIDs           []uint   `json:"role_ids"`
	SyncToTi          *bool    `json:"sync_to_ti"` // 可选，指示是否同步到TI
	Qnos              []string `json:"qnos"`
	AcceptOrderSwitch BoolInt  `json:"accept_order_switch"` // 接单开关 0=关闭 1=开启
	SyncToMilkTea     *bool    `json:"sync_to_milk_tea"`    // 是否同步到奶茶（可选）
	KefuLevel         *int     `json:"kefu_level"`          // 奶茶客服级别（可选）
}

type UserListItem struct {
	ID                uint     `json:"id"`
	Username          string   `json:"username"`
	Nickname          string   `json:"nickname"`
	Email             string   `json:"email"`
	Cno               string   `json:"cno"`
	Phone             string   `json:"phone"`
	UserIDCard        string   `json:"user_id_card"`
	SeatLevel         string   `json:"seat_level"`
	DepartmentID      uint     `json:"department_id"`
	Status            int      `json:"status"`
	RoleIDs           []uint   `json:"role_ids"`
	Qnos              []string `gorm:"type:json" json:"qnos"` // 设置员工组
	AcceptOrderSwitch int      `json:"accept_order_switch"`   // 接单开关 0=关闭 1=开启
	SyncToMilkTea     bool     `json:"sync_to_milk_tea"`      // 是否已同步奶茶
	KefuLevel         int      `json:"kefu_level"`            // 奶茶客服级别
	IsTeamLeader      int      `json:"is_team_leader"`        // 是否为班组长 0=否 1=是
}

type UserSimpleItem struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type UserGroupByQnoItem struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
}

type UserGroupByQnoGroup struct {
	Qno   string               `json:"qno"`
	Label string               `json:"label"`
	Users []UserGroupByQnoItem `json:"users"`
}

type UserGroupByQnoResp struct {
	List []UserGroupByQnoGroup `json:"list"`
}

type UserGroupByDepartmentRequest struct {
	DepartmentIDs []uint `json:"departmentIds"`
	CurrentUserID uint   `json:"-"`
}

type UserGroupByDepartmentItem struct {
	ID       uint   `json:"id"`
	Cno      string `json:"cno"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
}

type UserGroupByDepartmentGroup struct {
	DepartmentID   uint                        `json:"departmentId"`
	DepartmentName string                      `json:"departmentName"`
	Users          []UserGroupByDepartmentItem `json:"users"`
}

type UserGroupByDepartmentResp struct {
	List []UserGroupByDepartmentGroup `json:"list"`
}

type UserByDepartmentResp struct {
	List []UserGroupByDepartmentItem `json:"list"`
}

type UserResetPasswordResponse struct {
	UserID        uint   `json:"userId"`
	Phone         string `json:"phone"`
	PlainPassword string `json:"plainPassword"`
	SMSContent    string `json:"smsContent"`
	SendStatus    string `json:"sendStatus"`
	SendError     string `json:"sendError,omitempty"`
}

// UserSearchReq 用户搜索请求（用于工单分配下拉）
type UserSearchReq struct {
	PageReq
	Keyword string `form:"keyword" json:"keyword"` // 搜索关键词（用户名/姓名）
	Role    string `form:"role" json:"role"`       // 不传默认二线客服，all=全部，其他值按角色编码筛选
}

// UserSearchItem 用户搜索响应项
type UserSearchItem struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Phone    string `json:"phone"`
}

// SeatSearchReq 搜索坐席请求
type SeatSearchReq struct {
	PageReq
	Name          string `form:"name"`            // 姓名（模糊匹配昵称）
	DepartmentIDs []uint `form:"departmentIds[]"` // 部门ID数组（含子部门），支持多选
	Role          string `form:"role"`            // 不传默认二线客服，all=全部，其他值按角色编码筛选
}

// SeatSearchItem 搜索坐席响应项
type SeatSearchItem struct {
	ID                    uint   `json:"id"`
	Nickname              string `json:"nickname"`              // 姓名
	UnfinishedTicketCount int64  `json:"unfinishedTicketCount"` // 未完结工单数
}

// UserBatchImportItem 批量导入单行数据
type UserBatchImportItem struct {
	RowNum        int    // 行号
	Username      string // 用户名
	Nickname      string // 姓名
	Email         string // 邮箱
	Phone         string // 手机号
	Department    string // 部门名称
	Roles         string // 角色名称(多个用逗号)
	Status        string // 状态
	SyncToTi      string // 同步天润
	Qnos          string // 员工组Qnos
	SyncToMilkTea string // 同步奶茶
	KefuLevel     string // 客服级别
	FailedReason  string // 失败原因
	UserIDCard    string // 身份证号（可选）
}

// UserBatchImportResponse 批量导入响应
type UserBatchImportResponse struct {
	Total   int    `json:"total"`    // 总行数
	Success int    `json:"success"`  // 成功数
	Failed  int    `json:"failed"`   // 失败数
	FileURL string `json:"file_url"` // 失败详情 Excel 下载地址(有失败时返回)
}

type UserSeatLevelImportFailedItem struct {
	RowNum       int    `json:"row_num"`
	Username     string `json:"username"`
	FailedReason string `json:"failed_reason"`
}

type UserSeatLevelImportResponse struct {
	Total      int                             `json:"total"`
	Success    int                             `json:"success"`
	Failed     int                             `json:"failed"`
	FailedList []UserSeatLevelImportFailedItem `json:"failed_list,omitempty"`
}
