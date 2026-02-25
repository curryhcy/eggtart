package dto

type UserRequest struct {
	PageReq PageReq `json:",inline"`
	Name    string  `form:"name" json:"name"`
	Email   string  `form:"email" json:"email"`
}

type UserCreateRequest struct {
	Username     string   `json:"username" binding:"required"`
	Password     string   `json:"password"`
	Phone        string   `json:"phone" binding:"required"`
	Nickname     string   `json:"nickname" binding:"required"`
	Email        string   `json:"email" binding:"required,email"`
	DepartmentID uint     `json:"department_Id" binding:"required"`
	Status       int      `json:"status" binding:"required,oneof=0 1"`
	RoleIDs      []uint   `json:"role_Ids" binding:"required,dive,gt=0"`
	SyncToTi     bool     `json:"sync_to_ti"`            // 是否同步到天润系统
	Qnos         []string `gorm:"type:json" json:"qnos"` // 设置员工组
}

type UserListItem struct {
	ID           uint     `json:"id"`
	Username     string   `json:"username"`
	Nickname     string   `json:"nickname"`
	Email        string   `json:"email"`
	Phone        string   `json:"phone"`
	DepartmentID uint     `json:"department_id"`
	Status       int      `json:"status"`
	RoleIDs      []uint   `json:"role_ids"`
	Qnos         []string `gorm:"type:json" json:"qnos"` // 设置员工组

}

type UserUpdateRequest struct {
	ID                uint `json:"id" binding:"required"`
	UserCreateRequest `json:",inline"`
}
