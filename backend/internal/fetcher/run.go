package fetcher

import (
	"context"
	"errors"
	"time"

	"github.com/yuqzii/codeforces-insights/internal/codeforces"
)

type ContestFetcher interface {
	FindContestsToUpdate(context.Context, time.Duration) ([]*codeforces.Contest, error)
	FindSpecificContest(context.Context, int) (codeforces.Contest, error)
	FetchContest(context.Context, *codeforces.Contest) error
}

type ContestRunOptions struct {
	MaxContestAge     time.Duration
	MaxContestUpdates int
	ContestID         int
	RetryCount        int
}

func RunContests(ctx context.Context, f ContestFetcher, opts ContestRunOptions, logf func(string, ...any)) error {
	logf("Finding unfetched contests")
	contests, err := f.FindContestsToUpdate(ctx, opts.MaxContestAge)
	if err != nil {
		logf("Failed to find contests to update: %v\n", err)
		return err
	}

	if opts.MaxContestUpdates != -1 && opts.MaxContestUpdates < len(contests) {
		contests = contests[:opts.MaxContestUpdates]
	}

	if opts.ContestID != -1 {
		contest, err := f.FindSpecificContest(ctx, opts.ContestID)
		if err != nil {
			logf("Failed to find contest %d: %v", opts.ContestID, err)
			return err
		}

		contests = append(contests[:0], &contest)
	}

	logf("Starting fetching for %d contests\n", len(contests))
	failCnt := 0
	curFail := 0
	for i := 0; i < len(contests); {
		contest := contests[i]
		err := f.FetchContest(ctx, contest)
		switch {
		case err == nil:
			logf("Successfully fetched contest %d (%d/%d)\n", contest.ID, i+1, len(contests))
		case errors.Is(err, codeforces.ErrRatingChangesUnavailable):
			// Usually means contest was unrated, we can ignore this.
		case errors.Is(err, codeforces.ErrCFServerProblem):
			curFail++
			if curFail <= opts.RetryCount {
				logf("Fetching contest %d failed, retrying: %v\n", contest.ID, err)
				continue
			}
			failCnt++
			logf("Fetching contest %d exceeded retry limit (%d): %v\n", contest.ID, opts.RetryCount, err)
		case errors.Is(err, ErrNoStandings):
			logf("Fetched contest %d (%d/%d), but standings were not available\n", contest.ID, i+1, len(contests))
		default:
			failCnt++
			logf("Failed to fetch contest %d: %v\n", contest.ID, err)
		}

		i++
		curFail = 0
	}

	logf("Fetched %d/%d contests", len(contests)-failCnt, len(contests))
	return nil
}
