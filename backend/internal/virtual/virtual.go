package virtual

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"

	"github.com/yuqzii/codeforces-insights/internal/codeforces"
)

type SubmissionsProvider interface {
	GetSubmissions(ctx context.Context, handle string) ([]codeforces.Submission, error)
}

type ContestsProvider interface {
	ContestsWithIDs(ctx context.Context, ids []int) ([]codeforces.Contest, error)
}

type VirtualTracker struct {
	subs     SubmissionsProvider
	contests ContestsProvider
}

func NewTracker(subsProvider SubmissionsProvider, contestProvider ContestsProvider) *VirtualTracker {
	return &VirtualTracker{
		subs:     subsProvider,
		contests: contestProvider,
	}
}

type VirtualCalculationData struct {
	contestID int
	points    float32
	penalty   int // Only useful for ICPC type contests.
}

var (
	ErrUnknownContestType    = errors.New("unknown contest type")
	ErrIOIContestUnsupported = errors.New("IOI-type contests are currently not supported")
)

// Finds all the times the user has participated in a virtual contest and made at least one
// submission, along with the data necessary for calculating their final rank.
func (v *VirtualTracker) CheckVirtualContests(ctx context.Context, handle string) (
	[]*VirtualCalculationData, error,
) {
	allSubs, err := v.subs.GetSubmissions(ctx, handle)
	if err != nil {
		return nil, fmt.Errorf("getting submissions: %w", err)
	}

	subsInContest := make(map[int][]*codeforces.Submission)

	for i := range allSubs {
		if allSubs[i].Author.ParticipantType != "VIRTUAL" {
			continue
		}
		subsInContest[allSubs[i].ContestID] = append(subsInContest[allSubs[i].ContestID], &allSubs[i])
	}

	contestIDs := make([]int, 0, len(subsInContest))
	for id := range subsInContest {
		contestIDs = append(contestIDs, id)
	}

	contests, err := v.contests.ContestsWithIDs(ctx, contestIDs)
	if err != nil {
		return nil, fmt.Errorf("getting contests with ids: %w", err)
	}

	result := make([]*VirtualCalculationData, 0, len(contests))
	for i := range contests {
		data, err := subsToData(&contests[i], subsInContest[contests[i].ID])
		if err != nil {
			if errors.Is(err, ErrIOIContestUnsupported) {
				// IOI contests are unsupported for now, but we still log for visibility.
				log.Printf("attempted virtual check for IOI-type contest %d: %v\n", contests[i].ID, err)
				continue
			}
			return nil, fmt.Errorf("calculating data for contest %d: %w", contests[i].ID, err)
		}

		result = append(result, data)

	}

	return result, nil
}

// Calculates the total points and penalty from all of a participant's submissions in a contest.
func subsToData(contest *codeforces.Contest, subs []*codeforces.Submission) (
	*VirtualCalculationData, error,
) {
	data := VirtualCalculationData{contestID: contest.ID}

	subsByProblem := make(map[string][]*codeforces.Submission)
	for _, s := range subs {
		subsByProblem[s.Problem.Index] = append(subsByProblem[s.Problem.Index], s)
	}

	for _, probSubs := range subsByProblem {
		// Codeforces returns the most recent submissions first, but scoring depends on the order.
		slices.SortFunc(probSubs, func(a, b *codeforces.Submission) int {
			return a.ID - b.ID
		})

		switch contest.Type {
		case codeforces.ContestTypeCF:
			data.points += scoreCF(probSubs, contest.Duration)
		case codeforces.ContestTypeICPC:
			points, penalty := scoreICPC(probSubs)
			data.points += points
			data.penalty += penalty
		case codeforces.ContestTypeIOI:
			return nil, ErrIOIContestUnsupported
		default:
			return nil, fmt.Errorf("contest %d type '%s': %w",
				contest.ID, contest.Type, ErrUnknownContestType)
		}
	}

	return &data, nil
}

// The last accepted submission counts, and every earlier attempt costs 50 points. The problem's
// value decreases each minute, but a solved problem always gives at least 30% of the max points.
// @param subs Submissions to a single problem in chronological order.
// @param duration Contest duration in seconds.
func scoreCF(subs []*codeforces.Submission, duration int) float32 {
	var points float32
	attempts := 0
	for _, s := range subs {
		if s.Verdict == "OK" {
			maxPoints := int(s.Problem.Points)
			minutes := s.RelativeTime / 60
			// Loses 1/250 of the max points per minute in a 2 hour contest, scaled by duration.
			decay := maxPoints * minutes * 2 * 60 * 60 / (250 * duration)
			points = float32(max(maxPoints*3/10, maxPoints-decay-50*attempts))
		}
		if countsAsAttempt(s) {
			attempts++
		}
	}
	return points
}

// The first accepted submission counts. The penalty is the minutes until it was submitted,
// plus 10 for every earlier attempt. Unsolved problems give no penalty.
// @param subs Submissions to a single problem in chronological order.
func scoreICPC(subs []*codeforces.Submission) (points float32, penalty int) {
	attempts := 0
	for _, s := range subs {
		if s.Verdict == "OK" {
			return 1, s.RelativeTime/60 + 10*attempts
		}
		if countsAsAttempt(s) {
			attempts++
		}
	}
	return 0, 0
}

// Compilation errors and submissions failing on the first test are not penalized.
func countsAsAttempt(s *codeforces.Submission) bool {
	return s.PassedTestCount > 0
}
