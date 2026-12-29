package results

import (
	"context"
	"fmt"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// Make is the work of making the files of a set. It hands back a *Run, whatever
// happened, so nothing that ended ever ends in silence. from is the screen it was started
// on, by the name its surface has for it.
func Make(title, from string, set state.Settled) jobs.Work {
	return func(ctx context.Context, say func(jobs.Progress)) any {
		opt := set.Options
		opt.OnPlanned = func(done, total int) { say(jobs.Progress{Planned: done, ToPlan: total}) }
		opt.OnProgress = func(p engine.Progress) { say(jobs.Progress{Progress: p}) }
		opt.OnReplacing = func(checked, removed, total int) {
			say(jobs.Progress{Checked: checked, Removed: removed, ToRemove: total})
		}
		run := &Run{Title: title, From: from, At: time.Now(), Folder: opt.OutDir, Asked: state.SumOf(set.Targets).Files}
		run.limits = limitsOf(set.Targets)
		planned, err := engine.PlanContext(ctx, set.Copies(), opt)
		if err != nil {
			run.take(nil, err)
			return run
		}
		res, err := engine.Run(ctx, planned, opt)
		run.take(res, err)
		run.save(ctx, res, opt)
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
func (r *Run) save(ctx context.Context, res *engine.Result, opt engine.Options) {
	if res == nil || !res.Started || len(res.Manifest.Files) == 0 {
		// Stopped inside its first file, it left nothing. A list of no files would
		// only make the next run take another number.
		return
	}
	saved, err := engine.SaveRecord(res, opt)
	if err != nil {
		r.Ending, r.Err = Broken, fmt.Errorf("%s: %w", text.ManifestNotSaved(saved.Manifest), err)
		return
	}
	r.Manifest, r.Instructions = saved.Manifest, saved.Instructions
	// A run that was stopped saved them too. One that cannot be read back, because
	// somebody took it away in the moment since, counts as changed from here on.
	whole := context.WithoutCancel(ctx)
	r.ownManifest, _ = audit.Own(whole, saved.Manifest)
	r.ownInstructions, _ = audit.Own(whole, saved.Instructions)
	if saved.Missed != nil {
		// The files are not failed by it. Silence would leave a button missing
		// and no reason given.
		r.Notes = append(r.Notes, text.InstructionsNotSaved(core.Shown(saved.Missed.Path), core.ShownText(text.Refusal(saved.Missed.Err, ""))))
	}
}

// History is the runs since the program was opened, the newest first, and which of
// them somebody looks at. That one alone holds its files.
type History struct {
	Runs []*Run
	at   int
}

// At is the place of the run that is looked at, and Shown the run itself, or nil
// before there is any.
func (h *History) At() int { return h.at }

func (h *History) Shown() *Run {
	if h.at >= len(h.Runs) {
		return nil
	}
	return h.Runs[h.at]
}

// Add puts a run at the front, where it is looked at.
func (h *History) Add(r *Run) {
	h.Runs = append([]*Run{r}, h.Runs...)
	h.Show(0)
}

// AddBehind puts a run at the front while somebody looks at another one, which
// keeps its files and its place on the screen. With no other one it is Add.
func (h *History) AddBehind(r *Run) {
	if len(h.Runs) == 0 {
		h.Add(r)
		return
	}
	h.Runs = append([]*Run{r}, h.Runs...)
	h.at++
	r.letGo()
}

// Show makes a run the one that is looked at.
func (h *History) Show(at int) *Run {
	h.at = at
	for i, r := range h.Runs {
		if i != at {
			r.letGo()
		}
	}
	return h.Shown()
}

// Hold gives a run its files back. Somebody may look at another run by the time
// they are read, and then they are not kept.
func (h *History) Hold(r *Run, f Files) bool {
	if h.Shown() != r {
		return false
	}
	r.list = f.list
	return true
}
