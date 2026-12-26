package codeforces

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type stubResponse struct {
	status int
	body   string
}

// Serves the stubbed response for each API method.
func newStubClient(t *testing.T, responses map[string]stubResponse) *client {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp, ok := responses[r.URL.Path[1:]]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if resp.status != 0 {
			w.WriteHeader(resp.status)
		}
		_, _ = w.Write([]byte(resp.body))
	}))
	t.Cleanup(srv.Close)

	return NewClient(srv.Client(), srv.URL+"/", WithIntervals(time.Millisecond, 4*time.Millisecond))
}

func TestSliceResultEndpoint(t *testing.T) {
	c := newStubClient(t, map[string]stubResponse{
		"user.ratedList": {body: `{"status":"OK","result":[{"handle":"a"},{"handle":"b"}]}`},
	})

	users, err := c.GetActiveUsers(context.Background())
	require.NoError(t, err)
	require.Equal(t, []User{{Handle: "a"}, {Handle: "b"}}, users)
}

func TestObjectResultEndpoints(t *testing.T) {
	c := newStubClient(t, map[string]stubResponse{
		"contest.standings": {body: `{"status":"OK","result":{
			"contest":{"id":9,"name":"Round (Div. 1)","startTimeSeconds":10,"durationSeconds":60,
				"phase":"FINISHED"},
			"problems":[{"contestId":9,"index":"A","name":"q","rating":900,"tags":["dp"]}],
			"rows":[{"rank":1,"points":3.5,"penalty":4,"party":{"participantId":42,
				"participantType":"CONTESTANT","members":[{"handle":"a"}]}}]}}`},
		"problemset.problems": {body: `{"status":"OK","result":{
			"problems":[{"contestId":1,"index":"B","name":"p","rating":800,"tags":["math"]}],
			"problemStatistics":[]}}`},
	})
	ctx := context.Background()

	standings, err := c.GetContestStandings(ctx, 9)
	require.NoError(t, err)
	require.Equal(t, &Standings{
		Contestants: []Contestant{{
			Rank: 1, Points: new(3.5), Penalty: new(4), ID: 42, Type: "CONTESTANT",
			MemberHandles: []string{"a"},
		}},
		Contest: Contest{
			ID: 9, Div: 1, Duration: 60, StartTime: time.Unix(10, 0), Name: "Round (Div. 1)",
			Phase: "FINISHED",
		},
		Problems: []Problem{{
			ContestID: 9, Index: "A", Name: "q", Rating: 900, Tags: []string{"dp"},
		}},
	}, standings)

	problems, err := c.GetProblems(ctx)
	require.NoError(t, err)
	require.Equal(t, []Problem{{
		ContestID: 1, Index: "B", Name: "p", Rating: 800, Tags: []string{"math"},
	}}, problems)
}

func TestEndpointSentinels(t *testing.T) {
	c := newStubClient(t, map[string]stubResponse{
		"user.rating": {body: `{"status":"OK","result":[]}`},
		"user.status": {status: http.StatusBadRequest,
			body: `{"status":"FAILED","comment":"handle: User with handle x not found"}`},
		"contest.standings": {status: http.StatusBadRequest,
			body: `{"status":"FAILED","comment":"contestId: Contest with id 99 not found"}`},
		"contest.ratingChanges": {status: http.StatusBadRequest,
			body: `{"status":"FAILED","comment":"contestId: Rating changes are unavailable for this contest"}`},
		"contest.list": {body: `{"status":"OK","result":{}}`},
	})
	ctx := context.Background()

	_, err := c.GetRatingChanges(ctx, "x")
	require.ErrorIs(t, err, ErrNoRating)

	_, err = c.GetSubmissions(ctx, "x")
	require.ErrorIs(t, err, ErrCodeforcesReturnedFail)
	require.EqualError(t, err,
		"Codeforces returned status FAILED: handle: User with handle x not found")

	_, err = c.GetContestStandings(ctx, 99)
	require.ErrorIs(t, err, ErrCodeforcesReturnedFail)
	require.ErrorIs(t, err, ErrContestNotFound)
	require.EqualError(t, err, "Codeforces returned status FAILED: contest not found: "+
		"contestId: Contest with id 99 not found")

	_, err = c.GetContestRatingChanges(ctx, 99)
	require.ErrorIs(t, err, ErrCodeforcesReturnedFail)
	require.ErrorIs(t, err, ErrRatingChangesUnavailable)
	require.EqualError(t, err, "Codeforces returned status FAILED: "+
		"rating changes are unavailable for this contest")

	// A result of the wrong shape is a decoding error, not a Codeforces failure.
	_, err = c.GetContests(ctx)
	require.Error(t, err)
	require.NotErrorIs(t, err, ErrCodeforcesReturnedFail)
	require.NotErrorIs(t, err, ErrCFServerProblem)
}

func TestServerProblems(t *testing.T) {
	c := newStubClient(t, map[string]stubResponse{
		"contest.list":        {status: http.StatusBadGateway, body: `{"status":"OK","result":[]}`},
		"problemset.problems": {body: `<html>Just a moment...</html>`},
	})
	ctx := context.Background()

	_, err := c.GetContests(ctx)
	require.ErrorIs(t, err, ErrCFServerProblem)
	require.EqualError(t, err, "getting contest list from Codeforces: "+
		"a problem occured on Codeforces' servers: 502 Bad Gateway")

	_, err = c.GetProblems(ctx)
	require.ErrorIs(t, err, ErrCFServerProblem)
	require.EqualError(t, err, "getting problems from Codeforces: "+
		"a problem occured on Codeforces' servers: response is not JSON (200 OK)")
}

func TestIdenticalRequestsAreCoalesced(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{})
	var listHits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/problemset.problems" {
			close(started)
			<-release // Keeps the client busy while the contest.list callers queue up.
			_, _ = w.Write([]byte(`{"status":"OK","result":{"problems":[]}}`))
			return
		}
		listHits.Add(1)
		_, _ = w.Write([]byte(`{"status":"OK","result":[{"id":1,"name":"c"}]}`))
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.Client(), srv.URL+"/", WithIntervals(time.Millisecond, time.Millisecond))
	ctx := context.Background()

	blocker := make(chan error, 1)
	go func() {
		_, err := c.GetProblems(ctx)
		blocker <- err
	}()

	<-started

	const callers = 3
	errs := make(chan error, callers)
	for range callers {
		go func() {
			contests, err := c.GetContests(ctx)
			if err == nil && len(contests) != 1 {
				err = context.DeadlineExceeded
			}
			errs <- err
		}()
	}

	require.Eventually(t, func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return len(c.receivers["contest.list"]) == callers
	}, time.Second, time.Millisecond)
	close(release)

	require.NoError(t, <-blocker)
	for range callers {
		require.NoError(t, <-errs)
	}
	require.EqualValues(t, 1, listHits.Load())
}
