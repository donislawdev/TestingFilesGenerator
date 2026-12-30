package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/hand"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// What a person does who never touches the mouse.

// writes types a text into whatever has the keyboard, one key after another.
func (w *visit) writes(text string) {
	w.t.Helper()
	w.does(hand.Write(w.Hand, text))
}

// holding is the text in a box.
func (w *visit) holding(box string) string {
	w.t.Helper()
	b, there := w.Tree().Lookup(box)
	if !there {
		w.t.Fatalf("there is no %q in the window", box)
	}
	return b.Text
}

// standsIn stops the test when the keyboard is somewhere else.
func (w *visit) standsIn(box, after string) {
	w.t.Helper()
	if w.Focused() != box {
		w.t.Fatalf("after %s the keyboard is in %q and not in %q", after, w.Focused(), box)
	}
}

// boxOfPart is a box of the form of a part, and of its size without a key.
func boxOfPart(part int, key string) string {
	return kit.ControlOf(core.TargetAddress(part, key))
}

// TestFilesAreMadeWithoutAMouse makes a PDF and two Word documents with keys alone, from
// the moment the window opens, and looks at them on the disk.
func TestFilesAreMadeWithoutAMouse(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.standsIn(kit.SearchBox, "the window opened")
	w.writes("pdf")
	w.does(w.Key(ui.KeyEnter, false))
	w.standsIn(boxOfPart(1, recipe.KeySize), "a format was picked")
	w.writes("5 MB")

	w.hits(words.KeyAdd)
	w.standsIn(kit.SearchBox, "one more format was asked for")
	w.writes("word")
	w.does(w.Key(ui.KeyEnter, false))
	w.standsIn(boxOfPart(2, recipe.KeySize), "a second format was picked")
	w.writes("20 KB")
	// What stands in the next box is replaced as well, and not written on.
	w.does(w.Key(ui.KeyTab, false))
	w.standsIn(boxOfPart(2, recipe.KeyCount), "one press of Tab")
	w.writes("2")

	w.sees(words.CreateMany(3), true)
	w.hits("Ctrl+Enter")
	w.sees(words.SeeResults, true)
	want := map[string]int{"5242880 .pdf": 1, "20480 .docx": 2}
	got := map[string]int{}
	for _, path := range filesUnder(t, folder) {
		if ending := filepath.Ext(path); ending == ".pdf" || ending == ".docx" {
			info, err := os.Stat(path)
			w.does(err)
			got[fmt.Sprint(info.Size(), " ", ending)]++
		}
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the keys made %v, and %v was asked for", got, want)
	}
}

// TestTypingGoesToTheSearch types a letter from every place of the gallery the keyboard can
// be at. The box starts again with it, and it is not lost on the way there.
func TestTypingGoesToTheSearch(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	list := kit.ListOf(words.Formats)
	for from, goes := range map[string]func(){
		"the tiles":   func() { w.does(w.Key(ui.KeyDown, false)); w.standsIn(list, "the arrow down") },
		"a star":      func() { w.does(w.Star("JSON data")) },
		"a filter":    func() { w.does(w.Press("Pictures")); w.does(w.Press(words.Everything)) },
		"no place":    func() { w.does(w.Tree().Focus(list)); w.Tree().FocusWidget("") },
		"another box": func() { w.does(w.Key(ui.KeyTab, false)) },
	} {
		goes()
		if w.Focused() == kit.SearchBox {
			t.Fatalf("the keyboard is in the search already, so typing from %s shows nothing", from)
		}
		w.writes("js")
		w.standsIn(kit.SearchBox, "typing from "+from)
		if got := w.holding(kit.SearchBox); got != "js" {
			t.Errorf("typed from %s the search holds %q", from, got)
		}
	}

	// A letter belongs to the box it is typed into, and to nothing behind a question.
	w.hits("Escape")
	w.picks(catalog.Of("pdf"))
	w.writes("7 MB")
	if got := w.holding(boxOfPart(1, recipe.KeySize)); got != "7 MB" {
		t.Errorf("a size typed into its box is %q", got)
	}
	w.hits(words.KeyAdd)
	w.does(w.Key(ui.KeyDown, false))
	w.app.Surface().Ask(kit.Ask{Title: "Sure?", Yes: "Yes", No: "No", Do: func() { t.Error("a letter answered a question") }})
	w.sees(words.AddingTitle, false)
	w.writes("x")
	if got := w.holding(kit.SearchBox); got != "" {
		t.Errorf("a letter typed at a question went into the search behind it: %q", got)
	}
}

