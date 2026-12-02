package db

import (
	"fmt"
	"time"
)

// TimeLayout is how every date is stored: ISO 8601 in UTC with seconds,
// for example "2026-11-30T15:22:31+00:00". The queries compare dates as text
// ("published_at >= ?"), which only works when every row uses this exact
// format. Do not use time.RFC3339: it writes "Z" instead of "+00:00".
const TimeLayout = "2006-01-02T15:04:05-07:00"

// FormatTime returns t in the stored format.
func FormatTime(t time.Time) string {
	return t.UTC().Truncate(time.Second).Format(TimeLayout)
}

// NowISO returns the current time in the stored format.
func NowISO() string {
	return FormatTime(time.Now())
}

// NormalizeTime converts a timestamp from the YouTube API
// ("2026-11-30T15:22:31Z", sometimes with fractions or an offset) to the
// stored format.
func NormalizeTime(s string) (string, error) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return "", fmt.Errorf("bad timestamp %q: %w", s, err)
	}
	return FormatTime(t), nil
}
