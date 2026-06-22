package service

import (
	"context"
	"eggtart-backend/internal/dto"
	"eggtart-backend/pkg/client/milkteaapi"
	"eggtart-backend/pkg/utils"
	"errors"
	"fmt"
	"strings"
	"sync"
)

type MilkTeaService interface {
	ListMenu(ctx context.Context) ([]dto.MilkTeaItem, error)
	PlaceOrder(ctx context.Context, req dto.MilkTeaOrderRequest) (*dto.MilkTeaOrderResponse, error)
	GetCallRecordsByPhone(ctx context.Context, req dto.MilkTeaCallRecordsByPhoneRequest, claims *utils.Claims) (*milkteaapi.GetCallRecordsByPhoneResponse, error)
	GetCallTranscriptDetail(ctx context.Context, req dto.MilkTeaCallTranscriptDetailRequest, claims *utils.Claims) (*milkteaapi.GetCallTranscriptDetailResponse, error)
	UnsignByPhone(ctx context.Context, req dto.MilkTeaUnsignByPhoneRequest, claims *utils.Claims) error
}

type milkteaService struct{}

var (
	milkteaServiceInstance MilkTeaService
	milkteaServiceOnce     sync.Once
)

func GetMilkTeaService() MilkTeaService {
	milkteaServiceOnce.Do(func() {
		milkteaServiceInstance = &milkteaService{}
	})
	return milkteaServiceInstance
}

// 业务数据，包含菜单ID和价格
//
//nolint:mnd
func (s *milkteaService) ListMenu(ctx context.Context) ([]dto.MilkTeaItem, error) {
	return []dto.MilkTeaItem{
		{ID: 1, Name: "珍珠奶茶", Price: 12.5},
		{ID: 2, Name: "椰果奶茶", Price: 13.0},
		{ID: 3, Name: "抹茶奶茶", Price: 14.0},
	}, nil
}

func (s *milkteaService) PlaceOrder(ctx context.Context, req dto.MilkTeaOrderRequest) (*dto.MilkTeaOrderResponse, error) {
	return &dto.MilkTeaOrderResponse{OrderID: "MT-0001", Status: "created"}, nil
}

func (s *milkteaService) GetCallRecordsByPhone(ctx context.Context, req dto.MilkTeaCallRecordsByPhoneRequest, claims *utils.Claims) (*milkteaapi.GetCallRecordsByPhoneResponse, error) {
	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		return nil, errors.New("phone is required")
	}

	token, err := s.getMilkTeaToken(ctx, claims)
	if err != nil {
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)
	return client.GetCallRecordsByPhone(ctx, token, milkteaapi.GetCallRecordsByPhoneRequest{Phone: phone})
}

func (s *milkteaService) GetCallTranscriptDetail(ctx context.Context, req dto.MilkTeaCallTranscriptDetailRequest, claims *utils.Claims) (*milkteaapi.GetCallTranscriptDetailResponse, error) {
	source := strings.TrimSpace(req.Source)
	callID := strings.TrimSpace(req.CallID)
	if source == "" {
		return nil, errors.New("source is required")
	}
	if callID == "" {
		return nil, errors.New("call_id is required")
	}

	token, err := s.getMilkTeaToken(ctx, claims)
	if err != nil {
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)
	return client.GetCallTranscriptDetail(ctx, token, milkteaapi.GetCallTranscriptDetailRequest{
		Source: source,
		CallID: callID,
	})
}

func (s *milkteaService) UnsignByPhone(ctx context.Context, req dto.MilkTeaUnsignByPhoneRequest, claims *utils.Claims) error {
	phone := strings.TrimSpace(req.Phone)
	remark := strings.TrimSpace(req.Remark)
	if phone == "" {
		return errors.New("phone is required")
	}
	if remark == "" {
		return errors.New("remark is required")
	}

	token, err := s.getMilkTeaToken(ctx, claims)
	if err != nil {
		return err
	}

	client := milkteaapi.NewClient("", nil)
	resp, err := client.UnsignByPhone(ctx, token, milkteaapi.UnsignByPhoneRequest{
		Phone:  phone,
		Remark: remark,
	})
	if err != nil {
		return err
	}
	if resp == nil {
		return errors.New("unsign by phone returned empty response")
	}
	if resp.Code != 0 {
		return fmt.Errorf("unsign by phone failed: code=%d msg=%s", resp.Code, resp.MessageText())
	}
	return nil
}

func (s *milkteaService) getMilkTeaToken(ctx context.Context, claims *utils.Claims) (string, error) {
	if claims == nil {
		return "", errors.New("claims is nil")
	}

	user, err := GetUserService().GetByID(ctx, claims.UserID)
	if err != nil {
		return "", err
	}
	if user == nil || strings.TrimSpace(user.Email) == "" {
		return "", errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(ctx, strings.TrimSpace(user.Email))
	if err != nil {
		return "", fmt.Errorf("milk tea login failed: %w", err)
	}
	if loginBody == nil || strings.TrimSpace(loginBody.Token) == "" {
		return "", errors.New("milk tea login returned empty token")
	}
	return loginBody.Token, nil
}
