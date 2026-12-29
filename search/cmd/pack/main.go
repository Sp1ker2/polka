// Pack prepares the files of the browser version: the catalogue, the index and
// the texts cut into small parts.
package main

import (
	"compress/gzip"
	"encoding/json"
	"flag"
	"io"
	"log"
	"os"
	"path/filepath"

	"polka/search/internal/engine"
	"polka/search/internal/library"
)

type packed struct {
	*gzip.Writer
	file *os.File
}

func (p packed) Close() error {
	if err := p.Writer.Close(); err != nil {
		return err
	}
	return p.file.Close()
}

func run(from, to string) error {
	x, err := engine.Open(from)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(from, "facts.json"))
	if err != nil {
		return err
	}
	var facts map[string]json.RawMessage
	if err := json.Unmarshal(raw, &facts); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(to, "text"), 0o755); err != nil {
		return err
	}
	return library.Pack(library.Open(x, facts), func(name string) (io.WriteCloser, error) {
		f, err := os.Create(filepath.Join(to, name+".gz"))
		if err != nil {
			return nil, err
		}
		w, err := gzip.NewWriterLevel(f, gzip.BestCompression)
		return packed{w, f}, err
	})
}

func main() {
	from := flag.String("books", "/data", "folder with the books")
	to := flag.String("to", "", "folder for the files")
	flag.Parse()
	if err := run(*from, *to); err != nil {
		log.Fatal(err)
	}
}
