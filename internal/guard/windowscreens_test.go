package guard

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/screens"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// TestEverySettingFitsTheWindow opens the settings of every format in the smallest
// window, in the one the program opens with, in a large one and with large letters,
// rolls down each form and looks for what is cut off or lies on something else.
func TestEverySettingFitsTheWindow(t *testing.T) {
	formats := catalog.Find("", catalog.Every)
	if len(formats) < 40 {
		t.Fatalf("only %d formats are in the gallery", len(formats))
	}
	looked := 0
	for _, s := range []size{{1080, 640, 1}, {1360, 860, 1}, {1920, 1040, 1}, {1080, 640, 1.5}} {
		w := newVisit(t, t.TempDir(), s)
		for _, f := range formats {
			w.picks(f)
			w.rolls(func() {
				looked++
				for _, said := range outOfPlace(w.Tree(), s) {
					t.Errorf("%s, window of %v: %s", f.ID, s, said)
				}
			})
			w.does(w.Roll(formOfSettings, -1e6))
			w.does(w.Press(words.PartRemove))
			if t.Failed() {
				return
			}
		}
	}
	if looked < 4*len(formats)+20 {
		t.Fatalf("only %d screens were looked at, so the longer forms were not rolled down", looked)
	}
	theLookNoticesWhatIsOutOfPlace(t)
}

const formOfSettings = "scroll-form"

// The two boxes of the first part that a visit types into.
var (
	howMany  = kit.ControlOf(core.TargetAddress(1, recipe.KeyCount))
	howLarge = kit.ControlOf(core.TargetAddress(1, recipe.KeySize))
)

var pressedOrTyped = []ui.AccessibilityRole{ui.AccessibilityButton, ui.AccessibilityCheckbox, ui.AccessibilityRadio, ui.AccessibilitySwitch,
	ui.AccessibilityLink, ui.AccessibilityTextField, ui.AccessibilityTextArea, ui.AccessibilitySpinButton, ui.AccessibilityComboBox}

// TestTheKeyboardAloneMakesFiles goes from the gallery to files on the disk
// without a mouse: the tile, every control of the form, and the main button.
func TestTheKeyboardAloneMakesFiles(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	// The search, the filters and the tiles, one Tab after another.
	w.tabs(words.Formats)
	w.does(w.Key(ui.KeyEnter, false))
	w.sees(words.SetHeading, true)
	// The list beside the form is worked out in the background, and has a stop too.
	w.sees(words.HelpWith(words.ExpectedTitle), true)
	w.reachesAll(12)
	// From one value of a row to the next go the arrows.
	way := kit.ControlOf(core.TargetAddress(1, state.KeyWay))
	w.tabs(way)
	was := w.Focused()
	w.does(w.Key(ui.KeyRight, false))
	if w.Focused() == was || !sameStop(was)(w.Focused()) {
		t.Errorf("an arrow went from %q to %q", was, w.Focused())
	}
	// And the main button makes the files.
	w.tabs("make")
	w.does(w.Key(ui.KeyEnter, false))
	w.sees(words.SeeResults, true)
	if made := filesIn(t, folder); len(made) == 0 {
		t.Error("Enter on the main button made no files")
	}
}

// TestFilesAreMadeSeenAndDeleted is a whole visit: a wrong size and what it says,
// files, the list of them, and their end after a question.
func TestFilesAreMadeSeenAndDeleted(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "made here")
	w := newVisit(t, folder, size{1360, 860, 1})
	w.picks(catalog.Of("pdf"))
	w.does(w.Type(howMany, "3"))
	w.does(w.Type(howLarge, "1"))
	w.sees(words.ShowIt, true)
	w.does(w.Press(words.ShowIt))
	if box, err := w.Find(howLarge); err != nil || !box.Wrong || w.Focused() != howLarge {
		t.Fatalf("the wrong size is marked: %v, and the button led to %q (%v)", box.Wrong, w.Focused(), err)
	}
	w.does(w.Type(howLarge, "20 KB"))
	w.sees(words.CreateMany(3), true)
	w.does(w.Press("make"))
	w.sees(words.SeeResults, true)
	if made := filesIn(t, folder); len(made) != 3 {
		t.Fatalf("the folder holds %v, and three files were asked for", made)
	}
	w.does(w.Press(words.OpenFolder))
	if !slices.Equal(w.desk.shown, []string{folder}) {
		t.Fatalf("Open folder opened %v", w.desk.shown)
	}
	w.does(w.Press(words.SeeResults))
	w.sees(words.DeleteFiles(3), true)
	w.does(w.Press(words.DeleteFiles(3)))
	w.sees(words.DeleteAsk(3), true)
	w.does(w.Key(ui.KeyEscape, false))
	if made := filesIn(t, folder); len(made) != 3 {
		t.Fatalf("Escape on the question left %v", made)
	}
	w.does(w.Press(words.DeleteFiles(3)))
	w.does(w.Press(words.DeleteYes(3)))
	w.sees(words.NoFilesBody, true)
	if left, err := os.ReadDir(folder); len(left) > 0 {
		t.Fatalf("%v stayed after the question was answered with yes (%v)", left, err)
	}
}

