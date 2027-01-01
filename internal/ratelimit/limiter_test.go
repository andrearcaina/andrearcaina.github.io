package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"
)

func TestClientIPTrustBoundary(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/24")}
	for _, tc := range []struct {
		name    string
		peer    string
		headers []string
		want    string
	}{
		{"direct", "192.0.2.1:1234", []string{"203.0.113.10"}, "192.0.2.1"},
		{"proxy chain", "10.0.0.5:1234", []string{"203.0.113.10, 10.0.0.4"}, "203.0.113.10"},
		{"spoofed prefix", "10.0.0.5:1234", []string{"203.0.113.10, 192.0.2.1"}, "192.0.2.1"},
		{"duplicate headers", "10.0.0.5:1234", []string{"203.0.113.10", "2001:db8::1"}, "2001:db8::1"},
		{"malformed", "10.0.0.5:1234", []string{"203.0.113.10, invalid"}, "10.0.0.5"},
		{"mapped IPv4", "[::ffff:10.0.0.5]:1234", []string{"::ffff:192.0.2.1"}, "192.0.2.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.RemoteAddr = tc.peer
			for _, header := range tc.headers {
				request.Header.Add("X-Forwarded-For", header)
			}
			if got := clientAddress(request, trusted).String(); got != tc.want {
				t.Fatalf("client IP = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestClientIPNormalizesRemoteAddress(t *testing.T) {
	var got string
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = clientIPFromContext(r.Context())
	})
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "[2001:db8::1]:443"

	ClientIP(nil)(next).ServeHTTP(httptest.NewRecorder(), request)
	if got != "2001:db8::1" {
		t.Fatalf("client IP = %q, want 2001:db8::1", got)
	}
}

func TestLimiterRejectsRequestsAfterLimit(t *testing.T) {
	limiter := New(1, time.Hour)
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handler := ClientIP(nil)(limiter.Middleware(next))

	first := httptest.NewRequest(http.MethodGet, "/", nil)
	first.RemoteAddr = "192.0.2.1:1234"
	first.Header.Set("X-Forwarded-For", "203.0.113.10")
	firstResponse := httptest.NewRecorder()
	handler.ServeHTTP(firstResponse, first)
	if firstResponse.Code != http.StatusNoContent {
		t.Fatalf("first request status = %d, want %d", firstResponse.Code, http.StatusNoContent)
	}

	second := httptest.NewRequest(http.MethodGet, "/", nil)
	second.RemoteAddr = "192.0.2.1:5678"
	second.Header.Set("X-Forwarded-For", "203.0.113.11")
	secondResponse := httptest.NewRecorder()
	handler.ServeHTTP(secondResponse, second)
	if secondResponse.Code != http.StatusTooManyRequests {
		t.Fatalf("second request status = %d, want %d", secondResponse.Code, http.StatusTooManyRequests)
	}
	if secondResponse.Body.String() != `{"error":"rate limit exceeded"}` {
		t.Fatalf("second response body = %q", secondResponse.Body.String())
	}
}
