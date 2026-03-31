package model

import (
	"encoding/json"
	"fmt"
)

func (d *Department) GetBizID() string {
	return fmt.Sprintf("%d", d.ID)
}

func (d *Department) GetBizNo() string {
	return d.Name
}

func (d *Department) GetModule() LogModule {
	return LogModuleDepartment
}

func (d *Department) ToJSON() (string, error) {
	bytes, err := json.Marshal(d)
	if err != nil {
		return "", fmt.Errorf("marshal department: %w", err)
	}
	return string(bytes), nil
}

func (u *User) GetBizID() string {
	return fmt.Sprintf("%d", u.ID)
}

func (u *User) GetBizNo() string {
	return u.Username
}

func (u *User) GetModule() LogModule {
	return LogModuleUser
}

func (u *User) ToJSON() (string, error) {
	bytes, err := json.Marshal(u)
	if err != nil {
		return "", fmt.Errorf("marshal user: %w", err)
	}
	return string(bytes), nil
}

func (r *Role) GetBizID() string {
	return fmt.Sprintf("%d", r.ID)
}

func (r *Role) GetBizNo() string {
	return r.Code
}

func (r *Role) GetModule() LogModule {
	return LogModuleRole
}

func (r *Role) ToJSON() (string, error) {
	bytes, err := json.Marshal(r)
	if err != nil {
		return "", fmt.Errorf("marshal role: %w", err)
	}
	return string(bytes), nil
}

func (p *Permission) GetBizID() string {
	return fmt.Sprintf("%d", p.ID)
}

func (p *Permission) GetBizNo() string {
	return p.Code
}

func (p *Permission) GetModule() LogModule {
	return LogModulePermission
}

func (p *Permission) ToJSON() (string, error) {
	bytes, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("marshal permission: %w", err)
	}
	return string(bytes), nil
}

func (a *AgentProfile) GetBizID() string {
	return fmt.Sprintf("%d", a.ID)
}

func (a *AgentProfile) GetBizNo() string {
	return fmt.Sprintf("%d", a.UserID)
}

func (a *AgentProfile) GetModule() LogModule {
	return LogModuleAgentProfile
}

func (a *AgentProfile) ToJSON() (string, error) {
	bytes, err := json.Marshal(a)
	if err != nil {
		return "", fmt.Errorf("marshal agent profile: %w", err)
	}
	return string(bytes), nil
}

func (m *InternalMessage) GetBizID() string {
	return fmt.Sprintf("%d", m.ID)
}

func (m *InternalMessage) GetBizNo() string {
	return m.MessageID
}

func (m *InternalMessage) GetModule() LogModule {
	return LogModuleInternalMsg
}

func (m *InternalMessage) ToJSON() (string, error) {
	bytes, err := json.Marshal(m)
	if err != nil {
		return "", fmt.Errorf("marshal internal message: %w", err)
	}
	return string(bytes), nil
}

func (t *ServiceSummaryTemplate) GetBizID() string {
	return fmt.Sprintf("%d", t.ID)
}

func (t *ServiceSummaryTemplate) GetBizNo() string {
	return t.TemplateID
}

func (t *ServiceSummaryTemplate) GetModule() LogModule {
	return LogModuleSummaryTmpl
}

func (t *ServiceSummaryTemplate) ToJSON() (string, error) {
	bytes, err := json.Marshal(t)
	if err != nil {
		return "", fmt.Errorf("marshal service summary template: %w", err)
	}
	return string(bytes), nil
}

func (f *ServiceSummaryTemplateField) GetBizID() string {
	return fmt.Sprintf("%d", f.ID)
}

func (f *ServiceSummaryTemplateField) GetBizNo() string {
	return f.FieldID
}

func (f *ServiceSummaryTemplateField) GetModule() LogModule {
	return LogModuleSummaryField
}

func (f *ServiceSummaryTemplateField) ToJSON() (string, error) {
	bytes, err := json.Marshal(f)
	if err != nil {
		return "", fmt.Errorf("marshal service summary template field: %w", err)
	}
	return string(bytes), nil
}
