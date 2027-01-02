package logger

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

type Logger struct {
	logger   *slog.Logger
	requests *slog.Logger
}

func New() *Logger {
	return &Logger{
		logger:   slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})),
		requests: slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})),
	}
}

func (l *Logger) Info(ctx context.Context, message string, args ...any) {
	l.logger.InfoContext(ctx, message, args...)
}

func (l *Logger) Debug(ctx context.Context, message string, args ...any) {
	l.logger.DebugContext(ctx, message, args...)
}

func (l *Logger) Error(ctx context.Context, message string, args ...any) {
	l.logger.ErrorContext(ctx, message, args...)
}

func (l *Logger) RequestLogger(next http.Handler, isAPIRoute func(*http.Request) bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(wrapped, r)
		status := wrapped.Status()
		if status == 0 {
			status = http.StatusOK
		}

		level := slog.LevelInfo
		switch {
		case status >= 500:
			level = slog.LevelError
		case status == http.StatusTooManyRequests:
			level = slog.LevelWarn
		case isAPIRoute(r):
			if status >= 400 {
				level = slog.LevelWarn
			} else if r.Method == http.MethodGet || r.Method == http.MethodHead {
				level = slog.LevelDebug
			}
		case status == http.StatusNotFound:
			return
		case status >= 200 && status < 400 && (r.URL.Path == "/healthz" || quietPath(r.URL.Path)):
			return
		}

		l.requests.Log(r.Context(), level, "HTTP request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func quietPath(p string) bool {
	return path.Ext(p) != "" ||
		strings.HasPrefix(p, "/_next/") ||
		strings.HasPrefix(p, "/images/") ||
		strings.HasPrefix(p, "/resume/") ||
		strings.HasPrefix(p, "/.well-known/")
}
