package guard

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/hand"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// What happens the second time: a button pressed twice, a run that ends when nobody
// looks, a file that came back.

// twice presses a button two times before the window is drawn again.
func (w *visit) twice(name string) {
	w.t.Helper()
	b, err := w.Find(name, ui.AccessibilityButton)
	w.does(err)
	w.does(w.Twice(b.At.X+b.At.W/2, b.At.Y+b.At.H/2))
}

// TestAQuickHandChangesOnePart presses Copy, Remove and the cross of a row twice, each
// in a set where the second press finds another part or another row in the same place.
// Pressed twice, Remove once took two parts out, and only one could be brought back
// (2026-12-29).
func TestAQuickHandChangesOnePart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newVisit(t, t.TempDir(), size{1360, 860, 1})
		parts := func() int {
			return len(slices.DeleteFunc(w.names(), func(name string) bool { return !strings.Contains(name, " x TXT, ") }))
		}
		w.picks(catalog.Of("txt"))
		for made := 1; made < 4; made++ {
			if got := parts(); got != made {
				t.Fatalf("the set shows %d parts and %d were put into it: %v", got, made, w.names())
			}
			w.twice(words.PartCopy)
		}
		w.twice(words.PartRemove)
		if got := parts(); got != 3 {
			t.Errorf("two quick presses on Remove left %d parts of 4: %v", got, w.names())
		}

		w.does(w.Press(words.AddFormat))
		w.picks(catalog.Of("zip"))
		for range 3 {
			w.does(w.Reach(formOfSettings, words.InsideAdd))
			w.does(w.Press(words.InsideAdd))
		}
		rows := func() int {
			return len(slices.DeleteFunc(w.names(), func(name string) bool { return name != words.InsideDrop }))
		}
		all := rows()
		if all < 3 {
			t.Fatalf("the archive shows %d rows with a cross that says what it does: %v", all, w.names())
		}
		w.twice(words.InsideDrop)
		if got := rows(); got != all-1 {
			t.Errorf("two quick presses on the cross of one row left %d rows of %d", got, all)
		}
	})
}

// TestAFilterStaysOnWhenItIsPressedAgain presses the filter that is on. The list under
// it does not change, so the row of filters has to go on saying which one that is.
func TestAFilterStaysOnWhenItIsPressedAgain(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.makesTwo()
	w.does(w.Press(words.SeeResults))
	w.sees(words.ShouldAccept(2), true)
	on := func() string {
		var names []string
		for _, name := range []string{words.AllOf(2), words.ShouldAccept(2)} {
			if one, err := w.Find(name); err == nil && one.On {
				names = append(names, name)
			}
		}
		return strings.Join(names, " and ")
	}
	if on() != words.AllOf(2) {
		t.Fatalf("before any press the filter that is on is %q", on())
	}
	for range 3 {
		w.does(w.Press(words.ShouldAccept(2)))
		if on() != words.ShouldAccept(2) {
			t.Fatalf("after a press on %q the filter that is on is %q", words.ShouldAccept(2), on())
		}
	}
}

// TestAQuestionGivesTheKeyboardBack answers a question that was brought up with the
// keyboard. Whoever works without a mouse goes on from the button that asked, and
// would have to start at the top of the window otherwise.
func TestAQuestionGivesTheKeyboardBack(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.makesTwo()
	w.does(w.Press(words.SeeResults))
	w.sees(words.DeleteFiles(2), true)
	ask, err := w.Find(words.DeleteFiles(2), ui.AccessibilityButton)
	w.does(err)
	for _, answer := range []func() error{
		func() error { return w.Press(words.Cancel) },
		func() error { return w.Key(ui.KeyEscape, false) },
	} {
		w.tabs(ask.ID)
		w.does(w.Key(ui.KeyEnter, false))
		w.sees(words.DeleteAsk(2), true)
		if at, err := w.Find(words.Cancel, ui.AccessibilityButton); err != nil || w.Focused() != at.ID {
			t.Fatalf("the question is on the screen, and the keyboard is at %q and not at the answer that deletes nothing (%v)", w.Focused(), err)
		}
		w.does(answer())
		w.sees(words.DeleteAsk(2), false)
		if w.Focused() != ask.ID {
			t.Errorf("after the answer the keyboard is at %q and the button that asked is %q", w.Focused(), ask.ID)
		}
	}
}

