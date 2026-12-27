package virtual

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/stats"
)

// The first start time where ICPC contests can have a penalty of 10 minutes per attempt.
var lowPenaltyStart = time.Date(2018, time.July, 9, 0, 0, 0, 0, time.UTC)

func TestSubsToData(t *testing.T) {
	sub := func(id int, index, verdict string, minute, passed int) *codeforces.Submission {
		return &codeforces.Submission{
			ID: id, Verdict: verdict, RelativeTime: minute*60 + 59, PassedTestCount: passed,
			Problem: codeforces.Problem{Index: index, Points: 500},
		}
	}

	icpcSub := func(id int, index, verdict string, minute, passed int) *codeforces.Submission {
		s := sub(id, index, verdict, minute, passed)
		s.Problem.Points = 0 // Most ICPC contests don't have problem points.
		return s
	}

	tests := []struct {
		name            string
		contestType     codeforces.ContestType
		startTime       time.Time
		duration        int
		scoringDuration int
		subs            []*codeforces.Submission
		points          float32
		penalty         int
	}{
		{
			name: "no submissions", contestType: codeforces.ContestTypeCF, duration: 7200,
		}, {
			name: "CF sums problems", contestType: codeforces.ContestTypeCF, duration: 7200,
			subs: []*codeforces.Submission{
				sub(3, "C", "WRONG_ANSWER", 30, 5),
				sub(2, "B", "OK", 20, 10),
				sub(1, "A", "OK", 10, 10),
			},
			points: 480 + 460,
		}, {
			name: "CF decay scales with duration", contestType: codeforces.ContestTypeCF,
			duration: 10800,
			subs:     []*codeforces.Submission{sub(1, "A", "OK", 5, 10)},
			points:   494,
		}, {
			name: "CF extended round uses scoring duration", contestType: codeforces.ContestTypeCF,
			duration: 8100, scoringDuration: 7200,
			subs:   []*codeforces.Submission{sub(1, "A", "OK", 50, 10)},
			points: 400,
		}, {
			name: "CF attempts", contestType: codeforces.ContestTypeCF, duration: 7200,
			subs: []*codeforces.Submission{
				sub(5, "A", "WRONG_ANSWER", 12, 3),
				sub(4, "A", "OK", 10, 10),
				sub(3, "A", "WRONG_ANSWER", 8, 3),
				sub(2, "A", "WRONG_ANSWER", 7, 0),
				sub(1, "A", "COMPILATION_ERROR", 6, 0),
			},
			points: 430,
		}, {
			name: "CF last accepted counts", contestType: codeforces.ContestTypeCF, duration: 7200,
			subs: []*codeforces.Submission{
				sub(2, "A", "OK", 20, 10),
				sub(1, "A", "OK", 10, 10),
			},
			points: 410,
		}, {
			name: "CF minimum points", contestType: codeforces.ContestTypeCF, duration: 7200,
			subs: []*codeforces.Submission{
				sub(4, "A", "OK", 119, 10),
				sub(3, "A", "WRONG_ANSWER", 110, 3),
				sub(2, "A", "WRONG_ANSWER", 100, 3),
				sub(1, "A", "WRONG_ANSWER", 90, 3),
			},
			points: 150,
		}, {
			name: "ICPC", contestType: codeforces.ContestTypeICPC,
			startTime: lowPenaltyStart, duration: 150 * 60,
			subs: []*codeforces.Submission{
				icpcSub(6, "C", "WRONG_ANSWER", 60, 3),
				icpcSub(5, "B", "OK", 50, 10),
				icpcSub(4, "A", "OK", 40, 10),
				icpcSub(3, "A", "OK", 10, 10),
				icpcSub(2, "A", "WRONG_ANSWER", 8, 3),
				icpcSub(1, "A", "WRONG_ANSWER", 7, 0),
			},
			points:  2,
			penalty: 20 + 50,
		}, {
			name: "ICPC early start", contestType: codeforces.ContestTypeICPC,
			startTime: lowPenaltyStart.Add(-time.Second), duration: 7200,
			subs: []*codeforces.Submission{
				icpcSub(2, "A", "OK", 10, 10),
				icpcSub(1, "A", "WRONG_ANSWER", 8, 3),
			},
			points:  1,
			penalty: 30,
		}, {
			name: "ICPC long duration", contestType: codeforces.ContestTypeICPC,
			startTime: lowPenaltyStart, duration: 150*60 + 1,
			subs: []*codeforces.Submission{
				icpcSub(2, "A", "OK", 10, 10),
				icpcSub(1, "A", "WRONG_ANSWER", 8, 3),
			},
			points:  1,
			penalty: 30,
		}, {
			name: "ICPC with problem points", contestType: codeforces.ContestTypeICPC,
			startTime: lowPenaltyStart, duration: 7200,
			subs: []*codeforces.Submission{
				icpcSub(2, "B", "OK", 20, 10),
				sub(1, "A", "OK", 10, 10),
			},
			points:  501,
			penalty: 30,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			contest := &codeforces.Contest{
				ID: 1, StartTime: test.startTime, Duration: test.duration,
				ScoringDuration: test.scoringDuration, Type: test.contestType,
			}
			got, err := subsToData(contest, test.subs)
			require.NoError(t, err)
			assert.Equal(t, &VirtualCalculationData{
				contestID: 1, points: test.points, penalty: test.penalty,
			}, got)
		})
	}

	t.Run("unknown type", func(t *testing.T) {
		_, err := subsToData(&codeforces.Contest{ID: 1, Duration: 7200},
			[]*codeforces.Submission{sub(1, "A", "OK", 10, 10)})
		assert.ErrorIs(t, err, ErrUnknownContestType)
	})

	t.Run("IOI unsupported", func(t *testing.T) {
		_, err := subsToData(
			&codeforces.Contest{ID: 1, Duration: 7200, Type: codeforces.ContestTypeIOI},
			[]*codeforces.Submission{sub(1, "A", "OK", 10, 10)})
		assert.ErrorIs(t, err, ErrIOIContestUnsupported)
	})
}

