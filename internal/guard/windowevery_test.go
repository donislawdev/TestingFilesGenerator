package guard

import (
	"slices"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// adds puts one more format into the set that is open.
func (w *visit) adds(id string) {
	w.t.Helper()
	w.hits(words.KeyAdd)
	w.sees(words.AddingTitle, true)
	w.picks(catalog.Of(id))
}

// has wants these parts in the list of the set.
func (w *visit) has(after string, rows ...string) {
	w.t.Helper()
	w.does(w.Settle())
	for _, row := range rows {
		if !slices.Contains(w.names(), row) {
			w.t.Fatalf("after %s there is no %q, only %v", after, row, w.names())
		}
	}
}

// TestAllFormatsChangeAtOnce types a size for three formats, leaves one of them out, and
// takes it all back.
func TestAllFormatsChangeAtOnce(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	box := func(key string) string { return kit.ControlOf(inEvery(key)) }
	undo := func() bool {
		b, err := w.Find(words.Undo)
		w.does(err)
		return !b.Off
	}
	w.picks(catalog.Of("pdf"))
	if w.Sees(words.EveryTitle) {
		t.Error("one format alone is changed in a form of its own, and there is another one")
	}
	w.adds("jpg")
	w.does(w.Press(words.EveryTitle))
	if w.Sees(words.EveryWhich) {
		t.Error("with two formats there is nothing to leave out, and the form asks which")
	}
	w.adds("docx")
	w.does(w.Press(words.EveryTitle))
	w.standsIn(box(recipe.KeySize), "the form of all formats was opened")
	if undo() {
		t.Error("nothing has changed yet, and there is something to undo")
	}

	// One key after another. The form changes under the cursor, which has to stay.
	w.writes("5 MB")
	w.standsIn(box(recipe.KeySize), "a size was typed")
	w.has("a size for all", "1 x PDF, 5 MB", "1 x JPG, 5 MB", "1 x DOCX, 5 MB")

	w.does(w.Press("JPG"))
	w.does(w.Type(box(recipe.KeyCount), "3"))
	w.has("a number for two", "3 x PDF, 5 MB each", "1 x JPG, 5 MB", "3 x DOCX, 5 MB each")
	w.does(w.Press("JPG"))
	w.does(w.Settle())
	if held := w.holding(box(recipe.KeyCount)); held != "" {
		t.Errorf("one has 1 file and two have 3, and the box says %q", held)
	}
	w.tabs(box(recipe.KeyCount))
	w.writes("20")
	w.standsIn(box(recipe.KeyCount), "a number was typed into an empty box")
	w.has("a number for all", "20 x PDF, 5 MB each", "20 x JPG, 5 MB each", "20 x DOCX, 5 MB each")

	// The last one that is on stays on, or a change would go nowhere.
	for _, one := range []string{"PDF", "JPG", "DOCX"} {
		w.does(w.Press(one))
	}
	w.does(w.Settle())
	if last, err := w.Find("DOCX"); err != nil || !last.On {
		t.Errorf("every format was pressed, and the last one is %+v (%v)", last, err)
	}

	if !undo() {
		t.Fatal("three formats were changed, and there is nothing to undo")
	}
	w.does(w.Press(words.Undo))
	w.has("Undo", "1 x PDF, 1 MB", "1 x JPG, 1 MB", "1 x DOCX, 1 MB")
	if undo() {
		t.Error("everything is back, and there is still something to undo")
	}
}

// TestARefusalLeadsToTheBoxOfAllFormats types a size that a PDF cannot have while all the
// formats are open. The way to the mistake ends at the box that was typed in.
func TestARefusalLeadsToTheBoxOfAllFormats(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.adds("pdf")
	w.does(w.Press(words.EveryTitle))
	size := kit.ControlOf(inEvery(recipe.KeySize))
	w.writes("20")
	w.sees(words.NeedsLook, true)
	w.does(w.Press(words.ShowIt))
	w.standsIn(size, "the way to the mistake was asked for")
	if b, err := w.Find(size); err != nil || !b.Wrong || !w.Sees(words.EveryTitle) {
		t.Fatalf("the box is %+v (%v)", b, err)
	}
	// Left out, a PDF has no box here any more, and the way leads to its own.
	w.adds("csv")
	w.does(w.Press(words.EveryTitle))
	w.does(w.Press("PDF"))
	w.sees(words.ShowIt, true)
	w.does(w.Press(words.ShowIt))
	w.does(w.Settle())
	w.standsIn(boxOfPart(2, recipe.KeySize), "the way to a mistake of a format that was left out")

	// Two ways to give a size, and no box for one: the keyboard is left where it was.
	w.does(w.Press(text.SizeWayBoundary()))
	w.does(w.Press(words.EveryTitle))
	w.does(w.Settle())
	if at := w.Focused(); at == kit.ControlOf(inEvery(state.KeyWay)) || at == size {
		t.Errorf("the keyboard is in %q, as if one way was chosen", at)
	}
}

// TestTheFormOfAllFormatsFitsTheWindow opens it for a dozen formats, first with everything
// alike and then with everything different, in small and large windows.
func TestTheFormOfAllFormatsFitsTheWindow(t *testing.T) {
	looked := 0
	for _, s := range []size{{1080, 640, 1}, {1360, 860, 1}, {1920, 1040, 1}, {1080, 640, 1.5}} {
		w := newVisit(t, t.TempDir(), s)
		w.picks(catalog.Of("pdf"))
		for _, id := range []string{"docx", "xlsx", "pptx", "jpg", "png", "zip", "targz", "geojson", "parquet", "txt", "txt"} {
			w.adds(id)
		}
		look := func(what string) {
			w.rolls(func() {
				looked++
				for _, said := range outOfPlace(w.Tree(), s) {
					t.Errorf("%s, window of %v: %s", what, s, said)
				}
			})
			w.does(w.Roll(formOfSettings, -1e6))
		}
		if s.text > 1 {
			// With large letters the column of the set is longer than the window. With the usual
			// ones a dozen parts leave room for what holds for all of them.
			w.does(w.Reach("scroll-set", words.EveryTitle))
		}
		w.does(w.Press(words.EveryTitle))
		w.sees(words.EveryBody, true)
		w.does(w.Reach(formOfSettings, words.GroupExpected))
		w.does(w.Press(words.GroupExpected))
		look("all alike")
		w.does(w.Roll("scroll-set", -1e6))
		w.does(w.Press("1 x PDF, 1 MB"))
		w.sees(words.EveryBody, false)
		w.does(w.Press(text.SizeWayRange()))
		w.does(w.Reach(formOfSettings, boxOfPart(1, recipe.KeyPurpose)))
		w.does(w.Type(boxOfPart(1, recipe.KeyPurpose), "smoke"))
		w.does(w.Reach("scroll-set", words.EveryTitle))
		w.does(w.Press(words.EveryTitle))
		w.sees(words.DifferentEach, true)
		look("all different")
	}
	if looked < 8 {
		t.Fatalf("only %d screens were looked at", looked)
	}
	theLookNoticesWhatIsOutOfPlace(t)
}
