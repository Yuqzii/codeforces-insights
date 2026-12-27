package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yuqzii/codeforces-insights/internal/virtual"
)

type fakeVirtual struct {
	perfs map[string][]virtual.VirtualPerformance
	err   error
}

func (f fakeVirtual) CalculatePerformances(_ context.Context, handle string) (
	[]virtual.VirtualPerformance, error) {

	return f.perfs[handle], f.err
}

func TestHandleVirtual(t *testing.T) {
	provider := fakeVirtual{perfs: map[string][]virtual.VirtualPerformance{
		"Tourist": {{
			ContestID: 1, Performance: 1600, RatingDelta: -20, VirtualRating: 1650,
			Timestamp: 100, IsVirtual: true, Rank: 7,
		}},
		"other": {{ContestID: 2, Performance: 1200}},
	}}

	tests := []struct {
		name, token string
		provider    fakeVirtual
		status      int
		body        string
	}{
		{"only own contests", "token", provider, http.StatusOK,
			`[{"contestId":1,"performance":1600,"ratingDelta":-20,"virtualRating":1650,` +
				`"timestamp":100,"isVirtual":true,"rank":7}]` + "\n"},
		{"not logged in", "", provider, http.StatusUnauthorized, "Not logged in\n"},
		{"expired session", "old", provider, http.StatusUnauthorized, "Not logged in\n"},
		{"calculation error", "token", fakeVirtual{err: errors.New("secret")},
			http.StatusInternalServerError, "Failure calculating virtual performance\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := New(nil, nil, nil, tt.provider, nil)
			req := httptest.NewRequest(http.MethodGet, "/virtual?handle=other", nil)
			if tt.token != "" {
				req.AddCookie(&http.Cookie{Name: sessionCookie, Value: tt.token})
			}
			res := httptest.NewRecorder()
			NewAuth(&fakeAuth{}, testFrontend).RequireUser(h.HandleVirtual)(res, req)

			assert.Equal(t, tt.status, res.Code)
			assert.Equal(t, tt.body, res.Body.String())
			assert.Equal(t, "no-store", res.Header().Get("Cache-Control"))
		})
	}
}
