package engine

import (
	"context"
	"errors"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// Result is what a run produced.
type Result struct {
	Manifest *manifest.Manifest
	// Failures counts files that could not be produced. A run with failures
	// keeps its good files and reports the partial outcome.
	Failures int

	// Started says whether the run got past its preflight checks.
	//
	// A manifest is written even when a run is cut short, because otherwise
	// cleanup has nothing to work from. That rule was applied one step too
	// wide: a run refused before it wrote anything also produced a manifest,
	// which replaced the record of an earlier run and left that run's files
	// with nothing able to remove them. A refused run has nothing to record.
	Started bool

	// NotesSaid is every note of the run as a sentence, by the English the
	// manifest holds - one entry for each different note rather than one for
	// each file, so a million files with the same note cost one. A window says
	// the notes in its own language from here, and the manifest stays English.
	NotesSaid map[string]core.Said

	// RunNotes is what the run says about itself rather than about a file:
	// the memory of the machine could not be read, a file was written past
	// the memory setting, the names took a number. Not in the manifest, which
	// describes files - these describe the machine and the directory the run
	// happened in, and a manifest that changed with them would record
	// something other than the files beside it. A numbered name needs no note
	// there either: the manifest lists the names as they are on the disk.
	RunNotes []core.Said

	// Number is the number every name of this run carries, its manifest's
	// among them, when Options.NumberIfTaken found the directory holding names
	// the run would write - and 0 when the names are the ones planned. The
	// files of the plan were renamed to carry it, and SaveRecord saves the
	// manifest under it.
	Number int

	// Hold is what this run was worked out to hold at its end, against what
	// its memory setting gives it (PredictHold), before its first byte. A
	// window says it after a preview and after a run, and the command line
	// says it before the run from its own forecast.
	Hold HoldForecast

	// Replaced is what was deleted to make room for this run, and nil for a run
	// that replaced none.
	Replaced *Replaced

	// last is the run that goes before this one writes, or nil.
	last *leaving

	// reservation is the run's hold on its manifest name, taken before the
	// first file and handed to SaveRecord, which saves through it. Nil for a
	// dry run and for a run refused before it reserved anything.
	reservation *manifest.Reservation
}

// Run writes a planned set of files.
//
// Each file is written under a temporary name and only then renamed, so the
// output directory never holds an incomplete file. That invariant covers the
// process ending - Ctrl+C, kill, a CI timeout. It does not cover power loss,
// because that would need a flush per file and ten thousand of those is a
// real cost.
//
// A manifest is returned even when the run is cut short, otherwise cleanup
// has nothing to work with.
//
// The writing itself happens over several goroutines, and everything about
// that lives in parallel.go - including why, and what it measured. What stays
// here is everything a run does exactly once: the checks that decide whether
// it may start at all, and the reading back of the answers in the order the
// plan lists them.
func Run(ctx context.Context, files []PlannedFile, opt Options) (*Result, error) {
	m := newManifest(opt)
	res := &Result{Manifest: m}

	// Whether this run may start at all, and under which names - see mayStart.
	opt, err := res.mayStart(ctx, files, opt)
	if err != nil {
		return res, err
	}
	limits := opt.memoryLimits()
	res.noteMemory(limits)
	res.Hold = predictHold(len(files), limits)

	if opt.DryRun {
		// Nothing is written. Every entry is what would have been produced,
		// which is the same planning path the real run uses rather than a
		// separate one that can drift away from it.
		res.Started = true
		res.noteWouldReplace()
		for _, f := range files {
			m.Add(res.entryFor(f, wrote{}, false, nil))
		}
		m.Run.Complete = true
		return res, nil
	}

	release, err := holdDirectory(opt.OutDir)
	if err != nil {
		return res, err
	}
	// Given back however this run ends, including one stopped part way: the
	// signal cancels the context, Run returns, and this runs. What it cannot
	// cover is the process being killed outright, and that is why the refusal
	// of a directory with a run in it names the file to remove.
	defer release()

	// The last run goes now, when this one replaces it.
	if err := res.makeRoom(ctx, files, opt); err != nil {
		return res, err
	}

	// The manifest name is taken before the first file, not after the last one.
	// reserveManifest says why, and in which words a refusal comes back.
	if res.reservation, err = reserveManifest(ManifestPath(opt), opt.OutDir); err != nil {
		return res, err
	}

	// Past this point the run owns the name and may write. Started says so, and
	// it is what tells the caller a manifest is worth saving - set here rather
	// than before the claim, because a run that could not take the name has
	// written nothing and has nothing to record. It used to be set earlier, so
	// a refused claim was followed by a second message about failing to write
	// the manifest it had just been told it could not have.
	res.Started = true

	// Given back if this run ends without writing one, or the name would stay
	// taken by a run that never happened.
	defer func() {
		if !res.Manifest.Run.Complete && res.Failures == 0 && len(res.Manifest.Files) == 0 {
			_ = res.reservation.Release()
			res.reservation = nil
		}
	}()

	// The files are written over several goroutines. Everything that runs
	// beside anything else lives in parallel.go, including the measurements
	// that put it there.
	queue := queueFor(files, limits.Run, core.Workers(len(files)))
	written := writeAll(ctx, files, opt.OutDir, newProgressGate(files, opt.OnProgress), queue)
	res.noteOverrun(queue.Overrun())

	if stopped := res.readBack(ctx, files, written); stopped != nil {
		m.Run.Complete = false
		return res, stopped
	}

	m.Run.Complete = true
	return res, nil
}

// readBack puts what the writers did into the manifest, and says what stopped
// the run when something did.
//
// In the order the plan lists, on one goroutine alone. Two things rest on that
// and neither is tidiness:
//
//   - the manifest keeps the order it has always had, which is the order
//     cleanup prints to a person before deleting from it,
//   - a run stopped part way names the LOWEST cancelled file rather than
//     whichever writer happened to notice first, so the same interruption
//     reports the same thing on every machine.
func (res *Result) readBack(ctx context.Context, files []PlannedFile, written []fileResult) error {
	var stopped error
	for i, r := range written {
		switch {
		case r.ok:
			res.Manifest.Add(res.entryFor(files[i], r.wrote, true, nil))
		case r.err == nil:
			// Never started. A cancelled run leaves these behind and they are
			// neither a success nor a failure, so they get no entry - which is
			// what the sequential loop did by never reaching them.
		case errors.Is(r.err, context.Canceled) || errors.Is(r.err, context.DeadlineExceeded):
			// A writer stopped half way through wrote nothing that survived,
			// so there is nothing to record about it either.
			if stopped == nil {
				stopped = r.err
			}
		default:
			// One file failing does not end the run. Nine thousand good
			// files are worth keeping, and the entry says what went wrong.
			res.Failures++
			res.Manifest.Add(res.entryFor(files[i], wrote{}, false, r.err))
		}
	}

	// A stopped run keeps every file that FINISHED, which may leave a hole
	// where a writer was cut off. The sequential loop could only ever leave a
	// contiguous prefix, so this is the one thing a person can observe that
	// changed - decided by the owner on 2026-09-06, and the alternative is
	// worse in a way untouchable rule 7 names: a finished file with no entry
	// in the manifest is a file no command of this tool can remove.
	if stopped == nil && ctx.Err() != nil {
		stopped = ctx.Err()
	}
	return stopped
}
