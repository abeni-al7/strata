// Package gitlog reads commit history from a local git repository.
//
// It shells out to the git binary with a fixed argument list (never a shell),
// and parses the --numstat output into Commit values. Renames are followed so
// a file's history survives being moved.
package gitlog

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
)

// Commit is one non-merge commit and the files it touched.
type Commit struct {
	Hash    string
	Time    int64 // author time, unix seconds
	Author  string
	Email   string
	Subject string
	Changes []Change
}

// Change is one file touched by a commit, with its line counts.
// Binary files have Added and Deleted set to -1.
type Change struct {
	Path    string
	OldPath string // set when the commit renamed the file
	Added   int
	Deleted int
}

// Record separators. git writes them verbatim from the --format string; they
// cannot appear in author names or subjects typed by humans.
const (
	recordSep = "\x1e"
	fieldSep  = "\x1f"
)

// Repo is a validated path to a git work tree.
type Repo struct {
	Root string // absolute path of the work tree top level
}

// Open checks that path is inside a git work tree and returns its top level.
func Open(ctx context.Context, path string) (*Repo, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	out, err := git(ctx, abs, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("%s is not a git repository: %w", abs, err)
	}
	return &Repo{Root: strings.TrimSpace(string(out))}, nil
}

// Head returns the full hash of HEAD.
func (r *Repo) Head(ctx context.Context) (string, error) {
	out, err := git(ctx, r.Root, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// TrackedFiles lists the files git tracks at HEAD's index.
func (r *Repo) TrackedFiles(ctx context.Context) ([]string, error) {
	out, err := git(ctx, r.Root, "ls-files", "-z")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, p := range bytes.Split(out, []byte{0}) {
		if len(p) > 0 {
			files = append(files, string(p))
		}
	}
	return files, nil
}

// Log streams up to maxCommits non-merge commits reachable from HEAD,
// newest first, calling fn for each.
func (r *Repo) Log(ctx context.Context, maxCommits int, fn func(Commit) error) error {
	args := []string{
		"-c", "core.quotepath=off",
		"log", "HEAD", "--no-merges", "--numstat", "-M",
		"--format=" + recordSep + "%H" + fieldSep + "%at" + fieldSep + "%aN" + fieldSep + "%aE" + fieldSep + "%s",
	}
	if maxCommits > 0 {
		args = append(args, fmt.Sprintf("--max-count=%d", maxCommits))
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = r.Root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	parseErr := Parse(stdout, fn)
	if parseErr != nil {
		// Stop git early; we no longer read its output.
		_ = cmd.Process.Kill()
		_, _ = io.Copy(io.Discard, stdout)
	}
	waitErr := cmd.Wait()
	if parseErr != nil {
		return parseErr
	}
	if waitErr != nil {
		return fmt.Errorf("git log: %w: %s", waitErr, strings.TrimSpace(stderr.String()))
	}
	return nil
}

// Parse reads `git log --numstat` output in the format Log requests.
func Parse(r io.Reader, fn func(Commit) error) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	var cur *Commit
	flush := func() error {
		if cur == nil {
			return nil
		}
		c := *cur
		cur = nil
		return fn(c)
	}
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, recordSep) {
			if err := flush(); err != nil {
				return err
			}
			c, err := parseHeader(line[len(recordSep):])
			if err != nil {
				return err
			}
			cur = &c
			continue
		}
		if line == "" || cur == nil {
			continue
		}
		ch, ok := parseNumstat(line)
		if ok {
			cur.Changes = append(cur.Changes, ch)
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return flush()
}

func parseHeader(s string) (Commit, error) {
	f := strings.SplitN(s, fieldSep, 5)
	if len(f) != 5 {
		return Commit{}, fmt.Errorf("malformed commit header %q", s)
	}
	var t int64
	if _, err := fmt.Sscan(f[1], &t); err != nil {
		return Commit{}, fmt.Errorf("bad timestamp in %q", s)
	}
	return Commit{Hash: f[0], Time: t, Author: f[2], Email: f[3], Subject: f[4]}, nil
}

// parseNumstat parses "added<TAB>deleted<TAB>path". Binary files show "-".
func parseNumstat(line string) (Change, bool) {
	parts := strings.SplitN(line, "\t", 3)
	if len(parts) != 3 {
		return Change{}, false
	}
	ch := Change{Added: atoiOr(parts[0], -1), Deleted: atoiOr(parts[1], -1)}
	ch.Path, ch.OldPath = splitRename(parts[2])
	return ch, true
}

// splitRename expands git's compact rename notation.
//
//	"a/{old => new}/f.go" -> ("a/new/f.go", "a/old/f.go")
//	"old.go => new.go"    -> ("new.go", "old.go")
//	"a/{ => b}/f.go"      -> ("a/b/f.go", "a/f.go")
func splitRename(p string) (path, old string) {
	if !strings.Contains(p, " => ") {
		return p, ""
	}
	open := strings.Index(p, "{")
	close := strings.LastIndex(p, "}")
	if open >= 0 && close > open {
		prefix, suffix := p[:open], p[close+1:]
		inner := strings.SplitN(p[open+1:close], " => ", 2)
		if len(inner) != 2 {
			return p, ""
		}
		return joinParts(prefix, inner[1], suffix), joinParts(prefix, inner[0], suffix)
	}
	halves := strings.SplitN(p, " => ", 2)
	return halves[1], halves[0]
}

// joinParts glues prefix/middle/suffix and collapses the double slash left
// when middle is empty ("a/" + "" + "/f.go").
func joinParts(prefix, middle, suffix string) string {
	if middle == "" {
		return strings.TrimSuffix(prefix, "/") + suffix
	}
	return prefix + middle + suffix
}

func atoiOr(s string, fallback int) int {
	n := 0
	if s == "" {
		return fallback
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return fallback
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// ErrNotGit is returned when git itself is missing.
var ErrNotGit = errors.New("git executable not found on PATH")

func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return nil, ErrNotGit
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}
