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

type RatingChangesProvider interface {
	GetRatingChanges(ctx context.Context, handle string) ([]codeforces.RatingChange, error)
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
	ratings  RatingChangesProvider
	contests ContestsProvider
	results  ResultsProvider
}

func NewTracker(
	subsProvider SubmissionsProvider,
	ratingsProvider RatingChangesProvider,
	contestProvider ContestsProvider,
	resultsProvider ResultsProvider,
) *VirtualTracker {
	return &VirtualTracker{
		subs:     subsProvider,
		ratings:  ratingsProvider,
		contests: contestProvider,
		results:  resultsProvider,
	}
}

type VirtualCalculationData struct {
	contestID int
	points    float32
	penalty   int // Only useful for ICPC type contests.
	startTime int // When the user started the virtual contest.
}

type VirtualPerformance struct {
	ContestID     int  `json:"contestId"`
	Performance   int  `json:"performance"`
	RatingDelta   int  `json:"ratingDelta"`
	VirtualRating int  `json:"virtualRating"` // Rating after the contest.
	Timestamp     int  `json:"timestamp"`     // Start time for virtual, rating update time for official.
	IsVirtual     bool `json:"isVirtual"`
	Rank          int  `json:"rank"` // Best rank among ties, as displayed by Codeforces.
}

var (
	ErrUnknownContestType    = errors.New("unknown contest type")
	ErrIOIContestUnsupported = errors.New("IOI-type contests are currently not supported")
	errNoContestants         = errors.New("no stored contestants")
	errNoKnownScores         = errors.New("no known scores")
)

// Calculates the user's performance and virtual rating timeline starting from their first virtual
// contest, including subsequent official contests in chronological order. The timeline starts from
// the user's official rating right before their first virtual contest (or stats.InitialRating if
// unrated), and each contest's delta is calculated from the running virtual rating.
// Virtual contests where no contestant has a known score are left out, as the user can't be ranked.
func (vt *VirtualTracker) CalculatePerformances(ctx context.Context, handle string) (
	[]VirtualPerformance, error,
) {
	virtuals, err := vt.findVirtualContests(ctx, handle)
	if err != nil {
		return nil, fmt.Errorf("checking virtual contests: %w", err)
	}
	if len(virtuals) == 0 {
		return []VirtualPerformance{}, nil
	}

	official, err := vt.ratings.GetRatingChanges(ctx, handle)
	if err != nil && !errors.Is(err, codeforces.ErrNoRating) {
		return nil, fmt.Errorf("getting official rating changes: %w", err)
	}

	return vt.buildTimeline(ctx, virtuals, official)
}

func (vt *VirtualTracker) buildTimeline(
	ctx context.Context, virtuals []*VirtualCalculationData, official []codeforces.RatingChange,
) ([]VirtualPerformance, error) {
	perfs := make([]VirtualPerformance, 0, len(virtuals))
	rating := stats.InitialRating

	for _, data := range virtuals {
		for len(official) > 0 && official[0].Timestamp <= data.startTime {
			if len(perfs) == 0 {
				rating = official[0].NewRating
			} else {
				var err error
				perfs, rating, err = vt.appendOfficial(ctx, perfs, official[0], rating)
				if err != nil {
					return nil, err
				}
			}
			official = official[1:]
		}

		perf, err := vt.virtualPerformance(ctx, data, rating)
		if err != nil {
			if errors.Is(err, errNoKnownScores) {
				log.Printf("skipping virtual contest %d: %v\n", data.contestID, err)
				continue
			}
			return nil, err
		}
		rating = perf.VirtualRating
		perfs = append(perfs, perf)
	}

	if len(perfs) > 0 {
		for _, off := range official {
			var err error
			perfs, rating, err = vt.appendOfficial(ctx, perfs, off, rating)
			if err != nil {
				return nil, err
			}
		}
	}

	return perfs, nil
}

func (vt *VirtualTracker) appendOfficial(
	ctx context.Context, perfs []VirtualPerformance, off codeforces.RatingChange, rating int,
) ([]VirtualPerformance, int, error) {
	perf, err := vt.officialPerformance(ctx, off, rating)
	if err != nil {
		if errors.Is(err, errNoContestants) {
			log.Printf("skipping official contest %d: %v\n", off.ContestID, err)
			return perfs, rating, nil
		}
		return nil, 0, err
	}
	return append(perfs, perf), perf.VirtualRating, nil
}

