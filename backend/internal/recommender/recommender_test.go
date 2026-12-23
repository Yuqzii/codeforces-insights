package recommender

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/db"
)

type mockProblemRepository struct {
	mock.Mock
}

func (m *mockProblemRepository) GetProblemsFromContests(ctx context.Context, ids []int) (
	map[int][]db.ContestProblem, error) {

	args := m.Called(ids)
	problems, _ := args.Get(0).(map[int][]db.ContestProblem)
	return problems, args.Error(1)
}

func (m *mockProblemRepository) GetProblemsWithTags(ctx context.Context, tags []string, minRat, maxRat int) (
	[]codeforces.Problem, error) {

	args := m.Called(tags, minRat, maxRat)
	problems, _ := args.Get(0).([]codeforces.Problem)
	return problems, args.Error(1)
}

func contestProblems(problems ...codeforces.Problem) []db.ContestProblem {
	result := make([]db.ContestProblem, len(problems))
	for i, p := range problems {
		result[i] = db.ContestProblem{ContestIndex: p.Index, Problem: p}
	}
	return result
}

func TestRecommend(t *testing.T) {
	m := new(mockProblemRepository)
	r := New(m)
	const (
		div2 = 4001
		div1 = 4000
	)
	own := codeforces.Problem{ContestID: div2, Index: "A", Tags: []string{"graphs"}, Rating: 1600}
	sharedSolved := codeforces.Problem{ContestID: div1, Index: "A", Tags: []string{"dp"}, Rating: 1600}
	sharedSeed := codeforces.Problem{ContestID: div1, Index: "B", Tags: []string{"dp"}, Rating: 1600}
	problems := map[int][]db.ContestProblem{
		div2: {
			{ContestIndex: "A", Problem: own},
			{ContestIndex: "B", Problem: sharedSolved},
			{ContestIndex: "C", Problem: sharedSeed},
		},
	}
	lowest := codeforces.Problem{ContestID: 1000, Index: "A", Tags: []string{"dp"}, Rating: 1500}
	middle := codeforces.Problem{ContestID: 2000, Index: "A", Tags: []string{"dp"}, Rating: 1600}
	highest := codeforces.Problem{ContestID: 3000, Index: "A", Tags: []string{"dp"}, Rating: 1700}
	m.On("GetProblemsFromContests", []int{div2}).Return(problems, nil).Once()
	m.On("GetProblemsFromContests", []int{div2, div2, div2, 999}).Return(problems, nil).Once()
	m.On("GetProblemsWithTags", []string{"dp"}, 1500, 1700).
		Return([]codeforces.Problem{highest, sharedSolved, sharedSeed, middle, lowest}, nil).Once()

	recs, err := r.Recommend(context.Background(), Request{
		Count: 2, MinRating: 1500, MaxRating: 1700, Lookback: 1,
		AcceptedSubmissions: []codeforces.Submission{
			{ContestID: 999, Problem: codeforces.Problem{ContestID: 999, Index: "Z"}, Timestamp: 1},
			{ContestID: div2, Problem: codeforces.Problem{ContestID: div2, Index: "B"},
				Author: codeforces.Party{ParticipantType: "CONTESTANT"}, Timestamp: 4},
			{ContestID: div2, Problem: codeforces.Problem{ContestID: div2, Index: "A"},
				Author: codeforces.Party{ParticipantType: "CONTESTANT"}, Timestamp: 3},
			{ContestID: div2, Problem: codeforces.Problem{ContestID: div2, Index: "Z"}, Timestamp: 2},
		},
	})

	require.NoError(t, err)
	require.Len(t, recs, 2)
	assert.Equal(t, []codeforces.Problem{middle, highest}, []codeforces.Problem{*recs[0].Problem, *recs[1].Problem})
	assert.Less(t, recs[0].Score, recs[1].Score)
	m.AssertExpectations(t)
}

