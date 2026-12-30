package guard

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/saved"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// opens chooses a file the way a person does, and waits until the window says what came of it.
func (w *visit) opens(path string) {
	w.t.Helper()
	w.desk.file = path
	w.hits(words.KeyOpen)
	name := filepath.Base(path)
	w.waits("word about "+name, func() bool {
		return w.Sees(words.Opened(name)) || w.Sees(words.NotOpened(name)) || w.Sees(words.NotShown(name))
	})
}

// aRecipeIn is a file with a recipe in it.
func aRecipeIn(t *testing.T, name string, src []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	writeOrFail(t, path, src)
	return path
}

// boxHolds wants a value in a box of the form that is open.
func (w *visit) boxHolds(after, at, value string) {
	w.t.Helper()
	if box, err := w.Find(at); err != nil || box.Value != value {
		w.t.Errorf("after %s the box %s holds %q, and it should hold %q (%v)", after, at, box.Value, value, err)
	}
}

// TestASavedSetIsOpenedAndTakenBack saves a set, changes it, and opens the file: the boxes hold
// what was saved. One press gives the changed set back, also after something was typed into
// the opened one. Nothing asks whether the changes may go.
func TestASavedSetIsOpenedAndTakenBack(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "mine.yaml")
	w := newVisit(t, home, size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.does(w.Type(howMany, "7"))
	w.adds("pdf")
	w.saves(path)
	w.does(w.Type(boxOfPart(2, recipe.KeyCount), "9"))
	w.adds("png")

	w.opens(path)
	w.has("opening the file", "7 x TXT, 1 MB each", "1 x PDF, 1 MB")
	if slices.Contains(w.names(), "1 x PNG, 1 MB") {
		t.Error("a picture that was added later is still in the set")
	}
	w.boxHolds("opening the file", howMany, "7")
	if w.Sees(words.GoesTo(core.Shown(home))) {
		t.Error("the files go where they went before, and the window speaks of another folder")
	}
	w.does(w.Type(howMany, "8"))
	w.does(w.Press(words.Undo))
	w.has("Undo", "7 x TXT, 1 MB each", "9 x PDF, 1 MB each", "1 x PNG, 1 MB")
	if w.Sees(words.Opened("mine.yaml")) || w.Sees(words.Undo) {
		t.Error("the set from the file is gone, and the window still offers to take it back")
	}
	// The one that came back has no file of its own any more than before: it is saved
	// where it was saved.
	w.hits(words.KeySave)
	if ask := w.desk.asked[len(w.desk.asked)-1]; ask.Name != "mine.yaml" || ask.From != home {
		t.Errorf("the chooser was asked %+v", ask)
	}
}

// TestASetIsOpenedFromTheFirstScreen opens a file where no set was, so there is nothing to
// give back, and makes its files. The file says where they go.
func TestASetIsOpenedFromTheFirstScreen(t *testing.T) {
	path := aRecipeIn(t, "mine.yaml", []byte("version: 1\noutput: {dir: ./out}\ntargets:\n  - {id: letters, format: txt, count: 2, size: 1kb}\n"))
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.desk.file = path
	w.does(w.Press(words.OpenSet))
	w.sees(words.Opened("mine.yaml"), true)
	w.has("opening the file", "letters, 2 x TXT, 1 KB each")
	w.boxHolds("opening the file", howLarge, "1 KB")
	if out := words.GoesTo(core.Shown(filepath.Join(filepath.Dir(path), "out"))); !w.Sees(out) {
		t.Errorf("the files go to another folder than before, and the window does not say %q: %v", out, w.names())
	}
	if w.Sees(words.Undo) {
		t.Error("there was no set before, and the window offers to bring it back")
	}
	w.sees(words.CreateMany(2), true)
	w.does(w.Press("make"))
	w.sees(words.SeeResults, true)
	if made := filesIn(t, filepath.Join(filepath.Dir(path), "out")); !slices.Contains(made, "letters_0002.txt") {
		t.Errorf("beside the file there is %v", made)
	}
	if w.Sees(words.Opened("mine.yaml")) {
		t.Error("the files are made, and the window still speaks of the opening")
	}
}

