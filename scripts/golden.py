"""Write golden test data for the Go port from the Python functions.

The Go tests (internal/*/golden_test.go) read the files this script writes and
check that the Go functions give exactly the Python outputs.

    uv run python scripts/golden.py              # sample data + edge cases
    uv run python scripts/golden.py --db data/news.db   # also every row of a real database

With --db the files get large and contain your stored videos; check the
result with `go test ./...` and decide whether to commit it.
This script goes away with the Python code (step 6 of docs/go-rewrite.md).
"""

import argparse
import json
import sqlite3
from pathlib import Path

from news_app import classifier, db, fetcher, segmenter

ROOT = Path(__file__).resolve().parents[1]
SAMPLE = ROOT / "docs" / "sample-api-videos.json"

# ---------------------------------------------------------------- inputs

EDGE_TITLES = [
    "ЕС и НАТО обсъдиха Украйна", "Песен за ЕС.", "Еврото поскъпна", "евро", "Еврозоната и еврото",
    "Вот на недоверие", "Вотум на недоверие", "Вота на младите", "Газ, ток и вода", "Газа и газ",
    "AI и роботите", "ai_bot за ai.", "Кой е гост тази сутрин", "Интервю с министъра",
    "Иван Иванов: Бюджетът е реалистичен | „120 минути“", "Новините на NOVA | 20 ноем. 2026",
    "Емисия | 3 декември 2026", "Тема | 3 дек. 2026", "#Бюджет2027 #евро #ЕС #газ #ток", "#",
    "Наводнения във Варна и Бургас; пожар в Пловдив", "Протест на учители пред парламента",
    "ЦСКА - Левски 1:1", "Изкуствен интелект в училище", "Зад кулисите на филма", "",
    "ЕС\nЕС", "ЕС_", "ЕС1", "Евроком-Еврото", "Straße Gaza ES", "ß ẞ ς ΣΑΣ",
]

EDGE_SHOWS = [
    "„Пресечна точка“ | 20 ноем. 2026", "Пресечна точка - 1.12.2026", "Тема, 20 ноември 2026 г.",
    "„Събуди се...“", "събуди се...", "primetime", "btv новините", "BTV Времето", "bTV Новините",
    "  ", "", "\"\"", "«На фокус»", "120 минути", "на фокус | 3 дек. 2026", "the show\n",
    "Шоу 1 2 2026", "Шоу – 01/12/2026", "Шоу 1. ноем. 2026 и още", "Шоу | 20 ноем. 2026\n",
    "Шоу | 20 ноем. 2026\nвтори ред", "Шоу, 3 декември 2026", "ßhow", "éclair", "Ново шоу",
    "извън ефир с мария цънцарова", "' Новините обяснени '",
]

EDGE_TOPICS = [
    [" бюджет 2027 ", "#Бюджет 2027", "бюджет 2027"],
    ["# бюджет"], ["##еврото"], ["", "  ", "#"], ["a", "b", "c", "d", "e", "f"],
    ["ЕС", "ес", "Ес"], ["ß", "SS"], ["éclair", "Éclair"], ["Благомир Коцев", "благомир коцев"],
    [], ["\tВарна\n"],
]

EDGE_DESCRIPTIONS = [
    "#събудисе #novaofficial #NOVA #btv #Новините #актуалнитеми",
    "Гледайте „Пресечна точка“ всяка вечер. «На фокус» и \"120 минути\".",
    "Facebook: https://fb.com/show\nInstagram:   insta_show\nTikTok:\n@tiktok",
    "„ab“ „abc“ „" + "x" * 41 + "“ „ок\nне“",
    "#a #a #b „a“", " ".join(f"#тег{i}" for i in range(20)),
    "", "#тег-с-тире #тег_с_подчертаване #ЕС2026",
]

HMS_INPUTS = ["0:12:34", "12:34", "34", "1:2:3:4", " 0:01:02 ", "", "a:b", "+1:00", "1:60:00",
              "0:00:00", "2:31:05", "1::2", " 7 : 08 : 09 "]

DURATIONS = ["PT1H2M3S", "PT45S", "P1DT2H", "P0D", "P", "PT", "", "P1W", "PT1.5S", "P1M",
             "PT10M", "PT2H31M5S", "PT36H", "1H", "pt1h"]


