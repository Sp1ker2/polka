package engine

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

const dictionary = `мороз сонце день чудовий красуня пора прокинутися стати стан кіт код гуляти
мороз 0
мороза 0
морозом 0
прокидайся 6
прокинулась 6
сонця 1
сонце 1
сонцем 1
стани 7 8
стан 8
стати 7
чудового 3
чудовий 3
`

func library() []Book {
	return []Book{
		{ID: "winter", Title: "Зимовий ранок", Author: "Перший", Chapters: []Chapter{{Title: "1", Paragraphs: []string{
			"Мороз і сонце; день чудовий!\nА ти на ґанку спиш, мій друже, —\nПора, красуне, прокидайся:",
			"Учора, пам’ятаєш, буря злилась, у темнім небі мла носилась;",
		}}}},
		{ID: "other", Title: "Друге", Author: "Другий", Chapters: []Chapter{{Title: "1", Paragraphs: []string{
			"День був сірий, сонця не було, мороза теж. Чудового він не чекав, і друг його не чекав.",
			"Ви стани друзів бачили.",
			"Кіт гуляв у дворі, а інший кіт спав.",
			"З-за рогу, і з дому, і з саду.",
		}}}},
	}
}

func build(t testing.TB) *Index {
	x, err := New(library(), strings.NewReader(dictionary))
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func first(x *Index, q string) string {
	a := x.Search(Query{Text: q, Limit: 10})
	if len(a.Results) == 0 {
		return ""
	}
	r := a.Results[0]
	return x.Books[r.Book].Chapters[r.Chapter].Paragraphs[r.Paragraph]
}

func TestFinds(t *testing.T) {
	x := build(t)
	for q, want := range map[string]string{
		"мороз і сонце":          "Мороз і сонце",
		"марос і сонцє день":     "Мороз і сонце", // by ear
		"vjhjp s cjywt":          "Мороз і сонце", // the wrong keyboard
		"МОРОЗОМ сонцем чудовий": "Мороз і сонце", // other forms
		"прокинулась красуне":    "Мороз і сонце",
		"на ганку спиш":          "Мороз і сонце", // "г" for "ґ"
		"пам'ятаєш":              "Учора",         // any apostrophe
		"памятаєш":               "Учора",         // and none
		"стан":                   "Ви стани",
		"буря злила":             "Учора",
		"носил":                  "Учора", // not finished
		`"сонця не було"`:        "День був",
		"сонце -чудовий -мороза": "",
		`"сонце не було"`:        "", // in quotes the forms must be the same
		"абракадабра":            "",
		"":                       "",
		`"" - "`:                 "",
	} {
		if got := first(x, q); !strings.HasPrefix(got, want) || want == "" && got != "" {
			t.Errorf("%q: %q", q, got)
		}
	}
}

func TestExplains(t *testing.T) {
	x := build(t)
	a := x.Search(Query{Text: "марос сонцем ананас", Limit: 1})
	if a.Words[0].Kind != "typo" || a.Words[0].As != "мороз" || a.Words[2].Kind != "unknown" {
		t.Errorf("%+v", a.Words)
	}
	r := a.Results[0].Reasons
	if r[0].Kind != "typo" || r[1].Kind != "form" || r[1].Found != "сонце" || r[2].Kind != "none" {
		t.Errorf("%+v", r)
	}
	var text strings.Builder
	hits := []string{}
	for _, p := range a.Results[0].Parts {
		text.WriteString(p.Text)
		if p.Hit {
			hits = append(hits, p.Text)
		}
	}
	if text.String() != library()[0].Chapters[0].Paragraphs[0] || !slices.Equal(hits, []string{"Мороз", "сонце"}) {
		t.Errorf("%q %q", text.String(), hits)
	}
	if a := x.Search(Query{Text: "перший", Limit: 5}); len(a.Books) != 0 {
		// The name of the author is not in the texts, so it is not known here.
		t.Errorf("%v", a.Books)
	}
	if u, ok := x.Used("Морозом"); !ok || u.Word != "мороз" || u.Total != 2 || len(u.Books) != 2 {
		t.Errorf("%+v", u)
	}
}

func TestAcrossParagraphs(t *testing.T) {
	x := build(t)
	find := func(q Query) string {
		q.Limit = 10
		a := x.Search(q)
		if len(a.Results) == 0 {
			return ""
		}
		var hits []string
		for _, p := range a.Results[0].Parts {
			if p.Hit {
				hits = append(hits, p.Text)
			}
		}
		if !a.Results[0].Across {
			return "one"
		}
		for _, r := range a.Results[1:] {
			if r.Book == a.Results[0].Book && (r.Paragraph == a.Results[0].Paragraph || r.Paragraph == a.Results[0].Paragraph+1) {
				t.Errorf("%q: the same place twice", q.Text)
			}
		}
		return strings.Join(hits, " ")
	}
	for q, want := range map[string]string{
		"ви стани друзів бачили кіт гуляв":       "Ви стани друзів бачили Кіт гуляв",
		"друзів бачіли кіт гуляв у":              "друзів бачили Кіт гуляв у", // with a mistake
		`"друзів бачили кіт гуляв"`:              "друзів бачили Кіт гуляв",
		`"бачили кіт" "у дворі"`:                 "бачили Кіт у дворі",
		`"друзів кіт"`:                           "", // in quotes nothing is skipped
		"ви стани друзів бачили кіт гуляв -спав": "one",
		`"друзів бачили кіт гуляв" -спав`:        "",
		"ви стани друзів бачили":                 "one",
		"кіт гуляв у дворі":                      "one",
		"красуне прокидайся учора пам’ятаєш":     "красуне прокидайся Учора пам’ятаєш",
		`"злилась у темнім небі мла носилась"`:   "one",
		`"мла носилась день був сірий"`:          "", // another book
	} {
		if got := find(Query{Text: q}); got != want {
			t.Errorf("%q: %q, want %q", q, got, want)
		}
	}
	if got := find(Query{Text: `"друзів бачили кіт гуляв"`, Author: "Перший"}); got != "" {
		t.Errorf("another author: %q", got)
	}

	// The end of a chapter is a border.
	books := []Book{{ID: "a", Chapters: []Chapter{{Paragraphs: []string{"Ви стани друзів бачили"}}, {Paragraphs: []string{"Кіт гуляв у дворі"}}}}}
	y, err := New(books, strings.NewReader(dictionary))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range append(y.Search(Query{Text: "друзів бачили кіт гуляв", Limit: 10}).Results, y.Search(Query{Text: `"бачили кіт"`, Limit: 10}).Results...) {
		if r.Across {
			t.Errorf("over the end of a chapter: %+v", r)
		}
	}
}

// The asked spelling is one among many more passages than are looked at closely.
func TestRareSpellingIsNotLost(t *testing.T) {
	var many []string
	for range 3 * candidates {
		many = append(many, "Його тепер нема.")
	}
	many = append(many, "Чи бачив хто-небудь із сусідів ёго тепер, увечері, біля старої криниці?")
	x, err := New([]Book{{ID: "old", Chapters: []Chapter{{Title: "1", Paragraphs: many}}}},
		strings.NewReader("він\nйого 0\nёго 0\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := first(x, "ёго тепер"); !strings.HasPrefix(got, "Чи бачив") {
		t.Errorf("found %q", got)
	}
	if got := first(x, "його тепер"); !strings.HasPrefix(got, "Його") {
		t.Errorf("found %q", got)
	}
}

func TestFilters(t *testing.T) {
	x := build(t)
	for _, r := range x.Search(Query{Text: "сонце день", Author: "Другий", Limit: 10}).Results {
		if r.Book != 1 {
			t.Errorf("%+v", r)
		}
	}
	all := x.Search(Query{Text: "сонце день друг", Limit: 10}).Results
	page := x.Search(Query{Text: "сонце день друг", Limit: 1})
	next := x.Search(Query{Text: "сонце день друг", Limit: 1, Offset: 1})
	if len(all) != 2 || !page.More || next.More || page.Results[0].doc != all[0].doc || next.Results[0].doc != all[1].doc {
		t.Errorf("%d %+v %+v", len(all), page, next)
	}
}

// The quick walk over the words must find the same as counting the distance to
// every word from the beginning.
func TestTyposFindEverything(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	random := func() string {
		out := make([]rune, 1+r.IntN(9))
		for i := range out {
			out[i] = []rune("абвеиіїлнотьщ")[r.IntN(13)]
		}
		return string(out)
	}
	different := map[string]bool{}
	for range 4000 {
		different[random()] = true
	}
	var words []string
	for w := range different {
		words = append(words, w)
	}
	w, err := ReadWords(strings.NewReader(""), words)
	if err != nil {
		t.Fatal(err)
	}
	freq := make([]uint32, w.Len())
	for i := range freq {
		freq[i] = 1
	}
	typos := newTypos(w, freq)
	found := 0
	for range 300 {
		q := random()
		got := map[uint32]float32{}
		for _, g := range typos.Near(q, 1.6, 1<<30) {
			got[g.Form] = g.Cost
		}
		for id := range freq {
			d := distance(encode(w.Form(uint32(id))), encode(q))
			c, ok := got[uint32(id)]
			if ok != (d <= 1.6) || ok && c != d {
				t.Fatalf("%s and %s: %v, found %v with %v", q, w.Form(uint32(id)), d, ok, c)
			}
			if ok {
				found++
			}
		}
	}
	if found < 300 {
		t.Fatal("too few to check", found)
	}
}

func distance(a, b []byte) float32 {
	d := make([][]float32, len(a)+1)
	for i := range d {
		d[i] = make([]float32, len(b)+1)
		for j := range d[i] {
			switch {
			case i == 0 && j == 0:
			case i == 0:
				d[i][j] = d[i][j-1] + lost(b, j-1)
			case j == 0:
				d[i][j] = d[i-1][j] + lost(a, i-1)
			default:
				d[i][j] = min(d[i-1][j-1]+change(a[i-1], b[j-1]), d[i-1][j]+lost(a, i-1), d[i][j-1]+lost(b, j-1))
				if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
					d[i][j] = min(d[i][j], d[i-2][j-2]+0.6)
				}
			}
		}
	}
	return d[len(a)][len(b)]
}

func TestLists(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	var list []byte
	var want, got [][2]uint32
	doc := uint32(0)
	for range 5000 {
		gap, times := uint32(r.IntN(1<<r.IntN(20))), uint32(1+r.IntN(3)*r.IntN(200))
		list = add(list, gap, times)
		doc += gap
		want = append(want, [2]uint32{doc, times})
	}
	each(list, func(d, n uint32) { got = append(got, [2]uint32{d, n}) })
	if !slices.Equal(got, want) {
		t.Fatal("the list has changed")
	}
}

func FuzzSearch(f *testing.F) {
	x := build(f)
	for _, s := range []string{"мороз", `"-«`, "a\xff і", "з-за -", "е\u0301", "п'", "'’ять"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) { x.Search(Query{Text: s, Limit: 5}) })
}
