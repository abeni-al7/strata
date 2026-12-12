package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/abeni-al7/cool-proj/projects/strata/internal/analysis"
	"github.com/abeni-al7/cool-proj/projects/strata/internal/scan"
)

// GitHub's own rules: owners are alphanumeric with single hyphens, up to 39
// characters; repository names use letters, digits, '.', '-' and '_'.
var (
	ownerRe = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9]|-[A-Za-z0-9]){0,38}$`)
	nameRe  = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)
)

// ErrBadRepo is returned for anything that is not a public GitHub owner/name.
var ErrBadRepo = errors.New("enter a public GitHub repository as owner/name")

// ParseRepo accepts "owner/name", "github.com/owner/name" or a full
// https URL, and returns the canonical "owner/name". Nothing else is ever
// turned into a URL, which keeps the service from being pointed at internal
// hosts (SSRF) or at local paths.
func ParseRepo(s string) (string, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, "/")
	s = strings.TrimSuffix(s, ".git")
	for _, prefix := range []string{"https://github.com/", "http://github.com/", "github.com/", "https://www.github.com/", "www.github.com/"} {
		if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
			s = s[len(prefix):]
			break
		}
	}
	owner, name, ok := strings.Cut(s, "/")
	if !ok || !ownerRe.MatchString(owner) || !nameRe.MatchString(name) || name == "." || name == ".." {
		return "", ErrBadRepo
	}
	return owner + "/" + name, nil
}

// Analyzer turns a repository into a report. The real one clones from GitHub;
// tests use a fake.
type Analyzer interface {
	Head(ctx context.Context, repo string) (string, error)
	Analyze(ctx context.Context, repo string) (*analysis.Report, error)
}

// GitAnalyzer clones public repositories over HTTPS into a scratch folder.
type GitAnalyzer struct {
	WorkDir     string
	MaxCommits  int
	MaxSizeKB   int    // GitHub's reported repository size limit
	GitHubToken string // optional; raises the GitHub API rate limit for the size check
	Version     string
	Client      *http.Client
}

// ErrTooBig is returned for repositories over the size limit.
var ErrTooBig = errors.New("this repository is too large for the hosted version; run strata locally instead")

// checkSize asks GitHub for the repository's size before cloning. When the
// API is unavailable (rate limit, outage) the clone still runs, bounded by
// the job timeout.
func (g *GitAnalyzer) checkSize(ctx context.Context, repo string) error {
	if g.MaxSizeKB <= 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+repo, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "strata-cloud")
	if g.GitHubToken != "" {
		req.Header.Set("Authorization", "Bearer "+g.GitHubToken)
	}
	client := g.Client
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if res.StatusCode != http.StatusOK {
		return nil
	}
	var body struct {
		Size    int  `json:"size"`
		Private bool `json:"private"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); err != nil {
		return nil
	}
	if body.Private {
		return ErrNotFound
	}
	if body.Size > g.MaxSizeKB {
		return ErrTooBig
	}
	return nil
}

// ErrNotFound means GitHub has no public repository by that name.
var ErrNotFound = errors.New("no public GitHub repository with that name")

func (g *GitAnalyzer) Head(ctx context.Context, repo string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := g.git(ctx, "", "ls-remote", "--", url(repo), "HEAD")
	if err != nil {
		return "", ErrNotFound
	}
	sha, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\t")
	if len(sha) < 40 {
		return "", ErrNotFound
	}
	return sha, nil
}

func (g *GitAnalyzer) Analyze(ctx context.Context, repo string) (*analysis.Report, error) {
	dir, err := os.MkdirTemp(g.WorkDir, "clone-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)

	if err := g.checkSize(ctx, repo); err != nil {
		return nil, err
	}
	clone := filepath.Join(dir, "repo")
	// A full single-branch clone. A blobless clone looks cheaper, but
	// `git log --numstat` would then fetch every historical blob one by one.
	if _, err := g.git(ctx, dir, "clone", "--quiet", "--single-branch", "--no-tags",
		"--", url(repo), clone); err != nil {
		return nil, fmt.Errorf("clone failed: %w", err)
	}
	res, err := scan.Run(ctx, clone, scan.Options{MaxCommits: g.MaxCommits, Version: g.Version, Name: repo})
	if err != nil {
		return nil, err
	}
	res.Tree.Close()
	return res.Report, nil
}

func url(repo string) string { return "https://github.com/" + repo + ".git" }

// git runs with a locked-down environment: no prompts, no user or system
// config, no hooks, and HTTPS as the only allowed transport.
func (g *GitAnalyzer) git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	base := []string{
		"-c", "protocol.allow=never", "-c", "protocol.https.allow=always",
		"-c", "core.hooksPath=/dev/null", "-c", "credential.helper=",
		"-c", "http.lowSpeedLimit=1000", "-c", "http.lowSpeedTime=20",
	}
	cmd := exec.CommandContext(ctx, "git", append(base, args...)...)
	cmd.Dir = dir
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + g.WorkDir,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_ASKPASS=/bin/false",
	}
	return cmd.Output()
}
