// Package web is the HTTP side of the library.
package web

import (
	"encoding/json"
	"net/http"
	"strings"

	"polka/search/internal/library"
)

// Handler serves the books.
func Handler(l *library.Library) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /api/{path...}", func(w http.ResponseWriter, r *http.Request) {
		path := r.PathValue("path")
		code, v := l.Ask(path, r.URL.Query())
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if code == http.StatusOK && strings.HasPrefix(path, "books") && !strings.HasSuffix(path, "/facts") {
			w.Header().Set("Cache-Control", "max-age=300")
		}
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	})
	return mux
}
