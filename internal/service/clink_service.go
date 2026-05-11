package service

import (
	"context"
	"eggtart-backend/internal/dto"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/logger"
	"encoding/json"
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
	// 获取队列状态
	GetQueueStatus(ctx context.Context, req *dto.ClinkQueueStatusQuery) (*clinkcc.QueueStatusResponse, error)
	// 新队列统计
	StatNewQueue(ctx context.Context, req *dto.ClinkStatNewQueueRequest) (*dto.StatNewQueueResponse, error)
	// 创建坐席
	CreateClient(ctx context.Context, req *clinkcc.CreateClientRequest) (*clinkcc.CreateClientResponse, error)
	// 创建话机
	CreateExten(ctx context.Context, req *clinkcc.CreateExtenRequest) (*clinkcc.CreateExtenResponse, error)
	// 更新坐席
	UpdateClient(ctx context.Context, req *clinkcc.CreateClientRequest) (*clinkcc.CreateClientResponse, error)
	// 查询座席状态
	GetAgentStatus(ctx context.Context, req *dto.ClinkAgentStatusQuery) (*clinkcc.AgentStatusResponse, error)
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

func (s *clinkService) GetQueueStatus(ctx context.Context, req *dto.ClinkQueueStatusQuery) (*clinkcc.QueueStatusResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.QueueStatus(&clinkcc.QueueStatusRequest{
		Qnos:        req.Qnos,
		StatusScope: req.StatusScope,
	})
	if err != nil {
		return nil, fmt.Errorf("get clink queue status: %w", err)
	}
	if respBytes, marshalErr := json.Marshal(resp); marshalErr == nil {
		logger.Infof(nil, "GetAgentStatus response=%s", string(respBytes))
	}
	return resp, nil
}

func (s *clinkService) StatNewQueue(ctx context.Context, req *dto.ClinkStatNewQueueRequest) (*dto.StatNewQueueResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.StatNewQueue(&clinkcc.StatNewQueueRequest{
		Date:            req.Date,
		Cnos:            req.Cnos,
		StatisticMethod: req.StatisticMethod,
	})
	if err != nil {
		return nil, fmt.Errorf("stat clink new queue: %w", err)
	}
	respBytes, err := json.Marshal(resp)
	if err != nil {
		return nil, fmt.Errorf("stat clink new queue: marshal response: %w", err)
	}
	var mapped dto.StatNewQueueResponse
	if err := json.Unmarshal(respBytes, &mapped); err != nil {
		return nil, fmt.Errorf("stat clink new queue: unmarshal response: %w", err)
	}
	return &mapped, nil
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

func (s *clinkService) GetAgentStatus(ctx context.Context, req *dto.ClinkAgentStatusQuery) (*clinkcc.AgentStatusResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.AgentStatus(&clinkcc.AgentStatusRequest{
		Qnos:               req.Qnos,
		Cnos:               req.Cnos,
		AgentStatus:        req.AgentStatus,
		AgentStatusDetails: req.AgentStatusDetails,
		PauseTypes:         req.PauseTypes,
		Offset:             req.Offset,
		Limit:              req.Limit,
	})
	if err != nil {
		return nil, fmt.Errorf("get clink agent status: %w", err)
	}
	//if respBytes, marshalErr := json.Marshal(resp); marshalErr == nil {
	//	logger.Infof(nil, "GetAgentStatus response=%s", string(respBytes))
	//}
	return resp, nil
}
