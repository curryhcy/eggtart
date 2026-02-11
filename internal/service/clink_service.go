package service

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/pkg/client/clinkcc"
	"sync"
)

type ClinkService interface {
	// 获取authToken
	GetAuthToken(req *dto.GetClinkAuthTokenRequest) (*dto.GetClinkAuthTokenResponse, error)
	// 获取agentToken
	GetAgentToken(req *dto.GetClinkAgentTokenRequest) (*dto.GetClinkAgentTokenResponse, error)
	// 获取队列列表
	ListQueues() (*clinkcc.ListQueuesResponse, error)
	// 创建坐席
	CreateClient(req *clinkcc.CreateClientRequest) (*clinkcc.CreateClientResponse, error)
	// 创建话机
	CreateExten(req *clinkcc.CreateExtenRequest) (*clinkcc.CreateExtenResponse, error)
}

type clinkService struct {
	once sync.Once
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

func (s *clinkService) GetAuthToken(req *dto.GetClinkAuthTokenRequest) (*dto.GetClinkAuthTokenResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.GetAuthToken(&clinkcc.GetAuthTokenRequest{
		Username: req.Username,
	})
	if err != nil {
		return nil, err
	}
	return &dto.GetClinkAuthTokenResponse{
		RequestId: resp.RequestId,
		AuthToken: resp.AuthToken,
	}, nil
}

func (s *clinkService) GetAgentToken(req *dto.GetClinkAgentTokenRequest) (*dto.GetClinkAgentTokenResponse, error) {
	clinkccClient := clinkcc.GetClient()
	res, err := s.GetAuthToken(&dto.GetClinkAuthTokenRequest{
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
		return nil, err
	}
	return &dto.GetClinkAgentTokenResponse{
		RequestId:  resp.RequestId,
		AgentToken: resp.AgentToken,
	}, nil
}

func (s *clinkService) ListQueues() (*clinkcc.ListQueuesResponse, error) {
	clinkccClient := clinkcc.GetClient()
	return clinkccClient.ListQueues()
}

func (s *clinkService) CreateClient(req *clinkcc.CreateClientRequest) (*clinkcc.CreateClientResponse, error) {
	clinkccClient := clinkcc.GetClient()
	return clinkccClient.CreateClient(req)
}

func (s *clinkService) CreateExten(req *clinkcc.CreateExtenRequest) (*clinkcc.CreateExtenResponse, error) {
	clinkccClient := clinkcc.GetClient()
	return clinkccClient.CreateExten(req)
}
