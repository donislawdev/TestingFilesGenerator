package screens

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

const (
	listGet    = "you-will-get"
	listListed = "preview"
)

// restFor is how long typing has to rest before the files are worked out. Half
// a number is wrong more often than not, so nothing turns red before it either.
const restFor = 250 * time.Millisecond

// outlook is what the set will give: its first files, and what a system should
// do with them. It stands beside the form, or in place of it in a window without
// room for both.
type outlook struct {
	m     *making
	slot  *kit.Slot
	asked *jobs.Latest
	// settled is the last set the engine took, sum what it comes to, and refused
	// why the engine does not take the one on the screen.
	settled state.Settled
	// current says that these are of the settings as they are now.
	current bool
	sum     state.Sum
	refused error
	// look is the first files of a set. known says that it is the set as it is
	// now, and until then the list stands as it was.
	look  state.Look
	known bool
	// moved says that a run has ended since the folder was looked at. It may hold a run
	// the look does not know of yet.
	moved bool
}

func newOutlook(m *making) *outlook {
	o := &outlook{m: m, asked: jobs.NewLatest(m.app.on.Post, restFor)}
	o.slot = m.app.on.Slot(o.element)
	return o
}

// ask works out what the set comes to. The rules are asked at once, and the
// files are worked out beside the window when the typing has rested.
func (o *outlook) ask() {
	o.known, o.current, o.refused = false, false, nil
	work, slow := o.m.of.Settling(o.m.app.keep.maker())
	if work == nil {
		o.asked.Forget()
		o.settled, o.sum, o.look, o.m.wrong = state.Settled{}, state.Sum{}, state.Look{}, state.Wrong{}
		return
	}
	if slow && o.m.app.at != o.m.on.name() && !o.m.bar.waits {
		// Nobody looks at it or waits for it. It is worked out when they come back.
		o.asked.Forget()
		return
	}
	if !slow {
		set, refused := work()
		o.took(set, refused)
		work = func() (state.Settled, error) { return set, refused }
	}
	before := o.look
	o.asked.Ask(func(ctx context.Context) func() {
		set, err := aside(ctx, o, work, slow)
		look := state.Look{}
		if err == nil {
			look, err = set.LookAfter(ctx, before)
		}
		return func() { o.answered(look, err) }
	})
}

// back is the person at the screen again, where something may have changed meanwhile.
func (o *outlook) back() {
	if !o.current {
		o.ask()
	}
}

// clear forgets what the settings gave, because they are of something else from now on.
func (o *outlook) clear() {
	o.settled, o.sum, o.look = state.Settled{}, state.Sum{}, state.Look{}
}

// aside settles the settings beside the window. When that is slow the bar hears of it before
// the files are known: whoever pressed its button waits for no more than that.
func aside(ctx context.Context, o *outlook, work func() (state.Settled, error), slow bool) (state.Settled, error) {
	set, refused := work()
	if slow {
		o.m.app.on.Post(func() { o.heard(ctx, set, refused) })
	}
	return set, refused
}

// heard takes that in, unless another question was asked meanwhile.
func (o *outlook) heard(ctx context.Context, set state.Settled, refused error) {
	if ctx.Err() == nil {
		o.took(set, refused)
		o.m.bar.settled()
	}
}

// settling is the run of the settings as they are now, for work beside the window.
func (o *outlook) settling() func() (state.Settled, error) {
	if o.current {
		set, refused := o.settled, o.refused
		return func() (state.Settled, error) { return set, refused }
	}
	work, _ := o.m.of.Settling(o.m.app.keep.maker())
	return work
}

// took takes in the run the settings came to, or why there is none.
func (o *outlook) took(set state.Settled, refused error) {
	if o.current, o.refused = true, refused; refused == nil {
		o.settled, o.sum = set, state.SumOf(set.Targets)
		doc := o.m.of.Document()
		o.m.sound = &doc
	}
}

// answered takes the files in, or why there are none.
func (o *outlook) answered(look state.Look, refused error) {
	o.look, o.known, o.refused, o.moved = look, refused == nil, refused, false
	if o.known {
		o.sum = look.Sum
		o.m.on.looked(look)
	}
	o.m.judged(refused)
}

// files is how many the set makes.
func (o *outlook) files() int64 { return o.sum.Files }

// ---- beside the form