// TestTheNextFilesAreNotTakenForTheOnesThatAreMade makes files and looks at the list
// beside the form. It is of the next run then, whose names carry a number, and a
// person has to be told so, in the list and beside the box of names.
func TestTheNextFilesAreNotTakenForTheOnesThatAreMade(t *testing.T) {
	folder := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		w := newVisit(t, folder, size{1360, 860, 1})
		w.makesTwo()
		w.sees(words.NextRun(2), true)
		w.sees(words.FirstName("txt-2_0001.txt"), true)
		if w.Sees(words.WillGet(2)) {
			t.Error("the list still says what you will get, and the bar says that it is made")
		}
		// Two presses so close together would be one.
		time.Sleep(time.Second)
		w.does(w.Press("make"))
		w.sees(words.FirstName("txt-3_0001.txt"), true)
		if made := filesIn(t, folder); !slices.Contains(made, "txt-2_0001.txt") {
			t.Errorf("the folder holds %v, and the name beside the box was txt-2_0001.txt", made)
		}
		w.does(w.Type(howMany, "3"))
		w.sees(words.WillGet(3), true)
	})
}

// TestTheDetailsOfAFileCanBeReadToTheirEnd opens the details of a file in the
// smallest window with large letters, and presses the last button in them. They are
// taller than the room there is, and once their end could not be reached
// (2026-12-29). The folder has a long name, because it stands in the details and the
// temporary ones are short on some systems.
func TestTheDetailsOfAFileCanBeReadToTheirEnd(t *testing.T) {
	folder := filepath.Join(t.TempDir(), strings.Repeat("a folder with a long name ", 4)+"at the end")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	w := newVisit(t, folder, size{1080, 640, 1.5})
	w.makesTwo()
	w.does(w.Press(words.SeeResults))
	w.does(w.Press("txt_0002.txt"))
	if w.Sees(words.CopyPath) {
		t.Fatal("the details end inside the window, so there is nothing to roll")
	}
	w.does(w.Reach("scroll-file", words.CopyPath))
	w.does(w.Press(words.CopyPath))
	if len(w.desk.copied) != 1 || filepath.Base(w.desk.copied[0]) != "txt_0002.txt" {
		t.Errorf("the last button of the details copied %v", w.desk.copied)
	}
}

// TestClosingWhileFilesAreMadeAsksFirst starts a long run, closes the window and
// changes its mind, then closes it for good. What is on the disk after it is whole.
func TestClosingWhileFilesAreMadeAsksFirst(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1080, 640, 1})
	w.makesForLong(1, 0)
	if !w.desk.busy {
		t.Fatal("the window may be closed without a question while files are made")
	}
	w.app.AskToClose()
	w.sees(words.CloseAsk, true)
	for _, key := range w.app.Keys() {
		// None of them reaches past the question: not the one that stops the run,
		// nor the ones that start another or open another screen.
		key.Do()
	}
	w.does(w.Press(words.CloseNo))
	w.sees(words.CloseAsk, false)
	if w.desk.closed || !w.desk.busy {
		t.Fatal("the answer that keeps the run closed the window or stopped it")
	}
	w.sees("Creating file ", true)
	w.sees(words.WaitingToo(1), false)
	w.app.AskToClose()
	w.sees(words.CloseAsk, true)
	w.does(w.Press(words.CloseYes))
	for end := time.Now().Add(30 * time.Second); !w.desk.closed; time.Sleep(2 * time.Millisecond) {
		w.does(w.Settle())
		if time.Now().After(end) {
			t.Fatal("the window did not close in 30 seconds")
		}
	}
	made := filesIn(t, folder)
	if len(made) == 0 || len(made) >= longRun {
		t.Fatalf("%d files are in the folder, so the run was not stopped in the middle", len(made))
	}
	for _, name := range made {
		if info, err := os.Stat(filepath.Join(folder, name)); err != nil || info.Size() != longSize {
			t.Fatalf("%s is not whole after closing the window (%v)", name, err)
		}
	}
}

