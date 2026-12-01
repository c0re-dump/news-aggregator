# Design brief: Bulgarian news sorter ("Новини по теми")

You are redesigning the web UI of a small personal app. This brief has everything you need:
the purpose, the users, the data, the API, the current features, and the constraints.
A sample API response is in `docs/sample-api-videos.json`.

## 1. What the app does

The app collects videos from Bulgarian TV news and talk-show YouTube channels. It sorts
every video by **category**, **format**, **TV show** and **topic tags**. The user picks a
**time span** (today / week / month) and browses the videos by these filters.

### The problem it solves
Without the app, the user must open each YouTube channel, scroll through the uploads,
and look for the kind of news they want to watch now. The app solves two needs:

1. **"What do I want to listen to now?"** Show me today's videos in one category,
   for example only world news or only domestic politics, from all channels.
2. **"Show me everything about one story."** Show me every interview and report about
   one topic (for example "Благомир Коцев" or "Бюджет 2027") across all channels.

A third, newer need: **browse by TV show**, for example "Пресечна точка" (NOVA) or
"Бизнес старт" (Bloomberg TV), with that show's videos grouped by category.

### The user
One person (the owner), Bulgarian speaker. Uses it on desktop and on the phone.
Often *listens* to videos like a podcast, so long interviews and discussions matter.

## 2. Content and volume

| Item | Typical number |
|---|---|
| Channels | 11 (NOVA, Здравей България, bTV, Bulgaria ON AIR, Euronews BG, Bloomberg TV BG, Евроком, TV1, Darik Plus, Извън Ефир, BNT "Денят започва") |
| Videos per day | ~90–100 |
| Videos per week | ~550 |
| Videos per month | ~2,400 |
| TV shows | ~100 distinct names; a few with 50+ videos, many with 1–5 |
| Topic tags per video | 1–4 |

Video length ranges from 1 minute (news clip) to 2.5 hours (full morning show).
YouTube Shorts are excluded everywhere.

## 3. Data model (one video item)

Every item in the list is a video **or a segment of a long show** (see 3.1).

| Field | Type | Example | Notes |
|---|---|---|---|
| `id` | string | `"ZMzw3aJcFYk"` | YouTube video ID |
| `title` | string | `"Пресечна точка \| 20 ноем. 2026"` | Bulgarian, can be long or ALL CAPS |
| `description` | string | | YouTube description; for segments: a short summary |
| `channel_id`, `channel_name` | string | `"NOVA"` | |
| `show` | string | `"Пресечна точка"` | TV show; `""` when unknown (common for bTV) |
| `published_at` | ISO 8601 UTC | `"2026-11-30T15:22:31+00:00"` | |
| `thumbnail` | URL | | 16:9 YouTube thumbnail |
| `duration_s` | int or null | `1520` | |
| `category` | key | `"domestic_politics"` | label from `/api/meta` |
| `format` | key | `"interview"` | label from `/api/meta` |
| `topics` | string[] | `["Благомир Коцев", "Варна"]` | clickable topic tags |
| `guests` | string[] | `["Наталия Ефремова, министър"]` | only segments have guests |
| `start_s`, `end_s` | int or null | `3725`, `4410` | only for segments |
| `show_title` | string | | segments only: title of the full show video |

### 3.1 Segments of long shows
BNT uploads its 2.5-hour morning show "Денят започва" as one video. The app splits it
into 10–25 **segments** (one per interview or report), each with its own title, guests,
summary, category and topics. In the list, segments appear as normal items with a
"from 1:02:05" badge. Clicking one plays only that part, and shows the list of all
parts of that show so the user can jump between them.

### 3.2 Categories (key → Bulgarian label)

| Key | Label |
|---|---|
| `domestic_politics` | Вътрешна политика |
| `elections` | Избори |
| `local` | Местни новини |
| `world` | Световни новини |
| `economy` | Икономика и бизнес |
| `justice_crime` | Съд и криминални |
| `society` | Общество |
| `incidents` | Инциденти и бедствия |
| `tech_science` | Технологии и наука |
| `culture_lifestyle` | Култура и лайфстайл |
| `sport` | Спорт |
| `other` | Друго |

### 3.3 Formats

| Key | Label |
|---|---|
| `interview` | Интервю / гост в студио |
| `report` | Репортаж / новина |
| `panel` | Дискусия / коментар |
| `full_show` | Цяло предаване / емисия |

## 4. API (the UI talks only to these)

The backend is FastAPI on `http://127.0.0.1:8000`. Do not change the API shape
without saying so; the backend can be extended if a design needs more data.

### `GET /api/meta`
```json
{
  "categories": {"domestic_politics": "Вътрешна политика", "...": "..."},
  "formats": {"interview": "Интервю / гост в студио", "...": "..."},
  "channels": [{"id": "UCKe2NUqtkmsbnaNG63L7hCQ", "name": "NOVA", "handle": "@novatv.official"}],
  "status": {"last_refresh": "2026-12-01T10:30:00+00:00", "running": false, "last_error": null},
  "llm": true
}
```

