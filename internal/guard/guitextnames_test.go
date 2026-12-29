package guard

import (
	"maps"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// The strings of the window that is drawn since 2026-12-28 which are no words.
// guitext_test.go says why such a list exists and what it is argued down to.
//
// What can be read from the program is read from it: the pictures are the files of
// the kit, and the themes are asked by their ids. The rest stands here by name.

const (
	partOfTheWindow = "what a part of the window is kept under from one drawing to the next, never shown"
	forTheRepairer  = "written to the standard error for whoever repairs it, while the window says it in words of its own"
	aCallOfWindows  = "a call of the Windows shell, asked for by its name and never shown"
	whereTheDesktop = "where a program on Linux finds the desktop it is shown on, a name of the environment and not a word"
	partOfAPicture  = "how a picture of the kit is found and read, a syntax and not a word"
)

var windowNames = map[string]string{
	`"at-"`:          partOfTheWindow,
	`"card-"`:        partOfTheWindow,
	`"group-"`:       partOfTheWindow,
	`"scroll-"`:      partOfTheWindow,
	`"slot-"`:        partOfTheWindow,
	`"place-"`:       partOfTheWindow,
	`"-beside"`:      partOfTheWindow,
	`"-problem"`:     partOfTheWindow,
	`"-in"`:          partOfTheWindow,
	`"-no"`:          partOfTheWindow,
	`"@"`:            "how the library starts the names it keeps for itself, never shown",
	`"root"`:         partOfTheWindow,
	`"top"`:          partOfTheWindow,
	`"hold"`:         partOfTheWindow,
	`"ask"`:          partOfTheWindow,
	`"foot"`:         partOfTheWindow,
	`"set"`:          partOfTheWindow,
	`"form"`:         partOfTheWindow,
	`"parts"`:        partOfTheWindow,
	`"whole"`:        partOfTheWindow,
	`"make"`:         partOfTheWindow,
	`"stop"`:         partOfTheWindow,
	`"preview"`:      partOfTheWindow,
	`"you-will-get"`: partOfTheWindow,
	`"system"`:       "what the choice of a theme that follows the system is kept as, never shown",

	`"icons/"`:                           partOfAPicture,
	`".svg"`:                             partOfAPicture,
	"`fill=\"none\"`":                    partOfAPicture,
	"`<path[^>]*? d=\"([^\"]+)\"[^>]*>`": partOfAPicture,
	"`viewBox=\"0 0 (\\d+) `":            partOfAPicture,

	`"..."`:                     "what stands where a text had to be cut, a shape rather than a word",
	"\"`\"":                     "the mark the registers put around what is typed, taken out before a person reads the sentence",
	`"$"`:                       "how a variable of the environment starts in a path, looked for and never shown",
	`"false"`:                   "the other end of a switch as the engine reads it, a value and not a word",
	`"com.donislawdev.tfg-gui"`: "the id the system knows this program by",
	`"tfg-gui: %v\n"`: "what a terminal hears when no window could be opened, English as everything a " +
		"terminal hears from this project",
	`"DISPLAY"`:            whereTheDesktop,
	`"WAYLAND_DISPLAY"`:    whereTheDesktop,
	`"WAYLAND_SOCKET"`:     whereTheDesktop,
	`"wayland-0"`:          whereTheDesktop,
	`"SHParseDisplayName"`: aCallOfWindows,
	`"ShellExecuteExW"`:    aCallOfWindows,
	`"explore"`:            aCallOfWindows,
	`"the system did not open its file manager (%#x)"`:                forTheRepairer,
	`"the clipboard did not take the text"`:                           forTheRepairer,
	`"panic error: "`:                                                 "how the library begins the report of a fault, taken out before a person reads the cause",
	`"SHOpenFolderAndSelectItems"`:                                    aCallOfWindows,
	`"SetDefaultDllDirectories"`:                                      "the Windows entry point that says where libraries are looked for, an identifier and not a word",
	`"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"`: "an import path the kit announces itself to the licence registry under",
}

// aKey is how a key or a set of keys is written for the library.
var aKey = regexp.MustCompile(`^(Ctrl\+(Shift\+)?([A-Z0-9=-]|Plus|Enter)|Esc|Escape)$`)

// notWordsOfTheWindow are the names above with what the program answers itself.
func notWordsOfTheWindow(t *testing.T) map[string]string {
	t.Helper()
	names := maps.Clone(windowNames)
	pictures, err := filepath.Glob(filepath.Join(repoRoot(t), "internal", "gui", "kit", "icons", "*.svg"))
	if err != nil || len(pictures) < 10 {
		t.Fatalf("only %d picture(s) of the kit were found: %v", len(pictures), err)
	}
	for _, path := range pictures {
		names[strconv.Quote(strings.TrimSuffix(filepath.Base(path), ".svg"))] = "a picture of the kit"
	}
	for _, theme := range kit.Themes() {
		names[strconv.Quote(theme.ID)] = "the id of a theme, kept in the settings"
	}
	return names
}

// saysNothing are the folders whose strings reach nobody who uses the window.
func saysNothing(path string) bool {
	path = filepath.ToSlash(path)
	return strings.Contains(path, "/gui/text/") || // where the words live
		strings.Contains(path, "/gui/catalogue/") || // the parts of the window, for whoever builds it
		strings.HasSuffix(path, "/gui/kit/pieces.go") || // the same for the kit
		strings.HasSuffix(path, "/gui/kit/inks.go") || // names of colours for a guard that measures their contrast
		strings.Contains(path, "/gui/hand/") // presses the window for guards and probes, in no binary
}
