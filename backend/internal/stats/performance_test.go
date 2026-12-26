package stats

import (
	_ "embed"
	"encoding/json"
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
)

//go:embed testdata/contest_standings.json
var testdataStandings []byte

//go:embed testdata/contest_ratings.json
var testdataRatings []byte

var testStandings struct {
	Result struct {
		Contest     codeforces.Contest      `json:"contest"`
		Contestants []codeforces.Contestant `json:"rows"`
	} `json:"result"`
}

var testRatings struct {
	Ratings []codeforces.RatingChange `json:"result"`
}

func BenchmarkPerformanceCalculation(b *testing.B) {
	err := json.Unmarshal(testdataStandings, &testStandings)
	require.Nil(b, err)
	err = json.Unmarshal(testdataRatings, &testRatings)
	require.Nil(b, err)

	contestants := codeforces.MergeRatingsWithStandings(testRatings.Ratings,
		testStandings.Result.Contestants)

	b.ResetTimer()

	for b.Loop() {
		seed := CalculateSeed(contestants, &testStandings.Result.Contest)
		seed.CalculatePerformance(4000, 1200)
	}
}

//go:embed testdata/performance_snapshot.json
var snapshotResult []byte

type snapshotEntry struct {
	Rank        int `json:"rank"`
	Rating      int `json:"rating"`
	Performance int `json:"performance"`
}

func TestPerfmanceCalculation(t *testing.T) {
	err := json.Unmarshal(testdataStandings, &testStandings)
	require.Nil(t, err)
	err = json.Unmarshal(testdataRatings, &testRatings)
	require.Nil(t, err)

	contestants := codeforces.MergeRatingsWithStandings(testRatings.Ratings,
		testStandings.Result.Contestants)
	seed := CalculateSeed(contestants, &testStandings.Result.Contest)

	if os.Getenv("UPDATE_SNAPSHOT") == "true" {
		t.Log("Updating performance snapshot")

		entries := make([]snapshotEntry, len(contestants))

		for i, c := range contestants {
			entries[i].Rank = c.Rank
			entries[i].Rating = c.OldRating

			perf := seed.CalculatePerformance(c.Rank, c.OldRating)
			entries[i].Performance = perf
		}

		data, err := json.Marshal(entries)
		require.Nil(t, err, "Failed marshalling snapshot data: %v", err)

		err = os.WriteFile("testdata/performance_snapshot.json", data, 0644)
		require.Nil(t, err, "Failed writing perfomance snapshot: %v", err)

		t.Log("Successfully updated performance snapshot")
		return
	}

	var snapshot []snapshotEntry
	err = json.Unmarshal(snapshotResult, &snapshot)
	require.Nil(t, err, "Failed parsing snapshot: %v", err)

	for _, s := range snapshot {
		actual := seed.CalculatePerformance(s.Rank, s.Rating)
		assert.Equal(t, s.Performance, actual)
	}
}

// Contestants in contest 2000 with ranks changed to the worst among everyone with the same score.
func loadOutsiderCases(t *testing.T) (*ContestSeed, int, []codeforces.Contestant) {
	t.Helper()
	require.NoError(t, json.Unmarshal(testdataRatings, &testRatings))

	contestants := codeforces.MergeRatingsWithStandings(testRatings.Ratings, nil)
	contest := codeforces.Contest{Name: testRatings.Ratings[0].ContestName}
	seed := CalculateSeed(contestants, &contest)
	inc := seed.EstimateInc(contestants)

	tied := make(map[int]int)
	for _, c := range contestants {
		tied[c.Rank]++
	}
	for i := range contestants {
		contestants[i].Rank += tied[contestants[i].Rank] - 1
	}
	return seed, inc, contestants
}

