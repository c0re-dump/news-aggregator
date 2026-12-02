package config

import (
	"fmt"
	"strings"

	"github.com/BurntSushi/toml"
)

// Channel is one [[channel]] entry of channels.toml.
type Channel struct {
	ID      string `toml:"id"`      // YouTube channel ID, starts with "UC"
	Name    string `toml:"name"`    // shown in the page
	Handle  string `toml:"handle"`  // "@BNT1"; for people reading the file
	Enabled *bool  `toml:"enabled"` // nil means true

	// Show: every video of this channel belongs to this TV show
	// (a channel that only uploads one morning show, for example).
	Show string `toml:"show"`

	// SegmentIfTitle: split a video into timed parts when its title contains
	// this text and it is at least 45 minutes long. Replaces Include+Segment
	// for BNT (see docs/go-rewrite.md, step 3).
	SegmentIfTitle string `toml:"segment_if_title"`

	// Include and Segment are the Python version's keys. The Go version reads
	// them so the current channels.toml still loads; step 3 removes them.
	Include string `toml:"include"` // keep only videos whose title contains this
	Segment bool   `toml:"segment"` // split long videos of this channel
}

// IsEnabled reports whether the channel should be fetched.
func (c Channel) IsEnabled() bool { return c.Enabled == nil || *c.Enabled }

// LoadChannels reads channels.toml and returns the enabled channels in file
// order. Unknown keys are an error, so a typo does not go unnoticed.
func LoadChannels(path string) ([]Channel, error) {
	var file struct {
		Channel []Channel `toml:"channel"`
	}
	md, err := toml.DecodeFile(path, &file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if extra := md.Undecoded(); len(extra) > 0 {
		keys := make([]string, len(extra))
		for i, k := range extra {
			keys[i] = k.String()
		}
		return nil, fmt.Errorf("%s: unknown keys: %s", path, strings.Join(keys, ", "))
	}
	var out []Channel
	for i, c := range file.Channel {
		if c.ID == "" || c.Name == "" {
			return nil, fmt.Errorf("%s: channel #%d needs both id and name", path, i+1)
		}
		if c.IsEnabled() {
			out = append(out, c)
		}
	}
	return out, nil
}
