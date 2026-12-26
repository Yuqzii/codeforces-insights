package db

import (
	"context"
	"testing"

	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
)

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
