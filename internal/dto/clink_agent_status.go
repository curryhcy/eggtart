package dto

type ClinkAgentStatusQuery struct {
	Qnos               []string `json:"qnos"`
	Cnos               []string `json:"cnos"`
	AgentStatus        []string `json:"agentStatus"`
	AgentStatusDetails []string `json:"agentStatusDetails"`
	PauseTypes         []int    `json:"pauseTypes"`
	Departments        []int    `json:"departments"`
	PageNum            *int     `json:"pageNum"`
	PageSize           *int     `json:"pageSize"`
	Offset             *int     `json:"-"`
	Limit              *int     `json:"-"`
}
