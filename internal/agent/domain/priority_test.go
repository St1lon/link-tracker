package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPrioritize_HighKeywordWinsOverLowKeyword(t *testing.T) {
	cfg := PrioritizationConfig{
		HighKeywords: []string{"critical"},
		LowKeywords:  []string{"docs"},
	}

	priority := Prioritize("critical fix in docs pipeline", cfg)

	assert.Equal(t, PriorityHigh, priority)
}
