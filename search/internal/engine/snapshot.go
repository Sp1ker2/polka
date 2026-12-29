package engine

import (
	"bufio"
	"cmp"
	"encoding/binary"
	"errors"
	"io"
	"slices"
	"strings"
)

// A snapshot is the index without the texts, small enough to be sent to a
// browser: the dictionary, the lengths of the passages and the words in them.
// Lists of passages are not there, counting them again takes a moment.
const snapshotMark = "polka-1\n"

type packer struct {
	to  *bufio.Writer
	buf [binary.MaxVarintLen64]byte
}

func (p *packer) number(n int)  { p.to.Write(p.buf[:binary.PutUvarint(p.buf[:], uint64(n))]) }
func (p *packer) signed(n int)  { p.to.Write(p.buf[:binary.PutVarint(p.buf[:], int64(n))]) }
func (p *packer) text(s string) { p.to.WriteString(s) }
func (p *packer) name(s string) { p.number(len(s)); p.text(s) }
func shared(a, b string) (n int) { // bytes at the beginning
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

// Save writes a snapshot. Similar things lie together: they are packed better.
func (x *Index) Save(w io.Writer) error {
	p := &packer{to: bufio.NewWriter(w)}
	p.text(snapshotMark)
	words := x.Words
	p.number(len(words.names))
	for _, n := range words.names {
		p.name(n)
	}
	p.number(words.Len())
	before := ""
	for id := range uint32(words.Len()) {
		form := words.Form(id)
		n := shared(before, form)
		p.number(n)
		p.name(form[n:])
		before = form
	}
	for id := range uint32(words.Len()) {
		p.number(len(words.Lemmas(id)))
	}
	last := 0
	for _, l := range words.lemmas {
		p.signed(int(l) - last)
		last = int(l)
	}

	at := 0
	for b, book := range x.Books {
		p.number(len(book.Chapters))
		for c := range book.Chapters {
			from := at
			for at < len(x.passages)-1 && int(x.passages[at].book) == b && int(x.passages[at].chapter) == c {
				at++
			}
			p.number(at - from)
			for doc := from; doc < at; doc++ {
				p.number(len(x.words(uint32(doc))))
			}
		}
	}

	// Frequent words get small numbers.
	var often []uint32
	for id, n := range x.freq {
		if n > 0 {
			often = append(often, uint32(id))
		}
	}
	slices.SortFunc(often, func(a, b uint32) int { return cmp.Or(cmp.Compare(x.freq[b], x.freq[a]), cmp.Compare(a, b)) })
	place := make([]int, len(x.freq))
	p.number(len(often))
	for i, id := range often {
		place[id] = i
		p.number(int(id))
	}
	p.number(len(x.tokens))
	for _, id := range x.tokens {
		p.number(place[id])
	}
	return p.to.Flush()
}

var errSnapshot = errors.New("the index is damaged")

type unpacker struct {
	from *bufio.Reader
	err  error
}

// number reads a number that must not be greater than the limit.
func (u *unpacker) number(limit int) int {
	n, err := binary.ReadUvarint(u.from)
	if err != nil || n > uint64(limit) {
		u.err = cmp.Or(u.err, err, errSnapshot)
		return 0
	}
	return int(n)
}

func (u *unpacker) text(n int) string {
	b := make([]byte, n)
	if _, err := io.ReadFull(u.from, b); err != nil {
		u.err = cmp.Or(u.err, err)
	}
	return string(b)
}

const (
	manyWords = 1 << 26
	longWord  = 1 << 12
)

// Load reads a snapshot. Books need only the titles of their chapters.
func Load(r io.Reader, books []Book, text func(book, chapter int) ([]string, error)) (*Index, error) {
	u := &unpacker{from: bufio.NewReaderSize(r, 1<<16)}
	if u.text(len(snapshotMark)) != snapshotMark {
		return nil, cmp.Or(u.err, errSnapshot)
	}
	x := &Index{Books: books, Text: text}
	w := &Words{}
	x.Words = w
	names := u.number(manyWords)
	for i := 0; i < names && u.err == nil; i++ {
		w.names = append(w.names, u.text(u.number(longWord)))
	}

	forms := u.number(manyWords)
	var blob strings.Builder
	var form []byte
	for i := 0; i < forms && u.err == nil; i++ {
		form = append(form[:u.number(len(form))], u.text(u.number(longWord))...)
		w.at = append(w.at, uint32(blob.Len()))
		blob.Write(form)
	}
	w.at = append(w.at, uint32(blob.Len()))
	w.blob = blob.String()
	total := 0
	for i := 0; i < forms && u.err == nil; i++ {
		w.from = append(w.from, uint32(total))
		total += u.number(longWord)
	}
	w.from = append(w.from, uint32(total))
	last := int64(0)
	for i := 0; i < total && u.err == nil; i++ {
		step, err := binary.ReadVarint(u.from)
		if last += step; err != nil || last < 0 || last >= int64(names) {
			return nil, cmp.Or(err, errSnapshot)
		}
		w.lemmas = append(w.lemmas, uint32(last))
	}

	at := 0
	for b := range books {
		if u.number(manyWords) != len(books[b].Chapters) {
			return nil, cmp.Or(u.err, errSnapshot)
		}
		for c := range books[b].Chapters {
			count := u.number(manyWords)
			for i := 0; i < count && u.err == nil; i++ {
				x.passages = append(x.passages, passage{from: uint32(at), paragraph: uint32(i), book: uint16(b), chapter: uint16(c)})
				at += u.number(manyWords)
			}
		}
	}
	x.passages = append(x.passages, passage{from: uint32(at)})

	often := make([]uint32, 0, 1<<10)
	for i, n := 0, u.number(forms); i < n && u.err == nil; i++ {
		often = append(often, uint32(u.number(forms-1)))
	}
	if tokens := u.number(manyWords); u.err != nil || tokens != at || tokens > 0 && len(often) == 0 {
		return nil, cmp.Or(u.err, errSnapshot)
	}
	x.tokens = make([]uint32, at)
	for i := range x.tokens {
		x.tokens[i] = often[u.number(len(often)-1)]
	}
	if u.err != nil {
		return nil, u.err
	}
	x.count()
	return x, nil
}
