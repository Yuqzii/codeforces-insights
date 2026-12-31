package fetcher

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/db"
)

type fakeContestProvider struct {
	list      func() ([]codeforces.Contest, error)
	standings func(int) (*codeforces.Standings, error)
	ratings   func(int) ([]codeforces.RatingChange, error)
}

func (f fakeContestProvider) GetContests(context.Context) ([]codeforces.Contest, error) {
	return f.list()
}

func (f fakeContestProvider) GetContestStandings(
	_ context.Context, id int,
) (*codeforces.Standings, error) {
	return f.standings(id)
}

func (f fakeContestProvider) GetContestRatingChanges(_ context.Context, id int) ([]codeforces.RatingChange, error) {
	return f.ratings(id)
}

type fakeContestRepository struct {
	upsert         func(*codeforces.Contest) (int, error)
	upsertTx       func(db.Querier, *codeforces.Contest) (int, error)
	insert         func(db.Querier, []codeforces.Contestant, int) error
	upsertProblems func(db.Querier, []codeforces.Problem, int) error
	existing       func([]int) (map[int]struct{}, error)
	findStale      func(time.Duration) ([]int, error)
}

func (f fakeContestRepository) UpsertContest(_ context.Context, c *codeforces.Contest) (int, error) {
	return f.upsert(c)
}

func (f fakeContestRepository) UpsertContestTx(_ context.Context, q db.Querier, c *codeforces.Contest) (int, error) {
	return f.upsertTx(q, c)
}

func (f fakeContestRepository) InsertContestResultsTx(_ context.Context, q db.Querier, rows []codeforces.Contestant, id int) error {
	return f.insert(q, rows, id)
}

func (f fakeContestRepository) UpsertContestProblemsTx(
	_ context.Context, q db.Querier, problems []codeforces.Problem, id int,
) error {
	return f.upsertProblems(q, problems, id)
}

func (f fakeContestRepository) ContestsExists(_ context.Context, ids []int) (map[int]struct{}, error) {
	return f.existing(ids)
}

func (f fakeContestRepository) FindStaleContests(_ context.Context, age time.Duration) ([]int, error) {
	return f.findStale(age)
}

type fakeTxManager func(context.Context, func(db.Querier) error) error

func (f fakeTxManager) WithTx(ctx context.Context, run func(db.Querier) error) error {
	return f(ctx, run)
}

type fakeQuerier struct{ db.Querier }

func TestFetchContestWithoutCompleteResults(t *testing.T) {
	upsertErr := errors.New("upsert failed")
	for _, tt := range []struct {
		name         string
		old          bool
		standingsErr error
		ratingsErr   error
		upsertErr    error
		wantErr      error
		wantUpsert   bool
		wantProblems bool
	}{
		{name: "old contest with missing standings", old: true, standingsErr: codeforces.ErrContestNotFound, wantErr: ErrNoStandings, wantUpsert: true},
		{name: "new contest with missing standings", standingsErr: codeforces.ErrContestNotFound, wantErr: codeforces.ErrContestNotFound},
		{name: "unrated contest", ratingsErr: codeforces.ErrRatingChangesUnavailable, wantUpsert: true, wantProblems: true},
		{name: "old contest with no rating info", old: true, wantUpsert: true, wantProblems: true},
		{name: "new contest with no rating info", wantErr: ErrNoRatingInfo},
		{name: "upsert error for missing standings", old: true, standingsErr: codeforces.ErrContestNotFound, upsertErr: upsertErr, wantErr: upsertErr, wantUpsert: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			contest := codeforces.Contest{ID: 23, StartTime: time.Now()}
			if tt.old {
				contest.StartTime = contest.StartTime.Add(-30 * 24 * time.Hour)
			}
			problems := []codeforces.Problem{{ContestID: 23, Index: "A", Name: "Watermelon"}}
			provider := fakeContestProvider{
				standings: func(id int) (*codeforces.Standings, error) {
					require.Equal(t, contest.ID, id)
					return &codeforces.Standings{Problems: problems}, tt.standingsErr
				},
				ratings: func(id int) ([]codeforces.RatingChange, error) {
					require.NoError(t, tt.standingsErr, "ratings fetched without standings")
					require.Equal(t, contest.ID, id)
					return []codeforces.RatingChange{{Handle: "tourist", NewRating: 1500}}, tt.ratingsErr
				},
			}
			upserts := 0
			upsert := func(c *codeforces.Contest) (int, error) {
				require.Same(t, &contest, c)
				upserts++
				return 42, tt.upsertErr
			}
			var savedProblems []codeforces.Problem
			repo := fakeContestRepository{
				upsert: upsert,
				upsertTx: func(_ db.Querier, c *codeforces.Contest) (int, error) {
					return upsert(c)
				},
				insert: func(_ db.Querier, rows []codeforces.Contestant, _ int) error {
					require.Empty(t, rows)
					return nil
				},
				upsertProblems: func(_ db.Querier, problems []codeforces.Problem, id int) error {
					require.Equal(t, 42, id)
					savedProblems = problems
					return nil
				},
			}
			tx := fakeTxManager(func(_ context.Context, run func(db.Querier) error) error {
				return run(nil)
			})
			f := New(provider, repo, nil, nil, tx)
			require.ErrorIs(t, f.FetchContest(t.Context(), &contest), tt.wantErr)
			if tt.wantUpsert {
				require.Equal(t, 1, upserts)
			} else {
				require.Zero(t, upserts)
			}
			if tt.wantProblems {
				require.Equal(t, problems, savedProblems)
			} else {
				require.Empty(t, savedProblems)
			}
		})
	}
}

