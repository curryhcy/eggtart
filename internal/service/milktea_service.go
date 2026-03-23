package service

import (
	"context"
	"eggtart-backend/internal/dto"
	"sync"
)

type MilkTeaService interface {
	ListMenu(ctx context.Context) ([]dto.MilkTeaItem, error)
	PlaceOrder(ctx context.Context, req dto.MilkTeaOrderRequest) (*dto.MilkTeaOrderResponse, error)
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
