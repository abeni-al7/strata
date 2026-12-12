// Command strata-cloud is the hosted API: it analyses public GitHub
// repositories on request and caches reports in Postgres.
//
// Configuration comes from the environment:
//
//	PORT              listen port (default 8080)
//	DATABASE_URL      Postgres connection string; without it reports are kept in memory
//	ALLOWED_ORIGINS   comma-separated browser origins allowed to call the API
//	GITHUB_TOKEN      optional, raises the GitHub API limit for size checks
//	WORK_DIR          scratch folder for clones (default: system temp)
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/abeni-al7/cool-proj/projects/strata/internal/cloud"
)

var version = "dev"

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	workDir := env("WORK_DIR", filepath.Join(os.TempDir(), "strata-cloud"))
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return err
	}

	var store cloud.Store = cloud.NewMemory()
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		pg, err := cloud.OpenPostgres(ctx, dsn)
		if err != nil {
			return err
		}
		defer pg.Close()
		store = pg
	} else {
		log.Warn("DATABASE_URL not set; reports are kept in memory only")
	}

	var origins []string
	for _, o := range strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}

	svc := cloud.New(ctx, cloud.Config{
		Analyzer: &cloud.GitAnalyzer{
			WorkDir: workDir, MaxCommits: 30_000, MaxSizeKB: 250_000,
			GitHubToken: os.Getenv("GITHUB_TOKEN"), Version: version,
			Client: &http.Client{Timeout: 10 * time.Second},
		},
		Store:          store,
		AllowedOrigins: origins,
		Workers:        1, // one clone at a time fits a small instance's memory and disk
		QueueSize:      10,
		JobTimeout:     3 * time.Minute,
		PerIPPerHour:   6,
		Logger:         log,
	})

	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           svc,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shut)
	}()
	log.Info("listening", "addr", srv.Addr, "origins", origins, "version", version)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