### `GET /api/videos`
Query parameters (all optional):

| Param | Values | Default |
|---|---|---|
| `span` | `day`, `week`, `month` | `day` |
| `category` | category key | all |
| `channel` | channel ID | all |
| `show` | show name (exact) | all |
| `format` | format key | all |
| `topic` | topic tag (exact) | all |
| `q` | free text (title, description, topics, guests) | none |

Response:
```json
{
  "videos": [ /* video items, newest first, see section 3 */ ],
  "counts": {"economy": 21, "world": 7, "...": 0},
  "topics": [{"name": "Благомир Коцев", "count": 19}],
  "shows":  [{"name": "Пресечна точка", "count": 4}],
  "status": {"last_refresh": "...", "running": false, "last_error": null}
}
```
- `counts` = number of videos per category with **all other filters applied except
  category**. Use it for category tabs/chips with counts.
- `shows` = shows with counts, with all filters **except show**, so the user can switch show.
- `topics` = up to 40 most common topic tags in the current result.
- A response for `span=month` has ~2,700 items (~4 MB). Paging or virtual scrolling is
  welcome; the server can add `limit`/`offset` if needed.

### `GET /api/show/{video_id}`
All segments of one long show, in broadcast order:
```json
{"segments": [{"video_id": "...", "start_s": 0, "end_s": 610, "title": "...",
               "guests": ["..."], "summary": "...", "category": "world",
               "format": "interview", "topics": ["..."]}]}
```

### `POST /api/refresh`
Starts a fetch of new videos in the background. Returns `{"started": true}`.
Poll `status.running` in `/api/videos` or `/api/meta`.

## 5. Current UI (what exists today)

One page, `src/news_app/static/index.html` (HTML + CSS + vanilla JS, ~330 lines).

- **Sticky header**: app name; time span segmented control (Днес / Седмица / Месец);
  search box; "last refreshed" text; "Обнови" (refresh) button.
- **Filter row**: dropdowns for channel, TV show (with counts), format.
- **Category chips** with counts; "Всички" chip; disabled chips with 0.
- **Topic chips** (horizontal scroll): the most common topics; click to filter, click again to clear.
- **Results**:
  - No category/topic/search selected → sections per category (largest first),
    8 cards each, "Виж всички →" opens that category.
  - Otherwise → one flat grid.
- **Card**: thumbnail with duration badge (and "от 1:02:05" badge for segments), title,
  guests (segments), "channel · show · time ago" (show is a clickable link that filters
  by show), format tag, topic tags (clickable).
- **Player**: clicking a card opens a modal `<dialog>` with an embedded YouTube player
  (youtube-nocookie), title, meta, guests, summary, topic tags, "Отвори в YouTube ↗".
  For segments: plays only that part and lists all parts of the show to jump between.
  Ctrl/Cmd-click opens YouTube in a new tab instead.
- **State in the URL hash** (`#span=week&category=world&show=...`), so views can be bookmarked.
- Auto reload of the data every 60 seconds.
- Light and dark mode via `prefers-color-scheme`.

### Known weak points (ideas for the redesign)
- The header has many controls in a row; on the phone it takes a lot of space.
- Three dropdowns (channel, show, format) hide what is available; shows list can be ~100 items.
- Month view renders ~2,400 cards at once when a category is open.
- No "listen" mode: the user often wants audio-like playback and a queue
  (e.g. "play all interviews about this topic one after another").
- No way to mark a video as watched or to save it for later.
- No overview of "what is big today" (top stories across channels).

## 6. Constraints

- **Language**: all UI text is Bulgarian. Keep labels short.
- **Tech**: one static HTML file served by FastAPI (`GET /` returns `static/index.html`).
  No build step today. A small framework from a CDN is acceptable; a build step
  (Vite, etc.) is acceptable only if it outputs static files into `src/news_app/static/`.
- **Layout**: must work on desktop (1280px+) and phone (375px). No horizontal page scroll.
- **Themes**: light and dark.
- **Accessibility**: keyboard use, visible focus, enough contrast, `alt`/labels.
- **Privacy**: embed players from `youtube-nocookie.com`. No analytics, no external fonts
  that track (system fonts or self-hosted are fine).
- **Bookmarkable state**: keep filters in the URL.
- **Personal use**: no login, no accounts. Per-user state (watched, saved) can live in
  `localStorage`, or the backend can add an endpoint.

## 7. How to run it locally

```bash
uv run news-app serve
```
Then open http://127.0.0.1:8000. The database (`data/news.db`) already has a month of videos.
The app needs `.env` with API keys only for fetching and sorting new videos; the UI
works without them on the stored data.

## 8. What to deliver

1. A redesigned `src/news_app/static/index.html` (and any extra static files next to it).
2. A short note: what changed, and any API change the design needs from the backend.