// TestARunThatEndsUnseenIsTold changes the set while its files are made, and leaves
// the screen in another round. The bar speaks of the set as it is now, so nothing on
// the screen would say that the files are ready. The canary is a run that somebody
// watches: it is told in the bar, and a message on top of that would be one too many.
func TestARunThatEndsUnseenIsTold(t *testing.T) {
	for name, meanwhile := range map[string]func(w *visit){
		"watched": func(*visit) {},
		"changed": func(w *visit) { w.does(w.Type(howMany, "7")) },
		"left":    func(w *visit) { w.does(w.Press(words.AddFormat)) },
	} {
		w := newVisit(t, t.TempDir(), size{1360, 860, 1})
		w.picks(catalog.Of("txt"))
		w.does(w.Type(howMany, "3000"))
		w.does(w.Type(howLarge, "1 KB"))
		w.sees(words.CreateMany(3000), true)
		w.does(w.Press("make"))
		w.sees("Creating file ", true)
		meanwhile(w)
		if !w.desk.busy {
			t.Fatalf("%s: the files were ready before anything could be done meanwhile", name)
		}
		w.idle()
		// The title of a run is said with the message alone.
		told := slices.ContainsFunc(w.Heard(), func(said string) bool { return strings.Contains(said, "3000 x TXT") })
		if told != (name != "watched") {
			t.Errorf("%s: the message about the run came: %v. There was only %q", name, told, w.Heard())
		}
		if !slices.Contains(w.Heard(), words.Created(3000, 0)) && name == "watched" {
			t.Errorf("%s: nobody was told, only %q", name, w.Heard())
		}
	}
}

// idle waits until nothing is made and nothing is deleted.
func (w *visit) idle() {
	w.t.Helper()
	for end := time.Now().Add(60 * time.Second); w.desk.busy; time.Sleep(2 * time.Millisecond) {
		w.does(w.Settle())
		if time.Now().After(end) {
			w.t.Fatal("the work goes on after a minute")
		}
	}
	w.does(w.Settle())
}

// TestClosingIsAskedAboutOnce presses the cross of the window again after the answer.
// The window goes once the file that is being written is whole, and a second question
// would offer to keep what is already stopping.
func TestClosingIsAskedAboutOnce(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.makesForLong(1, 0)
	w.app.AskToClose()
	w.sees(words.CloseAsk, true)
	w.does(w.Press(words.CloseYes))
	w.app.AskToClose()
	w.does(w.Settle())
	if w.Sees(words.CloseAsk) {
		t.Error("the window asks again about closing, after the answer was yes")
	}
	w.idle()
}

