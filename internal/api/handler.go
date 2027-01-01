package api

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/mail"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andrearcaina/andrearcaina.github.io/internal/config"
	"github.com/andrearcaina/andrearcaina.github.io/internal/email"
	"github.com/andrearcaina/andrearcaina.github.io/internal/github"
	"github.com/andrearcaina/andrearcaina.github.io/internal/hevy"
	"github.com/andrearcaina/andrearcaina.github.io/internal/logger"
	"github.com/andrearcaina/andrearcaina.github.io/internal/ratelimit"
	"github.com/andrearcaina/andrearcaina.github.io/internal/spotify"
	"github.com/go-chi/chi/v5"
	"github.com/jellydator/ttlcache/v3"
)

type Handler struct {
	config         *config.Config
	logger         *logger.Logger
	email          *email.Client
	github         *github.Client
	hevy           *hevy.Client
	contactLimiter *ratelimit.Limiter
	githubLimiter  *ratelimit.Limiter
	spotifyLimiter *ratelimit.Limiter
	states         *ttlcache.Cache[string, struct{}]
	spotify        *spotify.Client
}

func NewHandler(cfg *config.Config, appLogger *logger.Logger) *Handler {
	handler := &Handler{
		config:         cfg,
		logger:         appLogger,
		email:          email.NewClient(cfg.ResendAPIKey),
		github:         github.NewClient("andrearcaina", cfg.GitHubToken, appLogger),
		hevy:           hevy.NewClient(cfg.HevyUsername, cfg.HevyEmail, cfg.HevyPassword, cfg.HevyHeadless, appLogger),
		contactLimiter: ratelimit.New(5, time.Minute),
		githubLimiter:  ratelimit.New(30, time.Minute),
		spotifyLimiter: ratelimit.New(30, time.Minute),
		spotify:        spotify.NewClient(cfg.SpotifyClientID, cfg.SpotifySecret, cfg.SpotifyRefresh, cfg.SpotifyRedirect, appLogger),
	}
	if !cfg.HevyMock {
		handler.hevy.Start(context.Background())
	}
	handler.spotify.Start(context.Background())
	if handler.spotify.AuthorizationConfigured() {
		handler.states = ttlcache.New[string, struct{}](
			ttlcache.WithTTL[string, struct{}](10*time.Minute),
			ttlcache.WithCapacity[string, struct{}](512),
		)
		go handler.states.Start()
	}
	return handler
}

func (h *Handler) Close() {
	if h.states != nil {
		h.states.Stop()
	}
}

func (h *Handler) ServeRoutes() chi.Router {
	router := chi.NewRouter()
	router.Use(h.cors, ratelimit.ClientIP(h.config.TrustedProxies))

	router.Get("/v1/docs", docs)
	router.Get("/openapi.yaml", openapi)
	router.With(h.contactLimiter.Middleware).Post("/v1/contact", h.contact)
	router.With(h.githubLimiter.Middleware).Get("/v1/github/repos", h.githubRepos)
	router.With(h.githubLimiter.Middleware).Get("/v1/github/activity", h.githubActivity)
	router.With(h.githubLimiter.Middleware).Get("/v1/hevy/summary", h.hevySummary)
	router.With(h.spotifyLimiter.Middleware).Get("/v1/spotify/now-playing", h.spotifyNowPlaying)
	router.With(h.spotifyLimiter.Middleware).Get("/v1/spotify/top", h.spotifyTopItems)
	router.With(h.spotifyLimiter.Middleware).Get("/v1/spotify/login", h.spotifyLogin)
	router.With(h.spotifyLimiter.Middleware).Get("/v1/spotify/callback", h.spotifyCallback)

	return router
}

func (h *Handler) githubActivity(w http.ResponseWriter, r *http.Request) {
	activity, err := h.github.Activity(r.Context())
	if err != nil {
		h.logger.Error(r.Context(), "Failed to fetch GitHub activity", "error", err)
		writeError(w, http.StatusBadGateway, "failed to fetch GitHub activity")
		return
	}

	writeJSON(w, http.StatusOK, activity)
}

