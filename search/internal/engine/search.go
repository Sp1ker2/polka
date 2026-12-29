package engine

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Mode switches parts of the engine off, to measure what each of them gives.
type Mode struct {
	NoForms bool // only the same form of a word
	NoTypos bool
	NoOrder bool // the order of the words does not matter
}

type Query struct {
	Text   string
	Author string
	Book   string
	Offset int
	Limit  int
	Mode   Mode
}

// Word tells what happened to a word of the query.
type Word struct {
	Text string `json:"text"`
	Kind string `json:"kind"` // exact, typo, prefix, unknown, without
	As   string `json:"as,omitempty"`
}

type Part struct {
	Text string `json:"t"`
	Hit  bool   `json:"hit,omitempty"`
}

// Reason is why a passage was found: a word of the query and what met it.
type Reason struct {
	Word  string  `json:"word"`
	Found string  `json:"found"` // empty: not there
	Kind  string  `json:"kind"`  // exact, form, typo
	Value float64 `json:"value"` // part of the whole weight of the query
}

type Result struct {
	Book      int      `json:"book"`
	Chapter   int      `json:"chapter"`
	Paragraph int      `json:"paragraph"`
	Across    bool     `json:"across,omitempty"` // goes on in the next paragraph
	Score     float64  `json:"score"`            // 1: all the words, in order, together
	Parts     []Part   `json:"parts"`
	Reasons   []Reason `json:"reasons"`
	doc       uint32
}

type Count struct {
	Book  int `json:"book"`
	Count int `json:"count"`
}

type Answer struct {
	Query   string   `json:"query"` // after the keyboard is fixed
	Words   []Word   `json:"words"`
	Results []Result `json:"results"`
	Books   []int    `json:"books"` // found by the title or the author
	More    bool     `json:"more"`
	// When the texts are far: how long they were brought and why it failed.
	Waited time.Duration `json:"-"`
	Err    error         `json:"-"`
}

// term is a word of the query with all the forms that suit it.
type term struct {
	word   Word
	idf    float64
	forms  map[uint32]float32 // form → how well it suits, up to 1
	lemmas map[uint32]float32
	group  int // words in the same quotes, 0: not in quotes
	minus  bool
	id     uint32  // the word just as it is written
	bonus  float32 // for a passage that has it written so, when it is rare
}

const (
	otherForm  = 0.88
	candidates = 400
	unusual    = 2.5 // a form is met about 12 times as rarely as its word
	maxTerms   = 24
)

func (x *Index) terms(q Query) ([]term, string) {
	text := q.Text
	if fixed, ok := otherLayout(text); ok && !q.Mode.NoTypos {
		known, all := 0, 0
		for _, t := range Tokens(fixed) {
			all++
			if _, ok := x.Words.Find(t.Word); ok {
				known++
			}
		}
		if known*2 > all {
			text = fixed
		}
	}
	var out []term
	last := 0
	quotes := 0
	marks := func(s string) int { return strings.Count(s, `"`) + strings.Count(s, "«") + strings.Count(s, "»") }
	for _, t := range Tokens(text) {
		if len(out) == maxTerms {
			break
		}
		gap := text[last:t.Start]
		quotes += marks(gap)
		last = t.End
		e := term{word: Word{Text: text[t.Start:t.End]}, forms: map[uint32]float32{}, lemmas: map[uint32]float32{}}
		if quotes%2 == 1 && marks(text[t.Start:]) > 0 {
			e.group = quotes/2 + 1
		}
		e.minus = e.group == 0 && (gap == "-" || strings.HasSuffix(gap, " -"))
		x.fill(&e, t.Word, q.Mode, t.End == len(text))
		out = append(out, e)
	}
	return out, text
}

