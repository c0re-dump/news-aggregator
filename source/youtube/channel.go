// Package youtube is the YouTube source: it reads a channel's uploads through the
// YouTube Data API v3, using Google's generated Go client.
package youtube

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"google.golang.org/api/googleapi"
	yt "google.golang.org/api/youtube/v3"

	"github.com/c0re-dump/news-aggregator/source"
)

// maxPages caps one fetch at 50 pages (2,500 videos, 50 quota units) per playlist.
const maxPages = 50

// Channel is a source that returns every regular upload of one YouTube channel.
// Shorts and live or upcoming streams are left out.
type Channel struct {
	API       *yt.Service // create with NewService; every call costs 1 quota unit
	ChannelID string      // starts with "UC"
	Title     string
	// Known reports which ids are already stored, so we don't pay videos.list for them.
	// May be nil.
	Known func(ctx context.Context, ids []string) (map[string]bool, error)
}

func (ch *Channel) Name() string { return ch.Title }

// uploadsPlaylist: a channel's uploads live in playlist "UU" + the id without "UC".
// Its Shorts live in "UUSH" + the same suffix (not documented by Google, but stable).
func (ch *Channel) uploadsPlaylist() string { return "UU" + strings.TrimPrefix(ch.ChannelID, "UC") }
func (ch *Channel) shortsPlaylist() string  { return "UUSH" + strings.TrimPrefix(ch.ChannelID, "UC") }

func (ch *Channel) Fetch(ctx context.Context, since time.Time) ([]source.Item, error) {
	uploads, err := ch.idsSince(ctx, ch.uploadsPlaylist(), since)
	if err != nil {
		return nil, fmt.Errorf("%s uploads: %w", ch.Title, err)
	}
	shorts, err := ch.idsSince(ctx, ch.shortsPlaylist(), since)
	if err != nil && !isNotFound(err) { // no Shorts playlist = no Shorts
		return nil, fmt.Errorf("%s shorts: %w", ch.Title, err)
	}
	isShort := make(map[string]bool, len(shorts))
	for _, id := range shorts {
		isShort[id] = true
	}

	var ids []string
	for _, id := range uploads {
		if !isShort[id] {
			ids = append(ids, id)
		}
	}
	if ch.Known != nil && len(ids) > 0 {
		known, err := ch.Known(ctx, ids)
		if err != nil {
			return nil, err
		}
		ids = filter(ids, func(id string) bool { return !known[id] })
	}

	var items []source.Item
	for start := 0; start < len(ids); start += 50 { // videos.list takes at most 50 ids
		resp, err := ch.API.Videos.List([]string{"snippet", "contentDetails"}).
			Id(ids[start:min(start+50, len(ids))]...).
			Context(ctx).Do()
		if err != nil {
			return nil, fmt.Errorf("%s videos: %w", ch.Title, err)
		}
		for _, v := range resp.Items {
			item, ok, err := toItem(v)
			if err != nil {
				return nil, fmt.Errorf("%s video %s: %w", ch.Title, v.Id, err)
			}
			if ok {
				items = append(items, item)
			}
		}
	}
	return items, nil
}

// toItem converts one API video. ok is false for live or upcoming streams:
// they are picked up on a later run, once they have ended.
func toItem(v *yt.Video) (item source.Item, ok bool, err error) {
	if v.Snippet == nil || v.ContentDetails == nil {
		return item, false, errors.New("response without snippet or contentDetails")
	}
	if v.Snippet.LiveBroadcastContent != "none" {
		return item, false, nil
	}
	published, err := time.Parse(time.RFC3339, v.Snippet.PublishedAt)
	if err != nil {
		return item, false, err
	}
	d, err := ParseDuration(v.ContentDetails.Duration)
	if err != nil {
		return item, false, err
	}
	return source.Item{
		Provider:    "youtube",
		ExternalID:  v.Id,
		URL:         "https://www.youtube.com/watch?v=" + v.Id,
		Title:       v.Snippet.Title,
		Description: v.Snippet.Description,
		PublishedAt: published.UTC(),
		Duration:    d,
		Thumbnail:   bestThumbnail(v.Snippet.Thumbnails),
		Tags:        v.Snippet.Tags,
	}, true, nil
}

// idsSince reads a playlist newest first and returns the ids published at or after since.
// It stops at the first page that reaches back past since.
func (ch *Channel) idsSince(ctx context.Context, playlistID string, since time.Time) ([]string, error) {
	var ids []string
	token := ""
	for page := 0; page < maxPages; page++ {
		resp, err := ch.API.PlaylistItems.List([]string{"contentDetails"}).
			PlaylistId(playlistID).MaxResults(50).PageToken(token).
			Context(ctx).Do()
		if err != nil {
			return nil, err
		}
		reachedOld := false
		for _, it := range resp.Items {
			published, err := time.Parse(time.RFC3339, it.ContentDetails.VideoPublishedAt)
			if err != nil {
				continue // private or deleted videos have no publish time
			}
			if published.Before(since) {
				reachedOld = true
				continue // keep reading the page: the order is not always strict
			}
			ids = append(ids, it.ContentDetails.VideoId)
		}
		if reachedOld || resp.NextPageToken == "" {
			return ids, nil
		}
		token = resp.NextPageToken
	}
	return ids, nil
}

func isNotFound(err error) bool {
	var gerr *googleapi.Error
	return errors.As(err, &gerr) && gerr.Code == http.StatusNotFound
}

func bestThumbnail(t *yt.ThumbnailDetails) string {
	if t == nil {
		return ""
	}
	for _, th := range []*yt.Thumbnail{t.Maxres, t.Standard, t.High, t.Medium, t.Default} {
		if th != nil {
			return th.Url
		}
	}
	return ""
}

func filter(ids []string, keep func(string) bool) []string {
	out := ids[:0]
	for _, id := range ids {
		if keep(id) {
			out = append(out, id)
		}
	}
	return out
}
