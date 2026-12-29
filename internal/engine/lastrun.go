// Part of package engine. See engine.go.
package engine

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// Which run in a directory is the last one, and what is said when it cannot give
// its place to another - see replace.go.

// LastRun is the newest run a directory holds the manifest of.
type LastRun struct {
	// Manifest is where that manifest is, and Number is the one its names
	// carry, one being no number at all.
	Manifest string
	Number   int
	// Saved is when the run ended.
	Saved time.Time

	seen os.FileInfo
}

// FindLast looks for the newest run in the output directory, among the names a
// run with these options can give its manifest: manifest.json, manifest-2.json
// and so on. It reads names and nothing else, so a list that is worked out as
// somebody types can ask it too.
//
// A directory that cannot be read has no last run, and then nothing is deleted.
func FindLast(ctx context.Context, opt Options) (LastRun, bool) {
	last := findRuns(ctx, opt).last
	return last, last.Number > 0
}

// runsHeld are the runs a directory holds the manifests of, and the newest of them.
type runsHeld struct {
	last LastRun
	all  []LastRun
}

func findRuns(ctx context.Context, opt Options) runsHeld {
	if info, err := os.Stat(opt.OutDir); err != nil || !info.IsDir() {
		// Not there yet, or not to be opened: a pipe under this name would wait.
		return runsHeld{}
	}
	opened, err := os.Open(filepath.Clean(opt.OutDir))
	if err != nil {
		return runsHeld{}
	}
	defer func() { _ = opened.Close() }()
	var held runsHeld
	for {
		names, err := opened.Readdirnames(1024)
		for _, name := range names {
			held.take(filepath.Join(opt.OutDir, name), recordNumber(name, manifestNameOf(opt)))
		}
		if errors.Is(err, io.EOF) {
			return held
		}
		if err != nil || ctx.Err() != nil {
			return runsHeld{}
		}
	}
}

