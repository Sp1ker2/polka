"""Turns the markup of Wikisource into plain paragraphs."""

import html
import re

# Templates with nothing to read: headers, notes, numbers of lines.
SILENT = set(
    "отексте|книга|версии|примечания|nr|№|subpagename|basepagename|pagename|главы|главы2|indent|heading|noindent|"
    "предыдущая глава|следующая глава|pd-old-70|в цифру|1 цифра в две|ref-fr|примечание вт|bar|rule|gbs|ргб|якорь|"
    "поле слева|поле справа|dotted toc|tocright|tocleft|списокредакцийшапка|рамка2|конец рамки2|нет источника|"
    "акут|---|разделитель|poem-on|poem-off|block center/s|block center/e|bs|bss|anchor".split("|")
)
# Templates whose text is not the first argument.
SECOND = {"lang", "abbr2", "right2", "fs", "ext", "tr", "color", "font", "shift"}
VERSE = {"poemx1", "poem1", "poemx", "poem"}
BREAK = "\x01"  # end of a line of a poem
STAR = {"***", "* * *", "*"}


def _split(body: str) -> list[str]:
    """Arguments of a template: "|" inside links and other templates does not count."""
    parts, depth, start = [], 0, 0
    i = 0
    while i < len(body):
        two = body[i : i + 2]
        if two in ("{{", "[["):
            depth += 1
            i += 2
        elif two in ("}}", "]]"):
            depth -= 1
            i += 2
        else:
            if body[i] == "|" and depth == 0:
                parts.append(body[start:i])
                start = i + 1
            i += 1
    return [*parts, body[start:]]


def _template(body: str) -> str:
    name, *arguments = _split(body)
    name = name.strip().lower().replace("_", " ")
    values = [a.partition("=") for a in arguments]
    # "1=text" is the first argument too, "width=20" is not.
    plain = [
        v[2] if v[1] and re.fullmatch(r"\s*\d+\s*", v[0]) else "".join(v)
        for v in values
        if not v[1] or not re.fullmatch(r"\s*[\w-]{1,20}\s*", v[0]) or re.fullmatch(r"\s*\d+\s*", v[0])
    ]
    first = plain[0] if plain else ""
    if name == "nop":
        return "\n\n"
    if name in STAR:
        return "\n\n* * *\n\n"
    if name.startswith("#tag:poem"):
        return f"<poem>{first}</poem>"
    if name == "f1":  # the whole poem with its title
        return f"<poem>{max(plain, key=len, default='')}</poem>"
    if name in SILENT or name.startswith(("#", "lc:")):
        return ""
    if name == "реплика":  # words of an actor
        return f"{first}{f' ({plain[1]})' if len(plain) > 1 and plain[1] else ''}. "
    if name in ("ремарка", "rem", "rem2"):
        return f"({first.strip()})" if first.strip() else ""
    if name in VERSE:
        return "\n\n" + "\n\n".join(p if i != 1 else f"<poem>{p}</poem>" for i, p in enumerate(plain[:3])) + "\n\n"
    if name in ("poem-title", "poem-section"):
        return f"\n\n{first}\n\n"
    if name in SECOND:
        return plain[1] if len(plain) > 1 else first
    if name.startswith("эпиграф"):
        return "\n\n" + "\n\n".join(p for p in plain if not re.fullmatch(r"\s*\d*(em|px|%)?\s*", p)) + "\n\n"
    if name in ("h2", "h3", "центр", "right", "center", "re", "razr-center"):
        return f"\n\n{max(plain, key=len, default='')}\n\n"
    longest = max(plain, key=len, default="")
    return longest if len(longest) > 200 else first


def _templates(text: str) -> str:
    """Opens templates from the inside out."""
    inner = re.compile(r"\{\{((?:(?!\{\{|\}\}).)*)\}\}", re.S)
    for _ in range(12):
        new = inner.sub(lambda m: _template(m[1]), text)
        if new == text:
            break
        text = new
    return text


def _links(text: str) -> str:
    text = re.sub(
        r"\[\[\s*(?:Файл|File|Изображение|Image|Категория|Category)\s*:(?:[^\[\]]|\[\[[^\]]*\]\])*\]\]",
        "",
        text,
        flags=re.I,
    )
    text = re.sub(r"\[\[(?:[^\[\]|]*\|)?([^\[\]|]*)\]\]", r"\1", text)
    text = re.sub(r"\[(?:https?:)?//\S+\s+([^\]]*)\]", r"\1", text)
    return re.sub(r"\[(?:https?:)?//\S+\]", "", text)


def _verse(match: re.Match[str]) -> str:
    stanzas = re.split(r"\n\s*\n", match[1].strip("\n"))
    lines = [BREAK.join(x.strip(" :\t") for x in s.split("\n") if x.strip()) for s in stanzas]
    return "\n\n" + "\n\n".join(lines) + "\n\n"


HEADING = re.compile(r"^(={1,6})\s*(.+?)\s*\1\s*$", re.M)


def paragraphs(source: str) -> list[str | tuple[int, str]]:
    """Paragraphs of a page. A heading is a tuple: its level and text, 9 for a bare number."""
    s = re.sub(r"<!--.*?-->", "", source, flags=re.S)
    s = re.sub(r"<ref[^>/]*/>|<ref.*?</ref>|<noinclude>.*?</noinclude>|<math>.*?</math>", "", s, flags=re.S | re.I)
    s = re.sub(r"<section[^>]*>|<pages[^>]*>|<references[^>]*>|__\w+?__", "", s)
    s = _templates(s)
    s = re.sub(r"\{\|.*?\|\}", "", s, flags=re.S)  # tables
    s = _links(s)
    s = re.sub(r"<poem[^>]*>(.*?)</poem>", _verse, s, flags=re.S | re.I)
    s = re.sub(r"<br\s*/?>", BREAK, s, flags=re.I)
    s = re.sub(r"</?(?:div|p|center|blockquote|tr|table|li|ol|ul)\b[^>]*>", "\n\n", s, flags=re.I)
    s = re.sub(r"</?\w+[^<>\n]*>", "", s)
    s = re.sub(r"'{2,}", "", s)
    s = html.unescape(s).replace("\xa0", " ").replace("\u0301", "").replace("\xad", "")
    s = HEADING.sub(lambda m: f"\n\n\x02{len(m[1])}{m[2]}\n\n", s)
    out: list[str | tuple[int, str]] = []
    # A new line with a colon, a star or a space begins a paragraph too.
    for block in re.split(r"\n\s*\n|\n(?=[:*#;])", s):
        lines = [
            re.sub(r"\s+", " ", x).lstrip(" :*#;").rstrip() if "* * *" not in x else "* * *"
            for x in block.replace("\n", " ").split(BREAK)
        ]
        text = "\n".join(x for x in lines if x)
        if text.startswith("\x02"):
            out.append((int(text[1]), text[2:].rstrip(".")))
        elif re.fullmatch(r"[IVXLC]+\.?", text):  # a number of a chapter
            out.append((9, text.rstrip(".")))
        elif re.search(r"\w", text) and not re.fullmatch(r"[_\W\d]*", text):
            out.append(text)
    return out
