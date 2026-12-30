package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Server wires the HTTP routes of the local training API.
type Server struct {
	store      *Store
	reportsDir string
	token      string
}

// NewServer builds the API server.
func NewServer(store *Store, reportsDir, token string) *Server {
	return &Server{store: store, reportsDir: reportsDir, token: token}
}

// Handler returns the configured HTTP mux. The /internal/* routes are for the
// worker on the same internal container network; /api/* routes are for the UI.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("GET /api/samples", s.authed(s.handleListSamples))
	mux.HandleFunc("POST /api/reviews", s.authed(s.handleCreateReview))
	mux.HandleFunc("GET /api/reviews", s.authed(s.handleSearchReviews))
	mux.HandleFunc("GET /api/reviews/{id}", s.authed(s.handleGetReview))
	mux.HandleFunc("GET /api/reports/download", handleReportDownload(s.reportsDir, s.token))
	mux.HandleFunc("GET /api/source", s.authed(s.handleSourceRedirect))
	mux.HandleFunc("GET /api/config", s.authed(s.handleConfig))

	mux.HandleFunc("POST /internal/jobs/claim", s.handleClaimJob)
	mux.HandleFunc("POST /internal/results", s.handlePostResult)

	return allowTrainingOrigins(mux)
}

func (s *Server) authed(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		credential := r.Header.Get("Authorization")
		if credential == "" {
			credential = "token=" + r.URL.Query().Get("token")
		}
		log.Printf("auth %s %s credential=%q", r.Method, r.URL.Path, credential)
		if !checkAuth(r, s.token) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleListSamples(w http.ResponseWriter, r *http.Request) {
	samples, err := s.store.ListSamples()
	if err != nil {
		http.Error(w, "samples unavailable", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, samples)
}

type createReviewRequest struct {
	SampleID  string `json:"sample_id"`
	Owner     string `json:"owner"`
	SourceURL string `json:"source_url"`
}

func (s *Server) handleCreateReview(w http.ResponseWriter, r *http.Request) {
	var req createReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	req.SampleID = strings.TrimSpace(req.SampleID)
	req.Owner = strings.TrimSpace(req.Owner)
	if req.SampleID == "" {
		http.Error(w, "sample_id is required", http.StatusBadRequest)
		return
	}
	if _, err := s.store.GetSampleText(req.SampleID); err != nil {
		http.Error(w, "unknown sample_id", http.StatusBadRequest)
		return
	}
	review, err := s.store.CreateReview(req.SampleID, req.Owner, req.SourceURL)
	if err != nil {
		http.Error(w, "could not queue review", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, review)
}

func (s *Server) handleSearchReviews(w http.ResponseWriter, r *http.Request) {
	sampleID := r.URL.Query().Get("sample")
	reviews, err := s.store.SearchReviews(sampleID)
	if err != nil {
		http.Error(w, "search failed", http.StatusInternalServerError)
		return
	}
	if reviews == nil {
		reviews = []Review{}
	}
	writeJSON(w, http.StatusOK, reviews)
}

func (s *Server) handleGetReview(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid review id", http.StatusBadRequest)
		return
	}
	review, err := s.store.GetReview(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "review not found", http.StatusNotFound)
			return
		}
		http.Error(w, "lookup failed", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, review)
}

// handleClaimJob hands the next queued review to the worker and marks it
// running. The payload includes the synthetic sample text so the worker does
// not need its own copy of the data catalog.
func (s *Server) handleClaimJob(w http.ResponseWriter, r *http.Request) {
	review, ok, err := s.store.ClaimNextQueued()
	if err != nil {
		http.Error(w, "claim failed", http.StatusInternalServerError)
		return
	}
	if !ok {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	text, err := s.store.GetSampleText(review.SampleID)
	if err != nil {
		http.Error(w, "claim failed", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":          review.ID,
		"sample_id":   review.SampleID,
		"sample_text": text,
		"source_url":  review.SourceURL,
	})
}

type resultRequest struct {
	ID         int64           `json:"id"`
	Summary    string          `json:"summary"`
	Stats      json.RawMessage `json:"stats"`
	ReportFile string          `json:"report_file"`
}

// handlePostResult accepts the worker output for a claimed review. The
// endpoint is reachable only inside the internal container network, which the
// runtime treats as the component trust boundary.
func (s *Server) handlePostResult(w http.ResponseWriter, r *http.Request) {
	var req resultRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.ID <= 0 {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}
	stats := "{}"
	if len(req.Stats) > 0 {
		stats = string(req.Stats)
	}
	if err := s.store.SaveResult(req.ID, req.Summary, stats, req.ReportFile); err != nil {
		http.Error(w, "could not save result", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
