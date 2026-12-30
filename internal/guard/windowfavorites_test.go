package guard

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// tiles are the names of the formats in view, in their order, without the word that
// says which of them are favorites.
func (w *visit) tiles() []string {
	var out []string
	for _, thing := range w.Things() {
		name := strings.TrimSuffix(thing.Name, words.IsFavorite(""))
		if slices.ContainsFunc(catalog.Find("", catalog.Every), func(f catalog.Format) bool { return f.Title == name }) {
			out = append(out, name)
		}
	}
	return out
}

// heard counts how often a screen reader was told something that holds a text.
func (w *visit) heard(text string) int {
	n := 0
	for _, said := range w.Heard() {
		n += strings.Count(said, text)
	}
	return n
}

// TestAStarMakesAFavoriteAndMovesNothing presses stars in the gallery. A format goes
// ahead of the others only when the gallery is opened again, so nothing runs away from
// under the mouse, and a press on a star never opens the format.
func TestAStarMakesAFavoriteAndMovesNothing(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	usual := w.tiles()
	if len(usual) < 12 {
		t.Fatalf("only %d tiles are in view: %v", len(usual), usual)
	}
	one, two := usual[9], usual[5]
	w.does(w.Star(one))
	w.does(w.Star(two))
	if now := w.tiles(); !slices.Equal(now, usual) {
		t.Errorf("a star moved the tiles:\nwere %v\nare  %v", usual, now)
	}
	for _, title := range []string{one, two} {
		if _, err := w.Find(words.IsFavorite(title)); err != nil || w.heard(words.FavoriteAdded(title)) != 1 {
			t.Errorf("a screen reader does not know that %s is a favorite: %v, heard %v", title, err, w.Heard())
		}
	}
	// The filter counts them, and nothing pops up that somebody would have to close.
	if _, err := w.Find(words.FavoritesOf(2)); err != nil {
		t.Error(err)
	}
	if _, err := w.Find("Dismiss"); err == nil {
		t.Error("a star brings up a message")
	}

	// The canary: a press beside the star opens the format, so the stars above were
	// really pressed.
	w.does(w.Press(words.IsFavorite(one)))
	w.sees(words.SetHeading, true)
	w.does(w.Press(words.AddFormat))
	w.sees(words.AddingTitle, true)
	rest := slices.DeleteFunc(slices.Clone(usual), func(name string) bool { return name == one || name == two })
	if now, want := w.tiles(), append([]string{one, two}, rest...); !slices.Equal(now, want) {
		t.Errorf("opened again the gallery begins with %v, not with the favorites in the order they were chosen: %v", now, want)
	}

	// Ctrl+D on the keyboard, and the letter alone changes nothing.
	w.tabs(words.Formats)
	w.does(w.Key(ui.KeyD, false))
	if w.heard(words.FavoriteRemoved(one)) != 0 {
		t.Errorf("the letter D took %s out of the favorites", one)
	}
	// A letter goes to the search, so the keyboard has to come back to the tiles.
	w.tabs(words.Formats)
	w.does(w.Tree().KeyDownWithModifiers(ui.KeyD, ui.Modifiers{Control: true}))
	w.does(w.Settle())
	if w.heard(words.FavoriteRemoved(one)) != 1 {
		t.Errorf("Ctrl+D on the first tile did not take %s out: %v", one, w.Heard())
	}

	// The filter shows the favorites alone, and says how to have one.
	w.does(w.Press(words.Favorites))
	if now := w.tiles(); !slices.Equal(now, []string{two}) {
		t.Errorf("the favorites are %v, not %s alone", now, two)
	}
	w.does(w.Star(words.IsFavorite(two)))
	if now := w.tiles(); !slices.Equal(now, []string{two}) {
		t.Errorf("a star taken off by mistake cannot be put back: %v", now)
	}
	w.does(w.Press(words.Everything))
	w.does(w.Press(words.Favorites))
	w.sees(words.NoFavorites, true)
	w.does(w.Press(words.ShowAllFormats))
	if now := w.tiles(); !slices.Equal(now, usual) {
		t.Errorf("without favorites the gallery is not as it was: %v", now)
	}
}

