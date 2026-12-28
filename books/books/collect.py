"""Collects the books into data/books.jsonl.gz: python -m books.collect"""

import gzip
import json
import re
import sys
from pathlib import Path
from urllib.parse import quote

from . import wikisource
from .shelf import Work, works
from .wiki import paragraphs

DATA = Path(__file__).parents[2] / "data"
ORDINAL = "первая вторая третья четвёртая пятая шестая седьмая восьмая девятая десятая".split()
ORDINAL += "одиннадцатая двенадцатая тринадцатая четырнадцатая пятнадцатая шестнадцатая семнадцатая".split()
ORDINAL += "восемнадцатая девятнадцатая двадцатая".split()


def order(main: str, root: str, pages: list[str]) -> list[str]:
    """Pages in the order of the links in the contents."""
    links = [x.strip() for x in re.findall(r"\[\[([^\[\]|#]+)", main)]
    base = root.split("/")[0]
    full = [root + x.rstrip("/") if x.startswith("/") else x.replace("{{PAGENAME}}", root) for x in links]
    full = [x.replace("_", " ") for x in full if x.startswith(base)]
    wanted = set(pages)
    out = [p for p in dict.fromkeys(full) if p in wanted]
    # Bare "I" and "II" next to "Глава 1" are an introduction.
    bare = {p for p in pages if re.search(r"/[IVX]+$", p)}
    natural = sorted(pages, key=lambda p: (p not in bare, _natural(p)))
    # Numbers never lie, but names of the chapters stand only in the contents.
    named = any(word == 500 for p in pages for word, _ in _natural(p.removeprefix(root)))
    if not named or len(out) < 0.8 * len(pages):
        return natural
    return out + [p for p in natural if p not in out]


def _natural(page: str) -> list[tuple[int, str]]:
    """ "Глава IX" goes before "Глава X", "Действие второе" after "Действие первое"."""
    key = []
    for word in re.findall(r"\d+|\w+", page):
        ordinal = next((i for i, o in enumerate(ORDINAL, 1) if word.lower()[:-2] == o[:-2]), 0)
        if word.isdecimal():
            key.append((int(word), ""))
        elif re.fullmatch(r"[IVXLC]+", word):
            key.append((_roman(word), ""))
        elif word in ("Глава", "Часть", "Том", "Книга", "Действие", "Запись", "ая", "я"):
            continue
        elif ordinal:
            key.append((ordinal, ""))
        else:
            key.append(({"Предисловие": 0, "Посвящение": 0, "Действующие": 0, "Эпилог": 499}.get(word, 500), word))
    return key


def _roman(s: str) -> int:
    values = [{"I": 1, "V": 5, "X": 10, "L": 50, "C": 100}[c] for c in s]
    return sum(-v if v < max(values[i:]) else v for i, v in enumerate(values))


def pasted(source: str) -> str:
    """Puts pages of a scanned book in place of <pages index="…" from=1 to=9 exclude=3,4/>."""

    def pages(m: re.Match[str]) -> str:
        found = {k: v.strip('"') for k, v in re.findall(r"(\w+)\s*=\s*(\"[^\"]*\"|[^\s/>]+)", m[0])}
        without = found.get("exclude", "").split(",")
        numbers = [n for n in range(int(found["from"]), int(found["to"]) + 1) if str(n) not in without]
        names = [f"Страница:{found['index']}/{n}" for n in numbers]
        texts = wikisource.texts(names)
        out = ""
        for name in names:
            text = re.sub(r"<noinclude>.*?</noinclude>", "", texts.get(name, ""), flags=re.S).strip("\n")
            # A word can be cut by the end of a page.
            out = out[:-1] + text if re.search(r"\w-$", out) else f"{out}\n{text}"
        # The notes here are translations from French: they are read with the text.
        return re.sub(r"<ref[^>/]*>(.*?)</ref>", r" [\1]", out, flags=re.S)

    return re.sub(r"<pages\b[^>]*>", pages, source)


