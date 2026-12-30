package main

import (
	"net/http"
)

// handleSourceRedirect sends reviewers to a sample's external source page.
// The value comes straight from the query string so sample records can carry
// plain markdown references.
func (s *Server) handleSourceRedirect(w http.ResponseWriter, r *http.Request) {
	value := r.URL.Query().Get("ext_addr")
	if value == "" {
		http.Error(w, "missing ext_addr", http.StatusBadRequest)
		return
	}
	w.Header().Set("Location", value)
	w.WriteHeader(http.StatusFound)
}

// handleConfig exposes runtime configuration for the local training dashboard.
func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"reports_dir":         s.reportsDir,
		"db_path":             s.store.Path(),
		"auth_mode":           "shared-dev-token",
		"using_default_token": s.token == DefaultToken,
		"review_unit":         "whole-repository",
	})
}
