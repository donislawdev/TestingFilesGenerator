package guard

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// TestASecondRunIntoOneFolderIsSaidWholeUnderTheButtons runs into a folder
// holding an earlier run, in a window of the size the program opens at, and
// asks that what the run says - what it wrote, then that its names carry the
// number 2 - stands whole in the room kept under the buttons, with nothing
// behind a scroll. The room was the bar and a line, about two lines and a
// third of these words, and the third line stood cut through its middle
// (UX-GUI-005 in docs/UX-AUDIT-GUI-2026-12-01.md). The room does not grow
// with the message: that moved the form (TestTheFormDoesNotMoveWhenARunStarts).
//
// Asserted that the run said the sentence about the number, so a run that
// said less cannot pass by fitting.
func TestASecondRunIntoOneFolderIsSaidWholeUnderTheButtons(t *testing.T) {
	content, w, host := screenInAWindowWithHost(t, text.TabOneTarget())
	dir := t.TempDir()
	seedDirectory(t, dir)
	entryUnder(t, content, text.FieldOutputDir()).SetText(dir)
	press(t, content, text.ButtonGenerate())
	join(host)
	settle(content, w)

	_, status := runMessages(content)
	if status == nil {
		t.Fatal("this screen has no status line, so this guard read the wrong tree")
	}
	if !strings.Contains(status.Text, "The output directory already holds names this run would write") ||
		!strings.Contains(status.Text, "carries the number 2") {
		t.Fatalf("the second run did not say its names carry a number, so there is nothing to measure. It said:\n%s", status.Text)
	}
	room := scrollAround(content, status)
	if room == nil {
		t.Fatal("the status line stands in no scrolling room, so this guard read the wrong tree")
	}
	if needs, has := room.Content.MinSize().Height, room.Size().Height; needs > has {
		t.Errorf("the second run says %.0f px of words in %.0f px of room, so its last line is behind a scroll:\n%s",
			needs, has, status.Text)
	}
}

// scrollAround is the scrolling room that holds o, or nil.
func scrollAround(root, o fyne.CanvasObject) *parts.Scroll {
	var found *parts.Scroll
	walk(root, func(obj fyne.CanvasObject) {
		if scroll, ok := obj.(*parts.Scroll); ok && found == nil && holds(scroll.Content, o) {
			found = scroll
		}
	})
	return found
}
