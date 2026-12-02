// Package config reads the app's settings from environment variables (and an
// optional .env file) and the list of channels from channels.toml.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds every setting. Load fills it from the environment.
type Config struct {
	ChannelsFile   string // NEWS_APP_CHANNELS, default "channels.toml"
	DBPath         string // NEWS_APP_DB, default "data/news.db"
	YouTubeAPIKey  string // YOUTUBE_API_KEY
	Model          string // NEWS_APP_MODEL, the Claude model
	RefreshMinutes int    // NEWS_APP_REFRESH_MINUTES
	AdminToken     string // NEWS_APP_ADMIN_TOKEN; empty turns the admin endpoints off
	BackfillDays   int    // NEWS_APP_BACKFILL_DAYS: history to load for a channel with no stored videos
	MaxPerChannel  int    // NEWS_APP_MAX_PER_CHANNEL: safety cap on videos read per channel and run
	NoLLM          bool   // NEWS_APP_NO_LLM: never call Claude, use the keyword rules only
}

// DefaultModel is the Claude model used when NEWS_APP_MODEL is not set.
const DefaultModel = "claude-opus-5-5"

// Load reads the settings. It first loads dotenvPath (usually ".env") if the
// file exists; variables already set in the real environment win over it.
//
// Relative paths (the database, channels.toml, .env) are relative to the
// working directory. The Python version used the repository root instead;
// run the binary from the repository root, or set absolute paths.
func Load(dotenvPath string) (*Config, error) {
	if err := LoadDotenv(dotenvPath); err != nil {
		return nil, err
	}
	c := &Config{
		ChannelsFile:  envOr("NEWS_APP_CHANNELS", "channels.toml"),
		DBPath:        envOr("NEWS_APP_DB", "data/news.db"),
		YouTubeAPIKey: os.Getenv("YOUTUBE_API_KEY"),
		Model:         envOr("NEWS_APP_MODEL", DefaultModel),
		AdminToken:    os.Getenv("NEWS_APP_ADMIN_TOKEN"),
		NoLLM:         os.Getenv("NEWS_APP_NO_LLM") != "",
	}
	var err error
	if c.RefreshMinutes, err = envInt("NEWS_APP_REFRESH_MINUTES", 60); err != nil {
		return nil, err
	}
	if c.BackfillDays, err = envInt("NEWS_APP_BACKFILL_DAYS", 31); err != nil {
		return nil, err
	}
	if c.MaxPerChannel, err = envInt("NEWS_APP_MAX_PER_CHANNEL", 2000); err != nil {
		return nil, err
	}
	return c, nil
}

// envOr returns the variable, or def when it is unset or empty.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %q is not a whole number", key, v)
	}
	return n, nil
}

// LoadDotenv reads KEY=VALUE lines from path into the environment. Lines
// starting with '#' are comments. Quotes around a value are removed.
// A variable that is already set (even to "") is not changed.
// A missing file is not an error.
func LoadDotenv(path string) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.Trim(strings.TrimSpace(v), `"`), `'`)
		if _, set := os.LookupEnv(k); !set {
			if err := os.Setenv(k, v); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
	}
	return sc.Err()
}
