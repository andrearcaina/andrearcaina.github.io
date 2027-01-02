package web

import (
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/andrearcaina/andrearcaina.github.io/internal/api"
	"github.com/andrearcaina/andrearcaina.github.io/internal/config"
	"github.com/andrearcaina/andrearcaina.github.io/internal/logger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
	config *config.Config
}

func NewHandler(cfg *config.Config) *Handler {
	return &Handler{config: cfg}
}

func (h *Handler) ServeRoutes(appLogger *logger.Logger, apiHandler *api.Handler) chi.Router {
	router := chi.NewRouter()
	apiRoutes := apiHandler.ServeRoutes()
	isAPIRoute := func(r *http.Request) bool {
		path := r.URL.Path
		if r.URL.RawPath != "" {
			path = r.URL.RawPath
		}
		return h.isAPIHost(r.Host) && apiRoutes.Match(chi.NewRouteContext(), r.Method, path)
	}
	router.Use(
		func(next http.Handler) http.Handler {
			return appLogger.RequestLogger(next, isAPIRoute)
		},
		middleware.Recoverer,
		headers,
	)

	router.Get("/healthz", h.health)
	router.Head("/healthz", h.health)
	serve := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h.isAPIHost(r.Host) {
			apiRoutes.ServeHTTP(w, r)
			return
		}
		h.static(w, r)
	})
	router.Get("/", serve)
	router.Handle("/*", serve)

	return router
}

func (h *Handler) isAPIHost(host string) bool {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	configuredHost := h.config.APIHost
	if name, _, err := net.SplitHostPort(configuredHost); err == nil {
		configuredHost = name
	}
	return strings.EqualFold(host, configuredHost)
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (h *Handler) static(w http.ResponseWriter, r *http.Request) {
	staticRoot, err := os.OpenRoot(h.config.StaticDir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = staticRoot.Close() }()

	path := strings.TrimPrefix(filepath.Clean("/"+r.URL.Path), "/")
	if isRSCRequest(r) && !strings.HasSuffix(path, ".txt") && !strings.Contains(filepath.Base(r.URL.Path), ".") {
		path = filepath.Join(path, "index.txt")
	}

	info, err := staticRoot.Stat(path)
	if err == nil && !info.IsDir() {
		serveStaticFile(w, r, staticRoot, path)
		return
	}

	if isRSCRequest(r) && !strings.HasSuffix(path, ".txt") {
		path = filepath.Join(filepath.Dir(path), filepath.Base(path)+".txt")
		if info, err := staticRoot.Stat(path); err == nil && !info.IsDir() {
			serveStaticFile(w, r, staticRoot, path)
			return
		}
	}

	if err == nil && info.IsDir() {
		indexPath := filepath.Join(path, "index.html")
		if _, err := staticRoot.Stat(indexPath); err == nil {
			serveStaticFile(w, r, staticRoot, indexPath)
			return
		}
	}

	if !strings.Contains(filepath.Base(r.URL.Path), ".") {
		indexPath := filepath.Join(path, "index.html")
		if _, err := staticRoot.Stat(indexPath); err == nil {
			serveStaticFile(w, r, staticRoot, indexPath)
			return
		}
	}

	notFoundPath := "404.html"
	if strings.HasPrefix(r.URL.Path, "/blog/") {
		const blogNotFoundPath = "blog/not-found/index.html"
		if _, err := staticRoot.Stat(blogNotFoundPath); err == nil {
			notFoundPath = blogNotFoundPath
		}
	}
	if file, err := staticRoot.Open(notFoundPath); err == nil {
		content, readErr := io.ReadAll(file)
		_ = file.Close()
		if readErr == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write(content)
			return
		}
	}

	http.NotFound(w, r)
}

func isRSCRequest(r *http.Request) bool {
	return r.Header.Get("RSC") == "1" || r.Header.Get("Next-Router-Prefetch") == "1"
}

func serveStaticFile(w http.ResponseWriter, r *http.Request, staticRoot *os.Root, path string) {
	if strings.HasSuffix(path, ".txt") {
		w.Header().Set("Content-Type", "text/x-component; charset=utf-8")
		w.Header().Set("Vary", "RSC, Next-Router-State-Tree, Next-Router-Prefetch, Next-Url")
	}

	file, err := staticRoot.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	http.ServeContent(w, r, path, info.ModTime(), file)
}

func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'; object-src 'none'; script-src 'self' 'unsafe-inline' https://static.cloudflareinsights.com https://cdn.jsdelivr.net; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com https://cdn.jsdelivr.net; img-src 'self' data: blob: https:; font-src 'self' data: https://fonts.gstatic.com; connect-src 'self' http://api.localhost:8080 https://api.andrearcaina.ca https://api.github.com https://api.spotify.com https://accounts.spotify.com https://cloudflareinsights.com; frame-src 'self' https://www.youtube.com https://www.youtube-nocookie.com; upgrade-insecure-requests")
		next.ServeHTTP(w, r)
	})
}
