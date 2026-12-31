package fetcher

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/db"
)

func TestRunContestsSelection(t *testing.T) {
	for _, tt := range []struct {
		name          string
		limit         int
		specificID    int
		wantListCalls int
		wantFetched   []int
	}{
		{"capped", 1, -1, 1, []int{1}},
		{"specific overrides zero cap", 0, 3, 2, []int{3}},
		{"zero cap", 0, -1, 1, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var listCalls, staleCalls int
			var fetched []int
			provider := fakeContestProvider{
				list: func() ([]codeforces.Contest, error) {
					require.Equal(t, listCalls, staleCalls)
					listCalls++
					return []codeforces.Contest{
						{ID: 1, Phase: "FINISHED"},
						{ID: 2, Phase: "FINISHED"},
						{ID: 3, Phase: "BEFORE"},
					}, nil
				},
				standings: func(id int) (*codeforces.Standings, error) {
					require.Equal(t, tt.wantListCalls, listCalls)
					fetched = append(fetched, id)
					return &codeforces.Standings{}, nil
				},
				ratings: func(int) ([]codeforces.RatingChange, error) {
					return nil, codeforces.ErrRatingChangesUnavailable
				},
			}
			repo := fakeContestRepository{
				existing: func(ids []int) (map[int]struct{}, error) {
					require.ElementsMatch(t, []int{1, 2}, ids)
					return map[int]struct{}{2: {}}, nil
				},
				findStale: func(age time.Duration) ([]int, error) {
					require.Equal(t, time.Hour, age)
					staleCalls++
					return []int{2}, nil
				},
			}
			tx := fakeTxManager(func(context.Context, func(db.Querier) error) error {
				return nil
			})
			f := New(provider, repo, nil, nil, tx)
			result, err := f.RunContests(t.Context(), ContestRunOptions{
				MaxContestAge: time.Hour, MaxContestUpdates: tt.limit, ContestID: tt.specificID,
			})
			require.NoError(t, err)
			require.Equal(t, ContestRunResult{Total: len(tt.wantFetched)}, result)
			require.Equal(t, tt.wantListCalls, listCalls)
			require.Equal(t, 1, staleCalls)
			require.Equal(t, tt.wantFetched, fetched)
		})
	}
}

func TestRunContestsRetryAndAccounting(t *testing.T) {
	serverErr := fmt.Errorf("upstream: %w", codeforces.ErrCFServerProblem)
	type attempt struct {
		id  int
		err error
	}
	attempts := []attempt{
		{1, serverErr}, {1, nil},
		{2, serverErr}, {2, nil},
		{3, serverErr}, {3, serverErr},
		{4, serverErr}, {4, codeforces.ErrContestNotFound},
		{5, errors.New("unexpected failure")},
		{6, nil},
	}
	ids := []int{1, 2, 3, 4, 5, 6}
	var ratingCalls, upserts, resultInserts []int
	provider := fakeContestProvider{
		list: func() ([]codeforces.Contest, error) {
			old := time.Now().Add(-30 * 24 * time.Hour)
			contests := make([]codeforces.Contest, 0, len(ids))
			for _, id := range ids {
				contests = append(contests, codeforces.Contest{ID: id, Phase: "FINISHED", StartTime: old})
			}
			return contests, nil
		},
		standings: func(id int) (*codeforces.Standings, error) {
			require.NotEmpty(t, attempts, "unexpected fetch for contest %d", id)
			a := attempts[0]
			attempts = attempts[1:]
			require.Equal(t, a.id, id)
			return &codeforces.Standings{}, a.err
		},
		ratings: func(id int) ([]codeforces.RatingChange, error) {
			ratingCalls = append(ratingCalls, id)
			if id == 1 {
				return nil, fmt.Errorf("unrated: %w", codeforces.ErrRatingChangesUnavailable)
			}
			return []codeforces.RatingChange{{Handle: "tourist", OldRating: 1600}}, nil
		},
	}
	q := &fakeQuerier{}
	repo := fakeContestRepository{
		existing: func(gotIDs []int) (map[int]struct{}, error) {
			require.ElementsMatch(t, ids, gotIDs)
			existing := make(map[int]struct{}, len(ids))
			for _, id := range ids {
				existing[id] = struct{}{}
			}
			return existing, nil
		},
		findStale: func(time.Duration) ([]int, error) {
			return ids, nil
		},
		upsert: func(c *codeforces.Contest) (int, error) {
			upserts = append(upserts, c.ID)
			return c.ID, nil
		},
		upsertTx: func(gotQ db.Querier, c *codeforces.Contest) (int, error) {
			require.Same(t, q, gotQ)
			upserts = append(upserts, c.ID)
			return c.ID, nil
		},
		insert: func(gotQ db.Querier, rows []codeforces.Contestant, id int) error {
			require.Same(t, q, gotQ)
			if len(rows) > 0 {
				resultInserts = append(resultInserts, id)
			}
			return nil
		},
		upsertProblems: func(gotQ db.Querier, _ []codeforces.Problem, _ int) error {
			require.Same(t, q, gotQ)
			return nil
		},
	}
	tx := fakeTxManager(func(ctx context.Context, run func(db.Querier) error) error {
		require.Equal(t, t.Context(), ctx)
		return run(q)
	})
	f := New(provider, repo, nil, nil, tx)
	result, err := f.RunContests(t.Context(), ContestRunOptions{
		MaxContestUpdates: -1, ContestID: -1, RetryCount: 1,
	})
	require.NoError(t, err)
	require.Empty(t, attempts)
	require.Equal(t, []int{1, 2, 6}, ratingCalls)
	require.Equal(t, []int{1, 2, 4, 6}, upserts)
	require.Equal(t, []int{2, 6}, resultInserts)
	require.Equal(t, ContestRunResult{Total: 6, Failed: 2}, result)
}

func TestRunContestsSelectionErrors(t *testing.T) {
	selectionErr := errors.New("upstream failed")
	for _, tt := range []struct {
		name          string
		listErr       error
		wantErr       error
		wantListCalls int
	}{
		{"list error stops before override", selectionErr, selectionErr, 1},
		{"specific error stops before fetching", nil, ErrContestNotInList, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			listCalls := 0
			provider := fakeContestProvider{
				list: func() ([]codeforces.Contest, error) {
					listCalls++
					return []codeforces.Contest{{ID: 1, Phase: "FINISHED"}}, tt.listErr
				},
			}
			repo := fakeContestRepository{
				existing: func(ids []int) (map[int]struct{}, error) {
					require.Equal(t, []int{1}, ids)
					return nil, nil
				},
				findStale: func(time.Duration) ([]int, error) {
					return nil, nil
				},
			}
			f := New(provider, repo, nil, nil, nil)
			result, err := f.RunContests(t.Context(), ContestRunOptions{MaxContestUpdates: -1, ContestID: 3})
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, ContestRunResult{}, result)
			require.Equal(t, tt.wantListCalls, listCalls)
		})
	}
}
