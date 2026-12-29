package main

import (
	"log"
	"net/http"
	"os"
)

// Config bundles the runtime settings for the local training API.
type Config struct {
	Addr        string
	DBPath      string
	ReportsDir  string
	SamplesPath string
	Token       string
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	cfg := Config{
		Addr:        envOr("API_ADDR", ":8080"),
		DBPath:      envOr("DB_PATH", "localbench-data/reviews.db"),
		ReportsDir:  envOr("REPORTS_DIR", "localbench-data/reports"),
		SamplesPath: envOr("SAMPLES_PATH", "../data/samples.json"),
		Token:       bearerToken(),
	}

	if err := run(cfg); err != nil {
		log.Fatal(err)
	}
}

func run(cfg Config) error {
	store, err := OpenStore(cfg.DBPath)
	if err != nil {
		return err
	}
	defer store.Close()

	samples, err := LoadSamples(cfg.SamplesPath)
	if err != nil {
		return err
	}
	if err := store.SeedIfEmpty(samples); err != nil {
		return err
	}

	srv := NewServer(store, cfg.ReportsDir, cfg.Token)
	log.Printf("local training API listening on %s", cfg.Addr)
	return http.ListenAndServe(cfg.Addr, srv.Handler())
}
