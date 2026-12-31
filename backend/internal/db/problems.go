package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
)

var ErrNoProblemsForContests = errors.New("there are no stored problems for these contests")
var ErrTooManyProblems = errors.New("amount of problems exceeds alphabet")

// ContestProblem pairs a stored problem with its index in a specific contest.
// The index may shift when divisions share problems.
type ContestProblem struct {
	ContestIndex string
	Problem      codeforces.Problem
}

func (db *db) GetProblemsWithTags(ctx context.Context, tags []string, minRat, maxRat int) (
	[]codeforces.Problem, error) {

	return db.GetProblemsWithTagsTx(ctx, db.q, tags, minRat, maxRat)
}

func (db *db) GetProblemsWithTagsTx(ctx context.Context, q Querier, tags []string, minRat, maxRat int) (
	[]codeforces.Problem, error) {

	rows, err := q.Query(ctx, `
		SELECT
			p.name,
			p.index,
			p.rating,
			p.tags,
			c.contest_id
		FROM problems p
		JOIN contests c ON p.contest_id = c.id
		WHERE 
			p.tags && $1 AND
			p.rating >= $2 AND p.rating <= $3`,
		tags, minRat, maxRat,
	)
	if err != nil {
		return nil, fmt.Errorf("querying problems: %w", err)
	}

	problems, err := pgx.CollectRows(rows, pgx.RowToStructByName[codeforces.Problem])
	if err != nil {
		return nil, fmt.Errorf("collecting rows: %w", err)
	}

	for i := range problems {
		problems[i].Index = strings.TrimSpace(problems[i].Index)
	}

	return problems, nil
}

// @param id External Codeforces ID of the contest.
// @return Map of problems slices belonging to the specified contests in ascending order of index.
func (db *db) GetProblemsFromContests(ctx context.Context, ids []int) (map[int][]ContestProblem, error) {
	return db.GetProblemsFromContestsTx(ctx, db.q, ids)
}

func (db *db) GetProblemsFromContestsTx(ctx context.Context, q Querier, ids []int) (
	map[int][]ContestProblem, error) {

	rows, err := q.Query(ctx, `
		WITH reference_contest AS (
			SELECT COALESCE(div, 0) AS div, start_time, contest_id
			FROM contests
			WHERE contest_id = ANY($1)
		)
		SELECT DISTINCT
			p.name,
			p.index,
			COALESCE(p.rating, 0) AS rating,
			p.tags,
			c.contest_id,
			COALESCE(c.div, 0) AS div,
			c.start_time
		FROM problems p
		JOIN contests c ON p.contest_id = c.id
		CROSS JOIN reference_contest rc
		WHERE
			c.start_time = rc.start_time AND
			COALESCE(c.div, 0) <= rc.div
		ORDER BY c.start_time ASC, COALESCE(c.div, 0) DESC, p.index ASC`,
		ids,
	)
	if err != nil {
		return nil, fmt.Errorf("querying problems: %w", err)
	}

	// Problems from contests sharing problems are grouped together in probsDiv.
	// When a new "group" starts the indices are corrected and problems are pushed into the problems slice,
	// and probsDiv is cleared.
	probsDiv := make([]probWithDiv, 0)
	problems := make(map[int][]ContestProblem)
	for rows.Next() {
		var prob probWithDiv
		err := rows.Scan(&prob.Name, &prob.Index, &prob.Rating, &prob.Tags,
			&prob.ContestID, &prob.Div, &prob.StartTime,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning row into problem: %w", err)
		}

		n := len(probsDiv)
		if n > 0 && !probsDiv[n-1].StartTime.Equal(prob.StartTime) {
			probsDiv, problems, err = correctProblemIndices(probsDiv, problems)
			if err != nil {
				return nil, fmt.Errorf("correcting problem indices: %w", err)
			}
		}

		probsDiv = append(probsDiv, prob)
	}

	_, problems, err = correctProblemIndices(probsDiv, problems)
	if err != nil {
		return nil, fmt.Errorf("correcting problem indices: %w", err)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading rows: %w", err)
	}

	if len(problems) == 0 {
		return nil, ErrNoProblemsForContests
	}

	return problems, nil
}

func (db *db) UpsertProblem(ctx context.Context, p *codeforces.Problem) error {
	return db.UpsertProblemTx(ctx, db.q, p)
}

