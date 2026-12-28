package engine

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

const dictionary = `мороз солнце день чудесный красавица пора проснуться стать сталь кот код гулять
мороз 0
мороза 0
морозом 0
проснись 6
проснулась 6
солнца 1
солнце 1
солнцем 1
стали 7 8
сталь 8
стать 7
чудесного 3
чудесный 3
`

func library() []Book {
	return []Book{
		{ID: "winter", Title: "Зимнее утро", Author: "Пушкин", Chapters: []Chapter{{Title: "1", Paragraphs: []string{
			"Мороз и солнце; день чудесный!\nЕщё ты дремлешь, друг прелестный —\nПора, красавица, проснись:",
			"Вечор, ты помнишь, вьюга злилась, на мутном небе мгла носилась;",
		}}}},
		{ID: "other", Title: "Другое", Author: "Чехов", Chapters: []Chapter{{Title: "1", Paragraphs: []string{
			"День был серый, солнца не было, мороза тоже. Чудесного он не ждал, и друг его не ждал.",
			"Они стали друзьями.",
			"Кот гулял во дворе, а другой кот спал.",
			"Из-за угла, и из дома, и из сада.",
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
		"мороз и солнце":           "Мороз и солнце",
		"марос и сонце день":       "Мороз и солнце", // by ear
		"vjhjp b cjkywt":           "Мороз и солнце", // the wrong keyboard
		"МОРОЗОМ солнцем чудесный": "Мороз и солнце", // other forms
		"проснулась красавица":     "Мороз и солнце",
		"еще ты дремлешь":          "Мороз и солнце", // "е" for "ё"
		"сталь":                    "Они стали",
		"вьюга злила":              "Вечор",
		"помн":                     "Вечор", // not finished
		`"солнца не было"`:         "День был",
		"солнце -чудесный -мороза": "",
		`"солнце не было"`:         "", // in quotes the forms must be the same
		"абракадабра":              "",
		"":                         "",
		`"" - "`:                   "",
	} {
		if got := first(x, q); !strings.HasPrefix(got, want) || want == "" && got != "" {
			t.Errorf("%q: %q", q, got)
		}
	}
}

func TestExplains(t *testing.T) {
	x := build(t)
	a := x.Search(Query{Text: "марос солнцем ананас", Limit: 1})
	if a.Words[0].Kind != "typo" || a.Words[0].As != "мороз" || a.Words[2].Kind != "unknown" {
		t.Errorf("%+v", a.Words)
	}
	r := a.Results[0].Reasons
	if r[0].Kind != "typo" || r[1].Kind != "form" || r[1].Found != "солнце" || r[2].Kind != "none" {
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
	if text.String() != library()[0].Chapters[0].Paragraphs[0] || !slices.Equal(hits, []string{"Мороз", "солнце"}) {
		t.Errorf("%q %q", text.String(), hits)
	}
	if a := x.Search(Query{Text: "пушкен", Limit: 5}); len(a.Books) != 0 {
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
		"они стали друзьями кот гулял":           "Они стали друзьями Кот гулял",
		"стали друзями кот гулял во":             "стали друзьями Кот гулял во", // with a mistake
		`"стали друзьями кот гулял"`:             "стали друзьями Кот гулял",
		`"друзьями кот" "во дворе"`:              "друзьями Кот во дворе",
		`"стали кот"`:                            "", // in quotes nothing is skipped
		"они стали друзьями кот гулял -спал":     "one",
		`"стали друзьями кот гулял" -спал`:       "",
		"они стали друзьями":                     "one",
		"кот гулял во дворе":                     "one",
		"красавица проснись вечор ты помнишь":    "красавица проснись Вечор ты помнишь",
		`"злилась на мутном небе мгла носилась"`: "one",
		`"мгла носилась день был серый"`:         "", // another book
	} {
		if got := find(Query{Text: q}); got != want {
			t.Errorf("%q: %q, want %q", q, got, want)
		}
	}
	if got := find(Query{Text: `"стали друзьями кот гулял"`, Author: "Пушкин"}); got != "" {
		t.Errorf("another author: %q", got)
	}

	// The end of a chapter is a border.
	books := []Book{{ID: "a", Chapters: []Chapter{{Paragraphs: []string{"Они стали друзьями"}}, {Paragraphs: []string{"Кот гулял во дворе"}}}}}
	y, err := New(books, strings.NewReader(dictionary))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range append(y.Search(Query{Text: "стали друзьями кот гулял", Limit: 10}).Results, y.Search(Query{Text: `"друзьями кот"`, Limit: 10}).Results...) {
		if r.Across {
			t.Errorf("over the end of a chapter: %+v", r)
		}
	}
}

func TestFilters(t *testing.T) {
	x := build(t)
	for _, r := range x.Search(Query{Text: "солнце день", Author: "Чехов", Limit: 10}).Results {
		if r.Book != 1 {
			t.Errorf("%+v", r)
		}
	}
	all := x.Search(Query{Text: "солнце день друг", Limit: 10}).Results
	page := x.Search(Query{Text: "солнце день друг", Limit: 1})
	next := x.Search(Query{Text: "солнце день друг", Limit: 1, Offset: 1})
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
			out[i] = []rune("абвеилнотьщ")[r.IntN(11)]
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
	for _, s := range []string{"мороз", `"-«`, "a\xff и", "из-за -", "е\u0301"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) { x.Search(Query{Text: s, Limit: 5}) })
}
