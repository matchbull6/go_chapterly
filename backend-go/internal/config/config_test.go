package config

import (
	"log/slog"
	"net/netip"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const testDatabaseURL = "postgres://u:p@localhost:5432/db"

var keys = []string{
	"APP_ENV", "HTTP_ADDR", "LOG_LEVEL", "DATABASE_URL", "MIGRATE_ON_START",
	"SESSION_TTL", "SESSION_MAX_AGE", "COOKIE_SECURE", "TRUSTED_PROXIES",
}

func setRequired(t *testing.T) {
	for _, k := range keys {
		t.Setenv(k, "")
	}
	t.Setenv("DATABASE_URL", testDatabaseURL)
}

func TestLoadDefaults(t *testing.T) {
	setRequired(t)

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, Config{
		Env:           EnvDev,
		HTTPAddr:      ":8080",
		LogLevel:      slog.LevelInfo,
		DatabaseURL:   testDatabaseURL,
		SessionTTL:    720 * time.Hour,
		SessionMaxAge: 8760 * time.Hour,
		CookieSecure:  true,
	}, cfg)
}

func TestLoadFromEnv(t *testing.T) {
	setRequired(t)
	t.Setenv("APP_ENV", "prod")
	t.Setenv("HTTP_ADDR", "127.0.0.1:9000")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("MIGRATE_ON_START", "true")
	t.Setenv("SESSION_TTL", "24h")
	t.Setenv("SESSION_MAX_AGE", "48h")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("TRUSTED_PROXIES", " 10.0.0.1, ::ffff:127.0.0.1 ,172.16.5.0/12,::ffff:192.168.0.0/112")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, Config{
		Env:            EnvProd,
		HTTPAddr:       "127.0.0.1:9000",
		LogLevel:       slog.LevelDebug,
		DatabaseURL:    testDatabaseURL,
		MigrateOnStart: true,
		SessionTTL:     24 * time.Hour,
		SessionMaxAge:  48 * time.Hour,
		CookieSecure:   false,
		TrustedProxies: []netip.Prefix{
			netip.MustParsePrefix("10.0.0.1/32"),
			netip.MustParsePrefix("127.0.0.1/32"),
			netip.MustParsePrefix("172.16.0.0/12"),
			netip.MustParsePrefix("192.168.0.0/16"),
		},
	}, cfg)
}

func TestLoadInvalid(t *testing.T) {
	tests := []struct {
		name, key, value string
	}{
		{"unknown env", "APP_ENV", "staging"},
		{"unknown log level", "LOG_LEVEL", "verbose"},
		{"missing database url", "DATABASE_URL", ""},
		{"bad migrate flag", "MIGRATE_ON_START", "maybe"},
		{"bad session ttl", "SESSION_TTL", "15"},
		{"negative session ttl", "SESSION_TTL", "-1h"},
		{"bad session max age", "SESSION_MAX_AGE", "1y"},
		{"session max age shorter than ttl", "SESSION_MAX_AGE", "24h"},
		{"bad cookie flag", "COOKIE_SECURE", "yes please"},
		{"bad trusted proxy", "TRUSTED_PROXIES", "127.0.0.1,localhost"},
		{"too wide mapped proxy prefix", "TRUSTED_PROXIES", "::ffff:0:0/64"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequired(t)
			t.Setenv(tt.key, tt.value)

			_, err := Load()
			require.Error(t, err)
		})
	}
}
