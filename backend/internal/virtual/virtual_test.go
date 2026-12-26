package virtual

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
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
			Author:  codeforces.Party{ParticipantType: participantType},
		}
	}
	contest := func(id int, contestType codeforces.ContestType) codeforces.Contest {
		return codeforces.Contest{
			ID: id, StartTime: lowPenaltyStart, Duration: 7200, Type: contestType,
		}
	}

	t.Run("groups virtual submissions by contest", func(t *testing.T) {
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

		got, err := NewTracker(subs, contests, nil).findVirtualContests(t.Context(), "tourist")
		require.NoError(t, err)
		assert.Equal(t, []*VirtualCalculationData{
			{contestID: 1, points: 960},
			{contestID: 2, points: 500, penalty: 10},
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

			got, err := NewTracker(subs, contests, nil).findVirtualContests(t.Context(), "tourist")
			assert.ErrorIs(t, err, test.want)
			assert.Nil(t, got)
		})
	}
}
