package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
)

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
