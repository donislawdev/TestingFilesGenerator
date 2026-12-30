package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// TestTheSidebarCollapses takes the names out of the sidebar and brings them back, with
// the mouse and with the keyboard. The room goes to the screen: in a window a little too
// narrow for the list of files beside the form, the list is there once the sidebar is
// collapsed. Every place can still be found by its name, and the next start is like the
// last one.
func TestTheSidebarCollapses(t *testing.T) {
	// The list needs 1216 points beside the whole sidebar.
	s := size{1200, 700, 1}
	path := filepath.Join(t.TempDir(), kept.FileName)
	synctest.Test(t, func(t *testing.T) {
		w := visitWith(t, t.TempDir(), ownfile.At(path), s)
		w.picks(catalog.Of("txt"))
		wide := w.widthOf("place-" + words.PlaceCreate)
		w.sees(words.YouWillGet, false)

		w.does(w.Press(words.Collapse))
		w.does(w.Settle())
		if now := w.widthOf("place-" + words.PlaceCreate); now >= wide {
			t.Errorf("a mark is %v wide and was %v", now, wide)
		}
		w.waits("the list beside the form", func() bool { return strings.Contains(strings.Join(w.names(), "|"), words.WillGet(10)) })
		for _, said := range outOfPlace(w.Tree(), s) {
			t.Error(said)
		}
		w.does(w.Press(words.PlaceResults))
		w.sees(words.NoFilesYet, true)
		w.hits(words.KeyCollapse)
		if now := w.widthOf("place-" + words.PlaceCreate); now != wide {
			t.Errorf("the key gives a mark back a width of %v and not of %v", now, wide)
		}
		w.does(w.Press(words.Collapse))
		w.app.Finish(nil)
	})
	if src, err := os.ReadFile(path); err != nil || !strings.Contains(string(src), `"collapsed_sidebar": true`) {
		t.Errorf("the file says %s: %v", src, err)
	}
	next := visitWith(t, t.TempDir(), ownfile.At(path), s)
	next.sees(words.Expand, true)
	next.sees(words.Collapse, false)
}

func (w *visit) widthOf(id string) float64 {
	w.t.Helper()
	it, there := w.Tree().Lookup(id)
	if !there {
		w.t.Fatalf("there is no %s", id)
	}
	return it.Bounds.W
}