// TestASavedPresetOpensAmongPresets opens the file of a preset from another screen. What was
// set in another preset stays.
func TestASavedPresetOpensAmongPresets(t *testing.T) {
	path := aRecipeIn(t, "limits.yaml", []byte("version: 1\nextends: preset:size-boundaries\nwith: {limit: 40kb, spread: 1B}\n"))
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.opensPreset("upload-validation")
	w.does(w.Type(limitOfIt, "3 MB"))
	w.does(w.Press(words.PlaceCreate))
	w.opens(path)
	w.sees(titleOf("size-boundaries"), true)
	w.boxHolds("opening the file", limitOfIt, "40 KB")
	w.sees(words.CreateMany(3), true)
	w.opensPreset("upload-validation")
	w.boxHolds("another preset was opened from a file", limitOfIt, "3 MB")

	w.opens(path)
	w.does(w.Press(words.Undo))
	w.sees(titleOf("upload-validation"), true)
	w.boxHolds("Undo", limitOfIt, "3 MB")
}

// TestAFileThatIsNoSetChangesNothing chooses files nobody can show. Each is refused by its
// name with a reason, and the set on the screen stays as it was.
func TestAFileThatIsNoSetChangesNothing(t *testing.T) {
	folder := t.TempDir()
	odd := map[string][]byte{
		"empty.yaml":   nil,
		"letters.yaml": []byte("no recipe at all"),
		"bytes.yaml":   {0, 159, 146, 150, 255, 10},
		"wrong.yaml":   []byte("version: 1\ntargets:\n" + strings.Repeat("  - {format: nothing, count: none, size: 5xb}\n", 5)),
		"twice.yaml":   []byte("version: 1\ntargets:\n  - {id: a, format: txt, size: 9kb, damage: [zero-head, {type: truncate, missing: 1}]}\n"),
		"large.yaml":   []byte("version: 1\n#" + strings.Repeat(" ", recipe.MaxBytes)),
	}
	for name, src := range odd {
		writeOrFail(t, filepath.Join(folder, name), src)
	}
	w := newVisit(t, folder, size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.does(w.Type(howMany, "7"))
	for _, name := range append(sortedNames(odd), "gone.yaml", ".") {
		path := filepath.Join(folder, name)
		w.desk.file = path
		w.hits(words.KeyOpen)
		w.sees(words.NotOpenedBody, true)
		if base := filepath.Base(path); !w.Sees(words.NotOpened(base)) && !w.Sees(words.NotShown(base)) {
			t.Errorf("%s: the question does not name it: %v", name, w.names())
		}
		if lines := len(w.names()); lines > 12 {
			t.Errorf("%s: the question has %d parts", name, lines)
		}
		w.does(w.Press("ask-no"))
		w.sees(words.NotOpenedBody, false)
		w.has("refusing "+name, "7 x TXT, 1 MB each")
	}
	// The other answer leads to another file, and the canary is that a sound one opens.
	w.desk.file = filepath.Join(folder, "gone.yaml")
	w.hits(words.KeyOpen)
	w.sees(words.NotOpenedBody, true)
	sound := aRecipeIn(t, "sound.yaml", []byte("version: 1\ntargets:\n  - {id: pdf, format: pdf, size: 9kb}\n"))
	w.desk.file = sound
	w.does(w.Press("ask-yes"))
	w.sees(words.Opened("sound.yaml"), true)
	w.has("opening a sound file", "1 x PDF, 9 KB")
}

// TestTheFileChosenLastIsShown chooses two files before the first is read, which takes longer
// than the second, and looks once both were.
func TestTheFileChosenLastIsShown(t *testing.T) {
	large := "version: 1\ntargets:\n"
	for i := range state.MostParts {
		large += "  - {id: a" + itoa(i) + ", format: pdf, size: 9kb}\n"
	}
	first := aRecipeIn(t, "first.yaml", []byte(large))
	last := aRecipeIn(t, "last.yaml", []byte("version: 1\ntargets:\n  - {id: txt, format: txt, size: 9}\n"))
	synctest.Test(t, func(t *testing.T) {
		w := newVisit(t, t.TempDir(), size{1360, 860, 1})
		for _, one := range []string{first, last} {
			w.desk.file = one
			w.presses(words.KeyOpen)
		}
		synctest.Wait()
		w.sees(words.Opened("last.yaml"), true)
		w.has("choosing two files", "1 x TXT, 9 B")
	})
}

// TestEveryReadyRecipeStaysAsItIsOnTheScreen opens every ready recipe in a window, in the
// smallest one and with large letters too, goes through all its forms, and saves it. Looking
// at a set changes nothing in it.
func TestEveryReadyRecipeStaysAsItIsOnTheScreen(t *testing.T) {
	theLookNoticesWhatIsOutOfPlace(t)
	all := recipesToOpen(t)
	folder := t.TempDir()
	sizes := []size{{1080, 640, 1}, {1360, 860, 1}, {1080, 640, 1.5}}
	for i, name := range sortedNames(all) {
		path := filepath.Join(folder, name)
		writeOrFail(t, path, all[name])
		s := sizes[i%len(sizes)]
		w := newVisit(t, t.TempDir(), s)
		w.opens(path)
		if !w.Sees(words.Opened(name)) {
			t.Errorf("%s was not opened: %v", name, w.names())
			continue
		}
		// The keyboard goes down the list of the set, and every part opens its form.
		w.does(w.Tree().Focus(kit.ListOf("parts")))
		for range 4 {
			w.does(w.Key(ui.KeyDown, false))
			w.rolls(func() {
				if wrong := outOfPlace(w.Tree(), s); len(wrong) > 0 {
					t.Fatalf("%s in a window of %v: %s", name, s, strings.Join(wrong, "\n"))
				}
			})
		}
		back := filepath.Join(folder, "back-"+name)
		if differs := sameReading(withoutPlace(readBack(t, all[name])), withoutPlace(readBack(t, w.saves(back)))); differs != "" {
			src, _ := os.ReadFile(back)
			t.Errorf("%s was opened and saved, and %s:\n%s", name, differs, src)
		}
	}
}

// TestTheWayBackFromARemovalGoesWithTheNextChange takes a part out and types. The button
// that brings the part back is gone then, and does not stand there without doing anything.
func TestTheWayBackFromARemovalGoesWithTheNextChange(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.adds("pdf")
	w.does(w.Press(words.PartRemove))
	w.sees(words.Undo, true)
	w.does(w.Type(howMany, "2"))
	w.sees(words.Undo, false)
	w.adds("pdf")
	w.does(w.Press(words.PartRemove))
	w.does(w.Press(words.Undo))
	w.has("Undo", "2 x TXT, 1 MB each", "1 x PDF, 1 MB")
	w.sees(words.Undo, false)
}

// TestASetIsBuiltOnAPreset takes a preset to the other screen, adds a file to it, changes its
// limit there, and puts its files into the set one by one. Every step can be taken back.
func TestASetIsBuiltOnAPreset(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.opensPreset("size-boundaries")
	w.does(w.Type(spreadOfIt, "1B"))
	w.does(w.Type(limitOfIt, "40 KB"))
	w.sees(words.CreateMany(3), true)
	w.does(w.Press(words.ToCreate))
	title := state.PresetTitle("size-boundaries")
	w.sees(words.BuiltOn(title), true)
	w.sees(words.CreateMany(3), true)
	w.has("taking the preset to Create", title+", "+words.PresetWith(3))
	w.boxHolds("taking the preset to Create", limitOfIt, "40 KB")

	w.adds("txt")
	w.sees(words.CreateMany(4), true)
	w.has("adding a format", title+", "+words.PresetWith(3))
	w.does(w.Press(title + ", " + words.PresetWith(3)))
	w.does(w.Type(limitOfIt, "5xb"))
	w.sees(words.ShowIt, true)
	if box, err := w.Find(limitOfIt); err != nil || !box.Wrong {
		t.Errorf("a wrong limit is not marked: %+v (%v)", box, err)
	}
	w.does(w.Type(limitOfIt, "50 KB"))
	w.sees(words.CreateMany(4), true)

	src := w.saves(filepath.Join(folder, "both.yaml"))
	if read := readBack(t, src); read.Expansion == nil || len(read.Recipe.Targets) != 4 {
		t.Errorf("the set was saved as\n%s", src)
	}

	w.does(w.Press(words.EachFile))
	w.sees(words.OneByOne(title), true)
	w.sees(words.CreateMany(4), true)
	w.has("changing each file", "under_1b, 1 x PDF, 51 199 B", "at_limit, 1 x PDF, 51 200 B", "over_1b, 1 x PDF, 51 201 B", "1 x TXT, 1 MB")
	w.does(w.Press(words.PartRemove))
	w.sees(words.CreateMany(3), true)
	w.does(w.Press("make"))
	w.sees(words.SeeResults, true)
	if made := filesIn(t, folder); slices.ContainsFunc(made, func(name string) bool { return strings.Contains(name, "under") }) || len(made) < 4 {
		t.Errorf("one file was taken out of the set, and the folder holds %v", made)
	}
}

// TestAPresetGoesOutOfASet removes the preset of a set with files of its own beside it, and
// the last thing of a set that has nothing else.
func TestAPresetGoesOutOfASet(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.opensPreset("empty-and-minimal")
	w.does(w.Press(words.ToCreate))
	title := state.PresetTitle("empty-and-minimal")
	w.sees(words.BuiltOn(title), true)
	w.does(w.Press(words.PresetRemove))
	w.sees(words.GalleryTitle, true)
	w.picks(catalog.Of("txt"))
	w.opensPreset("empty-and-minimal")
	w.does(w.Press(words.ToCreate))
	w.sees(words.BuiltOn(title), true)
	w.adds("pdf")
	row := title + ", " + words.PresetWith(countOfPreset(t, "empty-and-minimal"))
	w.has("adding a format", row)
	w.does(w.Press(row))
	w.does(w.Press(words.PresetRemove))
	w.sees(words.Removed(title), true)
	w.sees(words.CreateMany(1), true)
	w.does(w.Press(words.Undo))
	w.sees(words.PresetRemove, true)
	w.sees(words.CreateMany(countOfPreset(t, "empty-and-minimal")+1), true)
}

// withoutPlace forgets the folder for the files, which a recipe may leave to who makes them.
func withoutPlace(read *preset.Read) *preset.Read {
	out := withoutWords(read)
	out.Recipe.Output.Dir = ""
	return out
}

func countOfPreset(t *testing.T, id string) int64 {
	t.Helper()
	n, err := state.FilesOf(id)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// TestAFileCallsNoOtherComputer opens files that name a folder on another computer. Windows calls
// that computer as soon as a program asks whether the folder is there, and may send it the name of
// the person, so opening a file must not be enough. The computers here are of a name nobody has.
func TestAFileCallsNoOtherComputer(t *testing.T) {
	recipeFor := func(folder string) []byte {
		return []byte("version: 1" + "\n" + "output: {dir: '" + folder + "'}" + "\n" + aSetOfTwo[len("version: 1"+"\n"):])
	}
	home, plain := t.TempDir(), t.TempDir()
	w := newVisit(t, home, size{1360, 860, 1})
	// The canary: a folder of this computer is taken.
	w.opens(aRecipeIn(t, "here.yaml", recipeFor(plain)))
	w.sees(words.GoesTo(core.Shown(plain)), true)

	for i, far := range []string{`\\tfg.invalid\share\out`, `//tfg.invalid/share/out`, `\\?\UNC\tfg.invalid\share\out`, `\\.\pipe\tfg`} {
		path := aRecipeIn(t, "far-"+itoa(i)+".yaml", recipeFor(far))
		got, err := saved.Open(path)
		if err != nil {
			t.Fatalf("%s: %v", far, err)
		}
		folder := got.Set.Value(recipe.KeyOutputDir)
		if runtime.GOOS != "windows" {
			// Elsewhere such a name is a folder of this computer like any other.
			if got.Elsewhere != "" || folder == "" {
				t.Errorf("%s is a folder here, and the set has %q and %q", far, folder, got.Elsewhere)
			}
			continue
		}
		if folder != "" || got.Elsewhere != far {
			t.Fatalf("%s is on another computer, and the set has the folder %q and %q beside it", far, folder, got.Elsewhere)
		}
		w.opens(path)
		w.sees(words.NotCalled(core.Shown(far), core.Shown(plain)), true)
	}

	// Somebody who opens a file of a share has called that computer already.
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(`\\localhost\C$`); err != nil {
			t.Skipf("this computer has no share to open a file from: %v", err)
		}
		share := `\\localhost\` + strings.Replace(filepath.ToSlash(aRecipeIn(t, "shared.yaml", []byte("version: 1\noutput: {dir: ./out}\n"+aSetOfTwo[len("version: 1"+"\n"):]))), ":", "$", 1)
		got, err := saved.Open(filepath.FromSlash(share))
		if err != nil || got.Elsewhere != "" || got.Set.Value(recipe.KeyOutputDir) != filepath.Join(filepath.Dir(filepath.FromSlash(share)), "out") {
			t.Errorf("a file on a share names the folder beside it, and the set has %+v, %v", got, err)
		}
	}
}

// TestASetOnAPresetKeepsWhatToReplace makes the files of a preset, chooses to replace them, and
// goes on in Create, first with the preset and then with its files. No recipe holds that choice,
// and somebody who made it is not told anything else on the way.
func TestASetOnAPresetKeepsWhatToReplace(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.opensPreset("size-boundaries")
	w.does(w.Type(spreadOfIt, "1B"))
	w.does(w.Type(limitOfIt, "40 KB"))
	w.sees(words.CreateMany(3), true)
	w.does(w.Press("make"))
	w.sees(words.SeeResults, true)
	w.does(w.Type(limitOfIt, "50 KB"))
	w.sees(words.ReplaceLast, true)
	w.does(w.Press(words.ReplaceLast))
	w.sees(words.ReplaceWith(3), true)
	w.does(w.Press(words.ToCreate))
	w.sees(words.BuiltOn(state.PresetTitle("size-boundaries")), true)
	w.sees(words.ReplaceWith(3), true)
	w.does(w.Press(words.EachFile))
	w.sees(words.OneByOne(state.PresetTitle("size-boundaries")), true)
	w.sees(words.ReplaceWith(3), true)

	for _, chosen := range []string{state.EarlierKeep, state.EarlierReplace, state.EarlierStop} {
		preset := state.NewReadymade("out")
		preset.Choose("size-boundaries")
		preset.Put(state.KeyEarlier, chosen)
		if got := state.BuildOn(preset).Value(state.KeyEarlier); got != chosen {
			t.Errorf("a preset with %q becomes a set with %q", chosen, got)
		}
	}
}

// TestTheFilesOfAPresetComeToTheirOwnSet asks for the files of a preset that takes a while, and
// opens another set on a preset meanwhile. That one stays as it was saved.
func TestTheFilesOfAPresetComeToTheirOwnSet(t *testing.T) {
	other := aRecipeIn(t, "other.yaml", []byte("version: 1\nextends: preset:size-boundaries\ntargets:\n  - {id: beside, format: txt, size: 9b}\n"))
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.opensPreset("pdf-intake")
	w.does(w.Press(words.ToCreate))
	w.sees(words.PresetRemove, true)
	w.does(w.Press(words.EachFile))
	w.opens(other)
	for range 60 {
		time.Sleep(20 * time.Millisecond)
		w.does(w.Settle())
	}
	if !w.Sees(words.PresetRemove) || !w.Sees(words.Opened("other.yaml")) {
		t.Errorf("nobody asked for the files of that preset, and there is %v", w.names())
	}
	// The canary: the files of the first one were still on their way when the other was opened.
	w.does(w.Press(words.Undo))
	w.sees(words.BuiltOn(state.PresetTitle("pdf-intake")), false)
	w.sees(words.PresetRemove, true)
}
