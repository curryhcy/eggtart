package dto

// DepartmentLoginIPRequest creates or replaces a department's login IP list.
type DepartmentLoginIPRequest struct {
	IPList string `json:"ip_list"`
}

// DepartmentLoginIPResponse is the public department login IP configuration.
type DepartmentLoginIPResponse struct {
	DepartmentID uint   `json:"department_id"`
	IPList       string `json:"ip_list"`
}
