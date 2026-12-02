package db

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestOpenCreatesSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "news.db")
	conn, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, table := range []string{"videos", "segments", "show_jobs"} {
		var n int
		if err := conn.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&n); err != nil || n != 1 {
			t.Errorf("table %s: n=%d err=%v", table, n, err)
		}
	}
	var mode string
	conn.QueryRow(`PRAGMA journal_mode`).Scan(&mode)
	if mode != "wal" {
		t.Errorf("journal_mode = %q, want wal", mode)
	}
	var timeout int
	conn.QueryRow(`PRAGMA busy_timeout`).Scan(&timeout)
	if timeout != BusyTimeoutMs {
		t.Errorf("busy_timeout = %d, want %d", timeout, BusyTimeoutMs)
	}
}

// A database made before videos.show existed gets the column, and keeps its rows.
func TestOpenMigratesOldDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = old.Exec(`CREATE TABLE videos (
		id TEXT PRIMARY KEY, channel_id TEXT NOT NULL, channel_name TEXT NOT NULL,
		title TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', published_at TEXT NOT NULL,
		thumbnail TEXT, duration_s INTEGER, is_short INTEGER NOT NULL DEFAULT 0,
		category TEXT, format TEXT, topics TEXT NOT NULL DEFAULT '[]',
		classified_by TEXT, fetched_at TEXT NOT NULL);
		INSERT INTO videos (id, channel_id, channel_name, title, published_at, fetched_at)
		VALUES ('v1', 'UC1', 'Канал', 'Заглавие', '2026-11-30T15:22:31+00:00', '2026-11-30T15:30:00+00:00');`)
	old.Close()
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ { // a second Open must not fail on the existing column
		conn, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		var title string
		var show sql.NullString
		if err := conn.QueryRow(`SELECT title, show FROM videos WHERE id='v1'`).Scan(&title, &show); err != nil {
			t.Fatal(err)
		}
		if title != "Заглавие" || show.Valid {
			t.Errorf("got title %q show %v", title, show)
		}
		conn.Close()
	}
}

func TestTimeFormat(t *testing.T) {
	sofia := time.FixedZone("EET", 2*3600)
	if got, want := FormatTime(time.Date(2026, 11, 30, 17, 22, 31, 999_000_000, sofia)), "2026-11-30T15:22:31+00:00"; got != want {
		t.Errorf("FormatTime = %q, want %q", got, want)
	}
	for in, want := range map[string]string{
		"2026-11-30T15:22:31Z":      "2026-11-30T15:22:31+00:00",
		"2026-11-30T15:22:31.5Z":    "2026-11-30T15:22:31+00:00",
		"2026-11-30T17:22:31+02:00": "2026-11-30T15:22:31+00:00",
		"2026-11-30T15:22:31+00:00": "2026-11-30T15:22:31+00:00",
	} {
		if got, err := NormalizeTime(in); err != nil || got != want {
			t.Errorf("NormalizeTime(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := NormalizeTime("yesterday"); err == nil {
		t.Error("want an error for a bad timestamp")
	}
}
