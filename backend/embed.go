package main

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

// The built frontend is embedded into the binary, so one backend process
// serves both the API and the UI.
//
//go:embed all:ui/dist
var distFS embed.FS

// uiHandler serves the embedded frontend build. Unknown paths fall back to
// index.html so client-side routes such as /dashboard survive a refresh,
// and /api paths are excluded so API misses never answer with HTML.
func uiHandler() http.Handler {
	sub, err := fs.Sub(distFS, "ui/dist")

	if err != nil {
		// The embed pattern is fixed at compile time; reaching this means
		// the build itself is broken, not runtime data.
		panic(err)
	}

	fileServer := http.FileServerFS(sub)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)

			return
		}

		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)

			return
		}

		path := strings.TrimPrefix(r.URL.Path, "/")

		if path == "" {
			path = "index.html"
		}

		if _, err := fs.Stat(sub, path); err != nil {
			r.URL.Path = "/"
		}

		fileServer.ServeHTTP(w, r)
	})
}
