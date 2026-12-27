package engine

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Open reads the books and the dictionary from a folder and builds the index.
func Open(dir string) (*Index, error) {
	file, unzip, err := open(filepath.Join(dir, "books.jsonl.gz"))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var books []Book
	in := json.NewDecoder(bufio.NewReaderSize(unzip, 1<<20))
	for {
		var b Book
		if err := in.Decode(&b); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	words, unzip, err := open(filepath.Join(dir, "words.gz"))
	if err != nil {
		return nil, err
	}
	defer words.Close()
	return New(books, unzip)
}

func open(path string) (*os.File, io.Reader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	r, err := gzip.NewReader(bufio.NewReader(f))
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return f, r, nil
}
