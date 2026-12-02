package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDotenv(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(path, []byte(strings.Join([]string{
		"# comment",
		"NEWS_TEST_A = \"quoted value\"",
		"NEWS_TEST_B='x=y'",
		"NEWS_TEST_C=from file",
		"not a setting",
		"",
	}, "\n")), 0o600)
	t.Setenv("NEWS_TEST_C", "from environment")
	for _, k := range []string{"NEWS_TEST_A", "NEWS_TEST_B"} {
		t.Setenv(k, "") // registers cleanup; then unset so the file can set it
		os.Unsetenv(k)
	}

	if err := LoadDotenv(path); err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{
		"NEWS_TEST_A": "quoted value",
		"NEWS_TEST_B": "x=y",
		"NEWS_TEST_C": "from environment", // the real environment wins
	} {
		if got := os.Getenv(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if err := LoadDotenv(filepath.Join(t.TempDir(), "missing")); err != nil {
		t.Errorf("missing .env: %v, want no error", err)
	}
}

func TestLoadDefaults(t *testing.T) {
	for _, k := range []string{"NEWS_APP_MODEL", "NEWS_APP_DB", "NEWS_APP_BACKFILL_DAYS", "NEWS_APP_NO_LLM"} {
		t.Setenv(k, "")
	}
	c, err := Load(filepath.Join(t.TempDir(), "none"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Model != DefaultModel || c.DBPath != "data/news.db" || c.BackfillDays != 31 || c.NoLLM {
		t.Errorf("unexpected defaults: %+v", c)
	}
	t.Setenv("NEWS_APP_BACKFILL_DAYS", "a week")
	if _, err := Load(""); err == nil {
		t.Error("want an error for a non-numeric NEWS_APP_BACKFILL_DAYS")
	}
}

// The repository's own channels.toml must always load.
func TestLoadChannelsRepoFile(t *testing.T) {
	chs, err := LoadChannels("../../channels.toml")
	if err != nil {
		t.Fatal(err)
	}
	if len(chs) == 0 {
		t.Fatal("no channels")
	}
	for _, c := range chs {
		if !strings.HasPrefix(c.ID, "UC") {
			t.Errorf("%s: id %q does not start with UC", c.Name, c.ID)
		}
	}
}

func TestLoadChannels(t *testing.T) {
	path := filepath.Join(t.TempDir(), "channels.toml")
	os.WriteFile(path, []byte(`
[[channel]]
name = "A"
id = "UCa"

[[channel]]
name = "B"
id = "UCb"
enabled = false

[[channel]]
name = "C"
id = "UCc"
segment_if_title = "Денят започва"
`), 0o600)
	chs, err := LoadChannels(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(chs) != 2 || chs[0].Name != "A" || chs[1].SegmentIfTitle != "Денят започва" {
		t.Errorf("got %+v", chs)
	}

	os.WriteFile(path, []byte("[[channel]]\nname = \"A\"\nid = \"UCa\"\nshwo = \"typo\"\n"), 0o600)
	if _, err := LoadChannels(path); err == nil || !strings.Contains(err.Error(), "shwo") {
		t.Errorf("want an error naming the unknown key, got %v", err)
	}
}
