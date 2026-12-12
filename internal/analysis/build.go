package analysis

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/abeni-al7/cool-proj/projects/strata/internal/gitlog"
)

const day = int64(24 * 60 * 60)

// Input is what Build needs. Commits must be newest first, as git log emits them.
type Input struct {
	Repo         string
	Head         string
	Version      string
	Commits      []gitlog.Commit
	Files        []File // files at HEAD that were measured
	FilesTracked int
	Truncated    bool
	Live         bool
}

// Options tune the thresholds. The defaults follow Tornhill's Code Maat.
type Options struct {
	MaxChangeset  int     // commits touching more files are ignored for coupling (bulk renames, formatting)
	MinShared     int     // a pair needs at least this many shared commits
	MinDegree     float64 // and at least this coupling degree
	MaxCouplings  int     // keep the strongest N pairs per window
	RecentPerFile int     // commits listed per file in the inspector
	KnowerShare   float64 // share of added lines that makes an author a "knower" of a file
	AtRiskShare   float64 // owner share above which a quiet owner puts a file at risk
	MaxBuckets    int     // activity sparkline resolution
}

// DefaultOptions returns the thresholds Strata ships with.
func DefaultOptions() Options {
	return Options{
		MaxChangeset:  30,
		MinShared:     3,
		MinDegree:     0.3,
		MaxCouplings:  400,
		RecentPerFile: 8,
		KnowerShare:   0.25,
		AtRiskShare:   0.75,
		MaxBuckets:    104,
	}
}

// Window names, in the order the UI offers them.
var WindowNames = []string{"90d", "1y", "all"}

// change is a commit's effect on one file present at HEAD.
type change struct {
	file           int
	added, deleted int
}

// commit is a gitlog.Commit reduced to what analysis needs.
type commit struct {
	src     int // index into Input.Commits
	time    int64
	author  int
	bot     bool
	touched int // all files touched, including ones gone at HEAD
	changes []change
}

var (
	botName  = regexp.MustCompile(`(?i)(\[bot\]|\bbot\b|-bot\b|dependabot|renovate|github-actions|greenkeeper|snyk-bot|semantic-release-bot|pre-commit-ci|mergify|allcontributors|imgbot|codecov)`)
	botEmail = regexp.MustCompile(`(?i)(\[bot\]@|[-_.]bot@|^bot@)`)
)

// IsBot reports whether an author looks like an automated account. Names are
// matched against known bots; emails only by their bot suffix, because people
// who work at those companies commit from the same domains.
func IsBot(name, email string) bool {
	return botName.MatchString(name) || botEmail.MatchString(email)
}

// Build runs every analysis and assembles the report.
func Build(in Input, opt Options) *Report {
	fileIdx := make(map[string]int, len(in.Files))
	for i, f := range in.Files {
		fileIdx[f.Path] = i
	}

	authors, commits := normalise(in.Commits, fileIdx)

	r := &Report{
		Meta: Meta{
			Repo:          in.Repo,
			Head:          in.Head,
			Commits:       len(commits),
			Truncated:     in.Truncated,
			FilesTracked:  in.FilesTracked,
			FilesAnalysed: len(in.Files),
			Live:          in.Live,
			Version:       in.Version,
		},
		Files:    in.Files,
		Authors:  authors,
		Variants: map[string]*Variant{},
		Commits:  []CommitRef{},
	}
	for i, c := range commits {
		if c.bot {
			r.Meta.BotCommits++
		}
		if i == 0 || c.time > r.Meta.HeadTime {
			r.Meta.HeadTime = c.time
		}
		if i == 0 || c.time < r.Meta.FirstTime {
			r.Meta.FirstTime = c.time
		}
	}

	humans := slices.DeleteFunc(slices.Clone(commits), func(c commit) bool { return c.bot })
	referenced := map[int]bool{}
	r.Variants["bots-excluded"] = buildVariant(humans, r, opt, referenced)
	r.Variants["bots-included"] = buildVariant(commits, r, opt, referenced)

	// Only commits some file lists as recent are exported, renumbered densely.
	srcs := make([]int, 0, len(referenced))
	for s := range referenced {
		srcs = append(srcs, s)
	}
	slices.Sort(srcs)
	renumber := make(map[int]int, len(srcs))
	for i, s := range srcs {
		renumber[s] = i
		c := in.Commits[s]
		r.Commits = append(r.Commits, CommitRef{
			Hash:    abbrev(c.Hash),
			Time:    c.Time,
			Author:  commits[s].author, // normalise keeps one commit per raw commit, in order
			Subject: c.Subject,
		})
	}
	for _, v := range r.Variants {
		for f, list := range v.Recent {
			for i, s := range list {
				list[i] = renumber[s]
			}
			v.Recent[f] = list
		}
	}
	return r
}

