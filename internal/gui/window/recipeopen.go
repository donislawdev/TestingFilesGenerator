package window

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// Open recipe on the Several batches screen: a recipe file read into the
// form - docs/OPEN-RECIPE-2026-12-07.md, the owner's go-ahead of 2026-12-01.
//
// The file is read first, the way tfg reads a recipe, and a file the reader
// refuses is refused with every problem the reader finds and changes nothing
// on the screen. What the reader leaves to a run - a size below what a format
// can make - goes into its box, and Preview judges it there as it judges a
// size typed in. A file the reader accepts is taken apart into the text it was written with
// (recipe.Decompose) and put into a form built beside the one on the screen,
// which replaces it only once every value found a box that can hold it - so a
// refusal never leaves the screen half one recipe and half the other.
//
// What the screen held stays, widgets and all, for Undo: the batches and the
// base of the form before are the same objects, so they come back with
// everything typed into them.

// MostBatchesOpened is the most targets a recipe may have to be opened into
// the screen, where every batch is a whole form. Measured in section 4 of
// the document above.
const MostBatchesOpened = 100

// MostRowsInsideOpened is the most entries the contains lists of a recipe may
// have between them to be opened into the screen, where every entry is a row
// of boxes. Measured in section 4 of the document above: a row costs a tenth
// to a sixth of a batch, and a recipe states how many files a row stands for
// with its count rather than by repeating it.
const MostRowsInsideOpened = 200

// recipeOpening is what Open recipe keeps between a press and its answer.
type recipeOpening struct {
	button *parts.Button
	// last is the file opened last, so the picker opens beside it.
	last string
	// loading holds rebuild back while a recipe is put into controls that
	// are not on the screen yet. Choosing a format or a preset lays the form
	// out again, and a recipe of fifty batches would lay out the form that is
	// about to go fifty times.
	loading bool
	// reading is a file being read, for a guard to wait on - see
	// offerSettling.
	reading sync.WaitGroup
	// ticket counts the files chosen. An answer carrying an older one is
	// dropped, so the file chosen last is the one the screen shows whichever
	// is read first: a run that ends gives the button back, and a second file
	// can be chosen while the first is still being read.
	ticket int
	// hold, when a guard supplies one, is run on the worker after the file
	// was read and before the screen hears of it. Nil in the shipped program
	// - see HoldOpening.
	hold func()
}

// openingAsked is what an answer is compared with when it arrives: the file
// it was asked for, and the work the screen had seen by then.
type openingAsked struct{ ticket, runs int }

// HoldOpening sets a hold a file being opened passes through on the worker,
// after it was read. A seam for the guards like runner.HoldBeforeFinishing,
// which the shipped program never sets: it keeps an answer from arriving
// until a guard has done what it means to do in the meantime.
func (r *Recipe) HoldOpening(fn func()) { r.opening.hold = fn }

// Settled waits for a file being read and put on the screen, for a guard.
func (o *recipeOpening) Settled() { o.reading.Wait() }

// offerRecipeOpen is the button, at the right of the screen's title, frozen
// with the form while a run owns the screen.
func offerRecipeOpen(r *Recipe) *parts.Button {
	o := &r.opening
	o.button = parts.NewButton(parts.Secondary, text.ButtonOpenRecipe(), func() {
		// Off until the picker answers, for the reason the path boxes give:
		// a second press while the picker is open would open a second one.
		o.button.Disable()
		r.host.ChooseRecipe(o.last, func(path string) { pickedRecipe(r, path) })
	})
	r.runner.busy.also = append(r.runner.busy.also, o.button)
	return o.button
}

// pickedRecipe reads the file the picker answered with, on a worker - a
// recipe may be a megabyte, and judging one that size takes about a second -
// and answers on the interface thread.
func pickedRecipe(r *Recipe, path string) {
	if path == "" {
		answeredOpening(r)
		return
	}
	o := &r.opening
	o.ticket++
	asked := openingAsked{ticket: o.ticket, runs: r.runner.busy.epoch}
	hold := o.hold
	o.reading.Add(1)
	go func() {
		defer o.reading.Done()
		doc, err := readRecipeToOpen(path)
		if hold != nil {
			hold()
		}
		fyne.Do(func() { openedRecipe(r, asked, path, doc, err) })
	}()
}

// readRecipeToOpen is a recipe file read off the disk and judged.
//
// Only a file. The command line reads a pipe as well, where somebody hands it
// one on purpose, but a picker can be pointed at a named pipe nobody writes
// to, and the read would wait on it for good with the button off.
func readRecipeToOpen(path string) (recipe.Document, error) {
	src, err := recipe.ReadRegularFile(path)
	if err != nil {
		return recipe.Document{}, err
	}
	return preset.OpenRecipe(src, filepath.Base(path))
}

