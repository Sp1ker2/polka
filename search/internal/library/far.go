package library

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sync"

	"polka/search/internal/engine"
)

// The browser version has no server to ask, only files. The catalogue comes
// first and is enough for the shelf. The index comes when somebody searches.
// The texts are cut into parts, and only the needed ones are brought.
type Catalogue struct {
	Books []Book                     `json:"books"`
	Stats engine.Stats               `json:"stats"`
	Facts map[string]json.RawMessage `json:"facts"`
	Parts [][]int                    `json:"parts"` // for a book: with what chapters its parts begin
}

const (
	CatalogueName = "catalogue.json"
	ShelfName     = "shelf.json"
	IndexName     = "index"
	partSize      = 150 << 10 // bytes of text
	partsKept     = 24
)

func partName(id string, part int) string { return fmt.Sprintf("text/%s-%d.json", id, part) }

// Pack writes the files. Create opens a new one by its name.
func Pack(l *Library, create func(string) (io.WriteCloser, error)) error {
	write := func(name string, f func(io.Writer) error) error {
		w, err := create(name)
		if err != nil {
			return err
		}
		if err := f(w); err != nil {
			w.Close()
			return err
		}
		return w.Close()
	}
	object := func(v any) func(io.Writer) error {
		return func(w io.Writer) error { return json.NewEncoder(w).Encode(v) }
	}
	c := Catalogue{Books: l.Books, Stats: l.Stats, Facts: l.Facts}
	for _, b := range l.Index.Books {
		starts := []int{}
		size := partSize
		var part [][]string
		flush := func() error {
			if len(part) == 0 {
				return nil
			}
			return write(partName(b.ID, len(starts)-1), object(part))
		}
		for i, chapter := range b.Chapters {
			own := 0
			for _, p := range chapter.Paragraphs {
				own += len(p)
			}
			if i == 0 || size+own > partSize {
				if err := flush(); err != nil {
					return err
				}
				starts, part, size = append(starts, i), nil, 0
			}
			part, size = append(part, chapter.Paragraphs), size+own
		}
		if err := flush(); err != nil {
			return err
		}
		c.Parts = append(c.Parts, starts)
	}
	// The list of the books is small: a page shows the shelf before the engine has come.
	_, shelf := l.Ask("books", nil)
	if err := write(ShelfName, object(shelf)); err != nil {
		return err
	}
	if err := write(IndexName, l.Index.Save); err != nil {
		return err
	}
	return write(CatalogueName, object(c))
}

// far brings parts of the texts and keeps the last ones.
type far struct {
	get   func(name string) ([]byte, error)
	books []Book
	parts [][]int
	lock  sync.Mutex
	kept  map[string]*part
	order []string
}

type part struct {
	ready    chan struct{}
	chapters [][]string
	err      error
}

// Far makes a library without an index: it must be given later, see Load.
func Far(c Catalogue, get func(name string) ([]byte, error)) *Library {
	f := &far{get: get, books: c.Books, parts: c.Parts, kept: map[string]*part{}}
	return &Library{Books: c.Books, Stats: c.Stats, Facts: c.Facts, Text: f.text}
}

// Load reads the index of a far library.
func (l *Library) Load(r io.Reader) error {
	books := make([]engine.Book, len(l.Books))
	for i, b := range l.Books {
		books[i] = engine.Book{ID: b.ID, Title: b.Title, Author: b.Author, Chapters: make([]engine.Chapter, len(b.Chapters))}
	}
	x, err := engine.Load(r, books, l.Text)
	if err == nil {
		l.Index = x
	}
	return err
}

func (f *far) text(book, chapter int) ([]string, error) {
	starts := f.parts[book]
	n, exact := slices.BinarySearch(starts, chapter)
	if !exact {
		n--
	}
	p := f.part(partName(f.books[book].ID, n))
	if p.err != nil {
		return nil, p.err
	}
	if chapter-starts[n] >= len(p.chapters) {
		return nil, fmt.Errorf("no chapter %d in the text of %s", chapter, f.books[book].ID)
	}
	return p.chapters[chapter-starts[n]], nil
}

// part waits for a part. Many may ask for the same one, it is brought once.
func (f *far) part(name string) *part {
	f.lock.Lock()
	p, there := f.kept[name]
	if there {
		f.lock.Unlock()
		<-p.ready
		return p
	}
	p = &part{ready: make(chan struct{})}
	f.kept[name] = p
	f.order = append(f.order, name)
	if len(f.order) > partsKept {
		delete(f.kept, f.order[0])
		f.order = f.order[1:]
	}
	f.lock.Unlock()

	raw, err := f.get(name)
	if err == nil {
		err = json.Unmarshal(raw, &p.chapters)
	}
	if p.err = err; err != nil { // the next one will try again
		f.lock.Lock()
		if f.kept[name] == p {
			delete(f.kept, name)
			f.order = slices.DeleteFunc(f.order, func(n string) bool { return n == name })
		}
		f.lock.Unlock()
	}
	close(p.ready)
	return p
}
