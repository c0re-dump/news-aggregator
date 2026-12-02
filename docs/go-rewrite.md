# Go rewrite and cloud deployment

The backend is being rewritten from Python to Go in small steps, one pull request per step.
The frontend (`src/news_app/static/index.html`) stays as it is.

## Decisions

- **Keep the external contract stable.** Same SQLite schema (new tables may be added), same JSON
  from `/api/meta`, `/api/videos` and `/api/show/{id}`. The existing page and database, including
  classifications already paid for, keep working. Reference output: `docs/sample-api-videos.json`
  and responses from the running Python server.
- **BNT:** fetch and classify all BNT1 videos like any other channel. Split only videos whose title
  contains "Денят започва" and that are at least 45 minutes long (`segment_if_title` in
  `channels.toml`, replacing `include`, `segment` and the channel-wide `show` for BNT). Claude names
  the show of other BNT videos; the splitter sets the show name of the episodes it splits.
- **Fetch only through the YouTube Data API, with a per-channel bookmark.** No RSS, no gap check.
  Read the uploads playlist (`UU` + channel id without `UC`) newest first, 50 per page, and stop once
  a page goes back past the newest stored video minus about 6 hours. Skip stored ids; get durations
  with `videos.list` for new ones. Shorts come from the `UUSH…` playlist, stored with `is_short = 1`
  and never listed. A channel with no stored videos reads back `BACKFILL_DAYS`.
  `YOUTUBE_API_KEY` becomes required (about 800 of the default 10,000 quota units a day).
- **Separate processes**, all subcommands of one binary:
  - `serve`: web server; read-only except for the admin endpoints; no background jobs.
  - `refresh`: fetch and classify; started by a timer.
  - `segment`: the show splitter. Runs on a home machine, because YouTube blocks yt-dlp from
    data-centre IPs. In remote mode it gets pending shows from the server and sends parts back over HTTP.
- **yt-dlp stays a separate program**, run with `os/exec`
  (`--skip-download --write-auto-subs --sub-langs bg --sub-format json3`).
- **Push (WebSub) comes later** and only triggers work; API polling stays the source of truth.

## Problems in the Python version that the rewrite fixes

1. False "gap" on BNT: `include` filters videos before they are stored, but the gap check compares
   the unfiltered feed with the newest stored video, so most refreshes call the API for nothing.
2. Show splitting never runs without `YOUTUBE_API_KEY` (RSS gives no durations).
3. `refresh` and `segment` crash without a Claude key.
4. The refresh lock works only inside one process.
5. `db.connect()` runs the schema and migration on every call; one connection per video write.
6. `reclassify` leaves show segments as they were; `_known_topics` ignores segment tags.
7. The refresh status lives in the web process's memory.
8. No tests.

## Porting notes

- **Unicode in regular expressions.** Go's `\w`, `\s`, `\d` and `\b` are ASCII only; Python's
  match Cyrillic. See `internal/textutil` and the stem matcher in `internal/classify/keywords.go`.
- `casefold()` → `textutil.Casefold` / `textutil.EqualFold`.
- Dates are stored as `2026-11-30T15:22:31+00:00` (UTC, seconds) and compared as text: use
  `db.FormatTime`, never `time.RFC3339` (which writes `Z`).
- `topics` and `guests` are JSON arrays with Cyrillic stored as is (no `\u` escapes). Go's
  `encoding/json` already does this, but it escapes `<`, `>` and `&` unless `SetEscapeHTML(false)`.
- `norm_topics`, `norm_show`: see `internal/classify/norm.go`.
- Splitter: the last part ends at the video duration, or start + 600 s if unknown. Parts marked
  `skip` and parts shorter than 60 s are dropped.
- Claude: `github.com/anthropics/anthropic-sdk-go`, JSON-schema output. Schemas and prompts are
  in `classifier.py` and `segmenter.py`; copy them exactly. Classification: low effort,
  `max_tokens` 16000. Splitting: medium effort, streamed, `max_tokens` 32000. Treat `stop_reason`
  `refusal` and `max_tokens` as failures; for classification fall back to the keyword rules.
- `/api/videos` computes its counts with every filter except the one being counted (`server.py`).
- A split full show is listed through its parts. Parts of one show stay in broadcast order;
  everything else is newest first.
- SQLite: `modernc.org/sqlite` (no cgo), WAL, busy timeout, schema created once at startup.

## Steps

1. **Skeleton and pure functions.** Go module, `cmd/news-app`, config, schema, `norm_topics`,
   `norm_show`, `show_hints`, keyword classifier, `parse_hms`, `transcript_text`, ISO-8601
   durations; tests against the Python output (`scripts/golden.py`).
2. **Read-only server.** `serve` with `GET /` (from `embed.FS`), `/api/meta`, `/api/videos`,
   `/api/show/{id}`, gzip, `GET /healthz`. A test compares responses with the Python server on
   the same database. Cache `/api/videos` until the data version changes.
3. **Worker.** `refresh` with API-only fetching and the bookmark, the BNT change, classification.
   A `meta` table with last refresh time, last error and a data version. A lock so two refreshes
   cannot run at once. Claude key optional (keyword rules only without it).
4. **Splitter.** `segment` against the local database, then a remote mode:
   `GET /api/admin/pending-shows` and `POST /api/admin/segments`, protected by
   `NEWS_APP_ADMIN_TOKEN`. Up to 6 attempts while subtitles are missing.
5. **Deployment.** Multi-stage Dockerfile (static binary), `compose.yaml` with Caddy, `serve` and a
   timed worker, a volume for the database, nightly `sqlite3 .backup` to S3, a systemd timer for
   the home splitter. README update.
6. **Remove the Python code** once the Go version has run alongside it with matching output.

Later: WebSub push (`/api/websub`, HMAC check, `inbox` table, renewals, polling every 6 hours as a
safety net); before opening the site to others, a privacy policy page (required by the YouTube API
terms), rate limiting, and a friendlier error text in `index.html`.

## Open questions

- Hosting provider and region (AWS Lightsail/EC2 Frankfurt or Hetzner; a plain VM with a disk).
- An always-on machine at home for the splitter, or another solution.
- Domain name.
- Whether to keep a mode without a YouTube API key (recommendation: no).
