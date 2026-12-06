package httpx

import (
	"context"
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

const forwardedForHeader = "X-Forwarded-For"

type clientIPKey struct{}

func RealIP(trusted []netip.Prefix) Middleware {
	isTrusted := func(ip netip.Addr) bool {
		for _, p := range trusted {
			if p.Contains(ip) {
				return true
			}
		}
		return false
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r, isTrusted)
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientIPKey{}, ip)))
		})
	}
}

func ClientIP(r *http.Request) netip.Addr {
	if ip, ok := r.Context().Value(clientIPKey{}).(netip.Addr); ok {
		return ip
	}
	return remoteIP(r)
}

func clientIP(r *http.Request, isTrusted func(netip.Addr) bool) netip.Addr {
	ip := remoteIP(r)
	if !isTrusted(ip) {
		return ip
	}

	hops := strings.Split(strings.Join(r.Header.Values(forwardedForHeader), ","), ",")
	for _, hop := range slices.Backward(hops) {
		addr, err := netip.ParseAddr(strings.TrimSpace(hop))
		if err != nil {
			break
		}
		ip = addr.Unmap()
		if !isTrusted(ip) {
			break
		}
	}
	return ip
}

func remoteIP(r *http.Request) netip.Addr {
	addr, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	return addr.Addr().Unmap()
}
