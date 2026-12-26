package db

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
)

func setupMockDB(t *testing.T) (pgxmock.PgxPoolIface, *db) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to set up mock DB: %v", err)
	}

	return mock, &db{q: mock}
}

func TestCorrectProblemIndices(t *testing.T) {
	tests := []struct {
		name  string
		input []probWithDiv
		wants map[int][]string
	}{
		{
			name: "single contest",
			input: []probWithDiv{{
				Problem: codeforces.Problem{ContestID: 2, Index: "A"},
				Div:     2,
			}, {
				Problem: codeforces.Problem{ContestID: 2, Index: "B"},
				Div:     2,
			}, {
				Problem: codeforces.Problem{ContestID: 2, Index: "C"},
				Div:     2,
			}},
			wants: map[int][]string{2: {"A", "B", "C"}},
		}, {
			name: "multiple contests",
			input: []probWithDiv{{
				Problem: codeforces.Problem{ContestID: 2, Index: "A"},
				Div:     2,
			}, {

				Problem: codeforces.Problem{ContestID: 2, Index: "B"},
				Div:     2,
			}, {
				Problem: codeforces.Problem{ContestID: 1, Index: "A"},
				Div:     1,
			}, {
				Problem: codeforces.Problem{ContestID: 1, Index: "B"},
				Div:     1,
			}},
			wants: map[int][]string{
				2: {"A", "B", "C", "D"},
				1: {"A", "B"},
			},
		}, {
			name: "multiple contests with problem numbers",
			input: []probWithDiv{{
				Problem: codeforces.Problem{ContestID: 3, Index: "A1"},
				Div:     3,
			}, {
				Problem: codeforces.Problem{ContestID: 3, Index: "A2"},
				Div:     3,
			}, {
				Problem: codeforces.Problem{ContestID: 2, Index: "A"},
				Div:     2,
			}, {
				Problem: codeforces.Problem{ContestID: 2, Index: "B1"},
				Div:     2,
			}, {
				Problem: codeforces.Problem{ContestID: 2, Index: "B2"},
				Div:     2,
			}},
			wants: map[int][]string{
				3: {"A1", "A2", "B", "C1", "C2"},
				2: {"A", "B1", "B2"},
			},
		}, {
			name: "three divisions",
			input: []probWithDiv{
				{Problem: codeforces.Problem{ContestID: 3, Index: "A"}, Div: 3},
				{Problem: codeforces.Problem{ContestID: 2, Index: "A"}, Div: 2},
				{Problem: codeforces.Problem{ContestID: 1, Index: "A"}, Div: 1},
			},
			wants: map[int][]string{
				3: {"A", "B", "C"},
				2: {"A", "B"},
				1: {"A"},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mp := make(map[int][]ContestProblem)
			_, got, err := correctProblemIndices(test.input, mp)
			require.Nil(t, err)

			require.Len(t, got, len(test.wants))
			for id, indices := range test.wants {
				probs := got[id]
				require.Len(t, probs, len(indices))
				stored := test.input[len(test.input)-len(indices):]
				for i, p := range probs {
					assert.Equal(t, indices[i], p.ContestIndex, "contest %d, problem %d", id, i)
					assert.Equal(t, strings.TrimSpace(stored[i].Index), p.Problem.Index)
					assert.Equal(t, stored[i].ContestID, p.Problem.ContestID)
				}
			}
		})
	}
}

func TestCorrectProblemIndicesKeepsCanonicalIdentity(t *testing.T) {
	problems := []probWithDiv{
		{Problem: codeforces.Problem{ContestID: 42, Index: "A"}, Div: 2},
		{Problem: codeforces.Problem{ContestID: 41, Index: "A  "}, Div: 1},
	}
	_, got, err := correctProblemIndices(problems, make(map[int][]ContestProblem))
	require.NoError(t, err)
	shared := ContestProblem{ContestIndex: "B", Problem: codeforces.Problem{ContestID: 41, Index: "A"}}
	assert.Equal(t, []ContestProblem{
		{ContestIndex: "A", Problem: problems[0].Problem},
		shared,
	}, got[42])
	assert.Equal(t, []ContestProblem{
		{ContestIndex: "A", Problem: shared.Problem},
	}, got[41])
}

func TestCorrectProblemIndicesTooManyProblems(t *testing.T) {
	problems := []probWithDiv{
		{Problem: codeforces.Problem{ContestID: 42, Index: "Z"}, Div: 2},
		{Problem: codeforces.Problem{ContestID: 41, Index: "A"}, Div: 1},
	}
	_, _, err := correctProblemIndices(problems, make(map[int][]ContestProblem))
	require.ErrorIs(t, err, ErrTooManyProblems)
}

func TestGetProblemsFromContestsBatchMatchesIndividualLookups(t *testing.T) {
	mock, db := setupMockDB(t)
	const (
		div1 = 41
		div2 = 42
	)
	startTime := time.Unix(1, 0)
	newRows := func(includeDiv2 bool) *pgxmock.Rows {
		rows := pgxmock.NewRows([]string{"name", "index", "rating", "tags", "contest_id", "div", "start_time"})
		if includeDiv2 {
			rows.AddRow("Div. 2 A", "A", 900, []string{"math"}, div2, 2, startTime).
				AddRow("Div. 2 B", "B", 1100, []string{"math"}, div2, 2, startTime)
		}
		return rows.AddRow("Div. 1 A", "A", 1500, []string{"math"}, div1, 1, startTime).
			AddRow("Div. 1 B", "B", 1800, []string{"math"}, div1, 1, startTime).
			AddRow("Div. 1 C", "C", 2100, []string{"math"}, div1, 1, startTime)
	}
	const query = "SELECT DISTINCT p.name"
	mock.ExpectQuery(query).WithArgs([]int{div1, div2}).WillReturnRows(newRows(true))
	mock.ExpectQuery(query).WithArgs([]int{div1}).WillReturnRows(newRows(false))
	mock.ExpectQuery(query).WithArgs([]int{div2}).WillReturnRows(newRows(true))
	mock.ExpectQuery(query).WithArgs([]int{99}).WillReturnRows(pgxmock.NewRows(nil))

	ctx := context.Background()
	batch, err := db.GetProblemsFromContests(ctx, []int{div1, div2})
	require.NoError(t, err)
	for _, id := range []int{div1, div2} {
		individual, err := db.GetProblemsFromContests(ctx, []int{id})
		require.NoError(t, err)
		assert.Equal(t, individual[id], batch[id])
	}
	_, err = db.GetProblemsFromContests(ctx, []int{99})
	require.ErrorIs(t, err, ErrNoProblemsForContests)
	require.NoError(t, mock.ExpectationsWereMet())
}
