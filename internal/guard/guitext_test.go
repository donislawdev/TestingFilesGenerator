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
	`" "`:       "the space a line is cut at so it fits the window, and the one that says a name holds more than one word",
	`"files"`:   "the key the list of a run's files is remembered under, never shown",
	`"tfg-gui"`: "recorded in the manifest as the command that ran, a contract value",
	`"github.com/donislawdev/TestingFilesGenerator/internal/gui/font"`: "an import path, spelled the way go list spells it, which the font package " +
		"announces itself to the licence registry under - a key, not a sentence",
	`"--catalogue"`: "a flag on the launch line, which is English by D9 like every flag the command line takes, " +
		"and is never translated or shown",
	`"--catalog"`:    "the same flag in its other spelling",
	`"="`:            "what stands before the value of a choice so that none is empty, never shown",
	`"settings"`:     "the name of a drawing, never shown",
	`"file"`:         "the scheme of a local address, and the key a place in a list is remembered under",
	`"."`:            "the mark a sentence ends with and the one an ending of a file starts with",
	`". "`:           "what stands between the title of a message and its text where both are read out",
	`"kernel32.dll"`: "a Windows library this program loads, a file name and not a word",
	`"user32.dll"`:   "a Windows library this program loads for the dialog it shows when it has no window, a file name and not a word",
	`"ole32.dll"`:    "a Windows library this program loads for the file chooser of File Explorer, a file name and not a word",
	`"shell32.dll"`:  "a Windows library this program loads for the folder a file chooser opens in, a file name and not a word",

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
	`"org.freedesktop.portal.FileChooser.SaveFile"`: chooserBusName,
	`"org.freedesktop.portal.Request"`:              chooserBusName,
	`"Response"`:                                    chooserBusName,
	`"org.freedesktop.portal.Request.Response"`:     chooserBusName,
	`"org.freedesktop.portal.Request.Close"`:        chooserBusName,
	`"version"`:                                     chooserOption,
	`"current_name"`:                                chooserOption,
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
	`"\x00"`:        "the zero that ends a path handed to or from the system, a byte and not a word",
	`";"`:           "what Windows puts between the patterns of one kind of file, a separator and not a word",
	`" ("`:          chooserBrackets,
	`")"`:           chooserBrackets,
	`"*"`:           chooserPattern,
	`"*.*"`:         chooserPattern,
	`"*."`:          chooserPattern,
	`"*?."`:         chooserPattern,
	`"*.yaml"`:      chooserPattern,
	`"MessageBoxW"`: "the Win32 entry point that shows a system dialog, looked up by name, an identifier and not a word",
	`"darwin"`:      "a name of a system, asked of the build this is",
	`"true"`:        "the value a switch that is on keeps, never shown",
	`"\n"`:          "what joins the lines of the status area, not a word",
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
			// other way of doing this: a real word typed there is still caught.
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
