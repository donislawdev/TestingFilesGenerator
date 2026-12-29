package screens

import (
	"context"
	"slices"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// found is the screen that lists what runs left behind.
type found struct {
	app  *App
	runs results.History
	// files is the list of the run that is shown.
	files *files

	reading *jobs.Latest
	// lost is why the files of the run cannot be listed.
	lost error
	// done is what deleting files came to, until another run is shown.
	done *results.Removal
	// leaving are the runs whose files are being deleted, or will be, and going
	// is how far that is.
	leaving []*results.Run
	going   *kit.Slot
}

func newFound(a *App) *found {
	f := &found{app: a}
	f.reading = jobs.NewLatest(a.on.Post, 0)
	f.files = newFiles(f)
	f.going = a.on.Slot(f.progress)
	return f
}

// ---- what happens to the runs

// take puts a run that ended at the front. It is shown, unless a person is
// looking at another one.
func (f *found) take(r *results.Run) {
	if f.app.at == words.PlaceResults && f.runs.At() > 0 {
		f.runs.AddBehind(r)
		f.again()
		return
	}
	f.runs.Add(r)
	f.show(0)
}

func (f *found) removed(d *results.Removal) {
	f.leaving = slices.DeleteFunc(f.leaving, func(one *results.Run) bool { return one == d.Run })
	if d.Err == nil && d.Stayed == 0 {
		f.runs.Drop(d.Run)
	}
	if len(f.runs.Runs) > 0 {
		f.show(f.runs.At())
	}
	f.done = d
	f.again()
}

// moved hears of every job. How far a run is stands in the bar of the other
// screen, so this one is built again only when a job began or ended.
func (f *found) moved(j *jobs.Job) {
	switch {
	case j.State != jobs.Running || f.run() == nil:
		f.again()
	case j.Deletes:
		f.going.Fill()
	}
}

// open shows the files of one run.
func (f *found) open(r *results.Run) {
	for i, one := range f.runs.Runs {
		if one == r {
			f.show(i)
		}
	}
	f.app.Go(words.PlaceResults)
}

// show makes a run the one on the screen, and reads its files again when they
// were let go of.
func (f *found) show(at int) {
	f.lost, f.done = nil, nil
	run := f.runs.Show(at)
	f.files.only("")
	if !run.Held() && run.Manifest != "" {
		f.readAgain(run)
	}
	f.again()
}

func (f *found) readAgain(run *results.Run) {
	f.reading.Ask(func(ctx context.Context) func() {
		files, err := run.Read(ctx)
		return func() { f.read(run, files, err) }
	})
}

func (f *found) read(run *results.Run, files results.Files, err error) {
	if f.runs.Shown() != run {
		return
	}
	if f.lost = err; err == nil {
		f.runs.Hold(run, files)
	}
	f.files.narrow()
	f.again()
}

func (f *found) again() {
	if f.app.at == words.PlaceResults {
		f.app.again()
	}
}

// run is the one that is shown, or nil.
func (f *found) run() *results.Run { return f.runs.Shown() }

// ---- the screen

func (f *found) screen() kit.Element {
	run := f.run()
	if run == nil {
		return f.nothing()
	}
	parts := []kit.Element{f.heading(run)}
	parts = append(parts, f.notices(run)...)
	if run.Held() && run.Len() > 0 {
		parts = append(parts, kit.Row(kit.GapM, kit.Filters(f.files.outcome, counts(run), f.files.pressed), kit.Space(), f.deletes(run)).Wide())
	}
	return kit.Screen(append(parts, f.files.element(run))...)
}

func (f *found) nothing() kit.Element {
	if now := f.app.queue.Now(); now != nil {
		return kit.Nothing("history", words.WorkingOnIt, words.WorkingOnBody, f.app.stops(now))
	}
	if f.done != nil {
		return kit.Nothing("delete", words.Deleted(f.done.Gone, f.done.Stayed), words.NoFilesBody, f.chooses())
	}
	return kit.Nothing("history", words.NoFilesYet, words.NoFilesBody, f.chooses())
}

func (f *found) chooses() kit.Element {
	return kit.Button(kit.Press{Word: words.ChooseFormat, Rank: kit.Main, Do: f.app.goTo(words.PlaceCreate)})
}

func (f *found) heading(run *results.Run) kit.Element {
	var right []kit.Element
	if len(f.runs.Runs) > 1 {
		right = append(right, f.allRuns())
	}
	if run.Ending != results.Refused {
		right = append(right, kit.Button(kit.Press{Word: words.OpenFolder, Rank: kit.Main, Tip: core.Shown(run.Folder), Do: func() { f.app.sys.Show(run.Folder, false) }}))
	}
	says := headline(run)
	if run.Ending == results.Refused {
		// The notice under it says that nothing was created, and why.
		says = words.RunAt(run.Title, words.Clock(run.At))
	}
	return kit.Heading(words.PlaceResults, says, right...)
}

// allRuns is the list of runs to pick another one from.
func (f *found) allRuns() kit.Element {
	all := make([]kit.Option, len(f.runs.Runs))
	for i, r := range f.runs.Runs {
		all[i] = kit.Option{Value: strconv.Itoa(i), Label: words.RunAt(r.Title, words.Clock(r.At))}
	}
	return kit.Pick(strconv.Itoa(f.runs.At()), all, func(v string) {
		if at, err := strconv.Atoi(v); err == nil {
			f.show(at)
		}
	})
}

// headline is how a run came to its end, in one sentence.
func headline(run *results.Run) string {
	switch run.Ending {
	case results.Refused:
		return words.RunRefused
	case results.Stopped, results.Broken:
		return words.CreatedOf(run.Made, run.Asked)
	case results.Whole, results.Partly:
	}
	return words.Created(run.Made, run.Failed)
}

// notices are what a person has to know before the list: why a run did not get
// to its end, and what was noted on the way.
func (f *found) notices(run *results.Run) []kit.Element {
	var out []kit.Element
	if slices.Contains(f.leaving, run) {
		out = append(out, f.going.Element())
	}
	switch run.Ending {
	case results.Stopped:
		out = append(out, kit.Notice(kit.Careful, words.RunStopped, words.FilesStay))
	case results.Broken:
		out = append(out, kit.Notice(kit.Bad, words.RunFailed, words.InTurn(results.Reason(run.Err), words.FilesStay)))
	case results.Refused:
		out = append(out, kit.Notice(kit.Bad, words.RunRefused, results.Reason(run.Err),
			kit.Button(kit.Press{Word: words.BackToTheSet, Do: f.app.goTo(words.PlaceCreate)})))
	case results.Whole, results.Partly:
	}
	if f.lost != nil {
		out = append(out, kit.Notice(kit.Careful, words.ListGone, words.ListGoneBody))
	}
	if f.done != nil {
		out = append(out, f.deleted())
	}
	for _, note := range run.Notes {
		out = append(out, kit.Notice(kit.Plain, words.Noted, words.Ended(note)))
	}
	return out
}

// progress is how far deleting files is, over the files it is about.
func (f *found) progress() kit.Element {
	now := f.app.queue.Now()
	if now == nil || !now.Deletes {
		return kit.Notice(kit.Plain, words.DeletingFiles, words.Waiting)
	}
	what, note := progress(now)
	return kit.Notice(kit.Plain, what, note, f.app.stops(now))
}

func (f *found) deleted() kit.Element {
	d := f.done
	switch {
	case d.Err != nil:
		return kit.Notice(kit.Bad, words.Deleted(d.Gone, d.Stayed), results.Reason(d.Err))
	case d.Stayed > 0:
		return kit.Notice(kit.Careful, words.Deleted(d.Gone, d.Stayed), words.DeletedStayed)
	case d.Edited != "":
		return kit.Notice(kit.Careful, words.Deleted(d.Gone, d.Stayed), words.InstructionsStayed(core.Shown(d.Edited)))
	}
	return kit.Notice(kit.Fine, words.Deleted(d.Gone, d.Stayed), "")
}

// counts are the filters over the list: how many files have each answer. An
// answer no file has is left out.
func counts(run *results.Run) []kit.Option {
	out := []kit.Option{{Value: "", Label: words.AllOf(int64(run.Len()))}}
	for _, one := range []struct {
		outcome string
		says    func(int64) string
	}{{manifest.OutcomeAccept, words.ShouldAccept}, {manifest.OutcomeReject, words.ShouldReject}, {manifest.OutcomeUnspecified, words.RulesDecide}} {
		if n := run.Counts[one.outcome]; n > 0 {
			out = append(out, kit.Option{Value: one.outcome, Label: one.says(n)})
		}
	}
	return out
}

// ---- deleting

// deletes is the button that takes the files of a run away. It is quiet, stands
// apart from the others, and asks first.
func (f *found) deletes(run *results.Run) kit.Element {
	if run.Manifest == "" || run.Made == 0 {
		return kit.Space()
	}
	return kit.Button(kit.Press{Word: words.DeleteFiles, Rank: kit.Seldom, Tip: words.TipDelete, Do: func() {
		f.app.on.Ask(kit.Ask{Title: words.DeleteAsk(run.Made), Body: words.DeleteBody,
			About: []kit.Element{kit.Fact(words.DetailFolder, core.Shown(run.Folder))},
			Yes:   words.DeleteYes(run.Made), No: words.Cancel, Deletes: true, Do: func() {
				f.leaving = append(f.leaving, run)
				f.app.queue.AddDeleting(words.DeletingFiles, results.Remove(run, maker().Memory))
				f.again()
			}})
	}}).Off(slices.Contains(f.leaving, run))
}
