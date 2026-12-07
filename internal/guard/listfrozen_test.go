package guard

import (
	"testing"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// TestNothingChangesTheListOfBatchesWhileARunOwnsTheScreen holds a preview of
// two batches, with a third just removed, and asks that Duplicate, Remove,
// Undo and Open recipe are all off once the form has frozen - each changes
// the list of batches, which the run owns, and Add a batch was off for that
// reason while the first three stayed live (review of #276).
//
// Asserted that the form froze, and that every button was found, so a guard
// looking too early or at the wrong tree cannot pass by finding nothing live.
func TestNothingChangesTheListOfBatchesWhileARunOwnsTheScreen(t *testing.T) {
	if live := liveControls([]fyne.CanvasObject{parts.NewButton(parts.Secondary, "live", func() {})}); len(live) != 1 {
		t.Fatalf("the check found %d live controls in a list holding one live button", len(live))
	}
	hold := newHold()
	host := newFakeHost(t)
	clock := host.holdTheClock()
	screen := window.NewRecipe(host)
	screen.HoldBeforeFinishing(hold.enter)
	t.Cleanup(screen.Settled)
	t.Cleanup(hold.free)
	content := screen.Object()
	pressNamed(t, content, text.ButtonAddBatch())
	pressNamed(t, content, text.ButtonAddBatch())
	buttonsNamed(content, text.ButtonRemoveBatch())[2].OnTapped()
	for i := 1; i <= 2; i++ {
		setBox(t, screen.Fields(), recipe.TargetAddress(i, recipe.KeyID), "batch"+string(rune('0'+i)))
		setBox(t, screen.Fields(), recipe.TargetAddress(i, recipe.KeySize), "10mb")
	}
	fill(t, content, text.FieldOutputDir(), t.TempDir())
	press(t, content, text.ButtonPreview())

	hold.look(func() {
		clock.fire()
		if !entryUnder(t, content, text.FieldOutputDir()).Disabled() {
			t.Fatal("the clock fired during the preview and the form is not frozen, so this guard is not looking at a frozen form")
		}
		var objects []fyne.CanvasObject
		for name, want := range map[string]int{
			text.ButtonDuplicateBatch(): 2, text.ButtonRemoveBatch(): 2, text.ButtonUndo(): 1,
			text.ButtonOpenRecipe(): 1,
		} {
			found := buttonsNamed(content, name)
			if len(found) != want {
				t.Fatalf("%d %q buttons on the screen, where two batches and a removal stand %d", len(found), name, want)
			}
			for _, b := range found {
				objects = append(objects, b)
			}
		}
		for _, live := range liveControls(objects) {
			t.Errorf("the form is frozen for a run and %s is still live, so the list of batches can change under it", live)
		}
	})
}