def wanted(work: Work) -> list[str]:
    """Names of the pages of a book, without other editions."""
    if work.parts:
        names = [p.partition("@")[2] for p in work.parts]
        # A page can be a list of editions, then we need one in the modern spelling.
        for i, (name, text) in enumerate(zip(names, map(wikisource.text, names), strict=True)):
            if text is not None and "редакци" in text.lower() and "<poem" not in text:
                modern = [p for p in wikisource.pages(name) if p.endswith("(СО)")]
                names[i] = modern[-1] if modern else name
        return names
    extra = re.compile(work.skip + r"|\((?:ДО|СО|ВТ)|\d{4}")
    size = len(work.page)
    under = [p for p in wikisource.pages(work.page) if p.startswith(work.page + "/")]
    return [work.page, *(p for p in under if not extra.search(p[size:]))]


def read(work: Work, sources: dict[str, str]) -> dict:
    chapters: list[dict] = []
    if work.parts:
        names = list(sources)
        titles = dict(zip(wanted(work), (p.partition("@")[0] for p in work.parts), strict=True))
        for missing in set(titles) - set(names):
            print("   нет страницы:", missing)
    else:
        under = [p for p in sources if p != work.page]
        names = order(sources[work.page], work.page, under) or [work.page]
    for name in names:
        title = titles[name] if work.parts else name[len(work.page) + 1 :].replace("/", ". ")
        source = pasted(sources[name])
        whole = len(names) == 1 and not work.parts or "<pages" in sources[name]  # cut it by the headings
        if work.kind == "Комедия в стихах" and whole:
            source = re.sub(
                r"^\W*(ДЕЙСТВИЕ [IVX]+)\W*$", r"</poem>\n==\1==\n<poem>", f"<poem>{source}</poem>", flags=re.M
            )
        chapter = {"title": title or work.title, "paragraphs": []}
        # A page of a volume with nothing but a list of its chapters.
        if not any(n.startswith(name + "/") for n in names) or len(source) > 3000:
            chapters.append(chapter)
        above = {0: title}
        for p in paragraphs(source):
            if isinstance(p, str):
                chapter["paragraphs"].append(p)
            elif whole:
                level, heading = p[0], p[1].replace("\n", " ")
                if re.match("Примечани|См. также|Источник|Комментари|Ссылки", heading):
                    break
                heading = re.sub(r"\b(?![IVXLC]+\b)[А-ЯЁ]{2,}", lambda m: m[0].lower(), heading)
                heading = heading[0].upper() + heading[1:]
                above = {k: v for k, v in above.items() if k < level} | {level: heading}
                chapter = {"title": ". ".join(v for v in above.values() if v), "paragraphs": []}
                chapters.append(chapter)
    chapters = [c for c in chapters if c["paragraphs"]]
    mixed = any(c["title"].startswith("Глава 1") for c in chapters)
    for c in chapters:
        c["title"] = re.sub(r"(?<=[а-я])(?=\d+$)", ", ", c["title"])
        if re.fullmatch(r"[IVXLC]+|\d+", c["title"]):
            c["title"] = ("Вступление. " if mixed and c["title"][0] in "IVX" else "Глава ") + c["title"]
    page = quote((work.page or names[0]).replace(" ", "_"), safe="/()")
    return {
        "id": work.id, "title": work.title, "author": work.author, "year": work.year, "kind": work.kind,
        "source": "https://ru.wikisource.org/wiki/" + page,
        "chapters": chapters,
    }  # fmt: skip


def main() -> None:
    out = []
    for work in works():
        book = read(work, wikisource.texts(wanted(work)))
        words = sum(len(re.findall(r"\w+", p)) for c in book["chapters"] for p in c["paragraphs"])
        print(f"{work.title}: {len(book['chapters'])} глав, {words} слов", flush=True)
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
