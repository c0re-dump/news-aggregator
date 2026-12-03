// Package source defines what every video source (YouTube, later bTV Plus, ...) produces.
package source

import (
	"context"
	"time"
)

// Item is one video as a source sees it, before classification.
type Item struct {
	Provider    string // "youtube"
	ExternalID  string // the provider's own id, e.g. the YouTube video id
	URL         string
	Title       string
	Description string
	PublishedAt time.Time
	Duration    time.Duration // 0 when the source does not know it
	Thumbnail   string
	Tags        []string
}

// Source returns the items published since a point in time.
// Implementations decide themselves what to leave out (YouTube skips Shorts and live streams).
type Source interface {
	Name() string
	Fetch(ctx context.Context, since time.Time) ([]Item, error)
}