func TestRecommendErrors(t *testing.T) {
	sub := codeforces.Submission{
		ContestID: 42,
		Problem:   codeforces.Problem{ContestID: 42, Index: "A"},
		Author:    codeforces.Party{ParticipantType: "CONTESTANT"},
	}
	repoErr := errors.New("repository error")
	cases := []struct {
		name        string
		subs        []codeforces.Submission
		setup       func(*mockProblemRepository)
		expectedErr error
	}{
		{"no seeds", []codeforces.Submission{sub}, func(m *mockProblemRepository) {
			m.On("GetProblemsFromContests", []int{42}).Return(map[int][]db.ContestProblem{
				42: contestProblems(sub.Problem),
			}, nil).Once()
		}, ErrNoUnsolvedProblems},
		{"invalid indices", []codeforces.Submission{sub, sub}, func(m *mockProblemRepository) {
			m.On("GetProblemsFromContests", []int{42}).Return(map[int][]db.ContestProblem{
				42: contestProblems(sub.Problem),
			}, nil).Once()
		}, ErrInvalidIndices},
		{"unsolved lookup failure", []codeforces.Submission{sub}, func(m *mockProblemRepository) {
			m.On("GetProblemsFromContests", []int{42}).Return(nil, repoErr).Once()
		}, ErrFindUnsolvedProblems},
		{"solved lookup failure", []codeforces.Submission{sub}, func(m *mockProblemRepository) {
			m.On("GetProblemsFromContests", []int{42}).Return(map[int][]db.ContestProblem{
				42: contestProblems(sub.Problem, codeforces.Problem{ContestID: 42, Index: "B"}),
			}, nil).Once()
			m.On("GetProblemsFromContests", []int{42}).Return(nil, repoErr).Once()
		}, ErrHashSolvedProblems},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := new(mockProblemRepository)
			tc.setup(m)
			recs, err := New(m).Recommend(context.Background(), Request{Lookback: 1, AcceptedSubmissions: tc.subs})
			assert.ErrorIs(t, err, tc.expectedErr)
			assert.Nil(t, recs)
			m.AssertExpectations(t)
		})
	}
}

func TestGetIdxOfTagConcurrentFirstUse(t *testing.T) {
	previousMaxProcs := runtime.GOMAXPROCS(1)
	t.Cleanup(func() {
		runtime.GOMAXPROCS(previousMaxProcs)
	})

	const workerCount = 128

	r := New(nil)
	indices := make([]int, workerCount)
	start := make(chan struct{})
	var ready sync.WaitGroup
	var done sync.WaitGroup
	ready.Add(workerCount)
	done.Add(workerCount)

	// Queue every lookup behind the write lock so they contend on the same tag's first use.
	r.mu.Lock()
	for i := range workerCount {
		go func() {
			defer done.Done()
			<-start
			ready.Done()
			indices[i] = r.getIdxOfTag("dp")
		}()
	}
	close(start)
	ready.Wait()
	runtime.Gosched()
	r.mu.Unlock()
	done.Wait()

	for i, idx := range indices {
		if idx != 0 {
			t.Fatalf("worker %d got tag index %d, want 0", i, idx)
		}
	}
	assert.Equal(t, map[string]int{"dp": 0}, r.tagToIndex)
}

func TestRecommendFromUnsolved(t *testing.T) {
	m := new(mockProblemRepository)
	r := New(m)

	emptySet := make(map[int64]struct{})

	t.Run("Filtering input problems", func(t *testing.T) {
		input := []*codeforces.Problem{{
			Name:  "Very cool Problem",
			Index: "A",
			Tags:  []string{"dp", "math"}},
		}

		expected := &ProbWithScore{
			Problem: &codeforces.Problem{
				Name:  "Cool Problem",
				Index: "B",
				Tags:  []string{"dp"},
			},
		}

		mockCall := m.On("GetProblemsWithTags", []string{"dp", "math"}, 0, 0).Return([]codeforces.Problem{
			*input[0], *expected.Problem,
		}, nil)
		defer mockCall.Unset()

		res, err := r.recommendFromUnsolved(context.Background(), input, emptySet, 1, 0, 0)
		assert.Nil(t, err)
		assert.NotZero(t, len(res))
		assert.Equal(t, expected.Problem.Name, res[0].Problem.Name, "Recommended same problem as in input.")
	})

	t.Run("Finding similarity", func(t *testing.T) {
		input := []*codeforces.Problem{
			{Index: "A", Tags: []string{"greedy", "graph"}},
		}

		expected := []codeforces.Problem{
			{Index: "C1", Tags: []string{"greedy", "dp"}},
			{Index: "C2", Tags: []string{"graph", "greedy"}},
		}

		allProbs := []codeforces.Problem{
			{Index: "B", Tags: []string{"math", "dsu"}},
		}
		allProbs = append(allProbs, expected...)
		mockCall := m.On("GetProblemsWithTags", []string{"graph", "greedy"}, 0, 0).Return(allProbs, nil)
		defer mockCall.Unset()

		res, err := r.recommendFromUnsolved(context.Background(), input, emptySet, 2, 0, 0)

		assert.Nil(t, err)
		assert.Equal(t, len(res), 2, "Did not recommend the correct amount of problems.")

		resProbs := make([]*codeforces.Problem, 0, 2)
		for _, ps := range res {
			resProbs = append(resProbs, ps.Problem)
		}

		slices.SortFunc(resProbs, func(a, b *codeforces.Problem) int {
			return int(a.Hash() - b.Hash())
		})
		slices.SortFunc(expected, func(a, b codeforces.Problem) int {
			return int(a.Hash() - b.Hash())
		})

		for i := range len(expected) {
			assert.Equal(t, expected[i], *resProbs[i])
		}
	})
}

