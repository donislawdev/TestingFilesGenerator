package window

import (
	"slices"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// The list of batches on the recipe screen, and the list of what each batch
// holds: what a press adds to them, copies and takes away. Out of recipe.go
// on 2026-11-03, when that file reached its ceiling - the screen builds the
// batches, and this is the part that only changes how many there are.

// addBatch puts another batch at the end of the list, open under the ones
// before it, which fold - see foldAbove.
func (r *Recipe) addBatch() {
	r.undo = nil
	foldAbove(r, len(r.batches))
	newBatchAtTheEnd(r)
	afterAPress(r)
}

// foldAbove folds every batch above the place a new one is about to stand,
// so the batch just added or copied is the one open, under heads that each
// say what their batch holds (the owner's choice of 2026-11-18, O356).
//
// What it is for, measured with docs/PLAN-AND-WHEEL-2026-11-18.md section 2:
// the window measures every shown field before each frame it draws after a
// notch of the wheel, so forty open batches cost it 11 ms a notch and forty
// folded ones too little to read. A batch was open from the moment it was
// added until somebody folded it, and a list built by pressing Add batch was
// a list of open batches. Batches below a copy keep whatever state they had:
// nothing a person did not touch moves under them.
//
// Folded is not out of reach: a press refused about a field in a folded batch
// opens that batch first (runner.unfold).
func foldAbove(r *Recipe, place int) {
	for _, b := range r.batches[:place] {
		b.folded = true
	}
}

// newBatchAtTheEnd puts a batch after the last one, without saying what the
// form comes to. Apart from addBatch for the one caller that is not a press:
// the base switched off with no batch left brings one back, and the switch's
// own check says the line. Through addBatch it was said twice - found by the
// review of #133 (docs/REVIEW-133-2026-09-24.md).
func newBatchAtTheEnd(r *Recipe) {
	r.batches = append(r.batches, r.newBatch())
	// A new batch has no format until one is chosen, and its declared settings
	// come with that choice. Chosen here rather than left empty so that a batch
	// arrives looking like the one above it.
	r.batches[len(r.batches)-1].formatPick.SetSelected(format.IDs()[0])
}

// duplicateBatch copies one batch and puts the copy under it.
//
// Batches usually differ from each other in one setting - a size, a format, a
// count - so writing the second one from an empty form is typing the first one
// again. The copy is a new batch with the same values rather than a shared one,
// so changing it changes nothing else.
//
// The name is left empty on the copy, on purpose. Two targets with one id is a
// refusal the recipe reader already words and addresses, and handing somebody a
// form that is refused the moment they press a button would be a copy that has
// to be repaired before it can be used. Empty is refused too, and it is refused
// pointing at a box that is asking to be filled in.
func (r *Recipe) duplicateBatch(index int) {
	if index < 0 || index >= len(r.batches) {
		return
	}
	r.undo = nil
	from := r.batches[index]
	to := r.newBatch()

	// Through what the batch puts in the recipe and the filling a recipe is
	// opened with, so a part a batch gains is copied without a line here,
	// where a list of fields to copy forgets the next part. Nothing can be
	// left unshown: every value came out of the same controls it goes back
	// into.
	copied := from.draft()
	copied.ID = ""
	r.opening.loading = true
	_ = fillBatch(r, to, index+1, copied)
	r.opening.loading = false
	// And the boxes of the ways of giving a size that are not in use, which
	// the recipe leaves out - somebody switching back finds what they typed.
	// Then the switch itself: the recipe of a way whose box is empty says
	// nothing about the way, so the filling above left the switch where an
	// empty form has it.
	to.size.SetText(from.size.Text)
	to.sizeRange.SetText(from.sizeRange.Text)
	to.boundary.SetText(from.boundary.Text)
	if from.sizeWay != nil && to.sizeWay != nil {
		to.sizeWay.SetSelected(from.sizeWay.Selected)
	}

	foldAbove(r, index+1)
	rest := append([]*batch{to}, r.batches[index+1:]...)
	r.batches = append(r.batches[:index+1], rest...)
	afterAPress(r)
}

// removeBatch drops one batch. The last cannot go, unless the screen builds
// on a preset (base.carriesTheRun): a screen with no batches and no preset
// can produce nothing, and would answer a press with a refusal about a
// document rather than about anything anybody did.
func (r *Recipe) removeBatch(index int) {
	if index < 0 || index >= len(r.batches) {
		return
	}
	if len(r.batches) <= 1 && !r.base.carriesTheRun() {
		return
	}
	gone := r.batches[index]
	r.undo = &undoable{
		at:   index,
		said: func() string { return text.BatchRemoved(gone.summary()) },
		back: func() { r.batches = slices.Insert(r.batches, min(index, len(r.batches)), gone) },
	}
	// slices.Delete rather than append of the two halves, because it clears the
	// place the last batch stood in: the halves glued together leave it
	// holding that batch, boxes and all, until something is written over it.
	r.batches = slices.Delete(r.batches, index, index+1)
	afterAPress(r)
}

// undoable is the last press Undo can take back - a batch Remove took away,
// or the form a recipe was opened over - with the line that offers to,
// parts.UndoLine, standing where it happened.
//
// What comes back is what was there rather than a copy of its values: a
// removed batch is the same widgets, so everything typed into it, the
// settings of its format, what it holds and whether it was folded return
// with nothing a copy could forget (duplicateBatch copies a chosen few on
// purpose). The form under an opened recipe is the same batches and the same
// base, for the same reason - see recipeopen.go.
//
// One, the last. Another press that changes the list replaces it, and adding
// or copying a batch ends it: Undo is for the press just made, and a line
// offering to bring back a batch from three changes ago would put it among
// batches that moved since.
type undoable struct {
	// at is where the line stands among the batches.
	at int
	// said is what the line says, asked as it is drawn: a removed batch is
	// named by what its folded head says.
	said func() string
	// back puts it back. The screen is laid out again afterwards.
	back func()
}

// withUndo is the panels with the line about the last press where it
// happened, or as they are when there is nothing to take back. Past the end,
// which the last batch removed with a preset carrying the run leaves, it goes
// last.
func withUndo(r *Recipe, panels []fyne.CanvasObject) []fyne.CanvasObject {
	last := r.undo
	if last == nil {
		return panels
	}
	line, undo := parts.UndoLine(last.said(), func() { undoLast(r) })
	parts.FreezeWith(r.fields, undo)
	return slices.Insert(panels, min(last.at, len(panels)), line)
}

// undoLast takes the last press back. A second press, queued while the first
// was rebuilding the screen, finds nothing to take back and does nothing.
func undoLast(r *Recipe) {
	last := r.undo
	if last == nil {
		return
	}
	r.undo = nil
	last.back()
	afterAPress(r)
}

// removeContent drops one entry from what a batch holds.
func (r *Recipe) removeContent(b *batch, index int) {
	if index < 0 || index >= len(b.contents) {
		return
	}
	b.contents = slices.Delete(b.contents, index, index+1)
	afterAPress(r)
}
