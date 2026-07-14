package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
)

const (
	abnormalLoginIPDefaultPageSize = 20
	abnormalLoginIPTimeLayout      = "2006-01-02 15:04:05"
)

type AbnormalLoginIPRecord struct {
	UserID            uint
	Username          string
	AgentName         string
	DepartmentID      uint
	DepartmentName    string
	IPAddress         string
	IPAddressLocation string
	RoleNames         []string
	LoginAt           time.Time
}

type AbnormalLoginIPService interface {
	Record(ctx context.Context, input AbnormalLoginIPRecord) error
	List(ctx context.Context, req dto.AbnormalLoginIPListReq) (*dto.PageResp[dto.AbnormalLoginIPItem], error)
}

type abnormalLoginIPService struct {
	repo     dao.AbnormalLoginIPRepository
	readRepo dao.AbnormalLoginIPRepository
}

var (
	abnormalLoginIPServiceOnce     sync.Once
	abnormalLoginIPServiceInstance AbnormalLoginIPService
)

func GetAbnormalLoginIPService() AbnormalLoginIPService {
	abnormalLoginIPServiceOnce.Do(func() {
		abnormalLoginIPServiceInstance = newAbnormalLoginIPService(
			dao.NewAbnormalLoginIPRepository(database.GetDB()),
			dao.NewAbnormalLoginIPRepository(database.GetReadDB()),
		)
	})
	return abnormalLoginIPServiceInstance
}

func newAbnormalLoginIPService(
	repo dao.AbnormalLoginIPRepository,
	readRepo dao.AbnormalLoginIPRepository,
) AbnormalLoginIPService {
	return &abnormalLoginIPService{repo: repo, readRepo: readRepo}
}

func (s *abnormalLoginIPService) Record(ctx context.Context, input AbnormalLoginIPRecord) error {
	roleNames := make([]string, 0, len(input.RoleNames))
	for _, roleName := range input.RoleNames {
		if roleName = strings.TrimSpace(roleName); roleName != "" {
			roleNames = append(roleNames, roleName)
		}
	}
	roleNamesJSON, err := json.Marshal(roleNames)
	if err != nil {
		return fmt.Errorf("序列化角色名称失败: %w", err)
	}
	if input.LoginAt.IsZero() {
		input.LoginAt = time.Now()
	}
	record := &model.AbnormalLoginIP{
		UserID: input.UserID, Username: strings.TrimSpace(input.Username), AgentName: strings.TrimSpace(input.AgentName),
		DepartmentID: input.DepartmentID, DepartmentName: strings.TrimSpace(input.DepartmentName),
		IPAddress: strings.TrimSpace(input.IPAddress), IPAddressLocation: strings.TrimSpace(input.IPAddressLocation),
		RoleNames: string(roleNamesJSON), LoginAt: input.LoginAt,
	}
	if err := s.repo.Create(ctx, record); err != nil {
		return fmt.Errorf("记录异常登录IP失败: %w", err)
	}
	return nil
}

func (s *abnormalLoginIPService) List(
	ctx context.Context,
	req dto.AbnormalLoginIPListReq,
) (*dto.PageResp[dto.AbnormalLoginIPItem], error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = abnormalLoginIPDefaultPageSize
	}
	if req.PageSize > dto.PageSizeMax {
		req.PageSize = dto.PageSizeMax
	}
	rows, total, err := s.readRepo.List(ctx, dao.AbnormalLoginIPFilter{
		DepartmentID: req.DepartmentID,
		Offset:       (req.Page - 1) * req.PageSize,
		Limit:        req.PageSize,
	})
	if err != nil {
		return nil, fmt.Errorf("查询异常登录IP记录失败: %w", err)
	}
	items := make([]dto.AbnormalLoginIPItem, 0, len(rows))
	for _, row := range rows {
		roleNames := make([]string, 0)
		if err := json.Unmarshal([]byte(row.RoleNames), &roleNames); err != nil {
			return nil, fmt.Errorf("解析异常登录IP角色失败: id=%d: %w", row.ID, err)
		}
		items = append(items, dto.AbnormalLoginIPItem{
			ID: row.ID, UserID: row.UserID, Username: row.Username, AgentName: row.AgentName,
			DepartmentID: row.DepartmentID, DepartmentName: row.DepartmentName,
			IPAddress: row.IPAddress, IPAddressLocation: row.IPAddressLocation,
			RoleNames: roleNames, LoginAt: row.LoginAt.Format(abnormalLoginIPTimeLayout),
		})
	}
	return &dto.PageResp[dto.AbnormalLoginIPItem]{
		List: items, Total: total, Page: req.Page, PageSize: req.PageSize,
	}, nil
}
