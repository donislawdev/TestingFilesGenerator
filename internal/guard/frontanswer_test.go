package guard

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// maker is who makes the files in these guards.
var maker = state.Maker{Program: "guard"}

// TestOnlyPlainFilesAreSaidToBeAccepted puts one thing at a time into a set and
// reads the answer the manifest would carry. "Accept" is a promise about somebody
// else's system, so it is made only for files there is nothing to doubt about.
func TestOnlyPlainFilesAreSaidToBeAccepted(t *testing.T) {
	property := func(name string) string { return core.KeyProperties + "." + name }
	for _, c := range []struct {
		format string
		puts   map[string]string
		want   string
	}{
		{"pdf", nil, manifest.OutcomeAccept},
		{"pdf", map[string]string{recipe.KeyName: "report {n}"}, manifest.OutcomeAccept},
		{"yaml", map[string]string{recipe.KeyName: "settings.yml", recipe.KeyCount: "1"}, manifest.OutcomeAccept},
		{"png", map[string]string{property("width"): "300"}, manifest.OutcomeAccept},
		{"pdf", map[string]string{recipe.KeyName: "photo {n}.png"}, manifest.OutcomeUnspecified},
		{"pdf", map[string]string{recipe.KeySendAs: "photo.pdf"}, manifest.OutcomeUnspecified},
		{"nacha", map[string]string{property("pitfall"): "wrong-total"}, manifest.OutcomeUnspecified},
		{"nacha", map[string]string{property("pitfall"): "none"}, manifest.OutcomeAccept},
		{"zip", map[string]string{property("encryption"): "aes-256", property("password"): "abc"}, manifest.OutcomeUnspecified},
		{"pdf", map[string]string{recipe.KeyExpected: manifest.OutcomeReject}, manifest.OutcomeReject},
	} {
		set := state.NewSet(t.TempDir())
		set.Add(c.format)
		for key, value := range c.puts {
			set.Put(core.TargetAddress(1, key), value)
		}
		look, wrong := looked(t, set)
		if wrong.Any() || len(look.Rows) == 0 {
			t.Errorf("%s with %v cannot be made: %s", c.format, c.puts, everythingWrong(set, wrong))
			continue
		}
		if got := look.Rows[0].Outcome; got != c.want {
			t.Errorf("%s with %v is said to be %q and not %q", c.format, c.puts, got, c.want)
		}
	}
	// An answer somebody chose has a reason that does not say the opposite.
	chosen := results.Because("a.pdf", 1, results.Origin{Format: "pdf", Outcome: manifest.OutcomeReject})
	if chosen == words.WhyNoAnswer || chosen != results.Because("a.pdf", 1, results.Origin{Format: "pdf", Outcome: manifest.OutcomeSanitize}) {
		t.Errorf("files somebody said to reject are explained with %q", chosen)
	}
}

// harmless are the settings that are off until somebody turns them on and leave a
// file any reader of the format has to take.
var harmless = []string{"addenda", "alarm", "altitude", "bbox", "blank_pages", "bookmarks", "compression", "directory_entries", "envelope",
	"exemplars", "export", "form_fields", "guides", "images", "interaction", "links", "photo", "recurrence", "requires", "styles", "tags",
	"trimmed", "unlocated"}

// TestEverySettingThatIsOffIsJudged holds the settings that make a file doubtful
// to the registry. One that is off by itself is there for a special file, so
// somebody has to say whether that file is still plainly right.
func TestEverySettingThatIsOffIsJudged(t *testing.T) {
	doubts := catalog.Doubts()
	known := map[string]bool{}
	for _, d := range format.All() {
		for _, said := range unjudged(d.Properties, doubts) {
			t.Errorf("%s: %s is off until somebody turns it on. Add it to doubts in internal/front/catalog/doubts.go when a system may well "+
				"refuse the file it makes, or to harmless here when every reader of the format has to take it.", d.ID, said)
		}
		for _, p := range d.Properties {
			known[p.Name] = true
			for _, value := range doubts[p.Name] {
				known[p.Name+"="+value] = known[p.Name+"="+value] || slices.Contains(p.Choices, value)
			}
		}
	}
	for name, values := range doubts {
		if !known[name] {
			t.Errorf("no format has a setting %s to doubt", name)
		}
		for _, value := range values {
			if !known[name+"="+value] {
				t.Errorf("%s has no value %s to doubt", name, value)
			}
		}
	}
	for _, name := range harmless {
		if _, both := doubts[name]; both || !known[name] {
			t.Errorf("%s is called harmless, is a doubt: %v, is a setting: %v", name, both, known[name])
		}
	}
	// The canary: a mistake nobody judged.
	if said := unjudged([]format.Property{{Name: "mistake", Kind: format.PropertyChoice, Default: "none"}}, doubts); len(said) != 1 {
		t.Fatal("a setting nobody judged passes")
	}
}

func unjudged(declared []format.Property, doubts map[string][]string) (out []string) {
	for _, p := range declared {
		off := p.Kind == format.PropertyBool && p.Default == "false" || p.Kind == format.PropertyChoice && p.Default == "none"
		if _, doubted := doubts[p.Name]; off && !doubted && !slices.Contains(harmless, p.Name) {
			out = append(out, p.Name)
		}
	}
	return out
}

