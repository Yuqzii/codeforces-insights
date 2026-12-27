package db

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestToContestDetails(t *testing.T) {
	start := time.Unix(1, 0)
	div2 := contestWithProblems{
		ID: 42, Name: "Round (Div. 2)", Div: 2, StartTime: start,
		// The shared problems are not always the last ones.
		Indices:        []string{"A", "B", "C", "D1", "D2"},
		ProblemIndices: []string{"A", "C"},
		ProblemNames:   []string{"Easy", "Medium"},
	}
	div1 := contestWithProblems{
		ID: 41, Name: "Round (Div. 1)", Div: 1, StartTime: start,
		Indices:        []string{"A", "B1", "B2", "C"},
		ProblemIndices: []string{"A", "B1", "B2", "C"},
		ProblemNames:   []string{"Shared", "Hard 1", "Hard 2", "Hardest"},
	}
	later := contestWithProblems{
		ID: 43, Name: "Later", Div: 2, StartTime: start.Add(time.Hour),
		Indices: []string{"A"},
	}
	notFetched := div2
	notFetched.Indices = nil

	tests := []struct {
		name     string
		contests []contestWithProblems
		ids      []int
		want     []ContestDetails
	}{
		{"shared problems", []contestWithProblems{div2, div1}, []int{42}, []ContestDetails{{
			ID: 42, Name: "Round (Div. 2)", Parallel: []int{41},
			Problems: []ContestDetailsProblem{
				{"A", "Easy"}, {"B", "Shared"}, {"C", "Medium"}, {"D1", "Hard 1"}, {"D2", "Hard 2"},
			},
		}}},
		{"harder division gets nothing from the easier", []contestWithProblems{div2, div1, later},
			[]int{41, 43}, []ContestDetails{{
				ID: 41, Name: "Round (Div. 1)", Parallel: []int{42},
				Problems: []ContestDetailsProblem{
					{"A", "Shared"}, {"B1", "Hard 1"}, {"B2", "Hard 2"}, {"C", "Hardest"},
				},
			}, {
				ID: 43, Name: "Later", Parallel: []int{}, Problems: []ContestDetailsProblem{{"A", ""}},
			}}},
		{"no contest problems", []contestWithProblems{notFetched, div1}, []int{42},
			[]ContestDetails{{
				ID: 42, Name: "Round (Div. 2)", Parallel: []int{41},
				Problems: []ContestDetailsProblem{{"A", "Easy"}, {"C", "Medium"}},
			}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, toContestDetails(tt.contests, tt.ids))
		})
	}
}
