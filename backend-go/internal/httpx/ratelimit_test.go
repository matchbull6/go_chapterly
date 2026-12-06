package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRateLimiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		limiter := NewRateLimiter(time.Minute, 2)
		h := limiter.Limit(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}))

		call := func(remote string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			req.RemoteAddr = remote
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			return rec
		}

		assert.Equal(t, http.StatusNoContent, call("203.0.113.7:1").Code)
		assert.Equal(t, http.StatusNoContent, call("203.0.113.7:2").Code, "burst")

		rec := call("203.0.113.7:3")
		assert.Equal(t, http.StatusTooManyRequests, rec.Code)
		assert.Equal(t, "60", rec.Header().Get("Retry-After"))
		assert.JSONEq(t, `{"code":"RATE_LIMITED","message":"Too many requests"}`, rec.Body.String())

		assert.Equal(t, http.StatusNoContent, call("198.51.100.1:1").Code, "other client has own bucket")

		time.Sleep(time.Minute)
		assert.Equal(t, http.StatusNoContent, call("203.0.113.7:4").Code, "token restored")
		assert.Equal(t, http.StatusTooManyRequests, call("203.0.113.7:5").Code, "rejected requests do not consume tokens")

		time.Sleep(2 * time.Minute)
		limiter.reserve(ClientIP(httptest.NewRequest(http.MethodGet, "/", nil)), time.Now())
		limiter.mu.Lock()
		defer limiter.mu.Unlock()
		assert.Len(t, limiter.clients, 1, "idle clients with full buckets are swept")
	})
}
