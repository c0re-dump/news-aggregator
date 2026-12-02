import hmac
import logging
import threading
from collections import Counter
from contextlib import asynccontextmanager
from pathlib import Path

from fastapi import FastAPI, Header, HTTPException
from fastapi.middleware.gzip import GZipMiddleware
from fastapi.responses import FileResponse

from . import classifier, db, fetcher, segmenter
from .config import ADMIN_TOKEN, CATEGORIES, FORMATS, REFRESH_MINUTES, load_channels

log = logging.getLogger(__name__)
STATIC = Path(__file__).parent / "static"
_lock = threading.Lock()
_stop = threading.Event()
status = {"last_refresh": None, "running": False, "last_error": None}


def run_update(backfill: bool = False) -> None:
    if not _lock.acquire(blocking=False):
        return  # an update is already running
    status["running"] = True
    try:
        new = fetcher.refresh(backfill=backfill)
        done = classifier.classify_pending()
        segs = segmenter.segment_pending() if classifier.claude_available() else 0
        log.info("update: %d new videos, %d classified, %d show segments", new, done, segs)
        status["last_error"] = None
    except Exception as e:
        log.exception("update failed")
        status["last_error"] = str(e)
    finally:
        status["last_refresh"] = db.now_iso()
        status["running"] = False
        _lock.release()


def _loop() -> None:
    while not _stop.is_set():
        run_update()
        _stop.wait(REFRESH_MINUTES * 60)


@asynccontextmanager
async def lifespan(app: FastAPI):
    threading.Thread(target=_loop, daemon=True, name="updater").start()
    yield
    _stop.set()


app = FastAPI(title="Bulgarian news sorter", lifespan=lifespan)
# The month list is ~4 MB of JSON; compressed it is a small fraction of that.
app.add_middleware(GZipMiddleware, minimum_size=1024)


@app.get("/")
def index():
    return FileResponse(STATIC / "index.html")


@app.get("/api/meta")
def meta():
    return {
        "categories": {k: v[0] for k, v in CATEGORIES.items()},
        "formats": FORMATS,
        "channels": [{"id": c.id, "name": c.name, "handle": c.handle} for c in load_channels()],
        "status": status,
        "llm": classifier.claude_available(),
    }


@app.get("/api/videos")
def videos(span: str = "day", category: str | None = None, channel: str | None = None,
           topic: str | None = None, q: str | None = None,
           format: str | None = None, show: str | None = None):
    # Counts and topic list use every filter except the category itself,
    # so the category chips show how many videos each tab would contain.
    every = db.query_videos(span, None, None, topic, q)
    if format:
        every = [v for v in every if v["format"] == format]
    # Channel counts use every filter except the channel itself,
    # so the user can switch to another channel.
    channels = Counter(v["channel_id"] for v in every
                       if (not show or v["show"] == show) and (not category or v["category"] == category))
    base = [v for v in every if not channel or v["channel_id"] == channel]
    # The show list ignores the show filter, so the user can switch to another show.
    shows = Counter(v["show"] for v in base if v["show"])
    if show:
        base = [v for v in base if v["show"] == show]
    counts = Counter(v["category"] or "pending" for v in base)
    rows = [v for v in base if not category or v["category"] == category]
    topics = Counter(t for v in rows for t in v["topics"])
    return {
        "videos": rows,
        "counts": counts,
        "channels": channels,
        "topics": [{"name": t, "count": n} for t, n in topics.most_common(40) if n > 1 or len(topics) < 15],
        "shows": [{"name": s, "count": n} for s, n in sorted(shows.items(), key=lambda x: (-x[1], x[0]))],
        "status": status,
    }


@app.get("/api/show/{video_id}")
def show(video_id: str):
    return {"segments": db.show_segments(video_id)}


@app.post("/api/refresh")
def refresh(authorization: str = Header(default="")):
    """Manual refresh for the owner only: needs `Authorization: Bearer <NEWS_APP_ADMIN_TOKEN>`.
    The background updater already refreshes every REFRESH_MINUTES."""
    if not ADMIN_TOKEN:
        raise HTTPException(404, "manual refresh is turned off (set NEWS_APP_ADMIN_TOKEN)")
    if not hmac.compare_digest(authorization.encode(), f"Bearer {ADMIN_TOKEN}".encode()):
        raise HTTPException(401, "missing or wrong token", headers={"WWW-Authenticate": "Bearer"})
    if status["running"]:
        return {"started": False, "reason": "an update is already running"}
    threading.Thread(target=run_update, daemon=True).start()
    return {"started": True}