// TestANumberInANameIsNoEnding writes names with dots in them and reads what the
// files will be called.
func TestANumberInANameIsNoEnding(t *testing.T) {
	for typed, want := range map[string]string{
		"report v1.2":         "report v1.2.pdf",
		"{n} report v1.2":     "0001 report v1.2.pdf",
		"backup 2026.12":      "backup 2026.12.pdf",
		"v1.2 {n}":            "v1.2 0001.pdf",
		"v1.2 last":           "v1.2 last.pdf",
		"report.":             "report.pdf",
		"photo.png":           "photo.png",
		"song.mp3":            "song.mp3",
		"archive.tar.7z":      "archive.tar.7z",
		"already there.pdf":   "already there.pdf",
		"something.{n}":       "something.0001.pdf",
		".hidden":             ".hidden",
		"no ending {n} here ": "no ending 0001 here.pdf",
	} {
		set := state.NewSet(t.TempDir())
		set.Add("pdf")
		set.Put(core.TargetAddress(1, recipe.KeyCount), "1")
		set.Put(core.TargetAddress(1, recipe.KeyName), typed)
		look, wrong := looked(t, set)
		if wrong.Any() || len(look.Rows) != 1 || look.Rows[0].Name != want {
			t.Errorf("%q makes %+v and not %q: %s", typed, look.Rows, want, everythingWrong(set, wrong))
		}
	}
}

// TestTheFirstWrongBoxIsTheFirstOnTheScreen spoils three boxes of a form and one of
// the whole set. The button that leads to what is wrong has to lead to the top one.
func TestTheFirstWrongBoxIsTheFirstOnTheScreen(t *testing.T) {
	set := state.NewSet(t.TempDir())
	set.Add("txt")
	set.Add("pdf")
	boxes := []string{core.TargetAddress(2, recipe.KeySize), core.TargetAddress(2, recipe.KeyCount),
		core.TargetAddress(2, core.KeyProperties+".pages"), recipe.KeySeed}
	for _, at := range boxes {
		set.Put(at, "words")
	}
	_, wrong := looked(t, set)
	for _, at := range boxes {
		if !wrong.At(at) {
			t.Fatalf("words in %s are not refused with the others", at)
		}
		if wrong.First() != at {
			t.Errorf("the first wrong box is said to be %s, and on the screen it is %s", wrong.First(), at)
		}
		wrong = wrong.Without(at)
	}
	if wrong.First() != "" {
		t.Errorf("nothing is wrong any more and %s is the first", wrong.First())
	}
	// The canary: the alphabet, which this was once ordered by, says otherwise.
	if slices.IsSorted(boxes) {
		t.Fatal("the boxes stand in the order of the alphabet, so this would not tell the two apart")
	}
}

// TestTheSmallestSizeIsOneOfTheWays presses "use the smallest for each" under a size
// that is refused and then makes the part another format, which has no smallest
// size of its own.
func TestTheSmallestSizeIsOneOfTheWays(t *testing.T) {
	set := state.NewSet(t.TempDir())
	set.Add("png")
	size := core.TargetAddress(1, recipe.KeySize)
	set.Put(core.TargetAddress(1, core.KeyProperties+".width"), "400")
	set.Put(core.TargetAddress(1, core.KeyProperties+".height"), "300")
	// For one picture the button with its smallest size says it all.
	set.Put(core.TargetAddress(1, recipe.KeyCount), "2")
	set.Put(size, "1 B")
	_, wrong := looked(t, set)
	fixes := fieldAt(set.Form(0, wrong), size).Fixes
	at := slices.IndexFunc(fixes, func(f page.Fix) bool { return f.Value == core.SizeSmallest })
	if at < 0 {
		t.Fatalf("a picture of 1 B offers %v and not the smallest for each", fixes)
	}
	set.Put(size, fixes[at].Value)
	if way := fieldAt(set.Form(0, state.Wrong{}), core.TargetAddress(1, state.KeyWay)).Value; way != state.WaySmallest {
		t.Errorf("the size is given as %q after the press", way)
	}
	if _, wrong := looked(t, set); wrong.Any() {
		t.Errorf("the smallest size is refused: %s", everythingWrong(set, wrong))
	}
	if gone := set.Change(0, "txt"); len(gone) == 0 {
		t.Error("a text file has no smallest size, and nothing is said to be gone")
	}
	if _, wrong := looked(t, set); wrong.Any() {
		t.Errorf("after the change the files cannot be made: %s", everythingWrong(set, wrong))
	}
	// The canary: where there is no such way, the word is refused where it stands.
	set.Put(size, core.SizeSmallest)
	if _, wrong := looked(t, set); !wrong.At(size) {
		t.Error("the smallest text file is made, and there is none")
	}
}

// TestDeletingSaysHowFarItIs deletes a run and listens. All the files are checked
// before the first one goes, and on a large run each half takes a while.
func TestDeletingSaysHowFarItIs(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "run")
	settled, err := textsAndPictures(t, folder).Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	run := ranToItsEnd(t, "run", settled, results.Whole)
	var said []jobs.Progress
	results.Remove(run, core.Memory{})(context.Background(), func(p jobs.Progress) { said = append(said, p) })
	if wrong := goesOn(said, int(run.Asked)); wrong != "" {
		t.Errorf("deleting %d files %s: %+v", run.Asked, wrong, said)
	}
	if _, err := os.Stat(run.Path(0)); err == nil {
		t.Error("the files are still there")
	}
	// The canaries: silence, and a bar that goes back.
	if goesOn(nil, 6) == "" || goesOn([]jobs.Progress{{Checked: 6, ToRemove: 6}, {Checked: 3, ToRemove: 6}}, 6) == "" {
		t.Fatal("silence or a bar that goes back passes")
	}
}

// goesOn is what is wrong with what a removal said of itself.
func goesOn(said []jobs.Progress, files int) string {
	checked, removed, last := 0, 0, 0.0
	for _, p := range said {
		if p.ToRemove != files || p.Share() < last || p.Writes() {
			return "goes back or speaks of something else"
		}
		checked, removed, last = max(checked, p.Checked), max(removed, p.Removed), p.Share()
	}
	if checked != files || removed < files-1 {
		return "ends before its end"
	}
	return ""
}
