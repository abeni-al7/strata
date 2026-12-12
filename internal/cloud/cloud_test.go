package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abeni-al7/cool-proj/projects/strata/internal/analysis"
)

func TestParseRepo(t *testing.T) {
	ok := map[string]string{
		"expressjs/express":                "expressjs/express",
		"https://github.com/gin-gonic/gin": "gin-gonic/gin",
		"github.com/vercel/next.js.git":    "vercel/next.js",
		"HTTPS://GitHub.com/a/b/":          "a/b",
		" torvalds/subsurface-for-dirk ":   "torvalds/subsurface-for-dirk",
	}
	for in, want := range ok {
		if got, err := ParseRepo(in); err != nil || got != want {
			t.Errorf("ParseRepo(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{
		"", "express", "a/b/c", "https://gitlab.com/a/b", "http://169.254.169.254/latest", "../etc/passwd",
		"a/..", "-a/b", "a--b/c", "file:///etc/passwd", "a/b c", "owner/name;rm", "ext::sh -c id/x",
	} {
		if got, err := ParseRepo(bad); err == nil {
			t.Errorf("ParseRepo(%q) = %q, want error", bad, got)
		}
	}
}

type fakeAnalyzer struct {
	heads   map[string]string
	block   chan struct{}
	calls   int
	failErr error
}

func (f *fakeAnalyzer) Head(_ context.Context, repo string) (string, error) {
	if h, ok := f.heads[repo]; ok {
		return h, nil
	}
	return "", ErrNotFound
}

func (f *fakeAnalyzer) Analyze(ctx context.Context, repo string) (*analysis.Report, error) {
	f.calls++
	if f.block != nil {
		select {
		case <-f.block:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if f.failErr != nil {
		return nil, f.failErr
	}
	return &analysis.Report{Meta: analysis.Meta{Repo: repo}}, nil
}

const sha = "0123456789abcdef0123456789abcdef01234567"

func newService(t *testing.T, a *fakeAnalyzer, perHour int) (*Service, *Memory) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	store := NewMemory()
	s := New(ctx, Config{
		Analyzer: a, Store: store, AllowedOrigins: []string{"https://strata.example"},
		Workers: 1, QueueSize: 2, JobTimeout: 2 * time.Second, PerIPPerHour: perHour,
	})
	return s, store
}

func post(s http.Handler, repo string, mod ...func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/api/analyses", strings.NewReader(`{"repo":"`+repo+`"}`))
	req.Header.Set("Content-Type", "application/json")
	for _, m := range mod {
		m(req)
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

func get(s http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestAnalysisFlow(t *testing.T) {
	a := &fakeAnalyzer{heads: map[string]string{"o/r": sha}}
	s, _ := newService(t, a, 10)

	if rec := post(s, "o/r"); rec.Code != http.StatusAccepted {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	waitFor(t, func() bool { return strings.Contains(get(s, "/api/analyses/o/r").Body.String(), `"done"`) })

	rec := get(s, "/api/reports/o/r/"+sha)
	var r analysis.Report
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &r) != nil || r.Meta.Repo != "o/r" {
		t.Fatalf("report: %d %s", rec.Code, rec.Body)
	}

	// A second request for the same commit is served from the store.
	if rec := post(s, "o/r"); rec.Code != http.StatusOK || a.calls != 1 {
		t.Errorf("cached start: %d, analyses run %d", rec.Code, a.calls)
	}
}

func TestErrors(t *testing.T) {
	a := &fakeAnalyzer{heads: map[string]string{"o/r": sha, "o/bad": sha}, failErr: errors.New("exit status 128: /tmp/secret path")}
	s, _ := newService(t, a, 10)

	if rec := post(s, "not a repo"); rec.Code != 400 {
		t.Errorf("bad repo: %d", rec.Code)
	}
	if rec := post(s, "o/missing"); rec.Code != 404 {
		t.Errorf("missing repo: %d", rec.Code)
	}
	if rec := post(s, "o/bad", func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") }); rec.Code != 403 {
		t.Errorf("foreign origin: %d", rec.Code)
	}
	post(s, "o/bad")
	waitFor(t, func() bool { return strings.Contains(get(s, "/api/analyses/o/bad").Body.String(), `"failed"`) })
	if body := get(s, "/api/analyses/o/bad").Body.String(); strings.Contains(body, "/tmp") {
		t.Errorf("internal error leaked: %s", body)
	}
	if rec := get(s, "/api/reports/o/r/not-a-sha"); rec.Code != 400 {
		t.Errorf("bad sha: %d", rec.Code)
	}
}

func TestRateLimitAndQueue(t *testing.T) {
	a := &fakeAnalyzer{heads: map[string]string{"o/a": sha, "o/b": sha, "o/c": sha, "o/d": sha}, block: make(chan struct{})}
	defer close(a.block)
	s, _ := newService(t, a, 2)
	if post(s, "o/a").Code != 202 || post(s, "o/b").Code != 202 {
		t.Fatal("first two should be accepted")
	}
	if rec := post(s, "o/c"); rec.Code != http.StatusTooManyRequests {
		t.Errorf("third from same IP: %d", rec.Code)
	}
	// The same repository again does not count against the limit.
	if rec := post(s, "o/a"); rec.Code != 202 {
		t.Errorf("repeat of queued repo: %d", rec.Code)
	}
}

func TestCORSPreflight(t *testing.T) {
	s, _ := newService(t, &fakeAnalyzer{}, 1)
	req := httptest.NewRequest("OPTIONS", "/api/analyses", nil)
	req.Header.Set("Origin", "https://strata.example")
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != 204 || rec.Header().Get("Access-Control-Allow-Origin") != "https://strata.example" {
		t.Errorf("preflight: %d %v", rec.Code, rec.Header())
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met in time")
}

func TestClientIPIgnoresClaimedAddress(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("X-Forwarded-For", "10.0.0.1, 203.0.113.9")
	if got := clientIP(r); got != "203.0.113.9" {
		t.Fatalf("clientIP = %q, want the proxy-added hop", got)
	}
	r.Header.Set("True-Client-IP", "198.51.100.7")
	if got := clientIP(r); got != "198.51.100.7" {
		t.Fatalf("clientIP = %q, want True-Client-IP", got)
	}
}
