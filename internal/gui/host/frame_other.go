//go:build !windows

package host

import (
	"path/filepath"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

func titleBar(*kit.Theme) application.WindowsWindow { return application.WindowsWindow{} }

func colourBar(*application.WebviewWindow, *kit.Theme) { /* the bar belongs to the system there */ }

// parent is nothing here: the panel of macOS waits on the thread that draws, and
// Wayland names a window to no other program.
func (d *desk) parent() uintptr { return 0 }

// openFolder does not go through the library's own way to the file manager on Linux: it
// waits up to three seconds for that program, on the thread of the window. macOS
// answers at once and marks the file.
func (d *desk) openFolder(path string, file bool) error {
	// The library reads $NAME in a path as a variable of the environment, so a
	// folder with that sign in its name is opened without the mark.
	if file && runtime.GOOS == "darwin" && !strings.Contains(path, "$") {
		return d.app.Env.OpenFileManager(path, true)
	}
	if file {
		path = filepath.Dir(path)
	}
	if runtime.GOOS == "darwin" {
		path = chooser.FolderToOpen(path)
	}
	return d.app.Browser.OpenFile(path)
}
