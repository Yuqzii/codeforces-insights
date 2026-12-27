package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yuqzii/codeforces-insights/internal/db"
)

type fakeContests struct {
	err error
}

func (f fakeContests) GetContestDetails(_ context.Context, ids []int) ([]db.ContestDetails, error) {
	details := make([]db.ContestDetails, 0)
	for _, id := range ids {
		details = append(details, db.ContestDetails{
			ID: id, Name: "Round", Parallel: []int{},
			Problems: []db.ContestDetailsProblem{{Index: "A", Name: "Easy"}, {Index: "B"}},
		})
	}
	return details, f.err
}

func TestHandleContests(t *testing.T) {
	tests := []struct {
		name, req string
		provider  fakeContests
		status    int
		body      string
	}{
		{"valid", `{"ids":[1]}`, fakeContests{}, http.StatusOK,
			`[{"id":1,"name":"Round","problems":[{"index":"A","name":"Easy"},{"index":"B"}],` +
				`"parallel":[]}]` + "\n"},
		{"too large", `{"ids":[` + strings.Repeat("1,", maxContestsRequestSize) + `1]}`, fakeContests{},
			http.StatusRequestEntityTooLarge, "Request body too large\n"},
		{"db error", `{"ids":[1]}`, fakeContests{err: errors.New("secret")},
			http.StatusInternalServerError, "Failure getting contests\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := New(nil, nil, nil, nil, tt.provider)
			req := httptest.NewRequest(http.MethodPost, "/contests", strings.NewReader(tt.req))
			res := httptest.NewRecorder()
			h.HandleContests(res, req)

			assert.Equal(t, tt.status, res.Code)
			assert.Equal(t, tt.body, res.Body.String())
		})
	}
}
