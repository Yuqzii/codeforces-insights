package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// ContestDetails is what is needed to show a contest and which of its problems a user has solved.
type ContestDetails struct {
	ID       int                     `json:"id"`
	Name     string                  `json:"name"`
	Problems []ContestDetailsProblem `json:"problems"`
	// Contests held at the same time, such as the other division. These often share problems.
	Parallel []int `json:"parallel"`
}

type ContestDetailsProblem struct {
	Index string `json:"index"`
	Name  string `json:"name,omitempty"` // Empty if unknown.
}

type contestWithProblems struct {
	ID             int       `db:"contest_id"`
	Name           string    `db:"name"`
	Div            int       `db:"div"`
	StartTime      time.Time `db:"start_time"`
	Indices        []string  `db:"indices"`         // From contest_problems, empty if not fetched.
	ProblemIndices []string  `db:"problem_indices"` // From problems, which lacks shared problems.
	ProblemNames   []string  `db:"problem_names"`
}

// Contests that are not stored are left out of the result.
// @param ids External Codeforces IDs of the contests.
func (db *db) GetContestDetails(ctx context.Context, ids []int) ([]ContestDetails, error) {
	rows, err := db.q.Query(ctx, `
		SELECT
			c.contest_id,
			c.name,
			COALESCE(c.div, 0) AS div,
			c.start_time,
			ARRAY(SELECT RTRIM(cp.index) FROM contest_problems cp
				WHERE cp.contest_id = c.id ORDER BY cp.index) AS indices,
			ARRAY(SELECT RTRIM(p.index) FROM problems p
				WHERE p.contest_id = c.id ORDER BY p.index) AS problem_indices,
			ARRAY(SELECT p.name FROM problems p
				WHERE p.contest_id = c.id ORDER BY p.index) AS problem_names
		FROM contests c
		WHERE c.start_time IN (SELECT start_time FROM contests WHERE contest_id = ANY($1))
		ORDER BY c.start_time, COALESCE(c.div, 0) DESC, c.contest_id`,
		ids,
	)
	if err != nil {
		return nil, fmt.Errorf("querying contest details: %w", err)
	}

	contests, err := pgx.CollectRows(rows, pgx.RowToStructByName[contestWithProblems])
	if err != nil {
		return nil, fmt.Errorf("collecting rows: %w", err)
	}

	return toContestDetails(contests, ids), nil
}

// @param contests Must include all contests held at the same time as the requested ones,
// sorted by div descending.
func toContestDetails(contests []contestWithProblems, ids []int) []ContestDetails {
	requested := make(map[int]struct{}, len(ids))
	for _, id := range ids {
		requested[id] = struct{}{}
	}
	parallel := make(map[int64][]*contestWithProblems)
	for i := range contests {
		start := contests[i].StartTime.Unix()
		parallel[start] = append(parallel[start], &contests[i])
	}

	details := make([]ContestDetails, 0, len(ids))
	for i := range contests {
		c := &contests[i]
		if _, ok := requested[c.ID]; !ok {
			continue
		}

		others := make([]int, 0)
		for _, other := range parallel[c.StartTime.Unix()] {
			if other.ID != c.ID {
				others = append(others, other.ID)
			}
		}
		details = append(details, ContestDetails{
			ID:       c.ID,
			Name:     c.Name,
			Problems: contestDetailsProblems(c, parallel[c.StartTime.Unix()]),
			Parallel: others,
		})
	}
	return details
}

// Lists all problems of a contest in order. The problems table only has each shared problem once,
// in the hardest division, so the names missing from an easier division are the problems of the
// harder one, in the same order.
// Contests without contest problems only get the ones in the problems table, as it is not known
// how many problems they share. This applies to unrated contests and those not fetched since the
// contest_problems table was added.
func contestDetailsProblems(
	c *contestWithProblems, parallel []*contestWithProblems,
) []ContestDetailsProblem {
	names := make(map[string]string, len(c.ProblemIndices))
	for i, index := range c.ProblemIndices {
		names[index] = c.ProblemNames[i]
	}

	indices := c.Indices
	if len(indices) == 0 {
		indices = c.ProblemIndices
	}

	var shared []string
	for _, other := range parallel {
		if other.Div < c.Div {
			shared = append(shared, other.ProblemNames...)
		}
	}

	problems := make([]ContestDetailsProblem, 0, len(indices))
	for _, index := range indices {
		name, ok := names[index]
		if !ok && len(shared) > 0 {
			name, shared = shared[0], shared[1:]
		}
		problems = append(problems, ContestDetailsProblem{Index: index, Name: name})
	}
	return problems
}
