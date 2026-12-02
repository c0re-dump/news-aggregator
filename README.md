# news-app

Collects videos from Bulgarian news YouTube channels and sorts them by category
(domestic politics, elections, world, local, economy, …), format (interview, report, full show)
and topic tags (people, places, stories). You pick the time span: day, week or month.

## Run

```bash
uv run news-app serve          # http://127.0.0.1:8000 — refreshes every 60 min in the background
uv run news-app refresh        # one fetch + classify pass, no web server
uv run news-app resolve @Handle   # prints a [[channel]] block for channels.toml
uv run news-app reclassify     # classify all stored videos again (e.g. after you add a Claude key)
uv run news-app segment [ID]   # split full shows into timed segments (all pending, or one video)
```

## Full shows (BNT "Денят започва")

A channel with `segment = true` in `channels.toml` is split into parts:
yt-dlp downloads YouTube's automatic Bulgarian subtitles, and Claude reads them and returns
one segment per interview or report (title, guests, start/end time, category, topics).
Segments appear in the lists like normal videos and play inside the page from start to end.
If the subtitles are not ready yet, the app tries again on the next refreshes (up to 6 times).
When YouTube changes and subtitle download fails, update yt-dlp: `uv lock --upgrade-package yt-dlp`.

## Manual refresh

The server refreshes by itself every hour. Visitors cannot start a refresh.
The owner can start one in two ways:

```bash
uv run news-app refresh        # on the server itself, for example over SSH
curl -X POST -H "Authorization: Bearer $NEWS_APP_ADMIN_TOKEN" https://your-host/api/refresh
```

Make a token with `python3 -c "import secrets; print(secrets.token_urlsafe(32))"` and put it in `.env`.

## Configuration (environment variables)

| Variable | Effect |
|---|---|
| `ANTHROPIC_API_KEY` | Claude classifies the videos and makes topic tags. Without it, simple keyword rules are used. |
| `NEWS_APP_MODEL` | Claude model. Default `claude-opus-5-5`. |
| `YOUTUBE_API_KEY` | Backfill older videos (`refresh --backfill`), get exact durations and mark Shorts. Without it, the RSS feed gives the newest 15 videos per channel. With it, a refresh after the app was off also loads the missed days. |
| `NEWS_APP_REFRESH_MINUTES` | Refresh interval. Default 60. |
| `NEWS_APP_ADMIN_TOKEN` | Secret for a manual refresh over HTTP (see below). Without it, `POST /api/refresh` is turned off. |
| `NEWS_APP_BACKFILL_DAYS` | Days of history to load with the API. Default 31. |

Put keys in a `.env` file in the project folder (one `KEY=value` per line). The file is in `.gitignore`.
Channels are in `channels.toml`. Data is in `data/news.db` (SQLite).

## Go version (in progress)

The backend is being rewritten in Go, one step at a time, next to the Python code.
The plan and the decisions behind it are in [docs/go-rewrite.md](docs/go-rewrite.md).
Until a step is finished, use the Python command for it.

```bash
go test ./...                    # tests; several compare the Go output with the Python output
go run ./cmd/news-app check      # load .env, channels.toml and data/news.db, print a summary
go build -o news-app ./cmd/news-app
```

Run it from the project folder: it looks for `.env`, `channels.toml` and `data/news.db`
relative to the working directory. (The Python version always used the project folder.)

| Folder | What is in it |
|---|---|
| `cmd/news-app` | The command line: one binary with subcommands (`check` now; `serve`, `refresh`, `segment` later) |
| `internal/config` | Settings from environment variables and `.env`; `channels.toml`; categories, formats, show aliases |
| `internal/db` | The SQLite schema (same as the Python one) and the date format |
| `internal/classify` | Topic and show-name clean-up, show hints, the keyword classifier |
| `internal/segment` | Subtitles (json3) to timed transcript |
| `internal/youtube` | YouTube Data API helpers |
| `internal/textutil` | Python-compatible string helpers (Unicode `\w`, `\s`, `strip`, `casefold`) |
| `scripts/golden.py` | Writes the Python outputs the Go tests compare against |
