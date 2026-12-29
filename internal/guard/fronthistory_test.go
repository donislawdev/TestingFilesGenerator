package guard

import (
	"context"
	"os"
	"runtime"
	"testing"
	"weak"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// A run of a million files is a million rows, so a screen holds the files of one
// run, the one somebody looks at. These ask that it holds that one for as long as
// it is looked at, and lets go of everything else.

// TestTheRunSomebodyLooksAtKeepsItsFiles makes four runs, looks at an older one
// while the next ends, and goes to another while the files of the first are read.
func TestTheRunSomebodyLooksAtKeepsItsFiles(t *testing.T) {
	folder := t.TempDir()
	settled := settledSmall(t, folder, "2")
	run := func(title string) *results.Run { return ranToItsEnd(t, title, settled, results.Whole) }
	first, second, third := run("first"), run("second"), run("third")
	history := &results.History{}
	history.Add(first)
	history.Add(second)
	if history.Shown() != second || first.Held() {
		t.Fatal("the newest run is not the one that is looked at")
	}
	// Somebody goes back to the first, and to the second before it is read. The
	// reading goes on beside the screen, which is what a race detector looks at.
	history.Show(1)
	type answer struct {
		files results.Files
		err   error
	}
	read := make(chan answer)
	go func() {
		files, err := first.Read(context.Background())
		read <- answer{files, err}
	}()
	history.Show(0)
	late := <-read
	if late.err != nil {
		t.Fatal(late.err)
	}
	if history.Hold(first, late.files) || first.Held() {
		t.Error("files of a run nobody looks at any more were kept")
	}
	history.Show(1)
	if !history.Hold(first, late.files) || first.Len() != 2 {
		t.Fatalf("the run that is looked at has %d files and made 2", first.Len())
	}
	history.AddBehind(third)
	if history.Shown() != first || first.Len() != 2 || third.Held() {
		t.Error("a run that ended took the list away from the one somebody looks at")
	}
	// Runs are dropped from the back, from the front and from under the eyes.
	history.Drop(second)
	if history.Shown() != first || history.At() != 1 {
		t.Errorf("after a run between was dropped, the one at %d is looked at", history.At())
	}
	history.Drop(first)
	if history.Shown() != third {
		t.Error("the run that is left is not the one that is looked at")
	}
	history.Drop(third)
	if history.Shown() != nil {
		t.Error("a history of no runs shows one")
	}
	if history.AddBehind(third); history.Shown() != third {
		t.Error("the only run there is stands behind another one")
	}
}

// TestARunStoppedInsideItsFirstFileLeavesNothing stops before anything is whole,
// and makes the same files again to see that they are not numbered.
func TestARunStoppedInsideItsFirstFileLeavesNothing(t *testing.T) {
	folder := t.TempDir()
	settled := settledSmall(t, folder, "2")
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	wrote := false
	outcome := results.Make("stopped", "", settled)(ctx, func(p jobs.Progress) {
		if p.Writes() {
			wrote = true
			stop()
		}
	})
	run := outcome.(*results.Run)
	if !wrote || run.Ending != results.Stopped {
		t.Fatalf("the run ended as %d (%v), so it was not stopped while it wrote", run.Ending, run.Err)
	}
	if run.Made > 0 {
		t.Skipf("%d files were whole before the run could stop, so this says nothing", run.Made)
	}
	left, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 || run.Manifest != "" {
		t.Errorf("a run that made no file left %d names behind and speaks of the list %q", len(left), run.Manifest)
	}
	look, wrong := lookedAt(t, settled)
	if wrong != nil || look.Number > 1 {
		t.Errorf("the next run would be numbered %d (%v) and the folder is empty", look.Number, wrong)
	}
	// The canary: a run that made its files does make the next one take a number.
	ranToItsEnd(t, "whole", settled, results.Whole)
	if look, _ = lookedAt(t, settled); look.Number < 2 {
		t.Fatal("a folder that holds such files gives their names again")
	}
}

// TestAQueueLetsGoOfWhatHasEnded asks the collector whether the outcome of a job
// is still held, once nobody but the queue could hold it.
func TestAQueueLetsGoOfWhatHasEnded(t *testing.T) {
	type outcome [1 << 16]byte
	l := newLoop(t)
	queue := jobs.New(l.post, func(*jobs.Job) {})
	var held, kept weak.Pointer[outcome]
	mine := new(outcome)
	kept = weak.Make(mine)
	func() {
		job := queue.Add("made", func(context.Context, func(jobs.Progress)) any {
			out := new(outcome)
			held = weak.Make(out)
			return out
		})
		l.until("the job to end", func() bool { return job.State == jobs.Ended })
		if held.Value() == nil {
			t.Fatal("the outcome was gone while the job still had it")
		}
	}()
	for range 3 {
		runtime.GC()
	}
	if held.Value() != nil {
		t.Error("the queue holds what the last job made, and a job can make a million files")
	}
	// The canary: something that is held is not collected.
	if kept.Value() == nil {
		t.Fatal("the collector took what is still in use, so this cannot tell")
	}
	runtime.KeepAlive(mine)
	runtime.KeepAlive(queue)
}

// settledSmall is a set of a few small text files, ready to be made.
func settledSmall(t *testing.T, folder, count string) state.Settled {
	t.Helper()
	set := state.NewSet(folder)
	set.Add("txt")
	set.Put(core.TargetAddress(1, recipe.KeyCount), count)
	set.Put(core.TargetAddress(1, recipe.KeySize), "2 KB")
	settled, err := set.Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	return settled
}

func lookedAt(t *testing.T, settled state.Settled) (state.Look, error) {
	t.Helper()
	return settled.Look(context.Background())
}
