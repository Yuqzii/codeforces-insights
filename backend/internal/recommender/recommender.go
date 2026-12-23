package recommender

import (
	"container/heap"
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/db"
)

type ProblemRepository interface {
	GetProblemsFromContests(ctx context.Context, ids []int) (map[int][]db.ContestProblem, error)
	// Should return all problems matching at least one tag.
	GetProblemsWithTags(ctx context.Context, tags []string, minRat, maxRat int) (
		[]codeforces.Problem, error)
}

type Request struct {
	Count               int
	MinRating           int
	MaxRating           int
	Lookback            int
	AcceptedSubmissions []codeforces.Submission
}

type recommender struct {
	probRepo ProblemRepository

	tagToIndex map[string]int
	mu         sync.RWMutex
}

func New(repo ProblemRepository) *recommender {
	return &recommender{
		probRepo:   repo,
		tagToIndex: make(map[string]int),
	}
}

var (
	errNoUnsolvedProblem    = errors.New("there are no unsolved problems for this contest")
	ErrNoUnsolvedProblems   = errors.New("there are no unsolved problems")
	ErrFindUnsolvedProblems = errors.New("finding unsolved problems")
	ErrHashSolvedProblems   = errors.New("hashing solved problems")
	ErrInvalidIndices       = errors.New("given problem indices are invalid")
)

func (r *recommender) Recommend(ctx context.Context, req Request) ([]*ProbWithScore, error) {
	subs := slices.Clone(req.AcceptedSubmissions)
	solvedByContest := r.findSolvedRecentContests(subs, req.Lookback)
	unsolved, err := r.findUnsolvedProblems(ctx, solvedByContest)
	if err != nil {
		return nil, err
	}
	if len(unsolved) == 0 {
		return nil, ErrNoUnsolvedProblems
	}

	allSolvedProbs := make([]*codeforces.Problem, len(subs))
	for i := range subs {
		allSolvedProbs[i] = &subs[i].Problem
	}
	solvedHashes, err := r.getSolvedProblemHashes(ctx, allSolvedProbs)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrHashSolvedProblems, err)
	}

	disallowedProbs := make(map[int64]struct{}, len(solvedHashes))
	for _, hash := range solvedHashes {
		disallowedProbs[hash] = struct{}{}
	}

	return r.recommendFromUnsolved(ctx, unsolved, disallowedProbs, req.Count, req.MinRating, req.MaxRating)
}

// Converts all the problems tags into a vector, and compares the direction of this vector
// to each vector of other problems with at least one tag in common to find the most similar problems.
// @param probs Slice containing problems that we want to find similar problems to.
// @param disallowedProbs Map of empty structs (effectively a set) containing hashes of problems
// to not recommend. E.g. problems the user has already solved.
// @param cnt Amount of problems to recommend.
// @param minRat Minimum rating of recommended problems.
// @param maxRat Maximum rating of recommended problems.
// @return A slice of length cnt, the recommended problems.
func (r *recommender) recommendFromUnsolved(ctx context.Context, probs []*codeforces.Problem,
	disallowedProbs map[int64]struct{}, cnt, minRat, maxRat int) ([]*ProbWithScore, error) {

	tags := make([]string, 0)
	for _, p := range probs {
		tags = append(tags, p.Tags...)
		disallowedProbs[p.Hash()] = struct{}{}
	}

	u := r.tagsToVec(tags)

	// Remove duplicate tags
	slices.Sort(tags)
	tags = slices.Compact(tags)

	allProbs, err := r.probRepo.GetProblemsWithTags(ctx, tags, minRat, maxRat)
	if err != nil {
		return nil, fmt.Errorf("getting problems with tags '%s': %w", tags, err)
	}

	pq := make(probPQ, 0, cnt)
	heap.Init(&pq)

	for _, prob := range allProbs {
		_, isDisallowed := disallowedProbs[prob.Hash()]
		if isDisallowed {
			continue
		}

		v := r.problemToVec(&prob)
		score := similarity(&u, v) * sigmoid(float64(prob.ContestID))

		ps := ProbWithScore{
			Score:   score,
			Problem: &prob,
		}

		heap.Push(&pq, &ps)
		// Make sure we only keep cnt best.
		if pq.Len() > cnt {
			heap.Pop(&pq)
		}
	}

	return pq, nil
}

