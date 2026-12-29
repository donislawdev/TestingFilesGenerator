package host

import (
	"context"
	"os"
	"path/filepath"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
)

// askTheSystem asks the portal of the desktop. The question stands until the
// person answers it: there is nothing in the window that would stop it.
func askTheSystem(q chooser.Question) chooser.Answer { return chooser.Ask(context.Background(), q) }

// needs is what a window asks of this system.
const needs = words.NeedsOnLinux

// noDesktop says that there is nowhere to show a window, as over ssh or in a
// container. GTK would end the program by itself then, with a warning of its own
// and not a word about what to do. A desktop on Wayland may be there without its
// name in the environment, under the name everybody uses - but a name that is set
// and empty is taken at its word, and leads nowhere.
func noDesktop() bool {
	for _, name := range []string{"DISPLAY", "WAYLAND_DISPLAY", "WAYLAND_SOCKET"} {
		if os.Getenv(name) != "" {
			return false
		}
	}
	run := os.Getenv("XDG_RUNTIME_DIR")
	if _, named := os.LookupEnv("WAYLAND_DISPLAY"); named || run == "" {
		return true
	}
	//nolint:gosec // the folder is the one the session of this person names, and it
	// is only asked whether a fixed name is there - nothing is opened or read.
	_, err := os.Stat(filepath.Join(run, "wayland-0"))
	return err != nil
}