// TestAButtonHeldWhileFilesAreMadeStillWorks presses Stop the way a hand does it: the
// button goes down, the run gets further, and the button goes up. The bar tells how
// far it is ten times a second, and when it built its buttons again each time, most
// such presses did nothing (2026-12-29).
func TestAButtonHeldWhileFilesAreMadeStillWorks(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.makesForLong(1, 0)
	letGo, err := w.Hold("stop")
	w.does(err)
	// The sentence with the number of the file is another one now.
	at := slices.IndexFunc(w.names(), func(name string) bool { return strings.HasPrefix(name, "Creating file ") })
	w.sees(w.names()[at], false)
	w.does(letGo())
	for end := time.Now().Add(30 * time.Second); w.desk.busy; time.Sleep(2 * time.Millisecond) {
		w.does(w.Settle())
		if time.Now().After(end) {
			t.Fatal("30 seconds after Stop the run goes on")
		}
	}
	if made := filesIn(t, folder); len(made) == 0 || len(made) >= longRun {
		t.Errorf("the button went up over Stop, and %d of %d files were made", len(made), longRun)
	}
}

// TestDeletingOneRunLeavesTheOtherOnTheScreen asks for the files of one run to be
// deleted and goes to look at another one. What that person set there stays when the
// deleting ends, and they are told that it did.
//
// A longer run goes first, so the deleting waits until somebody looks elsewhere.
func TestDeletingOneRunLeavesTheOtherOnTheScreen(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.makesTwo()
	w.does(w.Type(howMany, "3"))
	w.sees(words.CreateMany(3), true)
	w.sees(words.FirstName("txt-2_0001.txt"), true)
	time.Sleep(700 * time.Millisecond) // Two presses closer together are one.
	w.does(w.Press("make"))
	w.sees(words.SeeResults, true)
	time.Sleep(700 * time.Millisecond)
	w.does(w.Press(words.AddFormat))
	w.makesForLong(2, 3)

	w.app.Go(words.PlaceResults)
	w.sees(words.DeleteFiles(3), true)
	w.does(w.Press(words.DeleteFiles(3)))
	w.does(w.Press(words.DeleteYes(3)))
	w.sees(words.Waiting, true)
	w.does(w.Press(words.WhichRun))
	w.does(w.Press("2 x TXT"))
	w.sees(words.DeleteFiles(2), true)
	w.does(w.Press(words.ShouldAccept(2)))
	// From here, because a run that ends while nobody looks at the results is shown first.
	for _, key := range w.app.Keys() {
		if key.Keys == "Escape" {
			key.Do()
		}
	}
	for end := time.Now().Add(30 * time.Second); !slices.ContainsFunc(w.Heard(), func(said string) bool { return strings.HasPrefix(said, strings.TrimSuffix(words.Deleted(3, 0), ".")) }); time.Sleep(2 * time.Millisecond) {
		w.does(w.Settle())
		if time.Now().After(end) {
			t.Fatalf("nobody was told that the files are deleted, only %q", w.Heard())
		}
	}
	filter, err := w.Find(words.ShouldAccept(2))
	if err != nil || !filter.On {
		t.Errorf("deleting another run took the filter of this one away (%v)", err)
	}
	if made := filesIn(t, folder); slices.Contains(made, "txt-2_0001.txt") || !slices.Contains(made, "txt_0001.txt") {
		t.Errorf("the files of the wrong run were deleted, and %d are left", len(made))
	}
}

// TestTheListIsOfTheFilesThatStayed writes into one of two files and deletes the run.
// That file stays, and the list, its numbers and the button speak of it alone. The
// manifest goes on listing both, so this also asks what is read from there.
func TestTheListIsOfTheFilesThatStayed(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.makesTwo()
	if err := os.WriteFile(filepath.Join(folder, "txt_0002.txt"), []byte("mine now"), 0o600); err != nil {
		t.Fatal(err)
	}
	w.does(w.Press(words.SeeResults))
	w.sees("txt_0001.txt", true)
	for _, gone := range []int64{1, 0} {
		// The second time nothing can be deleted, and the list stays as it is.
		w.does(w.Press(words.DeleteFiles(2 - 1 + gone)))
		w.does(w.Press(words.DeleteYes(2 - 1 + gone)))
		w.sees(words.Deleted(gone, 1), true)
		w.sees(words.DeleteFiles(1), true)
		w.sees(words.AllOf(1), true)
		if w.Sees("txt_0001.txt") || !w.Sees("txt_0002.txt") {
			t.Fatalf("after deleting, the list holds %v", w.names())
		}
	}
	if made := filesIn(t, folder); !slices.Equal(made, []string{"txt_0002.txt"}) {
		t.Errorf("the folder holds %v", made)
	}
}

