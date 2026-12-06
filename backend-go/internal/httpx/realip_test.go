package httpx

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRealIP(t *testing.T) {
	trusted := []netip.Prefix{
		netip.MustParsePrefix("127.0.0.1/32"),
		netip.MustParsePrefix("10.0.0.0/8"),
	}

	tests := []struct {
		name   string
		remote string
		xff    []string
		want   string
	}{
		{name: "direct client", remote: "203.0.113.7:5000", want: "203.0.113.7"},
		{name: "untrusted client cannot spoof", remote: "203.0.113.7:5000", xff: []string{"1.1.1.1"}, want: "203.0.113.7"},
		{name: "trusted proxy", remote: "127.0.0.1:5000", xff: []string{"198.51.100.1"}, want: "198.51.100.1"},
		{name: "spoofed first hop is ignored", remote: "127.0.0.1:5000", xff: []string{"1.1.1.1, 198.51.100.1"}, want: "198.51.100.1"},
		{name: "chain of trusted proxies", remote: "127.0.0.1:5000", xff: []string{"198.51.100.1, 10.0.0.5"}, want: "198.51.100.1"},
		{name: "several headers", remote: "127.0.0.1:5000", xff: []string{"1.1.1.1", "198.51.100.1, 10.0.0.5"}, want: "198.51.100.1"},
		{name: "ipv4-mapped ipv6", remote: "127.0.0.1:5000", xff: []string{"::ffff:198.51.100.1"}, want: "198.51.100.1"},
		{name: "proxy without header", remote: "127.0.0.1:5000", want: "127.0.0.1"},
		{name: "garbage hop stops the walk", remote: "127.0.0.1:5000", xff: []string{"198.51.100.1, garbage, 10.0.0.5"}, want: "10.0.0.5"},
		{name: "ipv6 client", remote: "[2001:db8::1]:5000", want: "2001:db8::1"},
		{name: "invalid remote addr ignores header", remote: "garbage", xff: []string{"198.51.100.1"}, want: "invalid IP"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got netip.Addr
			h := RealIP(trusted)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got = ClientIP(r)
			}))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remote
			for _, v := range tt.xff {
				req.Header.Add(forwardedForHeader, v)
			}
			h.ServeHTTP(httptest.NewRecorder(), req)

			assert.Equal(t, tt.want, got.String())
		})
	}
}

func TestClientIPWithoutMiddleware(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.7:5000"
	req.Header.Set(forwardedForHeader, "1.1.1.1")
	assert.Equal(t, "203.0.113.7", ClientIP(req).String())
}
