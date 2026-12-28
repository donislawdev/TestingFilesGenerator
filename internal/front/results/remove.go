package results

import (
	"context"
	"errors"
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
	// Err is why it did not go on. What was deleted before it is gone.
	Err error
}

// Remove is the work of deleting the files of a run, the way tfg cleanup does
// it: what the manifest lists, whatever still holds what the run wrote, and
// nothing else. It hands back a Removal.
func Remove(r *Run, memory core.Memory) jobs.Work {
	return func(ctx context.Context, _ func(jobs.Progress)) any {
		out := &Removal{Run: r}
		out.Err = out.remove(ctx, memory)
		return out
	}
}

func (d *Removal) remove(ctx context.Context, memory core.Memory) error {
	// The folder may hold the manifest of a later run by now, and its files are
	// not the ones that were asked about.
	now, err := stampOf(d.Run.Manifest)
	if err != nil {
		return err
	}
	if now != d.Run.saved {
		return ErrReplaced
	}
	claims, err := manifest.ReadClaims(ctx, d.Run.Manifest, memory.On(core.MachineMemory).Run)
	if err != nil {
		return err
	}
	found, err := audit.Inspect(ctx, d.Run.Folder, claims)
	if err != nil {
		return err
	}
	outcomes, err := audit.Remove(ctx, d.Run.Folder, found, false)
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
	return d.Run.forget()
}

// forget takes away what the run saved beside its files. The instructions go
// first, so a manifest that is still there names nothing that is not.
func (r *Run) forget() error {
	for _, path := range []string{r.Instructions, r.Manifest} {
		if path == "" {
			continue
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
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
