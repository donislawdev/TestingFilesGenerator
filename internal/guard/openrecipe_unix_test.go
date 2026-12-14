//go:build !windows

package guard

import (
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// TestOpenRecipeNeverWaitsOnAPipe answers Open recipe with a named pipe
// nobody writes to. Opening one for reading waits until something writes to
// it, which may be never, and the button stays off while the file is read -
// so the screen has to turn it away without waiting, say so, and give the
// button back. An open that waits hangs here until the deadline and says so.
// The command line reads a pipe on purpose and is not asked this.
func TestOpenRecipeNeverWaitsOnAPipe(t *testing.T) {
	pipe := filepath.Join(t.TempDir(), "recipe.yaml")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Fatalf("making a pipe to pick: %v", err)
	}
	host := newFakeHost(t)
	screen := window.NewRecipe(host)
	body := screen.Object()
	setBox(t, screen.Fields(), recipe.TargetAddress(1, recipe.KeyID), "kept")

	host.pickedRecipe = pipe
	pressNamed(t, body, text.ButtonOpenRecipe())
	answered := make(chan struct{})
	go func() {
		join(host)
		close(answered)
	}()
	select {
	case <-answered:
	case <-time.After(10 * time.Second):
		t.Fatal("a pipe was picked and the screen is still reading it after ten seconds - it opened the pipe")
	}

	if said := textIn(body); !strings.Contains(said, text.RecipeNotOpened("recipe.yaml")) {
		t.Errorf("a pipe was picked and the screen does not say it was not opened. It says: %s", said)
	}
	if b := buttonNamed(body, text.ButtonOpenRecipe()); b == nil || b.Disabled() {
		t.Error("Open recipe is not offered again after the pipe was turned away")
	}
	if ids := batchIDs(t, screen); !slices.Equal(ids, []string{"kept"}) {
		t.Errorf("the screen holds the batches %q after a pipe that was not opened", ids)
	}
}
