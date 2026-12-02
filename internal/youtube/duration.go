// Package youtube talks to the YouTube Data API v3.
package youtube

import (
	"regexp"
	"strconv"
)

// durationRe matches the ISO 8601 durations the API returns in
// contentDetails.duration: "PT1H2M3S", "PT45S", "P1DT2H", "P0D".
var durationRe = regexp.MustCompile(`^P(?:(\d+)D)?T?(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?$`)

// ParseDuration converts an API duration like "PT2H31M5S" to seconds.
// ok is false when the text is not a duration (live streams can return "").
//
// It copies the Python version, which is looser than ISO 8601: "P" alone is
// 0 seconds and "P1M" is read as one minute. The API never sends those.
func ParseDuration(s string) (seconds int, ok bool) {
	m := durationRe.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	var n [4]int
	for i, g := range m[1:] {
		if g != "" {
			v, err := strconv.Atoi(g)
			if err != nil {
				return 0, false
			}
			n[i] = v
		}
	}
	d, h, mi, se := n[0], n[1], n[2], n[3]
	return ((d*24+h)*60+mi)*60 + se, true
}
