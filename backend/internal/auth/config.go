package auth

import (
	"os"
	"strings"
)

type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string // Must exactly match one of the URIs registered on Codeforces.
	FrontendURL  string
}

// ConfigFromEnv returns false if any of the environment variables are missing.
func ConfigFromEnv() (Config, bool) {
	c := Config{
		ClientID:     os.Getenv("CF_OAUTH_CLIENT_ID"),
		ClientSecret: os.Getenv("CF_OAUTH_CLIENT_SECRET"),
		RedirectURI:  os.Getenv("CF_OAUTH_REDIRECT_URI"),
		FrontendURL:  strings.TrimSuffix(os.Getenv("FRONTEND_URL"), "/"),
	}
	ok := c.ClientID != "" && c.ClientSecret != "" && c.RedirectURI != "" && c.FrontendURL != ""
	return c, ok
}