func (x *Index) fill(e *term, word string, mode Mode, typing bool) {
	use := func(id uint32, weight float32) {
		if x.freq[id] > 0 {
			e.forms[id] = max(e.forms[id], weight)
		}
		for _, l := range x.Words.Lemmas(id) {
			if len(x.forms[l]) == 0 {
				continue
			}
			e.lemmas[l] = max(e.lemmas[l], weight)
			if mode.NoForms || e.group > 0 {
				continue
			}
			for _, f := range x.forms[l] {
				e.forms[f] = max(e.forms[f], weight*otherForm)
			}
		}
	}
	id, known := x.Words.Find(word)
	if known {
		use(id, 1)
	}
	e.word.Kind = "exact"
	if e.minus {
		e.word.Kind = "without"
		return
	}
	size := letters(word)
	exact := len(e.forms) > 0
	if !exact {
		e.word.Kind = "unknown"
	}
	// The last word may be not finished yet.
	if typing && !exact && size >= 3 && e.group == 0 {
		for _, f := range x.typos.begin(word, 12) {
			use(f, 0.8)
			e.word = Word{e.word.Text, "prefix", cmp.Or(e.word.As, x.Words.Form(f))}
		}
	}
	if !mode.NoTypos && e.group == 0 {
		limit, scale := allowed(size), float32(1)
		if exact { // a real word can be a mistake too, but rarely
			limit, scale = min(limit, 0.6), 0.6
		}
		for i, g := range x.typos.Near(word, limit, 6) {
			if g.Form == id && known {
				continue
			}
			if i == 0 && e.word.Kind == "unknown" {
				e.word.Kind, e.word.As = "typo", x.Words.Form(g.Form)
			}
			use(g.Form, scale*float32(math.Exp(-0.35*float64(g.Cost))))
		}
	}
	// A word that has many readings weighs as the most frequent of them.
	most := uint32(0)
	for l, w := range e.lemmas {
		if w > 0.75 || !exact {
			most = max(most, x.found[l])
		}
	}
	e.idf = x.rare(most)
	if known && x.freq[id] > 0 && e.group == 0 && !mode.NoForms {
		if more := x.rare(x.freq[id]) - e.idf; more > unusual {
			e.id, e.bonus = id, float32(more)
		}
	}
}

// begin returns the most frequent words with this beginning.
func (t *Typos) begin(prefix string, count int) []uint32 {
	p := encode(prefix)
	var out []uint32
	for w := range t.ids {
		have := t.letters[t.at[w]:t.at[w+1]]
		if len(have) > len(p) && slices.Equal(have[:len(p)], p) {
			out = append(out, t.ids[w])
		}
	}
	slices.SortFunc(out, func(a, b uint32) int { return cmp.Or(cmp.Compare(t.freq(b), t.freq(a)), cmp.Compare(a, b)) })
	return out[:min(len(out), count)]
}

var scores = sync.Pool{New: func() any { return new([]float32) }}

// gather finds the passages worth a closer look: the more rare words of the
// query a passage has, the better. For words in quotes all of them are needed,
// in one passage or in two neighbours: seams are the first ones of such pairs.
func (x *Index) gather(terms []term, allowed func(uint32) bool) (docs, seams []uint32) {
	size := len(x.passages) - 1
	box := scores.Get().(*[]float32)
	defer scores.Put(box)
	if len(*box) < 2*size {
		*box = make([]float32, 2*size)
	}
	clear(*box)
	total, best := (*box)[:size], (*box)[size:2*size]
	must := 0
	var alone, pair []uint8 // how many of the words in quotes are there
	if slices.ContainsFunc(terms, func(t term) bool { return t.group > 0 }) {
		alone, pair = make([]uint8, size), make([]uint8, size)
	}
	for i := range terms {
		t := &terms[i]
		if t.minus || len(t.lemmas) == 0 {
			if t.group > 0 {
				return nil, nil
			}
			continue
		}
		// A passage gets the best of the readings of a word, not their sum.
		var touched []uint32
		for l, w := range t.lemmas {
			each(x.postings[l], func(doc, times uint32) {
				length := float64(x.passages[doc+1].from - x.passages[doc].from)
				tf := float64(times)
				v := w * float32(t.idf*tf*1.6/(tf+0.6*(0.75+0.25*length/x.average)))
				if best[doc] == 0 {
					touched = append(touched, doc)
				}
				best[doc] = max(best[doc], v)
			})
		}
		for _, d := range touched {
			total[d] += best[d]
			best[d] = 0
		}
		if t.group > 0 {
			must++
			for _, d := range touched {
				alone[d]++
				if int(pair[d]) < must {
					pair[d]++
				}
				if d > 0 && int(pair[d-1]) < must {
					pair[d-1]++
				}
			}
		}
	}
	for _, t := range terms {
		if t.minus {
			for l := range t.lemmas {
				each(x.postings[l], func(doc, _ uint32) { total[doc] = 0 })
			}
		}
	}
	if must > 0 { // all of them: the phrase is checked later
		for i := range alone {
			d := uint32(i)
			if int(alone[i]) == must && total[i] > 0 && allowed(d) {
				docs = append(docs, d)
			}
			if int(pair[i]) == must && x.seam(d) && allowed(d) && !x.unwanted(x.joined(d), terms) {
				seams = append(seams, d)
			}
		}
		return docs, seams
	}
	// "ёго" is met far less often than "його". Without this the passages with
	// just the asked spelling are lost among thousands with the other one.
	for i := range terms {
		if t := &terms[i]; t.bonus > 0 {
			x.written(t.id, func(doc uint32) { total[doc] += t.bonus })
		}
	}
	top := newTop(candidates)
	for d, v := range total {
		if v > 0 && top.fits(v) && allowed(uint32(d)) {
			top.push(uint32(d), v)
		}
	}
	docs = top.docs()
	for _, d := range docs { // sorted
		for _, s := range []uint32{d - 1, d} {
			if s+1 > 0 && (len(seams) == 0 || seams[len(seams)-1] < s) && x.seam(s) && !x.unwanted(x.joined(s), terms) {
				seams = append(seams, s)
			}
		}
	}
	return docs, seams
}

