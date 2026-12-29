// Part of package engine. See engine.go.
package engine

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// A run in the place of the last one in its directory - Options.ReplaceLast.
//
// Somebody who changes a setting and makes the same set again wants the files
// under the names their tests already use. A number keeps both runs and moves
// the names (numbering.go). This is the other choice, and it deletes files, so
// it holds to four things (docs/GUI-PROJEKT-2026-12-28.md section 7.4):
//
//   - What goes is what cleanup would delete: the files the manifest of that
//     run lists, for as long as they hold what it wrote. The same code does it.
//   - All of them or none. One file somebody changed refuses the run, because
//     what a run leaves behind should not depend on what was edited last.
//   - Whatever can refuse the run is asked before the first file goes, in the very
//     questions the deleting asks. A file that will not go after all ends it there,
//     so as much as can be is left of a run that is not being replaced any more.
//   - They go while this run holds the directory, their manifest last, so a run
//     that is stopped here leaves the list of what is still there.
//
// Which run is the last one is in lastrun.go.

// leaving is the last run on its way out.
type leaving struct {
	last  LastRun
	files []audit.Candidate
	// beside is the instructions that go with the files, or nil.
	beside os.FileInfo
	// names is every name that goes, and bytes what they give back.
	names map[string]struct{}
	bytes int64
	// record is how big the record of the new run will be.
	record RecordSize
}

// frees says that the name will be free by the time this run writes it. Nothing
// is on its way out of a run that replaces none.
func (l *leaving) frees(path string) bool {
	if l == nil {
		return false
	}
	_, goes := l.names[filepath.Base(path)]
	return goes
}

func (l *leaving) freed() int64 {
	if l == nil {
		return 0
	}
	return l.bytes
}

// ---- before anything is written

// lastLeaves finds the run this one replaces and makes sure that all of it may
// go. There is none in a directory without a record of ours, and then the run
// goes on like any other.
func (res *Result) lastLeaves(ctx context.Context, opt Options, names func() *listing) error {
	if !opt.ReplaceLast || core.PathExists(RunLockPath(opt.OutDir)) {
		// A run that is going on in the directory is preflight's to say.
		return nil
	}
	last, found := FindLast(ctx, opt)
	if err := ctx.Err(); err != nil || !found {
		return err
	}
	claims, seen, err := claimsOf(ctx, last, opt)
	if err != nil {
		return err
	}
	last.seen = seen
	l := &leaving{last: last, names: map[string]struct{}{filepath.Base(last.Manifest): {}}, bytes: last.seen.Size()}
	told := func(done int) { opt.replacing(done, 0, len(claims.Files)) }
	if l.files, err = audit.InspectTelling(ctx, opt.OutDir, claims, told); err != nil {
		return err
	}
	if err := l.mayGo(opt.OutDir, claims, names()); err != nil {
		return err
	}
	if err := l.withInstructions(ctx, claims.Instructions, names()); err != nil {
		return err
	}
	res.last = l
	return l.letGo(ctx, opt.OutDir)
}

// claimsOf reads what the last run says is on the disk, and hands back the
// manifest as it was when it was read. That file and no other goes with the rest.
func claimsOf(ctx context.Context, last LastRun, opt Options) (manifest.Claims, os.FileInfo, error) {
	opened, seen, err := core.OpenRegular(last.Manifest)
	if err != nil {
		return manifest.Claims{}, nil, unknownLast(err)
	}
	defer func() { _ = opened.Close() }()
	claims, err := manifest.ReadClaimsIn(ctx, opened, last.Manifest, opt.memoryLimits().Run)
	switch {
	case ctx.Err() != nil:
		return manifest.Claims{}, nil, ctx.Err()
	case err != nil:
		return manifest.Claims{}, nil, unknownLast(err)
	}
	return claims, seen, nil
}

// mayGo refuses when a file of the last run is not what that run wrote, and
// counts the ones that are.
func (l *leaving) mayGo(dir string, claims manifest.Claims, held *listing) error {
	var changed []string
	for i, c := range l.files {
		switch {
		case c.Disposition == audit.Absent:
		case c.Disposition == audit.Ready && held.spells(c.Path):
			l.names[c.Path] = struct{}{}
			l.bytes += claims.Files[i].Bytes
		default:
			changed = append(changed, filepath.Join(dir, c.Path))
		}
	}
	return changedSinceLast(changed)
}

// withInstructions takes the instructions beside the files along. Instructions named
// after another manifest belong to another run.
func (l *leaving) withInstructions(ctx context.Context, name string, held *listing) error {
	if name == "" || name != manifest.InstructionsName(filepath.Base(l.last.Manifest)) {
		return nil
	}
	path := l.instructions()
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil:
		return unknownLast(err)
	case !info.Mode().IsRegular():
		return editedInstructions(path)
	case !held.spells(name):
		return changedSinceLast([]string{path})
	}
	if err := l.instructionsAreOurs(ctx, path); err != nil {
		return err
	}
	l.beside = info
	l.names[name] = struct{}{}
	l.bytes += info.Size()
	return nil
}

// instructions is where the last run saves them, when it does.
func (l *leaving) instructions() string {
	return filepath.Join(filepath.Dir(l.last.Manifest), manifest.InstructionsName(filepath.Base(l.last.Manifest)))
}