func TestOutsiderRatingDeltaMatchesCodeforces(t *testing.T) {
	seed, inc, contestants := loadOutsiderCases(t)

	tests := []struct {
		name         string
		include      func(c *codeforces.Contestant) bool
		rating       func(c *codeforces.Contestant) int
		displayBonus int // Added by Codeforces to the displayed rating of new accounts.
		medAE, mae   float64
	}{
		{
			name:    "established",
			include: func(c *codeforces.Contestant) bool { return c.OldRating >= 1400 },
			rating:  func(c *codeforces.Contestant) int { return c.OldRating },
			medAE:   3, mae: 5,
		}, {
			name: "tied for last",
			include: func(c *codeforces.Contestant) bool {
				return c.OldRating >= establishedRating && c.Rank == len(contestants)
			},
			rating: func(c *codeforces.Contestant) int { return c.OldRating },
			medAE:  8, mae: 15,
		}, {
			name:         "unrated",
			include:      func(c *codeforces.Contestant) bool { return c.OldRating == 0 },
			rating:       func(*codeforces.Contestant) int { return InitialRating },
			displayBonus: 500,
			medAE:        10, mae: 10,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var errs []int
			sum := 0
			for i := range contestants {
				c := &contestants[i]
				if !test.include(c) {
					continue
				}
				got := seed.CalculateOutsiderRatingDelta(c.Rank, test.rating(c), inc)
				err := got + test.displayBonus - (c.NewRating - c.OldRating)
				errs = append(errs, max(err, -err))
				sum += max(err, -err)
			}
			require.NotEmpty(t, errs)
			slices.Sort(errs)
			medAE, mae := float64(errs[len(errs)/2]), float64(sum)/float64(len(errs))
			t.Logf("n=%d MedAE=%.0f MAE=%.2f", len(errs), medAE, mae)
			assert.LessOrEqual(t, medAE, test.medAE)
			assert.LessOrEqual(t, mae, test.mae)
		})
	}
}

func TestOutsiderRatingDeltaExtremes(t *testing.T) {
	seed, inc, contestants := loadOutsiderCases(t)
	ratings := []int{-400, -30, 0, 30, 800, 1400, 2400, 3800}

	for _, rank := range []int{1, len(contestants) / 2, len(contestants) + 1} {
		prev := maxRating
		for _, rating := range ratings {
			delta := seed.CalculateOutsiderRatingDelta(rank, rating, inc)
			assert.LessOrEqual(t, delta, prev,
				"rank %d: rating %d should not gain more than lower ratings", rank, rating)
			prev = delta
		}
	}

	// Winning gives a limited gain even when far above everyone else, unlike the performance.
	best := seed.CalculateOutsiderRatingDelta(1, 3800, inc)
	assert.Greater(t, best, 0)
	assert.Less(t, best, 100)

	// Coming last costs less the lower the rating is.
	last := seed.CalculateOutsiderRatingDelta(len(contestants)+1, -30, inc)
	assert.Less(t, last, 0)
	assert.Greater(t, last, -100)
}

func TestEstimateInc(t *testing.T) {
	const inc = -7

	// Creates one contestant per rating, whose rating changes are off by the returned error.
	estimate := func(t *testing.T, ratings []int, err func(rating int) int) int {
		contestants := make([]codeforces.Contestant, len(ratings))
		for i, rank := range rand.New(rand.NewPCG(1, 2)).Perm(len(ratings)) {
			// Every rank is shared by two contestants.
			contestants[i] = codeforces.Contestant{Rank: rank/2*2 + 1, OldRating: ratings[i]}
		}
		seed := CalculateSeed(contestants, &codeforces.Contest{Name: "Div. 2"})
		for i := range contestants {
			c := &contestants[i]
			raw := rawRatingDelta(c.Rank+1, c.OldRating, func(r int) float64 {
				return seed.get(r, c.OldRating)
			})
			c.NewRating = c.OldRating + raw + inc + err(c.OldRating)
		}

		got := seed.EstimateInc(contestants)
		slices.Reverse(contestants)
		assert.Equal(t, got, seed.EstimateInc(contestants), "should not depend on order")
		return got
	}
	ratings := func(from, to, step int) (res []int) {
		for r := from; r < to; r += step {
			res = append(res, r)
		}
		return res
	}

	offBelow := func(limit int) func(rating int) int {
		return func(rating int) int {
			if rating < limit {
				return 350
			}
			return 0
		}
	}
	unrated := make([]int, 500)

	t.Run("ignores new accounts", func(t *testing.T) {
		field := slices.Concat(ratings(1200, 3000, 2), ratings(300, 1200, 1), unrated)
		assert.Equal(t, inc, estimate(t, field, offBelow(1200)))
	})

	t.Run("uses upper half with few established", func(t *testing.T) {
		field := slices.Concat(ratings(1, 800, 2), unrated)
		assert.Equal(t, inc, estimate(t, field, offBelow(400)))
	})

	t.Run("negative ratings count as rated", func(t *testing.T) {
		field := slices.Concat(ratings(-300, 0, 1), unrated)
		assert.Equal(t, inc, estimate(t, field, offBelow(-150)))
	})

	t.Run("no rated contestants", func(t *testing.T) {
		assert.Zero(t, (&ContestSeed{}).EstimateInc(make([]codeforces.Contestant, 3)))
	})
}
