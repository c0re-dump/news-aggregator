// Package db owns the SQLite database: the schema, and (from step 2 on) every
// query. The schema is the Python version's, unchanged, so the Go and Python
// programs can use the same data/news.db file.
package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // registers the "sqlite" driver; pure Go, no cgo
)

// Schema creates the tables if they do not exist. Copied from db.py.
const Schema = `
CREATE TABLE IF NOT EXISTS videos (
    id            TEXT PRIMARY KEY,
    channel_id    TEXT NOT NULL,
    channel_name  TEXT NOT NULL,
    title         TEXT NOT NULL,
    description   TEXT NOT NULL DEFAULT '',
    published_at  TEXT NOT NULL,          -- ISO 8601, UTC
    thumbnail     TEXT,
    duration_s    INTEGER,                -- NULL when unknown (RSS source)
    is_short      INTEGER NOT NULL DEFAULT 0,
    category      TEXT,                   -- NULL until classified
    format        TEXT,
    topics        TEXT NOT NULL DEFAULT '[]',  -- JSON list of strings
    classified_by TEXT,
    fetched_at    TEXT NOT NULL,
    show          TEXT                    -- TV show / series; NULL = not checked yet, '' = unknown
);
CREATE INDEX IF NOT EXISTS idx_videos_published ON videos(published_at);
CREATE INDEX IF NOT EXISTS idx_videos_category ON videos(category);

-- Parts of long full-show videos (e.g. BNT "Денят започва"), made by segmenter.py.
CREATE TABLE IF NOT EXISTS segments (
    video_id      TEXT NOT NULL REFERENCES videos(id),
    start_s       INTEGER NOT NULL,
    end_s         INTEGER NOT NULL,
    title         TEXT NOT NULL,
    guests        TEXT NOT NULL DEFAULT '[]',  -- JSON list
    summary       TEXT NOT NULL DEFAULT '',
    category      TEXT NOT NULL,
    format        TEXT NOT NULL,
    topics        TEXT NOT NULL DEFAULT '[]',  -- JSON list
    classified_by TEXT,
    PRIMARY KEY (video_id, start_s)
);
CREATE TABLE IF NOT EXISTS show_jobs (
    video_id   TEXT PRIMARY KEY,
    status     TEXT NOT NULL,     -- done | no_captions | error: ...
    attempts   INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL
);
`

// BusyTimeoutMs is how long a connection waits for another process's write
// lock before it gives up with "database is locked". The web server, the
// worker and (later) the splitter all open the same file.
const BusyTimeoutMs = 30000

// Open opens (or creates) the database at path, turns on WAL mode and the
// busy timeout, and brings the schema up to date. Call it once per process
// and share the *sql.DB; it is a pool and safe for concurrent use.
//
// The Python version ran the schema on every connection; here it runs once.
func Open(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	// _pragma parameters run on every new connection in the pool.
	// WAL lets readers (the web server) work while a writer (the worker) writes.
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(%d)&_pragma=journal_mode(WAL)&_txlock=immediate",
		path, BusyTimeoutMs)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return db, nil
}

// migrate creates missing tables and adds columns that older databases lack.
func migrate(db *sql.DB) error {
	if _, err := db.Exec(Schema); err != nil {
		return err
	}
	// Databases made before shows existed have no videos.show column.
	has, err := hasColumn(db, "videos", "show")
	if err != nil {
		return err
	}
	if !has {
		if _, err := db.Exec(`ALTER TABLE videos ADD COLUMN show TEXT`); err != nil {
			return err
		}
	}
	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_videos_show ON videos(show)`)
	return err
}

func hasColumn(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}
