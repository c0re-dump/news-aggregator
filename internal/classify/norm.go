// Package classify sorts videos into a category, a format, topic tags and a
// TV show. This file holds the clean-up rules applied to every result before
// it is stored, whether it came from Claude or from the keyword rules.
package classify

import (
	"regexp"
	"strings"

	"github.com/c0re-dump/news-aggregator/internal/config"
	tu "github.com/c0re-dump/news-aggregator/internal/textutil"
)

// MaxTopics is how many topic tags a video keeps.
const MaxTopics = 4

// NormTopics cleans the topic tags of one video:
// trim spaces, remove leading '#', start with a capital letter, drop
// duplicates ignoring case, keep at most MaxTopics.
//
//	["бюджет 2027", "#Бюджет 2027"] -> ["Бюджет 2027"]
//
// The result is never nil, so it is stored as "[]" and not "null".
func NormTopics(topics []string) []string {
	out := []string{}
	for _, t := range topics {
		// Same order as the Python code: strip spaces first, then '#'.
		// So "# x" keeps its space (" x"); this matches the stored data.
		t = strings.TrimLeft(tu.Strip(t), "#")
		if t == "" {
			continue
		}
		t = tu.UpperFirst(t)
		dup := false
		for _, x := range out {
			if tu.EqualFold(x, t) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, t)
		}
	}
	if len(out) > MaxTopics {
		out = out[:MaxTopics]
	}
	return out
}

// showDate matches a date at the end of a show name, with what follows it:
// "| 20 ноем. 2026", ", 3.12.2026", "– 1 декември 2026 г.".
// The trailing `\n?$` copies how Python's `$` also matches before a final newline.
var showDate = regexp.MustCompile(
	`[|,–-]?` + tu.ReSpace + `*` + tu.ReDigit + `{1,2}[./ ]` + tu.ReSpace + `*` + tu.ReWord + `+\.?[./ ]?` +
		tu.ReSpace + `*` + tu.ReDigit + `{4}[^\n]*\n?$`)

// showQuotes are the characters removed from both ends of a show name.
const showQuotes = "\"'„“”«» "

// NormShow cleans a TV show name so that one show has one spelling:
//
//	"„Пресечна точка“ | 20 ноем. 2026" -> "Пресечна точка"
//	"събуди се..."                     -> "Събуди се..."
//	"PrimeTime"                        -> "Euronews PrimeTime" (from config.ShowAliases)
//
// It removes a trailing date and quote characters, capitalises the name when
// its first word is all lower case (so brand spellings like "bTV Новините"
// stay as they are), and applies config.ShowAliases ignoring case.
func NormShow(name string) string {
	name = showDate.ReplaceAllString(name, "")
	name = tu.Strip(strings.Trim(tu.Strip(name), showQuotes))
	if name == "" {
		return ""
	}
	if tu.IsLower(tu.Fields(name)[0]) {
		name = tu.UpperFirst(name)
	}
	for alias, canonical := range config.ShowAliases {
		if tu.EqualFold(alias, name) {
			return canonical
		}
	}
	return name
}
