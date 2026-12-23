package performance

import (
	"context"
	"errors"
	"slices"

	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/stats"
)

type ContestResultsProvider interface {
	GetContestResults(ctx context.Context, id int) (
		[]codeforces.Contestant, *codeforces.Contest, error)
	GetContestResultsFromHandle(ctx context.Context, handle string) (
		[]codeforces.Contestant, error)
}

type Result struct {
	Rating    int `json:"rating"`
	Timestamp int `json:"timestamp"`
}

type Coordinator struct {
	jobs chan job
	crp  ContestResultsProvider
}

type job struct {
	ctx context.Context
	chn chan<- jobResult

	contestID int
	rank      int
	rating    int
	timestamp int
}

type jobResult struct {
	rating    int
	timestamp int
	err       error
}

func New(crp ContestResultsProvider, jobsBuffer int, workers int) *Coordinator {
	c := &Coordinator{
		jobs: make(chan job, jobsBuffer),
		crp:  crp,
	}

	for range workers {
		go c.worker()
	}

	return c
}

func (c *Coordinator) Calculate(
	ctx context.Context, handle string, ratings []codeforces.RatingChange,
) ([]Result, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	corrected := slices.Clone(ratings)
	idToRat := make(map[int]*codeforces.RatingChange, len(corrected))
	for i := range corrected {
		idToRat[corrected[i].ContestID] = &corrected[i]
	}

	results, err := c.crp.GetContestResultsFromHandle(ctx, handle)
	if err != nil {
		return nil, err
	}

	// Update ratings with the correct rank that we store.
	for _, r := range results {
		if rating, ok := idToRat[r.ContestID]; ok {
			rating.Rank = r.Rank
		}
	}

	perf := make([]Result, 0, len(corrected))
	resChan := make(chan jobResult, len(corrected))
	for i := range corrected {
		c.addJob(ctx, &corrected[i], resChan)
	}

	for range corrected {
		select {
		case res := <-resChan:
			if res.err != nil {
				return nil, res.err
			}
			perf = append(perf, Result{
				Rating:    res.rating,
				Timestamp: res.timestamp,
			})
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	return perf, nil
}

func (c *Coordinator) addJob(ctx context.Context, r *codeforces.RatingChange, resChan chan<- jobResult) {
	c.jobs <- job{
		ctx:       ctx,
		chn:       resChan,
		contestID: r.ContestID,
		rank:      r.Rank,
		rating:    r.OldRating,
		timestamp: r.Timestamp,
	}
}

func (c *Coordinator) worker() {
	for j := range c.jobs {
		c.runJob(j)
	}
}

func (c *Coordinator) runJob(j job) {
	select {
	case <-j.ctx.Done():
		return
	default:
	}

	contestants, contest, err := c.crp.GetContestResults(j.ctx, j.contestID)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			select {
			case j.chn <- jobResult{err: err}:
			case <-j.ctx.Done():
			}
		}
		return
	}

	seed := stats.CalculateSeed(contestants, contest)
	perf := seed.CalculatePerformance(j.rank, j.rating)

	select {
	case j.chn <- jobResult{
		rating:    perf,
		timestamp: j.timestamp,
	}:
	case <-j.ctx.Done():
	}
}