func (o *outlook) element() kit.Element {
	switch {
	case o.m.wrong.Any():
		return kit.SideCard(kit.Title(words.YouWillGet), kit.Hint(words.WillGetNot))
	case !o.known && len(o.look.Rows) == 0:
		return kit.SideCard(kit.Title(words.YouWillGet), kit.Hint(words.WillGetWait))
	}
	parts := append([]kit.Element{kit.Title(o.title())}, o.earlier()...)
	return kit.SideCard(append(parts,
		kit.Items(listGet, kit.Files, 0, o.rows(), nil),
		kit.Button(kit.Press{Word: words.Preview, Icon: "visibility", Tip: words.TipPreview, Keys: keyPreview, Do: o.toggle}).Wide(),
		kit.Line(),
		o.answer())...)
}

// earlier says what the folder holds already, and holds the choice of what to do
// about it. A name somebody else's file has gives no choice: that file stays.
func (o *outlook) earlier() []kit.Element {
	if !o.known && o.elsewhere() {
		// Nobody agrees to lose files over what another folder held.
		return nil
	}
	if o.look.Last.Number == 0 {
		if o.look.Number > 1 {
			return []kit.Element{kit.Hint(words.FolderUsed)}
		}
		return nil
	}
	chosen := o.m.of.Value(state.KeyEarlier)
	return []kit.Element{
		kit.Hint(words.HoldsRun(words.Moment(o.look.Last.Saved, time.Now()))),
		kit.Filters(chosen, []kit.Option{{Value: state.EarlierKeep, Label: words.KeepBoth}, {Value: state.EarlierReplace, Label: words.ReplaceLast}},
			func(v string) { o.m.put(state.KeyEarlier, v) }),
		kit.Hint(words.EarlierSays(chosen == state.EarlierReplace, chosen == state.EarlierStop)),
	}
}

// replaces says that making the files deletes the ones of the last run. Until a folder
// was looked at it says so too: a button that says less than it does deletes files
// nobody was told about.
func (o *outlook) replaces() bool {
	unseen := !o.known && (o.moved || o.elsewhere())
	return o.settled.Options.ReplaceLast && (unseen || o.look.Last.Number > 0)
}

// elsewhere says that the look is of another folder than the set, or of the runs under
// another manifest name.
func (o *outlook) elsewhere() bool {
	seen, now := o.look.Of.Options, o.settled.Options
	return seen.OutDir != now.OutDir || seen.ManifestName != now.ManifestName
}

// title is what the list is of. While the bar speaks of files that are made, the
// list is of the ones that would come next.
func (o *outlook) title() string {
	if o.m.bar.last != nil {
		return words.NextRun(o.look.Sum.Files)
	}
	return words.WillGet(o.look.Sum.Files)
}

// rows is the first files of every part, and under them how many more there are
// like them. The list never holds more than a person reads, however many files
// the set makes.
func (o *outlook) rows() []kit.Item {
	var out []kit.Item
	shown := make([]int64, len(o.look.Of.Targets))
	said := sizesOf(o.look.Rows)
	for i, f := range o.look.Rows {
		t := o.look.PartOf(i)
		shown[f.Part]++
		out = append(out, kit.Item{Sheet: sheetNamed(f.Name), Title: f.Name, End: said(f.Bytes)})
		if i+1 < len(o.look.Rows) && o.look.Rows[i+1].Part == f.Part {
			continue
		}
		if more := int64(len(t.Sizes)) - shown[f.Part]; more > 0 {
			out = append(out, kit.Item{Title: words.MoreLike(more, catalog.Of(t.Format).Upper())})
		}
	}
	return out
}

// sizesOf is how the sizes of these files are written: rounded, and in full where rounded
// ones would hide a difference, as they do around a limit.
func sizesOf(rows []state.LookRow) func(bytes int64) string {
	first, alike := map[string]int64{}, map[string]bool{}
	for _, f := range rows {
		short := text.HumanBytes(f.Bytes)
		if one, there := first[short]; there && one != f.Bytes {
			alike[short] = true
		}
		first[short] = f.Bytes
	}
	return func(bytes int64) string {
		if short := text.HumanBytes(bytes); !alike[short] {
			return short
		}
		return core.ExactBytes(bytes)
	}
}