// written finds the passages that have exactly this form. There are no lists for
// forms, but looking through all the words takes about a millisecond.
func (x *Index) written(id uint32, f func(doc uint32)) {
	doc, left := uint32(0), x.freq[id]
	for at := 0; left > 0; at++ {
		i := slices.Index(x.tokens[at:], id)
		if i < 0 {
			return
		}
		at += i
		left--
		met := x.passages[doc+1].from > uint32(at) && x.passages[doc].from < uint32(at) && slices.Contains(x.tokens[x.passages[doc].from:at], id)
		for x.passages[doc+1].from <= uint32(at) {
			doc++
		}
		if !met {
			f(doc)
		}
	}
}

// unwanted tells whether there is a word that was asked to be absent.
func (x *Index) unwanted(words []uint32, terms []term) bool {
	for _, t := range terms {
		if !t.minus {
			continue
		}
		for _, id := range words {
			for _, l := range x.Words.Lemmas(id) {
				if _, ok := t.lemmas[l]; ok {
					return true
				}
			}
		}
	}
	return false
}

// match is a way to lay the query over a passage.
type match struct {
	score float64
	hits  map[int]int // word of the passage → word of the query
}

const (
	skipText  = 0.045 // a word of the passage between the words of the query
	skipQuery = 0.10  // a word of the query that is not there
)

// lay finds the best place of the query in a passage, like biologists compare
// genes: words in the same order give points, gaps take them away.
func lay(words []uint32, terms []term, all float64, order bool) match {
	n := len(terms)
	m := match{hits: map[int]int{}}
	bag := make([]float32, n)
	where := make([]int, n)
	width := n + 1
	table := make([]float64, (len(words)+1)*width)
	var end, endAt int
	best := 0.0
	for i, id := range words {
		row, up := table[(i+1)*width:(i+2)*width], table[i*width:(i+1)*width]
		for j := range terms {
			w := terms[j].forms[id]
			if w > bag[j] {
				bag[j], where[j] = w, i
			}
			v := 0.0
			if w > 0 {
				v = up[j] + float64(w)*terms[j].idf/all
			}
			v = max(v, up[j+1]-skipText, row[j]-skipQuery*terms[j].idf/all)
			row[j+1] = v
			if v > best {
				best, end, endAt = v, i+1, j+1
			}
		}
	}
	sum := 0.0
	for j := range bag {
		sum += float64(bag[j]) * terms[j].idf / all
	}
	if !order {
		m.score = sum
	} else {
		m.score = 0.5*sum + 0.5*best
		for i, j := end, endAt; i > 0 && j > 0 && table[i*width+j] > 0; {
			w := terms[j-1].forms[words[i-1]]
			v := table[i*width+j]
			switch {
			case w > 0 && math.Abs(table[(i-1)*width+j-1]+float64(w)*terms[j-1].idf/all-v) < 1e-9:
				m.hits[i-1] = j - 1
				i, j = i-1, j-1
			case math.Abs(table[(i-1)*width+j]-skipText-v) < 1e-9:
				i--
			default:
				j--
			}
		}
	}
	// Words out of the order are shown too, if they tell something.
	laid := map[int]bool{}
	for _, j := range m.hits {
		laid[j] = true
	}
	for j := range bag {
		if bag[j] > 0 && !laid[j] && terms[j].idf > 3 {
			m.hits[where[j]] = j
		}
	}
	return m
}

