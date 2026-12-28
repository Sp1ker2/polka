from books.collect import order
from books.facts import people
from books.wiki import paragraphs
from books.words import build


def test_markup_becomes_text():
    page = """{{Отексте|АВТОР=[[Иван]]|ДРУГОЕ={{razr|нет}}}}
== Глава ==
Он «{{razr|очень}}»<ref>сноска {{lang|fr|note}}</ref> устал,
но [[Дорога (Гоголь)|шёл]] да́льше.<br />И вот.

{{Реплика|Аня|тихо}} Кто там? {{ремарка|Молчание.}}

{{lang|fr|Eh bien, mon prince}}, сказала он''а''.
[[Файл:cat.jpg|thumb|кот [[Васька]]]]
<poem>
Мороз и солнце;
{{nr|5}}День чудесный!

Ещё ты дремлешь
</poem>
{{***}}
"""
    assert paragraphs(page) == [
        (2, "Глава"),
        "Он «очень» устал, но шёл дальше.\nИ вот.",
        "Аня (тихо). Кто там? (Молчание.)",
        "Eh bien, mon prince, сказала она.",
        "Мороз и солнце;\nДень чудесный!",
        "Ещё ты дремлешь",
    ]


def test_chapters_stand_in_order():
    pages = [f"К/{p}" for p in ("Глава X", "Глава IX", "Глава II", "Предисловие")]
    assert order("", "К", pages) == ["К/Предисловие", "К/Глава II", "К/Глава IX", "К/Глава X"]
    assert order("[[/Глава X]] [[/Глава II]] [[/Глава IX]] [[/Предисловие]]", "К", pages)[1] == "К/Глава II"
    named = [f"К/{p}" for p in ("Бэла", "Тамань", "Фаталист")]
    assert order("[[/Тамань]] [[К/Бэла|б]] [[/Фаталист]] [[Другое]]", "К", named) == [
        "К/Тамань",
        "К/Бэла",
        "К/Фаталист",
    ]
    acts = [f"К/Действие {a}" for a in ("второе", "первое", "четвёртое", "третье")]
    assert [p.split()[-1] for p in order("", "К", acts)] == ["первое", "второе", "третье", "четвёртое"]


def test_dictionary_knows_all_the_forms():
    names, forms = build({"стекло", "ёлкой"})
    assert {"стекло", "стечь"} <= forms["стекло"]
    assert forms["елками"] == {"елка"} and "елка" in names


def test_people_are_found_with_their_chapters():
    text = "Утром пришёл Иван Петрович и ушёл. А потом Иван Петрович спал в Москве."
    book = {"author": "Антон Чехов", "chapters": [{"paragraphs": [text] * 4}, {"paragraphs": ["Никого."]}]}
    assert people(book) == [{"name": "Иван Петрович", "chapters": [8, 0]}]
