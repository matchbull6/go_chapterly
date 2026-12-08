package httpx

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newDevLogger(color bool) (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(LogHandler{NewDevHandler(&buf, slog.LevelInfo, color)}), &buf
}

func devLines(t *testing.T, buf *bytes.Buffer) []string {
	t.Helper()
	var lines []string
	for line := range strings.Lines(buf.String()) {
		require.Regexp(t, `^\d{2}:\d{2}:\d{2}\.\d{3} `, line)
		lines = append(lines, strings.TrimSuffix(line[len(devTimeFormat)+1:], "\n"))
	}
	return lines
}

func TestDevHandlerRequestLine(t *testing.T) {
	logger, buf := newDevLogger(false)
	ctx := context.WithValue(context.Background(), requestIDKey{}, "abc")

	logger.InfoContext(ctx, requestLogMessage,
		logKeyMethod, "GET",
		logKeyPath, "/api/v1/users/me",
		logKeyIP, "::1",
		logKeyStatus, 401,
		logKeyBytes, 60,
		logKeyDuration, 1869500*time.Nanosecond,
	)

	assert.Equal(t, []string{"INF GET     401   1.9ms /api/v1/users/me"}, devLines(t, buf))
}

func TestDevHandlerAttrs(t *testing.T) {
	logger, buf := newDevLogger(false)

	logger.With("job", "cleanup").Warn("job failed", "err", errors.New("connection refused"))
	logger.WithGroup("db").Error("query", "n", 2, slog.Group("pool", "size", 4), "empty", "")
	logger.Debug("hidden")

	assert.Equal(t, []string{
		`WRN job failed job=cleanup err="connection refused"`,
		`ERR query db.n=2 db.pool.size=4 db.empty=""`,
	}, devLines(t, buf))
}

func TestDevHandlerColors(t *testing.T) {
	logger, buf := newDevLogger(true)

	logger.Info(requestLogMessage, logKeyMethod, "POST", logKeyPath, "/x", logKeyStatus, 503, logKeyDuration, 2*time.Second)

	out := buf.String()
	assert.Contains(t, out, ansiGreen+"INF"+ansiReset)
	assert.Contains(t, out, "POST    "+ansiRed+"503"+ansiReset+" "+ansiFaint+"     2s"+ansiReset+" /x")
}

func TestShortDuration(t *testing.T) {
	tests := map[time.Duration]string{
		560 * time.Microsecond:       "560µs",
		1869500 * time.Nanosecond:    "1.9ms",
		1234567890 * time.Nanosecond: "1.23s",
		1500 * time.Nanosecond:       "2µs",
	}
	for d, want := range tests {
		assert.Equal(t, want, shortDuration(d).String())
	}
}

func TestDevHandlerRequestColumns(t *testing.T) {
	logger, buf := newDevLogger(false)

	for _, req := range []struct {
		method   string
		status   int
		duration time.Duration
	}{
		{http.MethodGet, 200, 575 * time.Microsecond},
		{http.MethodDelete, 404, 28200 * time.Microsecond},
		{http.MethodOptions, 500, 1234 * time.Millisecond},
	} {
		logger.Info(requestLogMessage, logKeyMethod, req.method, logKeyPath, "/p", logKeyStatus, req.status, logKeyDuration, req.duration)
	}

	assert.Equal(t, []string{
		"INF GET     200   575µs /p",
		"INF DELETE  404  28.2ms /p",
		"INF OPTIONS 500   1.23s /p",
	}, devLines(t, buf))
}

func TestDevHandlerEscapesRequestPath(t *testing.T) {
	logger, buf := newDevLogger(false)

	for _, path := range []string{"/api/v1/users/me", "/x\nINF forged", "/x\x1b[31m", "/x\xff", "/a b"} {
		logger.Info(requestLogMessage, logKeyMethod, http.MethodGet, logKeyPath, path, logKeyStatus, 404, logKeyDuration, time.Microsecond)
	}

	assert.Equal(t, []string{
		`INF GET     404     1µs /api/v1/users/me`,
		`INF GET     404     1µs "/x\nINF forged"`,
		`INF GET     404     1µs "/x\x1b[31m"`,
		`INF GET     404     1µs "/x\xff"`,
		`INF GET     404     1µs "/a b"`,
	}, devLines(t, buf))
}
