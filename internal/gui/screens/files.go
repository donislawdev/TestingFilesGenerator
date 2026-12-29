package screens

import (
	"path/filepath"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// files is the list of the files of a run, and the details of one of them.
type files struct {
	f *found
	// outcome narrows the list to one answer, and shows are the places of the
	// files that are left.
	outcome string
	shows   []int32
	// picked is the place in shows of the file whose details are open, and
	// details says that they are open in a window without room for them.
	picked  int
	details bool

	table, detail *kit.Slot
}

func newFiles(f *found) *files {
	l := &files{f: f}
	l.table, l.detail = f.app.on.Slot(l.list), f.app.on.Slot(l.oneFile)
	return l
}

func (l *files) narrow() {
	l.shows = l.f.run().Showing(l.outcome)
	l.picked = 0
}

// only leaves the files with one answer, or all of them for none.
func (l *files) only(outcome string) {
	l.outcome = outcome
	l.narrow()
	kit.ToTop(listFiles)
}

func (l *files) pressed(outcome string) {
	l.only(outcome)
	l.table.Fill()
	l.detail.Fill()
}

const (
	listFiles    = "files"
	scrollFile   = "file"
	columnShould = 2
)

func columns() []kit.TableColumn {
	return []kit.TableColumn{
		{Title: words.ColumnFile, Width: kit.WidthName},
		{Title: words.ColumnSize, Width: kit.WidthBytes, AtEnd: true},
		{Title: words.ColumnShould, Width: kit.WidthMark},
		{Title: words.ColumnWhy},
	}
}

// showsDetails says that the details of a file are on the screen. A large window
// always has room for them.
func (l *files) showsDetails() bool { return l.details || l.f.app.on.Room() == kit.Large }

// element is the list, with the details beside it where they are on the screen.
func (l *files) element(run *results.Run) kit.Element {
	if run.Held() && run.Len() > 0 && l.showsDetails() {
		return kit.BesideList(l.table.Tall(), l.detail.Narrow())
	}
	return kit.BesideList(l.table.Tall())
}

func (l *files) list() kit.Element {
	run := l.f.run()
	switch {
	case run == nil || run.Ending == results.Refused || l.f.lost != nil:
		return kit.Column(0)
	case !run.Held() && run.Manifest != "":
		return kit.Nothing("history", words.ReadingList, "")
	case run.Len() == 0 && run.Manifest != "":
		return kit.Nothing("delete", words.RecordStays, words.RecordStaysBody, l.f.deleting.button(run))
	}
	// The run as it stands now, and the places of its files that go with it: it
	// lets go of them before the table is built again.
	held, shows := *run, l.shows
	return kit.Table(listFiles, columns(), len(shows), func(i int) kit.TableRow { return l.row(&held, i, int(shows[i])) }, l.pick)
}

func (l *files) row(run *results.Run, i, at int) kit.TableRow {
	r := run.Row(at)
	return kit.TableRow{Sheet: sheetNamed(r.Name), MarkIn: columnShould, Mark: markOf(r.Of.Outcome), Chosen: i == l.picked && l.showsDetails(),
		Cells: []string{r.Name, words.Grouped(r.Bytes), results.Should(r.Of.Outcome), run.Why(at)}}
}

func markOf(outcome string) kit.Mark {
	tone := kit.Careful
	switch outcome {
	case manifest.OutcomeAccept:
		tone = kit.Fine
	case manifest.OutcomeReject:
		tone = kit.Bad
	}
	return kit.Mark{Says: results.Should(outcome), Tone: tone}
}

func (l *files) pick(i int) {
	l.picked = i
	kit.ToTop(scrollFile)
	if !l.showsDetails() {
		l.details = true
		l.f.app.again()
		return
	}
	l.detail.Fill()
}

// ---- one file

func (l *files) oneFile() kit.Element {
	run := l.f.run()
	if run == nil || l.picked >= len(l.shows) {
		return kit.Aside(scrollFile, kit.Hint(words.NoFileHere))
	}
	at := int(l.shows[l.picked])
	r, path := run.Row(at), run.Path(at)
	name := []kit.Element{sheetNamed(r.Name).Picture(false), kit.Title(filepath.Base(r.Name)).Share()}
	if l.f.app.on.Room() != kit.Large {
		name = append(name, kit.PictureButton("close", kit.Press{Word: words.CloseDetail, Tip: words.TipCloseDetail, Do: l.shut}))
	}
	parts := []kit.Element{
		kit.Row(kit.GapM, name...).Wide(), kit.Line(),
		kit.Column(kit.GapXS, kit.Caption(words.ColumnShould), markOf(r.Of.Outcome).Element()).Wide(),
		kit.Fact(words.ColumnWhy, words.Ended(run.Why(at))),
	}
	if r.Of.Damage != "" && r.Of.Reason != "" {
		// The list says how the file is broken, and here is room for the word
		// the manifest has for it too.
		parts = append(parts, kit.Fact(words.DetailReason, words.Ended(results.ReasonSaid(r.Of.Reason))))
	}
	if r.Of.Detail != "" {
		parts = append(parts, kit.Fact(words.DetailMore, r.Of.Detail))
	}
	if r.Of.Purpose != "" {
		parts = append(parts, kit.Fact(words.DetailPurpose, r.Of.Purpose))
	}
	if why := run.NotMade(at); why != "" {
		return kit.Aside(scrollFile, append(parts, kit.Fact(words.WhyNotMade, why))...)
	}
	return kit.Aside(scrollFile, append(parts,
		kit.Fact(words.DetailSize, text.SizeAndBytes(text.HumanBytes(r.Bytes), core.ExactBytes(r.Bytes))),
		kit.Fact(words.DetailFolder, core.Shown(filepath.Dir(path))),
		withPath(l.f.app, "file", path, true),
	)...)
}

// withPath is what can be done with a path in a narrow column. of tells the buttons from
// those of another path in the same column.
func withPath(a *App, of, path string, file bool) kit.Element {
	return kit.Row(kit.GapS,
		kit.Button(kit.Press{Name: "show " + of, Word: words.ShowInFolder, Icon: "folder-open", Do: func() { a.sys.Show(path, file) }}),
		kit.PictureButton("content-copy", kit.Press{Name: "copy " + of, Word: words.CopyPath, Tip: words.CopyPath, Do: func() {
			a.sys.Copy(path, func() { a.on.Tell(kit.Fine, words.PathCopied, "") })
		}}))
}

func (l *files) shut() {
	l.details = false
	l.f.app.again()
}
