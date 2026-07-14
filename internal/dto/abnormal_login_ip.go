package dto

type AbnormalLoginIPListReq struct {
	Page         int  `form:"page" binding:"omitempty,min=1"`
	PageSize     int  `form:"pageSize" binding:"omitempty,min=1,max=100"`
	DepartmentID uint `form:"departmentId" binding:"omitempty,min=1"`
}

type AbnormalLoginIPItem struct {
	ID                uint64   `json:"id"`
	UserID            uint     `json:"userId"`
	Username          string   `json:"username"`
	AgentName         string   `json:"agentName"`
	DepartmentID      uint     `json:"departmentId"`
	DepartmentName    string   `json:"departmentName"`
	IPAddress         string   `json:"ipAddress"`
	IPAddressLocation string   `json:"ipAddressLocation"`
	RoleNames         []string `json:"roleNames"`
	LoginAt           string   `json:"loginAt"`
}
