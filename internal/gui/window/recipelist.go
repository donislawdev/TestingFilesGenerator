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
	r.removed = nil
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
	r.removed = nil
	from := r.batches[index]
	to := r.newBatch()

	to.formatPick.SetSelected(from.formatPick.Selected)
	to.count.SetText(from.count.Text)
	to.size.SetText(from.size.Text)
	to.sizeRange.SetText(from.sizeRange.Text)
	to.boundary.SetText(from.boundary.Text)
	to.name.SetText(from.name.Text)
	to.notes.takeFrom(from.notes)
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
	r.removed = &removal{batch: r.batches[index], at: index}
	// slices.Delete rather than append of the two halves, because it clears the
	// place the last batch stood in: the halves glued together leave it
	// holding that batch, boxes and all, until something is written over it.
	r.batches = slices.Delete(r.batches, index, index+1)
	afterAPress(r)
}

// removal is a batch Remove took away and the place it stood in, kept so
// that Undo can put it back - parts.Removed stands in that place meanwhile.
//
// The batch itself rather than a copy of its values: its boxes are the same
// widgets, so what comes back is everything that was typed, the settings of
// its format, what it holds and whether it was folded, with nothing a copy
// could forget (duplicateBatch copies a chosen few on purpose).
//
// One removal, the last. Removing another replaces it, and adding or copying
// a batch ends it: Undo is for the press just made, and a line offering to
// bring back a batch from three changes ago would put it among batches that
// moved since.
type removal struct {
	batch *batch
	at    int
}

// withRemoval is the panels with the line about the removed batch where it
// stood, or as they are when nothing was removed. Past the end, which the
// last batch removed with a preset carrying the run leaves, it goes last.
func withRemoval(r *Recipe, panels []fyne.CanvasObject) []fyne.CanvasObject {
	gone := r.removed
	if gone == nil {
		return panels
	}
	line, undo := parts.Removed(text.BatchRemoved(gone.batch.summary()), func() { undoRemoval(r) })
	parts.FreezeWith(r.fields, undo)
	return slices.Insert(panels, min(gone.at, len(panels)), line)
}

// undoRemoval puts the removed batch back where it stood. A second press,
// queued while the first was rebuilding the screen, finds nothing to put
// back and does nothing.
func undoRemoval(r *Recipe) {
	gone := r.removed
	if gone == nil {
		return
	}
	r.removed = nil
	r.batches = slices.Insert(r.batches, min(gone.at, len(r.batches)), gone.batch)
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
