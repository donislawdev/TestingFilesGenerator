package guard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// The window says everything it says from one package, and this is what keeps
// it that way.
//
// D9 gives the window translations and keeps the command line English forever,
// so the window is the one surface here that will ever have a second language.
// Until 2026-08-10 every label, hint and message was a literal spread across
// six files and nobody could say how many there were - measured then: about
// forty, among a hundred and fifty other literals that are keys and format ids
// and never reach a person.
//
// A rule in prose would not have held. This project has the receipts: the
// palette in docs/UX.md section 8 was measured before the window existed
// precisely so that wiring it would be free, and three screens later it is
// still not wired (O70). The difference between that and this is a test.
//
// What it does NOT claim. It is not i18n, and passing it does not mean the
// window can be translated - there is no catalogue and no lookup. It means the
// inventory is in one place and stays there, so the day a catalogue arrives it
// goes underneath one package instead of being chased through six.

// notWords are the string literals this window may hand to a call, each with
// the reason it is not something a person reads as prose.
//
// The rule is the other way round as of 2026-08-13, and the inversion is the
// whole point. It used to be a list of CARRIERS - the calls that put words on
// screen - which is open ended by nature: a new way to show text is invisible
// to the guard until somebody remembers to add it. That happened three times in
// one day on 2026-08-11, and again on 2026-08-12 with Section, Title and
// Screen, which meant every section heading and every screen heading had never
// been looked at. O80, and the same shape as the field registry: an audit that
// walks a list somebody wrote cannot find what they left out of it.
//
// Now every literal handed to any call is suspect and these are the exceptions.
// The list can only be argued down, never grown by forgetting - a new one has
// to be written here with its reason, in front of somebody.
//
// Two things fell out of the inversion immediately and both were real: the
// window passed "how many" and "seed" into its own refusal about a number that
// is not a number, so two sentences a person reads were built outside the text
// package and no carrier list would ever have named them.
var notWords = map[string]string{
	`"10mb"`: "the size a fresh screen starts at, a value rather than prose",
	`"1"`:    "how many files a fresh screen starts at",
	`"-"`: "the hyphen a size range is written with (1kb-8kb), searched for in a box so a range is not " +
		"offered a single size in its place - a character of the syntax, never shown",
	`" "`: "the space two lines of one paragraph of the licence are joined with, so the notice wraps to the " +
		"window - the words are the notice's own, from version.LicenceNotice",
	`"0"`: "the seed a fresh screen starts at",
	`"\t"`: "what stands between two cells of a table on the clipboard, which a spreadsheet reads as two " +
		"columns - a character of that format, not a word",
	`"[]"`: "an empty list as the recipe file spells it (contains: []), quoted back as the value the screen cannot " +
		"show - the file's own syntax, the same in every language",
	`"files"`:             "the group name a fresh screen starts at, and a recipe value",
	`"tfg-gui"`:           "recorded in the manifest as the command that ran, a contract value",
	`"chickpea.png"`:      "the name the toolkit files the icon resource under, never shown",
	`"heart.svg"`:         "the name the toolkit files the heart resource under, never shown",
	`"Inter-Regular.ttf"`: "the name the painter files the regular face under, the key of its cache of shaped faces, never shown",
	`"Inter-Bold.ttf"`:    "the name the painter files the bold face under, never shown",
	`"github.com/donislawdev/TestingFilesGenerator/internal/gui/font"`: "an import path, spelled the way go list spells it, which the font package " +
		"announces itself to the licence registry under - a key, not a sentence",
	`"--catalogue"`: "a flag on the launch line, which is English by D9 like every flag the command line takes, " +
		"and is never translated or shown",
	`"--catalog"`: "the same flag in its other spelling",
	`"--software-gl"`: "a flag on the launch line, English by D9 like every flag, never translated or shown - " +
		"and the one the window passes to itself when it starts again with the software renderer",
	`"opengl"`:             "the folder beside the program that holds the software renderer, a directory name and not a word",
	`"libgallium_wgl.dll"`: "the software renderer's file, loaded by absolute path, a file name and not a word",
	`"opengl32.dll"`:       "the software renderer's loader, loaded by absolute path, a file name and not a word",
	`"GALLIUM_DRIVER"`:     "the environment variable the software renderer reads to pick its driver, a name and not a word",
	`"llvmpipe"`:           "the driver named in that variable, an identifier the renderer knows and not a word",
	`"="`:                  "what joins a variable to its value in an environment handed to a process, not a word",
	`": "`:                 "what joins a file name to what the system said about it, in an error nobody reads as prose",
	`"GetSystemDirectoryW"`: "the Windows entry point that says where the system keeps its own " +
		"libraries, asked for by name because that is how the loader takes it",
	`"preset"`:            "the key the preset field is registered under, not a label",
	`"start_from_preset"`: "the key the batch screen's switch to build on a preset is registered under, not a label",
	`"configuration"`:     "the key a folding section is remembered under across a rebuild, never shown - see window/sections.go",
	`"output"`:            "the key a folding section is remembered under across a rebuild, never shown",
	`"settings"`:          "the key a folding section is remembered under across a rebuild, never shown",
	`"base"`:              "the key a folding section is remembered under across a rebuild, never shown",
	`"outputDirectory"`: "the name the window files the last output directory under, never shown. " +
		"Translating a storage key would lose what was kept the day somebody changed language",
	`"windowWidth"`:  "the name the window files its width under, never shown",
	`"windowHeight"`: "the name the window files its height under, never shown",
	`"language"`: "the name the window files the chosen language under, never shown. " +
		"Translating it would lose the choice the day somebody changed language",
	`"memory"`: "the name the window files the chosen memory setting under, never shown. " +
		"Translating it would lose the choice the day somebody changed language",
	`"numberIfTaken"`: "the name the window files the switch beside the output directory under, never shown. " +
		"Translating it would lose the choice the day somebody changed language",
	`"number-if-taken"`: "the key the switch beside the output directory is registered under among a screen's fields, never shown - " +
		"spelt as the command line's flag for the same answer (window/destination.go)",
	`"--pseudo-language"`: "a flag on the launch line for whoever builds the window, English by D9 like every flag, never translated or shown",
	// What each screen IS, as opposed to the word on its tab - see parts.Tab.
	// They carry the output directory and the keyboard between screens, so a
	// translation that renamed one would split a screen from its own state.
	`"generate"`:          "what the single batch screen is, the key it is known by between screens, never shown",
	`"presets"`:           "what the presets screen is, the key it is known by between screens, never shown",
	`"recipe"`:            "what the several batches screen is, the key it is known by between screens, never shown",
	`"tools"`:             "what the tools screen is, the key it is known by between screens, never shown",
	`"tool"`:              "the key the box choosing a tool and its section are known by, never shown",
	`"tool-input"`:        "the key the section of what a tool works on is remembered under, never shown",
	`"tool-result"`:       "the key the section of a tool's result is remembered under, never shown",
	`"assistants-read"`:   "the key of the box that lets assistants plan and read, where a refusal of it goes, never shown",
	`"assistants-act"`:    "the key of the box that lets assistants make files, never shown",
	`"assistants-folder"`: "the key of the list of folders open to assistants, where a refused folder is refused, never shown",
	`"preferences"`:       "what the preferences screen is, the key it is known by between screens, never shown",
	`"about"`:             "what the about screen is, the key it is known by between screens, never shown",
	`"closing"`:           "what the keyboard acts on while the window waits to close - no screen, so no key does anything - never shown",
	`"file"`:              "the scheme of a local address, which is a protocol name rather than prose",
	`"."`:                 "the working directory, when the system will not say which one it is",
	`"tfg-out"`: "the folder the window offers to write into. A directory name rather than " +
		"prose, and translating it would move where somebody's files land",
	`". "`:           "what joins two sentences the declaration already carries",
	`"png"`:          "a format id in a comment example rather than a label",
	`"uxtheme.dll"`:  "a Windows library this program loads, a file name and not a word",
	`"kernel32.dll"`: "a Windows library this program loads, a file name and not a word",
	`"dwmapi.dll"`:   "a Windows library this program loads for the dark title bar, a file name and not a word",
	`"DwmSetWindowAttribute"`: "the Win32 entry point that asks for the dark title bar, looked up by name, " +
		"an identifier and not a word",
	`"DwmGetWindowAttribute"`: "the Win32 entry point that reads the title bar back, looked up by name, " +
		"an identifier and not a word",
	`"user32.dll"`:  "a Windows library this program loads for the dialog it shows when it has no window, a file name and not a word",
	`"ole32.dll"`:   "a Windows library this program loads for the file chooser of File Explorer, a file name and not a word",
	`"shell32.dll"`: "a Windows library this program loads for the folder a file chooser opens in, a file name and not a word",

	// The file chooser of each system (internal/gui/chooser, O76), asked by
	// the system's own names. Every word a chooser shows arrives in the
	// question, from the text package.
	`"CoInitializeEx"`:                              chooserEntryPoint,
	`"CoUninitialize"`:                              chooserEntryPoint,
	`"CoCreateInstance"`:                            chooserEntryPoint,
	`"CoTaskMemFree"`:                               chooserEntryPoint,
	`"SHCreateItemFromParsingName"`:                 chooserEntryPoint,
	`"org.freedesktop.portal.Desktop"`:              chooserBusName,
	`"/org/freedesktop/portal/desktop"`:             chooserBusName,
	`"org.freedesktop.DBus.Properties.Get"`:         chooserBusName,
	`"org.freedesktop.portal.FileChooser"`:          chooserBusName,
	`"org.freedesktop.portal.FileChooser.OpenFile"`: chooserBusName,
	`"org.freedesktop.portal.Request"`:              chooserBusName,
	`"Response"`:                                    chooserBusName,
	`"org.freedesktop.portal.Request.Response"`:     chooserBusName,
	`"org.freedesktop.portal.Request.Close"`:        chooserBusName,
	`"version"`:                                     chooserOption,
	`"modal"`:                                       chooserOption,
	`"current_folder"`:                              chooserOption,
	`"directory"`:                                   chooserOption,
	`"filters"`:                                     chooserOption,
	`"current_filter"`:                              chooserOption,
	`"uris"`:                                        chooserOption,
	`"x11:"`: "how the portal is told which window its chooser stands over, the start of a window's " +
		"handle and not a word",
	`"localhost"`: "the one host a file address from the portal may name and still be a file on this " +
		"computer, a host name and not a word",
	`"DBUS_SESSION_BUS_ADDRESS"`: chooserBusAddress,
	`"autolaunch:"`:              chooserBusAddress,
	`"unix:"`:                    chooserBusAddress,
	`"unix:path="`:               chooserBusAddress,
	`"XDG_RUNTIME_DIR"`:          chooserBusAddress,
	`"/run/user/"`:               chooserBusAddress,
	`"bus"`:                      chooserBusAddress,
	`", "`: "what stands between the patterns of a kind of file in the brackets a Windows file chooser " +
		"shows after its name, a separator and not a word",
	`"\x00"`:           "the zero that ends a path handed to or from the system, a byte and not a word",
	`";"`:              "what Windows puts between the patterns of one kind of file, a separator and not a word",
	`" ("`:             chooserBrackets,
	`")"`:              chooserBrackets,
	`"*"`:              chooserPattern,
	`"*.*"`:            chooserPattern,
	`"*."`:             chooserPattern,
	`"*?."`:            chooserPattern,
	`"*.yaml"`:         chooserPattern,
	`"*.yml"`:          chooserPattern,
	`"GetProcAddress"`: "the Win32 entry point looked up by name, an identifier and not a word",
	`"MessageBoxW"`:    "the Win32 entry point that shows a system dialog, looked up by name, an identifier and not a word",
	`"SystemParametersInfoW"`: "the Win32 entry point that says how far a notch of the wheel scrolls, looked up by name, " +
		"an identifier and not a word",
	`"Cause:"`: "the word the toolkit's logger puts in front of the error it was handed, read as an anchor " +
		"to find the toolkit's own sentence and never shown - see CauseFrom in opening.go",
	`"windows"`:       "a system name asked of the compiler",
	`"linux"`:         "a system name asked of the compiler",
	`"darwin"`:        "a system name asked of the compiler",
	`"GOOS="`:         "an environment variable handed to the compiler",
	`"CGO_ENABLED=1"`: "an environment variable handed to the compiler",
	`"true"`:          "compared against a declared default, never shown",
	`"\n"`:            "what joins the lines of the status area, not a word",
	`"\n\n"`:          "the blank line between two refusals the form could not place, not a word",
	`"Ag"`:            "a sample measured to find how tall a row must be - an ascender and a descender, never drawn",
	`"%s: %w"`:        "how one error is wrapped around another, both already worded",
	`"•"`:             "the marker in front of a list item, a shape rather than a word",
	`"panel"`:         "our name for a colour, in the palette the toolkit asks by name",
	`"label"`:         "our name for the ink of a field's name, a colour the palette holds",
	`"tipshade"`:      "our name for the shade under an explanation, a colour the palette holds",
	`"held"`:          "our name for the ink of a choice that cannot be made yet, a colour the palette holds",
	`"literal"`:       "our name for the ink of a value to type inside an explanation, a colour the palette holds",
	`"lift"`:          "our name for what the pointer does to the filled button, a colour the palette holds",
	`"shade"`:         "our name for what a press does to the filled button, a colour the palette holds",
	`"fyneDo"`:        "a migration flag the toolkit reads, never shown",
	// The application's own name and id are its identity rather than prose.
	// An application is not renamed in another language, and the desktop uses
	// both to decide which running program this is. What a person READS in the
	// title bar is text.WindowTitle, which is built from this plus the version.
	`"dev.donislaw.tfg"`:        "the id the desktop knows this program by",
	`"Testing Files Generator"`: "the name the desktop knows this program by",
}

