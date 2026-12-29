package main

import (
	"errors"
	"path/filepath"
	"testing"

	"database/sql"
)

func testSamples() []Sample {
	return []Sample{
		{ID: "sample-001", Title: "Widget press batch 42 inspection notes", Category: "manufacturing",
			Text: "Shift lead notes for widget press batch 42. The third press station ran two degrees warmer than the training baseline."},
		{ID: "sample-002", Title: "Warehouse bay 7 cycle-count worksheet", Category: "logistics",
			Text: "Cycle count worksheet for warehouse bay 7. Pallet rows A through F were counted during the Tuesday practice window."},
	}
}

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := OpenStore(filepath.Join(t.TempDir(), "reviews.db"))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.SeedIfEmpty(testSamples()); err != nil {
		t.Fatalf("SeedIfEmpty: %v", err)
	}
	return s
}

func TestSeedIfEmptyIsIdempotent(t *testing.T) {
	s := openTestStore(t)
	if err := s.SeedIfEmpty(testSamples()); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	samples, err := s.ListSamples()
	if err != nil {
		t.Fatalf("ListSamples: %v", err)
	}
	if len(samples) != 2 {
		t.Fatalf("want 2 samples after reseed, got %d", len(samples))
	}
}

func TestCreateClaimResultCycle(t *testing.T) {
	s := openTestStore(t)

	review, err := s.CreateReview("sample-001", "trainee-ada", "")
	if err != nil {
		t.Fatalf("CreateReview: %v", err)
	}
	if review.Status != "queued" {
		t.Fatalf("new review status = %q, want queued", review.Status)
	}
	if review.SampleName != "Widget press batch 42 inspection notes" {
		t.Fatalf("sample name not joined: %q", review.SampleName)
	}

	claimed, ok, err := s.ClaimNextQueued()
	if err != nil || !ok {
		t.Fatalf("ClaimNextQueued: ok=%v err=%v", ok, err)
	}
	if claimed.ID != review.ID || claimed.Status != "running" {
		t.Fatalf("claimed review = %+v", claimed)
	}

	text, err := s.GetSampleText("sample-001")
	if err != nil || text == "" {
		t.Fatalf("GetSampleText: %v", err)
	}

	if err := s.SaveResult(review.ID, "Analysis complete for the practice document.", `{"words": 20}`, "report-1.txt"); err != nil {
		t.Fatalf("SaveResult: %v", err)
	}

	done, err := s.GetReview(review.ID)
	if err != nil {
		t.Fatalf("GetReview: %v", err)
	}
	if done.Status != "done" || done.Summary == "" || done.ReportFile != "report-1.txt" {
		t.Fatalf("completed review = %+v", done)
	}
}

func TestSearchBySample(t *testing.T) {
	s := openTestStore(t)
	if _, err := s.CreateReview("sample-001", "trainee-ada", ""); err != nil {
		t.Fatalf("CreateReview: %v", err)
	}
	if _, err := s.CreateReview("sample-002", "trainee-grace", ""); err != nil {
		t.Fatalf("CreateReview: %v", err)
	}

	rows, err := s.SearchReviews("sample-001")
	if err != nil {
		t.Fatalf("SearchReviews: %v", err)
	}
	if len(rows) != 1 || rows[0].SampleID != "sample-001" {
		t.Fatalf("search rows = %+v", rows)
	}
}

func TestGetUnknownReview(t *testing.T) {
	s := openTestStore(t)
	_, err := s.GetReview(999)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("want ErrNoRows, got %v", err)
	}
}

func TestClaimEmptyQueue(t *testing.T) {
	s := openTestStore(t)
	_, ok, err := s.ClaimNextQueued()
	if err != nil {
		t.Fatalf("ClaimNextQueued: %v", err)
	}
	if ok {
		t.Fatal("empty queue returned a review")
	}
}