// TestFavoritesAreThereAfterTheWindowIsClosed closes the window right after quick
// presses, and opens another one that remembers the same file.
func TestFavoritesAreThereAfterTheWindowIsClosed(t *testing.T) {
	file := ownfile.At(filepath.Join(t.TempDir(), "settings", kept.FileName))
	w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	usual := w.tiles()
	for _, title := range []string{usual[7], usual[3], usual[10], usual[3]} {
		w.does(w.Star(title))
	}
	w.app.Finish(nil)

	again := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	if now, want := again.tiles()[:3], []string{usual[7], usual[10], usual[0]}; !slices.Equal(now, want) {
		t.Errorf("the next window begins with %v, not with %v", now, want)
	}
	// They are ahead among the ones of their kind too, and one of another kind is not there.
	kind := catalog.Pictures.Name()
	of := func(title string) string {
		all := catalog.Find("", catalog.Every)
		return all[slices.IndexFunc(all, func(f catalog.Format) bool { return f.Title == title })].Kind.Name()
	}
	again.does(again.Press(kind))
	ofKind := slices.DeleteFunc(append([]string{usual[7], usual[10]}, usual...), func(title string) bool { return of(title) != kind })
	want, there := []string(nil), map[string]bool{}
	for _, title := range ofKind {
		if !there[title] {
			want = append(want, title)
		}
		there[title] = true
	}
	if now := again.tiles(); len(want) == 0 || !slices.Equal(now, want) {
		t.Errorf("%s has %v, not %v", kind, now, want)
	}
	// The canary: a file of its own remembers nothing.
	if other := newVisit(t, t.TempDir(), size{1360, 860, 1}); !slices.Equal(other.tiles(), usual) {
		t.Errorf("a window that remembers nothing begins with %v", other.tiles()[:3])
	}
}

// TestAMessageLeavesTheMainButtonFree goes on to a screen with a bar at its foot while a
// message is still in the corner. It covered the main button there (2026-12-29).
func TestAMessageLeavesTheMainButtonFree(t *testing.T) {
	file := filepath.Join(t.TempDir(), kept.FileName)
	writeOrFail(t, file, []byte("no file of ours, which the window says"))
	w := visitWith(t, t.TempDir(), ownfile.At(file), size{1360, 860, 1})
	message := func() ui.Rect {
		t.Helper()
		// A message finds its corner one frame after it is there.
		w.does(w.Settle())
		dismiss, err := w.Find("Dismiss")
		if err != nil {
			t.Fatal(err)
		}
		of, err := w.Find(strings.TrimSuffix(dismiss.ID, "::close"))
		if err != nil {
			t.Fatal(err)
		}
		return of.At
	}
	before := message()
	w.does(w.Press(w.tiles()[0]))
	w.sees(words.SetHeading, true)
	button, err := w.Find("make")
	if err != nil {
		t.Fatal(err)
	}
	if overlap(message(), button.At) > 0 {
		t.Errorf("the message at %+v covers the main button at %+v", message(), button.At)
	}
	// The canary: where the message stood before, it would have.
	if overlap(before, button.At) <= 0 {
		t.Errorf("the message stood at %+v, which never reached the button at %+v", before, button.At)
	}
}

// TestAWindowSaysThatItsFileCannotBeRead starts with a file that is no longer ours, and
// one of no account, where the first star says it.
func TestAWindowSaysThatItsFileCannotBeRead(t *testing.T) {
	file := filepath.Join(t.TempDir(), kept.FileName)
	writeOrFail(t, file, []byte("{ this was a file once"))
	w := visitWith(t, t.TempDir(), ownfile.At(file), size{1360, 860, 1})
	if w.heard(words.SettingsUnusable) != 1 || w.heard(kept.FileName) != 1 {
		t.Errorf("nothing says which file cannot be read: %v", w.Heard())
	}
	none := visitWith(t, t.TempDir(), ownfile.File{}, size{1360, 860, 1})
	if len(none.Heard()) != 0 {
		t.Errorf("an account with no home folder is told something before there is anything to save: %v", none.Heard())
	}
	none.does(none.Star(none.tiles()[0]))
	for end := time.Now().Add(30 * time.Second); none.heard(words.NoHomeForSettings) == 0; time.Sleep(2 * time.Millisecond) {
		none.does(none.Settle())
		if time.Now().After(end) {
			t.Fatalf("after 30 seconds nothing says that the favorite was not saved: %v", none.Heard())
		}
	}
}
