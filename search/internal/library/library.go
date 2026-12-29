// Package library answers the questions of the site. It knows nothing about
// HTTP: the server and the browser version ask it in the same way.
package library

import (
	"encoding/json"
	"math/rand/v2"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"polka/search/internal/engine"
)

type Book struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Author   string   `json:"author"`
	Year     int      `json:"year"`
	Kind     string   `json:"kind"`
	Source   string   `json:"source"`
	Words    int      `json:"words"`
	Chapters []string `json:"chapters"`
}

// Library has everything but the index. The index may come later.
type Library struct {
	Index *engine.Index
	Text  func(book, chapter int) ([]string, error)
	Books []Book
	Stats engine.Stats
	// Facts are made by books/facts.py: a piece of JSON for every book, passed
	// to the browser as it is.
	Facts map[string]json.RawMessage
}

const (
	maxQuery = 300
	pageSize = 10
	maxDepth = 200
)

// Open makes a library of an index that has all the texts.
func Open(x *engine.Index, facts map[string]json.RawMessage) *Library {
	l := &Library{Index: x, Stats: x.Stats(), Facts: facts}
	l.Text = func(book, chapter int) ([]string, error) { return x.Books[book].Chapters[chapter].Paragraphs, nil }
	for i, words := range x.Lengths() {
		b := x.Books[i]
		titles := make([]string, len(b.Chapters))
		for c, chapter := range b.Chapters {
			titles[c] = chapter.Title
		}
		l.Books = append(l.Books, Book{b.ID, b.Title, b.Author, b.Year, b.Kind, b.Source, words, titles})
	}
	return l
}

type failure struct {
	Text string `json:"error"`
}

var offline = failure{"Не вдалося завантажити текст. Перевірте інтернет і спробуйте ще раз"}

// Ask answers a path after /api/ with a status and a value for JSON.
func (l *Library) Ask(path string, v url.Values) (int, any) {
	parts := strings.Split(path, "/")
	switch {
	case path == "books":
		return 200, map[string]any{"books": l.Books, "stats": l.Stats}
	case path == "search":
		return l.search(v)
	case path == "word":
		return l.word(v.Get("w"))
	case path == "quote":
		return l.quote()
	case len(parts) == 3 && parts[0] == "books" && parts[2] == "facts":
		if f, ok := l.Facts[parts[1]]; ok {
			return 200, f
		}
		return 404, failure{"Такої книги немає"}
	case len(parts) == 3 && parts[0] == "books":
		return l.chapter(parts[1], parts[2])
	}
	return 404, failure{"Такої сторінки немає"}
}

func (l *Library) search(v url.Values) (int, any) {
	q := v.Get("q")
	if utf8.RuneCountInString(q) > maxQuery {
		return 400, failure{"Задовгий запит: не більше ніж 300 літер"}
	}
	offset, err := strconv.Atoi(v.Get("offset"))
	if v.Get("offset") != "" && (err != nil || offset < 0 || offset > maxDepth) {
		return 400, failure{"Так далеко гортати не можна"}
	}
	start := time.Now()
	a := l.Index.Search(engine.Query{
		Text: q, Author: v.Get("author"), Book: v.Get("book"), Offset: offset, Limit: pageSize,
		Mode: engine.Mode{NoForms: v.Has("noforms"), NoTypos: v.Has("notypos"), NoOrder: v.Has("noorder")},
	})
	if a.Err != nil {
		return 503, offline
	}
	return 200, struct {
		engine.Answer
		Micros int64 `json:"micros"`
	}{a, (time.Since(start) - a.Waited).Microseconds()}
}

func (l *Library) word(word string) (int, any) {
	if u, ok := l.Index.Used(word); ok && len(word) < 100 {
		return 200, u
	}
	return 404, failure{"Такого слова в книгах немає"}
}

func (l *Library) chapter(id, number string) (int, any) {
	i := slices.IndexFunc(l.Books, func(b Book) bool { return b.ID == id })
	c, err := strconv.Atoi(number)
	if i < 0 || err != nil || c < 0 || c >= len(l.Books[i].Chapters) {
		return 404, failure{"Такого розділу немає"}
	}
	paragraphs, err := l.Text(i, c)
	if err != nil {
		return 503, offline
	}
	return 200, engine.Chapter{Title: l.Books[i].Chapters[c], Paragraphs: paragraphs}
}

// quote is a random passage to guess the book by.
func (l *Library) quote() (int, any) {
	for range 2000 {
		b := rand.IntN(len(l.Books))
		c := rand.IntN(len(l.Books[b].Chapters))
		paragraphs, err := l.Text(b, c)
		if err != nil {
			return 503, offline
		}
		if len(paragraphs) == 0 {
			continue
		}
		p := rand.IntN(len(paragraphs))
		if n := utf8.RuneCountInString(paragraphs[p]); n > 160 && n < 520 {
			return 200, map[string]any{"book": b, "chapter": c, "paragraph": p, "text": paragraphs[p]}
		}
	}
	return 404, failure{"Немає відповідної цитати"}
}
