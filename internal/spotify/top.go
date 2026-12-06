package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type TopItems struct {
	Artists []TopCard `json:"artists"`
	Tracks  []TopCard `json:"tracks"`
}

type TopCard struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	ImageURL string `json:"imageUrl,omitempty"`
}

type catalogItem struct {
	Name         string `json:"name"`
	ExternalURLs struct {
		Spotify string `json:"spotify"`
	} `json:"external_urls"`
	Images []struct {
		URL string `json:"url"`
	} `json:"images"`
	Album *catalogItem `json:"album"`
}

func (c *Client) TopItems() (TopItems, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.top == nil {
		return TopItems{}, false
	}
	return *c.top, true
}

func (c *Client) refreshTopItems(parent context.Context) {
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	top, err := c.fetchSpotifyTop(ctx)
	if err != nil {
		c.logger.Error(ctx, "Failed to refresh Spotify top items", "error", err)
		return
	}

	c.mu.Lock()
	c.top = &top
	c.mu.Unlock()
}

func (c *Client) fetchSpotifyTop(ctx context.Context) (TopItems, error) {
	token, err := c.accessToken(ctx)
	if err != nil {
		return TopItems{}, err
	}

	var artists struct {
		Items []catalogItem `json:"items"`
	}
	if err := c.fetchSpotifyTopList(ctx, token, "artists?limit=4&time_range=short_term", &artists); err != nil {
		return TopItems{}, err
	}
	var tracks struct {
		Items []catalogItem `json:"items"`
	}
	if err := c.fetchSpotifyTopList(ctx, token, "tracks?limit=4&time_range=short_term", &tracks); err != nil {
		return TopItems{}, err
	}

	return TopItems{Artists: TopCards(artists.Items), Tracks: TopCards(tracks.Items)}, nil
}

func (c *Client) fetchSpotifyTopList(ctx context.Context, token, list string, result any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.spotify.com/v1/me/top/"+list, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := c.client.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("spotify top items returned status %d for %s", response.StatusCode, list)
	}
	return json.NewDecoder(response.Body).Decode(result)
}

func TopCards(items []catalogItem) []TopCard {
	const maxCards = 4
	cards := make([]TopCard, 0, maxCards)
	seen := make(map[string]bool, maxCards)
	for _, item := range items {
		url := item.ExternalURLs.Spotify
		if item.Name == "" || url == "" || seen[url] {
			continue
		}
		seen[url] = true
		card := TopCard{Name: item.Name, URL: url}
		if len(item.Images) > 0 {
			card.ImageURL = item.Images[0].URL
		} else if item.Album != nil && len(item.Album.Images) > 0 {
			card.ImageURL = item.Album.Images[0].URL
		}
		cards = append(cards, card)
		if len(cards) == maxCards {
			break
		}
	}
	return cards
}
