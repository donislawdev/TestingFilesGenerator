package screens

import (
	"cmp"
	"errors"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/command"
	guide "github.com/donislawdev/TestingFilesGenerator/internal/front/help"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/toolrun"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

const (
	shelfTools  = "tools"
	scrollTool  = "tool"
	scrollAbout = "about-tool"
)

// tools is the screen of jobs on files a person already has: the list of them on the left,
// what the chosen one works on, and what it found once it has run.
type tools struct {
	// What a tool finds is known once it has run, and a set of files is made elsewhere.
	quiet
	app *App
	box *state.Toolbox
	// work is a queue of its own, so a tool runs beside the files that are being made. It
	// takes one at a time.
	work  work
	shelf shelf
	left  *kit.Slot
	form  *kit.Form
	bar   *toolBar
	wrong state.Wrong
	// last is how the last run of each tool ended, until it runs again. shows says that this
	// stands on the screen in place of the form.
	last  map[string]*toolrun.Answer
	shows bool
	view  *answer
}

func newTools(a *App) *tools {
	t := &tools{app: a, box: state.NewToolbox(), last: map[string]*toolrun.Answer{}}
	t.work = work{jobs.New(a.on.Post, t.moved)}
	t.form = kit.NewForm(a.on, t.put, func(string) { /* no row can be added here */ })
	t.form.Choosing(t.ask)
	t.shelf = shelf{name: shelfTools, title: words.PlaceTools, says: words.ToolsBody, groups: catalog.Tools(),
		titled: titleOfTool, noted: func(string) string { return "" }, chosen: t.box.ID, pick: t.choose}
	t.left = a.on.Slot(t.shelf.element)
	t.bar, t.view = newToolBar(t), newAnswer(t)
	return t
}

func titleOfTool(id string) string {
	d, err := tool.Get(id)
	if err != nil {
		return id
	}
	return d.Title
}

func (t *tools) topic() guide.ID { return guide.Tools }

// open is the way to the screen. The first tool of the list is there for somebody who comes
// for the first time.
func (t *tools) open() {
	if t.box.ID() == "" {
		t.box.Choose(catalog.OnShelves(t.shelf.groups)[0].ID)
	}
	t.app.Go(words.PlaceTools)
}

// choose shows another tool. What was put into this one stays for when they come back.
func (t *tools) choose(id string) {
	t.box.Choose(id)
	t.wrong, t.shows = state.Wrong{}, false
	kit.ToTop(scrollTool)
	kit.ToTop(scrollAbout)
	t.app.again()
}

func (t *tools) icon() string { return catalog.IconIn(t.shelf.groups, t.box.ID()) }

// answer is what the chosen tool found the last time, or nil.
func (t *tools) answer() *toolrun.Answer {
	if a := t.last[t.box.ID()]; a != nil && a.Err == nil {
		return a
	}
	return nil
}

func (t *tools) screen() kit.Element {
	if a := t.answer(); a != nil && t.shows {
		return t.view.element(a)
	}
	d := t.box.Tool()
	parts := append([]kit.Element{kit.Subject(kit.Spot(t.icon()), d.Title, kit.Hint(d.Question))}, t.form.Cards(t.box.Form(t.wrong))...)
	body := []kit.Element{t.left.Narrow()}
	about := []kit.Element{kit.Title(words.DoesTitle), kit.Hint(words.ToolSays(d.ID, d.Detail)), kit.Line(), kit.Title(words.ShowsTitle), kit.Bullets(shown(d))}
	if t.app.on.Room() >= kit.Usual {
		body = append(body, kit.Scroll(scrollTool, kit.Column(kit.GapL, parts...).Wide()), kit.Aside(scrollAbout, about...).Narrow())
	} else {
		body = append(body, kit.Scroll(scrollTool, kit.Column(kit.GapL, append(parts, kit.Card(about...))...).Wide()))
	}
	return kit.Workbench(kit.Beside(kit.GapL, body...).Grow(), t.bar.slot.Element())
}

// shown is what a run can answer with, as lines of a list.
func shown(d tool.Descriptor) []string {
	out := make([]string, len(d.Shows))
	for i, one := range d.Shows {
		out[i] = words.Capital(one)
	}
	return out
}

// ---- a change

func (t *tools) put(at, value string) {
	t.box.Put(at, value)
	t.changed(at)
}

// changed hears that a box holds something else now.
func (t *tools) changed(at string) {
	t.wrong = t.wrong.Without(at).OfBoxes()
	t.show()
}

// ask lets a person choose what a box holds, in the chooser every other program has.
func (t *tools) ask(at string, folder bool) {
	id := t.box.ID()
	take := func(path string) {
		if t.box.ID() != id {
			return
		}
		t.box.Take(at, path)
		t.changed(at)
	}
	ask := Wanted{As: AFile, Title: words.ChooseFile, Yes: words.UseFile, From: opensAt(t, at)}
	if folder {
		ask.As, ask.Title, ask.Yes = AFolder, words.ChooseFolder, words.UseFolder
	}
	t.app.sys.AskFor(ask, take)
}

// opensAt is where the chooser opens: at what the box holds, or where the files of the last run
// are, or where files go.
func opensAt(t *tools, at string) string {
	held, made := "", ""
	if given := t.box.Paths(at); len(given) > 0 {
		held = given[len(given)-1]
	}
	if run := t.app.found.run(); run != nil {
		made = run.Folder
	}
	return cmp.Or(held, made, t.app.create.folder())
}

func (t *tools) show() {
	if t.app.at != words.PlaceTools {
		return
	}
	// The form is not on the screen while an answer stands in its place.
	answered := t.shows
	t.shows = false
	if answered || !t.form.Show(t.box.Form(t.wrong)) {
		t.app.again()
		return
	}
	t.bar.slot.Fill()
}

// back leaves the answer for the form it came from.
func (t *tools) back() {
	t.shows = false
	t.app.again()
}

// see shows the answer of the chosen tool, from its top.
func (t *tools) see() {
	if t.answer() == nil {
		return
	}
	t.shows = true
	t.view.begin()
	t.app.again()
}

// ---- a run

// refused says whether the tool cannot start like this, and leads to the box that is why.
func (t *tools) refused(asked tool.Request) bool {
	err := errors.Join(t.box.Tool().CheckEach(asked)...)
	if err == nil {
		return false
	}
	t.refuse(err)
	return true
}

func (t *tools) refuse(err error) {
	t.wrong = t.box.Place(err)
	t.show()
	t.lead()
}

func (t *tools) lead() {
	if at := t.wrong.First(); at != "" {
		t.form.Go(at)
	}
}

func (t *tools) start() {
	asked, d := t.box.Request(), t.box.Tool()
	// Under an answer there is no button that starts the tool, and the key for it would
	// write the same files a second time.
	written := t.shows && t.answer() != nil && d.Effect == tool.Writes
	// A window that is closing starts nothing, and would let go of the answer for it.
	if t.app.exit.closing || t.bar.twice() || t.work.Now() != nil || written || t.refused(asked) {
		return
	}
	asked.Memory, asked.Shared = t.app.keep.Now().MemoryLimit(), t.app.work.Now() != nil
	// The answer before this one is let go of first: two long ones would stand in memory
	// beside each other.
	delete(t.last, d.ID)
	t.wrong, t.shows = state.Wrong{}, false
	t.work.Add(d.Title, toolrun.Make(d, asked))
	t.app.again()
}

// moved hears of every tool that began, went on or ended.
func (t *tools) moved(j *jobs.Job) {
	t.app.exit.busy()
	if out, ok := j.Outcome.(*toolrun.Answer); ok && j.State == jobs.Ended {
		t.ended(out)
	}
	t.bar.moved(j)
	if t.work.Now() == nil {
		t.app.settle()
	}
}

// ended takes in how a run ended. Somebody who waits for it sees the answer at once, and
// somebody who went on with something else hears that it is there.
func (t *tools) ended(out *toolrun.Answer) {
	waits := t.app.at == words.PlaceTools && t.box.ID() == out.Of.ID && out.AnswersTo(t.box.Request())
	t.last[out.Of.ID] = out
	switch {
	case !waits:
		t.app.on.Tell(toneOfAnswer(out), out.Of.Title, out.Headline())
	case out.Stopped:
		t.app.on.Say(out.Headline())
	case out.Err != nil:
		t.refuse(out.Err)
	default:
		t.see()
		t.app.on.Say(out.Headline())
	}
	t.app.support.ended(toneOfAnswer(out) == kit.Fine)
}

// toneOfAnswer is how well a run of a tool ended.
func toneOfAnswer(a *toolrun.Answer) kit.Tone {
	switch {
	case a.Stopped, a.Partial && !a.Failed:
		return kit.Careful
	case a.Err != nil, a.Failed:
		return kit.Bad
	}
	return kit.Fine
}

// copy puts the command that does the same on the clipboard.
func (t *tools) copy() {
	d, asked := t.box.Tool(), t.box.Request()
	if t.refused(asked) {
		return
	}
	jobs.Beside(t.app.on.Post, func() {
		ready, err := command.ForTool(d, asked)
		t.app.on.Post(func() { copied(t.app, ready, err) })
	})
}
