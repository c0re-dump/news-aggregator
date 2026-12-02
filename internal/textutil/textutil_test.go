package textutil

import (
	"regexp"
	"testing"
)

// Go's own \w does not match Cyrillic letters; ReWord does. This is the
// reason the package exists.
func TestReWordMatchesCyrillic(t *testing.T) {
	if regexp.MustCompile(`^\w+$`).MatchString("избори") {
		t.Fatal(`Go's \w now matches Cyrillic; the workaround may no longer be needed`)
	}
	if !regexp.MustCompile(`^` + ReWord + `+$`).MatchString("избори_2026") {
		t.Error("ReWord should match Cyrillic letters, digits and _")
	}
}

func TestHelpers(t *testing.T) {
	if got := Strip("  текст\x1f\n"); got != "текст" {
		t.Errorf("Strip = %q", got)
	}
	if got := Prefix("Денят започва", 5); got != "Денят" {
		t.Errorf("Prefix = %q", got)
	}
	if got := Capitalize("бЮДЖЕТ"); got != "Бюджет" {
		t.Errorf("Capitalize = %q", got)
	}
	if !IsLower("събуди се...") || IsLower("bTV") || IsLower("123") {
		t.Error("IsLower")
	}
	if !EqualFold("Straße", "STRASSE") {
		t.Error("EqualFold should use full case folding")
	}
}
