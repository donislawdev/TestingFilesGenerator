// Package jobs does the work a screen asks for beside that screen, so making a
// thousand files never stops anybody from setting up the next ones.
//
// Everything here belongs to the one thread a surface has. A worker touches
// nothing of it: what it has to say goes through post, which every toolkit has
// a way to do, and that is why nothing is locked.
package jobs

import (
	"context"
	"fmt"
	"maps"
	"runtime/debug"
	"slices"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
)

// Work is one thing to do. It says how far it is as often as it likes, stops
// when ctx does, and hands back what it came to - of a kind the one who asked
// for it knows.
type Work func(ctx context.Context, say func(Progress)) any

// Progress is how far a job is: how many files are planned out of how many, and
// from the first one that is written on, how far the writing is.
type Progress struct {
	Planned, ToPlan int
	engine.Progress
	// Checked and Removed are how far deleting files is, out of ToRemove. All of
	// them are checked before the first one goes.
	Checked, Removed, ToRemove int
	// Read is how many bytes a tool is through, out of ToRead. While it still looks for
	// what there is to read, Found is how many files that is so far.
	Read, ToRead, Found int64
}

// Writes says that files are being written, so planning them is over.
func (p Progress) Writes() bool { return p.FilesTotal > 0 }

// Share is how much of what is being done now is done, from 0 to 1.
func (p Progress) Share() float64 {
	switch {
	case p.Writes():
		return float64(p.Percent()) / 100
	case p.ToPlan > 0:
		return float64(p.Planned) / float64(p.ToPlan)
	case p.ToRemove > 0:
		return float64(p.Checked+p.Removed) / float64(2*p.ToRemove)
	case p.ToRead > 0:
		return min(1, float64(p.Read)/float64(p.ToRead))
	}
	return 0
}

// State is where a job stands.
type State int

const (
	// Waiting for the jobs asked for before it.
	Waiting State = iota
	Running
	// Stopping has been asked to stop and is finishing the file it is in.
	Stopping
	// Ended came to something, whole or not.
	Ended
	// Dropped was taken back before it began.
	Dropped
)

// Job is one piece of work and how it is going.
type Job struct {
	Title string
	// Deletes says that the job takes files away and makes none, so a surface
	// knows what to call it before it has said anything itself.
	Deletes  bool
	State    State
	Progress Progress
	// Elapsed is how long it had run when it last said how far it was.
	Elapsed time.Duration
	// Outcome is what the work handed back, once it has ended.
	Outcome any

	work   Work
	cancel context.CancelFunc
	// done is closed by the worker after its last word has been posted, so
	// whoever waits for it finds that word at least on its way.
	done chan struct{}
}

// Queue is the jobs of a program, one at a time and in the order they were asked
// for. Two runs at once would share one disk and one memory limit, and each
// would take longer than it takes alone.
type Queue struct {
	post    func(func())
	changed func(*Job)
	// jobs is the one that runs and those behind it.
	jobs []*Job
	shut bool
}

// New is an empty queue. post runs a function on the thread of the surface, soon
// and without waiting for it. changed is told on that thread about every job
// that moved.
func New(post func(func()), changed func(*Job)) *Queue {
	return &Queue{post: post, changed: changed}
}

// Add puts work at the end of the queue, and starts it when nothing is before it.
func (q *Queue) Add(title string, work Work) *Job { return q.add(&Job{Title: title, work: work}) }

// AddDeleting is Add for work that takes files away.
func (q *Queue) AddDeleting(title string, work Work) *Job {
	return q.add(&Job{Title: title, Deletes: true, work: work})
}

func (q *Queue) add(j *Job) *Job {
	j.done = make(chan struct{})
	if q.shut {
		j.State = Dropped
		return j
	}
	q.jobs = append(q.jobs, j)
	if len(q.jobs) == 1 {
		q.start()
	}
	q.changed(j)
	return j
}

// Now is the job that runs, or nil.
func (q *Queue) Now() *Job {
	if len(q.jobs) == 0 {
		return nil
	}
	return q.jobs[0]
}

// Behind is the jobs that wait for it, the next one first.
func (q *Queue) Behind() []*Job {
	if len(q.jobs) < 2 {
		return nil
	}
	return slices.Clone(q.jobs[1:])
}

