package youtube

import (
	"context"

	"google.golang.org/api/option"
	yt "google.golang.org/api/youtube/v3"
)

// NewService creates a YouTube Data API client that authenticates with an API key.
// Extra options are for tests (e.g. option.WithEndpoint for a fake server).
func NewService(ctx context.Context, apiKey string, opts ...option.ClientOption) (*yt.Service, error) {
	return yt.NewService(ctx, append([]option.ClientOption{option.WithAPIKey(apiKey)}, opts...)...)
}