// instructionsAreOurs compares the instructions with what the manifest beside them
// says, because a manifest does not keep their checksum. Their time says nothing: a
// copy of the folder has other times.
//
// A person can edit this file, and one that says something else stays. So does one an
// older version of this program worded another way, which is why the refusal says only
// what is known.
func (l *leaving) instructionsAreOurs(ctx context.Context, path string) error {
	opened, _, err := core.OpenRegular(l.last.Manifest)
	if err != nil {
		return unknownLast(err)
	}
	defer func() { _ = opened.Close() }()
	var files []manifest.File
	whole, err := manifest.EachIn(ctx, opened, l.last.Manifest, func(f manifest.File) { files = append(files, f) })
	if err != nil {
		return stopOr(ctx, unknownLast(err))
	}
	whole.Files = files
	ours := audit.Wrote(path, whole.Instructions(filepath.Base(l.last.Manifest)))
	err = ours.Read(ctx, func(io.Reader) error { return nil })
	switch {
	case errors.Is(err, audit.ErrChanged):
		return editedInstructions(path)
	case err != nil:
		return stopOr(ctx, unknownLast(err))
	}
	return nil
}

// stopOr is err, unless the run was stopped.
func stopOr(ctx context.Context, err error) error {
	if stopped := ctx.Err(); stopped != nil {
		return stopped
	}
	return err
}

// letGo asks about every file before the first one is deleted. A file that was changed
// or is open in another program would stay, and finding that out half way would leave
// neither the old files nor the new ones.
func (l *leaving) letGo(ctx context.Context, dir string) error {
	first, stays, err := audit.Removal{Dir: dir}.Stays(ctx, l.files)
	switch {
	case err != nil:
		return err
	case stays:
		return changedSinceLast([]string{filepath.Join(dir, first.Path)})
	}
	for name := range l.names {
		if err := ctx.Err(); err != nil {
			return err
		}
		path := filepath.Join(dir, name)
		if err := core.Removable(path); err != nil {
			return openLast(path, err)
		}
	}
	return nil
}

// spells says that the directory holds a name spelled this way. On a system that
// ignores case the file is found under another spelling too, and that name is on
// no list of ours.
func (l *listing) spells(name string) bool {
	if l == nil {
		return true
	}
	_, held := l.exact[name]
	return held
}

// without is the listing with the names of the last run taken off it.
func (l *leaving) without(names func() *listing) func() *listing {
	held := names()
	if held != nil {
		for name := range l.names {
			held.drop(name)
		}
	}
	return func() *listing { return held }
}

func (l *listing) drop(name string) {
	delete(l.exact, name)
	key := collisionKey(name)
	left := make([]string, 0, len(l.folded[key]))
	for _, one := range l.folded[key] {
		if one != name {
			left = append(left, one)
		}
	}
	l.folded[key] = left
}

// ---- the deleting

// Replaced is what a run with Options.ReplaceLast deleted before its first file.
type Replaced struct {
	// Manifest is the record of the run that had to go, and Whole says that
	// nothing of it is left, the record included.
	Manifest string
	Whole    bool
	// Gone says of every file that record listed whether it is off the disk
	// now, in its order. It is shorter when the deleting was stopped.
	Gone []bool
}

// makeRoom deletes the last run, when this one replaces it. The directory is held
// by now, and every question that could refuse the run was asked.
func (res *Result) makeRoom(ctx context.Context, files []PlannedFile, opt Options) error {
	l := res.last
	if l == nil {
		return nil
	}
	all := len(l.files)
	// Everything asked later is in Replaced, and the names of a large run are not held
	// while the new one is made.
	res.last = nil
	if err := l.recordsStand(); err != nil {
		return err
	}
	outcomes, err := audit.Removal{Dir: opt.OutDir, Together: true, Told: func(done int) { opt.replacing(all, done, all) }}.Remove(ctx, l.files)
	res.Replaced = &Replaced{Manifest: l.last.Manifest, Gone: make([]bool, len(outcomes))}
	removed := 0
	for i, o := range outcomes {
		res.Replaced.Gone[i] = !o.Blocked
		if o.Removed {
			removed++
		}
		if o.Blocked && err == nil {
			err = l.stuck(filepath.Join(opt.OutDir, o.Path), o.Reason)
		}
	}
	if err == nil {
		err = l.forget()
	}
	res.Replaced.Whole = err == nil
	res.noteReplaced(removed)
	if err != nil {
		return err
	}
	// Asked again, because deleting does not always give the space back at once:
	// a snapshot of the disk goes on holding the files.
	err = opt.hasRoom(files, l.record, 0)
	var full *SpaceError
	if errors.As(err, &full) {
		full.Replaced = true
	}
	return err
}

// recordsStand asks about what the last run saved about itself once more. Each file is
// asked about right before it goes, and these two go last: one that was written into since
// would be found when there is nothing else left of that run.
func (l *leaving) recordsStand() error {
	if core.StillOwn(l.last.Manifest, l.last.seen) != nil {
		return changedSinceLast([]string{l.last.Manifest})
	}
	if l.beside != nil && core.StillOwn(l.instructions(), l.beside) != nil {
		return changedSinceLast([]string{l.instructions()})
	}
	return nil
}

// forget takes away what the last run saved about itself, its manifest last.
func (l *leaving) forget() error {
	if l.beside != nil {
		if err := core.RemoveOwn(l.instructions(), l.beside); err != nil {
			return l.stuck(l.instructions(), err)
		}
	}
	if err := core.RemoveOwn(l.last.Manifest, l.last.seen); err != nil {
		return l.stuck(l.last.Manifest, err)
	}
	return nil
}