type fakeSubmissionsProvider struct {
	subs []codeforces.Submission
	err  error
}

func (f fakeSubmissionsProvider) GetSubmissions(context.Context, string) (
	[]codeforces.Submission, error) {

	return f.subs, f.err
}

type fakeContestsProvider func(ids []int) ([]codeforces.Contest, error)

func (f fakeContestsProvider) ContestsWithIDs(_ context.Context, ids []int) (
	[]codeforces.Contest, error) {

	return f(ids)
}

func TestFindVirtualContests(t *testing.T) {
	sub := func(id, contestID int, participantType string) codeforces.Submission {
		return codeforces.Submission{
			ID: id, ContestID: contestID, Verdict: "OK", RelativeTime: 600, PassedTestCount: 10,
			Problem: codeforces.Problem{Index: "A", Points: 500},
			// Contests with higher IDs were started earlier.
			Author: codeforces.Party{ParticipantType: participantType, StartTime: 100 - contestID},
		}
	}
	contest := func(id int, contestType codeforces.ContestType) codeforces.Contest {
		return codeforces.Contest{
			ID: id, StartTime: lowPenaltyStart, Duration: 7200, Type: contestType,
		}
	}

	t.Run("groups virtual submissions by contest and sorts by start time", func(t *testing.T) {
		secondProblem := sub(5, 1, "VIRTUAL")
		secondProblem.Problem.Index = "B"
		subs := fakeSubmissionsProvider{subs: []codeforces.Submission{
			secondProblem,
			sub(4, 4, "VIRTUAL"), // Not stored, should be left out.
			sub(3, 3, "VIRTUAL"), // IOI, should be skipped.
			sub(2, 2, "VIRTUAL"),
			sub(1, 1, "VIRTUAL"),
			sub(6, 1, "PRACTICE"),
			sub(7, 5, "CONTESTANT"),
		}}
		contests := fakeContestsProvider(func(ids []int) ([]codeforces.Contest, error) {
			assert.ElementsMatch(t, []int{1, 2, 3, 4}, ids)
			return []codeforces.Contest{
				contest(1, codeforces.ContestTypeCF),
				contest(2, codeforces.ContestTypeICPC),
				contest(3, codeforces.ContestTypeIOI),
			}, nil
		})

		got, err := NewTracker(subs, nil, contests, nil).findVirtualContests(t.Context(), "tourist")
		require.NoError(t, err)
		assert.Equal(t, []*VirtualCalculationData{
			{contestID: 2, points: 500, penalty: 10, startTime: 98},
			{contestID: 1, points: 960, startTime: 99},
		}, got)
	})

	providerErr := errors.New("provider error")
	virtualSub := []codeforces.Submission{sub(1, 1, "VIRTUAL")}
	errorTests := []struct {
		name        string
		subsErr     error
		contestsErr error
		want        error
	}{
		{name: "submissions error", subsErr: providerErr, want: providerErr},
		{name: "contests error", contestsErr: providerErr, want: providerErr},
		{name: "unknown contest type", want: ErrUnknownContestType},
	}
	for _, test := range errorTests {
		t.Run(test.name, func(t *testing.T) {
			subs := fakeSubmissionsProvider{subs: virtualSub, err: test.subsErr}
			contests := fakeContestsProvider(func([]int) ([]codeforces.Contest, error) {
				return []codeforces.Contest{contest(1, "")}, test.contestsErr
			})

			got, err := NewTracker(subs, nil, contests, nil).
				findVirtualContests(t.Context(), "tourist")
			assert.ErrorIs(t, err, test.want)
			assert.Nil(t, got)
		})
	}
}

