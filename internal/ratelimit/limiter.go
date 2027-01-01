package ratelimit

import (
	"context"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/httprate"
)

type Limiter struct {
	middleware func(http.Handler) http.Handler
}

func New(requests int, period time.Duration) *Limiter {
	return &Limiter{
		middleware: httprate.LimitBy(
			requests,
			period,
			func(r *http.Request) (string, error) {
				return httprate.CanonicalizeIP(clientIPFromContext(r.Context())), nil
			},
			httprate.WithLimitHandler(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"rate limit exceeded"}`))
			}),
		),
	}
}

func (l *Limiter) Middleware(next http.Handler) http.Handler {
	return l.middleware(next)
}

type clientIPContextKey struct{}

func ClientIP(trusted []netip.Prefix) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientAddress(r, trusted)
			ctx := context.WithValue(r.Context(), clientIPContextKey{}, ip.String())
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func clientAddress(r *http.Request, trusted []netip.Prefix) netip.Addr {
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		addr, _ := netip.ParseAddr(r.RemoteAddr)
		return addr.Unmap()
	}
	addr := peer.Addr().Unmap()
	// Walk from the socket peer towards the client. Only a trusted hop
	// can vouch for the address immediately preceding it.
	values := r.Header.Values("X-Forwarded-For")
	for _, value := range slices.Backward(values) {

		for {
			if !isTrusted(addr, trusted) {
				return addr
			}
			comma := strings.LastIndexByte(value, ',')
			prev, err := netip.ParseAddr(strings.TrimSpace(value[comma+1:]))
			if err != nil || prev.Zone() != "" {
				return addr
			}
			addr = prev.Unmap()
			if comma < 0 {
				break
			}
			value = value[:comma]
		}
	}
	return addr
}

func isTrusted(addr netip.Addr, proxies []netip.Prefix) bool {
	for _, prefix := range proxies {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func clientIPFromContext(ctx context.Context) string {
	clientIP, _ := ctx.Value(clientIPContextKey{}).(string)

	return clientIP
}
