package guard

import (
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// The switch beside the output directory on the three work screens: a run into
// a directory holding an earlier one is added beside it under a number, or
// refused when the switch is off (docs/RUN-FOLDERS-2026-11-14.md).

// A note a run leaves about itself stands in the window as a line of its own,
// so it opens with a capital - unless it opens with a name, which is shown as
// it is spelt (text.Line).
func TestARunNoteOpensWithACapitalUnlessItOpensWithAName(t *testing.T) {
	word := text.Line(core.Says("guard.NoteOfOurs", "the folder holds %d runs", core.A("Count", 2)))
	if !strings.HasPrefix(word, "The folder") {
		t.Errorf("a note opening with a word of ours stands as %q, with a small letter at the start of a line", word)
	}
	name := text.Line(core.Says("guard.NoteOnAName", "%s was written past the memory setting", core.A("Name", "files_0001.txt")))
	if !strings.HasPrefix(name, "files_0001.txt") {
		t.Errorf("a note opening with a file name stands as %q - the name is no longer the file's", name)
	}
}
