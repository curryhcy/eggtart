package service

import (
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/client/clinkcc"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUserIDToCno(t *testing.T) {
	assert.Equal(t, "0001", userIDToCno(1))
	assert.Equal(t, "0049", userIDToCno(49))
	assert.Equal(t, "12345", userIDToCno(12345))
}

func TestSelectFirstIdleManagerChoosesLowestUserID(t *testing.T) {
	candidates := []model.User{
		{BaseModel: model.BaseModel{ID: 30}},
		{BaseModel: model.BaseModel{ID: 10}},
		{BaseModel: model.BaseModel{ID: 20}},
	}
	idleItems := []clinkcc.AgentStatusItem{
		{Cno: "0030", AgentStatus: "IDLE"},
		{Cno: "0020", AgentStatus: "IDLE"},
	}

	user, cno, ok := selectFirstIdleManager(candidates, idleItems, "")

	assert.True(t, ok)
	assert.Equal(t, uint(20), user.ID)
	assert.Equal(t, "0020", cno)
}

func TestSelectFirstIdleManagerIgnoresNonIdleAndSourceCno(t *testing.T) {
	candidates := []model.User{
		{BaseModel: model.BaseModel{ID: 10}},
		{BaseModel: model.BaseModel{ID: 20}},
	}
	idleItems := []clinkcc.AgentStatusItem{
		{Cno: "0010", AgentStatus: "IDLE"},
		{Cno: "0020", AgentStatus: "BUSY"},
	}

	user, cno, ok := selectFirstIdleManager(candidates, idleItems, "0010")

	assert.False(t, ok)
	assert.Nil(t, user)
	assert.Empty(t, cno)
}
