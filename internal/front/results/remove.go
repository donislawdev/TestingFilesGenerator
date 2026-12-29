package results

import (
	"context"
	"errors"
	"io"
	"os"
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
	// gone says of every file it came to whether it is off the disk now, in the
	// order of the manifest.
	gone []bool
}

// Remove is the work of deleting the files of a run, the way tfg cleanup does
// it: what the manifest lists, whatever still holds what the run wrote, and
// nothing else. It hands back a Removal.
//
// It asks nobody. Whoever puts it in a queue has asked the person first, with the
// number of files in the question.
func Remove(r *Run, memory core.Memory) jobs.Work {
	none := r.Held() && r.Left() == 0
	return func(ctx context.Context, say func(jobs.Progress)) any {
		out := &Removal{Run: r}
		out.Err = out.remove(ctx, memory, say)
		if none && errors.Is(out.Err, os.ErrNotExist) {
			// All there was left is the manifest, and somebody was faster.
			out.Err = out.forget(ctx)
		}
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
	outcomes, err := audit.Removal{Dir: d.Run.Folder, Told: func(done int) {
		say(jobs.Progress{Checked: all, Removed: done, ToRemove: all})
	}}.Remove(ctx, found)
	for _, o := range outcomes {
		d.gone = append(d.gone, !o.Blocked)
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

// Removed takes in what deleting the files of a run came to. A run with nothing
// left is dropped. One with files that stayed keeps its place, and lets go of its
// list, which is read again without the others.
func (h *History) Removed(d *Removal) {
	switch {
	case d.Err == nil && d.Stayed == 0:
		h.Drop(d.Run)
	case d.Run.marks(d.gone):
		d.Run.letGo()
	}
}

// ReplacedBy is what a run did to one of these runs when it took its place, for
// Removed to take in. It is nil when it took none, or one from before the program
// was opened.
func (h *History) ReplacedBy(r *Run) *Removal {
	if r.instead == nil {
		return nil
	}
	at := slices.IndexFunc(h.Runs, func(one *Run) bool { return one != r && one.Manifest == r.instead.Manifest })
	if at < 0 {
		return nil
	}
	out := &Removal{Run: h.Runs[at], gone: r.instead.Gone}
	if !r.instead.Whole {
		out.Err = r.Err
	}
	return out
}

// marks takes in which files are off the disk, and says whether that is another
// answer than before. The last look at a file counts, because somebody may have put
// one back in the meantime. Deleting that was stopped looks at fewer files than there
// are, and the others stay as they were marked.
func (r *Run) marks(gone []bool) (changed bool) {
	for i, now := range gone {
		if i == len(r.gone) {
			r.gone = append(r.gone, false)
		}
		changed = changed || r.gone[i] != now
		r.gone[i] = now
	}
	return changed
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
