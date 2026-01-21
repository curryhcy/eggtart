package dto

import "lighthouse-backend/internal/model"

type DepartmentResponse struct {
	model.Department
	Children []DepartmentResponse `json:"children,omitempty"`
}
