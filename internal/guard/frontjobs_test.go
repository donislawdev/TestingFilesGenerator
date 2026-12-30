package guard

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// loop is the thread of a surface: what workers post runs here and nowhere else,
// which is what the race detector then holds the queue to.
type loop struct {
	t    *testing.T
	said chan func()
}

func newLoop(t *testing.T) *loop { return &loop{t: t, said: make(chan func(), 1024)} }

func (l *loop) post(f func()) { l.said <- f }

// until runs what is posted until something holds, and fails when it does not
// within a time no working queue needs.
func (l *loop) until(what string, holds func() bool) {
	l.t.Helper()
	late := time.After(30 * time.Second)
	for !holds() {
		select {
		case f := <-l.said:
			f()
		case <-late:
			l.t.Fatalf("waited 30 seconds for %s", what)
		}
	}
}

// together counts how much of something goes on at once.
type together struct{ now, most atomic.Int32 }

func (c *together) begins() { c.most.Store(max(c.most.Load(), c.now.Add(1))) }
func (c *together) ends()   { c.now.Add(-1) }

// TestJobsRunOneAtATimeAndInOrder asks the queue for five jobs, takes one back
// while it waits and stops one while it runs.
func TestJobsRunOneAtATimeAndInOrder(t *testing.T) {
	// The canary: two at once have to be seen, or one at a time says nothing.
	var two together
	two.begins()
	two.begins()
	if two.most.Load() != 2 {
		t.Fatal("two jobs at once are not seen, so this cannot tell")
	}
	l := newLoop(t)
	var running together
	var order []string
	queue := jobs.New(l.post, func(j *jobs.Job) {
		if j.State == jobs.Ended {
			order = append(order, j.Title)
		}
	})
	// Each job waits until it is let go or stopped, so the test decides when.
	gate := map[string]chan struct{}{}
	add := func(title string) *jobs.Job {
		gate[title] = make(chan struct{})
		open := gate[title]
		return queue.Add(title, func(ctx context.Context, say func(jobs.Progress)) any {
			running.begins()
			defer running.ends()
			say(jobs.Progress{Progress: engine.Progress{FilesDone: 1, FilesTotal: 2}})
			select {
			case <-open:
				return "made"
			case <-ctx.Done():
				return "stopped"
			}
		})
	}
	first, second, third := add("first"), add("second"), add("third")
	l.until("the first job to say how far it is", func() bool { return first.Progress.FilesDone == 1 })
	if second.State != jobs.Waiting || queue.Now() != first || len(queue.Behind()) != 2 {
		t.Fatalf("the second job is in state %d while the first runs", second.State)
	}
	queue.Stop(second)
	if second.State != jobs.Dropped || len(queue.Behind()) != 1 {
		t.Fatal("a job taken back before it began is still in the queue")
	}
	close(gate["first"])
	l.until("the third job to run", func() bool { return third.State == jobs.Running })
	queue.Stop(third)
	if third.State != jobs.Stopping {
		t.Fatal("a job asked to stop does not say it is stopping")
	}
	fourth := add("fourth")
	l.until("the fourth job to run", func() bool { return fourth.State == jobs.Running })
	if first.Outcome != "made" || third.Outcome != "stopped" {
		t.Errorf("the jobs came to %v and %v", first.Outcome, third.Outcome)
	}
	waited := make(chan struct{})
	wait := queue.Close()
	go func() { wait(); close(waited) }()
	l.until("the last job to end after the queue was closed", func() bool { return fourth.State == jobs.Ended })
	<-waited
	if late := add("late"); late.State != jobs.Dropped {
		t.Error("a closed queue took another job")
	}
	if got := strings.Join(order, " "); got != "first third fourth" {
		t.Errorf("the jobs ended in the order %q", got)
	}
	if running.most.Load() != 1 {
		t.Errorf("%d jobs ran at once", running.most.Load())
	}
}

