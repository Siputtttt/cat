package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/Siputtttt/cat/backend/internal/store"
)

func TestResolveClientIP(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	trusted := parseTrustedProxies([]string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "invalid-entry"}, logger)
	if len(trusted) != 3 {
		t.Fatalf("expected 3 valid trusted prefixes, got %d", len(trusted))
	}

	cases := []struct {
		name       string
		remoteAddr string
		headers    map[string][]string
		want       string
	}{
		{
			name:       "untrusted peer ignores XFF and X-Real-IP",
			remoteAddr: "203.0.113.50:54321",
			headers: map[string][]string{
				"X-Forwarded-For": {"198.51.100.1"},
				"X-Real-IP":       {"198.51.100.2"},
			},
			want: "203.0.113.50",
		},
		{
			name:       "trusted IPv4 loopback uses XFF",
			remoteAddr: "127.0.0.1:43210",
			headers: map[string][]string{
				"X-Forwarded-For": {"203.0.113.10"},
			},
			want: "203.0.113.10",
		},
		{
			name:       "trusted IPv6 loopback uses X-Real-IP",
			remoteAddr: "[::1]:43210",
			headers: map[string][]string{
				"X-Real-IP": {"203.0.113.20"},
			},
			want: "203.0.113.20",
		},
		{
			name:       "trusted IPv4-mapped IPv6 loopback uses XFF",
			remoteAddr: "[::ffff:127.0.0.1]:43210",
			headers: map[string][]string{
				"X-Forwarded-For": {"203.0.113.30"},
			},
			want: "203.0.113.30",
		},
		{
			name:       "walks XFF right-to-left ignoring spoofed leftmost IP",
			remoteAddr: "127.0.0.1:43210",
			headers: map[string][]string{
				"X-Forwarded-For": {"198.51.100.99, 203.0.113.10, 10.0.0.5"},
			},
			want: "203.0.113.10",
		},
		{
			name:       "handles multiple XFF header lines right-to-left",
			remoteAddr: "127.0.0.1:43210",
			headers: map[string][]string{
				"X-Forwarded-For": {"198.51.100.1", "203.0.113.77, 10.0.0.2"},
			},
			want: "203.0.113.77",
		},
		{
			name:       "stops on invalid rightmost XFF token and falls back to X-Real-IP",
			remoteAddr: "127.0.0.1:43210",
			headers: map[string][]string{
				"X-Forwarded-For": {"198.51.100.5, not-an-ip"},
				"X-Real-IP":       {"203.0.113.88"},
			},
			want: "203.0.113.88",
		},
		{
			name:       "invalid X-Real-IP falls back to remote peer",
			remoteAddr: "127.0.0.1:43210",
			headers: map[string][]string{
				"X-Real-IP": {"garbage"},
			},
			want: "127.0.0.1",
		},
		{
			name:       "spoofed leftmost garbage does not break valid rightmost client IP",
			remoteAddr: "127.0.0.1:43210",
			headers: map[string][]string{
				"X-Forwarded-For": {"spoofed, 203.0.113.15"},
			},
			want: "203.0.113.15",
		},
		{
			name:       "all XFF entries trusted returns leftmost valid proxy IP",
			remoteAddr: "127.0.0.1:43210",
			headers: map[string][]string{
				"X-Forwarded-For": {"10.0.0.1, 10.0.0.2"},
			},
			want: "10.0.0.1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/skd-config", nil)
			req.RemoteAddr = tc.remoteAddr
			for k, vals := range tc.headers {
				for _, v := range vals {
					req.Header.Add(k, v)
				}
			}
			if got := resolveClientIP(req, trusted); got != tc.want {
				t.Fatalf("resolveClientIP() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWithRateLimitIsolatesRealClientIPsBehindProxy(t *testing.T) {
	trusted := parseTrustedProxies([]string{"127.0.0.0/8", "::1/128"}, nil)
	limiter := newIPRateLimiter(1, time.Minute)
	resolveIP := func(r *http.Request) string { return resolveClientIP(r, trusted) }

	handler := withRateLimit(limiter, resolveIP, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	send := func(clientIP string) int {
		req := httptest.NewRequest(http.MethodGet, "/api/skd-config", nil)
		req.RemoteAddr = "127.0.0.1:40000"
		req.Header.Set("X-Forwarded-For", clientIP)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	if code := send("203.0.113.1"); code != http.StatusOK {
		t.Fatalf("first request from client A got %d, want 200", code)
	}
	if code := send("203.0.113.2"); code != http.StatusOK {
		t.Fatalf("first request from client B got %d, want 200 (must not share proxy bucket)", code)
	}
	if code := send("203.0.113.1"); code != http.StatusTooManyRequests {
		t.Fatalf("second request from client A got %d, want 429", code)
	}
}

type captureTrafficWriter struct {
	mu   sync.Mutex
	logs []store.TrafficLogInput
}

func (c *captureTrafficWriter) InsertTrafficLogs(_ context.Context, logs []store.TrafficLogInput) error {
	c.mu.Lock()
	c.logs = append(c.logs, logs...)
	c.mu.Unlock()
	return nil
}

func (c *captureTrafficWriter) DeleteTrafficLogsBefore(context.Context, time.Time, int) (int64, error) {
	return 0, nil
}

func TestWithTrafficCaptureLogsRealClientIP(t *testing.T) {
	writer := &captureTrafficWriter{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	recorder := NewTrafficRecorder(writer, logger)

	trusted := parseTrustedProxies([]string{"127.0.0.0/8"}, nil)
	resolveIP := func(r *http.Request) string { return resolveClientIP(r, trusted) }

	handler := withTrafficCapture(recorder, resolveIP, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/skd-config", nil)
	req.RemoteAddr = "127.0.0.1:41234"
	req.Header.Set("X-Forwarded-For", "198.51.100.7, 203.0.113.42")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	recorder.Close()

	writer.mu.Lock()
	defer writer.mu.Unlock()
	if len(writer.logs) != 1 {
		t.Fatalf("expected 1 traffic log, got %d", len(writer.logs))
	}
	if writer.logs[0].IPAddress != "203.0.113.42" {
		t.Fatalf("traffic log IPAddress = %q, want %q", writer.logs[0].IPAddress, "203.0.113.42")
	}
}
