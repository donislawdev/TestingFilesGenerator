package guard

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
)

// TestChooseIsOffUntilThePickerAnswers presses Choose on Single batch with a
// picker that has not answered yet, and asks that a second press asks for no
// second picker, and that the answer turns the button back on and fills the
// box. Finding the folder to open in can take seconds on a share that is not
// there, and a second press meanwhile opened a second picker (review of #276).
//
// The second press goes through the toolkit's tap, which a switched off
// button ignores - calling the button's function directly would ask again
// whatever its state, and pass for the wrong reason.
func TestChooseIsOffUntilThePickerAnswers(t *testing.T) {
	host := newFakeHost(t)
	host.answerLater = true
	window.Open(host)
	content := selectTab(t, host.content, text.TabOneTarget())
	choose := buttonNamed(content, text.ButtonChoose())
	if choose == nil {
		t.Fatalf("there is no %q button on Single batch, so this guard read the wrong tree", text.ButtonChoose())
	}

	test.Tap(choose)
	if host.asked != 1 || host.unanswered == nil {
		t.Fatalf("a press of %q asked for %d pickers and left none open", text.ButtonChoose(), host.asked)
	}
	test.Tap(choose)
	if host.asked != 1 {
		t.Errorf("a second press while the picker had not answered asked for another: %d pickers", host.asked)
	}
	if !choose.Disabled() {
		t.Errorf("%q is live while its picker has not answered", text.ButtonChoose())
	}

	picked := t.TempDir()
	host.unanswered(picked)
	if choose.Disabled() {
		t.Errorf("the picker answered and %q stayed off", text.ButtonChoose())
	}
	if got := entryUnder(t, content, text.FieldOutputDir()).Text; got != picked {
		t.Errorf("the picker answered %q and the box holds %q", picked, got)
	}
}
