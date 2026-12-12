package cloud

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store keeps finished reports, gzipped JSON keyed by repository and HEAD.
type Store interface {
	Get(ctx context.Context, repo, head string) ([]byte, error) // gzipped JSON, or ErrMiss
	Put(ctx context.Context, repo, head string, gz []byte) error
}

// ErrMiss means no report is stored for that repository at that commit.
var ErrMiss = errors.New("report not cached")

const schema = `
create table if not exists reports (
	repo       text        not null,
	head       text        not null,
	report_gz  bytea       not null,
	created_at timestamptz not null default now(),
	primary key (repo, head)
);
create index if not exists reports_created_at on reports (created_at);
`

// Postgres is a Store backed by a Postgres database (Neon in production).
type Postgres struct{ pool *pgxpool.Pool }

// OpenPostgres connects and creates the table if needed.
func OpenPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	// The production role may only read and write rows, so the table is
	// created once by the database owner. Create it here only when missing,
	// which is what happens against a fresh local database.
	var exists bool
	if err := pool.QueryRow(ctx, `select to_regclass('public.reports') is not null`).Scan(&exists); err != nil {
		pool.Close()
		return nil, err
	}
	if !exists {
		if _, err := pool.Exec(ctx, schema); err != nil {
			pool.Close()
			return nil, fmt.Errorf("create reports table (run docs/schema.sql as the database owner): %w", err)
		}
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() { p.pool.Close() }

func (p *Postgres) Get(ctx context.Context, repo, head string) ([]byte, error) {
	var gz []byte
	err := p.pool.QueryRow(ctx, `select report_gz from reports where repo = $1 and head = $2`, repo, head).Scan(&gz)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrMiss
	}
	return gz, err
}

// Put stores a report and keeps only the three newest per repository.
func (p *Postgres) Put(ctx context.Context, repo, head string, gz []byte) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	if _, err := tx.Exec(ctx, `insert into reports (repo, head, report_gz) values ($1, $2, $3)
		on conflict (repo, head) do update set report_gz = excluded.report_gz, created_at = now()`, repo, head, gz); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `delete from reports where repo = $1 and head not in
		(select head from reports where repo = $1 order by created_at desc limit 3)`, repo); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Memory is an in-process Store for tests and for running without a database.
type Memory struct {
	mu sync.Mutex
	m  map[string][]byte
}

func NewMemory() *Memory { return &Memory{m: map[string][]byte{}} }

func (s *Memory) Get(_ context.Context, repo, head string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if gz, ok := s.m[repo+"@"+head]; ok {
		return gz, nil
	}
	return nil, ErrMiss
}

func (s *Memory) Put(_ context.Context, repo, head string, gz []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[repo+"@"+head] = gz
	return nil
}

func gzipBytes(b []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if _, err := zw.Write(b); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func gunzip(gz []byte) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return io.ReadAll(io.LimitReader(zr, 64<<20))
}
