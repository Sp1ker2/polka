//go:build js && wasm

// Browser is the same library inside a page: it answers a web worker instead
// of the network and takes the files from it.
//
// The worker puts "polkaFiles" next to it: get(name) promises the bytes of a
// file, open(name) promises a reader of a stream. In return it gets "polka":
// ask(path, query) and prepare().
package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"runtime/debug"
	"sync"
	"syscall/js"

	"polka/search/internal/library"
)

func await(promise js.Value) (js.Value, error) {
	type result struct {
		value js.Value
		err   error
	}
	done := make(chan result, 1)
	good := js.FuncOf(func(_ js.Value, args []js.Value) any { done <- result{value: args[0]}; return nil })
	bad := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- result{err: errors.New(args[0].Call("toString").String())}
		return nil
	})
	defer good.Release()
	defer bad.Release()
	promise.Call("then", good, bad)
	r := <-done
	return r.value, r.err
}

// promise runs f and gives its result to JavaScript.
func promise(f func() (any, error)) js.Value {
	var start js.Func
	start = js.FuncOf(func(_ js.Value, args []js.Value) any {
		start.Release()
		go func() {
			if v, err := f(); err != nil {
				args[1].Invoke(js.Global().Get("Error").New(err.Error()))
			} else {
				args[0].Invoke(v)
			}
		}()
		return nil
	})
	return js.Global().Get("Promise").New(start)
}

func bytes(v js.Value) []byte {
	b := make([]byte, v.Length())
	js.CopyBytesToGo(b, v)
	return b
}

func get(name string) ([]byte, error) {
	v, err := await(js.Global().Get("polkaFiles").Call("get", name))
	if err != nil {
		return nil, err
	}
	return bytes(v), nil
}

// stream reads what comes from a JavaScript reader.
type stream struct {
	from js.Value
	rest []byte
}

func (s *stream) Read(p []byte) (int, error) {
	for len(s.rest) == 0 {
		v, err := await(s.from.Call("read"))
		if err != nil {
			return 0, err
		}
		if v.Get("done").Bool() {
			return 0, io.EOF
		}
		s.rest = bytes(v.Get("value"))
	}
	n := copy(p, s.rest)
	s.rest = s.rest[n:]
	return n, nil
}

var (
	books   *library.Library
	loading sync.Mutex
)

// prepare brings the index once. After a failure the next call tries again.
func prepare() error {
	loading.Lock()
	defer loading.Unlock()
	if books.Index != nil {
		return nil
	}
	from, err := await(js.Global().Get("polkaFiles").Call("open", library.IndexName))
	if err != nil {
		return err
	}
	defer debug.FreeOSMemory()
	return books.Load(&stream{from: from})
}

func ask(path, query string) (any, error) {
	v, err := url.ParseQuery(query)
	if err != nil {
		return nil, err
	}
	if path == "search" || path == "word" {
		if err := prepare(); err != nil {
			return nil, err
		}
	}
	code, answer := books.Ask(path, v)
	body, err := json.Marshal(answer)
	return map[string]any{"code": code, "body": string(body)}, err
}

func main() {
	debug.SetGCPercent(40) // a phone has more time than memory
	raw, err := get(library.CatalogueName)
	var c library.Catalogue
	if err == nil {
		err = json.Unmarshal(raw, &c)
	}
	if err != nil {
		js.Global().Get("polkaFiles").Call("failed", err.Error())
		return
	}
	books = library.Far(c, get)
	js.Global().Set("polka", map[string]any{
		"ask": js.FuncOf(func(_ js.Value, args []js.Value) any {
			path, query := args[0].String(), args[1].String()
			return promise(func() (any, error) { return ask(path, query) })
		}),
		"prepare": js.FuncOf(func(js.Value, []js.Value) any {
			return promise(func() (any, error) { return nil, prepare() })
		}),
	})
	js.Global().Get("polkaFiles").Call("started")
	select {}
}