// The reasons the names of the system's file choosers share in notWords.
const (
	chooserEntryPoint = "a Win32 entry point the file chooser of File Explorer is made through, looked up by " +
		"name, an identifier and not a word"
	chooserBusName = "a D-Bus name of the file chooser portal, the address of the question on the bus and " +
		"not a word"
	chooserOption = "the key of an option the file chooser portal is asked with, a name its specification " +
		"fixes and not a word"
	chooserBrackets = "the brackets a Windows file chooser shows the patterns of a kind of file in, after " +
		"its name, as every program's chooser does. Punctuation around patterns, not a word"
	chooserPattern    = "a pattern of file names a system's file chooser matches, not a word"
	chooserBusAddress = "a part of the address of the session bus the file chooser portal is reached on, " +
		"from the specification of D-Bus and of the user's runtime folder, and not a word"
)

// literalArgs and literalsIn are gone as of 2026-08-13. They read the arguments
// of a call, which was the whole of what this guard could see, and a sentence
// assigned to a struct field is not an argument to anything - the mutation
// runner said so by reporting this guard green on exactly that. What replaced
// them is every string in the file, which needs no helper.
//
// The empty string is still allowed and is not an oversight: a box is built
// empty and filled later, and an error area is cleared by setting it to
// nothing. Neither is a word anybody reads.

