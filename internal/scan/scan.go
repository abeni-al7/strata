// Package scan runs the whole pipeline for one repository: read history,
// measure the files at HEAD, and build the report.
package scan

import (
	"context"
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/abeni-al7/cool-proj/projects/strata/internal/analysis"
	"github.com/abeni-al7/cool-proj/projects/strata/internal/gitlog"
	"github.com/abeni-al7/cool-proj/projects/strata/internal/source"
)

// Options control a scan.
type Options struct {
	MaxCommits int      // history cap; 0 means unlimited
	Exclude    []string // extra glob patterns, matched against the path and each of its directories
	Version    string
	Live       bool
	Name       string // display name; defaults to the repository folder name
}

// DefaultExcludes skips vendored, generated and lock files, which change
// often for reasons nobody needs to refactor.
var DefaultExcludes = []string{
	"vendor", "node_modules", "third_party", "dist", "build", ".yarn",
	"*.lock", "package-lock.json", "pnpm-lock.yaml", "go.sum", "Cargo.lock", "poetry.lock", "composer.lock",
	"CHANGELOG*", "CHANGES*", "History.md", "HISTORY*", "NEWS*", "AUTHORS*", "CONTRIBUTORS*",
	"*.min.js", "*.min.css", "*.map", "*.pb.go", "*_generated.go", "*.snap",
	"*.png", "*.jpg", "*.jpeg", "*.gif", "*.ico", "*.webp", "*.svg", "*.pdf", "*.woff", "*.woff2", "*.ttf",
}

// Result is a finished scan. Tree stays open for serving excerpts; the
// caller closes it.
type Result struct {
	Report *analysis.Report
	Tree   *source.Tree
	Root   string
}

// Run scans the repository at dir.
func Run(ctx context.Context, dir string, opt Options) (*Result, error) {
	repo, err := gitlog.Open(ctx, dir)
	if err != nil {
		return nil, err
	}
	head, err := repo.Head(ctx)
	if err != nil {
		return nil, fmt.Errorf("repository has no commits yet: %w", err)
	}
	tracked, err := repo.TrackedFiles(ctx)
	if err != nil {
		return nil, err
	}
	tree, err := source.Open(repo.Root)
	if err != nil {
		return nil, err
	}

	excludes := append(slicesClone(DefaultExcludes), opt.Exclude...)
	var files []analysis.File
	for _, p := range tracked {
		if Excluded(p, excludes) {
			continue
		}
		m, err := tree.Measure(p)
		if err != nil || m.Binary || m.LOC == 0 {
			continue // deleted in the work tree, too large, binary or empty
		}
		files = append(files, analysis.File{Path: p, LOC: m.LOC, Complexity: m.Complexity})
	}

	var commits []gitlog.Commit
	limit := opt.MaxCommits
	if limit > 0 {
		limit++ // read one extra to learn whether history was cut off
	}
	if err := repo.Log(ctx, limit, func(c gitlog.Commit) error {
		commits = append(commits, c)
		return nil
	}); err != nil {
		tree.Close()
		return nil, err
	}
	truncated := opt.MaxCommits > 0 && len(commits) > opt.MaxCommits
	if truncated {
		commits = commits[:opt.MaxCommits]
	}
	if len(commits) == 0 {
		tree.Close()
		return nil, fmt.Errorf("no non-merge commits found")
	}

	name := opt.Name
	if name == "" {
		name = filepath.Base(repo.Root)
	}
	report := analysis.Build(analysis.Input{
		Repo: name, Head: head, Version: opt.Version, Commits: commits,
		Files: files, FilesTracked: len(tracked), Truncated: truncated, Live: opt.Live,
	}, analysis.DefaultOptions())
	return &Result{Report: report, Tree: tree, Root: repo.Root}, nil
}

// Excluded reports whether a repository path matches any pattern, either as a
// whole or through one of its directory names or its base name.
func Excluded(p string, patterns []string) bool {
	parts := strings.Split(p, "/")
	for _, pat := range patterns {
		if ok, _ := path.Match(pat, p); ok {
			return true
		}
		for _, part := range parts {
			if ok, _ := path.Match(pat, part); ok {
				return true
			}
		}
	}
	return false
}

func slicesClone(s []string) []string { return append([]string(nil), s...) }
