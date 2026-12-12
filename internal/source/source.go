// Package source measures files in the work tree and reads excerpts of them.
//
// All reads go through an os.Root opened at the repository top level, so a
// path containing "..", an absolute path or a symlink pointing outside the
// repository cannot escape it.
package source

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"path"
	"strings"
)

// MaxFileBytes is the largest file Strata will measure or excerpt.
const MaxFileBytes = 2 << 20

// Metrics describes the current size and shape of one file.
type Metrics struct {
	LOC        int // non-blank lines
	Complexity int // indentation complexity, see Measure
	Binary     bool
}

// Tree reads files below one root directory.
type Tree struct {
	root *os.Root
}

// Open opens the work tree at dir.
func Open(dir string) (*Tree, error) {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Tree{root: r}, nil
}

// Close releases the root handle.
func (t *Tree) Close() error { return t.root.Close() }

// ErrTooLarge is returned for files over MaxFileBytes.
var ErrTooLarge = errors.New("file too large")

// Measure counts non-blank lines and the indentation complexity of a file.
//
// Indentation complexity is the sum, over non-blank lines, of the number of
// logical indents (a tab, or the file's own space unit) at the start of the
// line. It is a language-neutral proxy for nesting that correlates well with cyclomatic
// complexity (Hindle et al., 2008) and costs one pass over the bytes.
func (t *Tree) Measure(name string) (Metrics, error) {
	data, err := t.read(name, MaxFileBytes)
	if err != nil {
		return Metrics{}, err
	}
	if isBinary(data) {
		return Metrics{Binary: true}, nil
	}
	var m Metrics
	type indent struct{ tabs, spaces int }
	var indents []indent
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64*1024), MaxFileBytes)
	for sc.Scan() {
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		m.LOC++
		tabs, spaces := leading(line)
		indents = append(indents, indent{tabs, spaces})
	}
	g := 0
	for _, in := range indents {
		g = gcd(g, in.spaces)
	}
	// The file's space unit is the gcd of its space indents, clamped to 2..8,
	// so two-space JavaScript and four-space Python score nesting equally.
	unit := min(max(g, 2), 8)
	for _, in := range indents {
		m.Complexity += in.tabs + in.spaces/unit
	}
	return m, nil
}

// Excerpt returns up to maxLines lines from the start of a text file.
func (t *Tree) Excerpt(name string, maxLines int) (string, bool, error) {
	data, err := t.read(name, MaxFileBytes)
	if err != nil {
		return "", false, err
	}
	if isBinary(data) {
		return "", false, errors.New("binary file")
	}
	lines := strings.SplitAfterN(string(data), "\n", maxLines+1)
	truncated := len(lines) > maxLines
	if truncated {
		lines = lines[:maxLines]
	}
	return strings.Join(lines, ""), truncated, nil
}

func (t *Tree) read(name string, limit int64) ([]byte, error) {
	// git paths are always slash-separated and relative.
	clean := path.Clean(name)
	if clean != name || path.IsAbs(clean) || strings.HasPrefix(clean, "../") || clean == ".." {
		return nil, os.ErrNotExist
	}
	f, err := t.root.Open(clean)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, os.ErrNotExist
	}
	if st.Size() > limit {
		return nil, ErrTooLarge
	}
	return io.ReadAll(io.LimitReader(f, limit))
}

func leading(line []byte) (tabs, spaces int) {
	for _, b := range line {
		switch b {
		case ' ':
			spaces++
		case '\t':
			tabs++
		default:
			return tabs, spaces
		}
	}
	return tabs, spaces
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// isBinary uses git's own heuristic: a NUL byte in the first 8000 bytes.
func isBinary(data []byte) bool {
	n := min(len(data), 8000)
	return bytes.IndexByte(data[:n], 0) >= 0
}