// take adds the run whose manifest is at path. A link or a folder under that name is no
// record of ours, nor is a name without a number of one. Two saved at the same moment are
// told apart by their numbers.
func (r *runsHeld) take(path string, n int) {
	if n < 1 {
		return
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	at, last := info.ModTime(), r.last
	one := LastRun{Manifest: path, Number: n, Saved: at, seen: info}
	r.all = append(r.all, one)
	if last.Number == 0 || at.After(last.Saved) || at.Equal(last.Saved) && n > last.Number {
		r.last = one
	}
}

// recordNumber is the number a manifest carries in its name, when the name is
// one a run gives its manifest: first for the first run, and first with "-2"
// and up for the ones after it. It is nought for every other name.
func recordNumber(name, first string) int {
	if name == first {
		return 1
	}
	at := beforeEnding(first, ".json")
	digits, ours := strings.CutPrefix(name, first[:at]+"-")
	if !ours {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSuffix(digits, first[at:]))
	if err != nil || n < 2 || numberedRecord(first, n) != name {
		return 0
	}
	return n
}

// Seen is a folder as it was when the last run in it was looked for.
type Seen struct {
	// Last is that run, or one without a number when the folder holds none.
	Last LastRun
	// all is every run it was the newest of. Writing into a manifest makes another one the
	// newest and leaves the time of the folder as it was.
	all []LastRun
	// dir and name are what was looked for, and at is the time of the folder then. It
	// is zero when that time says nothing about what is in the folder now.
	dir, name string
	at        time.Time
}

// changesShow is how long a folder has to be at rest before its time tells every later
// change. A system may count time in steps, and two changes in one step look like one.
const changesShow = 2 * time.Second

// LookAgain is FindLast for somebody who asks after every change of a setting. A folder
// nothing was added to and nothing taken from holds the same runs, and reading a
// million names takes seconds.
func LookAgain(ctx context.Context, opt Options, before Seen) Seen {
	now := Seen{dir: opt.OutDir, name: manifestNameOf(opt)}
	if info, err := os.Stat(opt.OutDir); err == nil && time.Since(info.ModTime()) > changesShow {
		now.at = info.ModTime()
	}
	if !now.at.IsZero() && now.at.Equal(before.at) && now.dir == before.dir && now.name == before.name && !slices.ContainsFunc(before.all, LastRun.changed) {
		return before
	}
	found := findRuns(ctx, opt)
	now.Last, now.all = found.last, found.all
	if ctx.Err() != nil {
		return Seen{}
	}
	return now
}

// changed says that the manifest is not the one that was found.
func (l LastRun) changed() bool { return core.StillOwn(l.Manifest, l.seen) != nil }

// ---- what is said

// LastRunStaysError is a run refused because the one it was to replace cannot go.
type LastRunStaysError struct {
	said core.Said
	why  error
}

func (e *LastRunStaysError) Error() string { return e.said.String() }

// Said is the refusal, for a window that says it in its own language.
func (e *LastRunStaysError) Said() core.Said { return e.said }

func (e *LastRunStaysError) Unwrap() error { return e.why }

// changedSinceLast is the refusal over files somebody changed, or nil for none.
func changedSinceLast(paths []string) error {
	switch len(paths) {
	case 0:
		return nil
	case 1:
		return &LastRunStaysError{said: core.Says("engine.LastRunChanged",
			"%s was changed after the last run made it, so the last run was not replaced. Nothing was deleted and nothing was written. Move that file out of the folder, or keep both runs",
			core.A("Path", core.Shown(paths[0])))}
	}
	return &LastRunStaysError{said: core.Says("engine.LastRunChangedMore",
		"%d files of the last run were changed after it made them, %s among them, so the last run was not replaced. Nothing was deleted and nothing was written. Move those files out of the folder, or keep both runs",
		core.A("Files", len(paths)), core.A("Path", core.Shown(paths[0])))}
}

// editedInstructions is a refusal over instructions that say something else than the
// last run would have written.
func editedInstructions(path string) error {
	return &LastRunStaysError{said: core.Says("engine.LastRunInstructions",
		"%s does not say what the last run would have written there, so it may hold your own words and the last run was not replaced. Nothing was deleted and nothing was written. Move that file out of the folder, or keep both runs",
		core.A("Path", core.Shown(path)))}
}

// unknownLast is a last run whose manifest does not say what it made.
func unknownLast(why error) error {
	return &LastRunStaysError{why: why, said: core.Says("engine.LastRunUnknown",
		"the last run was not replaced, because what it made cannot be read: %v. Nothing was deleted and nothing was written. Keep both runs, or choose another folder",
		core.A("Cause", why))}
}

// openLast is a file of the last run that another program holds, or that somebody locked.
func openLast(path string, why error) error {
	return &LastRunStaysError{why: why, said: core.Says("engine.LastRunOpen",
		"%s is a file of the last run and the system will not let it be deleted now, so the last run was not replaced. Nothing was deleted and nothing was written. Close the program that has it open, or unlock the file if it is locked, then try again. You can also keep both runs",
		core.A("Path", core.Shown(path)))}
}

// stuck is a file that stayed after all, when others are gone already. cause is
// what kept it, in words or as the error that is handed on.
func (l *leaving) stuck(path string, cause any) error {
	why, _ := cause.(error)
	return &LastRunStaysError{why: why, said: core.Says("engine.LastRunStuck",
		"%s could not be deleted (%v), so the last run is gone only in part and nothing new was written. %s lists what is left. Close the program that has that file open, or move the file out of the folder if you changed it. Then run this again to finish",
		core.A("Path", core.Shown(path)), core.A("Cause", cause), core.A("Manifest", core.Shown(l.last.Manifest)))}
}

// noteReplaced says what became of the last run. A file that is gone is never
// passed over in silence (untouchable rule 6), and least of all here.
func (res *Result) noteReplaced(files int) {
	said := core.SaysN("engine.Replaced",
		"%d file of the last run was deleted first, because this run takes its place",
		"%d files of the last run were deleted first, because this run takes their place",
		core.A("Count", files))
	if !res.Replaced.Whole {
		said = core.SaysN("engine.ReplacedPartly",
			"%d file of the last run was deleted before this run ended. %s lists what is left of that run",
			"%d files of the last run were deleted before this run ended. %s lists what is left of that run",
			core.A("Count", files), core.A("Manifest", core.Shown(res.Replaced.Manifest)))
	}
	res.RunNotes = append(res.RunNotes, said)
}

// noteWouldReplace is the same for a run that writes nothing.
func (res *Result) noteWouldReplace() {
	if res.last == nil {
		return
	}
	files := 0
	for _, c := range res.last.files {
		if c.Removable(false) {
			files++
		}
	}
	res.RunNotes = append(res.RunNotes, core.SaysN("engine.WouldReplace",
		"this run would delete %d file of the last run first, the one %s lists",
		"this run would delete %d files of the last run first, the ones %s lists",
		core.A("Count", files), core.A("Manifest", core.Shown(res.last.last.Manifest))))
}