// TestARunThatIsRefusedLeadsToWhy takes the folder away from under the run, which
// is the way it can fail after everything was right on the screen.
func TestARunThatIsRefusedLeadsToWhy(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "a file, not a folder")
	w := newVisit(t, folder, size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.sees(words.OneAccepted, true)
	w.does(w.Type(howMany, "2"))
	w.sees(words.AllAccepted, true)
	writeOrFail(t, folder, []byte("in the way"))
	w.does(w.Press("make"))
	w.sees(words.SeeWhy, true)
	w.does(w.Press(words.SeeWhy))
	w.sees(words.RunRefused, true)
	w.sees(folder, true)
	w.does(w.Press(words.BackToTheSet))
	w.sees(words.SetHeading, true)
}

// TestAHeldKeyMakesOneRun holds Ctrl+Enter, which the system answers with a press
// many times a second, and lets go. One press is one set of files.
func TestAHeldKeyMakesOneRun(t *testing.T) {
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.does(w.Type(howMany, "2"))
	w.sees(words.CreateMany(2), true)
	create := w.app.Keys()[slices.IndexFunc(w.app.Keys(), func(k screens.Key) bool { return k.Keys == "Ctrl+Enter" })].Do
	for range 30 {
		create()
		w.does(w.Settle())
	}
	w.sees(words.SeeResults, true)
	// The second run has a manifest with a number, so only the texts are counted.
	texts := func() int {
		return len(slices.DeleteFunc(filesIn(t, folder), func(name string) bool { return !strings.HasSuffix(name, ".txt") }))
	}
	if texts() != 2 {
		t.Errorf("a held key made %d files, and two were asked for", texts())
	}
	// The canary: a press of its own, once the key was let go of, makes them again.
	time.Sleep(700 * time.Millisecond)
	create()
	for end := time.Now().Add(30 * time.Second); texts() != 4; time.Sleep(2 * time.Millisecond) {
		w.does(w.Settle())
		if time.Now().After(end) {
			t.Fatalf("after another press there are %d files", texts())
		}
	}
}

// TestDeletingIsNotCalledCreating deletes a run that takes a while. Until the last
// file is gone the screen says what is going on, the button cannot be pressed
// again, and the question before closing is about deleting.
func TestDeletingIsNotCalledCreating(t *testing.T) {
	// A quick disk may be done before anything can be looked at, so then there are
	// more files. It is never let pass without a look.
	for _, files := range []int64{3000, 12000, 40000} {
		if looksWhileDeleting(t, files) {
			return
		}
	}
	t.Fatal("40 000 files were gone before anything could be looked at")
}

func looksWhileDeleting(t *testing.T, files int64) (looked bool) {
	t.Helper()
	folder := t.TempDir()
	w := newVisit(t, folder, size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.does(w.Type(howMany, strconv.FormatInt(files, 10)))
	w.does(w.Type(howLarge, "1 KB"))
	w.sees(words.CreateMany(files), true)
	w.does(w.Press("make"))
	w.sees(words.SeeResults, true)
	w.does(w.Press(words.SeeResults))
	w.sees(words.DeleteFiles(files), true)
	w.does(w.Press(words.DeleteFiles(files)))
	w.does(w.Press(words.DeleteYes(files)))
	if !w.desk.busy {
		return false
	}
	if !w.Sees(words.CheckingFiles) && !w.Sees("Deleting file ") {
		t.Errorf("nothing says that files are being deleted. There is: %s", strings.Join(w.names(), " | "))
	}
	if again, err := w.Find(words.DeleteFiles(files), ui.AccessibilityButton); err != nil || !again.Off {
		t.Errorf("the files can be deleted while they are being deleted (%v)", err)
	}
	w.app.AskToClose()
	w.does(w.Settle())
	if w.Sees(words.CloseAsk) || !w.Sees(words.CloseDeleting) {
		t.Error("the question before closing calls deleting something else")
	}
	w.does(w.Press(words.CloseDeletingNo))
	w.sees(words.NoFilesBody, true)
	if left := filesIn(t, folder); len(left) > 0 {
		t.Errorf("%d files are left", len(left))
	}
	return true
}