func TestFetchContestSavesMergedResultsInTransaction(t *testing.T) {
	ctx := t.Context()
	contest := codeforces.Contest{ID: 23}
	standings := &codeforces.Standings{
		Contestants: []codeforces.Contestant{
			{Rank: 2, Points: new(500.0), MemberHandles: []string{"tourist"}},
		},
		Problems: []codeforces.Problem{{ContestID: 23, Index: "A", Points: 500}},
	}
	ratings := []codeforces.RatingChange{{Rank: 1, OldRating: 1600, NewRating: 1700, Handle: "tourist"}}
	provider := fakeContestProvider{
		standings: func(id int) (*codeforces.Standings, error) {
			require.Equal(t, contest.ID, id)
			return standings, nil
		},
		ratings: func(id int) ([]codeforces.RatingChange, error) {
			require.Equal(t, contest.ID, id)
			return ratings, nil
		},
	}
	q := &fakeQuerier{}
	var calls []string
	repo := fakeContestRepository{
		upsertTx: func(gotQ db.Querier, c *codeforces.Contest) (int, error) {
			calls = append(calls, "upsert")
			require.Same(t, q, gotQ)
			require.Same(t, &contest, c)
			return 42, nil
		},
		insert: func(gotQ db.Querier, rows []codeforces.Contestant, id int) error {
			calls = append(calls, "insert")
			require.Same(t, q, gotQ)
			require.Equal(t, 42, id)
			require.Equal(t, []codeforces.Contestant{{
				Rank: 1, Points: new(500.0), OldRating: 1600, NewRating: 1700, MemberHandles: []string{"tourist"},
			}}, rows)
			return nil
		},
		upsertProblems: func(gotQ db.Querier, problems []codeforces.Problem, id int) error {
			calls = append(calls, "upsert problems")
			require.Same(t, q, gotQ)
			require.Equal(t, 42, id)
			require.Equal(t, standings.Problems, problems)
			return nil
		},
	}
	tx := fakeTxManager(func(gotCtx context.Context, run func(db.Querier) error) error {
		require.Equal(t, ctx, gotCtx)
		calls = append(calls, "transaction started")
		err := run(q)
		calls = append(calls, "transaction finished")
		return err
	})
	f := New(provider, repo, nil, nil, tx)
	require.NoError(t, f.FetchContest(ctx, &contest))
	require.Equal(t, []string{
		"transaction started", "upsert", "insert", "upsert problems", "transaction finished",
	}, calls)
}

func TestFindContestsToUpdate(t *testing.T) {
	missing := codeforces.Contest{ID: 1, Phase: "FINISHED"}
	stale := codeforces.Contest{ID: 2, Phase: "FINISHED"}
	current := codeforces.Contest{ID: 3, Phase: "FINISHED"}
	upcoming := codeforces.Contest{ID: 4, Phase: "BEFORE"}
	provider := fakeContestProvider{
		list: func() ([]codeforces.Contest, error) {
			return []codeforces.Contest{missing, stale, current, upcoming}, nil
		},
	}
	repo := fakeContestRepository{
		existing: func(ids []int) (map[int]struct{}, error) {
			require.ElementsMatch(t, []int{1, 2, 3}, ids)
			return map[int]struct{}{2: {}, 3: {}}, nil
		},
		findStale: func(age time.Duration) ([]int, error) {
			require.Equal(t, time.Hour, age)
			return []int{5, 4, 2}, nil
		},
	}
	f := New(provider, repo, nil, nil, nil)
	contests, err := f.FindContestsToUpdate(t.Context(), time.Hour)
	require.NoError(t, err)
	require.Equal(t, []*codeforces.Contest{&missing, &stale}, contests)
}

func TestFindSpecificContest(t *testing.T) {
	contest := codeforces.Contest{ID: 42, Phase: "BEFORE"}
	provider := fakeContestProvider{
		list: func() ([]codeforces.Contest, error) {
			return []codeforces.Contest{{ID: 1, Phase: "FINISHED"}, contest}, nil
		},
	}
	f := New(provider, nil, nil, nil, nil)
	got, err := f.FindSpecificContest(t.Context(), 42)
	require.NoError(t, err)
	require.Equal(t, contest, got)

	got, err = f.FindSpecificContest(t.Context(), 404)
	require.ErrorIs(t, err, ErrContestNotInList)
	require.Empty(t, got)
}
