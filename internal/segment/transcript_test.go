package segment

import (
	"encoding/json"
	"os"
	"testing"
)

// golden.json is written by scripts/golden.py from the Python functions.
type golden struct {
	ParseHMS []struct {
		In  string `json:"in"`
		Out *int   `json:"out"` // null: Python raised ValueError
	} `json:"parse_hms"`
	HMS []struct {
		In  int    `json:"in"`
		Out string `json:"out"`
	} `json:"hms"`
	Transcript []struct {
		Events []CaptionEvent `json:"events"`
		Every  int            `json:"every"`
		Out    string         `json:"out"`
	} `json:"transcript"`
}

func loadGolden(t *testing.T) golden {
	t.Helper()
	data, err := os.ReadFile("testdata/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var g golden
	if err := json.Unmarshal(data, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestParseHMSGolden(t *testing.T) {
	for _, c := range loadGolden(t).ParseHMS {
		got, err := ParseHMS(c.In)
		switch {
		case c.Out == nil && err == nil:
			t.Errorf("ParseHMS(%q) = %d, Python: error", c.In, got)
		case c.Out != nil && err != nil:
			t.Errorf("ParseHMS(%q): %v, Python: %d", c.In, err, *c.Out)
		case c.Out != nil && got != *c.Out:
			t.Errorf("ParseHMS(%q) = %d, Python: %d", c.In, got, *c.Out)
		}
	}
}

func TestHMSGolden(t *testing.T) {
	for _, c := range loadGolden(t).HMS {
		if got := HMS(c.In); got != c.Out {
			t.Errorf("HMS(%d) = %q, Python: %q", c.In, got, c.Out)
		}
	}
}

func TestTranscriptTextGolden(t *testing.T) {
	for _, c := range loadGolden(t).Transcript {
		// The Python side dropped events without text pieces first, as ParseJSON3 does.
		var events []CaptionEvent
		for _, e := range c.Events {
			if len(e.Segs) > 0 {
				events = append(events, e)
			}
		}
		if got := TranscriptText(events, c.Every); got != c.Out {
			t.Errorf("TranscriptText(every=%d)\n got:\n%s\n Python:\n%s", c.Every, got, c.Out)
		}
	}
}

func TestParseJSON3(t *testing.T) {
	data := []byte(`{"wireMagic":"pb3","events":[
		{"tStartMs":0,"dDurationMs":5000,"id":1,"wpWinPosId":1},
		{"tStartMs":1200,"segs":[{"utf8":"Добро"},{"utf8":" утро","tOffsetMs":400}]},
		{"tStartMs":4000,"aAppend":1,"segs":[{"utf8":"\n"}]}]}`)
	events, err := ParseJSON3(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("got %d events, want the 2 with text pieces", len(events))
	}
	if got, want := TranscriptText(events, 15), "[0:00:01] Добро утро"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
