package youtube

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// YouTube durations look like "PT1H2M3S", "PT45S", "P1DT2H" or "P0D" (live streams).
var durationRE = regexp.MustCompile(`^P(?:(\d+)D)?(?:T(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?)?$`)

// ParseDuration converts an ISO 8601 duration from the YouTube API.
func ParseDuration(s string) (time.Duration, error) {
	m := durationRE.FindStringSubmatch(s)
	if m == nil || s == "P" || s == "PT" {
		return 0, fmt.Errorf("bad duration %q", s)
	}
	units := []time.Duration{24 * time.Hour, time.Hour, time.Minute, time.Second}
	var d time.Duration
	for i, part := range m[1:] {
		if part == "" {
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return 0, fmt.Errorf("bad duration %q: %w", s, err)
		}
		d += time.Duration(n) * units[i]
	}
	return d, nil
}
