package results

import (
	"context"
	"fmt"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// Make is the work of making the files of a set. It hands back a *Run, whatever
// happened, so nothing that ended ever ends in silence.
func Make(title string, set state.Settled) jobs.Work {
	return func(ctx context.Context, say func(jobs.Progress)) any {
		opt := set.Options
		opt.OnPlanned = func(done, total int) { say(jobs.Progress{Planned: done, ToPlan: total}) }
		opt.OnProgress = func(p engine.Progress) { say(jobs.Progress{Progress: p}) }
		run := &Run{Title: title, At: time.Now(), Folder: opt.OutDir, Asked: state.SumOf(set.Targets).Files}
		run.limits = limitsOf(set.Targets)
		planned, err := engine.PlanContext(ctx, set.Copies(), opt)
		if err != nil {
			run.take(nil, err)
			return run
		}
		res, err := engine.Run(ctx, planned, opt)
		run.take(res, err)
		run.save(res, opt)
		run.Free, run.FreeKnown = room(opt.OutDir)
		return run
	}
}

func limitsOf(targets []engine.Target) map[string]int64 {
	out := map[string]int64{}
	for _, t := range targets {
		if t.BoundaryLimit > 0 {
			out[t.ID] = t.BoundaryLimit
		}
	}
	return out
}

// save writes the manifest, also of a run that was stopped: it is the only
// record of what is on the disk, and deleting the files starts from it.
func (r *Run) save(res *engine.Result, opt engine.Options) {
	if res == nil || !res.Started {
		return
	}
	saved, err := engine.SaveRecord(res, opt)
	if err != nil {
		r.Ending, r.Err = Broken, fmt.Errorf("%s: %w", text.ManifestNotSaved(saved.Manifest), err)
		return
	}
	r.Manifest, r.Instructions = saved.Manifest, saved.Instructions
	if r.saved, err = stampOf(saved.Manifest); err != nil {
		// Somebody took it away in the moment since. The files are listed for as
		// long as this run is the one that is looked at.
		r.saved = stamp{}
	}
	if saved.Missed != nil {
		// The files are not failed by it. Silence would leave a button missing
		// and no reason given.
		r.Notes = append(r.Notes, text.InstructionsNotSaved(core.Shown(saved.Missed.Path), core.ShownText(text.Refusal(saved.Missed.Err, ""))))
	}
}

// History is the runs since the program was opened, the newest first.
type History struct{ Runs []*Run }

// Add puts a run at the front. The files of the runs before it are let go.
func (h *History) Add(r *Run) {
	h.Runs = append([]*Run{r}, h.Runs...)
	h.Show(0)
}

// Show makes a run the one that keeps its files.
func (h *History) Show(at int) *Run {
	for i, r := range h.Runs {
		if i != at {
			r.letGo()
		}
	}
	return h.Runs[at]
}
