package classify

import (
	"regexp"
	"strings"
	"unicode/utf8"

	tu "github.com/c0re-dump/news-aggregator/internal/textutil"
)

// The keyword classifier is the fallback when Claude is not available or a
// Claude batch fails. It is crude on purpose: it counts Bulgarian word stems.

// Result is the classification of one video.
type Result struct {
	ID       string   `json:"id"`
	Category string   `json:"category"`
	Format   string   `json:"format"`
	Topics   []string `json:"topics"`
	Show     string   `json:"show"`
}

// Video is what the classifiers need to know about a video.
type Video struct {
	ID          string
	ChannelID   string
	ChannelName string
	Title       string
	Description string
	DurationS   *int // nil when unknown
}

// Each rule is a category and a list of word stems separated by '|'.
// A stem matches anywhere inside a word ("избор" matches "изборите"), unless
// it is marked with \b: then it must start or end at a word boundary.
// "\bес\b" matches "ЕС" but not the "ес" in "песен".
//
// These were regular expressions in the Python version. Go's regexp has no
// lookaround and its \b only knows ASCII letters, so `вот\b` would never see
// the end of a Cyrillic word. The stems are matched by countStems below.
// The only regex feature the rules used besides \b was `евро(то)?\b`, which
// is written out here as "еврото\b|евро\b" (the same order Python tries).
var rules = []struct {
	category string
	stems    []stem
}{
	{"elections", parseStems(`избор|вот\b|вота|гласув|кандидат|предизборн|изборн|референдум|социолог|проучван`)},
	{"world", parseStems(`украйн|русия|путин|тръмп|сащ|израел|газа|китай|нато|брюксел|европейск|\bес\b|германи|франци|турци|сърби|гърци|румъни|македони|зеленски|войн`)},
	{"justice_crime", parseStems(`съд|прокур|арест|задържа|обвин|полиц|мвр|дело|присъд|корупц|измам|разслед|криминал|убийств`)},
	{"incidents", parseStems(`катастроф|пожар|наводн|бедств|загина|инцидент|земетрес|буря|снеговал|верижн|авари`)},
	{"economy", parseStems(`икономик|бюджет|данъ|инфлац|цени|цена|еврото\b|евро\b|еврозон|заплат|пенси|бизнес|банк|ток|газ\b|горив|ваучер|nvidia|борс|пазар|търгов`)},
	{"domestic_politics", parseStems(`парламент|народно събрание|депутат|министър|правителств|кабинет|партия|герб|пп-дб|възраждане|дпс|бсп|итн|пеевски|борисов|радев|опозиц|коалиц|вотум|всс`)},
	{"local", parseStems(`кмет|общин|столич|софия|варна|пловдив|бургас|русе|стара загора|плевен|благоевград|квартал|междублоков`)},
	{"society", parseStems(`здрав|болниц|лекар|образован|училищ|учител|студент|протест|стачк|социал|деца|пенсионер`)},
	{"tech_science", parseStems(`технолог|изкуствен интелект|\bai\b|наук|космос|учен|иноваци|робот`)},
	{"sport", parseStems(`спорт|футбол|цска|левски|лудогорец|мач|шампион|олимп|ръгби|волейбол|тенис`)},
	{"culture_lifestyle", parseStems(`зад кулисите|филм|музик|концерт|театър|актьор|певиц|изложб|книга|кулинар|рецепт|коледн|празни`)},
}

type stem struct {
	text               string
	wordStart, wordEnd bool // must begin / end at a word boundary (\b)
}

func parseStems(spec string) []stem {
	var out []stem
	for _, s := range strings.Split(spec, "|") {
		st := stem{}
		if strings.HasPrefix(s, `\b`) {
			st.wordStart, s = true, s[2:]
		}
		if strings.HasSuffix(s, `\b`) {
			st.wordEnd, s = true, s[:len(s)-2]
		}
		st.text = s
		out = append(out, st)
	}
	return out
}

// countStems counts matches of the stems in text the way Python's
// len(re.findall("a|b|c", text)) does: scan left to right; at each position
// try the stems in order and take the first that matches; after a match,
// continue after it, so matches never overlap.
func countStems(stems []stem, text string) int {
	n := 0
	for i := 0; i < len(text); {
		matched := 0
		for _, s := range stems {
			if strings.HasPrefix(text[i:], s.text) &&
				(!s.wordStart || isBoundary(text, i)) &&
				(!s.wordEnd || isBoundary(text, i+len(s.text))) {
				matched = len(s.text)
				break
			}
		}
		if matched > 0 {
			n++
			i += matched
		} else {
			_, size := utf8.DecodeRuneInString(text[i:])
			i += size
		}
	}
	return n
}

// isBoundary reports whether byte offset i in s is a word boundary (\b):
// a word character on exactly one side of it.
func isBoundary(s string, i int) bool {
	before, after := false, false
	if i > 0 {
		r, _ := utf8.DecodeLastRuneInString(s[:i])
		before = tu.IsWord(r)
	}
	if i < len(s) {
		r, _ := utf8.DecodeRuneInString(s[i:])
		after = tu.IsWord(r)
	}
	return before != after
}

var (
	fullShowTitleRe  = regexp.MustCompile(`емисия|новините на|\| ` + tu.ReDigit + `+ ` + tu.ReWord + `+\.? ` + tu.ReDigit + `{4}\n?$`)
	interviewTitleRe = regexp.MustCompile(`интервю|гост|разговор с`)
)

// ByKeywords classifies one video with the keyword rules.
// It never finds a show: Result.Show is always "".
func ByKeywords(v Video) Result {
	title := tu.Casefold(v.Title)
	text := tu.Casefold(v.Title + " " + tu.Prefix(v.Description, 300))

	// The title counts twice as much as the description.
	category, best := "other", 0
	for _, r := range rules {
		score := 2*countStems(r.stems, title) + countStems(r.stems, text)
		if score > best { // ties go to the earlier rule
			category, best = r.category, score
		}
	}

	var format string
	switch {
	case v.DurationS != nil && *v.DurationS > 50*60:
		format = "full_show"
	case fullShowTitleRe.MatchString(title):
		format = "full_show"
	case strings.Contains(strings.SplitN(v.Title, "|", 2)[0], ":") || interviewTitleRe.MatchString(title):
		// "Иван Иванов: ..." is how channels title an interview.
		format = "interview"
	default:
		format = "report"
	}

	topics := []string{}
	for _, t := range hashtagRe.FindAllString(v.Title, -1) {
		if len(topics) == MaxTopics {
			break
		}
		topics = append(topics, tu.Capitalize(strings.Trim(t, "#")))
	}
	return Result{ID: v.ID, Category: category, Format: format, Topics: topics, Show: ""}
}
