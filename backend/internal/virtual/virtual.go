package virtual

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/stats"
)

type SubmissionsProvider interface {
	GetSubmissions(ctx context.Context, handle string) ([]codeforces.Submission, error)
}

type ContestsProvider interface {
	ContestsWithIDs(ctx context.Context, ids []int) ([]codeforces.Contest, error)
}

type ResultsProvider interface {
	GetContestResults(ctx context.Context, id int) (
		[]codeforces.Contestant, *codeforces.Contest, error)
}

type VirtualTracker struct {
	subs     SubmissionsProvider
	contests ContestsProvider
	results  ResultsProvider
}

func NewTracker(
	subsProvider SubmissionsProvider,
	contestProvider ContestsProvider,
	resultsProvider ResultsProvider,
) *VirtualTracker {
	return &VirtualTracker{
		subs:     subsProvider,
		contests: contestProvider,
		results:  resultsProvider,
	}
}

type VirtualCalculationData struct {
	contestID int
	points    float32
	penalty   int // Only useful for ICPC type contests.
}

type VirtualPerformance struct {
	ContestID   int `json:"contestId"`
	Performance int `json:"performance"`
}

var (
	ErrUnknownContestType    = errors.New("unknown contest type")
	ErrIOIContestUnsupported = errors.New("IOI-type contests are currently not supported")
)

// Calculates the user's performance in each of their virtual contests. Contests where no
// contestant has a known score are left out, as the user can't be ranked in them.
func (vt *VirtualTracker) CalculatePerformances(ctx context.Context, handle string) (
	[]VirtualPerformance, error,
) {
	virtuals, err := vt.findVirtualContests(ctx, handle)
	if err != nil {
		return nil, fmt.Errorf("checking virtual contests: %w", err)
	}

	perfs := make([]VirtualPerformance, 0, len(virtuals))
	for _, data := range virtuals {
		// TODO: Currently this runs two db queries per virtual contest.
		// It would be better to have more specialised queries returning less data,
		// such that we could have only a couple queries returning all the data for every contest.
		contestants, contest, err := vt.results.GetContestResults(ctx, data.contestID)
		if err != nil {
			return nil, fmt.Errorf("getting results for contest %d: %w", data.contestID, err)
		}

		rank, ok := virtualRank(data, contestants)
		if !ok {
			log.Printf("skipping virtual contest %d: no known scores\n", data.contestID)
			continue
		}

		seed := stats.CalculateSeed(contestants, contest)
		perfs = append(perfs, VirtualPerformance{
			ContestID:   data.contestID,
			Performance: seed.CalculateOutsiderPerformance(rank),
		})
	}

	return perfs, nil
}

// Finds the best rank among the contestants that the virtual participant ties or beats.
// Contestants with unknown scores are ignored, but the stored ranks still account for them.
// Returns false if no contestant has a known score.
func virtualRank(data *VirtualCalculationData, contestants []codeforces.Contestant) (int, bool) {
	rank, ok := len(contestants)+1, false
	points := float64(data.points)
	for i := range contestants {
		c := &contestants[i]
		if c.Points == nil || c.Penalty == nil {
			continue
		}
		ok = true
		if points > *c.Points || (points == *c.Points && data.penalty <= *c.Penalty) {
			rank = min(rank, c.Rank)
		}
	}
	return rank, ok
}

// Finds all the times the user has participated in a virtual contest and made at least one
// submission, along with the data necessary for calculating their final rank.
func (vt *VirtualTracker) findVirtualContests(ctx context.Context, handle string) (
	[]*VirtualCalculationData, error,
) {
	allSubs, err := vt.subs.GetSubmissions(ctx, handle)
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

	contests, err := vt.contests.ContestsWithIDs(ctx, contestIDs)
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
			data.points += scoreCF(probSubs, cmp.Or(contest.ScoringDuration, contest.Duration))
		case codeforces.ContestTypeICPC:
			points, penalty := scoreICPC(probSubs, icpcAttemptPenalty(contest))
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
// plus attemptPenalty for every earlier attempt. Unsolved problems give no penalty.
// Problems are worth 1 point unless Codeforces provides a value, which only a few contests have.
// @param subs Submissions to a single problem in chronological order.
// @param attemptPenalty Penalty minutes per earlier attempt.
func scoreICPC(subs []*codeforces.Submission, attemptPenalty int) (points float32, penalty int) {
	attempts := 0
	for _, s := range subs {
		if s.Verdict == "OK" {
			return cmp.Or(s.Problem.Points, 1), s.RelativeTime/60 + attemptPenalty*attempts
		}
		if countsAsAttempt(s) {
			attempts++
		}
	}
	return 0, 0
}

// Returns the penalty minutes per wrong attempt in an ICPC type contest.
// Codeforces lowered it from 20 to 10 on 2018-07-09 (https://codeforces.com/blog/entry/60496),
// but longer contests still use 20. The API does not provide the value.
func icpcAttemptPenalty(contest *codeforces.Contest) int {
	changed := time.Date(2018, time.July, 9, 0, 0, 0, 0, time.UTC)
	if !contest.StartTime.Before(changed) && contest.Duration <= 150*60 {
		return 10
	}
	return 20
}

// Compilation errors and submissions failing on the first test are not penalized.
func countsAsAttempt(s *codeforces.Submission) bool {
	return s.PassedTestCount > 0
}