// answeredOpening gives the button back, unless a run owns the screen - the
// run gives it back when it ends.
func answeredOpening(r *Recipe) {
	if !r.runner.busy.occupied {
		r.opening.button.Enable()
	}
}

// openedRecipe puts an answered file on the screen, or says why not.
//
// Nothing, when another file was chosen since: the answer for that one is
// what the screen is waiting for, and the button is its to give back.
//
// Nothing either when a run started while the file was read, whether or not
// it has ended: a running one froze the form, and an answer landing in it
// would change what the run was started from - the reason a picker's late
// answer is dropped (parts.NewPathBox). One that ended was started from a
// form somebody went on with, and a file arriving over it would undo that.
func openedRecipe(r *Recipe, asked openingAsked, path string, doc recipe.Document, err error) {
	if asked.ticket != r.opening.ticket {
		return
	}
	answeredOpening(r)
	if r.runner.busy.occupied || r.runner.busy.epoch != asked.runs {
		return
	}
	r.opening.last = path
	name := filepath.Base(path)
	if err != nil {
		refuseOpening(r, name, state.Spread(err), nil)
		return
	}
	if unshown := putOnScreen(r, filepath.Dir(path), doc); len(unshown) > 0 {
		refuseOpening(r, name, nil, unshown)
		return
	}
	r.undo.said = func() string { return text.RecipeOpened(name, len(doc.Targets)) }
	afterAPress(r)
}

// refuseOpening says why a file was not opened, at the foot of the form, and
// marks no box: every problem is about the file, and a box on the screen
// carrying it would read as a problem with what is typed there.
func refuseOpening(r *Recipe, name string, problems []error, unshown []string) {
	said := []string{text.RecipeNotOpened(name)}
	for _, one := range problems {
		said = append(said, core.ShownText(text.Refusal(one, "")))
	}
	said = append(said, unshown...)
	r.problem.Say(strings.Join(said, "\n\n"))
}

// formHeld is what the screen held before a recipe was opened over it.
type formHeld struct {
	base                   *base
	batches                []*batch
	outDir, manifest, seed string
	label                  bool
}

// restore puts it back. The screen is laid out again by whoever asked.
func (f formHeld) restore(r *Recipe) {
	r.base, r.batches = f.base, f.batches
	r.outDir.SetText(f.outDir)
	r.manifest.SetText(f.manifest)
	r.seed.SetText(f.seed)
	r.label.SetChecked(f.label)
}

// putOnScreen builds the form a recipe describes beside the one on the
// screen and swaps it in, or says what it could not show and swaps nothing.
//
// folder is where the file is, which a relative output folder is taken from.
// The command line takes it from the folder it runs in, and a window has no
// such folder anybody chose - the folder the recipe is in is the one they
// did choose, and every recipe of the gallery says its files land beside it.
func putOnScreen(r *Recipe, folder string, doc recipe.Document) []string {
	var unshown []string
	if len(doc.Targets) > MostBatchesOpened {
		return []string{text.RecipeTooManyBatches(len(doc.Targets), MostBatchesOpened)}
	}
	if rows := rowsInside(doc); rows > MostRowsInsideOpened {
		return []string{text.RecipeTooManyRowsInside(rows, MostRowsInsideOpened)}
	}
	o := &r.opening
	o.loading = true
	defer func() { o.loading = false }()

	building := newBase(r)
	if doc.Extends != "" {
		building.on.SetChecked(true)
		if building.pick.SetSelected(doc.Extends); building.pick.Selected != doc.Extends {
			unshown = append(unshown, text.RecipeValueNotShown(recipe.KeyExtends, doc.Extends))
		}
		unshown = append(unshown, setDeclared(building.params, doc.With,
			func(name string) string { return recipe.KeyWith + "." + name })...)
	}
	batches := make([]*batch, 0, len(doc.Targets))
	for i, t := range doc.Targets {
		b := r.newBatch()
		unshown = append(unshown, fillBatch(r, b, i, t)...)
		batches = append(batches, b)
	}
	if len(unshown) > 0 {
		return unshown
	}

	held := formHeld{base: r.base, batches: r.batches, outDir: r.outDir.Text,
		manifest: r.manifest.Text, seed: r.seed.Text, label: r.label.Checked}
	r.base, r.batches = building, batches
	// Folded under heads that say what each holds, for the reason foldAbove
	// gives - a recipe of twenty batches is twenty forms. One batch is left
	// open, since there is nothing to fold it beside.
	if len(batches) > 1 {
		foldAbove(r, len(batches))
	}
	if doc.OutDir != "" {
		out := doc.OutDir
		if !filepath.IsAbs(out) {
			out = filepath.Join(folder, out)
		}
		r.outDir.SetText(out)
	}
	r.manifest.SetText(doc.Manifest)
	r.seed.SetText(doc.Seed)
	r.label.SetChecked(doc.Label == nil || *doc.Label)
	r.undo = &undoable{at: 0, back: func() { held.restore(r) }}
	return nil
}