// TestOnlyTheNewestQuestionIsAnswered asks one question that is slow and deaf to
// being dropped, then nineteen more while it is still being worked on.
func TestOnlyTheNewestQuestionIsAnswered(t *testing.T) {
	const last = 20
	// The canary: an answer to a question that was dropped has to be named.
	if onlyTheLast([]int{1, last}, last) == "" {
		t.Fatal("an answer nobody waits for passes, so this cannot tell")
	}
	l := newLoop(t)
	var working together
	latest := jobs.NewLatest(l.post, time.Millisecond)
	var answered []int
	begun, letGo := make(chan struct{}), make(chan struct{})
	ask := func(i int, work func()) {
		latest.Ask(func(context.Context) func() {
			working.begins()
			defer working.ends()
			work()
			return func() { answered = append(answered, i) }
		})
	}
	ask(1, func() { close(begun); <-letGo })
	<-begun
	for i := 2; i <= last; i++ {
		ask(i, func() { /* answered at once */ })
	}
	close(letGo)
	l.until("the last question to be answered", func() bool { return slices.Contains(answered, last) })
	if said := onlyTheLast(answered, last); said != "" {
		t.Error(said)
	}
	if working.most.Load() != 1 {
		t.Errorf("%d questions were worked on at once", working.most.Load())
	}
}

func onlyTheLast(answered []int, last int) string {
	if len(answered) == 1 && answered[0] == last {
		return ""
	}
	return fmt.Sprintf("questions %v were answered and only %d was still asked", answered, last)
}

// TestARunLeavesWhatItsListSays makes real files and holds the disk, the list and
// the number in the bar against one another.
func TestARunLeavesWhatItsListSays(t *testing.T) {
	folder := t.TempDir()
	set := state.NewSet(folder)
	set.Add("txt")
	set.Add("pdf")
	set.Put(core.TargetAddress(1, recipe.KeyCount), "10")
	set.Put(core.TargetAddress(1, recipe.KeySize), "3 KB")
	set.Put(core.TargetAddress(1, core.KeyDamage), "zero-head")
	set.Put(core.TargetAddress(2, recipe.KeyCount), "4")
	set.Put(core.TargetAddress(2, recipe.KeySize), "20 KB")
	settled, err := set.Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	first := ranToItsEnd(t, "first", settled, results.Whole)
	sum := state.SumOf(settled.Targets)
	if first.Made != sum.Files || first.Bytes != sum.Least || first.Bytes != sum.Most {
		t.Errorf("the bar said %d files of %d B and the run made %d of %d B", sum.Files, sum.Least, first.Made, first.Bytes)
	}
	if said := notOnTheDisk(first); said != "" {
		t.Error(said)
	}
	if first.Counts["accept"] != 4 || first.Counts["reject"]+first.Counts["unspecified"] != 10 {
		t.Errorf("four whole and ten damaged files are counted as %v", first.Counts)
	}
	// The same run once more goes beside the first, which is what "Create again"
	// promises, and the first list is read back from its own manifest.
	history := &results.History{}
	history.Add(first)
	names := map[string]int64{}
	for i := range first.Len() {
		names[first.Row(i).Name] = first.Row(i).Bytes
	}
	second := ranToItsEnd(t, "second", settled, results.Whole)
	if second.Manifest == first.Manifest || second.Path(0) == first.Path(0) {
		t.Fatalf("the second run wrote over the first: %s", second.Path(0))
	}
	history.Add(second)
	if first.Held() || !second.Held() {
		t.Error("the files of a run nobody looks at are still in memory")
	}
	files, err := first.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	history.Show(1)
	if !history.Hold(first, files) {
		t.Fatal("the files of the run that is looked at were not taken")
	}
	for i := range first.Len() {
		if names[first.Row(i).Name] != first.Row(i).Bytes {
			t.Errorf("%s was read back as %d B", first.Row(i).Name, first.Row(i).Bytes)
		}
	}
	if len(names) != first.Len() || len(first.Showing("accept")) != 4 || len(first.Showing("")) != 14 {
		t.Errorf("%d files were read back, %d of them to accept", first.Len(), len(first.Showing("accept")))
	}
	// The canaries: a file that went away, and a manifest that is another one.
	if err := os.Remove(first.Path(2)); err != nil {
		t.Fatal(err)
	}
	if notOnTheDisk(first) == "" {
		t.Fatal("a file that is gone was not missed")
	}
	otherwise(t, first.Manifest)
	if _, err := first.Read(context.Background()); !errors.Is(err, results.ErrReplaced) {
		t.Errorf("the manifest of another run was read as this one's: %v", err)
	}
}

