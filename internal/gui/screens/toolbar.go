package screens

import (
	"cmp"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/toolrun"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// toolBar says what a tool needs, how far it is or what it came to, and holds the one main
// action.
type toolBar struct {
	t    *tools
	slot *kit.Slot
	// going is how far the tool is, and stage the one the bar was built for.
	going *kit.Slot
	stage stage
	// asked is when a tool was last asked to start.
	asked time.Time
}

func newToolBar(t *tools) *toolBar {
	b := &toolBar{t: t}
	b.slot, b.going = t.app.on.Slot(b.element), t.app.on.Slot(b.far)
	return b
}

// twice says that this press follows another one so closely that both are one, as a double
// click is.
func (b *toolBar) twice() bool {
	again := time.Since(b.asked) < onePress
	b.asked = time.Now()
	return again
}

func (b *toolBar) button(p kit.Press) kit.Element { return inBar(b.t.app.on.Room(), p) }

func (b *toolBar) element() kit.Element {
	t := b.t
	d, now, last := t.box.Tool(), t.work.Now(), t.last[t.box.ID()]
	empty, missing := t.box.Missing()
	switch {
	case now != nil:
		return kit.Bar(b.going.Element().Share(), b.stop(now), b.act(d).Off(true))
	case t.shows && t.answer() != nil:
		return b.answered(t.answer())
	case t.wrong.Any():
		return b.problem(d, last)
	case missing:
		return kit.Bar(kit.Told(words.ChooseToStart(empty), kit.Hint(effectOf(d))), b.act(d).Off(true))
	case last != nil && last.Err != nil && last.AnswersTo(t.box.Request()):
		// It was stopped, or it was refused while somebody was elsewhere.
		parts := []kit.Element{toneOfAnswer(last).Picture(), kit.Told(last.Headline(), kit.Hint(effectOf(d)))}
		return kit.Bar(append(append(parts, b.made(last)...), b.act(d))...)
	}
	return b.ready(d)
}

// effectOf is what a run does to the disk.
func effectOf(d tool.Descriptor) string {
	return cmp.Or(d.Into, words.OnlyReads)
}

// made leads to the files that a run finished before it ended, or is nothing.
func (b *toolBar) made(last *toolrun.Answer) []kit.Element {
	if last == nil || last.Err == nil || last.Folder == "" {
		return nil
	}
	return []kit.Element{b.folder(last, kit.Usually)}
}

func (b *toolBar) folder(a *toolrun.Answer, rank kit.Rank) kit.Element {
	return b.button(kit.Press{Word: words.OpenFolder, Icon: "folder-open", Rank: rank, Tip: core.Shown(a.Folder),
		Do: b.later(func() { b.t.app.sys.Show(a.Folder, false) })})
}

// act is the button that starts the tool.
func (b *toolBar) act(d tool.Descriptor) kit.Element {
	return b.button(kit.Press{Name: buttonMake, Word: d.Action, Icon: b.t.icon(), Rank: kit.Main, Keys: keyCreate, Do: b.t.start})
}

func (b *toolBar) ready(d tool.Descriptor) kit.Element {
	line := kit.Press{Word: text.ButtonCopyCommand(), Icon: "content-copy", Tip: words.TipCopyTool, Keys: keyCopy, Do: b.t.copy}
	parts := []kit.Element{kit.Told(words.ToolReady, kit.Hint(effectOf(d))), b.button(line)}
	if b.t.app.on.Room() == kit.Tight {
		// The sentence beside it says what will happen, and needs the room more.
		parts[1] = kit.PictureButton(line.Icon, line)
	}
	if b.t.answer() != nil {
		parts = append(parts, b.button(kit.Press{Word: words.SeeAnswer, Icon: "visibility", Do: b.t.see}))
	}
	return kit.Bar(append(parts, b.act(d))...)
}

// problem says why the tool cannot start, and leads to the box.
func (b *toolBar) problem(d tool.Descriptor, last *toolrun.Answer) kit.Element {
	what, under := words.ToolCannot, kit.Hint(b.t.wrong.Says())
	if at := b.t.wrong.First(); at != "" {
		what = words.NeedsChange(text.SettingLabel(at))
		under = kit.Row(kit.GapS, b.button(kit.Press{Word: words.ShowIt, Rank: kit.Inline, Tip: words.TipShowIt, Do: b.t.lead}))
	}
	// What the disk said no to may be right by the next try, such as a file that is there
	// again. What is wrong with a box itself is not.
	parts := append([]kit.Element{kit.Bad.Picture(), kit.Told(what, under)}, b.made(last)...)
	return kit.Bar(append(parts, b.act(d).Off(len(d.CheckEach(b.t.box.Request())) > 0))...)
}

// ---- while a tool runs

func (b *toolBar) stop(now *jobs.Job) kit.Element {
	p := kit.Press{Name: buttonStop, Word: words.Stop, Icon: "media-stop", Tip: words.TipStopTool, Keys: "Esc", Do: func() { b.t.work.Stop(now) }}
	if now.State == jobs.Stopping {
		p.Word = words.StoppingNow
	}
	return b.button(p).Off(now.State == jobs.Stopping)
}

// far is how far the tool is.
func (b *toolBar) far() kit.Element {
	now := b.t.work.Now()
	if now == nil {
		// It has just ended, and the bar is about to say so.
		return kit.Space()
	}
	p, note := now.Progress, words.StartingNow
	switch {
	case p.ToRead > 0:
		note = text.ToolReading(text.HumanBytes(p.Read), text.HumanBytes(p.ToRead))
	case p.Found > 0:
		note = text.ToolFinding(int(p.Found))
	}
	return kit.ToldWith(now.Title, note, p.Share())
}

// moved hears of every tool. The buttons are left as they are while all that changes is how
// far it is.
func (b *toolBar) moved(j *jobs.Job) {
	if at := b.t.work.stage(); at != b.stage || j.State == jobs.Ended {
		b.stage = at
		b.slot.Fill()
		return
	}
	b.going.Fill()
}

// ---- an answer

// answered is under an answer: what became of the disk, and what to do with what was found.
func (b *toolBar) answered(a *toolrun.Answer) kit.Element {
	all := func(rank kit.Rank) kit.Element {
		return b.button(kit.Press{Word: words.CopyAll, Icon: "content-copy", Rank: rank, Tip: words.TipCopyAll, Do: b.later(func() { b.copyAll(a) })})
	}
	// What it came to stands over the answer, so it is not said here again.
	switch {
	case a.Wrote():
		where := core.Shown(a.Folder)
		return kit.Bar(kit.Told(words.FilesReady, kit.Path(words.NewFilesIn(where), where)), all(kit.Usually), b.folder(a, kit.Main))
	case a.Of.Effect == tool.Writes && a.Partial:
		return kit.Bar(kit.Told(words.NoFilesMade, kit.Hint(words.NothingChanged)), all(kit.Main))
	case a.Of.Effect == tool.Writes:
		return kit.Bar(kit.Told(words.NoFiles, kit.Hint(words.NothingChanged)), all(kit.Main))
	case a.Folder == "":
		return kit.Bar(kit.Told(words.AnswerReady, kit.Hint(words.NothingChanged)), all(kit.Main))
	}
	return kit.Bar(kit.Told(words.AnswerReady, kit.Hint(words.NothingChanged)), b.folder(a, kit.Usually), all(kit.Main))
}

// later leaves out a press that belongs to the one that started the tool. A quick tool is
// done before the second click of a double click, and another button stands there by then.
func (b *toolBar) later(do func()) func() {
	return func() {
		if time.Since(b.asked) >= onePress {
			do()
		}
	}
}

// copyAll puts the whole answer on the clipboard. It is written beside the window, because
// it can have a row for every file of a disk.
func (b *toolBar) copyAll(a *toolrun.Answer) {
	on := b.t.app.on
	jobs.Beside(on.Post, func() {
		all := a.Text()
		on.Post(func() { b.written(all) })
	})
}

func (b *toolBar) written(all string) {
	b.t.app.sys.Copy(all, func() { b.t.app.on.Tell(kit.Fine, words.AnswerCopied, "") })
}
