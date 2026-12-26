package handlers

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/yuqzii/codeforces-insights/internal/auth"
	"github.com/yuqzii/codeforces-insights/internal/db"
)

const (
	// The __Host- prefix makes browsers only accept the cookies from this exact host over HTTPS.
	sessionCookie = "__Host-session"
	stateCookie   = "__Host-login-state"

	stateDuration = 10 * time.Minute
)

type AuthProvider interface {
	LoginURL(state string) string
	Login(ctx context.Context, code string) (*auth.Session, error)
	// Should return db.ErrSessionNotFound if the token does not belong to an active session.
	GetUser(ctx context.Context, token string) (*db.User, error)
	Logout(ctx context.Context, token string) error
}

type AuthHandler struct {
	auth        AuthProvider
	frontendURL string
}

type sessionResp struct {
	Handle string `json:"handle"`
}

func NewAuth(auth AuthProvider, frontendURL string) *AuthHandler {
	return &AuthHandler{
		auth:        auth,
		frontendURL: frontendURL,
	}
}

type userHandler func(w http.ResponseWriter, r *http.Request, user *db.User)

func (h *AuthHandler) currentUser(r *http.Request) (*db.User, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, db.ErrSessionNotFound
	}
	return h.auth.GetUser(r.Context(), cookie.Value)
}

func (h *AuthHandler) RequireUser(next userHandler) http.HandlerFunc {
	return noStore(func(w http.ResponseWriter, r *http.Request) {
		user, err := h.currentUser(r)
		if errors.Is(err, db.ErrSessionNotFound) {
			http.Error(w, "Not logged in", http.StatusUnauthorized)
			return
		}
		if err != nil {
			http.Error(w, "Failure getting session", http.StatusInternalServerError)
			log.Printf("Error getting session: %v\n", err)
			return
		}
		next(w, r, user)
	})
}

// Register adds all auth endpoints to mux.
func (h *AuthHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/login", noStore(h.HandleLogin))
	mux.HandleFunc("GET /auth/callback", noStore(h.HandleCallback))
	mux.HandleFunc("GET /auth/me", noStore(h.HandleMe))
	mux.HandleFunc("POST /auth/logout", noStore(h.HandleLogout))
}

// Sends the user to Codeforces to log in, which then redirects back to HandleCallback.
func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	state := rand.Text()
	setCookie(w, stateCookie, state, time.Now().Add(stateDuration))
	http.Redirect(w, r, h.auth.LoginURL(state), http.StatusFound)
}

func (h *AuthHandler) HandleCallback(w http.ResponseWriter, r *http.Request) {
	clearCookie(w, stateCookie)

	// The state proves that this browser started the login. Otherwise someone could be tricked
	// into opening a callback link that logs them in to another account.
	query := r.URL.Query()
	state, err := r.Cookie(stateCookie)
	if err != nil || state.Value == "" || state.Value != query.Get("state") {
		log.Println("Login failed: missing or incorrect state")
		h.redirect(w, r, "login", "failed")
		return
	}

	code := query.Get("code")
	if code == "" {
		log.Printf("Login failed: no code from Codeforces (error %q)\n", query.Get("error"))
		h.redirect(w, r, "login", "failed")
		return
	}

	session, err := h.auth.Login(r.Context(), code)
	if err != nil {
		log.Printf("Login failed: %v\n", err)
		h.redirect(w, r, "login", "failed")
		return
	}

	setCookie(w, sessionCookie, session.Token, session.ExpiresAt)
	h.redirect(w, r, "handle", session.Handle)
}

// Responds with the logged in user, or no content if the user is not logged in.
func (h *AuthHandler) HandleMe(w http.ResponseWriter, r *http.Request) {
	user, err := h.currentUser(r)
	if err != nil {
		if errors.Is(err, db.ErrSessionNotFound) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.Error(w, "Failure getting session", http.StatusInternalServerError)
		log.Printf("Error getting session: %v\n", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(sessionResp{Handle: user.Handle}); err != nil {
		log.Printf("Error writing session: %v\n", err)
	}
}

func (h *AuthHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if err = h.auth.Logout(r.Context(), cookie.Value); err != nil {
			http.Error(w, "Failure logging out", http.StatusInternalServerError)
			log.Printf("Error logging out: %v\n", err)
			return
		}
		clearCookie(w, sessionCookie)
	}

	w.WriteHeader(http.StatusNoContent)
}

// Redirects to the frontend with a single query parameter.
func (h *AuthHandler) redirect(w http.ResponseWriter, r *http.Request, key, val string) {
	http.Redirect(w, r, h.frontendURL+"/?"+url.Values{key: {val}}.Encode(), http.StatusFound)
}

func noStore(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next(w, r)
	}
}

func setCookie(w http.ResponseWriter, name, val string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    val,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   true,
		// Lax is needed for the cookies to be sent when Codeforces redirects back.
		SameSite: http.SameSiteLaxMode,
	})
}

func clearCookie(w http.ResponseWriter, name string) {
	setCookie(w, name, "", time.Unix(1, 0))
}
