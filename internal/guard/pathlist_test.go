package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/duplicates"
)

// Several paths as one value, and the box of the window that holds them.

// awkwardPaths are lists of paths each of which has something the writing of
// paths itself uses: a space, a quote, a line break, an edge that gets trimmed.
var awkwardPaths = [][]string{
	{`C:\photos\trip 2026\IMG_1.jpg`},
	{`/home/a b/one`, `/home/a b/two`},
	{`"quoted"`},
	{`say "hi".jpg`, `say "hi" again.jpg`},
	{` leading`, `trailing `},
	{"two\nlines", "plain"},
	{`"`, `""`, `"""`},
	{`C:\`, `\\server\share\x`},
}

// pathWriting is a way to write paths as one value and to read them back.
type pathWriting struct {
	write func([]string) string
	read  func(string) []string
}

func pathsLost(w pathWriting) []string {
	var out []string
	for _, paths := range awkwardPaths {
		if got := w.read(w.write(paths)); !slices.Equal(got, paths) {
			out = append(out, fmt.Sprintf("%q came back as %q", paths, got))
		}
	}
	return out
}

// TestAPathListComesBackAsItWasWritten writes awkward paths both ways there are,
// as one value and one on a line, and reads them back. The canary is the way
// anybody would write first, joined with line breaks and nothing more.
func TestAPathListComesBackAsItWasWritten(t *testing.T) {
	plain := pathWriting{
		write: func(paths []string) string { return strings.Join(paths, "\n") },
		read:  core.ReadPathLines,
	}
	if len(pathsLost(plain)) == 0 {
		t.Fatal("paths joined with line breaks alone came back whole, so this list holds nothing awkward")
	}
	for name, w := range map[string]pathWriting{
		"one value":     {core.JoinPaths, core.SplitPaths},
		"one on a line": {core.PathLines, core.ReadPathLines},
	} {
		for _, lost := range pathsLost(w) {
			t.Errorf("%s: %s", name, lost)
		}
	}
	// What Copy as path and a terminal hand over, pasted as it is.
	pasted := "\"C:\\a b\\1.jpg\"\r\n\"C:\\a b\\2.jpg\" \"C:\\3.jpg\"\r\n"
	if got, want := core.ReadPathLines(pasted), []string{`C:\a b\1.jpg`, `C:\a b\2.jpg`, `C:\3.jpg`}; !slices.Equal(got, want) {
		t.Errorf("paths pasted from File Explorer were read as %q, not %q", got, want)
	}
}

// TestABoxOfOnePathHandsItOverAsItWasTyped types a name with quotes in it, which
// Linux and macOS allow, into a box that takes one path. Written as a list it
// would reach the tool as another file. The canary is the box of a list, which
// has to read the same text as two.
func TestABoxOfOnePathHandsItOverAsItWasTyped(t *testing.T) {
	const typed = "\"one\" \"two\""
	single, list := parts.NewEntry(), parts.NewPathList()
	single.SetText(typed)
	list.SetText(typed)
	if got := parts.PathValue(single); got != typed {
		t.Errorf("a box of one path was typed %s and hands over %s", typed, got)
	}
	if got := core.SplitPaths(parts.PathValue(list)); !slices.Equal(got, []string{"one", "two"}) {
		t.Errorf("a box of several paths was typed %s and hands over %q", typed, got)
	}
}

// FuzzPathList splits any text into paths and holds both ways of writing to
// giving them back. What a person types into the box is read as well: whatever
// comes out of it has to survive being written and read again.
func FuzzPathList(f *testing.F) {
	for _, paths := range awkwardPaths {
		f.Add(strings.Join(paths, "\x00"))
	}
	f.Add("\"half open\n and more")
	f.Fuzz(func(t *testing.T, s string) {
		paths := slices.DeleteFunc(strings.Split(s, "\x00"), func(p string) bool { return p == "" })
		for name, w := range map[string]pathWriting{
			"one value":     {core.JoinPaths, core.SplitPaths},
			"one on a line": {core.PathLines, core.ReadPathLines},
		} {
			for _, list := range [][]string{paths, w.read(s)} {
				if len(list) == 0 {
					continue
				}
				if got := w.read(w.write(list)); !slices.Equal(got, list) {
					t.Fatalf("%s: %q came back as %q", name, list, got)
				}
			}
		}
	})
}

// TestAListOfPathsGrowsUntilARunHasReadIt drops folders onto the box of
// duplicates one after another: they add up, none stands twice, and the first
// drop after a run begins a new list. The kind of thing the box does not take
// stops the whole drop.
func TestAListOfPathsGrowsUntilARunHasReadIt(t *testing.T) {
	host := newFakeHost(t)
	window.Open(host)
	screen := selectTab(t, host.content, text.TabTools())
	chooseTool(t, screen, duplicates.ID)
	box := entryUnder(t, screen, text.SettingLabel(duplicates.InputFolders))
	holds := func(how string, want ...string) {
		t.Helper()
		if got := parts.PathsIn(box); !slices.Equal(got, want) {
			t.Fatalf("%s and the box holds %q, not %q", how, got, want)
		}
	}
	one, two, three := folderOf(t, map[string]string{"a.txt": "same", "b.txt": "same"}), awkwardFolder(t), awkwardFolder(t)
	host.drop(t, one)
	holds("a folder was dropped", one)
	host.drop(t, two, one)
	holds("two more were dropped, one of them already there", one, two)
	// The canary: a box that does not grow, handed the same folders.
	fixed := parts.NewEntry()
	parts.PutPaths(fixed, []string{one})
	parts.PutPaths(fixed, []string{two, one})
	if slices.Equal(parts.PathsIn(fixed), parts.PathsIn(box)) {
		t.Fatal("a box of one path holds what the list does, so the drops above show nothing of growing")
	}

	file := filepath.Join(one, "a.txt")
	host.drop(t, three, file)
	holds("a folder and a file were dropped on a list of folders", one, two)
	if said := sayingUnder(t, screen, text.SettingLabel(duplicates.InputFolders)); said != text.DropTakesFolders("a.txt") {
		t.Errorf("a file dropped with a folder was refused with %q, which has to name the file", said)
	}

	pressNamed(t, screen, text.ButtonCopyCommand())
	join(host)
	for _, folder := range []string{one, two} {
		if !strings.Contains(host.copied, filepath.Base(folder)) {
			t.Errorf("Copy command left %s out of the line. It put:\n%s", folder, host.copied)
		}
	}

	pressNamed(t, screen, text.ButtonRunTool())
	host.waitForWork()
	holds("the run ended", one, two)
	host.drop(t, three)
	holds("a folder was dropped after the run", three)

	many := make([]string, parts.MostDropped+1)
	for i := range many {
		many[i] = three
	}
	host.drop(t, many...)
	holds("too many things were dropped at once", three)
	if said := sayingUnder(t, screen, text.SettingLabel(duplicates.InputFolders)); said != text.DropTooMany(len(many), parts.MostDropped) {
		t.Errorf("%d things dropped at once were refused with %q", len(many), said)
	}
}

// TestALongTableIsShownShortAndCopiedWhole runs duplicates over more copies than
// the window draws. The table says the folder once and names from there, says how
// many rows it left out, and Copy all has every row with its whole path.
func TestALongTableIsShownShortAndCopiedWhole(t *testing.T) {
	files := map[string]string{}
	copies := parts.ResultRowsShown + 7
	for i := range copies {
		files[fmt.Sprintf("deep/%03d.txt", i)] = "the same in every one of them"
	}
	dir := folderOf(t, files)
	host := newFakeHost(t)
	window.Open(host)
	screen := selectTab(t, host.content, text.TabTools())
	runOnToolsTab(t, host, screen, duplicates.ID, map[string]string{duplicates.InputFolders: dir})

	inner := filepath.Join(dir, "deep")
	words := allText(screen)
	for _, want := range []string{
		text.ToolRowsIn(core.Shown(inner)), text.ToolMoreRows(copies - parts.ResultRowsShown),
		text.ToolColumn(duplicates.ID, "where", "Where"), "000.txt",
	} {
		if !strings.Contains(words, want) {
			t.Errorf("the window does not say %q. It says:\n%s", want, words)
		}
	}
	if strings.Contains(words, filepath.Join(inner, "000.txt")) {
		t.Error("the table writes a path whole although it said its folder over the table")
	}
	pressNamed(t, screen, text.ButtonCopyAll())
	leftOut := func(copied string) string {
		for i := range copies {
			if path := filepath.Join(inner, fmt.Sprintf("%03d.txt", i)); !strings.Contains(copied, path) {
				return path
			}
		}
		return ""
	}
	if path := leftOut(host.copied); path != "" {
		t.Fatalf("Copy all left out %s. It put:\n%s", path, host.copied)
	}
	// The canary: the rows the window draws and no others.
	shown := strings.Join(strings.Split(host.copied, "\n")[:parts.ResultRowsShown], "\n")
	if leftOut(shown) == "" {
		t.Fatal("the rows on the screen alone pass for all of them, so nothing here counts rows")
	}
	first, _, _ := strings.Cut(host.copied, "\n")
	if strings.Count(first, "\t") != 4 {
		t.Errorf("the first line on the clipboard is %q, which a spreadsheet does not put in five columns", first)
	}
	if _, err := os.Stat(filepath.Join(inner, "000.txt")); err != nil {
		t.Errorf("a file is gone after a tool that only reads: %v", err)
	}
}
