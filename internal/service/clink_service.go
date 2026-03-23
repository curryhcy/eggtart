package service

import (
	"context"
	"eggtart-backend/internal/dto"
	"eggtart-backend/pkg/client/clinkcc"
	"fmt"
	"sync"
)

type ClinkService interface {
	// 获取authToken
	GetAuthToken(ctx context.Context, req *dto.GetClinkAuthTokenRequest) (*dto.GetClinkAuthTokenResponse, error)
	// 获取agentToken
	GetAgentToken(ctx context.Context, req *dto.GetClinkAgentTokenRequest) (*dto.GetClinkAgentTokenResponse, error)
	// 获取队列列表
	ListQueues(ctx context.Context) (*clinkcc.ListQueuesResponse, error)
	// 创建坐席
	CreateClient(ctx context.Context, req *clinkcc.CreateClientRequest) (*clinkcc.CreateClientResponse, error)
	// 创建话机
	CreateExten(ctx context.Context, req *clinkcc.CreateExtenRequest) (*clinkcc.CreateExtenResponse, error)
	// 更新坐席
	UpdateClient(ctx context.Context, req *clinkcc.CreateClientRequest) (*clinkcc.CreateClientResponse, error)
}

type clinkService struct {
	once sync.Once //nolint:unused
}

var (
	clinkServiceInstance *clinkService
	clinkServiceOnce     sync.Once
)

func GetClinkService() ClinkService {
	clinkServiceOnce.Do(func() {
		clinkServiceInstance = &clinkService{}
	})
	return clinkServiceInstance
}

func (s *clinkService) GetAuthToken(ctx context.Context, req *dto.GetClinkAuthTokenRequest) (*dto.GetClinkAuthTokenResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.GetAuthToken(&clinkcc.GetAuthTokenRequest{
		Username: req.Username,
	})
	if err != nil {
		return nil, fmt.Errorf("get clink auth token: %w", err)
	}
	return &dto.GetClinkAuthTokenResponse{
		RequestId: resp.RequestId,
		AuthToken: resp.AuthToken,
	}, nil
}

func (s *clinkService) GetAgentToken(ctx context.Context, req *dto.GetClinkAgentTokenRequest) (*dto.GetClinkAgentTokenResponse, error) {
	clinkccClient := clinkcc.GetClient()
	res, err := s.GetAuthToken(ctx, &dto.GetClinkAuthTokenRequest{
		Username: "admin",
	})
	if err != nil {
		return nil, err
	}

	resp, err := clinkccClient.GetAgentToken(&clinkcc.GetAgentTokenRequest{
		Cno:       req.Cno,
		AuthToken: res.AuthToken,
	})
	if err != nil {
		return nil, fmt.Errorf("get clink agent token: %w", err)
	}
	return &dto.GetClinkAgentTokenResponse{
		RequestId:  resp.RequestId,
		AgentToken: resp.AgentToken,
	}, nil
}

func (s *clinkService) ListQueues(ctx context.Context) (*clinkcc.ListQueuesResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.ListQueues()
	if err != nil {
		return nil, fmt.Errorf("list clink queues: %w", err)
	}
	return resp, nil
}

func (s *clinkService) CreateClient(ctx context.Context, req *clinkcc.CreateClientRequest) (*clinkcc.CreateClientResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.CreateClient(req)
	if err != nil {
		return nil, fmt.Errorf("create clink client: %w", err)
	}
	return resp, nil
}

func (s *clinkService) CreateExten(ctx context.Context, req *clinkcc.CreateExtenRequest) (*clinkcc.CreateExtenResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.CreateExten(req)
	if err != nil {
		return nil, fmt.Errorf("create clink exten: %w", err)
	}
	return resp, nil
}

func (s *clinkService) UpdateClient(ctx context.Context, req *clinkcc.CreateClientRequest) (*clinkcc.CreateClientResponse, error) {
	clinkccClient := clinkcc.GetClient()
	return clinkccClient.UpdateClient(req)
}
