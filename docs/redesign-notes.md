# UI redesign notes (v3: "one list, one player")

v3 keeps the v2 colours: the warm paper background, the serif titles, the burnt-orange accent, the category colours and the dark player. The layout is new. All v2 functions are kept.

It is still one static file (`src/news_app/static/index.html`) with vanilla JS. It has no build step and loads no external fonts or scripts. Embeds come from `youtube-nocookie.com` only. Old bookmarks work, because the hash keys did not change.

## What changed from v2

| v2 | v3 |
|---|---|
| Left rail with pages, categories, formats, channels | Page tabs in the header (bottom tabs on the phone) and one category chip row |
| Format, length, channel and "hide watched" in the rail | One "Филтри" menu. Active filters show as orange pills you can remove |
| Time span as a segmented control | A small "Днес / Седмица / Месец" menu |
| Card grid (overview), rows (topic), small cards (shows) | The same row on every page |
| Each part of a long show is a separate item | A long show is one row with its parts inside (time code, category dot, format). "Пусни всички", "Само интервютата", "+ В опашката" |
| Big story cards | 5 compact ranked rows and a "Брифинг" button |
| Category sections with 8 cards each | One continuous list, grouped by part of day (Днес) or by day (Седмица, Месец) |
| Popover video (520 px) | Mini bar ⇄ large watch view (see below) |
| Shows list sorted by count, small shows hidden | All shows, grouped by channel, favourites first, with a search box |
| Topic page: hour chart and per-channel bars | 11 channel cells with counts. Click a cell to filter by that channel |

## New functions
- **Search suggestions.** Typing suggests topics, shows, channels and guests. Enter still searches the text everywhere.
- **New since your last visit.** An orange dot marks rows that are newer than your last visit. The group headers show the count. The time is saved when you leave the page (`nt:seen`).
- **Briefing.** Queues the best unwatched interview (up to 40 min) from each big story.
- **Continue with the same topic.** When the queue ends, the player can add the next unwatched video on the same topic (`nt:continue`, on by default).
- **Keyboard.** `/` search · `j`/`k` move through rows · `Enter` play · `q` add to queue · `Space` pause · `f` large player · `Esc` close.
- **Touch.** Swipe a row left to add it to the queue. Swipe right to mark it as watched. "⋯" shows the row actions.

## Player
- **Click a video:** it plays in the mini bar. **Double-click** or press `f`: it opens the large view. **Ctrl/Cmd-click:** opens YouTube.
- **Desktop large view:** a dark band under the header with a large video, the title, guests, summary and topics. The parts and the queue are on the right. Scroll down and the video moves into the mini bar. Scroll back up and it moves back.
- **Phone:** the mini bar sits above the bottom tabs. The large view is the full-screen listen sheet.
- **Back button:** closes the large view or the sheet first. Navigation to another page also closes it.
- There is only one `<iframe>`. The page moves it over a slot with CSS (`placeVideo()`) and never moves it in the DOM, because a moved iframe reloads the video.

## Backend change
- `GZipMiddleware` compresses API responses. The month response (~4 MB) becomes much smaller.
- I did not add `limit`/`offset`. The page computes the big stories, topics and coverage from the full list, so it needs all items. Instead, the page renders 60 rows at a time and adds more when you scroll.

## Stored in the browser (`localStorage`, `nt:*`)
Theme, saved, watched, playback progress, queue and position, followed topics, favourite shows, "hide watched", playback speed, last visit time and "continue with the same topic". All of this is per browser.

## Not verified
- Swipe gestures were not tested on a real phone. Only the phone-width layout was tested in the browser.
- Segment auto-advance at the end of a part was not tested end to end.
