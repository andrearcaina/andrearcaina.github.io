package spotify

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type NowPlaying struct {
	IsPlaying     bool   `json:"isPlaying"`
	Title         string `json:"title,omitempty"`
	Artist        string `json:"artist,omitempty"`
	Album         string `json:"album,omitempty"`
	AlbumImageURL string `json:"albumImageUrl,omitempty"`
	SongURL       string `json:"songUrl,omitempty"`
	Duration      int    `json:"duration,omitempty"`
	Progress      int    `json:"progress,omitempty"`
	Explicit      bool   `json:"explicit,omitempty"`
	Message       string `json:"message,omitempty"`
}

type currentlyPlaying struct {
	IsPlaying bool `json:"is_playing"`
	Progress  int  `json:"progress_ms"`
	Item      *struct {
		Name     string `json:"name"`
		Duration int    `json:"duration_ms"`
		Explicit bool   `json:"explicit"`
		Artists  []struct {
			Name string `json:"name"`
		} `json:"artists"`
		Album struct {
			Name   string `json:"name"`
			Images []struct {
				URL string `json:"url"`
			} `json:"images"`
		} `json:"album"`
		ExternalURLs struct {
			Spotify string `json:"spotify"`
		} `json:"external_urls"`
	} `json:"item"`
}

func (c *Client) NowPlaying() NowPlaying {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.current
}

func (c *Client) refreshNowPlaying(parent context.Context) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()

	token, err := c.accessToken(ctx)
	if err != nil {
		c.logger.Error(ctx, "Failed to get Spotify access token", "error", err)
		c.setNowPlaying(NowPlaying{Message: "Currently listening to nothing"})
		return
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.spotify.com/v1/me/player/currently-playing", nil)
	if err != nil {
		c.logger.Error(ctx, "Failed to create Spotify request", "error", err)
		return
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := c.client.Do(request)
	if err != nil {
		c.logger.Error(ctx, "Failed to fetch Spotify now-playing state", "error", err)
		c.setNowPlaying(NowPlaying{Message: "Currently listening to nothing"})
		return
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusNoContent || response.StatusCode >= http.StatusBadRequest {
		c.setNowPlaying(NowPlaying{Message: "Not currently listening to anything"})
		return
	}

	var playing currentlyPlaying
	if err := json.NewDecoder(response.Body).Decode(&playing); err != nil || playing.Item == nil {
		c.setNowPlaying(NowPlaying{Message: "Not currently listening to anything"})
		return
	}

	artists := make([]string, 0, len(playing.Item.Artists))
	for _, artist := range playing.Item.Artists {
		artists = append(artists, artist.Name)
	}
	imageURL := ""
	if len(playing.Item.Album.Images) > 0 {
		imageURL = playing.Item.Album.Images[0].URL
	}

	c.setNowPlaying(NowPlaying{
		IsPlaying:     playing.IsPlaying,
		Title:         playing.Item.Name,
		Artist:        strings.Join(artists, ", "),
		Album:         playing.Item.Album.Name,
		AlbumImageURL: imageURL,
		SongURL:       playing.Item.ExternalURLs.Spotify,
		Duration:      playing.Item.Duration,
		Progress:      playing.Progress,
		Explicit:      playing.Item.Explicit,
	})
}

func (c *Client) setNowPlaying(current NowPlaying) {
	c.mu.Lock()
	c.current = current
	c.mu.Unlock()
}
