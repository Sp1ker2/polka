"""Collects the books into data/books.jsonl.gz: python -m books.collect"""

import gzip
import html
import json
import re
import sys
from pathlib import Path
from urllib.parse import quote

from . import wikisource
from .shelf import Work, works
from .wiki import LATIN, paragraphs, plain

DATA = Path(__file__).parents[2] / "data"
ACT = re.compile(r"ПРОЛОГ|ДІЯ [IІVХX]+|ЕПІЛОГ")
# Books for sale after the last page.
SHOP = re.compile(r"ПОЯСНЕННЯ\.?$|Досі вийшли|Замовляти|ШКІЛЬНІ ЛЄКТУРИ|Найновіші видання")
PUBLISHER = re.compile(r"Ціна |Друковано |З друкарні|Друкарня|Видання |Накладом |Обкладинка|Ілюстраці")
ORDINAL = "перша друга третя четверта п’ята шоста сьома восьма дев’ята десята одинадцята дванадцята тринадцята".split()
# Words of the publisher, not of the author.
EXTRA = re.compile(
    r"Примітк|Уваги|Передмова|Переднє слово|Вступне слово|Пояснен|Словни|Література|Літературний аналіз|Автобіографія|"
    r"Автобиографія|Від Видавництва|Споминки|Припіс|Вар.янти|Назар Стодоля|друга редакція|Том \d$|Моє слово$"
)


def _natural(name: str) -> list[tuple[int, str]]:
    """ "IX" goes before "X", "Пісня друга" after "Пісня перша"."""
    key = []
    for word in re.findall(r"\d+|[\w’']+", name):
        word = word.replace("'", "’")
        if word.isdecimal():
            key.append((int(word), ""))
        elif re.fullmatch(r"[IVXLCІХ]+", word):
            key.append((_roman(word.translate(LATIN)), ""))
        elif word in ORDINAL:
            key.append((ORDINAL.index(word) + 1, ""))
        elif word not in ("Пісня", "Частина", "Дія", "Том"):
            key.append(({"Пролог": 0, "Присвята": 0, "Епілог": 499}.get(word, 500), word))
    return key


def _roman(s: str) -> int:
    values = [{"I": 1, "V": 5, "X": 10, "L": 50, "C": 100}[c] for c in s]
    return sum(-v if v < max(values[i:]) else v for i, v in enumerate(values))


def order(contents: str, root: str, pages: list[str]) -> list[str]:
    """Numbers never lie, and names stand as in the contents of the book."""
    if not any(n == 500 for p in pages for n, _ in _natural(p.removeprefix(root))):
        return sorted(pages, key=lambda p: _natural(p.removeprefix(root)))
    wanted = set(pages)
    links = [html.unescape(x) for x in re.findall(r'title="([^"]+)"', contents)]
    out = [x for x in dict.fromkeys(links) if x in wanted]
    return out + sorted(wanted - set(out))


def chosen(work: Work) -> list[str]:
    """Names of the pages of a book, in the right order."""
    if work.only:
        return [f"{work.page}/{name}" for name in work.only]
    under = [p for p in wikisource.pages(work.page) if p.startswith(work.page + "/")]
    under = [p for p in under if not EXTRA.search(p[len(work.page) + 1 :])]
    if work.id == "kobzar":  # these two are books of their own
        under = [p for p in under if not re.search("/(Гайдамаки|Катерина)(/|$)", p)]
    # A page above other pages is only their contents.
    under = [p for p in under if not any(o.startswith(p + "/") for o in under)]
    contents = wikisource.page(work.page) or ""
    for volume in ("Том 1", "Том 2"):
        contents += wikisource.page(f"{work.page}/{volume}") or "" if work.id == "kobzar" else ""
    return order(contents, work.page, under) or [work.page]


def _letters(text: str) -> str:
    return re.sub(r"[\W\d_]+", "", text).lower().replace("ґ", "г")