// TestAStoppedRunLeavesWholeFilesAndSaysWhich stops a run as soon as a file is
// written, and asks the disk for anything that is not whole.
func TestAStoppedRunLeavesWholeFilesAndSaysWhich(t *testing.T) {
	folder := t.TempDir()
	set := state.NewSet(folder)
	set.Add("txt")
	set.Put(core.TargetAddress(1, recipe.KeyCount), "400")
	set.Put(core.TargetAddress(1, recipe.KeySize), "256 KB")
	settled, err := set.Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	l := newLoop(t)
	// Stopped from inside the run, by the first file it speaks of. A press in the
	// queue waits for progress that is thinned out, and by then a fast disk may
	// hold all of them.
	made := results.Make("stopped", "", settled)
	job := jobs.New(l.post, func(*jobs.Job) {}).Add("stopped", func(ctx context.Context, say func(jobs.Progress)) any {
		ctx, stop := context.WithCancel(ctx)
		defer stop()
		return made(ctx, func(p jobs.Progress) {
			if p.FilesDone > 0 {
				stop()
			}
			say(p)
		})
	})
	l.until("the run to stop", func() bool { return job.State == jobs.Ended })
	run := job.Outcome.(*results.Run)
	if run.Ending != results.Stopped || run.Made == 0 || run.Made >= 400 {
		t.Fatalf("the run ended as %d with %d of 400 files (%v), so it was not stopped on its way", run.Ending, run.Made, run.Err)
	}
	if said := notOnTheDisk(run); said != "" {
		t.Error(said)
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(entries)) != run.Made+1 {
		t.Errorf("%d names are in the folder and the run speaks of %d files and a manifest", len(entries), run.Made)
	}
}

// TestARefusedRunMakesNothingAndSaysWhy asks for a file no format makes.
func TestARefusedRunMakesNothingAndSaysWhy(t *testing.T) {
	folder := t.TempDir()
	set := state.NewSet(folder)
	set.Add("pdf")
	set.Put(core.TargetAddress(1, recipe.KeySize), "1 B")
	settled, err := set.Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	run := ranToItsEnd(t, "refused", settled, results.Refused)
	if run.Err == nil || run.Manifest != "" || run.Len() != 0 {
		t.Errorf("a refused run says %v and left %q", run.Err, run.Manifest)
	}
	if entries, _ := os.ReadDir(folder); len(entries) != 0 {
		t.Errorf("a refused run left %d names behind", len(entries))
	}
}

// ranToItsEnd is a run that ended the way it had to.
func ranToItsEnd(t *testing.T, title string, settled state.Settled, want results.Ending) *results.Run {
	t.Helper()
	l := newLoop(t)
	queue := jobs.New(l.post, func(*jobs.Job) {})
	job := queue.Add(title, results.Make(title, "", settled))
	l.until(title+" to end", func() bool { return job.State == jobs.Ended })
	run := job.Outcome.(*results.Run)
	if run.Ending != want {
		t.Fatalf("%s ended as %d and had to end as %d: %v", title, run.Ending, want, run.Err)
	}
	return run
}

// notOnTheDisk is the first file of a list that is not there, or is another size.
func notOnTheDisk(run *results.Run) string {
	for i := range run.Len() {
		if run.NotMade(i) != "" {
			continue
		}
		info, err := os.Stat(filepath.Clean(run.Path(i)))
		if err != nil {
			return "the list says " + run.Row(i).Name + " and it is not there"
		}
		if info.Size() != run.Row(i).Bytes {
			return "the list has another size for " + run.Row(i).Name
		}
	}
	return ""
}

// TestWorkThatFallsOverIsToldToThePerson breaks each kind of work beside the window.
// On a thread of its own it would end the program without a word. The thread of the
// window has a way to say why first, so that is where it has to arrive.
func TestWorkThatFallsOverIsToldToThePerson(t *testing.T) {
	l := newLoop(t)
	broken := func() { panic("planted") }
	for name, begin := range map[string]func(){
		"a job": func() {
			jobs.New(l.post, func(*jobs.Job) {}).Add("broken", func(context.Context, func(jobs.Progress)) any { broken(); return nil })
		},
		"a question": func() {
			jobs.NewLatest(l.post, 0).Ask(func(context.Context) func() { broken(); return nil })
		},
		"something small": func() { jobs.Beside(l.post, broken) },
	} {
		begin()
		var said any
		func() {
			defer func() { said = recover() }()
			(<-l.said)()
		}()
		if first, _, _ := strings.Cut(fmt.Sprint(said), "\n"); first != "planted" {
			t.Errorf("%s fell over, and the window hears %q", name, first)
		}
	}
}
