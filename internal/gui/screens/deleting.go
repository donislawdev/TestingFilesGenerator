package screens

import (
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// deleting takes the files of a run away.
type deleting struct {
	f *found
	// runs are those whose files are being deleted, or will be, and going is how far
	// that is.
	runs  []*results.Run
	going *kit.Slot
}

func newDeleting(f *found) *deleting {
	d := &deleting{f: f}
	d.going = f.app.on.Slot(d.progress)
	return d
}

func (d *deleting) has(run *results.Run) bool { return slices.Contains(d.runs, run) }

func (d *deleting) ended(run *results.Run) {
	d.runs = slices.DeleteFunc(d.runs, func(one *results.Run) bool { return one == run })
}

// now is the work that takes away the files of the run on the screen, or nil while that
// waits. Runs are deleted in the order they were asked for.
func (d *deleting) now() *jobs.Job {
	now := d.f.app.work.Now()
	if now == nil || !now.Deletes || len(d.runs) == 0 || d.runs[0] != d.f.run() {
		return nil
	}
	return now
}

// notice says over the files how far that is, and progress is that in words.
func (d *deleting) notice() kit.Element {
	var stop []kit.Element
	if now := d.now(); now != nil {
		stop = append(stop, d.f.app.work.button(now))
	}
	return kit.NoticeOf(kit.Plain, d.going.Element(), stop...)
}

func (d *deleting) progress() kit.Element {
	now := d.now()
	if now == nil {
		return kit.Saying(words.DeletingFiles, words.Waiting)
	}
	return kit.Saying(progress(now))
}

// button takes the files of a run away. It stands apart from the others, and asks
// first. When the files are gone and the system would not let go of their manifest, it
// is another try at that.
func (d *deleting) button(run *results.Run) kit.Element {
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
		d.f.app.on.Ask(kit.Ask{Title: title, Body: body, Yes: yes, No: words.Cancel, Deletes: true, Do: func() { d.delete(run) },
			About: []kit.Element{kit.Fact(words.DetailFolder, core.Shown(run.Folder))}})
	}
	return kit.Button(p).Off(d.has(run))
}

func (d *deleting) delete(run *results.Run) {
	d.runs = append(d.runs, run)
	d.f.app.work.AddDeleting(words.DeletingFiles, results.Remove(run, d.f.app.keep.maker().Memory))
	d.f.again()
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