def body(text: list[str], *titles: str) -> list[str]:
    """Without the cover: names of the book and the chapter, the publisher, the genre."""
    names = {_letters(t) for t in titles}
    start = 0
    for i, p in enumerate(text[:14]):
        letters = re.sub(r"[\W\d_]+", "", p)
        date = re.search(r"\d", p) and re.fullmatch("[IVXІХ]*", letters)
        capitals = not date and sum(c.isupper() for c in letters) > 0.8 * len(letters)
        cover = _letters(p) in names or (len(p) < 160 and (capitals or PUBLISHER.match(p)))
        genre = re.fullmatch(r"\(?(Драматична поема|Драма-феєрія|Оповідання|Повість|Роман|Казка)\.?\)?", p)
        if cover or genre:
            start = i + 1
        elif len(p) > 300:  # the text itself has begun
            break
    return text[start:]


def chapter_title(name: str) -> str:
    """ "1/IV" is "Частина 1. Розділ IV"."""
    parts = [plain(p) for p in name.split("/")]
    parts = [p for p in parts if not re.fullmatch(r"Том \d", p)]
    if re.fullmatch(r"[IVXLC]+|\d+", parts[-1].translate(LATIN)):
        parts = [f"Частина {p}" if re.fullmatch(r"\d+", p) else p for p in parts[:-1]] + [f"Розділ {parts[-1]}"]
    title = ". ".join(parts).strip("()")
    title = title[0].upper() + title[1:]
    return re.sub("^И", "І", title)  # "Иван" of the old books


def read(work: Work) -> dict:
    chapters: list[dict] = []
    names = chosen(work)
    wikisource.fetch(names)
    for name in names:
        source = wikisource.page(name)
        if source is None:
            print("   немає сторінки:", name)
            continue
        found = paragraphs(source)
        whole = names == [work.page]
        title = work.title if whole else chapter_title(name[len(work.page) + 1 :])
        numbers = [p[1] for p in found if not isinstance(p, str) and (p[0] < 9 or re.fullmatch("[IVXLC]+", p[1]))]
        cut = whole and len(numbers) > 1 and numbers[0] == "I"
        acts = whole and not cut and sum(isinstance(p, str) and ACT.fullmatch(p) is not None for p in found) > 1
        chapter = {"title": title, "paragraphs": []}
        chapters.append(chapter)
        for p in found:
            if isinstance(p, str) and SHOP.match(p) and chapter["paragraphs"]:
                break
            if acts and isinstance(p, str) and ACT.fullmatch(p):
                word, *number = p.split()
                chapter = {"title": " ".join([word.capitalize(), *number]).translate(LATIN), "paragraphs": []}
                chapters.append(chapter)
            elif isinstance(p, str):
                chapter["paragraphs"].append(p)
            elif re.match("Примітк|Див. також|Джерел|Посилан", p[1]):
                break
            elif cut and p[1] in numbers:
                chapter = {"title": f"Розділ {p[1]}", "paragraphs": []}
                chapters.append(chapter)
    for c in chapters:
        c["paragraphs"] = body(c["paragraphs"], work.title, c["title"], c["title"].split(". ")[-1])
        # What stands before the first chapter is the cover and the list of people.
        small = len(" ".join(c["paragraphs"]).split()) < 60
        if whole and len(chapters) > 1 and small and (c is chapters[0] or not cut):
            c["paragraphs"] = []
    page = quote(work.page.replace(" ", "_"), safe="/(),")
    return {
        "id": work.id, "title": work.title, "author": work.author, "year": work.year, "kind": work.kind,
        "source": "https://uk.wikisource.org/wiki/" + page,
        "chapters": [c for c in chapters if c["paragraphs"]],
    }  # fmt: skip


def main() -> None:
    out = []
    for work in works():
        book = read(work)
        words = sum(len(re.findall(r"\w+", p)) for c in book["chapters"] for p in c["paragraphs"])
        print(f"{work.title}: {len(book['chapters'])} розділів, {words} слів", flush=True)
        if words:
            out.append(book)
    DATA.mkdir(exist_ok=True)
    # mtime=0: the same books make the same file.
    with open(DATA / "books.jsonl.gz", "wb") as raw, gzip.GzipFile(fileobj=raw, mode="wb", mtime=0) as file:
        for book in out:
            file.write((json.dumps(book, ensure_ascii=False) + "\n").encode())
    print(len(out), "книг", file=sys.stderr)


if __name__ == "__main__":
    main()
