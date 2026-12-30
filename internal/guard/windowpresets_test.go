package guard

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
)

const (
	formOfPreset = "scroll-preset"
	limitOfIt    = "at-with.limit"
	spreadOfIt   = "at-with.spread"
)

// opensPreset goes to one of them the way a person does.
func (w *visit) opensPreset(id string) {
	w.t.Helper()
	w.does(w.Press(words.PlacePresets))
	w.sees(words.FindsTitle, true)
	if title := state.PresetTitle(id); !w.Sees(titleOf(id)) {
		w.does(w.Roll("scroll-presets", -5000))
		w.does(w.Reach("scroll-presets", title))
		w.does(w.Press(title))
	}
	w.sees(titleOf(id), true)
}

// titleOf is what only the page of a preset says: its question.
func titleOf(id string) string {
	set := state.NewReadymade("")
	set.Choose(id)
	return set.Question()
}

// TestAPresetIsMadeInTheWindow is a whole visit: the preset the window opens on, another
// one, a wrong limit, files, and the way back to a preset that was set before.
func TestAPresetIsMadeInTheWindow(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "made here")
	w := newVisit(t, folder, size{1360, 860, 1})
	w.does(w.Press(words.PlacePresets))
	w.sees(titleOf(preset.Landing()), true)
	w.opensPreset("size-boundaries")
	w.sees(words.OursTitle, true)
	w.does(w.Type(limitOfIt, "5xb"))
	w.sees(words.ShowIt, true)
	if box, err := w.Find(limitOfIt); err != nil || !box.Wrong {
		t.Fatalf("a wrong limit is marked: %v (%v)", box.Wrong, err)
	}
	// Pressed before anybody knows what the limit comes to, the button waits for it.
	w.does(w.Type(spreadOfIt, "1B"))
	w.does(w.Type(limitOfIt, "40 KB"))
	w.does(w.Press("make"))
	w.sees(words.SeeResults, true)
	made := slices.DeleteFunc(filesIn(t, folder), func(name string) bool { return filepath.Ext(name) != ".pdf" })
	if len(made) != 3 || !slices.ContainsFunc(made, func(name string) bool { return strings.HasPrefix(name, "40kb_at_limit") }) {
		t.Fatalf("the folder holds %v", made)
	}
	w.sees(words.OursTitle, false)
	w.opensPreset("upload-validation")
	if box, err := w.Find(limitOfIt); err != nil || box.Value == "40 KB" {
		t.Errorf("the limit of another preset is in the box: %+v (%v)", box, err)
	}
	w.opensPreset("size-boundaries")
	if box, err := w.Find(limitOfIt); err != nil || box.Value != "40 KB" {
		t.Errorf("what was set is gone: the box holds %q (%v)", box.Value, err)
	}
	w.sees(words.CreateMany(3), true)
	w.does(w.Press(text.ButtonCopyCommand()))
	w.waits("the command", func() bool { return len(w.desk.copied) == 1 })
	if line := w.desk.copied[0]; !strings.Contains(line, "size-boundaries") || !strings.Contains(line, "40kb") || strings.Contains(line, "--format") {
		t.Errorf("the command that was copied is %s", line)
	}
}

// TestARefusedPresetLeadsBackToPresets starts a run where a file stands in the place of the
// folder, and goes back from what the results say.
func TestARefusedPresetLeadsBackToPresets(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "a file, not a folder")
	w := newVisit(t, folder, size{1360, 860, 1})
	w.opensPreset("size-boundaries")
	w.does(w.Type(spreadOfIt, "1B"))
	w.does(w.Type(limitOfIt, "40 KB"))
	w.sees(words.CreateMany(3), true)
	writeOrFail(t, folder, []byte("in the way"))
	w.does(w.Press("make"))
	w.sees(words.SeeWhy, true)
	w.does(w.Press(words.SeeWhy))
	w.sees(words.RunRefused, true)
	w.sees(titleOf("size-boundaries"), false)
	w.does(w.Press(words.BackToTheSet))
	w.sees(titleOf("size-boundaries"), true)
}

// TestEveryPresetFitsTheWindow opens each of them in windows of every kind and rolls down
// its page, looking for what is cut off or lies on something else.
func TestEveryPresetFitsTheWindow(t *testing.T) {
	theLookNoticesWhatIsOutOfPlace(t)
	looked := 0
	for _, s := range []size{{1080, 640, 1}, {1360, 860, 1}, {1920, 1040, 1}, {1080, 640, 1.5}} {
		w := newVisit(t, t.TempDir(), s)
		for _, id := range preset.IDs() {
			w.opensPreset(id)
			w.rollsDown(formOfPreset, func() {
				looked++
				for _, said := range outOfPlace(w.Tree(), s) {
					t.Errorf("%s, window of %v: %s", id, s, said)
				}
			})
		}
	}
	if looked < 4*len(preset.IDs()) {
		t.Fatalf("only %d screens were looked at", looked)
	}
}

// TestTheFilesOpenAsATable lists the files with everything there is to know, in a window
// that shows the short list beside the form as well, and goes back to the form.
func TestTheFilesOpenAsATable(t *testing.T) {
	for _, s := range []size{{1080, 640, 1}, {1360, 860, 1}} {
		w := newVisit(t, t.TempDir(), s)
		w.opensPreset("server-limits")
		w.sees(words.CreateMany(6), true)
		w.hits("Ctrl+P")
		w.sees(words.PreviewBody(6, 6), true)
		if rows := strings.Join(w.names(), "|"); !strings.Contains(rows, words.Reject) || !strings.Contains(rows, "1mb_json_over_1b.json") {
			t.Errorf("in a window of %v the table holds %s", s, rows)
		}
		w.sees(titleOf("server-limits"), false)
		w.does(w.Press(words.BackToForm))
		w.sees(titleOf("server-limits"), true)
	}
}
