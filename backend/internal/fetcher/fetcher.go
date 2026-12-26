package fetcher

import (
	"context"
	"errors"
	"time"

	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/db"
)

var ErrNoRatingInfo = errors.New("no rating info exists for this contest")

type fetcher struct {
	contestProvider ContestProvider
	contestRepo     ContestRepository
	problemProvider ProblemProvider
	problemRepo     ProblemRepository
	tx              db.TxManager
}

type ContestProvider interface {
	GetContests(context.Context) ([]codeforces.Contest, error)
	GetContestStandings(ctx context.Context, id int) (*codeforces.Standings, error)
	GetContestRatingChanges(ctx context.Context, id int) ([]codeforces.RatingChange, error)
}

type ContestRepository interface {
	UpsertContestTx(context.Context, db.Querier, *codeforces.Contest) (id int, err error)
	UpsertContest(context.Context, *codeforces.Contest) (id int, err error)
	InsertContestResultsTx(context.Context, db.Querier, []codeforces.Contestant, int) error
	UpsertContestProblemsTx(context.Context, db.Querier, []codeforces.Problem, int) error
	ContestsExists(context.Context, []int) (existingIDs map[int]struct{}, err error)
	FindStaleContests(context.Context, time.Duration) (ids []int, err error)
}

type ProblemProvider interface {
	GetProblems(context.Context) ([]codeforces.Problem, error)
}

type ProblemRepository interface {
	UpsertProblemsBatch(context.Context, []codeforces.Problem) (int64, error)
}

func New(contestProvider ContestProvider, contestRepo ContestRepository,
	problemProvider ProblemProvider, problemRepo ProblemRepository, tx db.TxManager) *fetcher {

	return &fetcher{
		contestProvider: contestProvider,
		contestRepo:     contestRepo,
		problemProvider: problemProvider,
		problemRepo:     problemRepo,
		tx:              tx,
	}
}
