// Package segment splits long full-show videos (BNT "Денят започва") into
// timed parts. This file turns YouTube subtitles into the timed transcript
// that Claude reads.
package segment

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	tu "github.com/c0re-dump/news-aggregator/internal/textutil"
)

// CaptionEvent is one entry of YouTube's json3 subtitle format, as written by
// `yt-dlp --sub-format json3`: a start time and the text pieces shown then.
type CaptionEvent struct {
	TStartMs int64 `json:"tStartMs"`
	Segs     []struct {
		UTF8 string `json:"utf8"`
	} `json:"segs"`
}

// ParseJSON3 reads a json3 subtitle file and keeps the events that carry
// text. (json3 also has events that only position or clear the captions.)
func ParseJSON3(data []byte) ([]CaptionEvent, error) {
	var f struct {
		Events []CaptionEvent `json:"events"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("json3 subtitles: %w", err)
	}
	out := f.Events[:0]
	for _, e := range f.Events {
		if len(e.Segs) > 0 {
			out = append(out, e)
		}
	}
	return out, nil
}

// HMS formats seconds as H:MM:SS, for example 3725 -> "1:02:05".
func HMS(s int) string {
	return fmt.Sprintf("%d:%02d:%02d", s/3600, s%3600/60, s%60)
}

// ParseHMS reads "H:MM:SS", "MM:SS" or "SS" as seconds. Claude copies these
// stamps from the transcript. With more than three parts the last three are used.
func ParseHMS(t string) (int, error) {
	fields := strings.Split(tu.Strip(t), ":")
	parts := make([]int, 0, 3)
	for _, f := range fields {
		n, err := strconv.Atoi(tu.Strip(f))
		if err != nil {
			return 0, fmt.Errorf("bad time %q", t)
		}
		parts = append(parts, n)
	}
	for len(parts) < 3 {
		parts = append([]int{0}, parts...)
	}
	p := parts[len(parts)-3:]
	return p[0]*3600 + p[1]*60 + p[2], nil
}

// TranscriptText joins caption events into lines that each cover about
// `every` seconds and start with a [H:MM:SS] stamp:
//
//	[0:00:03] Добро утро, това е „Денят започва“ ...
//	[0:00:19] ...
//
// Claude answers with these stamps, so a part starts exactly on a line.
func TranscriptText(events []CaptionEvent, every int) string {
	var lines, cur []string
	start, started := 0, false
	for _, e := range events {
		var b strings.Builder
		for _, s := range e.Segs {
			b.WriteString(s.UTF8)
		}
		text := tu.Strip(strings.ReplaceAll(b.String(), "\n", " "))
		if text == "" {
			continue
		}
		t := int(floorDiv(e.TStartMs, 1000))
		if !started {
			start, started = t, true
		}
		cur = append(cur, text)
		if t-start >= every {
			lines = append(lines, fmt.Sprintf("[%s] %s", HMS(start), strings.Join(cur, " ")))
			cur, started = nil, false
		}
	}
	if len(cur) > 0 {
		lines = append(lines, fmt.Sprintf("[%s] %s", HMS(start), strings.Join(cur, " ")))
	}
	return strings.Join(lines, "\n")
}

// floorDiv divides rounding down, like Python's //. (Go's / rounds toward zero.)
func floorDiv(a, b int64) int64 {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}
