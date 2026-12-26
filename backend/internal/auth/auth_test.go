package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/db"
)

var testConfig = Config{
	ClientID:     "client-id",
	ClientSecret: "a-client-secret-that-is-long-enough",
	RedirectURI:  "https://localhost/api/auth/callback",
}

type fakeSessions struct {
	created []db.Session
	err     error
}

func (f *fakeSessions) CreateSession(_ context.Context, s db.Session) error {
	f.created = append(f.created, s)
	return f.err
}

func (f *fakeSessions) GetSessionUser(_ context.Context, tokenHash []byte) (*db.User, error) {
	for _, s := range f.created {
		if string(s.TokenHash) == string(tokenHash) {
			return &db.User{ID: 1, Handle: s.Handle}, nil
		}
	}
	return nil, db.ErrSessionNotFound
}

func (f *fakeSessions) DeleteSession(_ context.Context, tokenHash []byte) error {
	for i, s := range f.created {
		if string(s.TokenHash) == string(tokenHash) {
			f.created = append(f.created[:i], f.created[i+1:]...)
			break
		}
	}
	return f.err
}

func validClaims() jwt.MapClaims {
	return jwt.MapClaims{
		"iss":    issuer,
		"aud":    testConfig.ClientID,
		"sub":    "42",
		"handle": "Tourist",
		"exp":    time.Now().Add(time.Hour).Unix(),
	}
}

func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	require.NoError(t, err)
	return token
}

// Returns an Authenticator using a fake token endpoint that responds with the provided values.
func setupAuth(t *testing.T, status int, resp map[string]any) (*Authenticator, *fakeSessions) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.NoError(t, r.ParseForm())
		assert.Equal(t, url.Values{
			"grant_type":    {"authorization_code"},
			"code":          {"code"},
			"client_id":     {testConfig.ClientID},
			"client_secret": {testConfig.ClientSecret},
			"redirect_uri":  {testConfig.RedirectURI},
		}, r.PostForm)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		assert.NoError(t, json.NewEncoder(w).Encode(resp))
	}))
	t.Cleanup(server.Close)

	sessions := &fakeSessions{}
	a := New(testConfig, sessions)
	a.oauth.Endpoint.TokenURL = server.URL
	return a, sessions
}

func tokenResponse(idToken string) map[string]any {
	return map[string]any{"access_token": "access", "token_type": "Bearer", "id_token": idToken}
}

func TestLoginURL(t *testing.T) {
	u, err := url.Parse(New(testConfig, nil).LoginURL("some-state"))
	require.NoError(t, err)
	assert.Equal(t, "https://codeforces.com/oauth/authorize", u.Scheme+"://"+u.Host+u.Path)
	assert.Equal(t, url.Values{
		"response_type": {"code"},
		"client_id":     {testConfig.ClientID},
		"redirect_uri":  {testConfig.RedirectURI},
		"scope":         {"openid"},
		"state":         {"some-state"},
	}, u.Query())
}

func TestSessionLifecycle(t *testing.T) {
	ctx := context.Background()
	key := []byte(testConfig.ClientSecret)
	a, sessions := setupAuth(t, http.StatusOK,
		tokenResponse(sign(t, jwt.SigningMethodHS256, key, validClaims())))

	s, err := a.Login(ctx, "code")
	require.NoError(t, err)
	assert.Equal(t, "Tourist", s.Handle)
	assert.WithinDuration(t, time.Now().Add(30*24*time.Hour), s.ExpiresAt, time.Minute)

	require.Len(t, sessions.created, 1)
	assert.Equal(t, db.Session{
		CodeforcesID: "42",
		Handle:       "Tourist",
		TokenHash:    hashToken(s.Token),
		ExpiresAt:    s.ExpiresAt,
	}, sessions.created[0])
	assert.NotContains(t, string(sessions.created[0].TokenHash), s.Token)

	user, err := a.GetUser(ctx, s.Token)
	require.NoError(t, err)
	assert.Equal(t, "Tourist", user.Handle)

	require.NoError(t, a.Logout(ctx, s.Token))
	_, err = a.GetUser(ctx, s.Token)
	assert.ErrorIs(t, err, db.ErrSessionNotFound)
}

func TestLoginRejectsInvalidIDToken(t *testing.T) {
	key := []byte(testConfig.ClientSecret)
	with := func(claim string, val any) jwt.MapClaims {
		c := validClaims()
		c[claim] = val
		return c
	}
	without := func(claim string) jwt.MapClaims {
		c := validClaims()
		delete(c, claim)
		return c
	}

	tests := []struct {
		name  string
		token string
	}{
		{"not a token", "abc"},
		{"wrong signature", sign(t, jwt.SigningMethodHS256, []byte("other secret"), validClaims())},
		{"wrong algorithm", sign(t, jwt.SigningMethodHS512, key, validClaims())},
		{"unsigned", sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, validClaims())},
		{"wrong issuer", sign(t, jwt.SigningMethodHS256, key, with("iss", "https://example.com"))},
		{"wrong audience", sign(t, jwt.SigningMethodHS256, key, with("aud", "other-client"))},
		{"expired", sign(t, jwt.SigningMethodHS256, key,
			with("exp", time.Now().Add(-time.Minute).Unix()))},
		{"missing expiry", sign(t, jwt.SigningMethodHS256, key, without("exp"))},
		{"missing sub", sign(t, jwt.SigningMethodHS256, key, without("sub"))},
		{"missing handle", sign(t, jwt.SigningMethodHS256, key, without("handle"))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, sessions := setupAuth(t, http.StatusOK, tokenResponse(tt.token))
			_, err := a.Login(context.Background(), "code")
			assert.ErrorIs(t, err, ErrInvalidIDToken)
			assert.Empty(t, sessions.created)
		})
	}

	t.Run("missing ID token", func(t *testing.T) {
		a, sessions := setupAuth(t, http.StatusOK, map[string]any{"access_token": "access"})
		_, err := a.Login(context.Background(), "code")
		assert.ErrorIs(t, err, ErrInvalidIDToken)
		assert.Empty(t, sessions.created)
	})
}

func TestLoginErrors(t *testing.T) {
	t.Run("Code rejected", func(t *testing.T) {
		// Codeforces uses status 200 for errors as well.
		a, sessions := setupAuth(t, http.StatusOK, map[string]any{"error": "invalid_grant"})
		_, err := a.Login(context.Background(), "code")
		assert.ErrorContains(t, err, "invalid_grant")
		assert.NotContains(t, err.Error(), testConfig.ClientSecret)
		assert.Empty(t, sessions.created)
	})

	t.Run("Session not stored", func(t *testing.T) {
		key := []byte(testConfig.ClientSecret)
		a, sessions := setupAuth(t, http.StatusOK,
			tokenResponse(sign(t, jwt.SigningMethodHS256, key, validClaims())))
		sessions.err = errors.New("insert failed")
		_, err := a.Login(context.Background(), "code")
		assert.ErrorIs(t, err, sessions.err)
	})
}
