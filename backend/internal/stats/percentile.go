package stats

import (
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
)

type PercentileCalc struct {
	prefix []int
}

func NewPercentile(users []codeforces.User) *PercentileCalc {
	p := &PercentileCalc{
		prefix: make([]int, ratingRange),
	}

	for _, user := range users {
		p.prefix[user.Rating+ratingOffset]++
	}
	for i := 1; i < len(p.prefix); i++ {
		p.prefix[i] += p.prefix[i-1]
	}

	return p
}

func (p *PercentileCalc) GetPercentile(rating int) float64 {
	if rating >= maxRating || rating < 0 {
		return 0
	}
	return float64(p.prefix[rating+ratingOffset]) / float64(p.prefix[maxRating+ratingOffset-1])
}
