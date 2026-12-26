package db

import (
	"context"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
)

func TestCreateSession(t *testing.T) {
	mock, db := setupMockDB(t)
	s := Session{CodeforcesID: "42", Handle: "tourist", TokenHash: []byte("hash"), ExpiresAt: time.Now()}

	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM sessions WHERE expires_at <= NOW\(\)`).
		WillReturnResult(pgxmock.NewResult("DELETE", 3))
	mock.ExpectExec(`INSERT INTO users .* INSERT INTO sessions`).
		WithArgs(s.CodeforcesID, s.Handle, s.TokenHash, s.ExpiresAt).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectCommit()

	assert.NoError(t, db.CreateSession(context.Background(), s))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetSessionUser(t *testing.T) {
	ctx := context.Background()
	mock, db := setupMockDB(t)
	hash := []byte("hash")
	const query = `SELECT u.id, u.handle .* WHERE s.token_hash = \$1 AND s.expires_at > NOW\(\)`
	columns := []string{"id", "handle"}

	mock.ExpectQuery(query).WithArgs(hash).
		WillReturnRows(pgxmock.NewRows(columns).AddRow(1, "tourist"))
	user, err := db.GetSessionUser(ctx, hash)
	assert.NoError(t, err)
	assert.Equal(t, &User{ID: 1, Handle: "tourist"}, user)

	mock.ExpectQuery(query).WithArgs(hash).WillReturnRows(pgxmock.NewRows(columns))
	_, err = db.GetSessionUser(ctx, hash)
	assert.ErrorIs(t, err, ErrSessionNotFound)
}