// normalise resolves renames to HEAD paths, merges authors by name and drops
// files that no longer exist.
func normalise(raw []gitlog.Commit, fileIdx map[string]int) ([]Author, []commit) {
	alias := map[string]string{} // old path -> newer path
	resolve := func(p string) string {
		for range 64 { // rename chains are short; the bound guards against cycles
			next, ok := alias[p]
			if !ok || next == p {
				return p
			}
			p = next
		}
		return p
	}

	authorIdx := map[string]int{}
	var authors []Author
	commits := make([]commit, 0, len(raw))

	for i, rc := range raw {
		key := strings.ToLower(strings.Join(strings.Fields(rc.Author), " "))
		a, ok := authorIdx[key]
		if !ok {
			a = len(authors)
			authorIdx[key] = a
			authors = append(authors, Author{Name: rc.Author, Bot: IsBot(rc.Author, rc.Email)})
		}
		authors[a].Commits++
		authors[a].LastActive = max(authors[a].LastActive, rc.Time)

		c := commit{src: i, time: rc.Time, author: a, bot: authors[a].Bot, touched: len(rc.Changes)}
		seen := map[int]int{} // file -> position in c.changes
		for _, ch := range rc.Changes {
			current := resolve(ch.Path)
			if ch.OldPath != "" && ch.OldPath != ch.Path {
				alias[ch.OldPath] = current
			}
			f, ok := fileIdx[current]
			if !ok {
				continue
			}
			added, deleted := max(ch.Added, 0), max(ch.Deleted, 0)
			if pos, dup := seen[f]; dup {
				c.changes[pos].added += added
				c.changes[pos].deleted += deleted
				continue
			}
			seen[f] = len(c.changes)
			c.changes = append(c.changes, change{file: f, added: added, deleted: deleted})
		}
		commits = append(commits, c)
	}
	return authors, commits
}

func buildVariant(commits []commit, r *Report, opt Options, referenced map[int]bool) *Variant {
	v := &Variant{Windows: map[string]*Window{}, Recent: map[int][]int{}}
	head, first := r.Meta.HeadTime, r.Meta.FirstTime
	for _, name := range WindowNames {
		from := first
		switch name {
		case "90d":
			from = head - 90*day
		case "1y":
			from = head - 365*day
		}
		v.Windows[name] = buildWindow(commits, r.Files, max(from, first), head, opt)
	}
	v.Knowledge = buildKnowledge(commits, r, opt)

	for _, c := range commits { // newest first
		for _, ch := range c.changes {
			if len(v.Recent[ch.file]) < opt.RecentPerFile {
				v.Recent[ch.file] = append(v.Recent[ch.file], c.src)
				referenced[c.src] = true
			}
		}
	}
	return v
}

func buildWindow(commits []commit, files []File, from, to int64, opt Options) *Window {
	w := &Window{From: from, To: to, Hotspots: []Hotspot{}, Coupling: []Coupling{}}
	span := max(to-from, day)
	buckets := int(min(int64(opt.MaxBuckets), max(1, (span+7*day-1)/(7*day))))
	w.Bucket = (span + int64(buckets) - 1) / int64(buckets)
	w.Activity = make([]int, buckets)
	mid := from + span/2

	type acc struct {
		revs, early, late int
		added, deleted    int
		authors           map[int]bool
		last              int64
	}
	per := map[int]*acc{}
	pairs := map[[2]int]int{}

	for _, c := range commits {
		if c.time < from || c.time > to {
			continue
		}
		w.Commits++
		w.Activity[min(int((c.time-from)/w.Bucket), buckets-1)]++
		for _, ch := range c.changes {
			a := per[ch.file]
			if a == nil {
				a = &acc{authors: map[int]bool{}}
				per[ch.file] = a
			}
			a.revs++
			if c.time < mid {
				a.early++
			} else {
				a.late++
			}
			a.added += ch.added
			a.deleted += ch.deleted
			a.authors[c.author] = true
			a.last = max(a.last, c.time)
		}
		if c.touched <= opt.MaxChangeset && len(c.changes) > 1 {
			for i := 0; i < len(c.changes); i++ {
				for j := i + 1; j < len(c.changes); j++ {
					a, b := c.changes[i].file, c.changes[j].file
					if a > b {
						a, b = b, a
					}
					pairs[[2]int{a, b}]++
				}
			}
		}
	}

	maxRevs, maxCx := 0, 0
	for f, a := range per {
		maxRevs = max(maxRevs, a.revs)
		maxCx = max(maxCx, weight(files[f]))
	}
	for f, a := range per {
		score := float64(a.revs) / float64(maxRevs)
		if maxCx > 0 {
			score *= float64(weight(files[f])) / float64(maxCx)
		}
		w.Hotspots = append(w.Hotspots, Hotspot{
			File: f, Revisions: a.revs, Added: a.added, Deleted: a.deleted,
			Authors: len(a.authors), LastChanged: a.last, Score: score,
			Trend: trend(a.early, a.late),
		})
	}
	// Rescale so the hottest file scores 1; scores compare files, not repos.
	top := 0.0
	for _, h := range w.Hotspots {
		top = max(top, h.Score)
	}
	if top > 0 {
		for i := range w.Hotspots {
			w.Hotspots[i].Score = round(w.Hotspots[i].Score / top)
		}
	}
	slices.SortFunc(w.Hotspots, func(x, y Hotspot) int {
		return cmp.Or(cmp.Compare(y.Score, x.Score), cmp.Compare(y.Revisions, x.Revisions), cmp.Compare(x.File, y.File))
	})

	for p, shared := range pairs {
		if shared < opt.MinShared {
			continue
		}
		avg := float64(per[p[0]].revs+per[p[1]].revs) / 2
		degree := float64(shared) / avg
		if degree < opt.MinDegree {
			continue
		}
		w.Coupling = append(w.Coupling, Coupling{A: p[0], B: p[1], Shared: shared, Degree: round(degree)})
	}
	slices.SortFunc(w.Coupling, func(x, y Coupling) int {
		return cmp.Or(cmp.Compare(y.Degree, x.Degree), cmp.Compare(y.Shared, x.Shared), cmp.Compare(x.A, y.A), cmp.Compare(x.B, y.B))
	})
	if len(w.Coupling) > opt.MaxCouplings {
		w.Coupling = w.Coupling[:opt.MaxCouplings]
	}
	return w
}