func (h *Handler) hevySummary(w http.ResponseWriter, r *http.Request) {
	if h.config.HevyMock {
		writeJSON(w, http.StatusOK, hevy.MockSummary(time.Now()))
		return
	}

	summary, err := h.hevy.CurrentMonthSummary(r.Context(), time.Now())
	if err != nil {
		h.logger.Error(r.Context(), "Failed to fetch Hevy summary", "error", err)
		writeError(w, http.StatusBadGateway, "failed to fetch Hevy summary")
		return
	}

	writeJSON(w, http.StatusOK, summary)
}

func (h *Handler) githubRepos(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if value := r.URL.Query().Get("limit"); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			limit = parsed
		}
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 20 {
		limit = 20
	}

	repos, err := h.github.RecentRepositories(r.Context(), limit, 50)
	if err != nil {
		h.logger.Error(r.Context(), "Failed to fetch GitHub repositories", "error", err)
		writeError(w, http.StatusBadGateway, "failed to fetch GitHub repositories")
		return
	}

	writeJSON(w, http.StatusOK, repos)
}

func (h *Handler) contact(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var request contactRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.TrimSpace(request.Email)
	request.Message = strings.TrimSpace(request.Message)
	if request.Name == "" || request.Email == "" || request.Message == "" {
		writeError(w, http.StatusBadRequest, "name, email, and message are required")
		return
	}
	parsedEmail, emailErr := mail.ParseAddress(request.Email)
	if len(request.Name) > 100 || len(request.Email) > 320 || len(request.Message) > 10000 || emailErr != nil || parsedEmail.Address != request.Email {
		writeError(w, http.StatusBadRequest, "invalid contact details")
		return
	}
	if h.config.ResendAPIKey == "" || h.config.Email == "" {
		writeError(w, http.StatusServiceUnavailable, "contact service is not configured")
		return
	}

	message := email.Message{
		From:    "Acme <onboarding@resend.dev>",
		To:      []string{h.config.Email},
		Subject: fmt.Sprintf("New contact from %s", request.Name),
		HTML: fmt.Sprintf("<h3>New Contact Form Submission</h3><p><strong>Name:</strong> %s</p><p><strong>Email:</strong> %s</p><p><strong>Message:</strong></p><p style=\"white-space: pre-wrap;\">%s</p>",
			html.EscapeString(request.Name), html.EscapeString(request.Email), html.EscapeString(request.Message)),
	}
	if err := h.email.Send(r.Context(), message); err != nil {
		h.logger.Error(r.Context(), "Failed to send contact email", "error", err)
		writeError(w, http.StatusBadGateway, "failed to send message")
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"success": true})
}

func (h *Handler) spotifyNowPlaying(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.spotify.NowPlaying())
}

func (h *Handler) spotifyTopItems(w http.ResponseWriter, _ *http.Request) {
	top, ok := h.spotify.TopItems()
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "Spotify top items are unavailable")
		return
	}
	writeJSON(w, http.StatusOK, top)
}

func (h *Handler) spotifyLogin(w http.ResponseWriter, r *http.Request) {
	if h.states == nil {
		writeError(w, http.StatusServiceUnavailable, "Spotify authorization is not configured")
		return
	}
	state, err := randomState()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create OAuth state")
		return
	}
	h.states.Set(state, struct{}{}, ttlcache.DefaultTTL)

	http.Redirect(w, r, h.spotify.AuthorizationURL(state), http.StatusFound)
}

func (h *Handler) consumeSpotifyState(state string) bool {
	if h.states == nil {
		return false
	}
	_, ok := h.states.GetAndDelete(state)
	return ok
}

func (h *Handler) spotifyCallback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !h.consumeSpotifyState(r.URL.Query().Get("state")) {
		writeError(w, http.StatusBadRequest, "invalid OAuth state")
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		writeError(w, http.StatusBadRequest, "authorization code is missing")
		return
	}

	refreshToken, err := h.spotify.ExchangeCode(r.Context(), code)
	if errors.Is(err, spotify.ErrInvalidTokenResponse) {
		writeError(w, http.StatusBadGateway, "invalid Spotify token response")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "Spotify token exchange failed")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message":       "Spotify authorization succeeded; store the refresh token as SPOTIFY_REFRESH_TOKEN",
		"refresh_token": refreshToken,
	})
}

func (h *Handler) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if slices.Contains(h.config.AllowedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func randomState() (string, error) {
	value := make([]byte, 24)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
