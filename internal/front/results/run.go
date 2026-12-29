// Package results is what runs left behind, for a screen that lists it: the files,
// what a system should do with each, and where they are.
//
// One run can make a million files, so a file here is its name, its size and a
// pointer to what it shares with the others, and only the run somebody looks at
// holds its files at all. Those of the runs before it are read again from the
// manifest in their folder.
package results

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// Ending is how a run came to its end.
type Ending int

const (
	// Whole made every file.
	Whole Ending = iota
	// Partly got to its end without some of the files.
	Partly
	// Stopped is somebody pressing Stop.
	Stopped
	// Broken could not go on: a full disk, a folder that went away.
	Broken
	// Refused did not begin, so nothing of it is on the disk.
	Refused
)

// Origin is what the files of one part have in common.
type Origin struct {
	Format, Purpose, Group, SendAs string
	// Outcome, Reason and Detail are what a system should do, as the manifest
	// says it.
	Outcome, Reason, Detail string
	// Damage is the ways the files were broken on purpose, as BrokenBy joins them.
	Damage string
	// Limit is the size a part was built around, or nought.
	Limit int64
}

// Row is one file of a run.
type Row struct {
	Name  string
	Bytes int64
	Of    *Origin
}

// Run is one run and what it left.
type Run struct {
	Title string
	// From is the screen it was started on.
	From   string
	At     time.Time
	Ending Ending
	// Err is why it was refused or could not go on.
	Err    error
	Folder string
	Tally
	Record
	// Notes are sentences about the run as a whole.
	Notes []string
	// Free is what the disk had left after it, when FreeKnown.
	Free      int64
	FreeKnown bool

	// limits is the limit each part was built around, by its id. A manifest does
	// not hold it. It is written once, before anybody reads the run, because the
	// files are read again beside the screen.
	limits map[string]int64
	// gone are the files that are not on the disk any more since somebody deleted
	// what they could of this run, by their place among the ones that were made.
	// The manifest goes on listing them, because it stays with the files that are
	// left.
	gone []bool
	// instead is the run before it whose files it deleted to take their place, or
	// nil.
	instead *engine.Replaced
	list
}

// Tally is the files of a run in numbers.
type Tally struct {
	// Asked is how many files it was to make, Made how many are there and
	// Failed how many could not be written.
	Asked, Made, Failed int64
	Bytes               int64
}

// Record is what was saved beside the files, each a path that is empty when it
// was not.
type Record struct {
	Manifest, Instructions string
	// ownManifest and ownInstructions are both as the run wrote them. The folder may
	// hold those of a later run by now, or somebody may have written into them.
	ownManifest, ownInstructions audit.OwnFile
}

// list is the files of a run while they are held.
type list struct {
	// Counts is how many of them have each answer, the ones that could not be made
	// among them: they are rows of the list like the others.
	Counts map[string]int64

	rows []Row
	// failed is why a file could not be made, by its place in rows.
	failed  map[int]string
	origins map[Origin]*Origin
}

// ErrReplaced is a manifest that is not the one the run saved.
var ErrReplaced = errors.New("the manifest in this folder is of another run")

// Held says that the files of the run are in memory, ready to be listed.
func (r *Run) Held() bool { return r.rows != nil }

// Len and Row are the files of a run that is held.
func (r *Run) Len() int        { return len(r.rows) }
func (r *Run) Row(at int) *Row { return &r.rows[at] }

// Left is how many files that were made are listed, which is all of them until
// some are deleted.
func (r *Run) Left() int64 { return int64(len(r.rows) - len(r.failed)) }

// NotMade is why a file could not be made, or nothing.
func (r *Run) NotMade(at int) string { return r.failed[at] }

// Path is where a file is.
func (r *Run) Path(at int) string { return filepath.Join(r.Folder, r.rows[at].Name) }

// letGo drops the files of a run whose manifest can give them back.
func (r *Run) letGo() {
	if r.Manifest != "" {
		r.list = list{}
	}
}

func (l *list) add(f manifest.File, limits map[string]int64) {
	from := Origin{
		Format: f.Format, Purpose: f.Purpose, Group: f.Group, SendAs: f.SendAs,
		Outcome: f.Expected.Outcome, Reason: f.Expected.Reason, Damage: BrokenBy(f.Damage, func(d manifest.Damage) string { return d.Type }),
		Limit: limits[f.TargetID],
	}
	if f.Expected.Detail != engine.NothingDeclared {
		// The reason beside the answer says that much already.
		from.Detail = f.Expected.Detail
	}
	if l.origins == nil {
		l.origins, l.failed, l.Counts = map[Origin]*Origin{}, map[int]string{}, map[string]int64{}
	}
	shared, seen := l.origins[from]
	if !seen {
		shared = &from
		l.origins[from] = shared
	}
	l.put(Row{Name: f.Name, Bytes: f.Bytes, Of: shared}, f.Failed, f.Error)
}

func (l *list) put(row Row, failed bool, why string) {
	if failed {
		l.failed[len(l.rows)] = why
	}
	l.Counts[Answer(row.Of.Outcome)]++
	l.rows = append(l.rows, row)
}

// Still is the files that were read, without the ones that were deleted since.
func (r *Run) Still(f Files) Files {
	if len(r.gone) == 0 {
		return f
	}
	left := list{Counts: map[string]int64{}, rows: make([]Row, 0, len(f.list.rows)), failed: map[int]string{}, origins: f.list.origins}
	made := 0
	for i, row := range f.list.rows {
		why, failed := f.list.failed[i]
		if !failed {
			made++
		}
		if failed || made > len(r.gone) || !r.gone[made-1] {
			left.put(row, failed, why)
		}
	}
	return Files{left}
}

