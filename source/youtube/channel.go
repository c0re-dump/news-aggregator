package youtube

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/c0re-dump/news-aggregator/source"
)

// maxPages caps one fetch at 50 pages (2,500 videos, 50 quota units) per channel.
const maxPages = 50

// Channel is a source that returns every regular upload of one YouTube channel.
// Shorts and live or upcoming streams are left out.
type Channel struct {
	Client    *Client
	ChannelID string // starts with "UC"
	Title     string
	// Known reports which ids are already stored, so we don't pay videos.list for them.
	// May be nil.
	Known func(ctx context.Context, ids []string) (map[string]bool, error)
}

func (ch *Channel) Name() string { return ch.Title }

// uploadsPlaylist: a channel's uploads live in playlist "UU" + the id without "UC".
// Its Shorts live in "UUSH" + the same suffix.
func (ch *Channel) uploadsPlaylist() string { return "UU" + strings.TrimPrefix(ch.ChannelID, "UC") }
func (ch *Channel) shortsPlaylist() string  { return "UUSH" + strings.TrimPrefix(ch.ChannelID, "UC") }

func (ch *Channel) Fetch(ctx context.Context, since time.Time) ([]source.Item, error) {
	uploads, err := ch.idsSince(ctx, ch.uploadsPlaylist(), since)
	if err != nil {
		return nil, fmt.Errorf("%s uploads: %w", ch.Title, err)
	}
	shorts, err := ch.idsSince(ctx, ch.shortsPlaylist(), since)
	if err != nil && !errors.Is(err, errNotFound) { // no Shorts playlist = no Shorts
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
	for start := 0; start < len(ids); start += 50 {
		vids, err := ch.Client.videos(ctx, ids[start:min(start+50, len(ids))])
		if err != nil {
			return nil, fmt.Errorf("%s videos: %w", ch.Title, err)
		}
		for _, v := range vids {
			if v.Snippet.LiveBroadcastContent != "none" {
				continue // live now or scheduled: picked up on a later run, once it has ended
			}
			d, err := ParseDuration(v.ContentDetails.Duration)
			if err != nil {
				return nil, fmt.Errorf("%s video %s: %w", ch.Title, v.ID, err)
			}
			items = append(items, source.Item{
				Provider:    "youtube",
				ExternalID:  v.ID,
				URL:         "https://www.youtube.com/watch?v=" + v.ID,
				Title:       v.Snippet.Title,
				Description: v.Snippet.Description,
				PublishedAt: v.Snippet.PublishedAt.UTC(),
				Duration:    d,
				Thumbnail:   bestThumbnail(v),
				Tags:        v.Snippet.Tags,
			})
		}
	}
	return items, nil
}

// idsSince reads a playlist newest first and returns the ids published at or after since.
// It stops at the first page that reaches back past since.
func (ch *Channel) idsSince(ctx context.Context, playlistID string, since time.Time) ([]string, error) {
	var ids []string
	token := ""
	for page := 0; page < maxPages; page++ {
		entries, next, err := ch.Client.playlistPage(ctx, playlistID, token)
		if err != nil {
			return nil, err
		}
		reachedOld := false
		for _, e := range entries {
			if e.PublishedAt.Before(since) {
				reachedOld = true
				continue // keep reading the page: the order is not always strict
			}
			ids = append(ids, e.VideoID)
		}
		if reachedOld || next == "" {
			return ids, nil
		}
		token = next
	}
	return ids, nil
}

func bestThumbnail(v video) string {
	for _, size := range []string{"maxres", "standard", "high", "medium", "default"} {
		if t, ok := v.Snippet.Thumbnails[size]; ok {
			return t.URL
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
