package guard

import (
	"go/ast"
	"go/parser"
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
	aPicture        = "a picture of the kit"
	aTheme          = "the id of a theme, kept in the settings"
)

// alsoAWord says that a name would read as English on a button, as "stop" and "preview"
// do. Such a name is excused where a name goes, and nowhere else. The pieces that names
// are put together from, such as "card-", would be seen at once.
func alsoAWord(why, literal string) bool {
	name := strings.Trim(literal, `"`)
	return (why == partOfTheWindow || why == aPicture || why == aTheme) && strings.Trim(name, "-") == name
}

// namedBy are the fields that hold such a name, and takesAName the calls that are given
// one, with its place among what they are given.
var (
	namedBy    = map[string]bool{"Name": true, "Icon": true, "ID": true, "Symbol": true}
	takesAName = map[string]int{"Nothing": 0, "PictureButton": 0, "glyph": 0, "icon": 2, "scroller": 0, "ThemeNamed": 0}
)

// standsAsAName says that a string is where a name goes. above is what it stands in,
// the nearest last. A string that is kept under a name of its own, or compared with
// something, is judged where that is used.
func standsAsAName(above []ast.Node, n ast.Node) bool {
	for i := len(above) - 1; i >= 0; i-- {
		switch up := above[i].(type) {
		case *ast.BinaryExpr, *ast.ParenExpr:
			n = up
			continue
		case *ast.KeyValueExpr:
			key, named := up.Key.(*ast.Ident)
			return up.Key == n || !named || namedBy[key.Name]
		case *ast.CallExpr:
			at, takes := takesAName[calledName(up)]
			return takes && at < len(up.Args) && up.Args[at] == n
		}
		return true
	}
	return true
}

// TestANameOfAPartIsNoWordOnAButton plants the same short words where a name goes and
// where a person reads them.
func TestANameOfAPartIsNoWordOnAButton(t *testing.T) {
	names := notWordsOfTheWindow(t)
	for src, refused := range map[string]int{
		`kit.Button(kit.Press{Name: "stop", Do: f})`:                 0,
		`kit.Button(kit.Press{Name: "stop", Word: "stop", Do: f})`:   1,
		`kit.Button(kit.Press{Word: "preview", Tip: "delete"})`:      2,
		`kit.Button(kit.Press{Word: ("stop" + more)})`:               1,
		`kit.PictureButton("delete", kit.Press{Word: words.Remove})`: 0,
		`kit.Nothing("history", "history", "history")`:               2,
		`kit.Hint("search")`:                             1,
		`kit.Rail{Icon: "history", Name: words.Results}`: 0,
	} {
		parsed, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatal(err)
		}
		got := 0
		ast.PreorderStack(parsed, nil, func(n ast.Node, above []ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && !(alsoAWord(names[lit.Value], lit.Value) && standsAsAName(above, lit)) {
				got++
			}
			return true
		})
		if got != refused {
			t.Errorf("%d word(s) are refused where %d can be read: %s", got, refused, src)
		}
	}
}

var windowNames = map[string]string{
	`"at-"`:          partOfTheWindow,
	`"help-"`:        partOfTheWindow,
	`"::"`:           partOfTheWindow,
	`"card-"`:        partOfTheWindow,
	`"group-"`:       partOfTheWindow,
	`"scroll-"`:      partOfTheWindow,
	`"slot-"`:        partOfTheWindow,
	`"place-"`:       partOfTheWindow,
	`"link-"`:        partOfTheWindow,
	`"collapse"`:     partOfTheWindow,
	`"look-"`:        partOfTheWindow,
	`"copy "`:        partOfTheWindow,
	`"show "`:        partOfTheWindow,
	`"close "`:       partOfTheWindow,
	`"settings"`:     partOfTheWindow,
	`"-beside"`:      partOfTheWindow,
	`"-problem"`:     partOfTheWindow,
	`"-in"`:          partOfTheWindow,
	`"-no"`:          partOfTheWindow,
	`"-yes"`:         partOfTheWindow,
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
	`"topics"`:       partOfTheWindow,
	`"all-topics"`:   partOfTheWindow,
	`"built"`:        partOfTheWindow,
	`"make"`:         partOfTheWindow,
	`"stop"`:         partOfTheWindow,
	`"preview"`:      partOfTheWindow,
	`"presets"`:      partOfTheWindow,
	`"preset"`:       partOfTheWindow,
	`"tools"`:        partOfTheWindow,
	`"tool"`:         partOfTheWindow,
	`"about-tool"`:   partOfTheWindow,
	`"answer"`:       partOfTheWindow,
	`"answer-notes"`: partOfTheWindow,
	`"answer-side"`:  partOfTheWindow,
	`"choose-file-"`: partOfTheWindow,
	`"you-will-get"`: partOfTheWindow,
	`"system"`:       "what the choice of a theme that follows the system is kept as, never shown",

	`"choose-folder-"`: partOfTheWindow,

	`"icons/"`:                           partOfAPicture,
	`"formats/"`:                         partOfAPicture,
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
	`"the system did not open its file manager (%#x)"`: forTheRepairer,
	`"the clipboard did not take the text"`:            forTheRepairer,
	`"cancelled by user"`:                              "how the library says that a person closed its chooser, looked for and never shown",
	`"panic error: "`:                                  "how the library begins the report of a fault, taken out before a person reads the cause",
	`"SHOpenFolderAndSelectItems"`:                     aCallOfWindows,
	`"Contents"`:                                       "the folder every program of a Mac has inside, a name on the disk and not a word",
	`"Info.plist"`:                                     "the file every program of a Mac has inside, a name on the disk and not a word",
	`"SetDefaultDllDirectories"`:                       "the Windows entry point that says where libraries are looked for, an identifier and not a word",
	`"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"`: "an import path the kit announces itself to the licence registry under",
}

// aKey is how a key or a set of keys is written for the library, and an ending is that of
// a file or a folder.
var aKey = regexp.MustCompile(`^(Ctrl\+(Shift\+)?([A-Z0-9=-]|Plus|Enter)|Esc|Escape|[.][a-z]+)$`)

// notWordsOfTheWindow are the names above with what the program answers itself.
func notWordsOfTheWindow(t *testing.T) map[string]string {
	t.Helper()
	names := maps.Clone(windowNames)
	// A picture is named by its file. One of a format is an icon with its folder before
	// it, and a symbol on a sheet without.
	for _, folder := range []string{"", "formats/"} {
		pictures, err := filepath.Glob(filepath.Join(repoRoot(t), "internal", "gui", "kit", "icons", folder, "*.svg"))
		if err != nil || len(pictures) < 10 {
			t.Fatalf("only %d picture(s) of the kit were found in icons/%s: %v", len(pictures), folder, err)
		}
		for _, path := range pictures {
			name := strings.TrimSuffix(filepath.Base(path), ".svg")
			names[strconv.Quote(name)], names[strconv.Quote(folder+name)] = aPicture, aPicture
		}
	}
	for _, theme := range kit.Themes() {
		names[strconv.Quote(theme.ID)] = aTheme
	}
	return names
}

// saysNothing are the folders whose strings reach nobody who uses the window.
func saysNothing(path string) bool {
	path = filepath.ToSlash(path)
	return strings.Contains(path, "/gui/text/") || // where the words live
		strings.HasSuffix(path, "/gui/kit/pieces.go") || // the parts of the window, for whoever builds it
		strings.HasSuffix(path, "/gui/kit/inks.go") || // names of colours for a guard that measures their contrast
		strings.Contains(path, "/gui/hand/") // presses the window for guards and probes, in no binary
}
