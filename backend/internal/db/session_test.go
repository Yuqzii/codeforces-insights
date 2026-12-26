package db

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
)

func TestCreateSession(t *testing.T) {
	ctx := context.Background()
	s := Session{
		CodeforcesID: "42",
		Handle:       "tourist",
		TokenHash:    []byte("hash"),
		ExpiresAt:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	t.Run("Successful insert", func(t *testing.T) {
		mock, db := setupMockDB(t)
		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM sessions WHERE expires_at <= NOW\(\)`).
			WillReturnResult(pgxmock.NewResult("DELETE", 3))
		mock.ExpectExec(`INSERT INTO users .* INSERT INTO sessions`).
			WithArgs(s.CodeforcesID, s.Handle, s.TokenHash, s.ExpiresAt).
			WillReturnResult(pgxmock.NewResult("INSERT", 1))
		mock.ExpectCommit()

		assert.NoError(t, db.CreateSession(ctx, s))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Insert error", func(t *testing.T) {
		mock, db := setupMockDB(t)
		insertErr := errors.New("insert failed")
		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM sessions`).WillReturnResult(pgxmock.NewResult("DELETE", 0))
		mock.ExpectExec(`INSERT INTO users`).
			WithArgs(s.CodeforcesID, s.Handle, s.TokenHash, s.ExpiresAt).
			WillReturnError(insertErr)
		mock.ExpectRollback()

		assert.ErrorIs(t, db.CreateSession(ctx, s), insertErr)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetSessionUser(t *testing.T) {
	ctx := context.Background()
	hash := []byte("hash")
	const query = `SELECT u.id, u.handle .* WHERE s.token_hash = \$1 AND s.expires_at > NOW\(\)`

	t.Run("Active session", func(t *testing.T) {
		mock, db := setupMockDB(t)
		mock.ExpectQuery(query).
			WithArgs(hash).
			WillReturnRows(pgxmock.NewRows([]string{"id", "handle"}).AddRow(1, "tourist"))

		user, err := db.GetSessionUser(ctx, hash)
		assert.NoError(t, err)
		assert.Equal(t, &User{ID: 1, Handle: "tourist"}, user)
	})

	t.Run("No active session", func(t *testing.T) {
		mock, db := setupMockDB(t)
		mock.ExpectQuery(query).
			WithArgs(hash).
			WillReturnRows(pgxmock.NewRows([]string{"id", "handle"}))

		user, err := db.GetSessionUser(ctx, hash)
		assert.ErrorIs(t, err, ErrSessionNotFound)
		assert.Nil(t, user)
	})

	t.Run("Query error", func(t *testing.T) {
		mock, db := setupMockDB(t)
		mock.ExpectQuery(query).WithArgs(hash).WillReturnError(errors.New("query failed"))

		_, err := db.GetSessionUser(ctx, hash)
		assert.Error(t, err)
		assert.NotErrorIs(t, err, ErrSessionNotFound)
	})
}

func TestDeleteSession(t *testing.T) {
	mock, db := setupMockDB(t)
	hash := []byte("hash")
	mock.ExpectExec(`DELETE FROM sessions WHERE token_hash = \$1`).
		WithArgs(hash).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))

	assert.NoError(t, db.DeleteSession(context.Background(), hash))
	assert.NoError(t, mock.ExpectationsWereMet())
}
