package handlers

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuqzii/codeforces-insights/internal/auth"
	"github.com/yuqzii/codeforces-insights/internal/db"
)

const (
	testFrontend = "https://frontend.test"
	loginFailed  = testFrontend + "/?login=failed"
)

type fakeAuth struct {
	err       error
	codes     []string
	loggedOut []string
}

func (f *fakeAuth) LoginURL(state string) string {
	return "https://codeforces.test/authorize?state=" + url.QueryEscape(state)
}

func (f *fakeAuth) Login(_ context.Context, code string) (*auth.Session, error) {
	f.codes = append(f.codes, code)
	if f.err != nil {
		return nil, f.err
	}
	return &auth.Session{
		Handle: "Tourist", Token: "token", ExpiresAt: time.Now().Add(time.Hour),
	}, nil
}

func (f *fakeAuth) GetUser(_ context.Context, token string) (*db.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	if token != "token" {
		return nil, db.ErrSessionNotFound
	}
	return &db.User{ID: 1, Handle: "Tourist"}, nil
}

func (f *fakeAuth) Logout(_ context.Context, token string) error {
	f.loggedOut = append(f.loggedOut, token)
	return f.err
}

func serveAuth(f *fakeAuth, method, target string, cookies map[string]string) *http.Response {
	mux := http.NewServeMux()
	NewAuth(f, testFrontend).Register(mux)

	req := httptest.NewRequest(method, target, nil)
	for name, val := range cookies {
		req.AddCookie(&http.Cookie{Name: name, Value: val})
	}
	res := httptest.NewRecorder()
	WithCORS(mux).ServeHTTP(res, req)
	return res.Result()
}

func findCookie(t *testing.T, res *http.Response, name string) *http.Cookie {
	t.Helper()
	for _, c := range res.Cookies() {
		if c.Name == name {
			assert.True(t, c.HttpOnly)
			assert.True(t, c.Secure)
			assert.Equal(t, http.SameSiteLaxMode, c.SameSite)
			assert.Equal(t, "/", c.Path)
			assert.Empty(t, c.Domain)
			return c
		}
	}
	return nil
}

func TestHandleLogin(t *testing.T) {
	res := serveAuth(&fakeAuth{}, http.MethodGet, "/auth/login", nil)
	assert.Equal(t, http.StatusFound, res.StatusCode)
	assert.Equal(t, "no-store", res.Header.Get("Cache-Control"))

	cookie := findCookie(t, res, stateCookie)
	require.NotNil(t, cookie)
	assert.NotEmpty(t, cookie.Value)
	assert.WithinDuration(t, time.Now().Add(stateDuration), cookie.Expires, time.Minute)

	location, err := res.Location()
	require.NoError(t, err)
	assert.Equal(t, cookie.Value, location.Query().Get("state"))
}

func TestHandleCallback(t *testing.T) {
	state := map[string]string{stateCookie: "abc"}
	loginErr := errors.New("login failed")

	tests := []struct {
		name, query string
		cookies     map[string]string
		err         error
		wantCodes   []string
		location    string
	}{
		{"success", "?code=x&state=abc", state, nil, []string{"x"}, testFrontend + "/?handle=Tourist"},
		{"login error", "?code=x&state=abc", state, loginErr, []string{"x"}, loginFailed},
		{"cancelled", "?error=access_denied&state=abc", state, nil, nil, loginFailed},
		{"wrong state", "?code=x&state=def", state, nil, nil, loginFailed},
		{"missing state", "?code=x", state, nil, nil, loginFailed},
		{"missing cookie", "?code=x&state=abc", nil, nil, nil, loginFailed},
		{"empty state", "?code=x&state=", map[string]string{stateCookie: ""}, nil, nil, loginFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeAuth{err: tt.err}
			res := serveAuth(f, http.MethodGet, "/auth/callback"+tt.query, tt.cookies)
			assert.Equal(t, http.StatusFound, res.StatusCode)
			assert.Equal(t, tt.location, res.Header.Get("Location"))
			assert.Equal(t, tt.wantCodes, f.codes)

			session := findCookie(t, res, sessionCookie)
			if tt.location == loginFailed {
				assert.Nil(t, session)
				return
			}
			require.NotNil(t, session)
			assert.Equal(t, "token", session.Value)
			assert.True(t, session.Expires.After(time.Now()))
		})
	}
}

func TestHandleMe(t *testing.T) {
	tests := []struct {
		name    string
		cookies map[string]string
		err     error
		status  int
	}{
		{"logged in", map[string]string{sessionCookie: "token"}, nil, http.StatusOK},
		{"no cookie", nil, nil, http.StatusNoContent},
		{"expired session", map[string]string{sessionCookie: "old"}, nil, http.StatusNoContent},
		{"db error", map[string]string{sessionCookie: "token"}, errors.New("query failed"),
			http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := serveAuth(&fakeAuth{err: tt.err}, http.MethodGet, "/auth/me", tt.cookies)
			assert.Equal(t, tt.status, res.StatusCode)
			assert.Equal(t, "no-store", res.Header.Get("Cache-Control"))
			assert.Equal(t, "true", res.Header.Get("Access-Control-Allow-Credentials"))

			if tt.status == http.StatusOK {
				body, err := io.ReadAll(res.Body)
				require.NoError(t, err)
				assert.JSONEq(t, `{"handle":"Tourist"}`, string(body))
			}
		})
	}
}

func TestHandleLogout(t *testing.T) {
	session := map[string]string{sessionCookie: "token"}
	tests := []struct {
		name, method string
		cookies      map[string]string
		err          error
		status       int
		loggedOut    []string
		cleared      bool
	}{
		{"success", http.MethodPost, session, nil, http.StatusNoContent, []string{"token"}, true},
		{"no cookie", http.MethodPost, nil, nil, http.StatusNoContent, nil, false},
		{"db error", http.MethodPost, session, errors.New("delete failed"),
			http.StatusInternalServerError, []string{"token"}, false},
		{"requires POST", http.MethodGet, session, nil, http.StatusMethodNotAllowed, nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeAuth{err: tt.err}
			res := serveAuth(f, tt.method, "/auth/logout", tt.cookies)
			assert.Equal(t, tt.status, res.StatusCode)
			assert.Equal(t, tt.loggedOut, f.loggedOut)

			// The cookie should only be cleared if the session was deleted.
			cookie := findCookie(t, res, sessionCookie)
			if !tt.cleared {
				assert.Nil(t, cookie)
				return
			}
			require.NotNil(t, cookie)
			assert.True(t, cookie.Expires.Before(time.Now()))
		})
	}
}
