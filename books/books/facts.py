"""Learns facts about the books for data/facts.json: python -m books.facts

People and the chapters where they are, words loved by the author, similar books.
"""

import json
import re
from collections import Counter, defaultdict

import numpy as np

from .words import DATA, WORD, base, load, readings

NOBODY = {"бог", "господь", "христос", "русский", "француз", "немец", "государь"}
NAMES = {"Name", "Surn", "Patr"}
SENTENCE = re.compile(r"[.!?…:;«\"„(\n—–-]\s*$")


def _mentions(text: str) -> list[tuple[str, bool]]:
    """Words and whether the capital letter is there for its own sake."""
    out = []
    end = 0
    for m in WORD.finditer(text):
        begins = m.start() == 0 or bool(SENTENCE.search(text[end : m.start()]))
        out.append((m[0], m[0][0].isupper() and len(m[0]) > 1 and not begins))
        end = m.end()
    return out


def _kind(word: str) -> str:
    """Name, Surn, Patr, or nothing."""
    for p in readings(word.lower())[:3]:
        for kind in NAMES:
            if kind in p.tag:
                return kind
    return ""


def _first_case(word: str) -> bool:
    return any("nomn" in p.tag and "sing" in p.tag for p in readings(word.lower()))


def people(book: dict, count: int = 10) -> list[dict]:
    capital, small = Counter(), Counter()
    where: dict[str, Counter] = defaultdict(Counter)
    looks: dict[str, Counter] = defaultdict(Counter)
    every: dict[str, Counter] = defaultdict(Counter)
    after: dict[str, Counter] = defaultdict(Counter)
    titles = set(WORD.findall(book["author"].lower()))
    for number, chapter in enumerate(book["chapters"]):
        for text in chapter["paragraphs"]:
            words = _mentions(text)
            for i, (word, named) in enumerate(words):
                key = base(word)
                if not word[0].isupper():
                    small[key] += 1
                    continue
                where[key][number] += 1
                if not named:
                    continue
                capital[key] += 1
                every[key][word] += 1
                if not _first_case(word):
                    continue
                looks[key][word] += 1
                if i + 1 < len(words) and _kind(words[i + 1][0]) == "Patr" and _first_case(words[i + 1][0]):
                    after[key][words[i + 1][0]] += 1
    found = []
    for key, n in capital.items():
        kind = _kind(key)
        if n < 6 or small[key] > n * 0.05 or key in titles or key in NOBODY or not re.fullmatch("[а-я]+", key):
            continue
        # "Раскольников" is not a surname for the dictionary, but he is always with a capital letter.
        if kind not in ("Name", "Surn") and (n < 40 or "anim" not in readings(key)[0].tag or kind):
            continue
        name = (looks[key] if kind and looks[key] else every[key]).most_common(1)[0][0]
        if after[key]:
            patronymic, times = after[key].most_common(1)[0]
            if times > sum(looks[key].values()) * 0.5:
                name += " " + patronymic
        chapters = [where[key][i] for i in range(len(book["chapters"]))]
        found.append({"name": name, "chapters": chapters})
    found.sort(key=lambda p: -sum(p["chapters"]))
    # "Штольца" read as a woman is a case of "Штольц".
    known = {p["name"] for p in found}
    found = [p for p in found if p["name"][:-1] not in known]
    return found[:count]


def main() -> None:
    books = load()
    counts = []
    named: set[str] = set()
    for book in books:
        c, big = Counter(), Counter()
        for chapter in book["chapters"]:
            for text in chapter["paragraphs"]:
                for word, capital in _mentions(text):
                    key = base(word)
                    c[key] += 1
                    big[key] += capital
        named |= {k for k, n in big.items() if n > c[k] * 0.4}
        counts.append(c)
    spread = Counter(k for c in counts for k in c)
    # Names say who is in a book, not what it is about. Words of one book say nothing about others.
    words = sorted(k for k, n in spread.items() if n >= 2 and k not in named and len(k) > 2)
    column = {k: i for i, k in enumerate(words)}
    table = np.zeros((len(books), len(words)))
    for row, c in enumerate(counts):
        for k, n in c.items():
            if k in column:
                table[row, column[k]] = n
    rare = np.log(len(books) / np.array([spread[k] for k in words]))
    weights = np.log1p(table) * rare
    weights /= np.linalg.norm(weights, axis=1, keepdims=True)
    near = weights @ weights.T
    np.fill_diagonal(near, -1)

    total = Counter()
    for c in counts:
        total.update(c)
    size = sum(total.values())
    facts = {}
    for row, book in enumerate(books):
        c = counts[row]
        inside = sum(c.values())
        scored = []
        for k, n in c.items():
            if n < 7 or k in named or len(k) < 4 or spread[k] > 0.8 * len(books) or not re.fullmatch("[а-я]+", k):
                continue
            if readings(k)[0].tag.POS not in ("NOUN", "ADJF", "INFN"):
                continue
            # How much more often than in other books, and how sure it is.
            usual = (total[k] - n + 5) / (size - inside)
            scored.append((n * np.log(n / inside / usual), k))
        facts[book["id"]] = {
            "people": people(book),
            "words": [k for _, k in sorted(scored, reverse=True)[:14]],
            "similar": [books[i]["id"] for i in np.argsort(-near[row])[:4]],
        }
    (DATA / "facts.json").write_text(json.dumps(facts, ensure_ascii=False, separators=(",", ":")))
    print(len(facts), "книг описано")


if __name__ == "__main__":
    main()
