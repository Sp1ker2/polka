"""Turns a page of Wikisource into plain paragraphs."""

import re
import unicodedata
from html.parser import HTMLParser

# Parts of a page that are not the text: its header, notes, numbers of pages of the paper book.
SILENT = {
    "ws-noexport", "headertemplate", "reference", "references", "reflist", "mw-references-wrap", "pagenum", "noprint",
    "mw-editsection", "toc", "error", "licenseContainer", "mw-heading-anchor", "mw-cite-backlink", "gallery",
    "wst-rule",
    "ambox", "mbox-text", "mbox-small", "metadata", "licensetpl", "catlinks", "navbox",
}  # fmt: skip
VOID = {"br", "img", "hr", "wbr", "input", "meta", "link", "col", "source"}
BLOCK = {"p", "div", "center", "blockquote", "li", "dd", "dt", "dl", "ul", "ol", "tr", "table", "tbody", "figure"}
HEADING = re.compile(r"h[1-6]")
NUMBER = re.compile(r"[IVXLCІХ]+\.?|\d{1,3}\.?")  # Ukrainian "І" and "Х" are often typed in place of the Latin ones
LATIN = str.maketrans("ІХ", "IX")


class _Page(HTMLParser):
    def __init__(self) -> None:
        super().__init__()
        self.out: list[str | tuple[int, str]] = []
        self.text = ""
        self.open: list[tuple[str, bool]] = []  # tags, and whether each one is silent
        self.level = 0

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        found = dict(attrs)
        if tag == "br":
            self.text += "\x01"
        elif tag == "hr":
            self.flush()
        if tag in VOID:
            return
        classes = set((found.get("class") or "").split()) | {found.get("id") or ""}
        style = (found.get("style") or "").replace(" ", "")
        # A number of a line stands on the margin: "float:left; margin-left:-7.5em".
        margin = tag == "span" and "float:" in style and "margin-" in style
        licence = "border:2pxsolid#8888aa" in style
        hidden = tag in ("style", "script", "sup") or "display:none" in style or margin or licence
        self.open.append((tag, hidden or bool(classes & SILENT) or self.silent))
        if tag in BLOCK or HEADING.fullmatch(tag):
            self.flush()
            self.level = int(tag[1]) if HEADING.fullmatch(tag) else 0
        elif tag == "td" and self.text.strip():
            self.text += " "

    def handle_endtag(self, tag: str) -> None:
        if tag in BLOCK or HEADING.fullmatch(tag):
            self.flush()
            self.level = 0
        # Tags can be closed in a wrong order.
        for i in range(len(self.open) - 1, -1, -1):
            if self.open[i][0] == tag:
                del self.open[i:]
                break

    @property
    def silent(self) -> bool:
        return bool(self.open) and self.open[-1][1]

    def handle_data(self, data: str) -> None:
        if not self.silent:
            self.text += data

    def flush(self) -> None:
        lines = [plain(x) for x in self.text.split("\x01")]
        self.text = ""
        # An empty line parts two verses.
        for text in re.split(r"\n\n+", "\n".join(lines)):
            self.add(text.strip())

    def add(self, text: str) -> None:
        if not re.search(r"\w", text) or re.match(r"\*+ ?\w", text) or ".pdf/" in text:  # a note
            return
        if self.level:
            self.out.append((self.level, text.rstrip(".").replace("\n", " ")))
        elif NUMBER.fullmatch(text):
            self.out.append((9, text.rstrip(".").translate(LATIN)))
        else:
            self.out.append(text)


def plain(text: str) -> str:
    text = unicodedata.normalize("NFC", text.replace("\u0301", "").replace("\xad", "").replace("\u200b", ""))
    # Books of the 19th century have "зъіхав" for "з’їхав".
    text = re.sub(r"(?<=\w)(?:['`’ʼ‘]|ъ(?=[іїяюєе]))(?=\w)", "’", text)
    text = re.sub(r"\s+", " ", text).strip()
    text = re.sub(r"\[\[(?:[^\]|]*\|)?([^\]|]+)\]\]", r"\1", text)  # a link that did not work
    text = re.sub(r"^\d{1,3}(?=[А-ЯІЇЄҐ])", "", text)  # a number of a line
    # Names in plays are spaced out: "М і р і а м".
    text = re.sub(r"^[А-ЯІЇЄҐ](?: [а-яіїєґ’]){3,}(?!\w)", lambda m: m[0].replace(" ", ""), text)
    text = re.sub(r"(?<=\w)\*+", "", text)  # signs of notes
    return re.sub(r" ([,.;:!?…])", r"\1", text)


def paragraphs(source: str) -> list[str | tuple[int, str]]:
    """Paragraphs of a page. A heading is a tuple: its level and text, 9 for a bare number."""
    page = _Page()
    page.feed(source)
    page.close()
    page.flush()
    return page.out