// phrase checks that words in quotes stand together, form for form.
func phrase(words []uint32, terms []term) bool {
	for from := 0; from < len(terms); {
		to := from + 1
		if terms[from].group == 0 {
			from = to
			continue
		}
		for to < len(terms) && terms[to].group == terms[from].group {
			to++
		}
		found := false
	place:
		for i := 0; i+to-from <= len(words) && !found; i++ {
			for k := range to - from {
				if terms[from+k].forms[words[i+k]] == 0 {
					continue place
				}
			}
			found = true
		}
		if !found {
			return false
		}
		from = to
	}
	return true
}

const (
	overSeam = 8    // words that may be skipped on each side of a seam
	clearly  = 0.12 // so much better than one paragraph two of them must be
)

// across lays the query over the end of a passage and the beginning of the next.
func (x *Index) across(doc uint32, plus []term, all float64, quoted bool, score func(uint32) float64) (match, bool) {
	from, middle, to := x.passages[doc].from, x.passages[doc+1].from, x.passages[doc+2].from
	if quoted {
		// The phrase must need both of them.
		if !phrase(x.tokens[from:to], plus) || phrase(x.tokens[from:middle], plus) || phrase(x.tokens[middle:to], plus) {
			return match{}, false
		}
		return lay(x.tokens[from:to], plus, all, true), true
	}
	reach := uint32(len(plus) + overSeam)
	start := max(from, middle-min(middle, reach))
	words := x.tokens[start:min(to, middle+reach)]
	most := 0.0 // the score cannot be more
	for _, t := range plus {
		best := float32(0)
		for _, id := range words {
			best = max(best, t.forms[id])
		}
		most += float64(best) * t.idf / all
	}
	if most < clearly || most < score(doc)+clearly || most < score(doc+1)+clearly {
		return match{}, false
	}
	m := lay(words, plus, all, true)
	if m.score < max(score(doc), score(doc+1))+clearly {
		return match{}, false
	}
	moved := make(map[int]int, len(m.hits))
	left, right := false, false
	for i, j := range m.hits {
		at := uint32(i) + start
		left, right = left || at < middle, right || at >= middle
		moved[int(at-from)] = j
	}
	m.hits = moved
	return m, left && right
}