func TestFindFirstUnsolvedProblem(t *testing.T) {
	m := new(mockProblemRepository)
	r := New(m)

	t.Run("No numbering", func(t *testing.T) {
		expected := codeforces.Problem{
			Name:      "Maybe Impossible Problem",
			ContestID: 1,
			Index:     "C",
			Rating:    2000,
			Tags:      []string{"dp", "brute force"},
		}

		mockCall := m.On("GetProblemsFromContests", []int{1}).Return(map[int][]db.ContestProblem{
			1: contestProblems([]codeforces.Problem{
				{
					Name:      "Impossible Problem",
					ContestID: 1,
					Index:     "D",
					Tags:      []string{"dp", "brute force"},
				}, {
					Name:      "More Possible Problem",
					ContestID: 1,
					Index:     "B",
					Tags:      []string{"dp", "brute force"},
				}, {
					Name:      "Super Easy Problem",
					ContestID: 1,
					Index:     "A",
					Tags:      []string{"dp", "brute force"},
				}, expected,
			}...),
		}, nil)
		defer mockCall.Unset()

		p, err := r.findFirstUnsolvedProblem(context.Background(), 1, []string{"B", "A", "D"})

		assert.Nil(t, err)
		assert.Equal(t, *p, expected)
	})

	t.Run("With numbering", func(t *testing.T) {
		expected := codeforces.Problem{
			Name:      "Kniv og Gaffel (Hard version)",
			ContestID: 42,
			Index:     "C2",
			Tags:      []string{"graph", "dsu"},
		}

		mockCall := m.On("GetProblemsFromContests", []int{42}).Return(map[int][]db.ContestProblem{
			42: contestProblems([]codeforces.Problem{
				{
					Name:      "Kniv og Gaffel (Easy version)",
					ContestID: 42,
					Index:     "C1",
					Tags:      []string{"graph", "dsu"},
				}, {
					Name:      "You should solve this",
					ContestID: 42,
					Index:     "A",
					Tags:      []string{"greedy", "brute force"},
				}, {
					Name:      "You should also solve this",
					ContestID: 42,
					Index:     "B",
					Tags:      []string{"greedy", "brute force"},
				},
				expected,
				{
					Name:      "Is this possible? (Easy)",
					ContestID: 42,
					Index:     "D1",
					Tags:      []string{"greedy", "brute force"},
				}, {
					Name:      "Is this possible? (Hard)",
					ContestID: 42,
					Index:     "D2",
					Tags:      []string{"greedy", "brute force"},
				},
			}...),
		}, nil)
		defer mockCall.Unset()

		p, err := r.findFirstUnsolvedProblem(context.Background(), 42, []string{"B", "A", "D1", "C1"})

		assert.Nil(t, err)
		assert.Equal(t, *p, expected)
	})

	t.Run("Last is unsolved", func(t *testing.T) {
		expected := codeforces.Problem{
			Name:      "Kniv og Gaffel (Hard version)",
			ContestID: 42,
			Index:     "C2",
			Tags:      []string{"graph", "dsu"},
		}

		mockCall := m.On("GetProblemsFromContests", []int{42}).Return(map[int][]db.ContestProblem{
			42: contestProblems([]codeforces.Problem{
				{
					Name:      "Kniv og Gaffel (Easy version)",
					ContestID: 42,
					Index:     "C1",
					Tags:      []string{"graph", "dsu"},
				}, {
					Name:      "You should solve this",
					ContestID: 42,
					Index:     "A",
					Tags:      []string{"greedy", "brute force"},
				}, {
					Name:      "You should also solve this",
					ContestID: 42,
					Index:     "B",
					Tags:      []string{"greedy", "brute force"},
				},
				expected,
			}...),
		}, nil)
		defer mockCall.Unset()

		p, err := r.findFirstUnsolvedProblem(context.Background(), 42, []string{"A", "B", "C1"})

		assert.Nil(t, err)
		assert.Equal(t, *p, expected)
	})
}

