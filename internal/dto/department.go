package dto

import "eggtart-backend/internal/model"

type DepartmentResponse struct {
	model.Department
	Children []DepartmentResponse `json:"children,omitempty"`
}
