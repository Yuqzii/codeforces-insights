package stats

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/fft"
)

const (
	maxRating    int     = 6000
	minRating    int     = -500
	ratingRange  int     = maxRating - minRating
	ratingOffset int     = -minRating
	eloScale     float64 = 400

	// MinPerformanceRating and MaxPerformanceRating bound the excluded rating accepted by
	// CalculatePerformance. rankToRating probes [minRating+1, maxRating-1], and eloWinProb
	// supports rating differences from -ratingRange through ratingRange.
	MinPerformanceRating = minRating - 1
	MaxPerformanceRating = maxRating + 1

	// InitialRating is the rating Codeforces calculates an unrated user's first rating change from.
	InitialRating int = 1400

	// Contestants below establishedRating are often new accounts, whose displayed rating is lower
	// than the hidden one Codeforces uses in calculations.
	establishedRating int = 1200
	minEstablished    int = 50
	maxIncSample      int = 500

	avgRatingWeight float64 = 0.4
	div1Rating      int     = 1300
	div2Rating      int     = 1175
	div3Rating      int     = 1100
	div4Rating      int     = 1050
)

type ContestSeed struct {
	seed          []float64
	defaultRating int
}

var eloWinProb = generateEloWinProb()

func (s *ContestSeed) CalculatePerformance(rank, rating int) int {
	return rankToRating(float64(rank), func(r int) float64 { return s.get(r, rating) })
}

// Calculates performance for someone who is not one of the contestants the seed is based on.
func (s *ContestSeed) CalculateOutsiderPerformance(rank int) int {
	return rankToRating(float64(rank), s.getAll)
}

// Calculates the rating delta for a contestant in the contest, using rating as their rating before
// the contest while excluding their official oldRating from the seed.
// @param rank The worst rank among everyone with the same score, which Codeforces uses for deltas.
// @param rating Rating before the contest to calculate the delta from.
// @param oldRating The contestant's official rating in the contest, excluded from the seed.
// @param inc The constant added to all deltas in the contest, see EstimateInc.
func (s *ContestSeed) CalculateRatingDelta(rank, rating, oldRating, inc int) int {
	if oldRating == 0 {
		oldRating = s.defaultRating
	}
	return rawRatingDelta(rank, rating, func(r int) float64 { return s.get(r, oldRating) }) + inc
}

// Calculates the rating delta for someone who is not one of the contestants the seed is based on.
// @param rank The worst rank among everyone with the same score, which Codeforces uses for deltas.
// @param rating Rating before the contest, should be InitialRating for unrated users.
// @param inc The constant added to all deltas in the contest, see EstimateInc.
func (s *ContestSeed) CalculateOutsiderRatingDelta(rank, rating, inc int) int {
	return rawRatingDelta(rank, rating, s.getAll) + inc
}

// Estimates the constant Codeforces adds to all deltas in a contest to control inflation.
// Codeforces calculates it from hidden ratings, which differ from the displayed ones for new
// accounts. We instead use the median difference between the real and raw deltas of established
// contestants. Returns 0 if there are no rated contestants.
func (s *ContestSeed) EstimateInc(contestants []codeforces.Contestant) int {
	tied := make(map[int]int)
	rated := make([]*codeforces.Contestant, 0, len(contestants))
	established := 0
	for i := range contestants {
		c := &contestants[i]
		tied[c.Rank]++
		if c.OldRating != 0 {
			rated = append(rated, c)
		}
		if c.OldRating >= establishedRating {
			established++
		}
	}
	if len(rated) == 0 {
		return 0
	}
	if established < minEstablished {
		established = max(established, (len(rated)+1)/2)
	}

	// Rank and new rating are included so the sample doesn't depend on the order of contestants.
	slices.SortFunc(rated, func(a, b *codeforces.Contestant) int {
		return cmp.Or(b.OldRating-a.OldRating, a.Rank-b.Rank, a.NewRating-b.NewRating)
	})

	diffs := make([]int, min(established, maxIncSample))
	for i := range diffs {
		c := rated[i*established/len(diffs)]
		worstRank := c.Rank + tied[c.Rank] - 1
		raw := rawRatingDelta(worstRank, c.OldRating, func(r int) float64 {
			return s.get(r, c.OldRating)
		})
		diffs[i] = c.NewRating - c.OldRating - raw
	}
	slices.Sort(diffs)
	return diffs[len(diffs)/2]
}

// Calculates the rating delta without inc (https://codeforces.com/blog/entry/20762).
// @param expectedRank Returns the expected rank for a rating.
func rawRatingDelta(rank, rating int, expectedRank func(r int) float64) int {
	midRank := math.Sqrt(expectedRank(rating) * float64(rank))
	return (rankToRating(midRank, expectedRank) - rating) / 2
}

func generateEloWinProb() []float64 {
	prob := make([]float64, ratingRange*2+1)
	for i := -ratingRange; i <= ratingRange; i++ {
		prob[i+ratingRange] = 1.0 / (1.0 + math.Pow(10, float64(i)/eloScale)) // Standard ELO calculation
	}
	return prob
}

// Computes expected ranks for all possible ratings.
func CalculateSeed(contestants []codeforces.Contestant, contest *codeforces.Contest) *ContestSeed {
	// Set default rating based on contest division
	defaultRating := div2Rating
	if strings.Contains(contest.Name, "Div. 3") {
		defaultRating = div3Rating
	} else if strings.Contains(contest.Name, "Div. 4") {
		defaultRating = div4Rating
	} else if strings.Contains(contest.Name, "Div. 1") && !strings.Contains(contest.Name, "Div. 2") {
		defaultRating = div1Rating
	}

	// Calculate average rating
	ratSum, cnt := 0.0, 0
	for i := range contestants {
		if contestants[i].OldRating != 0 {
			ratSum += float64(contestants[i].OldRating)
			cnt++
		}
	}
	ratAvg := ratSum / float64(cnt)

	// Calculate default rating combined with average
	defaultRating = int((float64(defaultRating) + ratAvg*avgRatingWeight) / (1.0 + avgRatingWeight))

	counts := make([]float64, ratingRange)
	for _, c := range contestants {
		if c.OldRating == 0 {
			c.OldRating = defaultRating
		}
		counts[c.OldRating+ratingOffset] += 1
	}

	seedComplex := fft.Convolve(fft.FloatToComplex(eloWinProb), fft.FloatToComplex(counts))
	seed := ContestSeed{
		seed:          fft.ComplexToFloat(seedComplex),
		defaultRating: defaultRating,
	}

	// Seed base case is 1
	for i := range seed.seed {
		seed.seed[i] += 1
	}

	return &seed
}

// Uses binary search to find what rating gives rank targetRank.
// @param expectedRank Returns the expected rank for a rating.
func rankToRating(targetRank float64, expectedRank func(r int) float64) int {
	l, r := 1, maxRating+ratingOffset
	for l < r {
		mid := (l + r) / 2
		if expectedRank(mid-ratingOffset) > targetRank {
			// Rating mid gives too high rank
			l = mid + 1
		} else {
			// Rating mid gives too low rank
			r = mid
		}
	}
	// l is now first rating where expected rank < targetRank.
	// - 1 to find last rating where expected rank >= targetRank.
	return l - ratingOffset - 1
}

// Returns expected rank for rating r, excluding one contestant with rating exclude.
func (s *ContestSeed) get(r, exclude int) float64 {
	return s.getAll(r) - eloWinProb[r-exclude+ratingRange]
}

// Returns expected rank for rating r against all contestants.
func (s *ContestSeed) getAll(r int) float64 {
	return s.seed[r+ratingRange+ratingOffset]
}
