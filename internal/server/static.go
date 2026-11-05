package server

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

//go:embed all:dist
var embeddedFS embed.FS

// StaticServer handles serving the single-page application frontend.
type StaticServer struct {
	distFS fs.FS
}

// NewStaticServer creates a static server pointing to embedded assets or a local directory.
func NewStaticServer(distFS fs.FS) *StaticServer {
	if distFS == nil {
		if sub, err := fs.Sub(embeddedFS, "dist"); err == nil {
			distFS = sub
		}
	}
	return &StaticServer{distFS: distFS}
}

func (s *StaticServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		path = "index.html"
	}

	// Try from embedded filesystem if available
	if s.distFS != nil {
		if f, err := s.distFS.Open(path); err == nil {
			_ = f.Close()
			http.FileServer(http.FS(s.distFS)).ServeHTTP(w, r)
			return
		}
		// SPA fallback: serve index.html for client-side routing
		if indexFile, err := s.distFS.Open("index.html"); err == nil {
			_ = indexFile.Close()
			r.URL.Path = "/"
			http.FileServer(http.FS(s.distFS)).ServeHTTP(w, r)
			return
		}
	}

	// Fallback to local web/dist folder if exists
	localDist := filepath.Join("web", "dist")
	if info, err := os.Stat(localDist); err == nil && info.IsDir() {
		targetFile := filepath.Join(localDist, filepath.FromSlash(path))
		if _, err := os.Stat(targetFile); os.IsNotExist(err) {
			targetFile = filepath.Join(localDist, "index.html")
		}
		http.ServeFile(w, r, targetFile)
		return
	}

	// Fallback if assets are not compiled
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`<!DOCTYPE html>
<html>
<head><title>SchemaGuard Studio</title></head>
<body style="font-family: sans-serif; padding: 2rem; background: #0f172a; color: #f8fafc;">
  <h1>SchemaGuard Studio</h1>
  <p>Backend API is active.</p>
  <p><a href="/api/health" style="color: #38bdf8;">API Health Check</a> | <a href="/api/demos" style="color: #38bdf8;">Demo Scenarios API</a></p>
</body>
</html>`))
}
