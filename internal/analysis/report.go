// Package analysis turns commit history into hotspot, change-coupling and
// knowledge reports. It is pure: no I/O, no clock, so every result is
// reproducible from the same commits and file metrics.
package analysis

// Report is everything the UI shows. It is serialised to report.json and is
// the only thing a static snapshot contains: no source code, no emails.
type Report struct {
	Meta     Meta                `json:"meta"`
	Files    []File              `json:"files"`
	Authors  []Author            `json:"authors"`
	Commits  []CommitRef         `json:"commits"`
	Variants map[string]*Variant `json:"variants"` // keyed "bots-excluded", "bots-included"
}

// Meta describes where the report came from.
type Meta struct {
	Repo          string `json:"repo"`
	Head          string `json:"head"`
	HeadTime      int64  `json:"headTime"`
	FirstTime     int64  `json:"firstTime"`
	Commits       int    `json:"commits"`
	BotCommits    int    `json:"botCommits"`
	Truncated     bool   `json:"truncated"` // history longer than the commit cap
	FilesTracked  int    `json:"filesTracked"`
	FilesAnalysed int    `json:"filesAnalysed"`
	Live          bool   `json:"live"` // true when served by `strata`, false in a static snapshot
	Version       string `json:"version"`
}

// File is a file present at HEAD that Strata measured.
type File struct {
	Path       string `json:"path"`
	LOC        int    `json:"loc"`
	Complexity int    `json:"complexity"`
}

// Author is a person or bot, identified by name. Emails are not exported.
type Author struct {
	Name       string `json:"name"`
	Commits    int    `json:"commits"`
	LastActive int64  `json:"lastActive"`
	Bot        bool   `json:"bot"`
}

// CommitRef is a commit some file lists among its recent changes.
type CommitRef struct {
	Hash    string `json:"hash"` // abbreviated to 10 characters
	Time    int64  `json:"time"`
	Author  int    `json:"author"`
	Subject string `json:"subject"`
}

// Variant is the analysis for one bot-filter setting.
type Variant struct {
	Windows   map[string]*Window `json:"windows"` // "90d", "1y", "all"
	Knowledge Knowledge          `json:"knowledge"`
	Recent    map[int][]int      `json:"recent"` // file index -> commit indexes, newest first
}

// Window is the analysis of one time range.
type Window struct {
	From     int64      `json:"from"`
	To       int64      `json:"to"`
	Commits  int        `json:"commits"`
	Activity []int      `json:"activity"` // commits per bucket, oldest first
	Bucket   int64      `json:"bucket"`   // bucket width in seconds
	Hotspots []Hotspot  `json:"hotspots"`
	Coupling []Coupling `json:"coupling"`
}

// Trend says whether a file is being changed more or less often lately.
type Trend string

const (
	Warming Trend = "warming"
	Cooling Trend = "cooling"
	Steady  Trend = "steady"
)

// Hotspot is one file's activity inside a window. Files with no changes in
// the window are omitted.
type Hotspot struct {
	File        int     `json:"file"`
	Revisions   int     `json:"revisions"`
	Added       int     `json:"added"`
	Deleted     int     `json:"deleted"`
	Authors     int     `json:"authors"`
	LastChanged int64   `json:"lastChanged"`
	Score       float64 `json:"score"` // 0..1, normalised revisions x normalised complexity
	Trend       Trend   `json:"trend"`
}

// Coupling is a pair of files that change together.
type Coupling struct {
	A      int     `json:"a"`
	B      int     `json:"b"`
	Shared int     `json:"shared"` // commits touching both
	Degree float64 `json:"degree"` // shared / average revisions of the two
}

// OwnerStatus is how recently a file's main author last committed anywhere.
type OwnerStatus string

const (
	Active OwnerStatus = "active" // within 90 days of HEAD
	Quiet  OwnerStatus = "quiet"  // 90 to 365 days
	Gone   OwnerStatus = "gone"   // more than a year
)

// Knowledge is ownership across all history.
type Knowledge struct {
	BusFactor        int         `json:"busFactor"`
	BusFactorAuthors []int       `json:"busFactorAuthors"`
	Files            []Ownership `json:"files"`
}

// Ownership is who wrote a file.
type Ownership struct {
	File      int         `json:"file"`
	Owner     int         `json:"owner"`
	Share     float64     `json:"share"`   // owner's fraction of added lines
	Knowers   int         `json:"knowers"` // authors holding at least KnowerShare of added lines
	Status    OwnerStatus `json:"status"`
	AtRisk    bool        `json:"atRisk"`
	TotalAdds int         `json:"totalAdds"`
}
