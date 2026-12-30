package guard

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/saved"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/screens"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// saves puts what is on the screen into a file and hands back what is in it.
func (w *visit) saves(path string) []byte {
	w.t.Helper()
	w.desk.file = path
	told := w.heard(words.SetSaved(""))
	w.hits(words.KeySave)
	w.waits("word that the set was saved", func() bool { return w.heard(words.SetSaved("")) > told })
	src, err := os.ReadFile(path)
	w.does(err)
	return src
}

// readBack is a saved set as the command line reads it.
func readBack(t *testing.T, src []byte) *preset.Read {
	t.Helper()
	read, err := preset.ReadRecipe(src, "saved.yaml")
	if err != nil {
		t.Fatalf("the command line refuses what the window saved: %v\n%s", err, src)
	}
	return read
}

// TestASavedSetMakesTheSameFiles saves two sets and reads the files the way a build would.
// Each says what the window showed, is laid out as "tfg recipe fmt" would do it, and holds a
// folder only when that folder goes with the file.
//
// The canary is the second set, which differs in one size: were the comparison blind, it
// would pass for the first.
func TestASavedSetMakesTheSameFiles(t *testing.T) {
	home := t.TempDir()
	w := newVisit(t, filepath.Join(home, "made here"), size{1360, 860, 1})
	w.makesTwo()
	w.adds("png")
	w.does(w.Type(boxOfPart(2, recipe.KeyCount), "3"))
	src := w.saves(filepath.Join(home, "mine.yaml"))
	first := readBack(t, src)
	if got := first.Recipe.Targets; len(got) != 2 || got[0].Format != "txt" || got[0].Count() != 2 || got[1].Format != "png" || got[1].Count() != 3 {
		t.Errorf("the window held 2 text files and 3 pictures, and the file says\n%s", src)
	}
	if first.Recipe.Output.Dir != "./made here" {
		t.Errorf("the folder stands beside the file, and the file says %q", first.Recipe.Output.Dir)
	}
	if w.heard(words.SavedNoFolder) != 0 {
		t.Error("the file holds the folder, and somebody was told that it does not")
	}
	if laid, err := recipe.Canonical(src, "mine.yaml"); err != nil || !bytes.Equal(laid, src) {
		t.Errorf("a saved set is laid out in a way of its own (%v):\n%s", err, src)
	}
	if ask := w.desk.asked[0]; ask.As != screens.ANewSet || ask.Name != "txt-png-set.yaml" {
		t.Errorf("the chooser was asked %+v", ask)
	}

	w.does(w.Type(boxOfPart(2, recipe.KeyCount), "4"))
	other := w.saves(filepath.Join(t.TempDir(), "elsewhere.yaml"))
	second := readBack(t, other)
	if sameReading(first, second) == "" {
		t.Error("CANARY: a set with another number of files reads as the same one")
	}
	if ask := w.desk.asked[1]; ask.Name != "mine.yaml" || ask.From != home {
		t.Errorf("the set has a file already, and the chooser was asked %+v", ask)
	}
	if second.Recipe.Output.Dir != "." || bytes.Contains(other, []byte("made here")) || w.heard(words.SavedNoFolder) != 1 {
		t.Errorf("the folder is a place on this computer alone. The file says\n%s\nand somebody heard %v", other, w.Heard())
	}
}

// TestASavedPresetStaysAPreset saves the settings of a preset, which the file names with what
// was changed and nothing else, so its limit is one line for whoever reads it.
func TestASavedPresetStaysAPreset(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.opensPreset("size-boundaries")
	w.does(w.Type(limitOfIt, "40 KB"))
	// The spread of this preset is wider than that. Pressed before anybody knows it, the
	// key asks for no file.
	w.hits(words.KeySave)
	w.waits("word that the set was not saved", func() bool { return w.heard(words.SetNotSaved) == 1 })
	if len(w.desk.asked) != 0 {
		t.Errorf("somebody was asked where to put a set that makes no files: %+v", w.desk.asked)
	}
	w.does(w.Type(spreadOfIt, "1B"))
	src := w.saves(filepath.Join(t.TempDir(), "limits.yaml"))
	read := readBack(t, src)
	if read.Expansion == nil || !strings.Contains(string(src), "size-boundaries") || strings.Contains(string(src), "format") {
		t.Errorf("a preset was saved as\n%s", src)
	}
	if n := len(read.Recipe.Targets); n != 3 || read.Recipe.Targets[1].Sizes[0] != 40<<10 {
		t.Errorf("the limit is 40 KB and one byte around it, and the file makes %d files:\n%s", n, src)
	}
	if ask := w.desk.asked[0]; ask.Name != "size-boundaries.yaml" {
		t.Errorf("the chooser was asked %+v", ask)
	}
	// Another preset is another set, so the file of this one is not offered for it.
	w.opensPreset("upload-validation")
	w.does(w.Settle())
	w.saves(filepath.Join(t.TempDir(), "uploads.yaml"))
	if ask := w.desk.asked[1]; ask.Name != "upload-validation.yaml" {
		t.Errorf("another preset was opened, and the chooser was asked %+v", ask)
	}
}

