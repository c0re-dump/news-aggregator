package youtube

import (
	"encoding/json"
	"os"
	"testing"
)

func TestParseDurationGolden(t *testing.T) {
	data, err := os.ReadFile("testdata/golden.json") // written by scripts/golden.py
	if err != nil {
		t.Fatal(err)
	}
	var g struct {
		Duration []struct {
			In  string `json:"in"`
			Out *int   `json:"out"` // null: not a duration
		} `json:"duration"`
	}
	if err := json.Unmarshal(data, &g); err != nil {
		t.Fatal(err)
	}
	for _, c := range g.Duration {
		got, ok := ParseDuration(c.In)
		switch {
		case c.Out == nil && ok:
			t.Errorf("ParseDuration(%q) = %d, Python: None", c.In, got)
		case c.Out != nil && (!ok || got != *c.Out):
			t.Errorf("ParseDuration(%q) = %d, %v; Python: %d", c.In, got, ok, *c.Out)
		}
	}
}

func TestParseDuration(t *testing.T) {
	if got, _ := ParseDuration("PT2H31M5S"); got != 9065 {
		t.Errorf("got %d, want 9065", got)
	}
}
