package performance

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/stats"
)

type fakeContestResultsProvider struct {
	getContestResults           func(ctx context.Context, id int) ([]codeforces.Contestant, *codeforces.Contest, error)
	getContestResultsFromHandle func(ctx context.Context, handle string) ([]codeforces.Contestant, error)
}

func (f *fakeContestResultsProvider) GetContestResults(
	ctx context.Context, id int,
) ([]codeforces.Contestant, *codeforces.Contest, error) {
	if f.getContestResults == nil {
		return nil, nil, nil
	}
	return f.getContestResults(ctx, id)
}

func (f *fakeContestResultsProvider) GetContestResultsFromHandle(
	ctx context.Context, handle string,
) ([]codeforces.Contestant, error) {
	if f.getContestResultsFromHandle == nil {
		return nil, nil
	}
	return f.getContestResultsFromHandle(ctx, handle)
}

func sampleContestants() []codeforces.Contestant {
	return []codeforces.Contestant{
		{Rank: 1, OldRating: 2200},
		{Rank: 2, OldRating: 1800},
		{Rank: 3, OldRating: 1500},
		{Rank: 4, OldRating: 1200},
		{Rank: 5, OldRating: -100},
	}
}

func TestCalculateAppliesStoredRankOverrides(t *testing.T) {
	contestants := sampleContestants()
	contest := &codeforces.Contest{ID: 100, Name: "Codeforces Round (Div. 2)"}

	var gotHandle string
	provider := &fakeContestResultsProvider{
		getContestResultsFromHandle: func(_ context.Context, handle string) ([]codeforces.Contestant, error) {
			gotHandle = handle
			return []codeforces.Contestant{
				{ContestID: 100, Rank: 1},
				{ContestID: 999, Rank: 42}, // unmatched contest should be ignored
			}, nil
		},
		getContestResults: func(_ context.Context, id int) ([]codeforces.Contestant, *codeforces.Contest, error) {
			return contestants, contest, nil
		},
	}

	coord := New(provider, 4, 2)
	input := []codeforces.RatingChange{
		{ContestID: 100, Rank: 4, OldRating: 1500, Timestamp: 1000},
		{ContestID: 200, Rank: 3, OldRating: -100, Timestamp: 2000},
	}
	original := slices.Clone(input)

	results, err := coord.Calculate(context.Background(), "tourist", input)
	require.NoError(t, err)
	assert.Equal(t, "tourist", gotHandle)
	assert.Equal(t, original, input, "Calculate must not mutate caller ratings slice")

	seed := stats.CalculateSeed(contestants, contest)
	want100 := seed.CalculatePerformance(1, 1500)
	wantUnoverridden100 := seed.CalculatePerformance(4, 1500)
	require.NotEqual(t, want100, wantUnoverridden100, "fixture must distinguish overridden rank from original rank")
	want200 := seed.CalculatePerformance(3, -100)

	assert.ElementsMatch(t, []Result{
		{Rating: want100, Timestamp: 1000},
		{Rating: want200, Timestamp: 2000},
	}, results)
}

func TestCalculateEmptyRatings(t *testing.T) {
	var handleCalled, contestCalled atomic.Int32
	provider := &fakeContestResultsProvider{
		getContestResultsFromHandle: func(_ context.Context, _ string) ([]codeforces.Contestant, error) {
			handleCalled.Add(1)
			return nil, nil
		},
		getContestResults: func(_ context.Context, _ int) ([]codeforces.Contestant, *codeforces.Contest, error) {
			contestCalled.Add(1)
			return nil, nil, nil
		},
	}

	coord := New(provider, 2, 1)
	results, err := coord.Calculate(context.Background(), "tourist", nil)
	require.NoError(t, err)
	assert.NotNil(t, results)
	assert.Empty(t, results)
	assert.Equal(t, int32(1), handleCalled.Load())
	assert.Equal(t, int32(0), contestCalled.Load())
}

func TestCalculateHandleLookupError(t *testing.T) {
	lookupErr := errors.New("db unavailable")
	var contestCalled atomic.Int32
	provider := &fakeContestResultsProvider{
		getContestResultsFromHandle: func(_ context.Context, _ string) ([]codeforces.Contestant, error) {
			return nil, lookupErr
		},
		getContestResults: func(_ context.Context, _ int) ([]codeforces.Contestant, *codeforces.Contest, error) {
			contestCalled.Add(1)
			return nil, nil, nil
		},
	}

	coord := New(provider, 2, 1)
	_, err := coord.Calculate(context.Background(), "tourist", []codeforces.RatingChange{
		{ContestID: 1, Rank: 1, OldRating: 1500, Timestamp: 100},
	})
	require.ErrorIs(t, err, lookupErr)
	assert.Equal(t, int32(0), contestCalled.Load())
}

