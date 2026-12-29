// Polka reads the books, builds the index and answers over HTTP.
package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"

	"polka/search/internal/engine"
	"polka/search/internal/library"
	"polka/search/internal/web"
)

func run() error {
	dir := cmp.Or(os.Getenv("BOOKS_DIR"), "/data")
	start := time.Now()
	x, err := engine.Open(dir)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "facts.json"))
	if err != nil {
		return err
	}
	var facts map[string]json.RawMessage
	if err := json.Unmarshal(raw, &facts); err != nil {
		return err
	}
	debug.FreeOSMemory() // building takes much more than keeping
	s := x.Stats()
	slog.Info("ready", "books", s.Books, "passages", s.Passages, "words", s.Words, "index_mb", s.Bytes>>20, "took", time.Since(start).Round(time.Millisecond))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{Addr: ":8000", Handler: web.Handler(library.Open(x, facts)), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 20 * time.Second}
	go func() {
		<-ctx.Done()
		end, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(end)
	}()
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("stopped", "error", err)
		os.Exit(1)
	}
}