// @param solvedByContest Map with key as contest ID and value as slice of problems.
// This should generally be the output of findSolvedRecentContests.
func (r *recommender) findUnsolvedProblems(ctx context.Context,
	solvedByContest map[int][]*codeforces.Problem) ([]*codeforces.Problem, error) {

	unsolved := make([]*codeforces.Problem, 0, len(solvedByContest))

	for contestID, probs := range solvedByContest {
		indices := make([]string, 0)
		for _, p := range probs {
			indices = append(indices, p.Index)
		}

		unsolvedProb, err := r.findFirstUnsolvedProblem(ctx, contestID, indices)
		if err != nil {
			if errors.Is(err, errNoUnsolvedProblem) {
				continue
			}

			if errors.Is(err, db.ErrNoProblemsForContests) {
				log.Printf("Couldn't find problems from contest %d: %v\n", contestID, err)
				continue
			}

			return nil, fmt.Errorf("%w: %w", ErrFindUnsolvedProblems, err)
		}

		unsolved = append(unsolved, unsolvedProb)
	}

	return unsolved, nil
}

func (r *recommender) findSolvedRecentContests(subs []codeforces.Submission,
	lookback int) map[int][]*codeforces.Problem {

	// Sort submissions in descending order of submission time.
	slices.SortFunc(subs, func(a, b codeforces.Submission) int {
		return b.Timestamp - a.Timestamp
	})

	probsByContest := make(map[int][]*codeforces.Problem, lookback)
	for i := range subs {
		if subs[i].Author.ParticipantType != "CONTESTANT" {
			// Submission was not in contest.
			continue
		}

		s, contestStored := probsByContest[subs[i].ContestID]
		if contestStored {
			s = append(s, &subs[i].Problem)
			probsByContest[subs[i].ContestID] = s
		} else {
			if len(probsByContest) >= lookback {
				break
			} else {
				s = make([]*codeforces.Problem, 1)
				s[0] = &subs[i].Problem
				probsByContest[subs[i].ContestID] = s
			}
		}
	}

	return probsByContest
}

func (r *recommender) getSolvedProblemHashes(ctx context.Context, probs []*codeforces.Problem) ([]int64, error) {
	contestIDs := make([]int, 0)
	for _, p := range probs {
		contestIDs = append(contestIDs, p.ContestID)
	}

	probsByContest, err := r.probRepo.GetProblemsFromContests(ctx, contestIDs)
	if err != nil {
		return nil, fmt.Errorf("getting problems from contests %v: %w", contestIDs, err)
	}

	hashes := make([]int64, 0, len(probs))

	for _, p := range probs {
		actualProbs, ok := probsByContest[p.ContestID]
		if !ok {
			// A solved problem is not stored in DB, could mean the problem is from a gym.
			// Should be fine to ignore, as any valid problem for recommendation should have been
			// returned anyways.
			continue
		}

		// Find actual problem index.
		j := sort.Search(len(actualProbs), func(i int) bool {
			return actualProbs[i].ContestIndex >= p.Index
		})

		if j < len(actualProbs) && actualProbs[j].ContestIndex == p.Index {
			hashes = append(hashes, actualProbs[j].Problem.Hash())
		}
	}

	return hashes, nil
}

// _𜰾𜰱‾ used as a scalar by contestID such that newer problems gets recommended more
func sigmoid(x float64) float64 {
	const (
		inflection float64 = 1500
		growth     float64 = 500
	)
	return 1.0 / (1.0 + math.Exp(-(x-inflection)/growth))
}

// @param indices Slice of the indices of the solved problems for the contest.
func (r *recommender) findFirstUnsolvedProblem(ctx context.Context, contestID int,
	indices []string) (*codeforces.Problem, error) {

	probMap, err := r.probRepo.GetProblemsFromContests(ctx, []int{contestID})
	if err != nil {
		return nil, fmt.Errorf("getting problems to contest %d: %w", contestID, err)
	}
	allProbs := probMap[contestID]

	if len(indices) > len(allProbs) {
		return nil, ErrInvalidIndices
	}

	// Sort problems by index (A, B, C, D1, D2, ...).
	slices.SortFunc(allProbs, func(a, b db.ContestProblem) int {
		return strings.Compare(a.ContestIndex, b.ContestIndex)
	})
	slices.Sort(indices)

	for i := range indices {
		if indices[i] != allProbs[i].ContestIndex {
			return &allProbs[i].Problem, nil
		}
	}

	if len(indices) == len(allProbs) {
		return nil, errNoUnsolvedProblem
	}

	return &allProbs[len(indices)].Problem, nil
}

func (r *recommender) getIdxOfTag(tag string) int {
	r.mu.RLock()
	idx, ok := r.tagToIndex[tag]
	r.mu.RUnlock()
	if ok {
		return idx
	}

	r.mu.Lock()
	idx, ok = r.tagToIndex[tag]
	// Recheck existence ir case another goroutine already gave it an index,
	// while we were acquiring the lock.
	if !ok {
		idx = len(r.tagToIndex)
		r.tagToIndex[tag] = idx
	}
	r.mu.Unlock()

	return idx
}
