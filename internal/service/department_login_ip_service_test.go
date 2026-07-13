package service

import (
	"context"
	"errors"
	"testing"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/model"

	"github.com/stretchr/testify/require"
)

func TestNormalizeDepartmentLoginIPList(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "empty", input: "  ", want: ""},
		{name: "single IPv4", input: "10.0.0.1", want: "10.0.0.1"},
		{name: "multiple and duplicate", input: " 10.0.0.1, 10.0.0.2,10.0.0.1 ", want: "10.0.0.1,10.0.0.2"},
		{name: "IPv6 normalized", input: "2001:0db8:0:0:0:0:0:1", want: "2001:db8::1"},
		{name: "invalid", input: "10.0.0.999", wantErr: true},
		{name: "empty item", input: "10.0.0.1,,10.0.0.2", wantErr: true},
		{name: "CIDR rejected", input: "10.0.0.0/24", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := NormalizeDepartmentLoginIPList(test.input)
			if test.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}

func TestDepartmentLoginIPMatches(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		list    string
		client  string
		allowed bool
		wantErr bool
	}{
		{name: "empty configuration allows", list: "", client: "10.0.0.9", allowed: true},
		{name: "IPv4 matches", list: "10.0.0.1,10.0.0.2", client: "10.0.0.2", allowed: true},
		{name: "IPv4 misses", list: "10.0.0.1,10.0.0.2", client: "10.0.0.3"},
		{name: "IPv6 equivalent matches", list: "2001:db8::1", client: "2001:0db8:0:0::1", allowed: true},
		{name: "invalid client", list: "10.0.0.1", client: "invalid", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			allowed, err := DepartmentLoginIPMatches(test.list, test.client)
			if test.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.allowed, allowed)
		})
	}
}

func TestDepartmentLoginIPService(t *testing.T) {
	t.Parallel()
	repo := &fakeDepartmentLoginIPRepository{}
	svc := newDepartmentLoginIPService(repo)

	response, err := svc.Get(context.Background(), 12)
	require.NoError(t, err)
	require.Equal(t, uint(12), response.DepartmentID)
	require.Empty(t, response.IPList)

	response, err = svc.Save(context.Background(), 12, " 10.0.0.1,10.0.0.1, 10.0.0.2 ")
	require.NoError(t, err)
	require.Equal(t, "10.0.0.1,10.0.0.2", response.IPList)

	configured, allowed, err := svc.IsAllowed(context.Background(), 12, "10.0.0.2")
	require.NoError(t, err)
	require.True(t, configured)
	require.True(t, allowed)

	configured, allowed, err = svc.IsAllowed(context.Background(), 12, "10.0.0.9")
	require.NoError(t, err)
	require.True(t, configured)
	require.False(t, allowed)
}

func TestDepartmentLoginIPServiceQueryFailureAllowsLogin(t *testing.T) {
	t.Parallel()
	svc := newDepartmentLoginIPService(&fakeDepartmentLoginIPRepository{err: errors.New("database unavailable")})
	configured, allowed, err := svc.IsAllowed(context.Background(), 12, "10.0.0.9")
	require.Error(t, err)
	require.False(t, configured)
	require.True(t, allowed)
}

type fakeDepartmentLoginIPRepository struct {
	config *model.DepartmentLoginIPConfig
	err    error
}

func (f *fakeDepartmentLoginIPRepository) FindByDepartmentID(
	_ context.Context,
	departmentID uint,
) (*model.DepartmentLoginIPConfig, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.config == nil || f.config.DepartmentID != departmentID {
		return nil, dao.ErrDepartmentLoginIPConfigNotFound
	}
	copy := *f.config
	return &copy, nil
}

func (f *fakeDepartmentLoginIPRepository) Upsert(
	_ context.Context,
	config *model.DepartmentLoginIPConfig,
) error {
	if f.err != nil {
		return f.err
	}
	copy := *config
	f.config = &copy
	return nil
}
