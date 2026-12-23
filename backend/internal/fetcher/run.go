package fetcher

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/yuqzii/codeforces-insights/internal/codeforces"
)

type ContestRunOptions struct {
	MaxContestAge     time.Duration
	MaxContestUpdates int
	ContestID         int
	RetryCount        int
}

type ContestRunResult struct {
	Total  int
	Failed int
}

func (f *fetcher) RunContests(ctx context.Context, opts ContestRunOptions) (ContestRunResult, error) {
	log.Println("Finding unfetched contests")
	contests, err := f.FindContestsToUpdate(ctx, opts.MaxContestAge)
	if err != nil {
		log.Printf("Failed to find contests to update: %v\n", err)
		return ContestRunResult{}, err
	}

	if opts.MaxContestUpdates != -1 && opts.MaxContestUpdates < len(contests) {
		contests = contests[:opts.MaxContestUpdates]
	}

	if opts.ContestID != -1 {
		contest, err := f.FindSpecificContest(ctx, opts.ContestID)
		if err != nil {
			log.Printf("Failed to find contest %d: %v", opts.ContestID, err)
			return ContestRunResult{}, err
		}

		contests = append(contests[:0], &contest)
	}

	result := ContestRunResult{Total: len(contests)}
	log.Printf("Starting fetching for %d contests\n", result.Total)
	curFail := 0
	for i := 0; i < len(contests); {
		contest := contests[i]
		err := f.FetchContest(ctx, contest)
		switch {
		case err == nil:
			log.Printf("Successfully fetched contest %d (%d/%d)\n", contest.ID, i+1, result.Total)
		case errors.Is(err, codeforces.ErrRatingChangesUnavailable):
			// Usually means contest was unrated, we can ignore this.
		case errors.Is(err, codeforces.ErrCFServerProblem):
			curFail++
			if curFail <= opts.RetryCount {
				log.Printf("Fetching contest %d failed, retrying: %v\n", contest.ID, err)
				continue
			}
			result.Failed++
			log.Printf("Fetching contest %d exceeded retry limit (%d): %v\n", contest.ID, opts.RetryCount, err)
		case errors.Is(err, ErrNoStandings):
			log.Printf("Fetched contest %d (%d/%d), but standings were not available\n", contest.ID, i+1, result.Total)
		default:
			result.Failed++
			log.Printf("Failed to fetch contest %d: %v\n", contest.ID, err)
		}

		i++
		curFail = 0
	}

	log.Printf("Fetched %d/%d contests", result.Total-result.Failed, result.Total)
	return result, nil
}
