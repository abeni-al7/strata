// Package server serves the report and the frontend on a local port.
//
// The server is read-only and binds to loopback. Because any web page the
// user visits can make their browser send requests to 127.0.0.1, every
// request is checked: only GET and HEAD, a Host header naming this server
// (which defeats DNS rebinding), and no cross-site fetches.
package server

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/abeni-al7/cool-proj/projects/strata/internal/analysis"
)

// ExcerptLines is how much of a file the inspector and Gemini prompt can see.
const ExcerptLines = 300

// Excerpter reads the start of a tracked file. It is nil in modes that must
// not expose source code.
type Excerpter interface {
	Excerpt(name string, maxLines int) (text string, truncated bool, err error)
}

// Config is everything a Handler needs.
type Config struct {
	Report       *analysis.Report
	Static       fs.FS
	Source       Excerpter // optional
	AllowedHosts []string  // exact Host header values; empty allows any (only behind a trusted proxy)
}

type handler struct {
	cfg      Config
	plain    []byte
	gzipped  []byte
	tracked  map[string]bool
	allowed  map[string]bool
	files    http.Handler
	hasIndex bool
}

// New builds the HTTP handler.
func New(cfg Config) (http.Handler, error) {
	plain, err := json.Marshal(cfg.Report)
	if err != nil {
		return nil, err
	}
	var gz bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	if _, err := zw.Write(plain); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	h := &handler{
		cfg: cfg, plain: plain, gzipped: gz.Bytes(),
		tracked: map[string]bool{}, allowed: map[string]bool{},
		files: http.FileServerFS(cfg.Static),
	}
	for _, f := range cfg.Report.Files {
		h.tracked[f.Path] = true
	}
	for _, host := range cfg.AllowedHosts {
		h.allowed[strings.ToLower(host)] = true
	}
	_, err = fs.Stat(cfg.Static, "index.html")
	h.hasIndex = err == nil
	return h, nil
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	setSecurityHeaders(w.Header())
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if len(h.allowed) > 0 && !h.allowed[strings.ToLower(r.Host)] {
		http.Error(w, "unexpected host", http.StatusMisdirectedRequest)
		return
	}
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "cross-site request refused", http.StatusForbidden)
		return
	}

	switch r.URL.Path {
	case "/report.json":
		h.serveReport(w, r)
	case "/api/source":
		h.serveSource(w, r)
	case "/api/health":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	default:
		h.serveStatic(w, r)
	}
}

func (h *handler) serveReport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Accept-Encoding")
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(h.gzipped)
		return
	}
	_, _ = w.Write(h.plain)
}

type excerpt struct {
	Path      string `json:"path"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
}

func (h *handler) serveSource(w http.ResponseWriter, r *http.Request) {
	if h.cfg.Source == nil {
		http.Error(w, "source excerpts are not available in this mode", http.StatusNotFound)
		return
	}
	p := r.URL.Query().Get("path")
	// Only files the report already lists may be read. This allow-list is the
	// primary guard; source.Tree's os.Root is the second.
	if !h.tracked[p] {
		http.Error(w, "unknown file", http.StatusNotFound)
		return
	}
	text, truncated, err := h.cfg.Source.Excerpt(p, ExcerptLines)
	if err != nil {
		http.Error(w, "file could not be read", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(excerpt{Path: p, Text: text, Truncated: truncated})
}

// serveStatic serves built assets and falls back to index.html for any
// route without a file extension, so client-side routes survive a reload.
func (h *handler) serveStatic(w http.ResponseWriter, r *http.Request) {
	clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if clean != "" {
		if _, err := fs.Stat(h.cfg.Static, clean); err == nil {
			if strings.HasPrefix(clean, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			h.files.ServeHTTP(w, r)
			return
		} else if !errors.Is(err, fs.ErrNotExist) || path.Ext(clean) != "" {
			http.NotFound(w, r)
			return
		}
	}
	if !h.hasIndex {
		http.Error(w, "frontend not built: run `make web`", http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFileFS(w, r, h.cfg.Static, "index.html")
}

// CSP allows the page to talk to itself and, for the optional "Explain"
// feature, to Google's Gemini API directly from the browser.
const csp = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; " +
	"connect-src 'self' https://generativelanguage.googleapis.com; base-uri 'none'; form-action 'none'; frame-ancestors 'none'; object-src 'none'"

func setSecurityHeaders(h http.Header) {
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
}
