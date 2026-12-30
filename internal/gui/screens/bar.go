package screens

import (
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/command"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// bar says what will happen, what is happening or why it cannot, and holds the
// one main action.
type bar struct {
	m    *making
	slot *kit.Slot
	// going is how far the work is, and stage the one the bar was built for.
	going *kit.Slot
	stage stage
	// last is the run that was started from here, and mine is that run while it goes
	// on. The bar speaks of it until something is changed.
	last *results.Run
	mine *jobs.Job
	// asked is when the files were last asked for.
	asked time.Time
	// waits says that they were asked for before it was known what the settings come to.
	waits bool
}

// onePress is how close together two presses are one. A key that is held asks
// again many times a second, and a double click asks twice. Neither means
// another set of files.
const onePress = 600 * time.Millisecond

func newBar(m *making) *bar {
	b := &bar{m: m}
	b.slot, b.going = m.app.on.Slot(b.element), m.app.on.Slot(b.far)
	return b
}

func (b *bar) element() kit.Element {
	now := b.m.app.work.Now()
	switch {
	case now != nil:
		return b.running(now)
	case b.m.wrong.Any():
		return b.problem()
	case b.last != nil:
		return b.done()
	}
	return b.ready()
}

// ---- before a run

func (b *bar) ready() kit.Element {
	m := b.m
	sum := m.outlook.sum
	if sum.Files == 0 {
		return kit.Bar(kit.Told(words.WillGetWait, b.leads(words.GoTo)), b.makeThem(kit.Main))
	}
	what, total := words.Files(sum.Files), sum.Total()
	listed := m.app.on.Room() >= kit.Usual || m.listing
	if !listed {
		// The bar of a small window holds the answer too, which the list says in
		// a larger one.
		total = sum.Rounded()
	}
	if !sum.Counted() {
		total = ""
		if m.outlook.known {
			total = words.TotalLater
		}
	}
	if total != "" {
		what += ", " + total
	}
	if !listed && m.outlook.known {
		says, _ := m.outlook.expected()
		what += ", " + words.InSentence(says)
	}
	goes := words.GoTo
	if m.outlook.replaces() {
		goes = words.InPlaceOf
	}
	command := kit.Press{Word: text.ButtonCopyCommand(), Icon: "content-copy", Tip: words.TipCopyCommand, Keys: keyCopy, Do: b.copy}
	parts := []kit.Element{kit.Told(what, b.leads(goes)), b.button(command)}
	if m.app.on.Room() == kit.Tight {
		// The sentence beside it says what will happen, and needs the room more.
		parts[1] = kit.PictureButton(command.Icon, command)
	}
	// Where the files are on the screen already, a button that shows them says
	// nothing new.
	if !listed {
		parts = append(parts, b.button(kit.Press{Word: words.Preview, Icon: "visibility", Tip: words.TipPreview, Keys: keyPreview, Do: m.outlook.toggle}))
	}
	return kit.Bar(append(parts, b.makeThem(kit.Main))...)
}

// problem says why the files cannot be made, and leads to the box.
func (b *bar) problem() kit.Element {
	m := b.m
	what := words.SetNeedsChange
	under := kit.Row(kit.GapS, kit.Hint(m.wrong.Says()), b.change())
	// The folder is chosen here, and what no box stands for is said here.
	if at := m.wrong.First(); at != "" && at != recipe.KeyOutputDir {
		what = words.NeedsChange(m.of.Named(at))
		under = kit.Row(kit.GapS, b.button(kit.Press{Word: words.ShowIt, Rank: kit.Inline, Tip: words.TipShowIt, Do: m.toWrong}))
	}
	return kit.Bar(kit.Bad.Picture(), kit.Told(what, under), b.button(kit.Press{Word: words.Create, Icon: iconMake, Rank: kit.Main}).Off(true))
}

// The buttons of the bar that stay the same ones while a run goes on.
const (
	buttonMake   = "make"
	buttonStop   = "stop"
	buttonFolder = "folder"
)

// iconMake is the picture of making files, the one the rail has for this screen.
const iconMake = "document-create"

func (b *bar) button(p kit.Press) kit.Element { return inBar(b.m.app.on.Room(), p) }

// inBar is a button of the bar. Where there is little room its picture goes first, or the
// sentence that says what happens would be cut.
func inBar(room kit.Room, p kit.Press) kit.Element {
	if room == kit.Tight {
		p.Icon = ""
	}
	return kit.Button(p)
}

func (b *bar) makeThem(rank kit.Rank) kit.Element {
	word, tip, picture := words.CreateMany(b.m.outlook.files()), words.TipCreateIt, iconMake
	switch {
	case b.m.outlook.files() == 0:
		word = words.Create
	case b.m.outlook.replaces():
		word, tip, picture = words.ReplaceWith(b.m.outlook.files()), words.TipReplace, "view-refresh"
	}
	return b.button(kit.Press{Name: buttonMake, Word: word, Icon: picture, Rank: rank, Tip: tip, Keys: keyCreate, Do: b.start})
}

// ---- the run

// start makes the files, or shows what keeps them from being made.
func (b *bar) start() {
	m := b.m
	if !m.here() {
		return
	}
	again := time.Since(b.asked) < onePress
	if b.asked = time.Now(); again {
		return
	}
	if m.refused() {
		return
	}
	if !m.outlook.current {
		b.waits = true
		b.slot.Fill()
		return
	}
	b.begin()
}

// begin makes the files of the settings as they are now, whatever screen is open.
func (b *bar) begin() {
	m := b.m
	title := m.of.RunTitle()
	b.last = nil
	m.was(nil)
	m.app.resume.made(m)
	b.mine = m.app.work.Add(title, results.Make(title, m.on.name(), m.outlook.settled))
	b.slot.Fill()
}

// settled hears that it is known what the settings come to, and does what was asked for
// before that. The person may be on another screen by now: they asked for these files, and
// a change of the settings would have ended it.
func (b *bar) settled() {
	waits := b.waits
	b.waits = false
	refused := b.m.outlook.refused
	switch {
	case waits && refused == nil:
		b.begin()
		return
	case waits && !b.m.refused():
		b.m.app.on.Tell(kit.Careful, words.NotCreated, results.Reason(refused))
	}
	b.slot.Fill()
}

// forget ends what the bar says about a run: the set is not the one it was made from
// any more, and its files are listed on the other screen.
func (b *bar) forget() { b.last, b.mine, b.waits = nil, nil, false }

// tells says that the end of a job shows here by itself.
func (b *bar) tells(j *jobs.Job) bool {
	return j == b.mine && b.m.here()
}

// moved hears of every job. What a run wrote may change the names the next one
// gets, so the list of what will be made is worked out again.
func (b *bar) moved(j *jobs.Job) {
	if j.State == jobs.Ended {
		if run, ok := j.Outcome.(*results.Run); ok && j == b.mine {
			b.last, b.mine = run, nil
		}
		b.m.outlook.moved = true
		b.m.outlook.ask()
	}
	if at := b.m.app.work.stage(); at != b.stage || j.State == jobs.Ended {
		b.stage = at
		b.slot.Fill()
		return
	}
	b.going.Fill()
}

// removed hears that files of a run were deleted, so the bar no longer leads to
// them.
func (b *bar) removed(run *results.Run) {
	if b.last == run {
		b.last = nil
	}
}

// far is how far the work is.
func (b *bar) far() kit.Element {
	now := b.m.app.work.Now()
	if now == nil {
		// It has just ended, and the bar is about to say so.
		return kit.Space()
	}
	what, note := progress(now)
	if behind := len(b.m.app.work.Behind()); behind > 0 {
		note = words.WaitingToo(int64(behind))
	}
	return kit.ToldWith(what, note, now.Progress.Share())
}

// running shows how far a run is. The form stays as it is, and what is started
// now waits for its turn.
func (b *bar) running(now *jobs.Job) kit.Element {
	parts := []kit.Element{b.going.Element().Share(), b.m.app.work.button(now)}
	if !b.m.wrong.Any() {
		word, tip := words.CreateNext(b.m.outlook.files()), words.TipCreateNext
		if b.m.outlook.files() == 0 {
			word = words.QueueThem
		}
		if b.m.outlook.settled.Options.ReplaceLast {
			tip = words.TipReplaceNext
		}
		parts = append(parts, b.button(kit.Press{Name: buttonMake, Word: word, Icon: iconMake, Tip: tip, Keys: keyCreate, Do: b.start}))
	}
	return kit.Bar(parts...)
}

// done is what the last run came to, until something is changed. Files that are
// there are the next step. A run without any leads to why, and to another try.
func (b *bar) done() kit.Element {
	run := b.last
	see := func(word string, rank kit.Rank) kit.Element {
		return b.button(kit.Press{Word: word, Rank: rank, Do: func() { b.m.app.found.open(run) }})
	}
	parts := []kit.Element{toneOf(run).Picture(), kit.Told(headline(run), b.leads(words.GoTo))}
	switch {
	case run.Made > 0:
		parts = append(parts, b.button(kit.Press{Word: words.OpenFolder, Icon: "folder-open", Do: func() { b.m.app.sys.Show(run.Folder, false) }}),
			b.makeThem(kit.Usually), see(words.SeeResults, kit.Main))
	case run.Err != nil && run.Ending != results.Stopped:
		parts = append(parts, see(words.SeeWhy, kit.Usually), b.makeThem(kit.Main))
	default:
		parts = append(parts, b.makeThem(kit.Main))
	}
	return kit.Bar(parts...)
}

// ---- the folder, and the command

// leads is where the files go, in the words of says, and the way to another folder.
func (b *bar) leads(says func(folder string) string) kit.Element {
	return kit.Row(kit.GapS, kit.Path(says(core.Shown(b.m.folder())), words.TipGoTo(core.Shown(b.m.folder()))), b.change())
}

func (b *bar) change() kit.Element {
	return b.button(kit.Press{Name: buttonFolder, Word: words.Change, Icon: "folder", Rank: kit.Inline, Tip: words.TipFolder, Do: b.m.askFolder})
}

// copy puts the command that makes these files on the clipboard.
func (b *bar) copy() {
	m := b.m
	if !m.here() || m.refused() {
		return
	}
	doc, settle := m.of.Document(), m.outlook.settling()
	jobs.Beside(m.app.on.Post, func() {
		ready, err := command.For(doc, settle)
		m.app.on.Post(func() { copied(m.app, ready, err) })
	})
}

// copied puts a command that was written on the clipboard, or says why there is none.
func copied(a *App, ready command.Ready, err error) {
	on := a.on
	if err != nil {
		on.Tell(kit.Careful, words.NotCopied, results.Reason(err))
		return
	}
	a.sys.Copy(ready.Text, func() { on.Tell(kit.Fine, words.Copied, ready.Says) })
}
