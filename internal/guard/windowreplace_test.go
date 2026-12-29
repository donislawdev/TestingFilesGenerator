package guard

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// The window with a run in the folder already. The engine is asked about replacing it
// in replacelast_test.go, and here is what a person sees and agrees to.

// TestTheLastRunIsReplacedOnlyWhenChosen makes files, chooses to replace them, makes
// them again and goes to another folder. The button says what it will do at each step,
// the list of runs forgets the one that is gone, and the choice does not come along to
// a folder nobody was asked about.
func TestTheLastRunIsReplacedOnlyWhenChosen(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.makesTwo()
	w.sees("The last run in this folder was saved today at", true)
	w.sees(words.FirstName("txt-2_0001.txt"), true)
	w.sees(words.ReplaceWith(2), false)

	w.does(w.Press(words.ReplaceLast))
	w.sees(words.ReplaceWith(2), true)
	w.sees(words.FirstName("txt_0001.txt"), true)
	w.sees(words.EarlierSays(true, false), true)
	w.does(w.Type(howMany, "3"))
	w.sees(words.ReplaceWith(3), true)
	// Two presses so close together would be one.
	time.Sleep(time.Second)
	w.does(w.Press("make"))
	w.sees(words.SeeResults, true)
	if held, want := heldBy(t, folder), []string{"manifest.json", "txt_0001.txt", "txt_0002.txt", "txt_0003.txt"}; !slices.Equal(held, want) {
		t.Fatalf("the folder holds %v, want %v", held, want)
	}
	w.does(w.Press(words.SeeResults))
	w.sees("2 files of the last run were deleted first", true)
	if w.Sees(words.WhichRun) {
		t.Error("the run whose files are gone is still in the list of runs")
	}

	w.does(w.Press(words.PlaceCreate))
	w.desk.folder = t.TempDir()
	writeOrFail(t, filepath.Join(w.desk.folder, "manifest.json"), []byte("{}"))
	w.does(w.Press("folder"))
	w.sees(words.CreateMany(3), true)
	w.sees(words.ReplaceWith(3), false)
	w.sees(words.FirstName("txt-2_0001.txt"), true)
}

// TestTheButtonSaysReplaceBeforeTheFolderIsLookedAt takes the last run out of the folder,
// so that the next one is made into an empty one with the choice still standing. The run
// that was just made is in the folder a moment before the window has looked, and the
// button must not offer to create files then: it would delete that run.
func TestTheButtonSaysReplaceBeforeTheFolderIsLookedAt(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.makesTwo()
	w.sees(words.ReplaceLast, true)
	w.does(w.Press(words.ReplaceLast))
	w.sees(words.ReplaceWith(2), true)
	for _, name := range heldBy(t, folder) {
		if err := os.Remove(filepath.Join(folder, name)); err != nil {
			t.Fatal(err)
		}
	}
	w.does(w.Type(howMany, "3"))
	w.sees(words.CreateMany(3), true)
	time.Sleep(time.Second)
	w.does(w.Press("make"))
	w.sees(words.SeeResults, true)
	if w.Sees(words.CreateMany(3)) || !w.Sees(words.ReplaceWith(3)) {
		t.Error("three files were just made here, and the button does not say that it replaces them")
	}
}

