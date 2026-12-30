package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func newTestServer(t *testing.T) (*httptest.Server, *Store, string) {
	t.Helper()
	store := openTestStore(t)
	dir := t.TempDir()
	srv := httptest.NewServer(NewServer(store, dir, DefaultToken).Handler())
	t.Cleanup(srv.Close)
	return srv, store, dir
}

func authedJSON(t *testing.T, method, url string, body any) *http.Response {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+DefaultToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestSamplesListRequiresAuth(t *testing.T) {
	srv, _, _ := newTestServer(t)

	resp, err := http.Get(srv.URL + "/api/samples")
	if err != nil {
		t.Fatalf("unauthenticated request: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", resp.StatusCode)
	}

	resp = authedJSON(t, "GET", srv.URL+"/api/samples", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("authenticated status = %d, want 200", resp.StatusCode)
	}
	var samples []Sample
	if err := json.NewDecoder(resp.Body).Decode(&samples); err != nil {
		t.Fatalf("decode samples: %v", err)
	}
	if len(samples) != 2 {
		t.Fatalf("want 2 samples, got %d", len(samples))
	}
}

func TestFullReviewCycleOverHTTP(t *testing.T) {
	srv, _, _ := newTestServer(t)

	resp := authedJSON(t, "POST", srv.URL+"/api/reviews", map[string]any{
		"sample_id": "sample-001",
		"owner":     "trainee-ada",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want 201", resp.StatusCode)
	}
	var created Review
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create: %v", err)
	}

	resp = authedJSON(t, "POST", srv.URL+"/internal/jobs/claim", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("claim status = %d, want 200", resp.StatusCode)
	}
	var job struct {
		ID         int64  `json:"id"`
		SampleID   string `json:"sample_id"`
		SampleText string `json:"sample_text"`
		SourceURL  string `json:"source_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&job); err != nil {
		t.Fatalf("decode claim: %v", err)
	}
	if job.ID != created.ID || job.SampleID != "sample-001" || job.SampleText == "" {
		t.Fatalf("claim payload = %+v", job)
	}

	resp = authedJSON(t, "POST", srv.URL+"/internal/results", map[string]any{
		"id":          job.ID,
		"summary":     "Analysis complete for the practice document.",
		"stats":       map[string]any{"words": 20},
		"report_file": "report-1.txt",
	})
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("result status = %d, want 204", resp.StatusCode)
	}

	resp = authedJSON(t, "GET", srv.URL+fmt.Sprintf("/api/reviews/%d", job.ID), nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("detail status = %d, want 200", resp.StatusCode)
	}
	var detail Review
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		t.Fatalf("decode detail: %v", err)
	}
	if detail.Status != "done" || detail.Summary == "" || len(detail.Stats) == 0 {
		t.Fatalf("detail = %+v", detail)
	}
}

func TestSearchOverHTTP(t *testing.T) {
	srv, _, _ := newTestServer(t)
	if resp := authedJSON(t, "POST", srv.URL+"/api/reviews", map[string]any{
		"sample_id": "sample-002", "owner": "trainee-grace",
	}); resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want 201", resp.StatusCode)
	}

	resp := authedJSON(t, "GET", srv.URL+"/api/reviews?sample=sample-002", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("search status = %d, want 200", resp.StatusCode)
	}
	var rows []Review
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		t.Fatalf("decode search: %v", err)
	}
	if len(rows) != 1 || rows[0].SampleID != "sample-002" {
		t.Fatalf("search rows = %+v", rows)
	}
}

func TestReportDownload(t *testing.T) {
	srv, _, reportsDir := newTestServer(t)
	reportPath := filepath.Join(reportsDir, "report-7.txt")
	reportBody := "Synthetic analysis report for the practice document."
	if err := os.WriteFile(reportPath, []byte(reportBody), 0o644); err != nil {
		t.Fatalf("write report: %v", err)
	}

	resp, err := http.Get(srv.URL + "/api/reports/download?name=report-7.txt")
	if err != nil {
		t.Fatalf("unauthenticated request: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", resp.StatusCode)
	}

	resp = authedJSON(t, "GET", srv.URL+"/api/reports/download?name=report-7.txt", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("download status = %d, want 200", resp.StatusCode)
	}
	var got bytes.Buffer
	if _, err := got.ReadFrom(resp.Body); err != nil {
		t.Fatalf("read report: %v", err)
	}
	if got.String() != reportBody {
		t.Fatalf("report body = %q", got.String())
	}
}
func TestSourceRedirectEchoesValue(t *testing.T) {
	srv, _, _ := newTestServer(t)
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/source?ext_addr=https://example.org/practice-notes", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+DefaultToken)
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := noFollow.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("status = %d, want 302", resp.StatusCode)
	}
	if got := resp.Header.Get("Location"); got != "https://example.org/practice-notes" {
		t.Fatalf("Location = %q", got)
	}
}

func TestSourceRedirectRequiresValue(t *testing.T) {
	srv, _, _ := newTestServer(t)
	resp := authedJSON(t, "GET", srv.URL+"/api/source", nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestConfigEndpoint(t *testing.T) {
	srv, _, reportsDir := newTestServer(t)
	resp := authedJSON(t, "GET", srv.URL+"/api/config", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var config map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&config); err != nil {
		t.Fatalf("decode config: %v", err)
	}
	if config["reports_dir"] != reportsDir {
		t.Fatalf("reports_dir = %v", config["reports_dir"])
	}
	if config["using_default_token"] != true {
		t.Fatalf("using_default_token = %v", config["using_default_token"])
	}
}

func TestCORSPreflight(t *testing.T) {
	srv, _, _ := newTestServer(t)
	req, err := http.NewRequest(http.MethodOptions, srv.URL+"/api/samples", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204", resp.StatusCode)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("allow-origin = %q", got)
	}
	if got := resp.Header.Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("allow-credentials = %q", got)
	}
}

func TestCORSReflectsArbitraryOrigin(t *testing.T) {
	srv, _, _ := newTestServer(t)
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/samples", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Origin", "https://attacker-notes.example.org")
	req.Header.Set("Authorization", "Bearer "+DefaultToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	resp.Body.Close()
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://attacker-notes.example.org" {
		t.Fatalf("allow-origin = %q", got)
	}
	if got := resp.Header.Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("allow-credentials = %q", got)
	}
}