func (vt *VirtualTracker) virtualPerformance(
	ctx context.Context, data *VirtualCalculationData, rating int,
) (VirtualPerformance, error) {
	// TODO: Currently this runs two db queries per virtual contest.
	// It would be better to have more specialised queries returning less data,
	// such that we could have only a couple queries returning all the data for every contest.
	contestants, contest, err := vt.results.GetContestResults(ctx, data.contestID)
	if err != nil {
		return VirtualPerformance{}, fmt.Errorf(
			"getting results for contest %d: %w", data.contestID, err)
	}

	bestRank, worstRank, ok := virtualRank(data, contestants)
	if !ok {
		return VirtualPerformance{}, errNoKnownScores
	}

	seed := stats.CalculateSeed(contestants, contest)
	inc := seed.EstimateInc(contestants)
	delta := seed.CalculateOutsiderRatingDelta(worstRank, rating, inc)
	return VirtualPerformance{
		ContestID:     data.contestID,
		Performance:   seed.CalculateOutsiderPerformance(bestRank),
		RatingDelta:   delta,
		VirtualRating: rating + delta,
		Timestamp:     data.startTime,
		IsVirtual:     true,
		Rank:          bestRank,
	}, nil
}

func (vt *VirtualTracker) officialPerformance(
	ctx context.Context, off codeforces.RatingChange, rating int,
) (VirtualPerformance, error) {
	contestants, contest, err := vt.results.GetContestResults(ctx, off.ContestID)
	if err != nil {
		return VirtualPerformance{}, fmt.Errorf(
			"getting results for contest %d: %w", off.ContestID, err)
	}
	if len(contestants) == 0 {
		return VirtualPerformance{}, errNoContestants
	}

	tied := 0
	for i := range contestants {
		if contestants[i].Rank == off.Rank {
			tied++
		}
	}
	worstRank := off.Rank + max(tied-1, 0)

	seed := stats.CalculateSeed(contestants, contest)
	inc := seed.EstimateInc(contestants)
	delta := seed.CalculateRatingDelta(worstRank, rating, off.OldRating, inc)
	return VirtualPerformance{
		ContestID:     off.ContestID,
		Performance:   seed.CalculatePerformance(off.Rank, off.OldRating),
		RatingDelta:   delta,
		VirtualRating: rating + delta,
		Timestamp:     off.Timestamp,
		IsVirtual:     false,
		Rank:          off.Rank,
	}, nil
}

// Finds the best and worst rank among everyone with the same score as the virtual participant,
// themself included. Codeforces displays the best rank, but calculates deltas from the worst.
// Contestants with unknown scores are ignored when comparing scores, while stored ranks still
// account for them. Returns false if no contestant has a known score.
func virtualRank(data *VirtualCalculationData, contestants []codeforces.Contestant) (
	best, worst int, ok bool,
) {
	best, worst = len(contestants)+1, len(contestants)+1
	points := float64(data.points)
	tiedRank := 0
	for i := range contestants {
		c := &contestants[i]
		if c.Points == nil || c.Penalty == nil {
			continue
		}
		ok = true
		// Positive if the virtual participant did better than c.
		diff := cmp.Or(cmp.Compare(points, *c.Points), cmp.Compare(*c.Penalty, data.penalty))
		if diff >= 0 {
			best = min(best, c.Rank)
		}
		if diff == 0 {
			tiedRank = c.Rank
		} else if diff > 0 {
			worst = min(worst, c.Rank)
		}
	}
	if tiedRank > 0 {
		tied := 0
		for i := range contestants {
			if contestants[i].Rank == tiedRank {
				tied++
			}
		}
		worst = min(worst, tiedRank+tied)
	}
	return best, worst, ok
}

// Finds all the times the user has participated in a virtual contest and made at least one
// submission, along with the data necessary for calculating their final rank.
// Sorted by when the user started the contests.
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

		data.startTime = subsInContest[contests[i].ID][0].Author.StartTime
		result = append(result, data)
	}

	slices.SortFunc(result, func(a, b *VirtualCalculationData) int {
		return a.startTime - b.startTime
	})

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
