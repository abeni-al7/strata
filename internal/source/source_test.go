package source

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMeasureAndEscape(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n\nfunc f() {\n\tif x {\n\t\treturn\n\t}\n}\n"), 0o644))
	must(t, os.WriteFile(filepath.Join(dir, "bin.dat"), []byte{1, 0, 2}, 0o644))
	must(t, os.WriteFile(filepath.Join(outside, "secret"), []byte("nope\n"), 0o644))
	must(t, os.Symlink(filepath.Join(outside, "secret"), filepath.Join(dir, "link")))

	tree, err := Open(dir)
	must(t, err)
	defer tree.Close()

	m, err := tree.Measure("a.go")
	must(t, err)
	// lines: package(0) func(0) if(1) return(2) }(1) }(0) => 6 LOC, complexity 4
	if m.LOC != 6 || m.Complexity != 4 {
		t.Errorf("Measure = %+v, want LOC 6, Complexity 4", m)
	}
	if m, _ := tree.Measure("bin.dat"); !m.Binary {
		t.Error("bin.dat should be binary")
	}

	for _, bad := range []string{"../" + filepath.Base(outside) + "/secret", "/etc/passwd", "link", "./a.go", "a/../a.go"} {
		if _, _, err := tree.Excerpt(bad, 10); err == nil {
			t.Errorf("Excerpt(%q) should fail", bad)
		}
	}
}

func TestTwoSpaceIndent(t *testing.T) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "a.js"), []byte("function f() {\n  if (x) {\n    return 1\n  }\n}\n"), 0o644))
	tree, err := Open(dir)
	must(t, err)
	defer tree.Close()
	m, err := tree.Measure("a.js")
	must(t, err)
	if m.Complexity != 4 { // 0 + 1 + 2 + 1 + 0
		t.Errorf("complexity = %d, want 4", m.Complexity)
	}
}

func TestExcerptTruncates(t *testing.T) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "f.txt"), []byte("1\n2\n3\n4\n"), 0o644))
	tree, err := Open(dir)
	must(t, err)
	defer tree.Close()
	got, truncated, err := tree.Excerpt("f.txt", 2)
	must(t, err)
	if got != "1\n2\n" || !truncated {
		t.Errorf("Excerpt = %q, %v", got, truncated)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
