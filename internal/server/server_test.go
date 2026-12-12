package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/abeni-al7/cool-proj/projects/strata/internal/analysis"
)

type fakeSource map[string]string

func (f fakeSource) Excerpt(name string, _ int) (string, bool, error) { return f[name], false, nil }

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	h, err := New(Config{
		Report:       &analysis.Report{Files: []analysis.File{{Path: "main.go"}}},
		Static:       fstest.MapFS{"index.html": {Data: []byte("<!doctype html>app")}, "assets/a.js": {Data: []byte("x")}},
		Source:       fakeSource{"main.go": "package main", ".env": "SECRET=1"},
		AllowedHosts: []string{"127.0.0.1:7317"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func do(h http.Handler, method, target string, mod func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	req.Host = "127.0.0.1:7317"
	if mod != nil {
		mod(req)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestGuards(t *testing.T) {
	h := newTestHandler(t)
	cases := []struct {
		name   string
		method string
		target string
		mod    func(*http.Request)
		want   int
	}{
		{"report", "GET", "/report.json", nil, 200},
		{"tracked source", "GET", "/api/source?path=main.go", nil, 200},
		{"untracked source", "GET", "/api/source?path=.env", nil, 404},
		{"traversal", "GET", "/api/source?path=../../etc/passwd", nil, 404},
		{"post refused", "POST", "/report.json", nil, 405},
		{"rebinding host", "GET", "/report.json", func(r *http.Request) { r.Host = "evil.example:7317" }, 421},
		{"cross-site", "GET", "/report.json", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, 403},
		{"spa fallback", "GET", "/hotspots", nil, 200},
		{"missing asset", "GET", "/assets/nope.js", nil, 404},
	}
	for _, c := range cases {
		rec := do(h, c.method, c.target, c.mod)
		if rec.Code != c.want {
			t.Errorf("%s: status %d, want %d", c.name, rec.Code, c.want)
		}
		if rec.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s: missing CSP", c.name)
		}
	}
}

func TestReportGzip(t *testing.T) {
	rec := do(newTestHandler(t), "GET", "/report.json", func(r *http.Request) { r.Header.Set("Accept-Encoding", "gzip, br") })
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Error("report should be gzipped when accepted")
	}
	plain := do(newTestHandler(t), "GET", "/report.json", nil)
	if !strings.HasPrefix(plain.Body.String(), `{"meta"`) {
		t.Errorf("plain body = %.40q", plain.Body.String())
	}
}

func TestNoSourceMode(t *testing.T) {
	h, _ := New(Config{Report: &analysis.Report{Files: []analysis.File{{Path: "main.go"}}}, Static: fstest.MapFS{}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/source?path=main.go", nil))
	if rec.Code != 404 {
		t.Errorf("source must be unavailable without an Excerpter, got %d", rec.Code)
	}
}
