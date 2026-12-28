package guard

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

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
	settled, err := set.Settle()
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
	settled, err := set.Settle()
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
	if len(planned) != files || len(said) < 2 || said[len(said)-1] != files {
		t.Fatalf("%d files were planned and the plan spoke %d times: %v", len(planned), len(said), said)
	}
	for i := 1; i < len(said); i++ {
		if said[i] <= said[i-1] {
			t.Errorf("after %d files the plan said %d", said[i-1], said[i])
		}
	}
	// A surface shows it as a share, and the writing after it as another one.
	half := jobs.Progress{Planned: files / 2, ToPlan: files}
	if half.Writes() || half.Share() != 0.5 {
		t.Errorf("half of a plan is shown as %v, writing %v", half.Share(), half.Writes())
	}
}

// TestDeletingARunTakesNothingButItsOwnFiles deletes the files of one run in a
// folder that holds another run, a file of somebody else, and a file of the run
// that was changed after it.
func TestDeletingARunTakesNothingButItsOwnFiles(t *testing.T) {
	folder := t.TempDir()
	settled, err := textsAndPictures(t, folder).Settle()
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
	saved, err := os.ReadFile(second.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	writeOrFail(t, second.Manifest, append(saved, 0x0A))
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

func removed(t *testing.T, run *results.Run) *results.Removal {
	t.Helper()
	l := newLoop(t)
	job := jobs.New(l.post, func(*jobs.Job) {}).Add("deleting", results.Remove(run, core.Memory{}))
	l.until("the files to go", func() bool { return job.State == jobs.Ended })
	return job.Outcome.(*results.Removal)
}