// TestASetWithAMistakeIsNotSaved presses the key where a box holds no size. Nobody is asked
// for a file, and the box is shown.
func TestASetWithAMistakeIsNotSaved(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.hits(words.KeySave)
	w.picks(catalog.Of("txt"))
	w.does(w.Type(howLarge, "5xb"))
	w.sees(words.ShowIt, true)
	w.desk.file = filepath.Join(t.TempDir(), "never.yaml")
	w.hits(words.KeySave)
	if len(w.desk.asked) != 0 {
		t.Errorf("somebody was asked for a file: %+v", w.desk.asked)
	}
	if box, err := w.Find(howLarge); err != nil || !box.Wrong {
		t.Errorf("the box with the mistake is not marked: %+v (%v)", box, err)
	}
}

// TestASetThatIsNotSavedLeavesTheOldFile saves over a file that may not be changed. The file
// stays as it was, nothing is left beside it, and the reason is told.
func TestASetThatIsNotSavedLeavesTheOldFile(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "mine.yaml")
	const old = "somebody's own words"
	writeOrFail(t, path, []byte(old))
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })
	w := newVisit(t, home, size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.desk.file = path
	w.hits(words.KeySave)
	w.waits("word that the set was not saved", func() bool { return w.heard(words.SetNotSaved) == 1 })
	if got, err := os.ReadFile(path); err != nil || string(got) != old {
		t.Errorf("the file holds %q now (%v)", got, err)
	}
	if left := filesIn(t, home); len(left) != 1 {
		t.Errorf("beside the file there is %v", left)
	}
	// The canary: the same file without the mark is replaced.
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if src := w.saves(path); string(src) == old {
		t.Error("CANARY: a set that was saved left the old file as well")
	}
}

// TestClosingWaitsForASet closes the window while a set is on its way to the disk. One that
// cannot be written keeps the window open once, to say so.
func TestClosingWaitsForASet(t *testing.T) {
	for _, possible := range []bool{true, false} {
		home := t.TempDir()
		w := newVisit(t, home, size{1360, 860, 1})
		w.picks(catalog.Of("txt"))
		w.sees(words.CreateMany(1), true)
		w.desk.file = filepath.Join(home, "mine.yaml")
		if !possible {
			w.desk.file = filepath.Join(home, "no such folder", "mine.yaml")
		}
		// Not through the hand, which would wait until the file is there.
		w.presses(words.KeySave)
		if !w.desk.busy {
			t.Error("a set is being saved, and the system may close the window over it")
		}
		w.app.AskToClose()
		if w.desk.closed {
			t.Error("the window closed before the set was saved")
		}
		if !possible {
			w.waits("word that the set was not saved", func() bool { return w.heard(words.SetNotSaved) == 1 })
			w.does(w.Settle())
			if w.desk.closed {
				t.Error("the window closed over a set that was not saved")
			}
			w.app.AskToClose()
		}
		w.waits("closed window", func() bool { return w.desk.closed })
		if _, err := os.Stat(w.desk.file); (err == nil) != possible {
			t.Errorf("the set can be saved: %v, and the file is there: %v", possible, err)
		}
	}
}

// FuzzTheFolderOfASavedSet asks where the files of a set go once it is opened again from
// another place. It is the same folder beside the file, or none: a folder somewhere else is
// never written down, and never turned into another one.
func FuzzTheFolderOfASavedSet(f *testing.F) {
	for _, name := range []string{"files", ".", "a b/c", "..", "../beside", "..files", "żółw", "a/../b", "con", " x ", "-", "~", "#1", "a: b", "'", "? why"} {
		f.Add(name)
	}
	f.Fuzz(func(t *testing.T, name string) {
		home := filepath.Join(t.TempDir(), "home")
		if strings.ContainsRune(name, 0) || len(name) > 100 {
			return
		}
		if err := os.MkdirAll(home, 0o755); err != nil {
			t.Fatal(err)
		}
		// As the system names it: Windows drops a space at the end of a name, and the end of
		// what is left may be another one.
		out := filepath.Join(home, name)
		for was := ""; was != out; {
			was = out
			whole, err := filepath.Abs(out)
			if err != nil {
				return
			}
			out = whole
		}
		doc := recipe.Document{OutDir: out, Targets: []recipe.TargetDraft{{ID: "txt", Format: "txt", Count: "1", Size: "10"}}}
		path := filepath.Join(home, "set.yaml")
		_, inside, err := saved.Keep(path, doc)
		if err != nil {
			return // Refused by name, and nothing was written.
		}
		read, err := saved.Open(path)
		if err != nil {
			src, _ := os.ReadFile(path)
			t.Fatalf("a set for the folder %q was saved, and is refused: %v\n%s", name, err, src)
		}
		if want, got := map[bool]string{true: out, false: ""}[inside], read.Set.Value(recipe.KeyOutputDir); got != want {
			t.Fatalf("a set for the folder %q comes back with %q", out, got)
		}
		// Written out by hand, so that a file that names a folder outside its own is seen.
		if from, err := filepath.Rel(home, out); inside && (err != nil || from == ".." || strings.HasPrefix(from, ".."+string(filepath.Separator))) {
			t.Fatalf("%q is outside the folder of the file, and was written into it", out)
		}
	})
}

