package classify

import (
	"reflect"
	"testing"
)

// Readable examples of each rule. The golden tests cover many more inputs.

func TestNormTopics(t *testing.T) {
	got := NormTopics([]string{" бюджет 2027 ", "#Бюджет 2027", "ЕС", "Варна", "ес", "Пловдив", "Русе"})
	want := []string{"Бюджет 2027", "ЕС", "Варна", "Пловдив"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := NormTopics(nil); got == nil || len(got) != 0 {
		t.Errorf("NormTopics(nil) = %#v, want an empty, non-nil slice", got)
	}
}

func TestNormShow(t *testing.T) {
	for in, want := range map[string]string{
		"„Пресечна точка“ | 20 ноем. 2026": "Пресечна точка",
		"Пресечна точка - 1.12.2026":       "Пресечна точка",
		"събуди се...":                     "Събуди се...",
		"bTV Новините":                     "bTV Новините", // brand spelling stays
		"btv новините":                     "bTV Новините", // alias, any case
		"primetime":                        "Euronews PrimeTime",
		"  ":                               "",
	} {
		if got := NormShow(in); got != want {
			t.Errorf("NormShow(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestShowHints(t *testing.T) {
	got := ShowHints("Гледайте „Пресечна точка“ #пресечнаточка #novaofficial\nFacebook: pr.tochka")
	want := []string{"#пресечнаточка", "Пресечна точка", "pr.tochka"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// \b in the rules must work on Cyrillic text, which Go's regexp \b does not.
func TestKeywordWordBoundaries(t *testing.T) {
	for title, want := range map[string]string{
		"ЕС прие решение":    "world",     // \bес\b
		"Нова песен":         "other",     // "ес" inside a word is not EU
		"Вот на недоверие":   "elections", // вот\b
		"Вотум на недоверие": "domestic_politics",
		"AI и роботите":      "tech_science", // \bai\b
		"Цената на еврото":   "economy",
	} {
		if got := ByKeywords(Video{Title: title}).Category; got != want {
			t.Errorf("%q: category %q, want %q", title, got, want)
		}
	}
}

func TestKeywordFormat(t *testing.T) {
	long := 51 * 60
	for _, c := range []struct {
		v    Video
		want string
	}{
		{Video{Title: "Нещо", DurationS: &long}, "full_show"},
		{Video{Title: "Новините на NOVA | 20 ноем. 2026"}, "full_show"},
		{Video{Title: "Иван Иванов: Бюджетът е реалистичен | Тема: бюджет"}, "interview"},
		{Video{Title: "Разговор с министъра"}, "interview"},
		{Video{Title: "Пожар в Пловдив"}, "report"},
	} {
		if got := ByKeywords(c.v).Format; got != c.want {
			t.Errorf("%q: format %q, want %q", c.v.Title, got, c.want)
		}
	}
}

func TestCountStemsNoOverlap(t *testing.T) {
	// Like Python's re.findall: "еврото" counts once, not as "еврото" and "евро".
	stems := parseStems(`еврото\b|евро\b`)
	if n := countStems(stems, "еврото и евро, еврозона"); n != 2 {
		t.Errorf("got %d matches, want 2", n)
	}
}
