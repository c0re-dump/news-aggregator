package classify

import (
	"regexp"

	tu "github.com/c0re-dump/news-aggregator/internal/textutil"
)

var (
	hashtagRe = regexp.MustCompile(`#[\p{L}\p{N}_-]+`)
	// Hashtags that every video of a channel carries; they say nothing about the show.
	boilerplateRe = regexp.MustCompile(`(?i)novaofficial|btv|youtube|subscribe|абонирай|популярни|актуалнитеми`)
	quotedRe      = regexp.MustCompile(`[„"«]([^“"»\n]{3,40})[“"»]`)
	socialRe      = regexp.MustCompile(`(?:Facebook|Instagram|TikTok):` + tu.ReSpace + `*(` + tu.ReNotSpace + `+)`)
)

// MaxHints is how many hints ShowHints returns.
const MaxHints = 12

// ShowHints collects short evidence about the TV show that often sits far
// down in a video description, past the part Claude is shown:
// hashtags (except channel boilerplate), quoted names, and social-media page
// names. The result has no duplicates and keeps the order found.
func ShowHints(description string) []string {
	var hints []string
	for _, h := range hashtagRe.FindAllString(description, -1) {
		if !boilerplateRe.MatchString(h) {
			hints = append(hints, h)
		}
	}
	for _, m := range quotedRe.FindAllStringSubmatch(description, -1) {
		hints = append(hints, m[1])
	}
	for _, m := range socialRe.FindAllStringSubmatch(description, -1) {
		hints = append(hints, m[1])
	}
	for i, h := range hints {
		hints[i] = tu.Strip(h)
	}
	hints = tu.Dedupe(hints)
	if len(hints) > MaxHints {
		hints = hints[:MaxHints]
	}
	return hints
}
