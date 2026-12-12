package analysis

import (
	"testing"

	"github.com/abeni-al7/cool-proj/projects/strata/internal/gitlog"
)

func ch(path string, added int) gitlog.Change { return gitlog.Change{Path: path, Added: added} }

// history is newest first, like git log. HEAD time is t0.
const t0 = int64(1_800_000_000)

func fixture() Input {
	commits := []gitlog.Commit{
		{Hash: "c6", Time: t0, Author: "Ada", Changes: []gitlog.Change{ch("core.go", 5), ch("core_test.go", 5)}},
		{Hash: "c5", Time: t0 - 1*day, Author: "Ada", Changes: []gitlog.Change{ch("core.go", 5), ch("core_test.go", 5)}},
		{Hash: "c4", Time: t0 - 2*day, Author: "dependabot[bot]", Email: "49699333+dependabot[bot]@users.noreply.github.com", Changes: []gitlog.Change{ch("go.mod", 1)}},
		{Hash: "c3", Time: t0 - 3*day, Author: "Ada", Changes: []gitlog.Change{ch("core.go", 5), ch("core_test.go", 5)}},
		{Hash: "c2", Time: t0 - 10*day, Author: "Bob", Changes: []gitlog.Change{{Path: "core.go", OldPath: "old/core.go", Added: 1}}},
		{Hash: "c1", Time: t0 - 400*day, Author: "Cy", Changes: []gitlog.Change{ch("old/core.go", 200), ch("legacy.go", 300)}},
	}
	return Input{
		Repo: "demo", Head: "c6", Commits: commits, FilesTracked: 4,
		Files: []File{
			{Path: "core.go", LOC: 200, Complexity: 80},
			{Path: "core_test.go", LOC: 100, Complexity: 20},
			{Path: "go.mod", LOC: 10, Complexity: 0},
			{Path: "legacy.go", LOC: 300, Complexity: 40},
		},
	}
}

func TestBuild(t *testing.T) {
	r := Build(fixture(), DefaultOptions())

	if r.Meta.BotCommits != 1 || r.Meta.Commits != 6 {
		t.Fatalf("meta = %+v", r.Meta)
	}
	all := r.Variants["bots-excluded"].Windows["all"]
	if all.Commits != 5 {
		t.Errorf("bots-excluded all-time commits = %d, want 5", all.Commits)
	}
	top := all.Hotspots[0]
	if r.Files[top.File].Path != "core.go" {
		t.Errorf("top hotspot = %s, want core.go", r.Files[top.File].Path)
	}
	// rename: c1 touched old/core.go, which is core.go today -> 5 revisions
	if top.Revisions != 5 {
		t.Errorf("core.go revisions = %d, want 5 (rename not followed?)", top.Revisions)
	}
	for _, h := range all.Hotspots {
		if r.Files[h.File].Path == "go.mod" {
			t.Error("bot-only file go.mod should not appear when bots are excluded")
		}
	}
	if len(r.Variants["bots-included"].Windows["all"].Hotspots) != 4 {
		t.Error("bots-included should list go.mod too")
	}

	if len(all.Coupling) != 1 {
		t.Fatalf("coupling = %+v, want one pair", all.Coupling)
	}
	cp := all.Coupling[0]
	// core.go (5 revs) and core_test.go (3 revs) share 3 commits: 3 / 4 = 0.75
	if cp.Shared != 3 || cp.Degree != 0.75 {
		t.Errorf("coupling = %+v, want shared 3 degree 0.75", cp)
	}

	k := r.Variants["bots-excluded"].Knowledge
	var legacy Ownership
	for _, o := range k.Files {
		if r.Files[o.File].Path == "legacy.go" {
			legacy = o
		}
	}
	if r.Authors[legacy.Owner].Name != "Cy" || legacy.Status != Gone || !legacy.AtRisk {
		t.Errorf("legacy.go ownership = %+v, want Cy, gone, at risk", legacy)
	}
	if k.BusFactor < 1 {
		t.Errorf("bus factor = %d", k.BusFactor)
	}
	for _, c := range r.Commits {
		if len(c.Hash) > 10 {
			t.Errorf("hash not abbreviated: %s", c.Hash)
		}
	}
}

func TestTrend(t *testing.T) {
	cases := []struct {
		early, late int
		want        Trend
	}{{0, 3, Warming}, {1, 2, Steady}, {6, 3, Cooling}, {2, 0, Steady}, {4, 4, Steady}}
	for _, c := range cases {
		if got := trend(c.early, c.late); got != c.want {
			t.Errorf("trend(%d,%d) = %s, want %s", c.early, c.late, got, c.want)
		}
	}
}

func TestBusFactor(t *testing.T) {
	// author 0 knows three of four files: removing them orphans 3/4 > 1/2
	n, who := busFactor(map[int][]int{0: {0}, 1: {0}, 2: {0}, 3: {1}})
	if n != 1 || who[0] != 0 {
		t.Errorf("busFactor = %d %v, want 1 [0]", n, who)
	}
}

func TestIsBot(t *testing.T) {
	for _, name := range []string{"dependabot[bot]", "renovate-bot", "github-actions", "Mergify"} {
		if !IsBot(name, "") {
			t.Errorf("%s should be a bot", name)
		}
	}
	for _, name := range []string{"Abbot Smith", "Robert", "Ada Lovelace"} {
		if IsBot(name, "abbot@snyk.io") {
			t.Errorf("%s should not be a bot", name)
		}
	}
}
