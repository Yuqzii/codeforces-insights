package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// User is someone who has logged in with their Codeforces account.
type User struct {
	ID     int
	Handle string
}

// Session contains the data needed to log in a user. Only the hash of the session token is stored,
// so the contents of the db can't be used to log in.
type Session struct {
	CodeforcesID string
	Handle       string
	TokenHash    []byte
	ExpiresAt    time.Time
}

var ErrSessionNotFound = errors.New("did not find an active session")

// CreateSession creates the session's user if it is new, and updates the handle otherwise.
// Also removes all expired sessions.
func (db *db) CreateSession(ctx context.Context, s Session) error {
	return db.WithTx(ctx, func(q Querier) error {
		if _, err := q.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= NOW()`); err != nil {
			return fmt.Errorf("deleting expired sessions: %w", err)
		}

		_, err := q.Exec(ctx, `
			WITH session_user_id AS (
				INSERT INTO users (codeforces_id, handle)
				VALUES ($1, $2)
				ON CONFLICT (codeforces_id) DO UPDATE SET
					handle = EXCLUDED.handle
				RETURNING id
			)
			INSERT INTO sessions (token_hash, user_id, expires_at)
			SELECT $3, id, $4
			FROM session_user_id`,
			s.CodeforcesID, s.Handle, s.TokenHash, s.ExpiresAt,
		)
		if err != nil {
			return fmt.Errorf("inserting session: %w", err)
		}

		return nil
	})
}

func (db *db) GetSessionUser(ctx context.Context, tokenHash []byte) (*User, error) {
	var u User
	err := db.q.QueryRow(ctx, `
		SELECT u.id, u.handle
		FROM sessions AS s
		JOIN users AS u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > NOW()`,
		tokenHash,
	).Scan(&u.ID, &u.Handle)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, fmt.Errorf("querying session: %w", err)
	}

	return &u, nil
}

func (db *db) DeleteSession(ctx context.Context, tokenHash []byte) error {
	if _, err := db.q.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash); err != nil {
		return fmt.Errorf("deleting session: %w", err)
	}
	return nil
}
