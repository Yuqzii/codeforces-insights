package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfigFromEnv(t *testing.T) {
	t.Setenv("CF_OAUTH_CLIENT_ID", "id")
	t.Setenv("CF_OAUTH_CLIENT_SECRET", "secret")
	t.Setenv("CF_OAUTH_REDIRECT_URI", "https://localhost/api/auth/callback")
	t.Setenv("FRONTEND_URL", "https://localhost/")

	t.Run("All set", func(t *testing.T) {
		cfg, err := ConfigFromEnv()
		assert.NoError(t, err)
		assert.Equal(t, Config{
			ClientID:     "id",
			ClientSecret: "secret",
			RedirectURI:  "https://localhost/api/auth/callback",
			FrontendURL:  "https://localhost",
		}, cfg)
	})

	t.Run("Some missing", func(t *testing.T) {
		t.Setenv("CF_OAUTH_CLIENT_ID", "")
		t.Setenv("FRONTEND_URL", "")

		_, err := ConfigFromEnv()
		assert.ErrorIs(t, err, ErrMissingConfig)
		assert.ErrorContains(t, err, "CF_OAUTH_CLIENT_ID, FRONTEND_URL")
		assert.NotContains(t, err.Error(), "secret")
	})
}
