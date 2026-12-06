package spotify

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type testTransport func(*http.Request) (*http.Response, error)

func (transport testTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func testResponse(status int, body string) (*http.Response, error) {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestClientRefreshesPlaybackAndTopItems(t *testing.T) {
	client := NewClient("client", "secret", "refresh", "", nil)
	client.client.Transport = testTransport(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path == "/api/token" {
			if err := request.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if request.Form.Get("grant_type") != "refresh_token" || request.Form.Get("refresh_token") != "refresh" {
				t.Fatalf("unexpected refresh form: %v", request.Form)
			}
			return testResponse(http.StatusOK, `{"access_token":"access"}`)
		}

		if got := request.Header.Get("Authorization"); got != "Bearer access" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		switch request.URL.Path {
		case "/v1/me/player/currently-playing":
			return testResponse(http.StatusOK, `{
				"is_playing":true,"progress_ms":100,
				"item":{"name":"Playing","duration_ms":2000,"artists":[{"name":"Artist"}],
				"album":{"name":"Album","images":[{"url":"https://i.scdn.co/image/cover"}]},
				"external_urls":{"spotify":"https://open.spotify.com/track/playing"}}
			}`)
		case "/v1/me/top/artists":
			return testResponse(http.StatusOK, `{"items":[{"name":"Artist","external_urls":{"spotify":"https://open.spotify.com/artist/one"}}]}`)
		case "/v1/me/top/tracks":
			return testResponse(http.StatusOK, `{"items":[
				{"name":"First track","external_urls":{"spotify":"https://open.spotify.com/track/first"},
				 "album":{"images":[{"url":"https://i.scdn.co/image/cover"}]}},
				{"name":"Second track","external_urls":{"spotify":"https://open.spotify.com/track/second"},
				 "album":{"images":[{"url":"https://i.scdn.co/image/cover"}]}}
			]}`)
		default:
			t.Fatalf("unexpected request: %s", request.URL)
			return nil, nil
		}
	})

	client.refreshNowPlaying(t.Context())
	current := client.NowPlaying()
	if !current.IsPlaying || current.Title != "Playing" || current.Artist != "Artist" || current.Progress != 100 {
		t.Fatalf("unexpected playback: %#v", current)
	}

	client.refreshTopItems(t.Context())
	top, ok := client.TopItems()
	if !ok || len(top.Artists) != 1 || len(top.Tracks) != 2 {
		t.Fatalf("unexpected top items: %#v", top)
	}
	if first := top.Tracks[0]; first.Name != "First track" ||
		first.URL != "https://open.spotify.com/track/first" ||
		first.ImageURL != "https://i.scdn.co/image/cover" {
		t.Fatalf("unexpected track: %#v", first)
	}
}

func TestClientAuthorization(t *testing.T) {
	const redirect = "http://127.0.0.1:8080/v1/spotify/callback"
	client := NewClient("client", "secret", "", redirect, nil)
	authorization, err := url.Parse(client.AuthorizationURL("state"))
	if err != nil {
		t.Fatal(err)
	}
	query := authorization.Query()
	if !client.AuthorizationConfigured() || query.Get("state") != "state" ||
		query.Get("redirect_uri") != redirect || !strings.Contains(query.Get("scope"), "user-top-read") {
		t.Fatalf("unexpected authorization URL: %s", authorization)
	}

	client.client.Transport = testTransport(func(request *http.Request) (*http.Response, error) {
		if err := request.ParseForm(); err != nil {
			t.Fatal(err)
		}
		clientID, secret, ok := request.BasicAuth()
		if !ok || clientID != "client" || secret != "secret" ||
			request.Form.Get("grant_type") != "authorization_code" ||
			request.Form.Get("redirect_uri") != redirect || request.Form.Get("code") != "code" {
			t.Fatal("unexpected token exchange request")
		}
		return testResponse(http.StatusOK, `{"refresh_token":"new-refresh"}`)
	})
	got, err := client.ExchangeCode(t.Context(), "code")
	if err != nil || got != "new-refresh" {
		t.Fatalf("ExchangeCode = %q, %v", got, err)
	}
}
