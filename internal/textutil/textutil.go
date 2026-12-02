// Package textutil holds small string helpers that behave like the Python
// built-ins the original code used (str.strip, str.casefold, str.islower, ...).
//
// Go's standard library is close to Python here, but not identical. Most of
// the differences are about Unicode: Python treats every Unicode letter as a
// "word" character and every Unicode space as whitespace, while some Go APIs
// (notably the regexp classes \w, \s, \d and \b) only know about ASCII. The
// texts in this app are Bulgarian, so getting this right matters.
package textutil

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Regular-expression fragments that match what Python's re module matches for
// \w, \s and \d on str patterns. Go's \w, \s and \d match ASCII only, so
// `\w+` would not match a single Cyrillic letter.
const (
	// ReWord is Python's \w: letters, digits and the underscore.
	ReWord = `[\p{L}\p{N}_]`
	// ReSpaceClass is the inside of a character class for Python's \s.
	ReSpaceClass = `\t\n\v\f\r \x{1c}-\x{1f}\x{85}\x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}`
	// ReSpace is Python's \s.
	ReSpace = `[` + ReSpaceClass + `]`
	// ReNotSpace is Python's \S.
	ReNotSpace = `[^` + ReSpaceClass + `]`
	// ReDigit is Python's \d: any decimal digit, not only 0-9.
	ReDigit = `\p{Nd}`
)

// IsSpace reports whether r is whitespace for Python's str.isspace.
// It is unicode.IsSpace plus the four ASCII separators U+001C to U+001F.
func IsSpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}

// IsWord reports whether r is a word character for Python's re module (\w).
func IsWord(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}

// Strip is Python's str.strip() with no arguments.
func Strip(s string) string {
	return strings.TrimFunc(s, IsSpace)
}

// Fields is Python's str.split() with no arguments.
func Fields(s string) []string {
	return strings.FieldsFunc(s, IsSpace)
}

// Casefold approximates Python's str.casefold(): lower case, plus the few
// full case foldings that matter for European text (ß -> ss, final sigma).
// For Cyrillic and Latin letters it gives exactly the same result.
func Casefold(s string) string {
	s = strings.ToLower(s)
	if strings.ContainsAny(s, "ßẞς") {
		s = strings.NewReplacer("ß", "ss", "ẞ", "ss", "ς", "σ").Replace(s)
	}
	return s
}

// UpperFirst upper-cases the first character and leaves the rest as it is,
// like Python's s[0].upper() + s[1:].
func UpperFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return upper(r) + s[n:]
}

// upper is Python's str.upper() for one character. Go maps every character
// to exactly one character; Python uses the full Unicode mapping, where a few
// letters become two (ß -> SS). None of them occur in Bulgarian.
func upper(r rune) string {
	if r == 'ß' {
		return "SS"
	}
	return string(unicode.ToUpper(r))
}

// EqualFold reports whether a and b are equal ignoring case, like
// a.casefold() == b.casefold() in Python.
func EqualFold(a, b string) bool {
	return Casefold(a) == Casefold(b)
}

// Capitalize is Python's str.capitalize(): first character in title case,
// the rest in lower case.
func Capitalize(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToTitle(r)) + strings.ToLower(s[n:])
}

// IsLower is Python's str.islower(): there is at least one cased character
// and every cased character is lower case.
func IsLower(s string) bool {
	cased := false
	for _, r := range s {
		switch {
		case unicode.IsUpper(r), unicode.IsTitle(r):
			return false
		case unicode.IsLower(r):
			cased = true
		}
	}
	return cased
}

// Prefix returns the first n characters (runes, not bytes) of s, like s[:n]
// in Python. Slicing a Go string by bytes could cut a Cyrillic letter in half.
func Prefix(s string, n int) string {
	i := 0
	for pos := range s {
		if i == n {
			return s[:pos]
		}
		i++
	}
	return s
}

// Dedupe removes repeated strings and keeps the first occurrence of each,
// like Python's list(dict.fromkeys(items)).
func Dedupe(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, s := range items {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
