"""Takes pages from Wikisource, politely: one request at a time, and never twice."""

import hashlib
import json
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

API = "https://uk.wikisource.org/w/api.php"
CACHE = Path(__file__).parents[2] / "cache"


class Missing(Exception):
    pass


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
            if answer["error"]["code"] == "missingtitle":
                raise Missing
            if answer["error"]["code"] != "maxlag":
                raise RuntimeError(answer["error"])
            wait = 5
        except urllib.error.HTTPError as error:
            if error.code not in (429, 503):
                raise
            wait = int(error.headers.get("Retry-After") or 5 * 2**attempt)
        except (TimeoutError, urllib.error.URLError, ConnectionError):
            wait = 5 * 2**attempt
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


def page(title: str) -> str | None:
    """A page as a reader sees it, or None if there is no such page."""
    name = "page " + title
    if not _kept(name).exists():
        try:
            found = _ask(action="parse", page=title, prop="text", redirects=1, disablelimitreport=1)["parse"]["text"]
        except Missing:
            found = None
        _keep(name, found)
    return json.loads(_kept(name).read_text())


CUT = '<div id="next-page"></div>'


def fetch(titles: list[str], together: int = 8) -> None:
    """Many pages in few requests, as the rules of Wikisource ask. Then page() finds them kept."""
    wanted = [t for t in titles if not _kept("page " + t).exists()]
    for i in range(0, len(wanted), together):
        part = wanted[i : i + together]
        text = f"\n\n{CUT}\n\n".join("{{:" + t + "}}" for t in part)
        source = _ask(action="parse", text=text, prop="text", contentmodel="wikitext", disablelimitreport=1)
        found = source["parse"]["text"].split(CUT)
        if len(found) != len(part):
            continue  # page() asks for them one by one
        for title, html in zip(part, found, strict=True):
            missing = len(html) < 600 and "redlink=1" in html
            _keep("page " + title, None if missing else html)
