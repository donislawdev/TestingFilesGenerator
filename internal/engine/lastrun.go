// Part of package engine. See engine.go.
package engine

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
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
	if info, err := os.Stat(opt.OutDir); err != nil || !info.IsDir() {
		// Not there yet, or not to be opened: a pipe under this name would wait.
		return LastRun{}, false
	}
	opened, err := os.Open(filepath.Clean(opt.OutDir))
	if err != nil {
		return LastRun{}, false
	}
	defer func() { _ = opened.Close() }()
	var last LastRun
	for {
		names, err := opened.Readdirnames(1024)
		for _, name := range names {
			last = last.or(filepath.Join(opt.OutDir, name), recordNumber(name, manifestNameOf(opt)))
		}
		if errors.Is(err, io.EOF) {
			return last, last.Number > 0
		}
		if err != nil || ctx.Err() != nil {
			return LastRun{}, false
		}
	}
}

// or is the newer of this run and the one whose manifest is at path. A link or a
// folder under that name is no record of ours, nor is a name without a number of one.
// Two saved at the same moment are told apart by their numbers.
func (l LastRun) or(path string, n int) LastRun {
	if n < 1 {
		return l
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return l
	}
	at := info.ModTime()
	if l.Number > 0 && (at.Before(l.Saved) || at.Equal(l.Saved) && n < l.Number) {
		return l
	}
	return LastRun{Manifest: path, Number: n, Saved: at, seen: info}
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

// unknownLast is a last run whose manifest does not say what it made.
func unknownLast(why error) error {
	return &LastRunStaysError{why: why, said: core.Says("engine.LastRunUnknown",
		"the last run was not replaced, because what it made cannot be read: %v. Nothing was deleted and nothing was written. Keep both runs, or choose another folder",
		core.A("Cause", why))}
}

// openLast is a file of the last run that another program holds.
func openLast(path string, why error) error {
	return &LastRunStaysError{why: why, said: core.Says("engine.LastRunOpen",
		"%s is a file of the last run and the system will not let it be deleted now, so the last run was not replaced. Nothing was deleted and nothing was written. Close the program that has it open and try again, or keep both runs",
		core.A("Path", core.Shown(path)))}
}

// stuck is a file that stayed after all, when others are gone already. cause is
// what kept it, in words or as the error that is handed on.
func (l *leaving) stuck(path string, cause any) error {
	why, _ := cause.(error)
	return &LastRunStaysError{why: why, said: core.Says("engine.LastRunStuck",
		"%s could not be deleted (%v), so the last run is gone only in part and nothing new was written. %s lists what is left. Run this again to finish",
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