// rowsInside is how many rows of files inside the screen would build for a
// recipe: one per entry of every contains list.
func rowsInside(doc recipe.Document) int {
	rows := 0
	for _, t := range doc.Targets {
		rows += len(t.Contains)
	}
	return rows
}

// fillBatch puts the target at index of a recipe into a batch that is not on
// the screen yet, and says what it could not show.
func fillBatch(r *Recipe, b *batch, index int, t recipe.TargetDraft) []string {
	var unshown []string
	at := func(setting string) string { return recipe.TargetAddress(index+1, setting) }
	pick := func(c *parts.Chooser, where, value string) {
		if value == "" {
			return
		}
		if c.SetSelected(value); c.Selected != value {
			unshown = append(unshown, text.RecipeValueNotShown(where, value))
		}
	}
	// The format first: it is what gives the batch its settings and its ways
	// of saying how big.
	pick(b.formatPick, at(recipe.KeyFormat), t.Format)
	b.id.SetText(t.ID)
	b.count.SetText(t.Count)
	b.name.SetText(t.Name)
	b.notes.group.SetText(t.Group)
	b.notes.purpose.SetText(t.Purpose)
	b.notes.sendAs.SetText(t.SendAs)
	pick(b.notes.expected, at(recipe.KeyExpected), t.Expected)
	pick(b.notes.reason, at(recipe.KeyExpectedReason), t.ExpectedReason)
	// A way the format does not offer is not on the switch, and the switch
	// ignores it - the menus above do the same.
	way := func(w sizeWay, key, value string, box *parts.Entry) {
		box.SetText(value)
		if b.sizeWay.SetSelected(w.name()); b.sizeWay.Selected != w.name() {
			unshown = append(unshown, text.RecipeValueNotShown(at(key), value))
		}
	}
	switch {
	case t.SizeRange != "":
		way(wayRange, recipe.KeySizeRange, t.SizeRange, b.sizeRange)
	case t.Boundary != "":
		way(wayBoundary, recipe.KeyBoundary, t.Boundary, b.boundary)
	default:
		// Smallest included: the box says it, and the switch follows the box
		// (smallestWord).
		b.size.SetText(t.Size)
	}
	unshown = append(unshown, setDeclared(b.props, t.Properties,
		func(name string) string { return at(recipe.KeyProperties + "." + name) })...)
	// No rows is how the form says it states no contents, so an archive
	// holding nothing has no way onto it, and taking it as no contents would
	// make an archive of the format's own choosing.
	if t.Contains != nil && len(t.Contains) == 0 {
		unshown = append(unshown, text.RecipeValueNotShown(at(recipe.KeyContains), "[]"))
	}
	for j, c := range t.Contains {
		inside := r.newContent()
		pick(inside.formatPick, recipe.ContentAddress(index+1, j+1, recipe.KeyFormat), c.Format)
		inside.count.SetText(c.Count)
		inside.size.SetText(c.Size)
		b.contents = append(b.contents, inside)
	}
	switch len(t.Damage) {
	case 0:
	case 1:
		keepDamage(b.damage.pick, t.Format, t.Damage[0].Type)
		pick(b.damage.pick, damageAddress(at, recipe.KeyDamageType), t.Damage[0].Type)
		unshown = append(unshown, setDeclared(b.damage.props, t.Damage[0].Values,
			func(name string) string { return damageAddress(at, name) })...)
	default:
		unshown = append(unshown, text.RecipeDamagedSeveralWays(t.ID, len(t.Damage)))
	}
	return unshown
}

// setDeclared puts stated values into the fields drawn from a declaration,
// and says which of them no field could hold, by the place in the recipe
// address gives.
func setDeclared(fields []parts.PropertyField, values map[string]string, address func(string) string) []string {
	var unshown []string
	for _, name := range slices.Sorted(maps.Keys(values)) {
		at := slices.IndexFunc(fields, func(f parts.PropertyField) bool { return f.Name == name })
		if at < 0 || !fields[at].Set(values[name]) {
			unshown = append(unshown, text.RecipeValueNotShown(address(name), values[name]))
		}
	}
	return unshown
}
