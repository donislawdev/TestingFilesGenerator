package results

import (
	"context"
	"errors"
	"io"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// Removal is what came of deleting the files of a run.
type Removal struct {
	Run *Run
	// Gone is how many were deleted, and Stayed how many are still there: they
	// were changed after the run, or the system would not let go of them.
	Gone, Stayed int64
	// Edited is the instructions beside the files when somebody wrote into them
	// after the run. They are that person's now, so they stay.
	Edited string
	// Err is why it did not go on. What was deleted before it is gone.
	Err error
}

// Remove is the work of deleting the files of a run, the way tfg cleanup does
// it: what the manifest lists, whatever still holds what the run wrote, and
// nothing else. It hands back a Removal.
//
// It asks nobody. Whoever puts it in a queue has asked the person first, with the
// number of files in the question.
func Remove(r *Run, memory core.Memory) jobs.Work {
	return func(ctx context.Context, say func(jobs.Progress)) any {
		out := &Removal{Run: r}
		out.Err = out.remove(ctx, memory, say)
		return out
	}
}

func (d *Removal) remove(ctx context.Context, memory core.Memory, say func(jobs.Progress)) error {
	var claims manifest.Claims
	err := d.Run.ownManifest.Read(ctx, func(opened io.Reader) (err error) {
		claims, err = manifest.ReadClaimsIn(ctx, opened, d.Run.Manifest, memory.On(core.MachineMemory).Run)
		return err
	})
	if err != nil {
		return replaced(err)
	}
	all := len(claims.Files)
	found, err := audit.InspectTelling(ctx, d.Run.Folder, claims, func(done int) { say(jobs.Progress{Checked: done, ToRemove: all}) })
	if err != nil {
		return err
	}
	outcomes, err := audit.RemoveTelling(ctx, d.Run.Folder, found, false, func(done int) {
		say(jobs.Progress{Checked: all, Removed: done, ToRemove: all})
	})
	for _, o := range outcomes {
		switch {
		case o.Removed:
			d.Gone++
		case o.Blocked:
			d.Stayed++
		}
	}
	if err != nil || d.Stayed > 0 {
		// The manifest stays with the files: it is the only list of them.
		return err
	}
	return d.forget(ctx)
}

// forget takes away what the run saved beside its files, unless somebody has
// written into it. The instructions go first, so a manifest that is still there
// names nothing that is not.
func (d *Removal) forget(ctx context.Context) error {
	err := d.Run.ownInstructions.Remove(ctx)
	if errors.Is(err, audit.ErrChanged) {
		d.Edited, err = d.Run.Instructions, nil
	}
	if err != nil {
		return err
	}
	return replaced(d.Run.ownManifest.Remove(ctx))
}

// Drop takes a run out of the history. The one after it is looked at next, when it
// was the one that is.
func (h *History) Drop(r *Run) {
	at := slices.Index(h.Runs, r)
	if at < 0 {
		return
	}
	h.Runs = slices.Delete(h.Runs, at, at+1)
	if at < h.at || h.at == len(h.Runs) {
		h.at = max(0, h.at-1)
	}
}
