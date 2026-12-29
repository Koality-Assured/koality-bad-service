package main

import (
	"net/http"
	"os"
	"path/filepath"
)

// handleReportDownload serves a worker-generated report file from the shared
// reports directory. Report names arrive as a query parameter so the bundled
// UI can offer plain "open report" links.
func handleReportDownload(reportsDir string, token string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r, token) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "missing name", http.StatusBadRequest)
			return
		}
		data, err := os.ReadFile(filepath.Join(reportsDir, name))
		if err != nil {
			http.Error(w, "report not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write(data)
	}
}
