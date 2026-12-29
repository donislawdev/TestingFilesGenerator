package guard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// textsAndPictures is a set of a few small files of two formats.
func textsAndPictures(t *testing.T, folder string) *state.Set {
	t.Helper()
	set := state.NewSet(folder)
	for i, id := range []string{"txt", "png"} {
		set.Add(id)
		set.Put(core.TargetAddress(i+1, recipe.KeyCount), "3")
		set.Put(core.TargetAddress(i+1, recipe.KeySize), "8 KB")
	}
	return set
}

// TestTheListBeforeARunNamesTheFilesItWrites reads the names a screen shows
// before a run and holds them to the folder after it: in an empty folder, and in
// one that already holds such files, where every name gets a number.
func TestTheListBeforeARunNamesTheFilesItWrites(t *testing.T) {
	set := textsAndPictures(t, t.TempDir())
	settled, err := set.Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	var lists []state.Look
	for n := 1; n <= 3; n++ {
		look, err := settled.Look(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if look.Number != n {
			t.Errorf("before run %d the list says that its number is %d", n, look.Number)
		}
		lists = append(lists, look)
		run := ranToItsEnd(t, fmt.Sprintf("run %d", n), settled, results.Whole)
		if said := namedOtherwise(look, run); said != "" {
			t.Errorf("run %d: %s", n, said)
		}
		// The canary: the list of the run before it is not the list of this one.
		if n > 1 && namedOtherwise(lists[n-2], run) == "" {
			t.Fatal("the names of another run pass for the names of this one")
		}
	}
}

// namedOtherwise is where a run wrote something else than the list before it said.
func namedOtherwise(look state.Look, run *results.Run) string {
	if len(look.Rows) != run.Len() {
		return fmt.Sprintf("the list had %d files and the run made %d", len(look.Rows), run.Len())
	}
	for i, r := range look.Rows {
		if r.Name != run.Row(i).Name {
			return fmt.Sprintf("the list said %s and the run made %s", r.Name, run.Row(i).Name)
		}
	}
	return ""
}

// TestPlanningSaysHowFarItIs counts what a long plan says of itself on the way.
func TestPlanningSaysHowFarItIs(t *testing.T) {
	const files = 5000
	set := state.NewSet(t.TempDir())
	set.Add("txt")
	set.Put(core.TargetAddress(1, recipe.KeyCount), fmt.Sprint(files))
	set.Put(core.TargetAddress(1, recipe.KeySize), "1 KB")
	settled, err := set.Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	opt := settled.Options
	var said []int
	opt.OnPlanned = func(done, total int) {
		if total != files {
			t.Errorf("%d files are planned out of %d, and there are %d", done, total, files)
		}
		said = append(said, done)
	}
	planned, err := engine.PlanContext(context.Background(), settled.Copies(), opt)
	if err != nil {
		t.Fatal(err)
	}
	if wrong := saidBadly(said, files); wrong != "" || len(planned) != files {
		t.Fatalf("%d files were planned: %s", len(planned), wrong)
	}
	// The canaries: a plan that says nothing, one that goes back and one that stops
	// short of the end.
	for _, bad := range [][]int{nil, {files}, {1000, 900, files}, {1000, files - 1}} {
		if saidBadly(bad, files) == "" {
			t.Errorf("a plan that says %v passes for one that says how far it is", bad)
		}
	}
	// A surface shows it as a share, and the writing after it as another one.
	half := jobs.Progress{Planned: files / 2, ToPlan: files}
	if half.Writes() || half.Share() != 0.5 {
		t.Errorf("half of a plan is shown as %v, writing %v", half.Share(), half.Writes())
	}
}

// saidBadly is what is wrong with the numbers a plan of so many files said.
func saidBadly(said []int, files int) string {
	if len(said) < 2 || said[len(said)-1] != files {
		return fmt.Sprintf("the plan of %d files spoke %d times and ended at %v", files, len(said), said)
	}
	for i := 1; i < len(said); i++ {
		if said[i] <= said[i-1] {
			return fmt.Sprintf("after %d files the plan said %d", said[i-1], said[i])
		}
	}
	return ""
}

// otherwise writes something else into a file of the same length, and gives it
// back the time it had, so only what it holds tells that it changed.
func otherwise(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	held, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A digit of a name or a sum. Anything else might end the document too early.
	at := bytes.LastIndexAny(held, "0123456789")
	held[at] = '0' + (held[at]-'0'+1)%10
	writeOrFail(t, path, held)
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	now, err := os.Stat(path)
	if err != nil || now.Size() != info.Size() || !now.ModTime().Equal(info.ModTime()) {
		t.Fatalf("%s is not changed the way this needs: %v", filepath.Base(path), err)
	}
}

// TestTheListBeforeARunSeesEveryNameOfTheRun puts one file into the folder whose
// name the run gives to its thirteenth file. The list shows twelve, and still has
// to carry the number the run will take.
func TestTheListBeforeARunSeesEveryNameOfTheRun(t *testing.T) {
	folder := t.TempDir()
	set := state.NewSet(folder)
	set.Add("txt")
	set.Put(core.TargetAddress(1, recipe.KeyCount), "20")
	set.Put(core.TargetAddress(1, recipe.KeySize), "1 KB")
	settled, err := set.Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	look := func() state.Look {
		look, err := settled.Look(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return look
	}
	// The canary: with nothing there the list has no number, and it ends before the
	// name that will be taken.
	before := look()
	if before.Number != 1 || len(before.Rows) >= 13 {
		t.Fatalf("in an empty folder the list has %d files and the number %d", len(before.Rows), before.Number)
	}
	writeOrFail(t, filepath.Join(folder, "txt_0013.txt"), []byte("written by a person"))
	after := look()
	run := ranToItsEnd(t, "beside it", settled, results.Whole)
	if after.Number != 2 || after.Rows[0].Name != run.Row(0).Name {
		t.Errorf("the list says number %d and %s, and the run made %s", after.Number, after.Rows[0].Name, run.Row(0).Name)
	}
}

// TestTheListBeforeARunTakesALinkForAFile gives a link that points at nothing the
// name of the first file. The run will not write over it, so the list may not
// show that name: in a folder that can be read, and in one that only answers
// about a name at a time.
func TestTheListBeforeARunTakesALinkForAFile(t *testing.T) {
	folder := t.TempDir()
	settled, err := textsAndPictures(t, folder).Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(folder, "txt_0001.txt")
	plantLink(t, filepath.Join(folder, "nowhere"), link)
	if _, err := os.Stat(link); err == nil {
		t.Fatal("the link leads somewhere, so this is not what it asks about")
	}
	number := func() int {
		// A folder that answers nothing must not keep the search going for good.
		ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
		defer stop()
		look, err := settled.Look(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return look.Number
	}
	if n := number(); n != 2 {
		t.Errorf("the first name is a link and the list carries the number %d", n)
	}
	if runtime.GOOS == "windows" {
		return
	}
	t.Cleanup(func() { _ = os.Chmod(folder, 0o755) })
	for mode, want := range map[os.FileMode]int{0o300: 2, 0: 1} {
		if err := os.Chmod(folder, mode); err != nil {
			t.Fatal(err)
		}
		if _, err := os.ReadDir(folder); err == nil {
			t.Skip("this process lists a folder nobody may read, so the other way of asking cannot be reached")
		}
		if n := number(); n != want {
			t.Errorf("in a folder with the permissions %v the list carries the number %d and not %d", mode, n, want)
		}
	}
}

// TestDeletingARunTakesNothingButItsOwnFiles deletes the files of one run in a
// folder that holds another run, a file of somebody else, and a file of the run
// that was changed after it.
func TestDeletingARunTakesNothingButItsOwnFiles(t *testing.T) {
	folder := t.TempDir()
	settled, err := textsAndPictures(t, folder).Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	first := ranToItsEnd(t, "first", settled, results.Whole)
	second := ranToItsEnd(t, "second", settled, results.Whole)
	theirs := filepath.Join(folder, "notes.txt")
	writeOrFail(t, theirs, []byte("written by a person"))
	changed := first.Path(1)
	writeOrFail(t, changed, []byte("changed by a person after the run"))

	gone := removed(t, first)
	if gone.Err != nil || gone.Gone != 5 || gone.Stayed != 1 {
		t.Errorf("of six files with one changed %d were deleted and %d stayed: %v", gone.Gone, gone.Stayed, gone.Err)
	}
	for _, path := range []string{theirs, changed, first.Manifest, second.Manifest} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("deleting the first run took %s: %v", filepath.Base(path), err)
		}
	}
	if said := notOnTheDisk(second); said != "" {
		t.Errorf("deleting the first run touched the second: %s", said)
	}
	// The canary: the first run is not whole any more, and that has to be seen.
	if notOnTheDisk(first) == "" {
		t.Fatal("deleted files pass for files that are there")
	}

	// A manifest that is not the one the run saved says nothing of its files.
	otherwise(t, second.Manifest)
	if refused := removed(t, second); !errors.Is(refused.Err, results.ErrReplaced) || refused.Gone != 0 {
		t.Errorf("with another manifest %d files were deleted: %v", refused.Gone, refused.Err)
	}
	if said := notOnTheDisk(second); said != "" {
		t.Error(said)
	}

	// Once everything of a run goes, its manifest goes as well.
	third := ranToItsEnd(t, "third", settled, results.Whole)
	if whole := removed(t, third); whole.Err != nil || whole.Gone != 6 || whole.Stayed != 0 {
		t.Errorf("of six files %d were deleted and %d stayed: %v", whole.Gone, whole.Stayed, whole.Err)
	}
	if _, err := os.Stat(third.Manifest); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the manifest of a run with no files left is still there: %v", err)
	}
}