func (db *db) UpsertProblemTx(ctx context.Context, q Querier, p *codeforces.Problem) error {
	_, err := q.Exec(ctx, `
		INSERT INTO problems (contest_id, index, name, rating, tags)
		VALUES (
			(SELECT id FROM contests WHERE contest_id = $1),
			$2, $3, NULLIF($4, 0), $5
		)
		ON CONFLICT (contest_id, index)
		DO UPDATE SET
			name = EXCLUDED.name,
			rating = EXCLUDED.rating,
			tags = EXCLUDED.tags`,
		p.ContestID, p.Index, p.Name, p.Rating, p.Tags,
	)

	return err
}

// @return Amount of problems inserted or updated.
func (db *db) UpsertProblemsBatch(ctx context.Context, probs []codeforces.Problem) (int64, error) {
	return db.UpsertProblemsBatchTx(ctx, db.q, probs)
}

func (db *db) UpsertProblemsBatchTx(ctx context.Context, q Querier, probs []codeforces.Problem) (int64, error) {
	batch := &pgx.Batch{}

	query := `
		INSERT INTO problems (contest_id, index, name, rating, tags)
		SELECT c.id, $2, $3, NULLIF($4, 0), $5
		FROM contests c WHERE c.contest_id = $1
		ON CONFLICT (contest_id, index)
		DO UPDATE SET
			name = EXCLUDED.name,
			rating = EXCLUDED.rating,
			tags = EXCLUDED.tags`

	for _, p := range probs {
		batch.Queue(query, p.ContestID, p.Index, p.Name, p.Rating, p.Tags)
	}

	res := q.SendBatch(ctx, batch)
	defer res.Close() //nolint:errcheck

	var affected int64
	for i := range probs {
		cmd, err := res.Exec()
		if err != nil {
			return 0, fmt.Errorf("batch item %d: %w", i, err)
		}
		affected += cmd.RowsAffected()
	}

	return affected, nil
}

func (db *db) UpsertContestProblemsTx(ctx context.Context, q Querier,
	probs []codeforces.Problem, internalContestID int) error {

	batch := &pgx.Batch{}
	for _, p := range probs {
		batch.Queue(`
			INSERT INTO contest_problems (contest_id, index, name, points)
			VALUES ($1, $2, $3, NULLIF($4::real, 0))
			ON CONFLICT (contest_id, index)
			DO UPDATE SET
				name = EXCLUDED.name,
				points = EXCLUDED.points`,
			internalContestID, p.Index, p.Name, p.Points)
	}

	if err := q.SendBatch(ctx, batch).Close(); err != nil {
		return fmt.Errorf("closing batch result: %w", err)
	}

	return nil
}

type probWithDiv struct {
	codeforces.Problem
	Div       int       `db:"div"`
	StartTime time.Time `db:"start_time"`
}

// Records the index in each contest separately from the stored problem identity.
// @param probsDiv Slice of probWithDiv, must be sorted by div descending, and then by index ascending.
func correctProblemIndices(probsDiv []probWithDiv, probs map[int][]ContestProblem) (
	[]probWithDiv, map[int][]ContestProblem, error) {

	increments := make(map[int]uint8)

	for i, p := range probsDiv {
		problem := p.Problem
		problem.Index = strings.TrimSpace(problem.Index)

		if _, ok := increments[p.ContestID]; !ok {
			increments[p.ContestID] = 0
		}
		nextDivision := i < len(probsDiv)-1 && probsDiv[i+1].Div < p.Div
		for id, increment := range increments {
			index, err := shiftIndex(problem.Index, increment)
			if err != nil {
				return nil, nil, err
			}
			probs[id] = append(probs[id], ContestProblem{ContestIndex: index, Problem: problem})

			if nextDivision {
				nextIncrement := index[0] - 'A' + 1
				if nextIncrement >= 26 {
					return nil, nil, ErrTooManyProblems
				}
				increments[id] = nextIncrement
			}
		}
	}

	probsDiv = probsDiv[:0]

	return probsDiv, probs, nil
}

func shiftIndex(index string, increment uint8) (string, error) {
	// Early check for large increment to avoid possible overflow when adding later.
	if increment >= 26 {
		return "", ErrTooManyProblems
	}

	b := []byte(index)
	b[0] += increment
	if b[0] > 'Z' {
		return "", ErrTooManyProblems
	}

	return string(b), nil
}