func TestTheWindowSaysNothingItDoesNotSayFromTheTextPackage(t *testing.T) {
	root := repoRoot(t)
	gui := filepath.Join(root, "internal", "gui")
	names := notWordsOfTheWindow(t)

	checked, files := 0, 0
	// The import paths of the file being read, which are strings and are not
	// words. Collected per file, just before the walk that uses them.
	skip := map[interface{}]bool{}
	err := filepath.WalkDir(gui, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		// The one package allowed to hold the words is the one whose whole
		// purpose is holding them. And the catalogues of parts, whose captions are
		// English for whoever builds the window and reach nobody else: each opens
		// with --catalogue and is on no tab. Decision of the owner, 2026-09-15.
		if saysNothing(path) {
			return nil
		}
		files++

		fset := token.NewFileSet()
		parsed, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			t.Errorf("parsing %s: %v", path, perr)
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		// Every string in the file rather than every argument of a call, which
		// is a widening made on 2026-08-13 because the mutation runner reported
		// this guard green on a literal. A sentence assigned to a struct field
		// - which is how this window carries a refusal it worded itself - is
		// not an argument to anything, so reading arguments could never see it.
		//
		// The import block is skipped because those are paths, and a path is
		// the one string in a Go file that is never read by anybody.
		for _, imported := range parsed.Imports {
			skip[imported.Path] = true
		}
		ast.PreorderStack(parsed, nil, func(n ast.Node, above []ast.Node) bool {
			lit, isLit := n.(*ast.BasicLit)
			if !isLit || lit.Kind != token.STRING || skip[lit] {
				return true
			}
			checked++
			if _, excused := notWords[lit.Value]; excused || lit.Value == `""` {
				return true
			}
			if why, excused := names[lit.Value]; excused && (!alsoAWord(why, lit.Value) || standsAsAName(above, lit)) {
				return true
			}
			if aKey.MatchString(strings.Trim(lit.Value, `"`)) {
				return true
			}
			// A registered format id is a contract key rather than a word.
			//
			// A rule instead of twenty entries in the list above, added
			// 2026-08-20 with the table that sorts every format into a kind of
			// file for the menu. The ids are the same strings a recipe writes
			// and "tfg formats" prints - untouchable rule 10 - so translating
			// one would break somebody's recipe rather than help them read the
			// screen.
			//
			// Narrower than excusing the file it appears in, which was the
			// other way of doing this: a real word typed into that table is
			// still caught, and the ids in it are already compared against the
			// registry by TestEveryRegisteredFormatHasAKind - so a wrong one is
			// caught there rather than being quietly excused here.
			if id, err := strconv.Unquote(lit.Value); err == nil {
				if _, known := format.Get(id); known == nil {
					return true
				}
			}
			t.Errorf("%s:%d holds %s where a person can read it.\n"+
				"Text somebody reads belongs in internal/gui/text, because D9 gives this surface "+
				"translations and the command line never gets them. Put it there and call it from here.\n"+
				"If it is not something anybody reads, say so in notWords with the reason.",
				rel, fset.Position(lit.Pos()).Line, lit.Value)
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", gui, err)
	}
	if files < 5 {
		t.Fatalf("only %d file(s) were read, so this guard would pass on an empty tree", files)
	}
	t.Logf("%d string(s) across %d file(s), none of them a word a person reads", checked, files)
}