def caption_cases() -> list[dict]:
    def ev(ms, *texts):
        return {"tStartMs": ms, "segs": [{"utf8": t} for t in texts]}

    events = [
        ev(0, "Добро ", "утро"), ev(1500, "\n"), ev(2999, "това е\n„Денят започва“"),
        ev(9000, "  "), ev(14000, "първа", " тема"), ev(15000, "втора"), ev(16999, "трета"),
        ev(31000, "четвърта"), ev(47000, "пета"), ev(3600_000, "след час"), ev(3601_500, "край"),
    ]
    return [{"events": events, "every": e} for e in (15, 5, 1000)] + [{"events": [], "every": 15}]


# ---------------------------------------------------------------- outputs

def keyword_row(v: dict) -> dict:
    return {"id": v["id"], "title": v["title"], "description": v.get("description") or "",
            "duration_s": v.get("duration_s")}


def main() -> None:
    p = argparse.ArgumentParser()
    p.add_argument("--db", help="also use every row of this database")
    args = p.parse_args()

    sample = json.loads(SAMPLE.read_text())
    videos = [v for v in sample["GET /api/videos?span=month (trimmed)"]["videos"]]
    segments = sample["GET /api/show/{video_id}"]["segments"]

    rows = [keyword_row(v) for v in videos]
    rows += [{"id": f"seg{i}", "title": s["title"], "description": s["summary"], "duration_s": None}
             for i, s in enumerate(segments)]
    rows += [{"id": f"edge{i}", "title": t, "description": t, "duration_s": d}
             for i, t in enumerate(EDGE_TITLES) for d in [None]]
    rows += [{"id": "long", "title": "Нещо", "description": "", "duration_s": 3001},
             {"id": "exact", "title": "Нещо", "description": "", "duration_s": 3000},
             {"id": "zero", "title": "Нещо", "description": "", "duration_s": 0},
             {"id": "longdesc", "title": "x", "description": "я" * 299 + " съд " + "съд " * 50,
              "duration_s": None}]
    shows = [v["show"] for v in videos] + [v["title"] for v in videos] + EDGE_SHOWS
    topics = [v["topics"] for v in videos] + [s["topics"] for s in segments] + EDGE_TOPICS
    descriptions = [v["description"] for v in videos] + EDGE_DESCRIPTIONS

    if args.db:
        conn = sqlite3.connect(args.db)
        conn.row_factory = sqlite3.Row
        for r in conn.execute("SELECT * FROM videos WHERE is_short = 0"):
            rows.append(keyword_row(dict(r)))
            shows += [r["title"]] + ([r["show"]] if r["show"] else [])
            topics.append(json.loads(r["topics"]))
            descriptions.append(r["description"])
        for r in conn.execute("SELECT title, summary, topics FROM segments"):
            rows.append({"id": "seg", "title": r["title"], "description": r["summary"], "duration_s": None})
            topics.append(json.loads(r["topics"]))

    write("internal/classify/testdata/golden.json", {
        "norm_topics": [{"in": t, "out": db.norm_topics(t)} for t in topics],
        "norm_show": [{"in": s, "out": db.norm_show(s)} for s in dict.fromkeys(shows)],
        "show_hints": [{"in": d, "out": classifier.show_hints(d)} for d in dict.fromkeys(descriptions)],
        "keywords": [{"in": r, "out": classifier.classify_with_keywords(r)} for r in rows],
    })

    def hms_out(t):
        try:
            return segmenter.parse_hms(t)
        except ValueError:
            return None

    write("internal/segment/testdata/golden.json", {
        "parse_hms": [{"in": t, "out": hms_out(t)} for t in HMS_INPUTS],
        "hms": [{"in": s, "out": segmenter.hms(s)} for s in (0, 5, 59, 60, 3599, 3600, 3725, 9065, 36000)],
        "transcript": [{**c, "out": segmenter.transcript_text(
            [e for e in c["events"] if e.get("segs")], c["every"])} for c in caption_cases()],
    })
    write("internal/youtube/testdata/golden.json", {
        "duration": [{"in": d, "out": fetcher._iso_duration(d)} for d in DURATIONS],
    })


def write(rel: str, data: dict) -> None:
    path = ROOT / rel
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(data, ensure_ascii=False, indent=1) + "\n")
    print(f"{rel}: " + ", ".join(f"{k} {len(v)}" for k, v in data.items()))


if __name__ == "__main__":
    main()
