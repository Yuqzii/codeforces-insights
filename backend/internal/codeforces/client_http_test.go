package codeforces

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type stubResponse struct {
	status int
	body   string
}

// Serves the stubbed response for each API method and counts the requests made to it.
func newStubClient(t *testing.T, responses map[string]stubResponse) (*client, func(method string) int) {
	t.Helper()

	var mu sync.Mutex
	hits := make(map[string]int)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method := r.URL.Path[1:]
		mu.Lock()
		hits[method]++
		mu.Unlock()

		resp, ok := responses[method]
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

	c := NewClient(srv.Client(), srv.URL+"/", WithIntervals(time.Millisecond, 4*time.Millisecond))
	return c, func(method string) int {
		mu.Lock()
		defer mu.Unlock()
		return hits[method]
	}
}

func TestSliceResultEndpoints(t *testing.T) {
	c, _ := newStubClient(t, map[string]stubResponse{
		"user.info":      {body: `{"status":"OK","result":[{"handle":"tourist","rating":3800}]}`},
		"user.ratedList": {body: `{"status":"OK","result":[{"handle":"a"},{"handle":"b"}]}`},
		"user.rating": {body: `{"status":"OK","result":[
			{"contestId":1,"handle":"tourist","oldRating":0,"newRating":1500}]}`},
		"contest.ratingChanges": {body: `{"status":"OK","result":[
			{"contestId":7,"handle":"a","rank":1},{"contestId":7,"handle":"b","rank":2}]}`},
		"contest.list": {body: `{"status":"OK","result":[
			{"id":2000,"name":"Codeforces Round (Div. 2)","startTimeSeconds":1700000000,
			"durationSeconds":7200,"phase":"FINISHED"}]}`},
		"user.status": {body: `{"status":"OK","result":[
			{"id":5,"contestId":1,"verdict":"OK","problem":{"contestId":1,"index":"A","name":"x"}}]}`},
	})
	ctx := context.Background()

	user, err := c.GetUser(ctx, "tourist")
	require.NoError(t, err)
	require.Equal(t, &User{Handle: "tourist", Rating: 3800}, user)

	users, err := c.GetActiveUsers(ctx)
	require.NoError(t, err)
	require.Equal(t, []User{{Handle: "a"}, {Handle: "b"}}, users)

	ratings, err := c.GetRatingChanges(ctx, "tourist")
	require.NoError(t, err)
	require.Equal(t, []RatingChange{{ContestID: 1, Handle: "tourist", NewRating: 1500}}, ratings)

	contestRatings, err := c.GetContestRatingChanges(ctx, 7)
	require.NoError(t, err)
	require.Equal(t, []RatingChange{
		{ContestID: 7, Handle: "a", Rank: 1},
		{ContestID: 7, Handle: "b", Rank: 2},
	}, contestRatings)

	contests, err := c.GetContests(ctx)
	require.NoError(t, err)
	require.Equal(t, []Contest{{
		ID: 2000, Div: 2, Duration: 7200, StartTime: time.Unix(1700000000, 0),
		Name: "Codeforces Round (Div. 2)", Phase: "FINISHED",
	}}, contests)

	subs, err := c.GetSubmissions(ctx, "tourist")
	require.NoError(t, err)
	require.Equal(t, []Submission{{
		ID: 5, ContestID: 1, Verdict: "OK",
		Problem: Problem{ContestID: 1, Index: "A", Name: "x"},
	}}, subs)
}

func TestObjectResultEndpoints(t *testing.T) {
	c, _ := newStubClient(t, map[string]stubResponse{
		"contest.standings": {body: `{"status":"OK","result":{
			"contest":{"id":9,"name":"Round (Div. 1)","startTimeSeconds":10,"durationSeconds":60,
				"phase":"FINISHED"},
			"rows":[{"rank":1,"points":3.5,"penalty":4,"party":{"participantId":42,
				"participantType":"CONTESTANT","members":[{"handle":"a"}]}}]}}`},
		"problemset.problems": {body: `{"status":"OK","result":{
			"problems":[{"contestId":1,"index":"B","name":"p","rating":800,"tags":["math"]}],
			"problemStatistics":[]}}`},
	})
	ctx := context.Background()

	contestants, contest, err := c.GetContestStandings(ctx, 9)
	require.NoError(t, err)
	require.Equal(t, []Contestant{{
		Rank: 1, Points: 3.5, Penalty: 4, ID: 42, Type: "CONTESTANT", MemberHandles: []string{"a"},
	}}, contestants)
	require.Equal(t, &Contest{
		ID: 9, Div: 1, Duration: 60, StartTime: time.Unix(10, 0), Name: "Round (Div. 1)",
		Phase: "FINISHED",
	}, contest)

	problems, err := c.GetProblems(ctx)
	require.NoError(t, err)
	require.Equal(t, []Problem{{
		ContestID: 1, Index: "B", Name: "p", Rating: 800, Tags: []string{"math"},
	}}, problems)
}

func TestEndpointSentinels(t *testing.T) {
	c, _ := newStubClient(t, map[string]stubResponse{
		"user.info":   {body: `{"status":"OK","result":[]}`},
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

	_, err := c.GetUser(ctx, "x")
	require.ErrorIs(t, err, ErrUserNotFound)

	_, err = c.GetRatingChanges(ctx, "x")
	require.ErrorIs(t, err, ErrNoRating)

	_, err = c.GetSubmissions(ctx, "x")
	require.ErrorIs(t, err, ErrCodeforcesReturnedFail)
	require.EqualError(t, err,
		"Codeforces returned status FAILED: handle: User with handle x not found")

	_, _, err = c.GetContestStandings(ctx, 99)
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
	c, _ := newStubClient(t, map[string]stubResponse{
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

func TestCancelledContextIsNotQueued(t *testing.T) {
	c, hits := newStubClient(t, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := c.GetContests(ctx)
	require.ErrorIs(t, err, context.Canceled)
	require.EqualError(t, err, "making request: context canceled")
	require.Zero(t, hits("contest.list"))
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
