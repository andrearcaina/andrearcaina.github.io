package api

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andrearcaina/andrearcaina.github.io/internal/config"
	"github.com/andrearcaina/andrearcaina.github.io/internal/logger"
)

func TestSpotifyStateIsSingleUseAndExpires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHandler(&config.Config{
			HevyMock:        true,
			SpotifyClientID: "test",
			SpotifySecret:   "test",
			SpotifyRedirect: "https://example.com/callback",
		}, logger.New())
		defer h.Close()

		login := func() string {
			t.Helper()
			response := httptest.NewRecorder()
			h.spotifyLogin(response, httptest.NewRequest(http.MethodGet, "/v1/spotify/login", nil))
			redirect, err := url.Parse(response.Header().Get("Location"))
			if err != nil || redirect.Query().Get("state") == "" {
				t.Fatal("expected a Spotify redirect with a state")
			}
			return redirect.Query().Get("state")
		}

		state := login()
		if !h.consumeSpotifyState(state) || h.consumeSpotifyState(state) {
			t.Fatal("expected exactly one successful state consumption")
		}

		abandoned := login()
		time.Sleep(10*time.Minute + time.Second)
		synctest.Wait()
		if h.states.Len() != 0 || h.consumeSpotifyState(abandoned) {
			t.Fatal("abandoned state survived its ten-minute lifetime")
		}
	})
}