// TestTheWindowSpeaksOfTheRunsItLookedFor goes to another folder and to another manifest
// name. Until the window has looked there, it offers nothing about the run it knows from
// before, and the button does not promise that no file goes.
func TestTheWindowSpeaksOfTheRunsItLookedFor(t *testing.T) {
	savedIn := func(year int) (folder, says string) {
		folder = t.TempDir()
		runAndSave(t, []engine.Target{txtTarget("files", 1, 4096)}, numberingOptions(folder))
		at := time.Date(year, time.March, 4, 5, 6, 0, 0, time.Local)
		if err := os.Chtimes(manifestOf(folder), at, at); err != nil {
			t.Fatal(err)
		}
		return folder, words.HoldsRun(words.Moment(at, time.Now()))
	}
	here, ofHere := savedIn(2001)
	there, ofThere := savedIn(2002)
	w := newVisit(t, here, size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.does(w.Type(howMany, "2"))
	w.sees(ofHere, true)
	w.desk.folder = there
	w.does(w.Press("folder"))
	if w.Sees(ofHere) {
		t.Error("the folder is another one, and the window still offers to replace the run of the first")
	}
	w.sees(ofThere, true)

	w.does(w.Press(words.ReplaceLast))
	w.sees(words.ReplaceWith(2), true)
	w.does(w.Press(words.WholeTitle))
	name := kit.ControlOf(recipe.KeyOutputManifest)
	w.does(w.Reach(formOfSettings, name))
	w.does(w.Type(name, "other.json"))
	w.sees(words.CreateMany(2), true)
	w.does(w.Type(name, engine.DefaultManifestName))
	if w.Sees(words.CreateMany(2)) {
		t.Error("the manifest has the name of the last run again, and the button does not say that it replaces that run")
	}
	w.sees(words.ReplaceWith(2), true)
}

// TestAChangedFileKeepsTheLastRunInTheWindow writes into a file of the last run and
// asks for new ones in its place. Nothing goes, and the window says which file it was.
func TestAChangedFileKeepsTheLastRunInTheWindow(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.makesTwo()
	writeOrFail(t, filepath.Join(folder, "txt_0002.txt"), []byte("my own words"))
	before := contentsOf(t, folder)
	w.sees(words.ReplaceLast, true)
	w.does(w.Press(words.ReplaceLast))
	w.sees(words.ReplaceWith(2), true)
	time.Sleep(time.Second)
	w.does(w.Press("make"))
	w.sees(words.SeeWhy, true)
	w.does(w.Press(words.SeeWhy))
	w.sees("txt_0002.txt was changed after the last run made it", true)
	if changed := changedFrom(before, contentsOf(t, folder)); len(changed) > 0 || len(heldBy(t, folder)) != len(before) {
		t.Errorf("the run was refused, and %v went or changed", changed)
	}
}

// TestTheListKnowsWhatAStoppedReplacementDeleted stops a run while it deletes the
// files of the one before it. That one stays in the list, with the files it still has.
func TestTheListKnowsWhatAStoppedReplacementDeleted(t *testing.T) {
	set := textsAndPictures(t, t.TempDir())
	settled, err := set.Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	old := ranToItsEnd(t, "one", settled, results.Whole)
	made := old.Left()
	set.Put(state.KeyEarlier, state.EarlierReplace)
	if settled, err = set.Settle(maker); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	run := results.Make("two", "", settled)(ctx, func(p jobs.Progress) {
		if p.Removed == 1 {
			stop()
		}
	}).(*results.Run)

	if run.Ending != results.Stopped || !strings.Contains(strings.Join(run.Notes, " "), "lists what is left of that run") {
		t.Errorf("the run ended as %d, and says of what it deleted: %q", run.Ending, run.Notes)
	}

	history := &results.History{}
	history.Add(old)
	was := history.ReplacedBy(run)
	if was == nil || was.Run != old || was.Err == nil {
		t.Fatalf("the run was stopped while it deleted files, and what it says of the one before it is %+v", was)
	}
	history.Add(run)
	history.Removed(was)
	if len(history.Runs) != 2 {
		t.Fatalf("%d runs are listed, and the first one still has files", len(history.Runs))
	}
	files, err := old.Read(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	history.Show(1)
	history.Hold(old, old.Still(files))
	// One went before the press on Stop, and one was going.
	if left, there := old.Left(), int64(len(filesIn(t, settled.Options.OutDir))); left != there || left >= made {
		t.Errorf("the list holds %d file(s) of %d and the folder %d", left, made, there)
	}
	// The canary: a run that replaced none says nothing of the others.
	if got := history.ReplacedBy(old); got != nil {
		t.Errorf("a run into an empty folder says that it replaced %+v", got)
	}
}

// TestTheChoiceToReplaceStaysWithItsFolder asks the set itself, because a folder can
// be typed as well as chosen.
func TestTheChoiceToReplaceStaysWithItsFolder(t *testing.T) {
	set := state.NewSet("one")
	for _, c := range []struct{ chosen, folder, want string }{
		{state.EarlierReplace, "one", state.EarlierReplace},
		{state.EarlierReplace, "two", state.EarlierKeep},
		{state.EarlierStop, "three", state.EarlierStop},
	} {
		set.Put(state.KeyEarlier, c.chosen)
		set.Put(recipe.KeyOutputDir, c.folder)
		if got := set.Value(state.KeyEarlier); got != c.want {
			t.Errorf("%q was chosen, the folder became %q, and the choice is %q, want %q", c.chosen, c.folder, got, c.want)
		}
	}
}

// TestAMomentIsOneAPersonCanPlace says when a run was saved: the hour for today and
// the day as well for any other, also a minute after midnight.
func TestAMomentIsOneAPersonCanPlace(t *testing.T) {
	now := time.Date(2026, 12, 29, 0, 1, 0, 0, time.UTC)
	for at, want := range map[time.Time]string{
		now.Add(-time.Minute):          "today at 00:00",
		now.Add(-2 * time.Minute):      "on 28 December 2026 at 23:59",
		now.AddDate(-1, 0, 0):          "on 29 December 2025 at 00:01",
		now.In(time.FixedZone("", 60)): "today at 00:01",
	} {
		if got := words.Moment(at, now); got != want {
			t.Errorf("%v is said as %q, want %q", at, got, want)
		}
	}
}
