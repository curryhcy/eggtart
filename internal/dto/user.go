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
	Name          string  `form:"name" json:"name"`
	Nickname      string  `form:"nickname" json:"nickname"`
	Email         string  `form:"email" json:"email"`
	DepartmentID  uint    `form:"department_id" json:"department_id"`
	DepartmentIDs []uint  `form:"-" json:"-"`
}

type UserCreateRequest struct {
	Username          string   `json:"username" binding:"required"`
	Password          string   `json:"password"`
	Phone             string   `json:"phone" binding:"required"`
	Nickname          string   `json:"nickname" binding:"required"`
	Email             string   `json:"email" binding:"required,email"`
	DepartmentID      uint     `json:"department_Id" binding:"required"`
	Status            BoolInt  `json:"status" binding:"required"`
	RoleIDs           []uint   `json:"role_Ids" binding:"required,dive,gt=0"`
	SyncToTi          bool     `json:"sync_to_ti"`            // 是否同步到天润系统
	Qnos              []string `gorm:"type:json" json:"qnos"` // 设置员工组
	AcceptOrderSwitch BoolInt  `json:"accept_order_switch"`   // 接单开关 0=关闭 1=开启
}

// UserUpdateRequest 用于更新用户：ID 必填，其他字段为可选
type UserUpdateRequest struct {
	ID                uint     `json:"id" binding:"required"`
	Username          string   `json:"username"`
	Password          string   `json:"password"`
	Phone             string   `json:"phone"`
	Nickname          string   `json:"nickname"`
	Email             string   `json:"email"`
	DepartmentID      uint     `json:"department_id"`
	Status            BoolInt  `json:"status"`
	RoleIDs           []uint   `json:"role_ids"`
	SyncToTi          *bool    `json:"sync_to_ti"` // 可选，指示是否同步到TI
	Qnos              []string `json:"qnos"`
	AcceptOrderSwitch BoolInt  `json:"accept_order_switch"` // 接单开关 0=关闭 1=开启
}

type UserListItem struct {
	ID                uint     `json:"id"`
	Username          string   `json:"username"`
	Nickname          string   `json:"nickname"`
	Email             string   `json:"email"`
	Cno               string   `json:"cno"`
	Phone             string   `json:"phone"`
	DepartmentID      uint     `json:"department_id"`
	Status            int      `json:"status"`
	RoleIDs           []uint   `json:"role_ids"`
	Qnos              []string `gorm:"type:json" json:"qnos"` // 设置员工组
	AcceptOrderSwitch int      `json:"accept_order_switch"`   // 接单开关 0=关闭 1=开启
}

type UserSimpleItem struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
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
	Role    string `form:"role" json:"role"`       // 角色筛选
}

// UserSearchItem 用户搜索响应项
type UserSearchItem struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Phone    string `json:"phone"`
}