type fakeRatingsProvider struct {
	ratings []codeforces.RatingChange
	err     error
}

func (f fakeRatingsProvider) GetRatingChanges(context.Context, string) (
	[]codeforces.RatingChange, error) {

	return f.ratings, f.err
}

type fakeResultsProvider []codeforces.Contestant

func (f fakeResultsProvider) GetContestResults(_ context.Context, id int) (
	[]codeforces.Contestant, *codeforces.Contest, error) {

	return f, &codeforces.Contest{ID: id}, nil
}

func TestCalculatePerformances(t *testing.T) {
	// Every contest is solved for 480 points, tying with the contestants ranked 40 to 42.
	const bestRank, worstRank = 40, 43
	results := make(fakeResultsProvider, 100)
	for i := range results {
		points, penalty := float64(1000-10*i), 0
		rank := i + 1
		if rank >= bestRank && rank < worstRank {
			rank, points = bestRank, 480
		} else if rank >= worstRank {
			points = float64(400 - i)
		}
		results[i] = codeforces.Contestant{
			Rank: rank, Points: &points, Penalty: &penalty,
			OldRating: 2200 - 10*i, NewRating: 2190 - 10*i,
		}
	}

	// Started in the order 3, 1, 2.
	startTimes := map[int]int{1: 300, 2: 400, 3: 100}
	var subs fakeSubmissionsProvider
	for id, start := range startTimes {
		subs.subs = append(subs.subs, codeforces.Submission{
			ID: id, ContestID: id, Verdict: "OK", RelativeTime: 600, PassedTestCount: 10,
			Problem: codeforces.Problem{Index: "A", Points: 500},
			Author:  codeforces.Party{ParticipantType: "VIRTUAL", StartTime: start},
		})
	}
	contests := fakeContestsProvider(func(ids []int) ([]codeforces.Contest, error) {
		var res []codeforces.Contest
		for _, id := range ids {
			res = append(res, codeforces.Contest{
				ID: id, Duration: 7200, Type: codeforces.ContestTypeCF,
			})
		}
		return res, nil
	})

	seed := stats.CalculateSeed(results, &codeforces.Contest{})
	inc := seed.EstimateInc(results)
	virtualPerf := func(id, oldRating int) VirtualPerformance {
		delta := seed.CalculateOutsiderRatingDelta(worstRank, oldRating, inc)
		return VirtualPerformance{
			ContestID: id, Performance: seed.CalculateOutsiderPerformance(bestRank),
			RatingDelta: delta, VirtualRating: oldRating + delta, Timestamp: startTimes[id],
			IsVirtual: true, Rank: bestRank,
		}
	}
	officialPerf := func(off codeforces.RatingChange, rating, offWorstRank int) VirtualPerformance {
		delta := seed.CalculateRatingDelta(offWorstRank, rating, off.OldRating, inc)
		return VirtualPerformance{
			ContestID: off.ContestID, Performance: seed.CalculatePerformance(off.Rank, off.OldRating),
			RatingDelta: delta, VirtualRating: rating + delta, Timestamp: off.Timestamp,
			IsVirtual: false, Rank: off.Rank,
		}
	}

	t.Run("interleaves official contests from the first virtual contest", func(t *testing.T) {
		beforeFirst := codeforces.RatingChange{
			ContestID: 10, Timestamp: 50, Rank: 50, OldRating: 0, NewRating: 1500,
		}
		between := codeforces.RatingChange{
			ContestID: 11, Timestamp: 200, Rank: bestRank, OldRating: 1500, NewRating: 1700,
		}
		afterLast := codeforces.RatingChange{
			ContestID: 12, Timestamp: 500, Rank: 10, OldRating: 1700, NewRating: 1850,
		}
		ratings := fakeRatingsProvider{ratings: []codeforces.RatingChange{
			beforeFirst, between, afterLast,
		}}
		got, err := NewTracker(subs, ratings, contests, results).
			CalculatePerformances(t.Context(), "tourist")
		require.NoError(t, err)

		v1 := virtualPerf(3, beforeFirst.NewRating)
		o1 := officialPerf(between, v1.VirtualRating, worstRank-1)
		v2 := virtualPerf(1, o1.VirtualRating)
		v3 := virtualPerf(2, v2.VirtualRating)
		o2 := officialPerf(afterLast, v3.VirtualRating, afterLast.Rank)
		assert.Equal(t, []VirtualPerformance{v1, o1, v2, v3, o2}, got)
	})

	t.Run("unrated", func(t *testing.T) {
		ratings := fakeRatingsProvider{err: codeforces.ErrNoRating}
		got, err := NewTracker(subs, ratings, contests, results).
			CalculatePerformances(t.Context(), "tourist")
		require.NoError(t, err)

		first := virtualPerf(3, stats.InitialRating)
		second := virtualPerf(1, first.VirtualRating)
		third := virtualPerf(2, second.VirtualRating)
		assert.Equal(t, []VirtualPerformance{first, second, third}, got)
	})

	t.Run("ratings error", func(t *testing.T) {
		ratings := fakeRatingsProvider{err: codeforces.ErrCFServerProblem}
		_, err := NewTracker(subs, ratings, contests, results).
			CalculatePerformances(t.Context(), "tourist")
		assert.ErrorIs(t, err, codeforces.ErrCFServerProblem)
	})
}

func TestVirtualRankWithMissingScores(t *testing.T) {
	score := func(p float64, pen int) (*float64, *int) { return &p, &pen }
	p500, pen0 := score(500, 0)
	p400, pen10 := score(400, 10)
	p300, pen20 := score(300, 20)

	contestants := []codeforces.Contestant{
		{Rank: 1, Points: p500, Penalty: pen0},
		{Rank: 2, Points: p400, Penalty: pen10},
		{Rank: 2}, // Missing score, but same rank means tied with rank 2.
		{Rank: 4}, // Missing score, strictly worse rank than the tie group.
		{Rank: 5, Points: p300, Penalty: pen20},
	}

	best, worst, ok := virtualRank(&VirtualCalculationData{points: 400, penalty: 10}, contestants)
	require.True(t, ok)
	assert.Equal(t, 2, best)
	assert.Equal(t, 4, worst)
}
