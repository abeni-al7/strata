package gitlog

import (
	"strings"
	"testing"
)

func TestSplitRename(t *testing.T) {
	cases := []struct{ in, path, old string }{
		{"plain/file.go", "plain/file.go", ""},
		{"old.go => new.go", "new.go", "old.go"},
		{"src/{a => b}/f.go", "src/b/f.go", "src/a/f.go"},
		{"src/{ => b}/f.go", "src/b/f.go", "src/f.go"},
		{"src/{a => }/f.go", "src/f.go", "src/a/f.go"},
		{"{lib => pkg}/x.go", "pkg/x.go", "lib/x.go"},
	}
	for _, c := range cases {
		p, o := splitRename(c.in)
		if p != c.path || o != c.old {
			t.Errorf("splitRename(%q) = (%q, %q), want (%q, %q)", c.in, p, o, c.path, c.old)
		}
	}
}

func TestParse(t *testing.T) {
	log := recordSep + "aaa" + fieldSep + "1700000000" + fieldSep + "Ada" + fieldSep + "ada@x.io" + fieldSep + "Add parser\n" +
		"\n" +
		"10\t2\tparse.go\n" +
		"-\t-\tlogo.png\n" +
		recordSep + "bbb" + fieldSep + "1690000000" + fieldSep + "Bob" + fieldSep + "bob@x.io" + fieldSep + "Move: things\twith tab\n" +
		"\n" +
		"0\t0\t{old => new}/a.go\n"

	var got []Commit
	if err := Parse(strings.NewReader(log), func(c Commit) error { got = append(got, c); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d commits, want 2", len(got))
	}
	if got[0].Author != "Ada" || got[0].Time != 1700000000 || len(got[0].Changes) != 2 {
		t.Errorf("first commit parsed wrong: %+v", got[0])
	}
	if bin := got[0].Changes[1]; bin.Added != -1 || bin.Deleted != -1 {
		t.Errorf("binary change should be -1/-1, got %+v", bin)
	}
	if got[1].Subject != "Move: things\twith tab" {
		t.Errorf("subject with tab mangled: %q", got[1].Subject)
	}
	if r := got[1].Changes[0]; r.Path != "new/a.go" || r.OldPath != "old/a.go" {
		t.Errorf("rename parsed wrong: %+v", r)
	}
}

func TestParseRejectsBadHeader(t *testing.T) {
	err := Parse(strings.NewReader(recordSep+"only"+fieldSep+"two\n"), func(Commit) error { return nil })
	if err == nil {
		t.Fatal("want error for malformed header")
	}
}
