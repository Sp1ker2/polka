package web

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"polka/search/internal/engine"
	"polka/search/internal/library"
)

func TestAPI(t *testing.T) {
	x, err := engine.New([]engine.Book{{ID: "a", Title: "Книга", Author: "Автор", Chapters: []engine.Chapter{
		{Title: "Перший", Paragraphs: []string{"Мороз і сонце.", strings.Repeat("довга цитата ", 15)}},
	}}}, strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	h := Handler(library.Open(x, map[string]json.RawMessage{"a": json.RawMessage(`{"people":[]}`)}))
	for _, c := range []struct {
		path string
		code int
		has  string
	}{
		{"/healthz", 200, "ok"},
		{"/api/books", 200, `"chapters":["Перший"]`},
		{"/api/search?q=" + url.QueryEscape("морос"), 200, `{"t":"Мороз","hit":true}`},
		{"/api/search", 200, `"results":[]`},
		{"/api/search?offset=-1", 400, "error"},
		{"/api/search?offset=9999999", 400, "error"},
		{"/api/search?q=" + strings.Repeat("a", 301), 400, "error"},
		{"/api/books/a/0", 200, "Мороз і сонце."},
		{"/api/books/a/1", 404, "error"},
		{"/api/books/a/-1", 404, "error"},
		{"/api/books/a/facts", 200, "people"},
		{"/api/books/b/facts", 404, "error"},
		{"/api/word?w=" + url.QueryEscape("цитата"), 200, `"total":15`},
		{"/api/other", 404, "error"},
		{"/api/word?w=нема", 404, "error"},
		{"/api/quote", 200, "довга цитата"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", c.path, nil))
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.has) {
			t.Errorf("%s: %d %s", c.path, w.Code, w.Body)
		}
	}
}