// TestASaveBelongsToTheSetThatWasSaved puts the set away before the one that is being saved has
// its file. The next save must not offer the file of the old set for the new one.
func TestASaveBelongsToTheSetThatWasSaved(t *testing.T) {
	home := t.TempDir()
	w := newVisit(t, home, size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.sees(words.CreateMany(1), true)
	offered := func() string {
		w.hits(words.KeySave)
		return w.desk.asked[len(w.desk.asked)-1].Name
	}
	w.saves(filepath.Join(home, "mine.yaml"))
	// The canary: a set that stays is offered its own file.
	w.desk.slow = true
	if name := offered(); name != "mine.yaml" {
		t.Fatalf("the set was saved to mine.yaml, and is offered %q", name)
	}
	w.desk.file = filepath.Join(home, "old.yaml")
	w.hits(words.KeySave)
	w.hits(words.KeyNew)
	w.picks(catalog.Of("pdf"))
	w.sees(words.CreateMany(1), true)
	told := w.heard(words.SetSaved(""))
	w.desk.answer()
	w.waits("word that the old set was saved", func() bool { return w.heard(words.SetSaved("")) > told })
	if offered() == "old.yaml" {
		t.Error("the new set is offered the file of the old one")
	}
}

// TestASavedSetHasAnEnding saves under names as somebody types them. One without an ending gets
// it, or a chooser of saved sets would not show the file, and no file is written over that
// nobody was asked about.
func TestASavedSetHasAnEnding(t *testing.T) {
	doc := recipe.Document{Targets: []recipe.TargetDraft{{ID: "txt", Format: "txt", Count: "1", Size: "10"}}}
	home := t.TempDir()
	writeOrFail(t, filepath.Join(home, "there.yaml"), []byte("mine"))
	writeOrFail(t, filepath.Join(home, "plain"), []byte("old"))
	for typed, want := range map[string]string{"my set": "my set.yaml", "a.yaml": "a.yaml", "a.yml": "a.yml", "notes.txt": "notes.txt", "there": "there", "plain": "plain"} {
		where, _, err := saved.Keep(filepath.Join(home, typed), doc)
		if err != nil || where != filepath.Join(home, want) {
			t.Errorf("%q was saved as %q, %v", typed, where, err)
			continue
		}
		if _, err := saved.Open(where); err != nil {
			t.Errorf("%q does not open: %v", where, err)
		}
	}
	if kept, err := os.ReadFile(filepath.Join(home, "there.yaml")); err != nil || string(kept) != "mine" {
		t.Errorf("a file nobody named holds %q now, %v", kept, err)
	}
}

// TestTheFileEndsWithTheSetSavedLast saves two sets to one file, the second one before the first
// one is written. The first one takes longer, because it is a hundred times as large.
func TestTheFileEndsWithTheSetSavedLast(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "one.yaml")
	src := "version: 1\ntargets:\n"
	for i := range state.MostParts {
		src += "  - {id: part-" + itoa(i) + ", format: txt, size: 9b, purpose: '" + strings.Repeat("long ", 100) + "'}\n"
	}
	large := aRecipeIn(t, "large.yaml", []byte(src))
	for range 5 {
		w := newVisit(t, home, size{1360, 860, 1})
		w.opens(large)
		w.sees(words.CreateMany(state.MostParts), true)
		w.desk.slow, w.desk.file = true, path
		w.hits(words.KeySave)
		first := w.desk.answer
		w.hits(words.KeyNew)
		w.picks(catalog.Of("pdf"))
		w.sees(words.CreateMany(1), true)
		w.hits(words.KeySave)
		told := w.heard(words.SetSaved(""))
		first()
		w.desk.answer()
		w.waits("word of both", func() bool { return w.heard(words.SetSaved("")) == told+2 })
		written, err := os.ReadFile(path)
		w.does(err)
		if read := readBack(t, written); len(read.Recipe.Targets) != 1 {
			t.Fatalf("the set of one file was saved last, and the file has %d", len(read.Recipe.Targets))
		}
	}
}