// start sets the first job going. Its handle is there before the worker is: the
// other way round, closing the program in between would find nothing to stop and
// end somewhere inside a file.
func (q *Queue) start() {
	j := q.jobs[0]
	ctx, cancel := context.WithCancel(context.Background())
	j.State, j.cancel = Running, cancel
	go func() {
		defer close(j.done)
		defer cancel()
		defer fell(q.post)
		outcome := j.work(ctx, q.telling(j))
		q.post(func() { q.ended(j, outcome) })
	}()
}

// Beside does something next to a surface that is over soon and needs no place in
// the queue.
func Beside(post func(func()), do func()) {
	go func() {
		defer fell(post)
		do()
	}()
}

// Turns does such things as well, and those about the same thing one after another in the
// order they were asked for. It belongs to the thread of the surface.
type Turns struct {
	// last is closed once what was asked for last about a thing has ended.
	last map[string]chan struct{}
}

// Beside does something about a thing next to a surface.
func (t *Turns) Beside(post func(func()), about string, do func()) {
	maps.DeleteFunc(t.last, func(_ string, over chan struct{}) bool {
		select {
		case <-over:
			return true
		default:
			return false
		}
	})
	if t.last == nil {
		t.last = map[string]chan struct{}{}
	}
	before, over := t.last[about], make(chan struct{})
	t.last[about] = over
	Beside(post, func() {
		defer close(over)
		if before != nil {
			<-before
		}
		do()
	})
}

// fell hands a mistake in this program that ended some work to the thread of the
// surface. On the thread of the work it would end the program without a word. The
// thread of the surface has a way to tell a person first.
func fell(post func(func())) {
	if what := recover(); what != nil {
		said := fmt.Sprintf("%v\n\n%s", what, debug.Stack())
		post(func() { panic(said) })
	}
}

// telling is what a worker says its progress to. It thins that out before
// anything crosses over to the surface.
func (q *Queue) telling(j *Job) func(Progress) {
	began, pace := time.Now(), Pace{}
	return func(p Progress) {
		now := time.Now()
		if !pace.Allow(now) {
			return
		}
		q.post(func() { q.heard(j, p, now.Sub(began)) })
	}
}

// heard takes in how far a job is. Once somebody pressed Stop it is dropped,
// because a bar that moves on would say the press did nothing.
func (q *Queue) heard(j *Job, p Progress, elapsed time.Duration) {
	if j.State != Running {
		return
	}
	j.Progress, j.Elapsed = p, elapsed
	q.changed(j)
}

func (q *Queue) ended(j *Job, outcome any) {
	j.State, j.Outcome, j.work = Ended, outcome, nil
	// The place in the array under the list would hold the job, and with it every
	// file of the run, until the array is made anew.
	q.jobs = slices.Delete(q.jobs, 0, 1)
	if len(q.jobs) > 0 {
		q.start()
	}
	q.changed(j)
	if next := q.Now(); next != nil {
		q.changed(next)
	}
}

// Stop asks a job to stop and returns at once. One that has not begun leaves the
// queue. One that runs finishes the file it is in, which on a slow disk takes as
// long as the disk does.
func (q *Queue) Stop(j *Job) {
	switch j.State {
	case Waiting:
		j.State, j.work = Dropped, nil
		q.jobs = slices.DeleteFunc(q.jobs, func(one *Job) bool { return one == j })
	case Running:
		j.State = Stopping
		j.cancel()
	case Stopping, Ended, Dropped:
		return
	}
	q.changed(j)
}

// Open takes work again after a Close that came to nothing, because the surface stayed.
func (q *Queue) Open() { q.shut = false }

// Close stops everything and takes no more work. The function it hands back
// waits until no file is being written, and it is called off the thread of the
// surface, so a window goes on drawing while a disk is slow.
func (q *Queue) Close() (wait func()) {
	q.shut = true
	for _, j := range q.Behind() {
		q.Stop(j)
	}
	now := q.Now()
	if now == nil {
		return func() { /* nothing is being made, so there is nothing to wait for */ }
	}
	q.Stop(now)
	return func() { <-now.done }
}
