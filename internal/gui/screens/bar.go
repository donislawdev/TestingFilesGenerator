package screens

import (
	"strings"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/command"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// bar says what will happen, what is happening or why it cannot, and holds the
// one main action.
type bar struct {
	c    *create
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
}

// onePress is how close together two presses are one. A key that is held asks
// again many times a second, and a double click asks twice. Neither means
// another set of files.
const onePress = 600 * time.Millisecond

func newBar(c *create) *bar {
	b := &bar{c: c}
	b.slot, b.going = c.app.on.Slot(b.element), c.app.on.Slot(b.far)
	return b
}

func (b *bar) element() kit.Element {
	now := b.c.app.queue.Now()
	switch {
	case now != nil:
		return b.running(now)
	case b.c.wrong.Any():
		return b.problem()
	case b.last != nil:
		return b.done()
	}
	return b.ready()
}

// ---- before a run

func (b *bar) ready() kit.Element {
	c := b.c
	sum := c.outlook.sum
	what, total := words.Files(sum.Files), sum.Total()
	listed := c.app.on.Room() >= kit.Usual || c.view == listing
	if !listed {
		// The bar of a small window holds the answer too, which the list says in
		// a larger one.
		total = sum.Rounded()
	}
	if total != "" {
		what += ", " + total
	}
	if !listed && c.outlook.known {
		says, _ := c.outlook.expected()
		what += ", " + words.InSentence(says)
	}
	goes := words.GoTo
	if c.outlook.replaces() {
		goes = words.InPlaceOf
	}
	command := kit.Press{Word: text.ButtonCopyCommand(), Icon: "content-copy", Tip: words.TipCopyCommand, Keys: keyCopy, Do: b.copy}
	parts := []kit.Element{kit.Told(what, b.leads(goes)), b.button(command)}
	if c.app.on.Room() == kit.Tight {
		// The sentence beside it says what will happen, and needs the room more.
		parts[1] = kit.PictureButton(command.Icon, command)
	}
	// Where the files are on the screen already, a button that shows them says
	// nothing new.
	if !listed {
		parts = append(parts, b.button(kit.Press{Word: words.Preview, Icon: "visibility", Tip: words.TipPreview, Keys: keyPreview, Do: c.outlook.show}))
	}
	return kit.Bar(append(parts, b.makeThem(kit.Main))...)
}

// problem says why the files cannot be made, and leads to the box.
func (b *bar) problem() kit.Element {
	c := b.c
	what := words.SetNeedsChange
	under := kit.Row(kit.GapS, kit.Hint(c.wrong.Says()), b.change())
	// The folder is chosen here, and what no box stands for is said here.
	if at := c.wrong.First(); at != "" && at != recipe.KeyOutputDir {
		what = words.NeedsChange(words.WholeTitle)
		if part, _ := state.Position(at); part >= 0 {
			what = words.NeedsChange(c.set.Title(part))
		}
		under = kit.Row(kit.GapS, b.button(kit.Press{Word: words.ShowIt, Rank: kit.Inline, Tip: words.TipShowIt, Do: c.toWrong}))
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

// button is a button of the bar. Where there is little room its picture goes first, or the
// sentence that says what happens would be cut.
func (b *bar) button(p kit.Press) kit.Element {
	if b.c.app.on.Room() == kit.Tight {
		p.Icon = ""
	}
	return kit.Button(p)
}

func (b *bar) makeThem(rank kit.Rank) kit.Element {
	word, tip, picture := words.CreateMany(b.c.outlook.files()), words.TipCreateIt, iconMake
	if b.c.outlook.replaces() {
		word, tip, picture = words.ReplaceWith(b.c.outlook.files()), words.TipReplace, "view-refresh"
	}
	return b.button(kit.Press{Name: buttonMake, Word: word, Icon: picture, Rank: rank, Tip: tip, Keys: keyCreate, Do: b.start})
}

// ---- the run

// start makes the files, or shows what keeps them from being made.
func (b *bar) start() {
	c := b.c
	if c.app.at != words.PlaceCreate || len(c.set.Parts) == 0 || c.view == choosing {
		return
	}
	again := time.Since(b.asked) < onePress
	if b.asked = time.Now(); again {
		return
	}
	if c.outlook.refused != nil {
		c.judged(c.outlook.refused)
		c.toWrong()
		return
	}
	titles := make([]string, len(c.set.Parts))
	for i := range titles {
		titles[i] = c.set.Title(i)
	}
	title := words.Joined(titles, 2)
	b.last = nil
	b.mine = c.app.queue.Add(title, results.Make(title, c.outlook.settled))
	b.slot.Fill()
}

// forget ends what the bar says about a run: the set is not the one it was made from
// any more, and its files are listed on the other screen.
func (b *bar) forget() { b.last, b.mine = nil, nil }

// tells says that the end of a job shows here by itself.
func (b *bar) tells(j *jobs.Job) bool {
	return j == b.mine && b.c.app.at == words.PlaceCreate && b.c.view != choosing
}

// moved hears of every job. What a run wrote may change the names the next one
// gets, so the list of what will be made is worked out again.
func (b *bar) moved(j *jobs.Job) {
	if j.State == jobs.Ended {
		if run, ok := j.Outcome.(*results.Run); ok && j == b.mine {
			b.last, b.mine = run, nil
		}
		b.c.outlook.moved = true
		b.c.outlook.ask()
	}
	if at := b.c.app.stage(); at != b.stage || j.State == jobs.Ended {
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
	now := b.c.app.queue.Now()
	if now == nil {
		// It has just ended, and the bar is about to say so.
		return kit.Space()
	}
	what, note := progress(now)
	if behind := len(b.c.app.queue.Behind()); behind > 0 {
		note = words.WaitingToo(int64(behind))
	}
	return kit.ToldWith(what, note, now.Progress.Share())
}

// running shows how far a run is. The form stays as it is, and what is started
// now waits for its turn.
func (b *bar) running(now *jobs.Job) kit.Element {
	parts := []kit.Element{b.going.Element().Share(), b.c.app.stops(now)}
	if !b.c.wrong.Any() {
		tip := words.TipCreateNext
		if b.c.outlook.settled.Options.ReplaceLast {
			tip = words.TipReplaceNext
		}
		parts = append(parts, b.button(kit.Press{Name: buttonMake, Word: words.CreateNext(b.c.outlook.files()), Icon: iconMake, Tip: tip, Keys: keyCreate, Do: b.start}))
	}
	return kit.Bar(parts...)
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

// done is what the last run came to, until something is changed. Files that are
// there are the next step. A run without any leads to why, and to another try.
func (b *bar) done() kit.Element {
	run := b.last
	see := func(word string, rank kit.Rank) kit.Element {
		return b.button(kit.Press{Word: word, Rank: rank, Do: func() { b.c.app.found.open(run) }})
	}
	parts := []kit.Element{toneOf(run).Picture(), kit.Told(headline(run), b.leads(words.GoTo))}
	switch {
	case run.Made > 0:
		parts = append(parts, b.button(kit.Press{Word: words.OpenFolder, Icon: "folder-open", Do: func() { b.c.app.sys.Show(run.Folder, false) }}),
			b.makeThem(kit.Usually), see(words.SeeResults, kit.Main))
	case run.Err != nil && run.Ending != results.Stopped:
		parts = append(parts, see(words.SeeWhy, kit.Usually), b.makeThem(kit.Main))
	default:
		parts = append(parts, b.makeThem(kit.Main))
	}
	return kit.Bar(parts...)
}

// ---- the folder, and the command

func (b *bar) folder() string { return b.c.set.Value(recipe.KeyOutputDir) }

// leads is where the files go, in the words of says, and the way to another folder.
func (b *bar) leads(says func(folder string) string) kit.Element {
	return kit.Row(kit.GapS, kit.Path(says(core.Shown(b.folder())), words.TipGoTo(core.Shown(b.folder()))), b.change())
}

func (b *bar) change() kit.Element {
	return b.button(kit.Press{Name: buttonFolder, Word: words.Change, Icon: "folder", Rank: kit.Inline, Tip: words.TipFolder, Do: func() {
		b.c.app.sys.AskFolder(words.ChooseIn, words.UseFolder, b.folder(), func(path string) {
			b.c.put(recipe.KeyOutputDir, path)
		})
	}})
}

// copy puts the command that makes these files on the clipboard.
func (b *bar) copy() {
	c := b.c
	if c.app.at != words.PlaceCreate || c.view == choosing {
		return
	}
	if c.outlook.refused != nil {
		c.judged(c.outlook.refused)
		c.toWrong()
		return
	}
	doc, set := c.set.Document(), c.outlook.settled
	jobs.Beside(c.app.on.Post, func() {
		line, err := command.OfSet(doc, set)
		var ready command.Ready
		if err == nil {
			ready, err = command.Write(line)
		}
		c.app.on.Post(func() { b.copied(ready, err) })
	})
}

func (b *bar) copied(ready command.Ready, err error) {
	on := b.c.app.on
	if err != nil {
		on.Tell(kit.Careful, words.NotCopied, results.Reason(err))
		return
	}
	b.c.app.sys.Copy(ready.Text, func() { on.Tell(kit.Fine, words.Copied, ready.Says) })
}
