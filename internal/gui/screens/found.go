package screens

import (
	"context"
	"slices"
	"strconv"
	"time"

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
	// stage is the work the screen was built for.
	stage stage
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
//
// The run whose place it took is listed no more, or without the files that went.
func (f *found) take(r *results.Run) {
	was := f.runs.ReplacedBy(r)
	elsewhere := f.app.at == words.PlaceResults && f.runs.At() > 0 && (was == nil || was.Run != f.run())
	if elsewhere {
		f.runs.AddBehind(r)
	} else {
		f.runs.Add(r)
	}
	if was != nil {
		f.runs.Removed(was)
	}
	if elsewhere {
		f.again()
		return
	}
	f.show(0)
}

func (f *found) removed(d *results.Removal) {
	f.leaving = slices.DeleteFunc(f.leaving, func(one *results.Run) bool { return one == d.Run })
	elsewhere := f.run() != d.Run
	f.runs.Removed(d)
	if elsewhere {
		// Somebody looks at another run by now, which stays as it is.
		f.app.on.Tell(cameTo(d))
		f.again()
		return
	}
	if len(f.runs.Runs) > 0 {
		f.show(f.runs.At())
	}
	f.done = d
	f.again()
}

// moved hears of every job. How far a run is stands in the bar of the other
// screen, so this one is built again only when a job began or ended.
func (f *found) moved() {
	if at := f.app.stage(); at != f.stage {
		f.stage = at
		f.again()
		return
	}
	f.going.Fill()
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
		f.runs.Hold(run, run.Still(files))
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
		_, title, body := cameTo(f.done)
		if body == "" {
			body = words.NoFilesBody
		}
		return kit.Nothing("delete", title, body, f.chooses())
	}
	return kit.Nothing("history", words.NoFilesYet, words.NoFilesBody, f.chooses())
}

func (f *found) chooses() kit.Element {
	return kit.Button(kit.Press{Word: words.ChooseFormat, Icon: "grid", Rank: kit.Main, Do: f.app.goTo(words.PlaceCreate)})
}

func (f *found) heading(run *results.Run) kit.Element {
	var right []kit.Element
	if len(f.runs.Runs) > 1 {
		right = append(right, f.allRuns())
	}
	if run.Ending != results.Refused {
		right = append(right, kit.Button(kit.Press{Word: words.OpenFolder, Icon: "folder-open", Rank: kit.Main, Tip: core.Shown(run.Folder), Do: func() { f.app.sys.Show(run.Folder, false) }}))
	}
	if run.Ending == results.Refused {
		// The notice under it says that nothing was created, and why.
		return kit.Heading(words.PlaceResults, words.RunAt(run.Title, words.Clock(run.At)), right...)
	}
	where := core.Shown(run.Folder)
	return kit.HeadingOver(words.PlaceResults, headline(run), kit.Path(words.SavedIn(words.Moment(run.At, time.Now()), where), where), right...)
}

// allRuns is the list of runs to pick another one from.
func (f *found) allRuns() kit.Element {
	all := make([]kit.Option, len(f.runs.Runs))
	for i, r := range f.runs.Runs {
		all[i] = kit.Option{Value: strconv.Itoa(i), Label: words.RunAt(r.Title, words.Clock(r.At))}
	}
	return kit.Pick(words.WhichRun, strconv.Itoa(f.runs.At()), all, func(v string) {
		if at, err := strconv.Atoi(v); err == nil {
			f.show(at)
		}
	})
}

// tells says that the end of a run shows here by itself.
func (f *found) tells(run *results.Run) bool {
	return f.app.at == words.PlaceResults && f.run() == run
}

// toneOf is how well a run went.
func toneOf(run *results.Run) kit.Tone {
	switch run.Ending {
	case results.Whole:
		return kit.Fine
	case results.Partly, results.Stopped:
		return kit.Careful
	case results.Broken, results.Refused:
	}
	return kit.Bad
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
		var stop []kit.Element
		if now := f.deleting(); now != nil {
			stop = append(stop, f.app.stops(now))
		}
		out = append(out, kit.NoticeOf(kit.Plain, f.going.Element(), stop...))
	}
	switch run.Ending {
	case results.Stopped:
		out = append(out, kit.Notice(kit.Careful, words.RunStopped, words.FilesStay))
	case results.Broken:
		out = append(out, kit.Notice(kit.Bad, words.RunFailed, words.InTurn(results.Reason(run.Err), words.FilesStay)))
	case results.Refused:
		out = append(out, kit.Notice(kit.Bad, words.RunRefused, results.Reason(run.Err),
			kit.Button(kit.Press{Word: words.BackToTheSet, Icon: "arrow-back", Do: f.app.goTo(words.PlaceCreate)})))
	case results.Whole, results.Partly:
	}
	if f.lost != nil {
		out = append(out, kit.Notice(kit.Careful, words.ListGone, words.ListGoneBody))
	}
	if f.done != nil {
		out = append(out, kit.Notice(cameTo(f.done)))
	}
	for _, note := range run.Notes {
		out = append(out, kit.Notice(kit.Plain, words.Noted, words.Ended(note)))
	}
	return out
}

// deleting is the work that takes away the files of the run on the screen, or nil
// while that waits. Runs are deleted in the order they were asked for.
func (f *found) deleting() *jobs.Job {
	now := f.app.queue.Now()
	if now == nil || !now.Deletes || len(f.leaving) == 0 || f.leaving[0] != f.run() {
		return nil
	}
	return now
}

// progress is how far that is, in the notice over the files.
func (f *found) progress() kit.Element {
	now := f.deleting()
	if now == nil {
		return kit.Saying(words.DeletingFiles, words.Waiting)
	}
	return kit.Saying(progress(now))
}

// cameTo is how deleting files ended.
func cameTo(d *results.Removal) (tone kit.Tone, title, body string) {
	title = words.Deleted(d.Gone, d.Stayed)
	if d.Gone+d.Stayed == 0 && d.Err == nil {
		title = words.RecordGone
	}
	switch {
	case d.Err != nil:
		return kit.Bad, title, results.Reason(d.Err)
	case d.Stayed > 0:
		return kit.Careful, title, words.DeletedStayed
	case d.Edited != "":
		return kit.Careful, title, words.InstructionsStayed(core.Shown(d.Edited))
	}
	return kit.Fine, title, ""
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

// deletes is the button that takes the files of a run away. It stands apart from
// the others, and asks first. When the files are gone and the system would not let go
// of their manifest, it is another try at that.
func (f *found) deletes(run *results.Run) kit.Element {
	left := run.Left()
	if run.Manifest == "" {
		return kit.Space()
	}
	p := kit.Press{Word: words.DeleteFiles(left), Icon: "delete", Tip: words.TipDelete}
	title, body, yes := words.DeleteAsk(left), words.DeleteBody, words.DeleteYes(left)
	if left == 0 {
		p.Word, p.Tip = words.DeleteRecord, words.TipDeleteRecord
		title, body, yes = words.DeleteRecordAsk, words.DeleteRecordBody, words.DeleteRecordYes
	}
	p.Do = func() {
		f.app.on.Ask(kit.Ask{Title: title, Body: body, Yes: yes, No: words.Cancel, Deletes: true, Do: func() { f.delete(run) },
			About: []kit.Element{kit.Fact(words.DetailFolder, core.Shown(run.Folder))}})
	}
	return kit.Button(p).Off(slices.Contains(f.leaving, run))
}

func (f *found) delete(run *results.Run) {
	f.leaving = append(f.leaving, run)
	f.app.queue.AddDeleting(words.DeletingFiles, results.Remove(run, maker().Memory))
	f.again()
}
