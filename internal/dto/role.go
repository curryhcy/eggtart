package dto

type CreateRoleRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Code        string `json:"code"`
	Status      int    `json:"status"`
	Permissions []uint `json:"permissions"`
}
type UpdateRoleRequest struct {
	ID          int    `json:"id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Code        string `json:"code"`
	Status      int    `json:"status"`
	Permissions []uint `json:"permissions"`
}

type RoleResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Code        string `json:"code"`
	Status      int    `json:"status"`
	Permissions []uint `json:"permissions"`
}
