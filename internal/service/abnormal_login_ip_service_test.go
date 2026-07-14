package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"

	"github.com/stretchr/testify/require"
)

func TestAbnormalLoginIPServiceRecord(t *testing.T) {
	repo := &fakeAbnormalLoginIPRepository{}
	svc := newAbnormalLoginIPService(repo, repo)
	loginAt := time.Date(2026, 7, 14, 10, 11, 12, 0, time.Local)

	err := svc.Record(context.Background(), AbnormalLoginIPRecord{
		UserID: 7, Username: " alice ", AgentName: " 张三 ", DepartmentID: 3,
		DepartmentName: " 客服部 ", IPAddress: " 203.0.113.8 ",
		IPAddressLocation: " 广东省 深圳市 ", RoleNames: []string{"客服", " ", "班组长"}, LoginAt: loginAt,
	})

	require.NoError(t, err)
	require.NotNil(t, repo.created)
	require.Equal(t, uint(7), repo.created.UserID)
	require.Equal(t, "alice", repo.created.Username)
	require.Equal(t, "张三", repo.created.AgentName)
	require.Equal(t, "客服部", repo.created.DepartmentName)
	require.Equal(t, "203.0.113.8", repo.created.IPAddress)
	require.Equal(t, loginAt, repo.created.LoginAt)
	var roles []string
	require.NoError(t, json.Unmarshal([]byte(repo.created.RoleNames), &roles))
	require.Equal(t, []string{"客服", "班组长"}, roles)
}

func TestAbnormalLoginIPServiceListByDepartment(t *testing.T) {
	loginAt := time.Date(2026, 7, 14, 10, 11, 12, 0, time.Local)
	readRepo := &fakeAbnormalLoginIPRepository{
		rows: []model.AbnormalLoginIP{{
			ID: 9, UserID: 7, Username: "alice", AgentName: "张三",
			DepartmentID: 3, DepartmentName: "客服部", IPAddress: "203.0.113.8",
			IPAddressLocation: "广东省 深圳市", RoleNames: `["客服"]`, LoginAt: loginAt,
		}},
		total: 1,
	}
	svc := newAbnormalLoginIPService(&fakeAbnormalLoginIPRepository{}, readRepo)

	resp, err := svc.List(context.Background(), dto.AbnormalLoginIPListReq{DepartmentID: 3})

	require.NoError(t, err)
	require.Equal(t, dao.AbnormalLoginIPFilter{DepartmentID: 3, Offset: 0, Limit: 20}, readRepo.filter)
	require.Equal(t, int64(1), resp.Total)
	require.Equal(t, 1, resp.Page)
	require.Equal(t, 20, resp.PageSize)
	require.Len(t, resp.List, 1)
	require.Equal(t, []string{"客服"}, resp.List[0].RoleNames)
	require.Equal(t, "2026-07-14 10:11:12", resp.List[0].LoginAt)
}

type fakeAbnormalLoginIPRepository struct {
	created *model.AbnormalLoginIP
	filter  dao.AbnormalLoginIPFilter
	rows    []model.AbnormalLoginIP
	total   int64
	err     error
}

func (f *fakeAbnormalLoginIPRepository) Create(_ context.Context, record *model.AbnormalLoginIP) error {
	f.created = record
	return f.err
}

func (f *fakeAbnormalLoginIPRepository) List(
	_ context.Context,
	filter dao.AbnormalLoginIPFilter,
) ([]model.AbnormalLoginIP, int64, error) {
	f.filter = filter
	return f.rows, f.total, f.err
}
