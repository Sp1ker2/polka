// Package web is the HTTP side of the library.
package web

import (
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"polka/search/internal/engine"
)

type book struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Author   string   `json:"author"`
	Year     int      `json:"year"`
	Kind     string   `json:"kind"`
	Source   string   `json:"source"`
	Words    int      `json:"words"`
	Chapters []string `json:"chapters"`
}

type server struct {
	x     *engine.Index
	books []book
	byID  map[string]int
	facts map[string]json.RawMessage
}

const (
	maxQuery = 300
	pageSize = 10
	maxDepth = 200
)

// Handler serves the books. Facts are made by books/facts.py: a piece of JSON
// for every book, passed to the browser as it is.
func Handler(x *engine.Index, facts map[string]json.RawMessage) http.Handler {
	s := &server{x: x, byID: map[string]int{}, facts: facts}
	for i, b := range x.Books {
		words := 0
		titles := make([]string, len(b.Chapters))
		for c, chapter := range b.Chapters {
			titles[c] = chapter.Title
			for _, p := range chapter.Paragraphs {
				words += len(engine.Tokens(p))
			}
		}
		s.byID[b.ID] = i
		s.books = append(s.books, book{b.ID, b.Title, b.Author, b.Year, b.Kind, b.Source, words, titles})
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /api/books", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "max-age=300")
		write(w, map[string]any{"books": s.books, "stats": x.Stats()})
	})
	mux.HandleFunc("GET /api/search", s.search)
	mux.HandleFunc("GET /api/word", s.word)
	mux.HandleFunc("GET /api/quote", s.quote)
	mux.HandleFunc("GET /api/books/{id}/facts", s.about)
	mux.HandleFunc("GET /api/books/{id}/{chapter}", s.chapter)
	return mux
}

func write(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, text string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": text})
}

func (s *server) search(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query()
	q := v.Get("q")
	if utf8.RuneCountInString(q) > maxQuery {
		fail(w, http.StatusBadRequest, "Слишком длинный запрос: не больше 300 букв")
		return
	}
	offset, err := strconv.Atoi(v.Get("offset"))
	if v.Get("offset") != "" && (err != nil || offset < 0 || offset > maxDepth) {
		fail(w, http.StatusBadRequest, "Так далеко листать нельзя")
		return
	}
	start := time.Now()
	a := s.x.Search(engine.Query{
		Text: q, Author: v.Get("author"), Book: v.Get("book"), Offset: offset, Limit: pageSize,
		Mode: engine.Mode{NoForms: v.Has("noforms"), NoTypos: v.Has("notypos"), NoOrder: v.Has("noorder")},
	})
	write(w, struct {
		engine.Answer
		Micros int64 `json:"micros"`
	}{a, time.Since(start).Microseconds()})
}

func (s *server) word(w http.ResponseWriter, r *http.Request) {
	word := r.URL.Query().Get("w")
	if u, ok := s.x.Used(word); ok && len(word) < 100 {
		write(w, u)
		return
	}
	fail(w, http.StatusNotFound, "Такого слова в книгах нет")
}

func (s *server) about(w http.ResponseWriter, r *http.Request) {
	f, ok := s.facts[r.PathValue("id")]
	if !ok {
		fail(w, http.StatusNotFound, "Такой книги нет")
		return
	}
	write(w, f)
}

func (s *server) chapter(w http.ResponseWriter, r *http.Request) {
	i, ok := s.byID[r.PathValue("id")]
	c, err := strconv.Atoi(r.PathValue("chapter"))
	if !ok || err != nil || c < 0 || c >= len(s.x.Books[i].Chapters) {
		fail(w, http.StatusNotFound, "Такой главы нет")
		return
	}
	w.Header().Set("Cache-Control", "max-age=300")
	write(w, s.x.Books[i].Chapters[c])
}

// quote is a random passage to guess the book by.
func (s *server) quote(w http.ResponseWriter, _ *http.Request) {
	for range 2000 {
		b := rand.IntN(len(s.x.Books))
		c := rand.IntN(len(s.x.Books[b].Chapters))
		paragraphs := s.x.Books[b].Chapters[c].Paragraphs
		if len(paragraphs) == 0 {
			continue
		}
		p := rand.IntN(len(paragraphs))
		if n := utf8.RuneCountInString(paragraphs[p]); n > 160 && n < 520 {
			write(w, map[string]any{"book": b, "chapter": c, "paragraph": p, "text": paragraphs[p]})
			return
		}
	}
	fail(w, http.StatusNotFound, "Нет подходящей цитаты")
}
