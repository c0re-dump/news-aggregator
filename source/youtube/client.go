// Package youtube reads uploads from the YouTube Data API v3 with plain HTTP.
package youtube

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultBaseURL = "https://www.googleapis.com/youtube/v3"

// errNotFound is returned for a playlist that does not exist, e.g. a channel without Shorts.
var errNotFound = errors.New("youtube: not found")

// Client calls the two endpoints we need. Every call costs 1 quota unit.
type Client struct {
	HTTP    *http.Client
	BaseURL string // overridden in tests
	APIKey  string // sent as a header, so it never appears in URLs or logs
}

func NewClient(apiKey string) *Client {
	return &Client{HTTP: &http.Client{Timeout: 30 * time.Second}, BaseURL: defaultBaseURL, APIKey: apiKey}
}

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Goog-Api-Key", c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return errNotFound
	case resp.StatusCode != http.StatusOK:
		var e struct {
			Error struct{ Message string } `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&e)
		return fmt.Errorf("youtube %s: %d %s", path, resp.StatusCode, e.Error.Message)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// playlistEntry is one row of playlistItems.list with part=contentDetails.
type playlistEntry struct {
	VideoID     string    `json:"videoId"`
	PublishedAt time.Time `json:"videoPublishedAt"`
}

// playlistPage returns one page (up to 50 entries) of a playlist, newest first for uploads playlists.
func (c *Client) playlistPage(ctx context.Context, playlistID, pageToken string) ([]playlistEntry, string, error) {
	q := url.Values{"part": {"contentDetails"}, "playlistId": {playlistID}, "maxResults": {"50"}}
	if pageToken != "" {
		q.Set("pageToken", pageToken)
	}
	var resp struct {
		NextPageToken string `json:"nextPageToken"`
		Items         []struct {
			ContentDetails playlistEntry `json:"contentDetails"`
		} `json:"items"`
	}
	if err := c.get(ctx, "/playlistItems", q, &resp); err != nil {
		return nil, "", err
	}
	out := make([]playlistEntry, len(resp.Items))
	for i, it := range resp.Items {
		out[i] = it.ContentDetails
	}
	return out, resp.NextPageToken, nil
}

// video is the part of videos.list we use.
type video struct {
	ID      string `json:"id"`
	Snippet struct {
		Title                string    `json:"title"`
		Description          string    `json:"description"`
		PublishedAt          time.Time `json:"publishedAt"`
		Tags                 []string  `json:"tags"`
		LiveBroadcastContent string    `json:"liveBroadcastContent"` // "none", "live" or "upcoming"
		Thumbnails           map[string]struct {
			URL string `json:"url"`
		} `json:"thumbnails"`
	} `json:"snippet"`
	ContentDetails struct {
		Duration string `json:"duration"` // ISO 8601, e.g. "PT1H2M3S"
	} `json:"contentDetails"`
}

// videos returns details for up to 50 ids in one call.
func (c *Client) videos(ctx context.Context, ids []string) ([]video, error) {
	if len(ids) > 50 {
		return nil, fmt.Errorf("youtube: videos.list takes at most 50 ids, got %d", len(ids))
	}
	q := url.Values{"part": {"snippet,contentDetails"}, "id": {strings.Join(ids, ",")}, "maxResults": {"50"}}
	var resp struct {
		Items []video `json:"items"`
	}
	if err := c.get(ctx, "/videos", q, &resp); err != nil {
		return nil, err
	}
	return resp.Items, nil
}
