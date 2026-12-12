// Package cloud is the hosted version of Strata: it analyses public GitHub
// repositories on request and caches the reports in Postgres.
//
// The flow is asynchronous because a clone can take tens of seconds:
//
//	POST /api/analyses          {"repo": "owner/name"}  -> 200 done | 202 queued
//	GET  /api/analyses/{o}/{n}                          -> status of the latest request
//	GET  /api/reports/{o}/{n}/{sha}                     -> the report, gzipped JSON
package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Status is where an analysis stands.
type Status string

const (
	Queued  Status = "queued"
	Running Status = "running"
	Done    Status = "done"
	Failed  Status = "failed"
)

type job struct {
	Repo     string    `json:"repo"`
	Head     string    `json:"head"`
	Status   Status    `json:"status"`
	Error    string    `json:"error,omitempty"`
	Position int       `json:"position,omitempty"` // place in the queue, 1 is next
	Updated  time.Time `json:"-"`
}

// Config tunes the service.
type Config struct {
	Analyzer       Analyzer
	Store          Store
	AllowedOrigins []string      // browser origins allowed to call the API (the frontend)
	Workers        int           // analyses run in parallel
	QueueSize      int           // pending analyses before new ones are refused
	JobTimeout     time.Duration // per analysis, clone included
	PerIPPerHour   int           // new analyses one client may start per hour
	Logger         *slog.Logger
}

// Service is the HTTP API plus its worker pool.
type Service struct {
	cfg     Config
	mu      sync.Mutex
	jobs    map[string]*job // keyed by repo; the latest request wins
	order   []*job          // queued jobs, oldest first
	queue   chan *job
	limiter *limiter
	origins map[string]bool
	mux     *http.ServeMux
}

// New starts the workers. They stop when ctx is cancelled.
func New(ctx context.Context, cfg Config) *Service {
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	s := &Service{
		cfg:     cfg,
		jobs:    map[string]*job{},
		queue:   make(chan *job, cfg.QueueSize),
		limiter: newLimiter(cfg.PerIPPerHour, time.Hour),
		origins: map[string]bool{},
		mux:     http.NewServeMux(),
	}
	for _, o := range cfg.AllowedOrigins {
		s.origins[strings.TrimSuffix(o, "/")] = true
	}
	s.mux.HandleFunc("POST /api/analyses", s.start)
	s.mux.HandleFunc("GET /api/analyses/{owner}/{name}", s.status)
	s.mux.HandleFunc("GET /api/reports/{owner}/{name}/{head}", s.report)
	s.mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	for range max(cfg.Workers, 1) {
		go s.work(ctx)
	}
	return s
}

func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	h.Set("Cross-Origin-Resource-Policy", "cross-origin")
	if origin := r.Header.Get("Origin"); origin != "" {
		if !s.origins[origin] {
			writeError(w, http.StatusForbidden, "origin not allowed")
			return
		}
		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Vary", "Origin")
		if r.Method == http.MethodOptions {
			h.Set("Access-Control-Allow-Methods", "GET, POST")
			h.Set("Access-Control-Allow-Headers", "Content-Type")
			h.Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Service) start(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Repo string `json:"repo"`
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "send JSON")
		return
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "send {\"repo\": \"owner/name\"}")
		return
	}
	repo, err := ParseRepo(body.Repo)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	head, err := s.cfg.Analyzer.Head(r.Context(), repo)
	if err != nil {
		writeError(w, http.StatusNotFound, ErrNotFound.Error())
		return
	}
	if _, err := s.cfg.Store.Get(r.Context(), repo, head); err == nil {
		writeJSON(w, http.StatusOK, job{Repo: repo, Head: head, Status: Done})
		return
	} else if !errors.Is(err, ErrMiss) {
		s.cfg.Logger.Error("store get", "repo", repo, "err", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if j, ok := s.jobs[repo]; ok && j.Head == head && (j.Status == Queued || j.Status == Running) {
		writeJSON(w, http.StatusAccepted, s.snapshot(j))
		return
	}
	if !s.limiter.allow(clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "too many new analyses from this address; try again within the hour")
		return
	}
	j := &job{Repo: repo, Head: head, Status: Queued, Updated: time.Now()}
	select {
	case s.queue <- j:
	default:
		writeError(w, http.StatusServiceUnavailable, "the analysis queue is full; try again in a few minutes")
		return
	}
	s.jobs[repo] = j
	s.order = append(s.order, j)
	writeJSON(w, http.StatusAccepted, s.snapshot(j))
}