// Read is the files of a run again, from the manifest it saved. It reads a disk,
// so it runs beside a screen, and History.Hold puts what it read into the run.
func (r *Run) Read(ctx context.Context) (Files, error) {
	var l list
	err := r.ownManifest.Read(ctx, func(opened io.Reader) error {
		_, err := manifest.EachIn(ctx, opened, r.Manifest, func(f manifest.File) { l.add(f, r.limits) })
		return err
	})
	if err != nil {
		return Files{}, replaced(err)
	}
	return Files{l}, nil
}

// replaced is a manifest that changed, in the words of a list of runs.
func replaced(err error) error {
	if errors.Is(err, audit.ErrChanged) {
		return ErrReplaced
	}
	return err
}

// Files is what Read found.
type Files struct{ list list }

// Showing is the places of the files with an answer, or of all of them for no
// answer at all.
func (r *Run) Showing(outcome string) []int32 {
	out := make([]int32, 0, len(r.rows))
	for i := range r.rows {
		if outcome == "" || Answer(r.rows[i].Of.Outcome) == outcome {
			out = append(out, int32(i))
		}
	}
	return out
}

// Answer is one of the three things a screen tells apart: accept, reject, or
// whatever the rules of the system decide.
func Answer(outcome string) string {
	switch outcome {
	case manifest.OutcomeAccept, manifest.OutcomeReject:
		return outcome
	}
	return manifest.OutcomeUnspecified
}

// Reason is why something was refused or could not go on, for a person.
func Reason(err error) string { return words.Sentence(core.ShownText(text.Refusal(err, ""))) }

// Should is the answer in the words of a table.
func Should(outcome string) string {
	switch outcome {
	case manifest.OutcomeAccept:
		return words.Accept
	case manifest.OutcomeReject:
		return words.Reject
	case manifest.OutcomeSanitize:
		return words.Sanitize
	}
	return words.Decides
}

// Why is the reason beside the answer, short enough for a column.
func (r *Run) Why(at int) string {
	if r.failed[at] != "" {
		return words.WhyNotMade
	}
	return Because(r.rows[at].Name, r.rows[at].Bytes, *r.rows[at].Of)
}

// Because is that reason for a file by its name, its size and what it shares
// with others.
func Because(name string, bytes int64, from Origin) string {
	switch {
	case from.Limit > 0:
		return words.BesideLimit(bytes - from.Limit)
	case from.Damage != "":
		return words.DamagedSo(from.Damage)
	case from.Reason != "":
		return ReasonSaid(from.Reason)
	case from.Format != "" && !catalog.EndsLike(from.Format, name):
		return words.WhyHolds(catalog.Of(from.Format).Upper())
	case from.Outcome == manifest.OutcomeAccept:
		return words.WhyCorrect
	case from.Outcome == manifest.OutcomeReject || from.Outcome == manifest.OutcomeSanitize:
		return words.WhyChosen
	}
	return words.WhyNoAnswer
}

// ReasonSaid is a reason of the manifest in words.
func ReasonSaid(reason string) string {
	return words.Choice(text.ChoiceName("expected.reason", reason))
}

// BrokenBy is the ways a file was damaged in words, one after the other.
func BrokenBy[T any](ways []T, id func(T) string) string {
	said := make([]string, len(ways))
	for i, way := range ways {
		said[i] = words.DamageName(id(way))
	}
	return strings.Join(said, ", ")
}

// take reads what the engine handed back into the run.
func (r *Run) take(res *engine.Result, err error) {
	r.Err = err
	if res != nil {
		r.instead = res.Replaced
	}
	if res != nil && res.Manifest != nil {
		r.rows = make([]Row, 0, len(res.Manifest.Files))
		for _, f := range res.Manifest.Files {
			r.add(f, r.limits)
		}
		r.count()
		r.Notes = Notes(res)
	}
	r.Ending = ended(res, err)
}

func (r *Run) count() {
	for i, row := range r.rows {
		if _, failed := r.failed[i]; failed {
			r.Failed++
			continue
		}
		r.Made++
		r.Bytes += row.Bytes
	}
}

func ended(res *engine.Result, err error) Ending {
	switch {
	case errors.Is(err, context.Canceled):
		return Stopped
	case err != nil && (res == nil || !res.Started):
		return Refused
	case err != nil:
		return Broken
	case res != nil && res.Failures > 0:
		return Partly
	}
	return Whole
}

// Notes is what a run says besides its files: that it holds more than the memory
// it was given, and what was noted about the files, each once.
func Notes(res *engine.Result) []string {
	if res == nil {
		return nil
	}
	var out []string
	if res.Hold.Over {
		out = append(out, text.RunHoldsMoreThanItsMemory(text.HumanBytes(res.Hold.Holds), text.HumanBytes(res.Hold.Room)))
	}
	for _, s := range res.RunNotes {
		out = append(out, text.Line(s))
	}
	if res.Manifest == nil {
		return out
	}
	for _, g := range res.Manifest.NoteGroups() {
		note, known := res.NotesSaid[g.Detail]
		if !known {
			note = g.AsHeld()
		}
		out = append(out, text.Sentence(g.Line(note)))
	}
	return out
}

// room is what the disk of a folder has left.
func room(folder string) (int64, bool) {
	free, err := core.AvailableBytes(folder)
	return free, err == nil
}
