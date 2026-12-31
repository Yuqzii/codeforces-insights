package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
)

// ContestDetails is used to show a contest and which of its problems a user has solved.
type ContestDetails struct {
	ID       int                     `json:"id" db:"contest_id"`
	Name     string                  `json:"name" db:"name"`
	Problems []ContestDetailsProblem `json:"problems" db:"problems"`
	// Contests held at the same time, such as the other division. These often share problems.
	Parallel []int `json:"parallel" db:"parallel"`
}

type ContestDetailsProblem struct {
	Index string `json:"index"`
	Name  string `json:"name,omitempty"` // Empty if unknown.
}

// @param ids External Codeforces IDs of the contests.
func (db *db) GetContestDetails(ctx context.Context, ids []int) ([]ContestDetails, error) {
	rows, err := db.q.Query(ctx, `
		SELECT
			c.contest_id,
			c.name,
			COALESCE((
				SELECT JSON_AGG(
					JSON_BUILD_OBJECT('index', RTRIM(cp.index), 'name', cp.name) ORDER BY cp.index
				)
				FROM contest_problems cp WHERE cp.contest_id = c.id
			), '[]') AS problems,
			ARRAY_REMOVE(
				ARRAY_AGG(other.contest_id ORDER BY other.contest_id), NULL
			) AS parallel
		FROM contests c
		LEFT JOIN contests other ON other.start_time = c.start_time AND other.id <> c.id
		WHERE c.contest_id = ANY($1)
		GROUP BY c.id
		ORDER BY c.contest_id`,
		ids,
	)
	if err != nil {
		return nil, fmt.Errorf("querying contest details: %w", err)
	}

	contests, err := pgx.CollectRows(rows, pgx.RowToStructByName[ContestDetails])
	if err != nil {
		return nil, fmt.Errorf("collecting rows: %w", err)
	}

	return contests, nil
}

func (db *db) ContestExists(ctx context.Context, id int) (exists bool, err error) {
	err = db.q.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM contests WHERE contest_id=$1)`, id,
	).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, err
}

func (db *db) ContestsExists(ctx context.Context, ids []int) (existingIDs map[int]struct{}, err error) {
	rows, err := db.q.Query(ctx, `
		SELECT contest_id FROM contests WHERE contest_id = ANY($1)`,
		ids,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	existingIDs = make(map[int]struct{})
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		existingIDs[id] = struct{}{}
	}

	return existingIDs, nil
}

func (db *db) FindStaleContests(ctx context.Context, age time.Duration) (ids []int, err error) {
	limit := time.Now().Add(-age)

	rows, err := db.q.Query(ctx, `
		SELECT contest_id FROM contests WHERE updated_at < $1`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("finding contests updated before %v: %w", limit, err)
	}

	for rows.Next() {
		var id int
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	return ids, nil
}

// Contests that are not stored are left out of the result.
// @param ids External Codeforces IDs of the contests.
func (db *db) ContestsWithIDs(ctx context.Context, ids []int) ([]codeforces.Contest, error) {
	rows, err := db.q.Query(ctx, `
		SELECT contest_id, name, start_time, duration, COALESCE(scoring_duration, 0),
			COALESCE(div, 0), COALESCE(type, '')
		FROM contests
		WHERE contest_id = ANY($1)`,
		ids,
	)
	if err != nil {
		return nil, fmt.Errorf("querying contests: %w", err)
	}

	contests, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (codeforces.Contest, error) {
		var c codeforces.Contest
		err := row.Scan(&c.ID, &c.Name, &c.StartTime, &c.Duration, &c.ScoringDuration, &c.Div, &c.Type)
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("collecting rows: %w", err)
	}

	return contests, nil
}

func (db *db) UpsertContest(ctx context.Context, c *codeforces.Contest) (id int, err error) {
	return db.UpsertContestTx(ctx, db.q, c)
}

func (db *db) UpsertContestTx(ctx context.Context, q Querier, c *codeforces.Contest) (id int, err error) {
	err = q.QueryRow(ctx, `
		INSERT INTO contests (contest_id, name, start_time, duration, scoring_duration, div, type)
		VALUES ($1, $2, $3, $4, NULLIF($5, 0), NULLIF($6, 0), NULLIF($7, ''))
		ON CONFLICT (contest_id) DO UPDATE SET
			name = EXCLUDED.name,
			start_time = EXCLUDED.start_time,
			duration = EXCLUDED.duration,
			scoring_duration = EXCLUDED.scoring_duration,
			div = EXCLUDED.div,
			type = EXCLUDED.type
		RETURNING id`,
		c.ID, c.Name, c.StartTime, c.Duration, c.ScoringDuration, c.Div, c.Type,
	).Scan(&id)
	return id, err
}