func (s *Service) status(w http.ResponseWriter, r *http.Request) {
	repo, err := ParseRepo(r.PathValue("owner") + "/" + r.PathValue("name"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[repo]
	if !ok {
		writeError(w, http.StatusNotFound, "no analysis has been requested for this repository")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, s.snapshot(j))
}

func (s *Service) report(w http.ResponseWriter, r *http.Request) {
	repo, err := ParseRepo(r.PathValue("owner") + "/" + r.PathValue("name"))
	head := r.PathValue("head")
	if err != nil || !isSHA(head) {
		writeError(w, http.StatusBadRequest, "bad repository or commit")
		return
	}
	gz, err := s.cfg.Store.Get(r.Context(), repo, head)
	if errors.Is(err, ErrMiss) {
		writeError(w, http.StatusNotFound, "no report for this commit yet")
		return
	} else if err != nil {
		s.cfg.Logger.Error("store get", "repo", repo, "err", err)
		writeError(w, http.StatusInternalServerError, "could not read the report")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	// A report for a given commit never changes.
	w.Header().Set("Cache-Control", "public, max-age=86400, immutable")
	w.Header().Set("Vary", "Accept-Encoding, Origin")
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(gz)
		return
	}
	plain, err := gunzip(gz)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read the report")
		return
	}
	_, _ = w.Write(plain)
}

func (s *Service) work(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-s.queue:
			s.run(ctx, j)
		}
	}
}

func (s *Service) run(ctx context.Context, j *job) {
	s.setStatus(j, Running, "")
	ctx, cancel := context.WithTimeout(ctx, s.cfg.JobTimeout)
	defer cancel()
	start := time.Now()
	report, err := s.cfg.Analyzer.Analyze(ctx, j.Repo)
	if err == nil {
		var plain []byte
		if plain, err = json.Marshal(report); err == nil {
			var gz []byte
			if gz, err = gzipBytes(plain); err == nil {
				err = s.cfg.Store.Put(ctx, j.Repo, j.Head, gz)
			}
		}
	}
	if err != nil {
		s.cfg.Logger.Warn("analysis failed", "repo", j.Repo, "err", err, "took", time.Since(start))
		s.setStatus(j, Failed, userMessage(ctx, err))
		return
	}
	s.cfg.Logger.Info("analysed", "repo", j.Repo, "commits", report.Meta.Commits, "took", time.Since(start))
	s.setStatus(j, Done, "")
}

// userMessage keeps internal details (paths, git stderr) out of responses.
func userMessage(ctx context.Context, err error) string {
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return "the analysis took too long; this repository is better analysed locally with the strata CLI"
	case errors.Is(err, ErrTooBig), errors.Is(err, ErrNotFound):
		return err.Error()
	}
	return "the analysis failed; check that the repository is public and has commits"
}

func (s *Service) setStatus(j *job, st Status, msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j.Status, j.Error, j.Updated = st, msg, time.Now()
	if st != Queued {
		for i, q := range s.order {
			if q == j {
				s.order = append(s.order[:i], s.order[i+1:]...)
				break
			}
		}
	}
	// Forget finished jobs after a while; the report itself lives in the store.
	for repo, old := range s.jobs {
		if (old.Status == Done || old.Status == Failed) && time.Since(old.Updated) > time.Hour {
			delete(s.jobs, repo)
		}
	}
}

// snapshot copies a job with its queue position filled in. Callers hold s.mu.
func (s *Service) snapshot(j *job) job {
	c := *j
	for i, q := range s.order {
		if q == j {
			c.Position = i + 1
		}
	}
	return c
}

func isSHA(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// clientIP uses the first X-Forwarded-For hop, which Render's proxy sets to
// the connecting client. Without the header, the socket address is used.
// clientIP is the address the platform's proxy saw. The first
// X-Forwarded-For entry is whatever the client sent, so it is never used:
// Render's edge sets True-Client-IP, and otherwise the proxy appended the
// last entry.
func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("True-Client-IP")); ip != "" {
		return ip
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if i := strings.LastIndex(xff, ","); i >= 0 {
			return strings.TrimSpace(xff[i+1:])
		}
		return strings.TrimSpace(xff)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// limiter allows n events per key per window, with a fixed window per key.
type limiter struct {
	mu     sync.Mutex
	n      int
	window time.Duration
	seen   map[string][]time.Time
}

func newLimiter(n int, window time.Duration) *limiter {
	return &limiter{n: n, window: window, seen: map[string][]time.Time{}}
}

func (l *limiter) allow(key string) bool {
	if l.n <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	kept := l.seen[key][:0]
	for _, t := range l.seen[key] {
		if now.Sub(t) < l.window {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.n {
		l.seen[key] = kept
		return false
	}
	l.seen[key] = append(kept, now)
	if len(l.seen) > 10_000 { // bound memory under a flood of addresses
		for k, ts := range l.seen {
			if len(ts) == 0 || now.Sub(ts[len(ts)-1]) >= l.window {
				delete(l.seen, k)
			}
		}
	}
	return true
}
