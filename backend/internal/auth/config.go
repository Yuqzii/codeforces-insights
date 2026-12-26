package auth

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

var ErrMissingConfig = errors.New("missing environment variables")

type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string // Must exactly match one of the URIs registered on Codeforces.
	FrontendURL  string
}

// ConfigFromEnv returns ErrMissingConfig with the names of the missing variables if any are unset.
func ConfigFromEnv() (Config, error) {
	var missing []string
	get := func(key string) string {
		val := os.Getenv(key)
		if val == "" {
			missing = append(missing, key)
		}
		return val
	}

	c := Config{
		ClientID:     get("CF_OAUTH_CLIENT_ID"),
		ClientSecret: get("CF_OAUTH_CLIENT_SECRET"),
		RedirectURI:  get("CF_OAUTH_REDIRECT_URI"),
		FrontendURL:  strings.TrimSuffix(get("FRONTEND_URL"), "/"),
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("%w: %s", ErrMissingConfig, strings.Join(missing, ", "))
	}

	return c, nil
}