// Search answers a query.
func (x *Index) Search(q Query) Answer {
	terms, text := x.terms(q)
	a := Answer{Query: text, Words: []Word{}, Results: []Result{}, Books: []int{}}
	var plus []term
	all := 0.0
	quoted := false
	for _, t := range terms {
		a.Words = append(a.Words, t.word)
		if !t.minus {
			plus = append(plus, t)
			all += t.idf
			quoted = quoted || t.group > 0
		}
	}
	if len(plus) == 0 || all == 0 {
		return a
	}
	docs, seams := x.gather(terms, func(doc uint32) bool {
		b := &x.Books[x.passages[doc].book]
		return (q.Book == "" || b.ID == q.Book) && (q.Author == "" || b.Author == q.Author)
	})
	found := make([]Result, 0, len(docs))
	laid := make([]match, 0, len(docs))
	add := func(d uint32, m match, across bool) {
		p := x.passages[d]
		found = append(found, Result{Book: int(p.book), Chapter: int(p.chapter), Paragraph: int(p.paragraph), Across: across, Score: m.score, doc: d})
		laid = append(laid, m)
	}
	scores := make(map[uint32]float64, len(docs))
	for _, d := range docs {
		words := x.words(d)
		if quoted && !phrase(words, plus) {
			continue
		}
		m := lay(words, plus, all, !q.Mode.NoOrder)
		scores[d] = m.score
		add(d, m, false)
	}
	if (quoted || !q.Mode.NoOrder) && len(plus) > 1 {
		score := func(d uint32) float64 {
			v, known := scores[d]
			if !known && !quoted {
				v = lay(x.words(d), plus, all, true).score
				scores[d] = v
			}
			return v
		}
		for _, d := range seams {
			if m, ok := x.across(d, plus, all, quoted, score); ok {
				add(d, m, true)
			}
		}
	}
	order := make([]int, len(found))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int {
		return cmp.Or(cmp.Compare(found[b].Score, found[a].Score), cmp.Compare(found[a].doc, found[b].doc))
	})
	// A place is shown once: with both of its paragraphs or with one of them.
	shown := map[uint32]bool{}
	order = slices.DeleteFunc(order, func(i int) bool {
		d := found[i].doc
		if shown[d] || found[i].Across && shown[d+1] {
			return true
		}
		shown[d] = true
		if found[i].Across {
			shown[d+1] = true
		}
		return false
	})
	// Weak results only hide the good ones.
	least := 0.3
	if len(order) > 0 {
		least = max(least, found[order[0]].Score*0.45)
	}
	var chosen []match
	for n, i := range order {
		if found[i].Score < least {
			break
		}
		if n < q.Offset {
			continue
		}
		if len(a.Results) == q.Limit {
			a.More = true
			break
		}
		a.Results = append(a.Results, found[i])
		chosen = append(chosen, laid[i])
	}
	start := time.Now()
	texts, err := x.texts(a.Results)
	a.Waited = time.Since(start)
	if err != nil {
		a.Results, a.Err = []Result{}, err
		return a
	}
	for i := range a.Results {
		x.show(&a.Results[i], texts[i], chosen[i], plus, all)
	}
	a.Books = x.titles(plus)
	return a
}

// titles finds books by the title and the author.
func (x *Index) titles(terms []term) []int {
	type hit struct {
		book  int
		score float64
	}
	var hits []hit
	for b := range x.Books {
		words := Tokens(x.Books[b].Title + " " + x.Books[b].Author)
		met, value := 0, 0.0
		for _, t := range terms {
			best := float32(0)
			for _, w := range words {
				if id, ok := x.Words.Find(w.Word); ok {
					best = max(best, t.forms[id])
				}
			}
			if best > 0 {
				met++
				value += float64(best)
			}
		}
		if met == len(terms) && value > 0 {
			hits = append(hits, hit{b, value})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Compare(b.score, a.score) })
	out := []int{}
	for _, h := range hits[:min(len(hits), 6)] {
		out = append(out, h.book)
	}
	return out
}

const around = 220 // letters shown on each side of what was found

// texts gives the chapters of the results. Far ones are brought all at once.
func (x *Index) texts(results []Result) ([][]string, error) {
	out := make([][]string, len(results))
	if x.Text == nil {
		for i, r := range results {
			out[i] = x.Books[r.Book].Chapters[r.Chapter].Paragraphs
		}
		return out, nil
	}
	errs := make([]error, len(results))
	var all sync.WaitGroup
	for i, r := range results {
		all.Go(func() { out[i], errs[i] = x.Text(r.Book, r.Chapter) })
	}
	all.Wait()
	return out, errors.Join(errs...)
}

// show cuts the piece of the text around the match and explains the match.
func (x *Index) show(r *Result, paragraphs []string, m match, terms []term, all float64) {
	words := x.words(r.doc)
	text := paragraphs[r.Paragraph]
	if r.Across {
		text, words = text+"\n"+paragraphs[r.Paragraph+1], x.joined(r.doc)
	}
	tokens := Tokens(text)
	hits := make([]int, 0, len(m.hits))
	for i := range m.hits {
		hits = append(hits, i)
	}
	slices.Sort(hits)
	from, to := 0, len(text)
	if len(hits) > 0 {
		from = step(text, tokens[hits[0]].Start, -around)
		to = step(text, tokens[hits[0]].End, 2*around)
	}
	at := from
	if from > 0 {
		r.Parts = append(r.Parts, Part{Text: "… "})
	}
	for _, h := range hits {
		t := tokens[h]
		if t.End > to {
			break
		}
		if t.Start > at {
			r.Parts = append(r.Parts, Part{Text: text[at:t.Start]})
		}
		r.Parts = append(r.Parts, Part{Text: text[t.Start:t.End], Hit: true})
		at = t.End
	}
	if at < to {
		r.Parts = append(r.Parts, Part{Text: text[at:to]})
	}
	if to < len(text) {
		r.Parts = append(r.Parts, Part{Text: " …"})
	}

	for _, t := range terms {
		reason := Reason{Word: t.word.Text, Kind: "none", Value: t.idf / all}
		best := float32(0)
		for i, id := range words {
			if w := t.forms[id]; w > best {
				best = w
				reason.Found = text[tokens[i].Start:tokens[i].End]
			}
		}
		switch {
		case best >= 1:
			reason.Kind = "exact"
		case best >= otherForm-0.001:
			reason.Kind = "form"
		case best > 0:
			reason.Kind = "typo"
			if t.word.Kind == "prefix" {
				reason.Kind = "prefix"
			}
		}
		r.Reasons = append(r.Reasons, reason)
	}
}

