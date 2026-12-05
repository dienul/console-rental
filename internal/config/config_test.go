package config

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestJWTExpirationConfiguration(t *testing.T) {
	for _, key := range []string{
		"APP_NAME",
		"APP_ENV",
		"PORT",
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"DB_SSLMODE",
		"JWT_SECRET",
		"RAWG_BASE_URL",
		"RAWG_API_KEY",
		"ADMIN_NAME",
		"ADMIN_EMAIL",
		"ADMIN_PASSWORD",
	} {
		t.Setenv(key, "fixture")
	}

	maxHours := int64((1<<63 - 1) / time.Hour)
	for _, tc := range []struct {
		name, value string
		valid       bool
	}{
		{
			"normal",
			"24",
			true,
		},
		{
			"maximum",
			strconv.FormatInt(maxHours, 10),
			true,
		},
		{
			"overflow",
			strconv.FormatInt(maxHours+1, 10),
			false,
		},
		{
			"negative",
			"-1",
			false,
		},
		{
			"zero",
			"0",
			false,
		},
		{
			"invalid",
			"one",
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("JWT_EXPIRATION_HOURS", tc.value)
			cfg, err := LoadEnv()

			if !tc.valid {
				require.ErrorContains(t, err, "invalid JWT_EXPIRATION_HOURS")
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.value, strconv.Itoa(cfg.JWTExpirationHours))
		})
	}
	t.Setenv("JWT_EXPIRATION_HOURS", "24")
	t.Setenv("JWT_SECRET", "  ")

	_, err := LoadEnv()
	require.ErrorContains(t, err, "JWT_SECRET is required")
}

func TestInvalidEnvFileDoesNotExposeValues(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte("JWT_SECRET=\"sensitive-test-content\n"), 0600))

	t.Chdir(dir)

	_, err := LoadEnv()
	require.EqualError(t, err, "failed to load .env")
}