// weight is the size measure used for hotspot scoring: indentation
// complexity. Flat files (prose, data) score near zero, which is what we
// want: they are rarely what a refactor should target.
func weight(f File) int { return max(f.Complexity, 1) }

// trend compares the first and second half of a window. A file needs at
// least three changes in the busier half before it can be called warming or
// cooling, so a single edit never looks like a trend.
func trend(early, late int) Trend {
	switch {
	case late >= 3 && late >= 2*max(early, 1):
		return Warming
	case early >= 3 && 2*late <= early:
		return Cooling
	}
	return Steady
}

func buildKnowledge(commits []commit, r *Report, opt Options) Knowledge {
	adds := map[int]map[int]int{} // file -> author -> lines added
	for _, c := range commits {
		for _, ch := range c.changes {
			m := adds[ch.file]
			if m == nil {
				m = map[int]int{}
				adds[ch.file] = m
			}
			m[c.author] += max(ch.added, 1) // a binary or pure-delete change still counts as touching
		}
	}

	head := r.Meta.HeadTime
	k := Knowledge{Files: []Ownership{}, BusFactorAuthors: []int{}}
	knowers := map[int][]int{}
	for f, byAuthor := range adds {
		total, owner, best := 0, -1, -1
		for a, n := range byAuthor {
			total += n
			if n > best || (n == best && a < owner) {
				owner, best = a, n
			}
		}
		share := float64(best) / float64(total)
		var ks []int
		for a, n := range byAuthor {
			if a == owner || float64(n)/float64(total) >= opt.KnowerShare {
				ks = append(ks, a)
			}
		}
		knowers[f] = ks
		status := ownerStatus(head - r.Authors[owner].LastActive)
		k.Files = append(k.Files, Ownership{
			File: f, Owner: owner, Share: round(share), Knowers: len(ks), Status: status,
			AtRisk: share >= opt.AtRiskShare && status != Active && total >= 20, TotalAdds: total,
		})
	}
	slices.SortFunc(k.Files, func(x, y Ownership) int { return cmp.Compare(x.File, y.File) })
	k.BusFactor, k.BusFactorAuthors = busFactor(knowers)
	return k
}

func ownerStatus(idle int64) OwnerStatus {
	switch {
	case idle <= 90*day:
		return Active
	case idle <= 365*day:
		return Quiet
	}
	return Gone
}

// busFactor is the smallest number of authors whose departure leaves more
// than half the files with nobody who knows them. It uses the greedy
// heuristic of Avelino et al. (2016): repeatedly remove the author who knows
// the most still-covered files.
func busFactor(knowers map[int][]int) (int, []int) {
	if len(knowers) == 0 {
		return 0, []int{}
	}
	removed := map[int]bool{}
	order := []int{}
	orphaned := func() int {
		n := 0
		for _, ks := range knowers {
			if !slices.ContainsFunc(ks, func(a int) bool { return !removed[a] }) {
				n++
			}
		}
		return n
	}
	for orphaned()*2 <= len(knowers) {
		count := map[int]int{}
		for _, ks := range knowers {
			for _, a := range ks {
				if !removed[a] {
					count[a]++
				}
			}
		}
		next, best := -1, 0
		for a, n := range count {
			if n > best || (n == best && a < next) {
				next, best = a, n
			}
		}
		if next < 0 {
			break
		}
		removed[next] = true
		order = append(order, next)
	}
	return len(order), order
}

func abbrev(h string) string {
	if len(h) > 10 {
		return h[:10]
	}
	return h
}

func round(f float64) float64 { return float64(int(f*1000+0.5)) / 1000 }