// step moves by so many letters and stops at a space.
func step(s string, at, n int) int {
	for ; n < 0 && at > 0; n++ {
		_, size := utf8.DecodeLastRuneInString(s[:at])
		at -= size
	}
	for ; n > 0 && at < len(s); n-- {
		_, size := utf8.DecodeRuneInString(s[at:])
		at += size
	}
	if at == 0 || at == len(s) {
		return at
	}
	if i := strings.IndexAny(s[at:], " \n"); i >= 0 && i < 40 {
		return at + i + 1
	}
	return at
}

// top keeps the best of many passages: a heap with the worst one above.
type top struct {
	size  int
	items []item
}
type item struct {
	doc   uint32
	score float32
}

func newTop(size int) *top         { return &top{size: size, items: make([]item, 0, size)} }
func (t *top) fits(s float32) bool { return len(t.items) < t.size || s > t.items[0].score }
func (t *top) push(doc uint32, s float32) {
	h := t.items
	if len(h) < t.size {
		h = append(h, item{doc, s})
		for i := len(h) - 1; i > 0 && h[(i-1)/2].score > h[i].score; i = (i - 1) / 2 {
			h[i], h[(i-1)/2] = h[(i-1)/2], h[i]
		}
		t.items = h
		return
	}
	h[0] = item{doc, s}
	for i := 0; ; {
		c := 2*i + 1
		if c+1 < len(h) && h[c+1].score < h[c].score {
			c++
		}
		if c >= len(h) || h[i].score <= h[c].score {
			break
		}
		h[i], h[c] = h[c], h[i]
		i = c
	}
}

func (t *top) docs() []uint32 {
	out := make([]uint32, len(t.items))
	for i, v := range t.items {
		out[i] = v.doc
	}
	slices.Sort(out)
	return out
}

// Used is where and how often a word is met, in all its forms.
type Used struct {
	Word  string  `json:"word"`
	Forms []Form  `json:"forms"`
	Books []Count `json:"books"`
	Total int     `json:"total"`
}
type Form struct {
	Text  string `json:"text"`
	Count uint32 `json:"count"`
}

func (x *Index) Used(word string) (Used, bool) {
	tokens := Tokens(word)
	if len(tokens) != 1 {
		return Used{}, false
	}
	id, ok := x.Words.Find(tokens[0].Word)
	if !ok {
		return Used{}, false
	}
	u := Used{Forms: []Form{}, Books: []Count{}}
	// The reading that is met more often.
	lemma, most := uint32(0), uint32(0)
	for _, l := range x.Words.Lemmas(id) {
		if x.found[l] > most {
			lemma, most = l, x.found[l]
		}
	}
	if most == 0 {
		return u, false
	}
	u.Word = x.Words.names[lemma]
	for _, f := range x.forms[lemma] {
		u.Forms = append(u.Forms, Form{x.Words.Form(f), x.freq[f]})
	}
	slices.SortStableFunc(u.Forms, func(a, b Form) int { return cmp.Compare(b.Count, a.Count) })
	counts := make([]int, len(x.Books))
	each(x.postings[lemma], func(doc, times uint32) {
		counts[x.passages[doc].book] += int(times)
		u.Total += int(times)
	})
	for b, n := range counts {
		if n > 0 {
			u.Books = append(u.Books, Count{b, n})
		}
	}
	return u, true
}
