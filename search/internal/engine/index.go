package engine

import (
	"encoding/binary"
	"io"
	"math"
	"runtime"
	"slices"
	"sync"
)

type Chapter struct {
	Title      string   `json:"title"`
	Paragraphs []string `json:"paragraphs"`
}

type Book struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Author   string    `json:"author"`
	Year     int       `json:"year"`
	Kind     string    `json:"kind"`
	Source   string    `json:"source"`
	Chapters []Chapter `json:"chapters"`
}

type passage struct {
	from          uint32 // its first word in Index.tokens
	paragraph     uint32
	book, chapter uint16
}

// Index is everything the search needs, in memory. It never changes after New,
// so any number of requests read it at the same time without locks.
type Index struct {
	Books []Book
	Words *Words
	// Text brings the paragraphs of a chapter when they are not kept in Books.
	Text     func(book, chapter int) ([]string, error)
	typos    *Typos
	passages []passage
	tokens   []uint32   // forms of all the words, in the order of the books
	freq     []uint32   // how many times a form is met
	forms    [][]uint32 // forms of a base word that are met
	postings [][]byte   // for a base word: where it is met, see add
	found    []uint32   // in how many passages a base word is met
	average  float64    // words in a passage
}

// New builds the index. Books are read by several workers, then joined in the
// order of the books, so the result does not depend on who was faster.
func New(books []Book, dictionary io.Reader) (*Index, error) {
	x := &Index{Books: books}
	type part struct {
		words    []string
		lengths  []int
		passages []passage
	}
	parts := make([]part, len(books))
	var all sync.WaitGroup
	next := make(chan int)
	for range runtime.GOMAXPROCS(0) {
		all.Go(func() {
			for b := range next {
				p := &parts[b]
				for c, chapter := range books[b].Chapters {
					for i, text := range chapter.Paragraphs {
						tokens := Tokens(text)
						for _, t := range tokens {
							p.words = append(p.words, t.Word)
						}
						p.lengths = append(p.lengths, len(tokens))
						p.passages = append(p.passages, passage{paragraph: uint32(i), book: uint16(b), chapter: uint16(c)})
					}
				}
			}
		})
	}
	for b := range books {
		next <- b
	}
	close(next)
	all.Wait()

	ids := map[string]uint32{}
	for _, p := range parts {
		for _, w := range p.words {
			ids[w] = 0
		}
	}
	different := make([]string, 0, len(ids))
	for w := range ids {
		different = append(different, w)
	}
	var err error
	if x.Words, err = ReadWords(dictionary, different); err != nil {
		return nil, err
	}
	for w := range ids {
		ids[w], _ = x.Words.Find(w)
	}

	for _, p := range parts {
		at := 0
		for i, length := range p.lengths {
			p.passages[i].from = uint32(len(x.tokens))
			x.passages = append(x.passages, p.passages[i])
			for _, w := range p.words[at : at+length] {
				x.tokens = append(x.tokens, ids[w])
			}
			at += length
		}
	}
	x.passages = append(x.passages, passage{from: uint32(len(x.tokens))})
	x.count()
	return x, nil
}

// count makes the lists of passages from the words, which are already in place.
func (x *Index) count() {
	names := len(x.Words.names)
	x.freq = make([]uint32, x.Words.Len())
	x.forms = make([][]uint32, names)
	x.postings = make([][]byte, names)
	x.found = make([]uint32, names)
	last := make([]uint32, names)
	times := make([]uint32, names) // in this passage
	var met []uint32
	for doc := range uint32(len(x.passages) - 1) {
		met = met[:0]
		for _, id := range x.words(doc) {
			x.freq[id]++
			for _, l := range x.Words.Lemmas(id) {
				if x.freq[id] == 1 {
					x.forms[l] = append(x.forms[l], id)
				}
				if times[l]++; times[l] == 1 {
					met = append(met, l)
				}
			}
		}
		for _, l := range met {
			x.postings[l] = add(x.postings[l], doc-last[l], times[l])
			last[l], times[l] = doc, 0
			x.found[l]++
		}
	}
	x.average = max(1, float64(len(x.tokens))/float64(max(1, len(x.passages)-1)))
	for _, f := range x.forms {
		slices.Sort(f)
	}
	x.typos = newTypos(x.Words, x.freq)
}

// add writes one more passage: the distance from the previous one and how many
// times the word is there. Mostly the word is there once, and that fits in the
// lowest bit, so most of the entries take one or two bytes.
func add(list []byte, distance, times uint32) []byte {
	if times == 1 {
		return binary.AppendUvarint(list, uint64(distance)<<1)
	}
	return binary.AppendUvarint(binary.AppendUvarint(list, uint64(distance)<<1|1), uint64(times))
}

func each(list []byte, f func(doc, times uint32)) {
	doc := uint32(0)
	for i := 0; i < len(list); {
		v, n := uint64(list[i]), 1
		if v >= 128 {
			v, n = binary.Uvarint(list[i:])
		}
		i += n
		doc += uint32(v >> 1)
		times := uint64(1)
		if v&1 == 1 {
			times, n = binary.Uvarint(list[i:])
			i += n
		}
		f(doc, uint32(times))
	}
}

func (x *Index) words(doc uint32) []uint32 {
	return x.tokens[x.passages[doc].from:x.passages[doc+1].from]
}

// seam tells whether the passage after this one goes on in the same chapter.
func (x *Index) seam(doc uint32) bool {
	if int(doc)+2 >= len(x.passages) { // the last one only marks the end
		return false
	}
	a, b := x.passages[doc], x.passages[doc+1]
	return a.book == b.book && a.chapter == b.chapter
}

// joined is the words of a passage and of the next one.
func (x *Index) joined(doc uint32) []uint32 {
	return x.tokens[x.passages[doc].from:x.passages[doc+2].from]
}

// rare is how much a word tells about the place: "и" is almost nothing.
func (x *Index) rare(found uint32) float64 {
	n := float64(len(x.passages))
	return math.Log(1 + (n-float64(found)+0.5)/(float64(found)+0.5))
}

// Lengths is how many words every book has.
func (x *Index) Lengths() []int {
	out := make([]int, len(x.Books))
	for doc := range uint32(len(x.passages) - 1) {
		out[x.passages[doc].book] += len(x.words(doc))
	}
	return out
}

type Stats struct {
	Books    int `json:"books"`
	Passages int `json:"passages"`
	Words    int `json:"words"`
	Forms    int `json:"forms"`
	Bytes    int `json:"bytes"` // of the lists of passages
}

func (x *Index) Stats() Stats {
	s := Stats{Books: len(x.Books), Passages: len(x.passages) - 1, Words: len(x.tokens), Forms: len(x.typos.ids)}
	for _, p := range x.postings {
		s.Bytes += len(p)
	}
	return s
}
