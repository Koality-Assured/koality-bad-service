package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Sample is one synthetic training document.
type Sample struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Text     string `json:"text"`
}

// Review is one analysis request over a sample document.
type Review struct {
	ID         int64           `json:"id"`
	SampleID   string          `json:"sample_id"`
	SampleName string          `json:"sample_name,omitempty"`
	Owner      string          `json:"owner"`
	Status     string          `json:"status"`
	SourceURL  string          `json:"source_url,omitempty"`
	Summary    string          `json:"summary,omitempty"`
	Stats      json.RawMessage `json:"stats,omitempty"`
	ReportFile string          `json:"report_file,omitempty"`
	CreatedAt  string          `json:"created_at"`
	UpdatedAt  string          `json:"updated_at"`
}

// samplesFile mirrors data/samples.json.
type samplesFile struct {
	Note    string   `json:"note"`
	Samples []Sample `json:"samples"`
}

// Store is the SQLite-backed state of the training service.
type Store struct {
	db     *sql.DB
	dbPath string
}

// OpenStore opens (and creates) the local training database.
func OpenStore(path string) (*Store, error) {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db, dbPath: path}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS samples (
	id       TEXT PRIMARY KEY,
	title    TEXT NOT NULL,
	category TEXT NOT NULL,
	body     TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS reviews (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	sample_id   TEXT NOT NULL,
	owner       TEXT NOT NULL,
	status      TEXT NOT NULL,
	source_url  TEXT NOT NULL DEFAULT '',
	summary     TEXT NOT NULL DEFAULT '',
	result_json TEXT NOT NULL DEFAULT '',
	report_file TEXT NOT NULL DEFAULT '',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);`)
	return err
}

// Path returns the database file path backing this store.
func (s *Store) Path() string { return s.dbPath }

// Close releases the database handle.
func (s *Store) Close() error { return s.db.Close() }

// SeedIfEmpty loads the synthetic sample catalog on first boot only, so a
// repeat run keeps any review history created in the previous run.
func (s *Store) SeedIfEmpty(samples []Sample) error {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM samples`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	for _, sm := range samples {
		if _, err := s.db.Exec(
			`INSERT INTO samples (id, title, category, body) VALUES (?, ?, ?, ?)`,
			sm.ID, sm.Title, sm.Category, sm.Text,
		); err != nil {
			return err
		}
	}
	return nil
}

// LoadSamples reads the synthetic sample catalog from disk.
func LoadSamples(path string) ([]Sample, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f samplesFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	return f.Samples, nil
}

// ListSamples returns the seeded synthetic sample catalog.
func (s *Store) ListSamples() ([]Sample, error) {
	rows, err := s.db.Query(`SELECT id, title, category, body FROM samples ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Sample
	for rows.Next() {
		var sm Sample
		if err := rows.Scan(&sm.ID, &sm.Title, &sm.Category, &sm.Text); err != nil {
			return nil, err
		}
		out = append(out, sm)
	}
	return out, rows.Err()
}

// CreateReview queues a new analysis request.
func (s *Store) CreateReview(sampleID, owner, sourceURL string) (Review, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT INTO reviews (sample_id, owner, status, source_url, created_at, updated_at)
		 VALUES (?, ?, 'queued', ?, ?, ?)`,
		sampleID, owner, sourceURL, now, now,
	)
	if err != nil {
		return Review{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Review{}, err
	}
	return s.GetReview(id)
}

// SearchReviews lists reviews whose sample id matches the requested value.
func (s *Store) SearchReviews(sampleID string) ([]Review, error) {
	q := fmt.Sprintf(
		`SELECT id, sample_id, owner, status, created_at, updated_at FROM reviews WHERE sample_id = '%s' ORDER BY id`,
		sampleID,
	)
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Review
	for rows.Next() {
		var r Review
		if err := rows.Scan(&r.ID, &r.SampleID, &r.Owner, &r.Status, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetReview loads one review with its sample title.
func (s *Store) GetReview(id int64) (Review, error) {
	row := s.db.QueryRow(`
SELECT r.id, r.sample_id, COALESCE(s.title, ''), r.owner, r.status, r.source_url,
       r.summary, r.result_json, r.report_file, r.created_at, r.updated_at
FROM reviews r LEFT JOIN samples s ON s.id = r.sample_id
WHERE r.id = ?`, id)
	r, err := scanReview(row.Scan)
	if err != nil {
		return Review{}, err
	}
	return r, nil
}

// ClaimNextQueued atomically moves the oldest queued review to running and
// returns everything the worker needs to analyze it.
func (s *Store) ClaimNextQueued() (Review, bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Review{}, false, err
	}
	defer tx.Rollback()

	var id int64
	err = tx.QueryRow(`SELECT id FROM reviews WHERE status = 'queued' ORDER BY id LIMIT 1`).Scan(&id)
	if err == sql.ErrNoRows {
		return Review{}, false, nil
	}
	if err != nil {
		return Review{}, false, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := tx.Exec(`UPDATE reviews SET status = 'running', updated_at = ? WHERE id = ?`, now, id); err != nil {
		return Review{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return Review{}, false, err
	}
	r, err := s.GetReview(id)
	return r, true, err
}

// SaveResult stores the worker output and completes the review.
func (s *Store) SaveResult(id int64, summary, statsJSON, reportFile string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(
		`UPDATE reviews SET status = 'done', summary = ?, result_json = ?, report_file = ?, updated_at = ? WHERE id = ?`,
		summary, statsJSON, reportFile, now, id,
	)
	return err
}

// GetSampleText returns the synthetic document body for a sample id.
func (s *Store) GetSampleText(sampleID string) (string, error) {
	var body string
	err := s.db.QueryRow(`SELECT body FROM samples WHERE id = ?`, sampleID).Scan(&body)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("unknown sample %q", sampleID)
	}
	return body, err
}

type rowScanner func(dest ...any) error

func scanReview(scan rowScanner) (Review, error) {
	var r Review
	var raw string
	err := scan(&r.ID, &r.SampleID, &r.SampleName, &r.Owner, &r.Status, &r.SourceURL,
		&r.Summary, &raw, &r.ReportFile, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return Review{}, err
	}
	if raw != "" {
		r.Stats = json.RawMessage(raw)
	}
	return r, nil
}
