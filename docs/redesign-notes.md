# UI redesign notes (v2: "paper" look)

The UI uses the visual design from the "Новини по теми — UI redesign" Design canvas: a warm paper background, a serif masthead and page titles, burnt-orange accents, a colour per category and a dark player bar. All behaviour from v1 is kept.

It is still one static file (`src/news_app/static/index.html`). It uses vanilla JS, has no build step, and loads no external fonts or scripts. Embeds come from `youtube-nocookie.com` only. **No API changes are required.**

## Pages
- **Преглед** (`#`): "Голямото днес / тази седмица / този месец" story cards, then a section per category in a 4-column card grid.
  - Each story card has a channel-coverage bar in the topic's category colour ("8 от 11 канала"), channel chips, video/interview counts and a play button.
  - The play button plays the topic's interviews and discussions when there are 3 or more; otherwise it plays everything.
- **Тема** (`#topic=…`):
  - Header: large serif title, totals and the coverage bar, plus buttons for "Пусни интервютата", "Добави всички в опашката" and "Следи темата".
  - Related topics, format chips with counts, and videos grouped by day with a time column.
  - Side panels: coverage per day (per hour in the day view), "Кой говори" (guests from segments; click one to search), and "По канали".
- **Теми** (`#view=topics`): followed topics first, then every topic with 2 or more videos. Each row has its coloured coverage bar, counts, total length and a play button.
- **Предавания** (`#view=shows&show=…`):
  - Left: a searchable list of shows, sortable by count, A–Я or channel. Favourites are pinned at the top, and shows with 1–5 videos are folded away.
  - Right: the selected show with "Пусни неизгледаните" and "В любими", and its videos grouped by category.
- **Запазени** (`#view=saved`).
- Filtering by category, channel, format, length (< 5 / 5–20 / 20+ min) or search gives a flat grid, 40 at a time with infinite scroll.

## Player
- **Desktop:** a dark bar along the bottom with a small live video and title. Controls: previous, −15 s, play/pause, +30 s, next, a seekable progress bar, speed (1×–2×), sleep timer (15/30/60 min), save and YouTube ↗.
  - "Опашка" opens a panel with the current item's details, the strip of show parts, and tabs for Части and Опашка.
  - "Видео ↗" enlarges the video to a floating 520 px window.
- **Phone:** a mini player sits above the bottom tab bar (Днес / Теми / Предавания / Запазени). Tapping it opens a full-screen dark "listen" sheet with the video (it can be hidden), title, summary, progress, the coloured strip of show parts, controls, and the Части / Опашка lists.
- When the queue ends inside a segmented show, playback continues with the next part.

## Light / dark
- The sun/moon button in the header switches the theme. The choice is saved in `localStorage` (`nt:theme`).
- Until you press it, the page follows the system setting.
- Category colours have brighter variants in dark mode.

## Stored in the browser (`localStorage`, `nt:*`)
Theme, saved videos, watched videos, playback progress (the orange bar under thumbnails), the queue and position, followed topics, favourite shows, the "hide watched" switch and playback speed. All of this is per browser, so the phone and desktop keep separate lists.

## Differences from the mockup
- The mockup's 1.25× and timer buttons, "Само интервюта" and the show-part strip are all implemented. The interviews-only choice is on the story and topic buttons rather than a toggle in the player.
- Channel chips on story cards are shortened (Bloomberg, ON AIR, Здравей, БГ …) to keep the cards compact.

## Optional backend changes (unchanged from v1)
1. `limit`/`offset` on `/api/videos`, because the month response is ~4 MB.
2. Per-channel counts in the `/api/videos` response.
3. `GET/PUT /api/library` to sync saved/watched/queue/favourites between devices.

## Not verified
Real YouTube playback could not be tested in my environment because YouTube is blocked there. This covers the progress bar, seeking, speed, the timer, and auto-advance at the end of a video or segment. Everything else was tested against the real `news.db` at 1440, 1280 and 390 px, in light and dark mode.