// TestAFileThatCameBackIsAFileAgain deletes a run with a file that was changed, puts
// another file where a deleted one was, and deletes the run once more. The second time
// both stay, and the list has to hold both.
func TestAFileThatCameBackIsAFileAgain(t *testing.T) {
	settled, err := textsAndPictures(t, t.TempDir()).Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	run := ranToItsEnd(t, "one", settled, results.Whole)
	history := &results.History{}
	history.Add(run)
	listed := func() int {
		files, err := run.Read(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		history.Hold(run, run.Still(files))
		return run.Len()
	}
	back, changed := run.Path(0), run.Path(1)
	writeOrFail(t, changed, []byte("changed by a person after the run"))
	first := removed(t, run)
	history.Removed(first)
	if got := listed(); got != 1 || first.Stayed != 1 {
		t.Fatalf("after deleting, %d file(s) are listed and %d stayed", got, first.Stayed)
	}
	writeOrFail(t, back, []byte("put back by a person"))
	second := removed(t, run)
	history.Removed(second)
	if got := listed(); got != 2 || second.Stayed != 2 {
		t.Errorf("a file came back, and %d file(s) are listed while %d stayed", got, second.Stayed)
	}
}

// TestAFilterCountsTheRowsItShows puts a file under the name of one that is being
// written, so that one cannot be made. It is a row of the list with its answer, and the
// number on a filter is how many rows a press on it leaves.
func TestAFilterCountsTheRowsItShows(t *testing.T) {
	folder := t.TempDir()
	set := state.NewSet(folder)
	set.Add("txt")
	set.Add("pdf")
	set.Put(core.TargetAddress(1, recipe.KeyCount), "1")
	set.Put(core.TargetAddress(1, recipe.KeySize), "4 MB")
	set.Put(core.TargetAddress(2, recipe.KeyCount), "2")
	set.Put(core.TargetAddress(2, recipe.KeySize), "20 KB")
	settled, err := set.Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	var once sync.Once
	run := results.Make("one", "", settled)(t.Context(), func(p jobs.Progress) {
		if p.Writes() {
			once.Do(func() { writeOrFail(t, filepath.Join(folder, "txt_0001.txt"), []byte("in the way")) })
		}
	}).(*results.Run)
	if run.Ending != results.Partly || run.Len() != 3 || run.Left() != 2 {
		t.Fatalf("a run with a file in its way ended as %d with %d rows and %d files: %v", run.Ending, run.Len(), run.Left(), run.Err)
	}
	all := int64(0)
	for _, answer := range []string{manifest.OutcomeAccept, manifest.OutcomeReject, manifest.OutcomeUnspecified} {
		all += run.Counts[answer]
		if shows := int64(len(run.Showing(answer))); shows != run.Counts[answer] {
			t.Errorf("the filter %q says %d and leaves %d rows", answer, run.Counts[answer], shows)
		}
	}
	if all != 3 {
		t.Errorf("the filters count %d files between them, and the list has 3 rows", all)
	}
}

// TestAManifestThatStayedCanBeDeletedLater holds the manifest of a run open while its
// files are deleted, the way another program does on Windows. The files go and the
// manifest cannot, so the run stays in the list with a way to try again.
func TestAManifestThatStayedCanBeDeletedLater(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.makesTwo()
	letGo := unremovable(t, filepath.Join(folder, "manifest.json"))
	w.does(w.Press(words.SeeResults))
	w.sees(words.DeleteFiles(2), true)
	w.does(w.Press(words.DeleteFiles(2)))
	w.does(w.Press(words.DeleteYes(2)))
	w.sees(words.RecordStays, true)
	if left := filesIn(t, folder); len(left) > 0 {
		t.Fatalf("the folder holds %v, and only the manifest could not go", left)
	}
	letGo()
	w.does(w.Press(words.DeleteRecord))
	w.sees(words.DeleteRecordAsk, true)
	w.does(w.Press(words.DeleteRecordYes))
	w.sees(words.RecordGone, true)
	if left, err := os.ReadDir(folder); len(left) > 0 || err != nil {
		t.Errorf("the folder still holds %v (%v)", left, err)
	}
}

// TestWhatStayedIsNamedAfterTheLastRunIsGone writes into the instructions of the only
// run and deletes it. The run leaves the list, and the page somebody wrote into stays,
// so the empty screen has to say where it is.
func TestWhatStayedIsNamedAfterTheLastRunIsGone(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.does(w.Type(howMany, "2"))
	w.does(w.Press(words.GroupExpected))
	purpose := kit.ControlOf(core.TargetAddress(1, recipe.KeyPurpose))
	w.does(w.Reach(formOfSettings, purpose))
	w.does(w.Type(purpose, "See that a text goes through"))
	w.sees(words.CreateMany(2), true)
	w.does(w.Press("make"))
	w.sees(words.SeeResults, true)
	pages := slices.DeleteFunc(filesIn(t, folder), func(name string) bool { return filepath.Ext(name) != ".md" })
	if len(pages) != 1 {
		t.Fatalf("the instructions of the run are %v", pages)
	}
	otherwise(t, filepath.Join(folder, pages[0]))
	w.does(w.Press(words.SeeResults))
	w.sees(words.DeleteFiles(2), true)
	w.does(w.Press(words.DeleteFiles(2)))
	w.does(w.Press(words.DeleteYes(2)))
	w.sees(words.InstructionsStayed(filepath.Join(folder, pages[0])), true)
	if _, err := os.Stat(filepath.Join(folder, pages[0])); err != nil {
		t.Errorf("the page somebody wrote into is gone: %v", err)
	}
}

// TestAProgramOfAMacIsShownAndNotStarted asks which folder is opened for one that a
// person chose. A program is a folder on a Mac, and opening it starts it.
func TestAProgramOfAMacIsShownAndNotStarted(t *testing.T) {
	root := t.TempDir()
	for _, folder := range []string{"files", "report.final", "v1.0", ".cache", "Some.app/Inside", "one.pkg/Two.APP", "renamed/Contents"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(folder)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeOrFail(t, filepath.Join(root, "renamed", "Contents", "Info.plist"), []byte("<plist/>"))
	for path, want := range map[string]string{
		"files": "files", "report.final": "report.final", "v1.0": "v1.0", ".cache": ".cache",
		"Some.app": ".", "Some.app/Inside": "Some.app/Inside", "one.pkg/Two.APP": ".", "renamed": ".",
		"not there": "not there",
	} {
		got := chooser.FolderToOpen(filepath.Join(root, filepath.FromSlash(path)))
		if got != filepath.Join(root, filepath.FromSlash(want)) {
			t.Errorf("for %s the folder %s is opened, and it should be %s", path, got, want)
		}
	}
	t.Run("a link to a program", func(t *testing.T) {
		link := filepath.Join(root, "link")
		plantLink(t, filepath.Join(root, "Some.app"), link)
		if got := chooser.FolderToOpen(link); got != root {
			t.Errorf("the folder %s is opened, and it should be the one the link is in", got)
		}
	})
}

// aHeldButton is a window with a button that is held down, and beside it a part with no
// button. built is how many times each of the two was built, and done how many times the
// button did what it is for.
type aHeldButton struct {
	hand           *hand.Hand
	inside, beside *kit.Slot
	built, other   int
	done           int
	letGo          func() error
}

func holdAButton(t *testing.T) *aHeldButton {
	t.Helper()
	b := &aHeldButton{}
	on := kit.NewSurface(func() kit.Element { return kit.Column(kit.GapS, b.inside.Element(), b.beside.Element()) })
	b.inside = on.Slot(func() kit.Element {
		b.built++
		return kit.Row(kit.GapS, kit.Button(kit.Press{Name: "held", Word: "Press " + strconv.Itoa(b.built), Do: func() { b.done++ }}))
	})
	b.beside = on.Slot(func() kit.Element { b.other++; return kit.Space() })
	var err error
	if b.hand, err = hand.Without(on, 400, 300, 1); err != nil {
		t.Fatal(err)
	}
	if b.letGo, err = b.hand.Hold("held"); err != nil {
		t.Fatal(err)
	}
	return b
}

// fills asks for both parts to be built again.
func (b *aHeldButton) fills(t *testing.T) {
	t.Helper()
	b.inside.Fill()
	b.beside.Fill()
	if err := b.hand.Settle(); err != nil {
		t.Fatal(err)
	}
}

// TestAHeldButtonStaysUntilItIsLetGo holds a button while the part of the window that it
// is in is to be built again. It has to be the same button until the finger goes up, do
// what it is for once, and only then may the part change.
func TestAHeldButtonStaysUntilItIsLetGo(t *testing.T) {
	b := holdAButton(t)
	for range 3 {
		b.fills(t)
	}
	if b.built != 1 || b.other != 4 || b.done != 0 {
		t.Fatalf("under a held button its part was built %d times, the part beside it %d times, and the button worked %d times", b.built, b.other, b.done)
	}
	if err := errors.Join(b.letGo(), b.hand.Settle()); err != nil {
		t.Fatal(err)
	}
	if b.done != 1 || b.built != 2 {
		t.Errorf("after the button was let go it worked %d times and its part was built %d times", b.done, b.built)
	}
	// Nothing is held now, so nothing waits.
	b.fills(t)
	if b.built != 3 {
		t.Errorf("with no button held the part was built %d times and not 3", b.built)
	}
}

// TestAPartDoesNotWaitForAFingerForever takes a press away without a word, as a system
// can. What the part shows may be old for ten seconds from the press and no longer,
// however late in them it was asked to change.
func TestAPartDoesNotWaitForAFingerForever(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := holdAButton(t)
		time.Sleep(9 * time.Second)
		b.fills(t)
		for _, c := range []struct {
			later time.Duration
			built int
		}{{900 * time.Millisecond, 1}, {200 * time.Millisecond, 2}} {
			time.Sleep(c.later)
			synctest.Wait()
			if err := b.hand.Settle(); err != nil {
				t.Fatal(err)
			}
			if b.built != c.built {
				t.Fatalf("ten seconds after a press that never ended, give or take a tenth, the part was built %d times and not %d", b.built, c.built)
			}
		}
		b.fills(t)
		if b.built != 3 {
			t.Errorf("after that the part waits again, it was built %d times and not 3", b.built)
		}
	})
}