func TestCalculateJobErrorCancelsBatchAndReusesWorkers(t *testing.T) {
	const (
		errorContestID = 1
		lateContestID  = 2
		barrierA       = 3
		barrierB       = 4
	)

	jobErr := errors.New("contest results error")
	lateStarted := make(chan struct{})
	releaseLate := make(chan struct{})
	var batchCtx context.Context
	var ctxMu sync.Mutex

	barrierArrived := make(chan struct{}, 2)
	barrierRelease := make(chan struct{})

	provider := &fakeContestResultsProvider{
		getContestResultsFromHandle: func(ctx context.Context, _ string) ([]codeforces.Contestant, error) {
			ctxMu.Lock()
			if batchCtx == nil {
				batchCtx = ctx
			}
			ctxMu.Unlock()
			return nil, nil
		},
		getContestResults: func(_ context.Context, id int) ([]codeforces.Contestant, *codeforces.Contest, error) {
			switch id {
			case errorContestID:
				<-lateStarted
				return nil, nil, jobErr
			case lateContestID:
				close(lateStarted)
				<-releaseLate
			case barrierA, barrierB:
				barrierArrived <- struct{}{}
				<-barrierRelease
			}
			return []codeforces.Contestant{{OldRating: 1500}}, &codeforces.Contest{}, nil
		},
	}

	coord := New(provider, 4, 2)

	_, err := coord.Calculate(context.Background(), "tourist", []codeforces.RatingChange{
		{ContestID: errorContestID, Rank: 1, OldRating: 1500, Timestamp: 10},
		{ContestID: lateContestID, Rank: 1, OldRating: 1500, Timestamp: 20},
	})
	require.ErrorIs(t, err, jobErr)

	ctxMu.Lock()
	c := batchCtx
	ctxMu.Unlock()
	require.NotNil(t, c)
	select {
	case <-c.Done():
	default:
		t.Fatal("batch context was not canceled after job error")
	}

	// Release the in-flight job and verify both workers are healthy and reusable.
	close(releaseLate)

	followUpDone := make(chan error, 1)
	go func() {
		res, err := coord.Calculate(context.Background(), "tourist", []codeforces.RatingChange{
			{ContestID: barrierA, Rank: 1, OldRating: 1500, Timestamp: 30},
			{ContestID: barrierB, Rank: 1, OldRating: 1500, Timestamp: 40},
		})
		if err != nil {
			followUpDone <- err
			return
		}
		if len(res) != 2 {
			followUpDone <- fmt.Errorf("expected 2 results, got %d", len(res))
			return
		}
		followUpDone <- nil
	}()

	for range 2 {
		select {
		case <-barrierArrived:
		case <-time.After(5 * time.Second):
			t.Fatal("expected both workers to process follow-up batch concurrently")
		}
	}
	close(barrierRelease)

	select {
	case err := <-followUpDone:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("follow-up batch did not complete")
	}
}

func TestCalculateParentContextCanceled(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var jobCtx context.Context
	var mu sync.Mutex

	provider := &fakeContestResultsProvider{
		getContestResults: func(ctx context.Context, id int) ([]codeforces.Contestant, *codeforces.Contest, error) {
			if id == 1 {
				mu.Lock()
				jobCtx = ctx
				mu.Unlock()
				close(started)
				<-release
			}
			return []codeforces.Contestant{{OldRating: 1500}}, &codeforces.Contest{}, nil
		},
	}

	coord := New(provider, 2, 1)
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		_, err := coord.Calculate(ctx, "tourist", []codeforces.RatingChange{
			{ContestID: 1, Rank: 1, OldRating: 1500, Timestamp: 100},
		})
		done <- err
	}()

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("worker did not start job")
	}

	cancel()

	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("Calculate did not return after parent context cancellation")
	}

	mu.Lock()
	jc := jobCtx
	mu.Unlock()
	require.NotNil(t, jc)
	assert.ErrorIs(t, jc.Err(), context.Canceled)

	close(release)

	// Worker should remain usable for subsequent requests.
	res, err := coord.Calculate(context.Background(), "tourist", []codeforces.RatingChange{
		{ContestID: 2, Rank: 1, OldRating: 1500, Timestamp: 200},
	})
	require.NoError(t, err)
	require.Len(t, res, 1)
	assert.Equal(t, 200, res[0].Timestamp)
}

func TestRunJobSkipsPreCanceledContext(t *testing.T) {
	var called atomic.Int32
	coord := &Coordinator{
		crp: &fakeContestResultsProvider{
			getContestResults: func(_ context.Context, _ int) ([]codeforces.Contestant, *codeforces.Contest, error) {
				called.Add(1)
				return nil, nil, nil
			},
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	resChan := make(chan jobResult, 1)
	coord.runJob(job{ctx: ctx, chn: resChan, contestID: 1, rank: 1, rating: 1500})

	assert.Equal(t, int32(0), called.Load())
	assert.Empty(t, resChan)
}

func TestRunJobIgnoresContextCanceledError(t *testing.T) {
	coord := &Coordinator{
		crp: &fakeContestResultsProvider{
			getContestResults: func(_ context.Context, _ int) ([]codeforces.Contestant, *codeforces.Contest, error) {
				return nil, nil, fmt.Errorf("aborted: %w", context.Canceled)
			},
		},
	}

	resChan := make(chan jobResult, 1)
	coord.runJob(job{ctx: context.Background(), chn: resChan, contestID: 1, rank: 1, rating: 1500})

	assert.Empty(t, resChan)
}
