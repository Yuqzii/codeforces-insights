package stats

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
)

func TestGetPercentileRatingBounds(t *testing.T) {
	percentile := NewPercentile([]codeforces.User{
		{Rating: 1200},
		{Rating: 1500},
		{Rating: 3000},
	})

	assert.Equal(t, float64(0), percentile.GetPercentile(6000))
	assert.Equal(t, float64(1), percentile.GetPercentile(5999))
}