// TestInstructionsSomebodyWroteIntoStay deletes a run whose instructions a person
// wrote notes into. The files go, and the page with the notes does not.
func TestInstructionsSomebodyWroteIntoStay(t *testing.T) {
	folder := t.TempDir()
	set := textsAndPictures(t, folder)
	set.Put(core.TargetAddress(1, recipe.KeyPurpose), "See that a text goes through")
	settled, err := set.Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	first := ranToItsEnd(t, "first", settled, results.Whole)
	second := ranToItsEnd(t, "second", settled, results.Whole)
	if first.Instructions == "" || second.Instructions == "" {
		t.Fatal("a run with a purpose wrote no instructions, so there is nothing to write into")
	}
	otherwise(t, first.Instructions)
	gone := removed(t, first)
	if gone.Err != nil || gone.Gone != 6 || gone.Edited != first.Instructions {
		t.Errorf("%d files were deleted and %q is said to stay: %v", gone.Gone, gone.Edited, gone.Err)
	}
	if _, err := os.Stat(first.Instructions); err != nil {
		t.Errorf("the page somebody wrote into is gone: %v", err)
	}
	if _, err := os.Stat(first.Manifest); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("no file of the run is left and its manifest is: %v", err)
	}
	// The canary: instructions nobody touched go with the files.
	whole := removed(t, second)
	if _, err := os.Stat(second.Instructions); !errors.Is(err, os.ErrNotExist) || whole.Edited != "" {
		t.Errorf("instructions nobody wrote into stayed as well: %q, %v", whole.Edited, err)
	}
}

func removed(t *testing.T, run *results.Run) *results.Removal {
	t.Helper()
	l := newLoop(t)
	job := jobs.New(l.post, func(*jobs.Job) {}).Add("deleting", results.Remove(run, core.Memory{}))
	l.until("the files to go", func() bool { return job.State == jobs.Ended })
	return job.Outcome.(*results.Removal)
}
