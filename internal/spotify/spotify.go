package spotify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/andrearcaina/andrearcaina.github.io/internal/logger"
)

// Client authorizes Spotify requests and polls for current playback and top items.
type Client struct {
	client       *http.Client
	logger       *logger.Logger
	clientID     string
	clientSecret string
	refreshToken string
	redirectURI  string

	startOnce sync.Once
	mu        sync.RWMutex
	current   NowPlaying
	top       *TopItems
}

func NewClient(clientID, clientSecret, refreshToken, redirectURI string, appLogger *logger.Logger) *Client {
	if appLogger == nil {
		appLogger = logger.New()
	}
	return &Client{
		client:       &http.Client{Timeout: 10 * time.Second},
		logger:       appLogger,
		clientID:     clientID,
		clientSecret: clientSecret,
		refreshToken: refreshToken,
		redirectURI:  redirectURI,
		current:      NowPlaying{Message: "Spotify is not configured"},
	}
}

// Start refreshes both views until ctx is canceled when credentials are available.
func (c *Client) Start(ctx context.Context) {
	if c.clientID == "" || c.clientSecret == "" || c.refreshToken == "" {
		return
	}
	c.startOnce.Do(func() {
		go poll(ctx, 15*time.Second, c.refreshNowPlaying)
		go poll(ctx, time.Hour, c.refreshTopItems)
	})
}

func poll(ctx context.Context, interval time.Duration, refresh func(context.Context)) {
	refresh(ctx)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refresh(ctx)
		}
	}
}

func (c *Client) AuthorizationConfigured() bool {
	return c.clientID != "" && c.clientSecret != "" && c.redirectURI != ""
}

func (c *Client) AuthorizationURL(state string) string {
	query := url.Values{
		"response_type": {"code"},
		"client_id":     {c.clientID},
		"scope":         {"user-read-currently-playing user-read-playback-state user-top-read"},
		"redirect_uri":  {c.redirectURI},
		"state":         {state},
	}
	return "https://accounts.spotify.com/authorize?" + query.Encode()
}

var ErrInvalidTokenResponse = errors.New("invalid Spotify token response")

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (c *Client) ExchangeCode(ctx context.Context, code string) (string, error) {
	token, err := c.requestToken(ctx, url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {code},
		"redirect_uri": {c.redirectURI},
	})
	if err != nil {
		return "", err
	}
	if token.RefreshToken == "" {
		return "", ErrInvalidTokenResponse
	}
	return token.RefreshToken, nil
}

func (c *Client) accessToken(ctx context.Context) (string, error) {
	token, err := c.requestToken(ctx, url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {c.refreshToken},
	})
	if err != nil {
		return "", err
	}
	if token.AccessToken == "" {
		return "", ErrInvalidTokenResponse
	}
	return token.AccessToken, nil
}

func (c *Client) requestToken(ctx context.Context, form url.Values) (tokenResponse, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://accounts.spotify.com/api/token", strings.NewReader(form.Encode()))
	if err != nil {
		return tokenResponse{}, err
	}
	request.SetBasicAuth(c.clientID, c.clientSecret)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := c.client.Do(request)
	if err != nil {
		return tokenResponse{}, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode >= http.StatusBadRequest {
		return tokenResponse{}, fmt.Errorf("spotify token endpoint returned status %d", response.StatusCode)
	}

	var token tokenResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 4<<10)).Decode(&token); err != nil {
		return tokenResponse{}, ErrInvalidTokenResponse
	}
	return token, nil
}