// answer is what a system should do with the files: in one line, or in numbers when
// it is not the same for all of them.
func (o *outlook) answer() kit.Element {
	says, help := o.expected()
	why := kit.Question(words.ExpectedTitle, help)
	if help == words.ExpectedAccepted {
		return kit.Beside(kit.GapS, kit.Good(says).Grow(), why)
	}
	files := o.answers()
	if len(files) == 1 {
		return kit.Beside(kit.GapS, kit.Hint(says).Grow(), why)
	}
	var marks []kit.Mark
	for _, one := range []struct {
		answer string
		says   func(int64) string
		tone   kit.Tone
	}{
		{manifest.OutcomeAccept, words.ShouldAccept, kit.Fine},
		{manifest.OutcomeReject, words.ShouldReject, kit.Bad},
		{manifest.OutcomeUnspecified, words.RulesDecide, kit.Careful},
	} {
		if n := files[one.answer]; n > 0 {
			marks = append(marks, kit.Mark{Says: one.says(n), Tone: one.tone})
		}
	}
	return kit.Beside(kit.GapS, kit.Answers(marks...).Grow(), why)
}

// answers is how many files of the set have each of the three answers.
func (o *outlook) answers() map[string]int64 {
	out := map[string]int64{}
	for outcome, files := range o.look.Outcomes() {
		out[results.Answer(outcome)] += files
	}
	return out
}

func (o *outlook) expected() (says, help string) {
	files := o.answers()
	reject, decide := files[manifest.OutcomeReject], files[manifest.OutcomeUnspecified]
	one := files[manifest.OutcomeAccept]+reject+decide == 1
	switch {
	case one && decide == 0 && reject == 0:
		return words.OneAccepted, words.ExpectedAccepted
	case one && reject > 0:
		return words.OneRejected, words.ExpectedOther
	case reject == 0 && decide == 0:
		return words.AllAccepted, words.ExpectedAccepted
	case len(files) == 1 && reject > 0:
		return words.AllRejected, words.ExpectedOther
	case len(files) == 1:
		return words.Decides, words.ExpectedOther
	case reject > 0:
		return words.SomeRejected(reject), words.ExpectedOther
	}
	return words.RulesDecide(decide), words.ExpectedOther
}

// ---- in place of the form

// toggle opens the files as a table in place of the form, and leads back to it.
func (o *outlook) toggle() {
	if o.m.here() {
		o.m.listing = !o.m.listing
		o.m.app.again()
	}
}

func (o *outlook) table() kit.Element {
	bar := o.m.bar.slot.Element()
	back := kit.Button(kit.Press{Word: words.BackToForm, Icon: "arrow-back", Keys: keyPreview, Do: o.toggle})
	if o.m.wrong.Any() || !o.known {
		says := words.WillGetWait
		if o.m.wrong.Any() {
			says = words.WillGetNot
		}
		return kit.Workbench(kit.AboveBar(kit.Heading(words.YouWillGet, says, back), kit.Space()), bar)
	}
	says := words.PreviewBody(int64(len(o.look.Rows)), o.look.Sum.Files)
	parts := append([]kit.Element{kit.Heading(o.title(), says, back)}, o.earlier()...)
	return kit.Workbench(kit.AboveBar(append(parts,
		kit.Table(listListed, columns(), len(o.look.Rows), rowsOf(o.look), nil))...), bar)
}

// rowsOf are the files of one look. The screen may have the next one before the
// table is built again.
func rowsOf(look state.Look) func(int) kit.TableRow {
	return func(i int) kit.TableRow { return rowOf(look.Rows[i], look.PartOf(i)) }
}

func rowOf(f state.LookRow, t engine.Target) kit.TableRow {
	why := results.Because(f.Name, f.Bytes, results.Origin{Format: t.Format, Outcome: f.Outcome, Reason: f.Reason,
		Damage: brokenBy(t.Damage), Limit: t.BoundaryLimit})
	return kit.TableRow{Sheet: sheetNamed(f.Name), MarkIn: columnShould, Mark: markOf(f.Outcome),
		Cells: []string{f.Name, words.Grouped(f.Bytes), results.Should(f.Outcome), why}}
}

func brokenBy(ways damage.Chain) string {
	return results.BrokenBy(ways, func(way damage.Spec) string { return way.ID })
}

// ---- names

func endingOf(name string) string { return strings.TrimPrefix(filepath.Ext(name), ".") }

// nameInFull is what the letters of a format stand for. Where the register knows
// no more than the letters, it is the name from the gallery.
func nameInFull(f catalog.Format) string {
	d, err := format.Get(f.ID)
	if err != nil || !strings.Contains(d.Name, " ") {
		return f.Title
	}
	return text.FormatName(f.ID, d.Name)
}
