package library

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"

	"polka/search/internal/engine"
)

type file struct {
	bytes.Buffer
	done func([]byte)
}

func (f *file) Close() error { f.done(f.Bytes()); return nil }

func pack(t *testing.T) (*Library, map[string][]byte) {
	long := strings.Repeat("Довга оповідка про кота. ", 2000) // nearly 90 kilobytes
	x, err := engine.New([]engine.Book{
		{ID: "a", Title: "Зима", Author: "Перший", Chapters: []engine.Chapter{
			{Title: "1", Paragraphs: []string{"Мороз і сонце.", "День чудовий, мороза немає."}},
			{Title: "2", Paragraphs: []string{long, "Кіт спить, мороз надворі. " + strings.Repeat("Тихо й темно. ", 14)}},
			{Title: "3", Paragraphs: []string{long, long, "Сонце сіло."}},
			{Title: "Порожньо"},
		}},
		{ID: "b", Title: "Літо", Author: "Другий", Chapters: []engine.Chapter{{Title: "1", Paragraphs: []string{"Сонце і кіт."}}}},
	}, strings.NewReader("мороз кіт сонце\nкота 1\nкіт 1\nмороз 0\nмороза 0\nсонце 2\n"))
	if err != nil {
		t.Fatal(err)
	}
	near := Open(x, map[string]json.RawMessage{"a": json.RawMessage(`{"people":[]}`)})
	files := map[string][]byte{}
	if err := Pack(near, func(name string) (io.WriteCloser, error) {
		return &file{done: func(b []byte) { files[name] = b }}, nil
	}); err != nil {
		t.Fatal(err)
	}
	return near, files
}

func unpack(t *testing.T, files map[string][]byte, get func(string) ([]byte, error)) *Library {
	var c Catalogue
	if err := json.Unmarshal(files[CatalogueName], &c); err != nil {
		t.Fatal(err)
	}
	l := Far(c, get)
	if err := l.Load(bytes.NewReader(files[IndexName])); err != nil {
		t.Fatal(err)
	}
	return l
}

func TestShelfIsTheListOfBooks(t *testing.T) {
	near, files := pack(t)
	_, want := body(near, "books", "")
	got := map[string]any{}
	if err := json.Unmarshal(files[ShelfName], &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v, %v", got, want, err)
	}
}

func body(l *Library, path, query string) (int, map[string]any) {
	v, _ := url.ParseQuery(query)
	code, a := l.Ask(path, v)
	raw, _ := json.Marshal(a)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	delete(out, "micros")
	return code, out
}

func TestFarLibraryAnswersTheSame(t *testing.T) {
	near, files := pack(t)
	if len(files) != 7 { // the shelf, three parts of the first book, one of the second
		t.Fatalf("%d files", len(files))
	}
	far := unpack(t, files, func(name string) ([]byte, error) { return files[name], nil })
	for _, q := range [][2]string{
		{"books", ""}, {"books/a/facts", ""}, {"books/b/facts", ""}, {"books/a/0", ""}, {"books/a/1", ""}, {"books/a/2", ""}, {"books/a/3", ""}, {"books/a/4", ""}, {"books/b/0", ""},
		{"search", "q=морос+і+сонцє"}, {"search", "q=кіт"}, {"search", "q=кіт+-мороз"}, {"search", `q="сонце+день"`}, {"search", "q=cjywt"}, {"search", "q=сонце&author=Другий"}, {"search", "q=зима"}, {"search", ""},
		{"word", "w=кота"}, {"word", "w=дім"}, {"nothing", ""},
	} {
		code, want := body(near, q[0], q[1])
		farCode, got := body(far, q[0], q[1])
		if code != farCode || !reflect.DeepEqual(got, want) {
			t.Errorf("%v: %d %v, want %d %v", q, farCode, got, code, want)
		}
	}
	if code, q := body(far, "quote", ""); code != 200 || !strings.HasPrefix(q["text"].(string), "Кіт спить") {
		t.Error(code, q)
	}
}

func TestLostConnection(t *testing.T) {
	_, files := pack(t)
	broken := true
	l := unpack(t, files, func(name string) ([]byte, error) {
		if broken {
			return nil, errors.New("offline")
		}
		return files[name], nil
	})
	for _, path := range []string{"search", "books/a/0", "quote"} {
		if code, a := body(l, path, "q=мороз"); code != 503 || a["error"] == nil {
			t.Error(path, code, a)
		}
	}
	broken = false
	if code, a := body(l, "search", "q=мороз"); code != 200 || len(a["results"].([]any)) == 0 {
		t.Error("did not try again", code, a)
	}
}

func TestPartIsBroughtOnce(t *testing.T) {
	_, files := pack(t)
	var lock sync.Mutex
	asked := map[string]int{}
	l := unpack(t, files, func(name string) ([]byte, error) {
		lock.Lock()
		defer lock.Unlock()
		asked[name]++
		return files[name], nil
	})
	var all sync.WaitGroup
	for range 20 {
		all.Go(func() { l.Ask("search", url.Values{"q": {"сонце"}}) })
	}
	all.Wait()
	for name, n := range asked {
		if n != 1 {
			t.Errorf("%s: %d times", name, n)
		}
	}
}

func TestDamagedIndex(t *testing.T) {
	_, files := pack(t)
	index := files[IndexName]
	var c Catalogue
	_ = json.Unmarshal(files[CatalogueName], &c)
	l := Far(c, nil)
	for i := 0; i < len(index); i += 1 + len(index)/300 { // cut anywhere
		if l.Load(bytes.NewReader(index[:i])) == nil {
			t.Fatalf("%d bytes of %d are enough", i, len(index))
		}
	}
	for i := range min(len(index), 600) { // spoiled: an error or a strange index, never a crash
		bad := bytes.Clone(index)
		bad[i] ^= 0xff
		_ = l.Load(bytes.NewReader(bad))
	}
}
