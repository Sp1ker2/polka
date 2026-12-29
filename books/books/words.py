"""Makes data/words.gz, the dictionary of the search: python -m books.words

The first line has the base words, each next line is "form number number":
the form and its base words. All the forms of every word of the books are here,
so the search understands a form that is not in the books itself.
"""

import gzip
import json
import re
from collections.abc import Iterator
from functools import cache
from pathlib import Path

import pymorphy3

DATA = Path(__file__).parents[2] / "data"
WORD = re.compile(r"[^\W_]+(?:’[^\W_]+)*")
morph = pymorphy3.MorphAnalyzer(lang="uk")


def plain(word: str) -> str:
    """The same as Tokens in search/internal/engine/text.go."""
    return re.sub("[’']", "", word.lower().replace("ґ", "г"))


def load() -> list[dict]:
    with gzip.open(DATA / "books.jsonl.gz", "rt", encoding="utf-8") as file:
        return [json.loads(line) for line in file]


def texts(book: dict) -> Iterator[str]:
    for chapter in book["chapters"]:
        yield from chapter["paragraphs"]


# How the books of the 19th century write what is written another way today.
OLD = [
    ("(?<=[лнтсздц])ё", "ьо"),  # слёзи
    ("ё", "йо"),  # ёго
    ("(?<=[аеєиіїоуюя’])і|^і", "ї"),  # своі, іх
    ("^и", "і"),  # инший
    ("(?<=с)ь(?=в)", ""),  # сьвіт
    ("ґ", "г"),  # аґент
    ("(?<=[бпвмфр])(?=[яюєї])", "’"),  # кровю
]


def modern(word: str) -> str:
    """The word as it is written today, if the dictionary knows such a word, or the same word."""
    known = {word}
    for old, new in OLD:
        known |= {re.sub(old, new, w) for w in known}
    # The fewer changes the better.
    for w in sorted(known - {word}, key=lambda w: (sum(a != b for a, b in zip(w, word, strict=False)), w)):
        if morph.word_is_known(w.replace("’", "'")):
            return w
    return word


@cache
def readings(word: str) -> list:
    """What a word can be. Very unlikely readings are thrown away."""
    if not morph.word_is_known(word.replace("’", "'")):  # the dictionary has the straight one
        word = modern(word)
    found = morph.parse(word.replace("’", "'"))
    return [found[0], *(p for p in found[1:6] if p.score >= 0.02)]


def base(word: str) -> str:
    return plain(readings(word)[0].normal_form)


def build(words: set[str]) -> tuple[list[str], dict[str, set[str]]]:
    forms: dict[str, set[str]] = {}
    for word in words:
        for p in readings(word):
            normal = plain(p.normal_form)
            forms.setdefault(plain(word), set()).add(normal)
            if p.is_known:
                for f in p.lexeme:
                    if WORD.fullmatch(f.word.replace("'", "’")):
                        forms.setdefault(plain(f.word), set()).add(normal)
    return sorted({n for normals in forms.values() for n in normals}), forms


def main() -> None:
    words = {w.lower() for book in load() for text in texts(book) for w in WORD.findall(text)}
    names, forms = build(words)
    number = {n: i for i, n in enumerate(names)}
    with open(DATA / "words.gz", "wb") as raw, gzip.GzipFile(fileobj=raw, mode="wb", mtime=0) as file:
        file.write((" ".join(names) + "\n").encode())
        for form in sorted(forms):
            file.write(f"{form} {' '.join(str(number[n]) for n in sorted(forms[form]))}\n".encode())
    print(f"{len(words)} слів у книгах, {len(names)} початкових форм, {len(forms)} форм у словнику")


if __name__ == "__main__":
    main()
