package screens

import (
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// work is one thing after another beside the window, as every screen shows it: the files
// that are being made or deleted, and apart from them the tools.
type work struct{ *jobs.Queue }

// stage is which work is on and how much waits behind it. As long as it is the same
// one, all that changes is how far the work is, and the buttons beside that are left
// as they are. A button that is built again under a finger never hears the finger go
// up, and this happens ten times a second.
type stage struct {
	job    *jobs.Job
	state  jobs.State
	behind int
}

func (w work) stage() stage {
	now := w.Now()
	if now == nil {
		return stage{}
	}
	return stage{now, now.State, len(w.Behind())}
}

// share is the thin bar under a place of the rail: how far the work is, or nothing when
// there is none.
func (w work) share() float64 {
	now := w.Now()
	if now == nil {
		return 0
	}
	return max(0.02, now.Progress.Share())
}

// button ends the work that is going.
func (w work) button(now *jobs.Job) kit.Element {
	p := kit.Press{Name: buttonStop, Word: words.Stop, Icon: "media-stop", Tip: words.TipStop, Keys: "Esc", Do: func() { w.Stop(now) }}
	if now.Deletes {
		p.Tip = words.TipStopDelete
	}
	if now.State == jobs.Stopping {
		p.Word = words.StoppingNow
	}
	return kit.Button(p).Off(now.State == jobs.Stopping)
}

func (w work) stop() {
	if now := w.Now(); now != nil {
		w.Stop(now)
	}
}

// progress is a job in words.
func progress(j *jobs.Job) (what, note string) {
	p := j.Progress
	switch {
	case j.State == jobs.Waiting:
		return words.Waiting, ""
	case p.Removed > 0:
		return words.DeletingFile(int64(min(p.Removed+1, p.ToRemove)), int64(p.ToRemove)), ""
	case p.ToRemove > 0:
		return words.CheckingFiles, words.PlannedOf(int64(p.Checked), int64(p.ToRemove))
	case j.Deletes:
		return words.CheckingFiles, ""
	case !p.Writes() && p.ToPlan > 0:
		return words.PlanningNow, words.InTurn(words.PlannedOf(int64(p.Planned), int64(p.ToPlan)), words.KeepWorking)
	case !p.Writes():
		return words.PlanningNow, words.KeepWorking
	}
	what = words.CreatingFile(int64(min(p.FilesDone+1, p.FilesTotal)), int64(p.FilesTotal))
	note = words.DoneOf(text.HumanBytes(p.BytesDone), text.HumanBytes(p.BytesTotal))
	if left, known := p.Left(j.Elapsed); known {
		note += ", " + strings.TrimSpace(text.TimeLeft(text.Roughly(left)))
	}
	return what, note
}
