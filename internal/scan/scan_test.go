package scan

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestExcluded(t *testing.T) {
	cases := map[string]bool{
		"vendor/x/y.go": true, "web/node_modules/a.js": true, "app/package-lock.json": true,
		"static/app.min.js": true, "src/main.go": false, "docs/vendoring.md": false,
	}
	for p, want := range cases {
		if got := Excluded(p, DefaultExcludes); got != want {
			t.Errorf("Excluded(%q) = %v, want %v", p, got, want)
		}
	}
}

// TestRunOnRealRepo builds a tiny repository with the git binary and scans it.
func TestRunOnRealRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Ada", "GIT_AUTHOR_EMAIL=ada@example.com",
			"GIT_COMMITTER_NAME=Ada", "GIT_COMMITTER_EMAIL=ada@example.com", "GIT_CONFIG_GLOBAL=/dev/null")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q", "-b", "main")
	body := "package a\n\nfunc F() {\n\tprintln(1)\n\tprintln(2)\n\tprintln(3)\n\tprintln(4)\n}\n"
	write("a/x.go", body)
	run("add", ".")
	run("commit", "-q", "-m", "first")
	run("mv", "a", "b")
	write("b/x.go", body+"\nfunc G() {}\n")
	run("add", ".")
	run("commit", "-q", "-m", "move and grow")

	res, err := Run(context.Background(), dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Tree.Close()
	r := res.Report
	if len(r.Files) != 1 || r.Files[0].Path != "b/x.go" {
		t.Fatalf("files = %+v", r.Files)
	}
	hs := r.Variants["bots-excluded"].Windows["all"].Hotspots
	if len(hs) != 1 || hs[0].Revisions != 2 {
		t.Fatalf("hotspots = %+v, want b/x.go with 2 revisions across the move", hs)
	}
}
