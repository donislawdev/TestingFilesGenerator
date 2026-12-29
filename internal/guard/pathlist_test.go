package guard

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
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
