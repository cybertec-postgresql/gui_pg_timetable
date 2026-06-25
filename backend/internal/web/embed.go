// Package web serves the embedded single-page frontend. The Vite build writes
// into ./dist (see frontend/vite.config.ts); that directory is embedded so the
// whole product ships as one binary. Set FRONTEND_DIST to serve from disk in dev.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

// filesystem returns the dist files, from disk when frontendDist is set,
// otherwise from the embedded build.
func filesystem(frontendDist string) fs.FS {
	if frontendDist != "" {
		return os.DirFS(frontendDist)
	}
	sub, _ := fs.Sub(distFS, "dist")
	return sub
}

// Handler serves the SPA: a real file when it exists, otherwise index.html so
// client-side routes resolve. Requests under /api/ are never served here.
func Handler(frontendDist string) http.Handler {
	files := filesystem(frontendDist)
	fileServer := http.FileServer(http.FS(files))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p != "" {
			if f, err := files.Open(p); err == nil {
				f.Close()
				if strings.HasPrefix(r.URL.Path, "/assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		b, err := fs.ReadFile(files, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(b)
	})
}
