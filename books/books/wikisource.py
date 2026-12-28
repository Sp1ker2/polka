"""Takes pages from Wikisource, politely: one request at a time, and never twice."""

import hashlib
import json
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

API = "https://ru.wikisource.org/w/api.php"
CACHE = Path(__file__).parents[2] / "cache"


def _kept(name: str) -> Path:
    return CACHE / (hashlib.sha256(name.encode()).hexdigest()[:24] + ".json")


def _keep(name: str, value: object) -> None:
    CACHE.mkdir(exist_ok=True)
    _kept(name).write_text(json.dumps(value, ensure_ascii=False))


def _ask(**params: str | int) -> dict:
    query = urllib.parse.urlencode(params | {"format": "json", "formatversion": 2, "maxlag": 5})
    request = urllib.request.Request(API, query.encode(), {"User-Agent": "polka-corpus-builder/1.0"})
    for attempt in range(8):
        time.sleep(1)
        try:
            with urllib.request.urlopen(request, timeout=60) as response:
                answer = json.load(response)
            if "error" not in answer:
                return answer
            if answer["error"]["code"] != "maxlag":
                raise RuntimeError(answer["error"])
            wait = 5
        except urllib.error.HTTPError as error:
            if error.code not in (429, 503):
                raise
            wait = int(error.headers.get("Retry-After") or 5 * 2**attempt)
        time.sleep(wait + 1)
    raise RuntimeError("Wikisource is busy, try later")


def pages(prefix: str) -> list[str]:
    """Names of all the pages that begin like this."""
    if _kept("list " + prefix).exists():
        return json.loads(_kept("list " + prefix).read_text())
    answer = _ask(action="query", list="allpages", apprefix=prefix, apfilterredir="nonredirects", aplimit=500)
    out = [p["title"] for p in answer["query"]["allpages"]]
    _keep("list " + prefix, out)
    return out


def texts(titles: list[str]) -> dict[str, str]:
    """Source texts of pages, fifty pages in a request. A page that does not exist is left out."""
    new = [t for t in titles if not _kept(t).exists()]
    for start in range(0, len(new), 50):
        some = new[start : start + 50]
        found: dict[str, str] = {}
        renamed: dict[str, str] = {}
        more: dict = {}
        while True:
            part = "|".join(some)
            answer = _ask(
                action="query", prop="revisions", rvprop="content", rvslots="main", redirects=1, titles=part, **more
            )
            query = answer["query"]
            for r in query.get("normalized", []) + query.get("redirects", []):
                renamed[r["from"]] = r["to"]
            for page in query["pages"]:
                if "revisions" in page:
                    found[page["title"]] = page["revisions"][0]["slots"]["main"]["content"]
            more = answer.get("continue", {})
            if not more:
                break
        for title in some:
            to = title
            while to in renamed:
                to = renamed.pop(to)
            _keep(title, found.get(to))
    all = {t: json.loads(_kept(t).read_text()) for t in titles}
    return {t: text for t, text in all.items() if text is not None}


def text(title: str) -> str | None:
    return texts([title]).get(title)
