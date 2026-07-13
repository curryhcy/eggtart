package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
)

// NormalizeDepartmentLoginIPList validates, deduplicates, and normalizes a comma-separated IP list.
func NormalizeDepartmentLoginIPList(ipList string) (string, error) {
	ipList = strings.TrimSpace(ipList)
	if ipList == "" {
		return "", nil
	}

	seen := make(map[string]struct{})
	normalized := make([]string, 0)
	for _, raw := range strings.Split(ipList, ",") {
		value := strings.TrimSpace(raw)
		if value == "" {
			return "", fmt.Errorf("IP列表中存在空值")
		}
		parsed := net.ParseIP(value)
		if parsed == nil {
			return "", fmt.Errorf("无效的IP地址: %s", value)
		}
		value = parsed.String()
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}
	return strings.Join(normalized, ","), nil
}

// DepartmentLoginIPMatches checks whether clientIP exactly matches a configured address.
func DepartmentLoginIPMatches(ipList, clientIP string) (bool, error) {
	normalized, err := NormalizeDepartmentLoginIPList(ipList)
	if err != nil {
		return false, err
	}
	if normalized == "" {
		return true, nil
	}
	client := net.ParseIP(strings.TrimSpace(clientIP))
	if client == nil {
		return false, fmt.Errorf("无效的客户端IP地址: %s", clientIP)
	}
	for _, allowed := range strings.Split(normalized, ",") {
		if client.Equal(net.ParseIP(allowed)) {
			return true, nil
		}
	}
	return false, nil
}

type DepartmentLoginIPService interface {
	Get(ctx context.Context, departmentID uint) (dto.DepartmentLoginIPResponse, error)
	Save(ctx context.Context, departmentID uint, ipList string) (dto.DepartmentLoginIPResponse, error)
	IsAllowed(ctx context.Context, departmentID uint, clientIP string) (configured bool, allowed bool, err error)
}

type departmentLoginIPService struct {
	repo dao.DepartmentLoginIPRepository
}

func NewDepartmentLoginIPService() DepartmentLoginIPService {
	return &departmentLoginIPService{repo: dao.NewDepartmentLoginIPRepository(database.GetDB())}
}

func newDepartmentLoginIPService(repo dao.DepartmentLoginIPRepository) DepartmentLoginIPService {
	return &departmentLoginIPService{repo: repo}
}

func (s *departmentLoginIPService) Get(
	ctx context.Context,
	departmentID uint,
) (dto.DepartmentLoginIPResponse, error) {
	config, err := s.repo.FindByDepartmentID(ctx, departmentID)
	if errors.Is(err, dao.ErrDepartmentLoginIPConfigNotFound) {
		return dto.DepartmentLoginIPResponse{DepartmentID: departmentID}, nil
	}
	if err != nil {
		return dto.DepartmentLoginIPResponse{}, err
	}
	response := dto.DepartmentLoginIPResponse{DepartmentID: departmentID}
	if config != nil {
		response.IPList = config.IPList
	}
	return response, nil
}

func (s *departmentLoginIPService) Save(
	ctx context.Context,
	departmentID uint,
	ipList string,
) (dto.DepartmentLoginIPResponse, error) {
	normalized, err := NormalizeDepartmentLoginIPList(ipList)
	if err != nil {
		return dto.DepartmentLoginIPResponse{}, err
	}
	config := &model.DepartmentLoginIPConfig{DepartmentID: departmentID, IPList: normalized}
	if err := s.repo.Upsert(ctx, config); err != nil {
		return dto.DepartmentLoginIPResponse{}, err
	}
	return dto.DepartmentLoginIPResponse{DepartmentID: departmentID, IPList: normalized}, nil
}

func (s *departmentLoginIPService) IsAllowed(
	ctx context.Context,
	departmentID uint,
	clientIP string,
) (bool, bool, error) {
	config, err := s.repo.FindByDepartmentID(ctx, departmentID)
	if errors.Is(err, dao.ErrDepartmentLoginIPConfigNotFound) {
		return false, true, nil
	}
	if err != nil {
		return false, true, err
	}
	if config == nil || strings.TrimSpace(config.IPList) == "" {
		return false, true, nil
	}
	allowed, err := DepartmentLoginIPMatches(config.IPList, clientIP)
	if err != nil {
		return true, true, err
	}
	return true, allowed, nil
}
