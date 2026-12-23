package handlers

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/recommender"
)

const validRecommendBody = `{
	"count":2,"minRating":1400,"maxRating":1800,"lookback":3,
	"submissions":[{"id":1,"contestId":42,"verdict":"OK",
		"problem":{"name":"Solved","contestId":42,"index":"A","rating":1400,"tags":["dp"]},
		"author":{"participantType":"CONTESTANT"},"programmingLanguage":"Go","creationTimeSeconds":123}]
}`

type recommendationProviderFunc func(context.Context, recommender.Request) ([]*recommender.ProbWithScore, error)

func (f recommendationProviderFunc) Recommend(ctx context.Context, req recommender.Request) ([]*recommender.ProbWithScore, error) {
	return f(ctx, req)
}

func gzipRecommendBody(t *testing.T, body string) string {
	t.Helper()
	var compressed bytes.Buffer
	w := gzip.NewWriter(&compressed)
	_, err := w.Write([]byte(body))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	return compressed.String()
}

func TestHandleRecommendSuccess(t *testing.T) {
	for _, encoding := range []string{"plain", "gzip"} {
		t.Run(encoding, func(t *testing.T) {
			body := validRecommendBody
			if encoding == "gzip" {
				body = gzipRecommendBody(t, body)
			}
			req := httptest.NewRequest(http.MethodPost, "/recommend", strings.NewReader(body))
			if encoding == "gzip" {
				req.Header.Set("Content-Encoding", encoding)
			}
			want := recommender.Request{
				Count: 2, MinRating: 1400, MaxRating: 1800, Lookback: 3,
				AcceptedSubmissions: []codeforces.Submission{{
					ID: 1, ContestID: 42, Verdict: "OK",
					Problem: codeforces.Problem{
						Name: "Solved", ContestID: 42, Index: "A", Rating: 1400, Tags: []string{"dp"},
					},
					Author:              codeforces.Party{ParticipantType: "CONTESTANT"},
					ProgrammingLanguage: "Go",
					Timestamp:           123,
				}},
			}
			h := &Handler{rec: recommendationProviderFunc(func(ctx context.Context, data recommender.Request) ([]*recommender.ProbWithScore, error) {
				assert.Equal(t, req.Context(), ctx)
				assert.Equal(t, want, data)
				return []*recommender.ProbWithScore{{
					Score: 0.5,
					Problem: &codeforces.Problem{
						Name: "Suggested", ContestID: 43, Index: "B", Rating: 1600, Tags: []string{"dp"},
					},
				}}, nil
			})}
			res := httptest.NewRecorder()
			h.HandleRecommend(res, req)
			assert.Equal(t, http.StatusOK, res.Code)
			assert.Equal(t, "application/json", res.Header().Get("Content-Type"))
			assert.JSONEq(t, `[{"score":0.5,"problem":{"name":"Suggested","contestId":43,"index":"B","rating":1600,"tags":["dp"]}}]`, res.Body.String())
		})
	}
}

func TestHandleRecommendRejectsInvalidRequests(t *testing.T) {
	cases := []struct {
		name, body, encoding string
		status               int
		message              string
	}{
		{"negative count", `{"count":-1}`, "", http.StatusBadRequest, "count must be between 0 and 10"},
		{"count over ten", `{"count":11}`, "", http.StatusBadRequest, "count must be between 0 and 10"},
		{"negative lookback", `{"lookback":-1}`, "", http.StatusBadRequest, "lookback must be non-negative"},
		{"empty submissions", `{"submissions":[]}`, "", http.StatusBadRequest, "submissions cannot be empty"},
		{"invalid gzip", "this is not gzip", "gzip", http.StatusBadRequest, "Invalid gzip"},
		{"invalid JSON", "!", "", http.StatusBadRequest, "Couldn't read request"},
		{"plain body too large", strings.Repeat(" ", 1<<20) + validRecommendBody, "", http.StatusRequestEntityTooLarge, "Request body too large"},
		{"inflated body too large", gzipRecommendBody(t, strings.Repeat(" ", 1<<23)+validRecommendBody), "gzip", http.StatusRequestEntityTooLarge, "Request body too large"},
	}
	h := &Handler{rec: recommendationProviderFunc(func(context.Context, recommender.Request) ([]*recommender.ProbWithScore, error) {
		t.Fatal("invalid request reached recommendation service")
		return nil, nil
	})}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/recommend", strings.NewReader(tc.body))
			req.Header.Set("Content-Encoding", tc.encoding)
			res := httptest.NewRecorder()
			h.HandleRecommend(res, req)
			assert.Equal(t, tc.status, res.Code)
			assert.Equal(t, tc.message+"\n", res.Body.String())
		})
	}
}

func TestHandleRecommendServiceResults(t *testing.T) {
	cases := []struct {
		name   string
		recs   []*recommender.ProbWithScore
		err    error
		status int
		body   string
	}{
		{"empty", []*recommender.ProbWithScore{}, nil, http.StatusOK, "[]"},
		{"invalid indices", nil, fmt.Errorf("lookup: %w", recommender.ErrInvalidIndices), http.StatusBadRequest, "Invalid indices in recent solved problems\n"},
		{"no unsolved problems", nil, recommender.ErrNoUnsolvedProblems, http.StatusInternalServerError, "Failure finding unsolved problems\n"},
		{"unsolved lookup failure", nil, recommender.ErrFindUnsolvedProblems, http.StatusInternalServerError, "Could not find unsolved problems\n"},
		{"solved lookup failure", nil, recommender.ErrHashSolvedProblems, http.StatusInternalServerError, "Failure hashing solved problems\n"},
		{"other service error", nil, errors.New("service error"), http.StatusInternalServerError, "Failure recommending problems\n"},
		{"invalid score", []*recommender.ProbWithScore{{Score: math.NaN()}}, nil, http.StatusInternalServerError, "Failure creating response\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := &Handler{rec: recommendationProviderFunc(func(context.Context, recommender.Request) ([]*recommender.ProbWithScore, error) {
				return tc.recs, tc.err
			})}
			req := httptest.NewRequest(http.MethodPost, "/recommend", strings.NewReader(validRecommendBody))
			res := httptest.NewRecorder()
			h.HandleRecommend(res, req)
			assert.Equal(t, tc.status, res.Code)
			assert.Equal(t, tc.body, res.Body.String())
		})
	}
}
