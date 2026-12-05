package config

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
)

const testDatabaseURL = "postgres://u:p@localhost:5432/db"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("DATABASE_URL", testDatabaseURL)
	t.Setenv("MIGRATE_ON_START", "")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, Config{
		Env:         EnvDev,
		HTTPAddr:    ":8080",
		LogLevel:    slog.LevelInfo,
		DatabaseURL: testDatabaseURL,
	}, cfg)
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	t.Setenv("HTTP_ADDR", "127.0.0.1:9000")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("DATABASE_URL", testDatabaseURL)
	t.Setenv("MIGRATE_ON_START", "true")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, Config{
		Env:            EnvProd,
		HTTPAddr:       "127.0.0.1:9000",
		LogLevel:       slog.LevelDebug,
		DatabaseURL:    testDatabaseURL,
		MigrateOnStart: true,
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_ENV", "")
			t.Setenv("LOG_LEVEL", "")
			t.Setenv("DATABASE_URL", testDatabaseURL)
			t.Setenv("MIGRATE_ON_START", "")
			t.Setenv(tt.key, tt.value)

			_, err := Load()
			require.Error(t, err)
		})
	}
}
