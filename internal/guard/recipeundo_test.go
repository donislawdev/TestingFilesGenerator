package guard

import (
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// TestARemovedBatchComesBackWithUndo removes the middle one of three batches
// and asks what UX-GUI-007 asked for (docs/UX-AUDIT-GUI-2026-12-01.md): a
// line where the batch stood, naming it, and Undo putting the same batch back
// in the same place with what was typed in it. Then that a second press of
// the same Undo does nothing, and that adding a batch ends the offer.
//
// The middle one because that is where a batch put back at the end, or at the
// place of the first, reads differently from one put back where it stood.
func TestARemovedBatchComesBackWithUndo(t *testing.T) {
	screen := window.NewRecipe(newFakeHost(t))
	body := screen.Object()
	pressNamed(t, body, text.ButtonAddBatch())
	pressNamed(t, body, text.ButtonAddBatch())
	for i, name := range []string{"first", "second", "third"} {
		setBox(t, screen.Fields(), recipe.TargetAddress(i+1, recipe.KeyID), name)
	}
	setBox(t, screen.Fields(), recipe.TargetAddress(2, recipe.KeyCount), "7")
	if buttonNamed(body, text.ButtonUndo()) != nil {
		t.Fatal("Undo is offered before anything was removed")
	}

	buttonsNamed(body, text.ButtonRemoveBatch())[1].OnTapped()
	if got := batchIDs(t, screen); !slices.Equal(got, []string{"first", "third"}) {
		t.Fatalf("removing the second of first, second and third left %q", got)
	}
	said := allText(body)
	line := strings.Index(said, text.BatchRemoved("second"))
	if line < 0 {
		t.Fatalf("nothing on the screen says the batch called second was removed:\n%s", said)
	}
	if !(strings.Index(said, text.BatchHeading(1)) < line && line < strings.Index(said, text.BatchHeading(2))) {
		t.Errorf("the line about the removed batch does not stand between the first batch and the one under it")
	}
	undo := buttonNamed(body, text.ButtonUndo())
	if undo == nil {
		t.Fatal("a batch was removed and nothing offers Undo")
	}

	undo.OnTapped()
	if got := batchIDs(t, screen); !slices.Equal(got, []string{"first", "second", "third"}) {
		t.Fatalf("Undo put the batches back as %q", got)
	}
	if got := boxText(t, screen.Fields(), recipe.TargetAddress(2, recipe.KeyCount)); got != "7" {
		t.Errorf("the batch Undo put back holds %q files and it was given 7", got)
	}
	if buttonNamed(body, text.ButtonUndo()) != nil {
		t.Error("Undo is still offered after it put the batch back")
	}
	// The press a queued tap delivers, on a button gone with the rebuild.
	undo.OnTapped()
	if got := batchIDs(t, screen); len(got) != 3 {
		t.Errorf("a second press of the same Undo left %q", got)
	}

	buttonsNamed(body, text.ButtonRemoveBatch())[0].OnTapped()
	pressNamed(t, body, text.ButtonAddBatch())
	if buttonNamed(body, text.ButtonUndo()) != nil {
		t.Error("a batch was added after the removal and Undo is still offered")
	}
}

// batchIDs is what the id box of every batch on the screen holds, in order.
func batchIDs(t *testing.T, screen *window.Recipe) []string {
	t.Helper()
	var ids []string
	for i := 1; findField(screen.Fields(), recipe.TargetAddress(i, recipe.KeyID)) != nil; i++ {
		ids = append(ids, boxText(t, screen.Fields(), recipe.TargetAddress(i, recipe.KeyID)))
	}
	return ids
}
