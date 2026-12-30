//go:build !windows

package guard

import (
	"path/filepath"
	"syscall"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
)

// TestAPipeIsNoSet opens a pipe nobody writes to in place of a saved set. Reading it would
// wait for ever, so the window refuses it and goes on. The file beside it is the canary.
func TestAPipeIsNoSet(t *testing.T) {
	pipe := filepath.Join(t.TempDir(), "pipe.yaml")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Skipf("this disk makes no pipes: %v", err)
	}
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.opens(pipe)
	w.sees(words.NotOpened("pipe.yaml"), true)
	w.does(w.Press(words.NotOpenedClose))
	w.has("a pipe", "1 x TXT, 1 MB")

	w.opens(aRecipeIn(t, "sound.yaml", []byte(aSetOfTwo)))
	w.has("a file", "2 x TXT, 9 B each", "1 x PDF, 5 KB")
}
