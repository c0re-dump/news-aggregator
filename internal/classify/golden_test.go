package classify

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// The golden file holds inputs and the outputs of the Python functions for
// them. It is written by scripts/golden.py; these tests check that the Go
// port gives exactly the same outputs.
type golden struct {
	NormTopics []struct {
		In  []string `json:"in"`
		Out []string `json:"out"`
	} `json:"norm_topics"`
	NormShow []struct {
		In  string `json:"in"`
		Out string `json:"out"`
	} `json:"norm_show"`
	ShowHints []struct {
		In  string   `json:"in"`
		Out []string `json:"out"`
	} `json:"show_hints"`
	Keywords []struct {
		In struct {
			ID          string `json:"id"`
			Title       string `json:"title"`
			Description string `json:"description"`
			DurationS   *int   `json:"duration_s"`
		} `json:"in"`
		Out Result `json:"out"`
	} `json:"keywords"`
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

func TestNormTopicsGolden(t *testing.T) {
	for _, c := range loadGolden(t).NormTopics {
		if got := NormTopics(c.In); !reflect.DeepEqual(got, c.Out) {
			t.Errorf("NormTopics(%q) = %q, Python: %q", c.In, got, c.Out)
		}
	}
}

func TestNormShowGolden(t *testing.T) {
	for _, c := range loadGolden(t).NormShow {
		if got := NormShow(c.In); got != c.Out {
			t.Errorf("NormShow(%q) = %q, Python: %q", c.In, got, c.Out)
		}
	}
}

func TestShowHintsGolden(t *testing.T) {
	for _, c := range loadGolden(t).ShowHints {
		got := ShowHints(c.In)
		if len(got) == 0 && len(c.Out) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.Out) {
			t.Errorf("ShowHints(%q)\n got    %q\n Python %q", c.In, got, c.Out)
		}
	}
}

func TestByKeywordsGolden(t *testing.T) {
	for _, c := range loadGolden(t).Keywords {
		in := c.In
		got := ByKeywords(Video{ID: in.ID, Title: in.Title, Description: in.Description, DurationS: in.DurationS})
		if !reflect.DeepEqual(got, c.Out) {
			t.Errorf("ByKeywords(%q)\n got    %+v\n Python %+v", in.Title, got, c.Out)
		}
	}
}