// TestEnterPicksTheTileThatSaysSo presses Enter with nothing typed, with nothing found and
// with something found, and reads what a screen reader is told of the last one.
func TestEnterPicksTheTileThatSaysSo(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	stays := func(when string) {
		t.Helper()
		w.does(w.Key(ui.KeyEnter, false))
		if w.Sees(words.SetHeading) {
			t.Fatalf("Enter picked a format %s", when)
		}
	}
	stays("nobody had asked for")
	w.writes("nosuchthing")
	stays("though none was found")
	w.does(w.Key(ui.KeyDown, false))
	w.standsIn(kit.SearchBox, "an arrow to an empty list")
	if !slices.Contains(w.Heard(), words.SearchNothing("nosuchthing")) {
		t.Errorf("nobody says that nothing was found: %v", w.Heard())
	}

	// GeoJSON is a favorite here, and still not what "json" is.
	w.hits("Escape")
	w.standsIn(kit.SearchBox, "the search was emptied")
	w.does(w.Star("GeoJSON map data"))
	w.writes("json")
	first := catalog.Find("json", catalog.Every, "geojson")
	if len(first) < 2 || first[0].ID != "json" {
		t.Fatalf("a search for json finds %v", first)
	}
	if told := words.SearchFound(len(first), first[0].Title); !slices.Contains(w.Heard(), told) {
		t.Errorf("nobody says %q: %v", told, w.Heard())
	}
	w.does(w.Key(ui.KeyEnter, false))
	w.sees("1 x JSON", true)
}

// TestABoxThatIsBuiltAgainKeepsWhatIsTyped changes the look of the window in the middle of a
// word. The next letter goes on with the word, though a box that is gone into with the
// keyboard gives up its old text to the first letter.
func TestABoxThatIsBuiltAgainKeepsWhatIsTyped(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.picks(catalog.Of("pdf"))
	name := boxOfPart(1, recipe.KeyName)
	w.tabs(name)
	w.writes("one")
	w.app.Surface().Rebuild()
	w.does(w.Settle())
	w.standsIn(name, "the window was built again")
	w.writes("-two")
	if got := w.holding(name); got != "one-two" {
		t.Errorf("a name typed while the window was built again is %q", got)
	}
	// The canary: gone into again, the box does start anew.
	w.does(w.Key(ui.KeyTab, true))
	w.tabs(name)
	w.writes("three")
	if got := w.holding(name); got != "three" {
		t.Errorf("a box that is gone into with the keyboard holds %q", got)
	}
}

// TestAnotherFormatStartsAtItsSize changes the format of a part that has its size given in
// each of the ways. The keyboard then stands where that size is given.
func TestAnotherFormatStartsAtItsSize(t *testing.T) {
	for way, box := range map[string]string{state.WayExact: recipe.KeySize, state.WayRange: state.KeyLeast, state.WayLimit: recipe.KeyBoundary, state.WaySmallest: state.KeyWay} {
		w := newVisit(t, t.TempDir(), size{1360, 860, 1})
		w.picks(catalog.Of("png"))
		for _, side := range []string{"width", "height"} {
			// A picture has a smallest file once it is known how large it is.
			w.does(w.Type(boxOfPart(1, core.KeyProperties+"."+side), "100"))
		}
		w.does(w.Press(map[string]string{state.WayExact: text.SizeWayExact(), state.WayRange: text.SizeWayRange(), state.WayLimit: text.SizeWayBoundary(), state.WaySmallest: text.SizeWaySmallest()}[way]))
		w.does(w.Press(words.PartChange))
		w.writes("jpg")
		w.does(w.Key(ui.KeyEnter, false))
		w.sees("JPG settings", true)
		if !strings.HasPrefix(w.Focused(), boxOfPart(1, box)) {
			t.Errorf("with the size given as %s the keyboard is in %q after another format, and not in the box for %s", way, w.Focused(), box)
		}
	}
}

// TestEscapeClosesTheGalleryBeforeTheRun presses Escape in the gallery while files are being
// made: first for the search, then for the gallery, and only then for the run.
func TestEscapeClosesTheGalleryBeforeTheRun(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.makesForLong(1, 0)
	w.hits(words.KeyAdd)
	w.writes("doc")
	w.hits("Escape")
	if got := w.holding(kit.SearchBox); got != "" || !w.Sees(words.AddingTitle) {
		t.Fatalf("the first Escape left %q in the search, and the gallery open: %v", got, w.Sees(words.AddingTitle))
	}
	w.hits("Escape")
	if w.Sees(words.AddingTitle) || !w.Sees(words.SetHeading) {
		t.Fatal("the second Escape did not go back to the set")
	}
	if !w.desk.busy {
		t.Fatal("the run ended before the third Escape, so nobody can say what stopped it")
	}
	w.hits("Escape")
	w.idle()
	w.does(w.Press(words.PlaceResults))
	w.sees(words.RunStopped, true)
}
