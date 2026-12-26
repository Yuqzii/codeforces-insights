package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/yuqzii/codeforces-insights/internal/db"
	"golang.org/x/oauth2"
)

const (
	issuer   = "https://codeforces.com"
	authURL  = issuer + "/oauth/authorize"
	tokenURL = issuer + "/oauth/token"

	sessionDuration = 30 * 24 * time.Hour
	requestTimeout  = 10 * time.Second
)

var ErrInvalidIDToken = errors.New("invalid ID token")

type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string // Must exactly match one of the URIs registered on Codeforces.
}

type SessionRepository interface {
	CreateSession(ctx context.Context, s db.Session) error
	// Should return db.ErrSessionNotFound if the session does not exist or has expired.
	GetSessionUser(ctx context.Context, tokenHash []byte) (*db.User, error)
	DeleteSession(ctx context.Context, tokenHash []byte) error
}

// Session is a newly created session. The token is not stored, and can't be retrieved again.
type Session struct {
	Handle    string
	Token     string
	ExpiresAt time.Time
}

// Authenticator logs in users with their Codeforces account through OpenID Connect.
type Authenticator struct {
	oauth    oauth2.Config
	client   *http.Client
	sessions SessionRepository
}

type idClaims struct {
	jwt.RegisteredClaims
	Handle string `json:"handle"`
}

func New(cfg Config, sessions SessionRepository) *Authenticator {
	return &Authenticator{
		oauth: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURI,
			Scopes:       []string{"openid"},
			Endpoint: oauth2.Endpoint{
				AuthURL:   authURL,
				TokenURL:  tokenURL,
				AuthStyle: oauth2.AuthStyleInParams,
			},
		},
		client:   &http.Client{Timeout: requestTimeout},
		sessions: sessions,
	}
}

// LoginURL returns where to send the user to log in. Codeforces sends state back unchanged.
func (a *Authenticator) LoginURL(state string) string {
	return a.oauth.AuthCodeURL(state)
}

// Login creates a session for the user that Codeforces issued the code to.
func (a *Authenticator) Login(ctx context.Context, code string) (*Session, error) {
	token, err := a.oauth.Exchange(context.WithValue(ctx, oauth2.HTTPClient, a.client), code)
	if err != nil {
		return nil, fmt.Errorf("exchanging code: %w", err)
	}

	idToken, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, fmt.Errorf("%w: not in token response", ErrInvalidIDToken)
	}

	claims, err := a.verifyIDToken(idToken)
	if err != nil {
		return nil, err
	}

	s := &Session{
		Handle:    claims.Handle,
		Token:     rand.Text(),
		ExpiresAt: time.Now().Add(sessionDuration),
	}
	err = a.sessions.CreateSession(ctx, db.Session{
		CodeforcesID: claims.Subject,
		Handle:       s.Handle,
		TokenHash:    hashToken(s.Token),
		ExpiresAt:    s.ExpiresAt,
	})
	if err != nil {
		return nil, fmt.Errorf("creating session: %w", err)
	}

	return s, nil
}

// GetUser returns db.ErrSessionNotFound if the token does not belong to an active session.
func (a *Authenticator) GetUser(ctx context.Context, token string) (*db.User, error) {
	return a.sessions.GetSessionUser(ctx, hashToken(token))
}

func (a *Authenticator) Logout(ctx context.Context, token string) error {
	return a.sessions.DeleteSession(ctx, hashToken(token))
}

// Codeforces signs its ID tokens with the client secret (HS256).
func (a *Authenticator) verifyIDToken(idToken string) (*idClaims, error) {
	var claims idClaims
	_, err := jwt.ParseWithClaims(idToken, &claims,
		func(*jwt.Token) (any, error) { return []byte(a.oauth.ClientSecret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithAudience(a.oauth.ClientID),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidIDToken, err)
	}

	if claims.Subject == "" || claims.Handle == "" {
		return nil, fmt.Errorf("%w: missing sub or handle", ErrInvalidIDToken)
	}

	return &claims, nil
}

func hashToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
