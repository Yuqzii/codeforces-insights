package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/performance"
	"github.com/yuqzii/codeforces-insights/internal/stats"
)

const (
	errorContestID    = 1
	lateContestID     = 2
	sentinelContestID = 3
)

type channelCloseContestResultsProvider struct {
	handleContext chan context.Context
	lateStarted   chan struct{}
	releaseLate   chan struct{}
}

func (p *channelCloseContestResultsProvider) GetContestResults(
	_ context.Context, id int,
) ([]codeforces.Contestant, *codeforces.Contest, error) {
	switch id {
	case errorContestID:
		<-p.lateStarted
		return nil, nil, errors.New("contest results error")
	case lateContestID:
		close(p.lateStarted)
		<-p.releaseLate
	}

	return []codeforces.Contestant{{OldRating: 1500}}, &codeforces.Contest{}, nil
}

func (p *channelCloseContestResultsProvider) GetContestResultsFromHandle(
	ctx context.Context, _ string,
) ([]codeforces.Contestant, error) {
	select {
	case p.handleContext <- ctx:
	default:
	}
	return nil, nil
}

func TestHandlePerformanceLeavesResultChannelOpenForInFlightJobs(t *testing.T) {
	provider := &channelCloseContestResultsProvider{
		handleContext: make(chan context.Context, 1),
		lateStarted:   make(chan struct{}),
		releaseLate:   make(chan struct{}),
	}
	coord := performance.New(provider, 3, 2)
	h := New(coord, nil, nil, nil, nil)

	body := `{
		"handle":"tourist",
		"ratingHistory":[
			{"contestId":1,"rank":1,"oldRating":1500},
			{"contestId":2,"rank":1,"oldRating":1500}
		]
	}`
	req := httptest.NewRequest(http.MethodPost, "/performance", strings.NewReader(body))
	res := httptest.NewRecorder()
	handlerDone := make(chan struct{})
	go func() {
		h.HandlePerformance(res, req)
		close(handlerDone)
	}()

	var handlerCtx context.Context
	select {
	case handlerCtx = <-provider.handleContext:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not request contest results")
	}

	select {
	case <-handlerDone:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not return after a performance job failed")
	}

	if res.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, res.Code)
	}
	select {
	case <-handlerCtx.Done():
	default:
		t.Fatal("handler context was not canceled after a performance job failed")
	}

	// Queue a sentinel behind the blocked job. Receiving its result proves that
	// the in-flight job completed and sent its result after handler cancellation.
	close(provider.releaseLate)

	sentinelDone := make(chan error, 1)
	go func() {
		_, err := coord.Calculate(context.Background(), "tourist", []codeforces.RatingChange{
			{ContestID: sentinelContestID, Rank: 1, OldRating: 1500},
		})
		sentinelDone <- err
	}()

	select {
	case err := <-sentinelDone:
		if err != nil {
			t.Fatalf("sentinel job failed: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("in-flight worker did not continue after sending its late result")
	}
}

type fakePerformanceProvider struct {
	called  bool
	handle  string
	ratings []codeforces.RatingChange
	results []performance.Result
	err     error
}

func (f *fakePerformanceProvider) Calculate(
	_ context.Context, handle string, ratings []codeforces.RatingChange,
) ([]performance.Result, error) {
	f.called = true
	f.handle = handle
	f.ratings = ratings
	return f.results, f.err
}

func TestHandlePerformanceSuccess(t *testing.T) {
	provider := &fakePerformanceProvider{
		results: []performance.Result{
			{Rating: 2100, Timestamp: 1700000000},
			{Rating: 1950, Timestamp: 1700086400},
		},
	}
	h := New(provider, nil, nil, nil, nil)

	body := `{
		"handle":"tourist",
		"ratingHistory":[
			{"contestId":100,"rank":1,"oldRating":2000,"ratingUpdateTimeSeconds":1700000000},
			{"contestId":101,"rank":5,"oldRating":2050,"ratingUpdateTimeSeconds":1700086400}
		]
	}`
	req := httptest.NewRequest(http.MethodPost, "/performance", strings.NewReader(body))
	res := httptest.NewRecorder()

	h.HandlePerformance(res, req)

	require.Equal(t, http.StatusOK, res.Code)
	assert.True(t, provider.called)
	assert.Equal(t, "tourist", provider.handle)
	require.Len(t, provider.ratings, 2)
	assert.Equal(t, 100, provider.ratings[0].ContestID)

	var got []performance.Result
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &got))
	assert.Equal(t, provider.results, got)
}

func TestHandlePerformanceValidationAndErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		provider   *fakePerformanceProvider
		cancelReq  bool
		wantStatus int
		wantCalled bool
	}{
		{
			name:       "invalid json",
			body:       `{not json`,
			provider:   &fakePerformanceProvider{},
			wantStatus: http.StatusBadRequest,
			wantCalled: false,
		},
		{
			name:       "oldRating below min",
			body:       `{"handle":"tourist","ratingHistory":[{"contestId":1,"rank":1,"oldRating":-9999}]}`,
			provider:   &fakePerformanceProvider{},
			wantStatus: http.StatusBadRequest,
			wantCalled: false,
		},
		{
			name:       "oldRating above max",
			body:       `{"handle":"tourist","ratingHistory":[{"contestId":1,"rank":1,"oldRating":9999}]}`,
			provider:   &fakePerformanceProvider{},
			wantStatus: http.StatusBadRequest,
			wantCalled: false,
		},
		{
			name:       "request body too large",
			body:       strings.Repeat("a", maxPerfRequestSize+1),
			provider:   &fakePerformanceProvider{},
			wantStatus: http.StatusRequestEntityTooLarge,
			wantCalled: false,
		},
		{
			name:       "provider error",
			body:       `{"handle":"tourist","ratingHistory":[{"contestId":1,"rank":1,"oldRating":1500}]}`,
			provider:   &fakePerformanceProvider{err: errors.New("boom")},
			wantStatus: http.StatusInternalServerError,
			wantCalled: true,
		},
		{
			name:       "canceled request context",
			body:       `{"handle":"tourist","ratingHistory":[{"contestId":1,"rank":1,"oldRating":1500}]}`,
			provider:   &fakePerformanceProvider{err: context.Canceled},
			cancelReq:  true,
			wantStatus: http.StatusOK,
			wantCalled: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := New(tc.provider, nil, nil, nil, nil)
			ctx := context.Background()
			if tc.cancelReq {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/performance", strings.NewReader(tc.body))
			res := httptest.NewRecorder()

			h.HandlePerformance(res, req)

			assert.Equal(t, tc.wantStatus, res.Code)
			assert.Equal(t, tc.wantCalled, tc.provider.called)
		})
	}
}

func TestPerfReqValidateBounds(t *testing.T) {
	valid := perfReq{
		Ratings: []codeforces.RatingChange{
			{OldRating: stats.MinPerformanceRating},
			{OldRating: stats.MaxPerformanceRating},
		},
	}
	assert.NoError(t, valid.validate())

	tooLow := perfReq{Ratings: []codeforces.RatingChange{{OldRating: stats.MinPerformanceRating - 1}}}
	assert.Error(t, tooLow.validate())

	tooHigh := perfReq{Ratings: []codeforces.RatingChange{{OldRating: stats.MaxPerformanceRating + 1}}}
	assert.Error(t, tooHigh.validate())
}
