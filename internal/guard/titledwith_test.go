package guard

import (
	"testing"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// What this defends. Open recipe stands at the right end of the title of
// Several batches (parts.TitledWith). The title and the sentence under it
// stand where Single batch has them, so nothing moves when the tab changes,
// and the button covers neither, is centred on the title's line and stays
// inside the column.
//
// Why it needed a guard. The layout rests on a measurement: the button is
// taller than the title's line and stands out of it, into the gap above the
// sentence. A taller button, a smaller title or a narrower gap would put it
// over the sentence, and nothing in the code would say so.
//
// How it is asked. Off the laid out window, every position taken by the same
// walk from the screen, so the three things compared are in one frame.
func TestOpenRecipeBesideTheTitleMovesNothingAndCoversNothing(t *testing.T) {
	ourTheme(t)
	// The canary: the check has to see two bands that share a pixel, and has
	// to let two that only touch stand side by side.
	if !bandsMeet(band{0, 0, 10, 10}, band{5, 5, 10, 10}) || bandsMeet(band{0, 0, 10, 10}, band{10, 0, 10, 10}) {
		t.Fatal("the overlap check misreads two planted bands, so a button over the sentence would pass below")
	}
	content, cv := laidOutWindow(t)

	head := func(tab, sentence string) (fyne.CanvasObject, band, band) {
		t.Helper()
		screen := selectTab(t, content, tab)
		cv.Content().Resize(cv.Size())
		title, hasTitle := labelBox(screen, tab)
		said, hasSentence := labelBox(screen, sentence)
		if !hasTitle || !hasSentence {
			t.Fatalf("the %s screen shows no title %q or no sentence %q under it, so this guard read the wrong tree", tab, tab, sentence)
		}
		return screen, title, said
	}
	_, titleThere, sentenceThere := head(text.TabOneTarget(), text.SubtitleGenerate())
	screen, title, sentence := head(text.TabRecipe(), text.SubtitleRecipe())

	if title.Y != titleThere.Y || sentence.Y != sentenceThere.Y {
		t.Errorf("Several batches has its title at %.2f px and its sentence at %.2f, and Single batch at %.2f and %.2f - "+
			"the head moves when the tab changes", title.Y, sentence.Y, titleThere.Y, sentenceThere.Y)
	}

	open := buttonNamed(screen, text.ButtonOpenRecipe())
	if open == nil {
		t.Fatalf("Several batches has no %q, so there is no head to measure", text.ButtonOpenRecipe())
	}
	var button band
	found := false
	atAbsolute(screen, func(o fyne.CanvasObject, at fyne.Position) {
		if o == open {
			button, found = band{at.X, at.Y, o.Size().Width, o.Size().Height}, true
		}
	})
	if !found {
		t.Fatalf("%q is not on the screen as drawn", text.ButtonOpenRecipe())
	}
	for name, other := range map[string]band{"the title": title, "the sentence under it": sentence} {
		if bandsMeet(button, other) {
			t.Errorf("%q at %+v covers %s at %+v", text.ButtonOpenRecipe(), button, name, other)
		}
	}
	if right, edge := button.X+button.Width, sentence.X+sentence.Width; right > edge {
		t.Errorf("%q ends at %.2f px and the column at %.2f, so it stands out of the form", text.ButtonOpenRecipe(), right, edge)
	}
	if off := (button.Y + button.Height/2) - (title.Y + title.Height/2); off > 0.5 || off < -0.5 {
		t.Errorf("%q stands %.2f px off the middle of the title's line", text.ButtonOpenRecipe(), off)
	}
}

// bandsMeet says whether two bands share any pixel. Two that only touch do not.
func bandsMeet(a, b band) bool {
	return a.X < b.X+b.Width && b.X < a.X+a.Width && a.Y < b.Y+b.Height && b.Y < a.Y+a.Height
}
