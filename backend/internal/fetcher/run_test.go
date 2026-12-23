package fetcher

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
)

type fakeContestFetcher struct {
	find     func(context.Context, time.Duration) ([]*codeforces.Contest, error)
	specific func(context.Context, int) (codeforces.Contest, error)
	fetch    func(context.Context, *codeforces.Contest) error
}

func (f fakeContestFetcher) FindContestsToUpdate(ctx context.Context, maxAge time.Duration) ([]*codeforces.Contest, error) {
	return f.find(ctx, maxAge)
}

func (f fakeContestFetcher) FindSpecificContest(ctx context.Context, id int) (codeforces.Contest, error) {
	return f.specific(ctx, id)
}

func (f fakeContestFetcher) FetchContest(ctx context.Context, contest *codeforces.Contest) error {
	return f.fetch(ctx, contest)
}

func captureLogs() (*strings.Builder, func(string, ...any)) {
	var logs strings.Builder
	return &logs, func(format string, args ...any) {
		line := fmt.Sprintf(format, args...)
		logs.WriteString(line)
		if !strings.HasSuffix(line, "\n") {
			logs.WriteByte('\n')
		}
	}
}

func TestRunContestsSelection(t *testing.T) {
	for _, tt := range []struct {
		name         string
		limit        int
		specificID   int
		wantCalls    []string
		wantProgress string
	}{
		{"capped", 1, -1, []string{"list", "fetch 1"}, "Successfully fetched contest 1 (1/1)\n"},
		{"specific overrides zero cap", 0, 3, []string{"list", "specific 3", "fetch 3"}, "Successfully fetched contest 3 (1/1)\n"},
		{"zero cap", 0, -1, []string{"list"}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			var calls []string
			f := fakeContestFetcher{
				find: func(gotCtx context.Context, age time.Duration) ([]*codeforces.Contest, error) {
					require.Equal(t, ctx, gotCtx)
					require.Equal(t, time.Hour, age)
					calls = append(calls, "list")
					return []*codeforces.Contest{{ID: 1}, {ID: 2}}, nil
				},
				specific: func(gotCtx context.Context, id int) (codeforces.Contest, error) {
					require.Equal(t, ctx, gotCtx)
					calls = append(calls, fmt.Sprintf("specific %d", id))
					return codeforces.Contest{ID: id}, nil
				},
				fetch: func(gotCtx context.Context, c *codeforces.Contest) error {
					require.Equal(t, ctx, gotCtx)
					calls = append(calls, fmt.Sprintf("fetch %d", c.ID))
					return nil
				},
			}
			logs, logf := captureLogs()
			require.NoError(t, RunContests(ctx, f, ContestRunOptions{
				MaxContestAge: time.Hour, MaxContestUpdates: tt.limit, ContestID: tt.specificID,
			}, logf))
			require.Equal(t, tt.wantCalls, calls)
			count := 1
			if tt.wantProgress == "" {
				count = 0
			}
			require.Equal(t, fmt.Sprintf("Finding unfetched contests\nStarting fetching for %d contests\n%sFetched %d/%d contests\n",
				count, tt.wantProgress, count, count), logs.String())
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
		{1, serverErr}, {1, fmt.Errorf("unrated: %w", codeforces.ErrRatingChangesUnavailable)},
		{2, serverErr}, {2, nil},
		{3, serverErr}, {3, serverErr},
		{4, serverErr}, {4, fmt.Errorf("hidden: %w", ErrNoStandings)},
		{5, errors.New("unexpected failure")},
		{6, nil},
	}
	f := fakeContestFetcher{
		find: func(context.Context, time.Duration) ([]*codeforces.Contest, error) {
			return []*codeforces.Contest{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}, {ID: 5}, {ID: 6}}, nil
		},
		fetch: func(_ context.Context, c *codeforces.Contest) error {
			require.NotEmpty(t, attempts, "unexpected fetch for contest %d", c.ID)
			a := attempts[0]
			attempts = attempts[1:]
			require.Equal(t, a.id, c.ID)
			return a.err
		},
	}
	logs, logf := captureLogs()
	require.NoError(t, RunContests(t.Context(), f, ContestRunOptions{
		MaxContestUpdates: -1, ContestID: -1, RetryCount: 1,
	}, logf))
	require.Empty(t, attempts)
	require.Equal(t, "Finding unfetched contests\nStarting fetching for 6 contests\n"+
		fmt.Sprintf("Fetching contest 1 failed, retrying: %v\n", serverErr)+
		fmt.Sprintf("Fetching contest 2 failed, retrying: %v\n", serverErr)+
		"Successfully fetched contest 2 (2/6)\n"+
		fmt.Sprintf("Fetching contest 3 failed, retrying: %v\n", serverErr)+
		fmt.Sprintf("Fetching contest 3 exceeded retry limit (1): %v\n", serverErr)+
		fmt.Sprintf("Fetching contest 4 failed, retrying: %v\n", serverErr)+
		"Fetched contest 4 (4/6), but standings were not available\n"+
		"Failed to fetch contest 5: unexpected failure\n"+
		"Successfully fetched contest 6 (6/6)\nFetched 4/6 contests\n", logs.String())
}

func TestRunContestsSelectionErrors(t *testing.T) {
	selectionErr := errors.New("upstream failed")
	for _, tt := range []struct {
		name    string
		listErr error
		wantLog string
	}{
		{"list error stops before override", selectionErr, "Failed to find contests to update: upstream failed\n"},
		{"specific error stops before fetching", nil, "Failed to find contest 3: upstream failed\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := fakeContestFetcher{
				find: func(context.Context, time.Duration) ([]*codeforces.Contest, error) {
					return nil, tt.listErr
				},
				specific: func(context.Context, int) (codeforces.Contest, error) {
					require.NoError(t, tt.listErr, "override ran after list failure")
					return codeforces.Contest{}, selectionErr
				},
			}
			logs, logf := captureLogs()
			err := RunContests(t.Context(), f, ContestRunOptions{MaxContestUpdates: -1, ContestID: 3}, logf)
			require.ErrorIs(t, err, selectionErr)
			require.Equal(t, "Finding unfetched contests\n"+tt.wantLog, logs.String())
		})
	}
}
