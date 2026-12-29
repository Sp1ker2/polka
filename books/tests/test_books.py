from books.collect import body, chapter_title, order
from books.facts import people
from books.shelf import works
from books.wiki import paragraphs, plain
from books.words import build, modern


def test_page_becomes_text():
    page = """<div class="ws-noexport">Навігація</div><style>.poem{color:red}</style>
<div class="headertemplate"><p>Кайдашева сім'я</p></div>
<h2>Розділ I<span class="mw-editsection">ред.</span></h2>
<p>Він «<span style="letter-spacing:.2em">ду́же</span>»<sup class="reference">1</sup> втомився,
але йшов да\u0301лі.<br />І от.</p>
<p>М і р і а м</p><p>Сім'я й п`ять коней .</p>
<div class="poem"><p>Реве та стогне Дніпр широкий,<br />
<span style="float:left; margin-left:-7.5em; width:2.5em;">5</span>Сердитий вітер завива</p></div>
<center>ІІ.</center><div style="display: none">сховане</div>
<table class="ambox"><tr><td>Не вказано джерела</td></tr></table>
<ol class="references"><li>примітка</li></ol>"""
    assert paragraphs(page) == [
        (2, "Розділ I"),
        "Він «дуже» втомився, але йшов далі.\nІ от.",
        "Міріам",
        "Сім’я й п’ять коней.",
        "Реве та стогне Дніпр широкий,\nСердитий вітер завива",
        (9, "II"),
    ]


def test_verses_beside_the_margin_stay_and_their_numbers_go():
    number = '<span style="float:left; margin-right:1em">2.</span>'
    page = f'<p>{number}Він, швидко</p><div style="float:left; margin-left:2em;"><p>Боярине, прошу</p></div>'
    assert paragraphs(page) == ["Він, швидко", "Боярине, прошу"]


def test_ordinary_short_words_are_not_glued():
    assert plain("і я в а чи не") == "і я в а чи не"
    assert plain("а я й у") == "а я й у"
    assert plain("чи з глузду зъіхав") == "чи з глузду з’іхав"


def test_chapters_stand_in_order():
    pages = [f"К/{p}" for p in ("X", "IX", "II", "Пролог")]
    assert order("", "К", pages) == ["К/Пролог", "К/II", "К/IX", "К/X"]
    songs = [f"К/Пісня {a}" for a in ("друга", "дев'ята", "перша", "дванадцята")]
    assert [p.split()[-1] for p in order("", "К", songs)] == ["перша", "друга", "дев'ята", "дванадцята"]
    named = [f"К/{p}" for p in ("Доля", "Сон", "Чума")]
    contents = '<a title="К/Сон">Сон</a> <a title="Інше">?</a> <a title="К/Доля">Доля</a>'
    assert order(contents, "К", named) == ["К/Сон", "К/Доля", "К/Чума"]
    assert chapter_title("1/IV") == "Частина 1. Розділ IV" and chapter_title("Том 1/(пролог)") == "Пролог"
    assert chapter_title("Иван Підкова") == "Іван Підкова"


def test_cover_is_not_a_part_of_the_book():
    text = ["МАРКО ВОВЧОК", "Інститутка.", "Львів", "ВИДАННЯ „ПРОСВІТА“", "Люди дивуються, що я весела."]
    assert body(text, "Інститутка") == ["Люди дивуються, що я весела."]


def test_date_at_the_end_is_not_a_cover():
    text = ["Указ.", "Іде козак дорогою,\nДівку надибає;", "Вийняв папір з-за пазухи", "17. XI. 1857."]
    assert body(text, "Співомовки", "Указ") == text[1:]


def test_every_work_has_its_own_name():
    shelf = works()
    assert len({w.id for w in shelf}) == len(shelf) == len({(w.title, w.author) for w in shelf})


def test_dictionary_knows_all_the_forms():
    names, forms = build({"сім’ї", "ґанок", "стіл"})
    assert forms["сімєю"] == {"сімя"} and "сімя" in names  # as the search writes it
    assert "ганок" in forms["ганку"]
    assert "стіл" in forms["столом"]


def test_people_are_found_with_their_chapters():
    text = "Уранці прийшов Карпо Кайдаш і пішов. А потім стара Мотря говорила, що Карпо спить у хаті."
    book = {"author": "Іван Франко", "chapters": [{"paragraphs": [text] * 6}, {"paragraphs": ["Нікого."]}]}
    assert {p["name"]: p["chapters"] for p in people(book)} == {"Карпо": [12, 0], "Кайдаш": [6, 0], "Мотря": [6, 0]}


def test_old_spelling_is_understood():
    old = "ёго слёзи своі іх инший сьвіт аґент кровю зъіхав".replace("ъ", "’").split()
    assert [modern(w) for w in old] == "його сльози свої їх інший світ агент кров’ю з’їхав".split()
    assert modern("шлакоблокунь") == "шлакоблокунь"
    _, forms = build({"ёго", "своі"})
    assert forms["ёго"] & forms["його"] and "свій" in forms["своі"] & forms["своїми"]
