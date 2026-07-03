package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBoolToInt(t *testing.T) {
	assert.Equal(t, 1, BoolToInt(true))
	assert.Equal(t, 0, BoolToInt(false))
}