func TestGetSolvedProblemHashesIgnoresUnstoredIndices(t *testing.T) {
	tests := []struct {
		name          string
		storedIndices []string
		solvedIndices []string
		expected      []string
	}{
		{
			name:          "index greater than all stored indices",
			storedIndices: []string{"A", "B"},
			solvedIndices: []string{"A", "C", "B"},
			expected:      []string{"A", "B"},
		},
		{
			name:          "index missing between stored indices",
			storedIndices: []string{"A", "C"},
			solvedIndices: []string{"A", "B", "C"},
			expected:      []string{"A", "C"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const contestID = 42
			m := new(mockProblemRepository)
			r := New(m)

			storedProblems := make([]codeforces.Problem, len(tt.storedIndices))
			for i, index := range tt.storedIndices {
				storedProblems[i] = codeforces.Problem{ContestID: contestID, Index: index}
			}
			solvedProblems := make([]*codeforces.Problem, len(tt.solvedIndices))
			contestIDs := make([]int, len(tt.solvedIndices))
			for i, index := range tt.solvedIndices {
				solvedProblems[i] = &codeforces.Problem{ContestID: contestID, Index: index}
				contestIDs[i] = contestID
			}
			expectedHashes := make([]int64, len(tt.expected))
			for i, index := range tt.expected {
				expectedHashes[i] = codeforces.HashProblemIndex(contestID, index)
			}

			m.On("GetProblemsFromContests", contestIDs).Return(map[int][]db.ContestProblem{
				contestID: contestProblems(storedProblems...),
			}, nil).Once()

			actual, err := r.getSolvedProblemHashes(context.Background(), solvedProblems)

			assert.NoError(t, err)
			assert.Equal(t, expectedHashes, actual)
			m.AssertExpectations(t)
		})
	}
}

func TestFindSolvedRecentContests(t *testing.T) {
	m := new(mockProblemRepository)
	r := New(m)

	type args struct {
		subs     []codeforces.Submission
		lookback int
	}
	tests := []struct {
		name     string
		args     args
		expected map[int][]*codeforces.Problem
	}{
		{
			name: "Group problems by contests",
			args: args{
				lookback: 1,
				subs: []codeforces.Submission{
					{
						Timestamp: 200,
						ContestID: 100,
						Author:    codeforces.Party{ParticipantType: "CONTESTANT"},
						Problem:   codeforces.Problem{Index: "B"},
					}, {
						Timestamp: 100,
						ContestID: 100,
						Author:    codeforces.Party{ParticipantType: "CONTESTANT"},
						Problem:   codeforces.Problem{Index: "A"},
					},
				},
			},
			expected: map[int][]*codeforces.Problem{
				100: {{Index: "B"}, {Index: "A"}},
			},
		}, {
			name: "Ignore non-contestant submissions",
			args: args{
				lookback: 1,
				subs: []codeforces.Submission{
					{
						Timestamp: 825,
						ContestID: 67,
						Author:    codeforces.Party{ParticipantType: "CONTESTANT"},
						Problem:   codeforces.Problem{Index: "C"},
					}, {
						Timestamp: 1000,
						ContestID: 69,
						Author:    codeforces.Party{ParticipantType: "PRACTICE"},
						Problem:   codeforces.Problem{Index: "D"},
					}, {
						Timestamp: 600,
						ContestID: 67,
						Author:    codeforces.Party{ParticipantType: "CONTESTANT"},
						Problem:   codeforces.Problem{Index: "B"},
					},
				},
			},
			expected: map[int][]*codeforces.Problem{
				67: {{Index: "C"}, {Index: "B"}},
			},
		}, {
			name: "Empty input",
			args: args{
				lookback: 5,
				subs:     []codeforces.Submission{},
			},
			expected: map[int][]*codeforces.Problem{},
		}, {
			name: "Respect lookback",
			args: args{
				lookback: 2,
				subs: []codeforces.Submission{
					{
						Timestamp: 1000,
						ContestID: 420,
						Author:    codeforces.Party{ParticipantType: "CONTESTANT"},
						Problem:   codeforces.Problem{Index: "A"},
					}, {
						Timestamp: 2000,
						ContestID: 421,
						Author:    codeforces.Party{ParticipantType: "CONTESTANT"},
						Problem:   codeforces.Problem{Index: "B"},
					}, {
						Timestamp: 4267,
						ContestID: 670,
						Author:    codeforces.Party{ParticipantType: "CONTESTANT"},
						Problem:   codeforces.Problem{Index: "A"},
					},
				},
			},
			expected: map[int][]*codeforces.Problem{
				421: {{Index: "B"}},
				670: {{Index: "A"}},
			},
		},
	}

	for _, tt := range tests {
		// Update ContestID of argument problems.
		for i := range tt.args.subs {
			tt.args.subs[i].Problem.ContestID = tt.args.subs[i].ContestID
		}

		// Update ContestID of expected problems.
		for i := range tt.expected {
			for j := range tt.expected[i] {
				tt.expected[i][j].ContestID = i
			}
		}

		t.Run(tt.name, func(t *testing.T) {
			actual := r.findSolvedRecentContests(tt.args.subs, tt.args.lookback)

			assert.Equal(t, tt.expected, actual)
		})
	}
}
