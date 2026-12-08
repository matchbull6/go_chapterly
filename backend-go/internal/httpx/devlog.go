package httpx

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	devTimeFormat    = "15:04:05.000"
	devMethodWidth   = len(http.MethodOptions)
	devDurationWidth = len("999.9ms")
)

const (
	ansiReset  = "\x1b[0m"
	ansiFaint  = "\x1b[2m"
	ansiRed    = "\x1b[31m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
	ansiBlue   = "\x1b[34m"
)

var devHiddenAttrs = []string{logKeyRequestID, logKeyIP, logKeyBytes}

type DevHandler struct {
	out    *devOutput
	level  slog.Leveler
	color  bool
	prefix string
	attrs  []byte
}

type devOutput struct {
	mu sync.Mutex
	w  io.Writer
}

func NewDevHandler(w io.Writer, level slog.Leveler, color bool) *DevHandler {
	return &DevHandler{out: &devOutput{w: w}, level: level, color: color}
}

func (h *DevHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

func (h *DevHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	h2 := *h
	h2.attrs = slices.Clip(h.attrs)
	for _, a := range attrs {
		h2.attrs = h2.appendAttr(h2.attrs, h.prefix, a)
	}
	return &h2
}

func (h *DevHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	h2 := *h
	h2.prefix += name + "."
	return &h2
}

func (h *DevHandler) Handle(_ context.Context, r slog.Record) error {
	buf := make([]byte, 0, 256)
	buf = h.paint(buf, ansiFaint, r.Time.Format(devTimeFormat))
	buf = append(buf, ' ')
	buf = h.appendLevel(buf, r.Level)
	buf = append(buf, ' ')

	var req devRequest
	isRequest := r.Message == requestLogMessage && h.prefix == ""
	var rest []byte
	r.Attrs(func(a slog.Attr) bool {
		if isRequest && req.take(a) {
			return true
		}
		rest = h.appendAttr(rest, h.prefix, a)
		return true
	})

	if isRequest && req.method != "" {
		buf = h.appendRequest(buf, req)
	} else {
		buf = append(buf, r.Message...)
	}
	buf = append(buf, h.attrs...)
	buf = append(buf, rest...)
	buf = append(buf, '\n')

	h.out.mu.Lock()
	defer h.out.mu.Unlock()
	_, err := h.out.w.Write(buf)
	return err
}

func (h *DevHandler) appendLevel(buf []byte, level slog.Level) []byte {
	switch {
	case level >= slog.LevelError:
		return h.paint(buf, ansiRed, "ERR")
	case level >= slog.LevelWarn:
		return h.paint(buf, ansiYellow, "WRN")
	case level >= slog.LevelInfo:
		return h.paint(buf, ansiGreen, "INF")
	default:
		return h.paint(buf, ansiBlue, "DBG")
	}
}

func (h *DevHandler) appendRequest(buf []byte, req devRequest) []byte {
	buf = append(buf, padRight(req.method, devMethodWidth)...)
	buf = append(buf, ' ')
	buf = h.paint(buf, statusColor(req.status), strconv.FormatInt(req.status, 10))
	buf = append(buf, ' ')
	buf = h.paint(buf, ansiFaint, padLeft(shortDuration(req.duration).String(), devDurationWidth))
	buf = append(buf, ' ')
	return appendValue(buf, req.path)
}

func padRight(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-utf8.RuneCountInString(s)))
}

func padLeft(s string, width int) string {
	return strings.Repeat(" ", max(0, width-utf8.RuneCountInString(s))) + s
}

func (h *DevHandler) appendAttr(buf []byte, prefix string, a slog.Attr) []byte {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return buf
	}
	if a.Value.Kind() == slog.KindGroup {
		if a.Key != "" {
			prefix += a.Key + "."
		}
		for _, ga := range a.Value.Group() {
			buf = h.appendAttr(buf, prefix, ga)
		}
		return buf
	}
	if prefix == "" && slices.Contains(devHiddenAttrs, a.Key) {
		return buf
	}
	buf = append(buf, ' ')
	buf = h.paint(buf, ansiFaint, prefix+a.Key+"=")
	return appendValue(buf, a.Value.String())
}

func (h *DevHandler) paint(buf []byte, color, s string) []byte {
	if !h.color {
		return append(buf, s...)
	}
	buf = append(buf, color...)
	buf = append(buf, s...)
	return append(buf, ansiReset...)
}

type devRequest struct {
	method   string
	path     string
	status   int64
	duration time.Duration
}

func (req *devRequest) take(a slog.Attr) bool {
	switch {
	case a.Key == logKeyMethod:
		req.method = a.Value.String()
	case a.Key == logKeyPath:
		req.path = a.Value.String()
	case a.Key == logKeyStatus && a.Value.Kind() == slog.KindInt64:
		req.status = a.Value.Int64()
	case a.Key == logKeyDuration && a.Value.Kind() == slog.KindDuration:
		req.duration = a.Value.Duration()
	default:
		return false
	}
	return true
}

func statusColor(status int64) string {
	switch {
	case status >= 500:
		return ansiRed
	case status >= 400:
		return ansiYellow
	default:
		return ansiGreen
	}
}

func shortDuration(d time.Duration) time.Duration {
	switch {
	case d >= time.Second:
		return d.Round(10 * time.Millisecond)
	case d >= time.Millisecond:
		return d.Round(100 * time.Microsecond)
	default:
		return d.Round(time.Microsecond)
	}
}

func appendValue(buf []byte, s string) []byte {
	if needsQuote(s) {
		return strconv.AppendQuote(buf, s)
	}
	return append(buf, s...)
}

func needsQuote(s string) bool {
	if s == "" {
		return true
	}
	for _, r := range s {
		if r == ' ' || r == '=' || r == '"' || r == utf8.RuneError || !unicode.IsPrint(r) {
			return true
		}
	}
	return false
}
