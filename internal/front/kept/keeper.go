package kept

import (
	"slices"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// Keeper holds what is remembered now and writes every change of it beside the window,
// because a disk may take its time.
//
// It belongs to the thread of the surface. One write runs at a time and the changes made
// meanwhile wait for it, so what was said last about a thing is what the file ends with.
type Keeper struct {
	now    Kept
	file   ownfile.File
	post   func(func())
	failed func(error)
	// told says that a person knows already that the file cannot be used. They hear of it
	// again only when it worked in between.
	told bool
	// waiting are the changes the file does not have yet. Those a write could not make
	// are among them, and go with the next one.
	waiting []edit
	// writing is the write that runs now, or nil while none does.
	writing *writing
	// counted is the last day of work this window has put in the file.
	counted string
}

// writing is one write of changes to the file. It has ended when over is closed, and err
// is why it could not be made.
type writing struct {
	work []edit
	err  error
	over chan struct{}
}

// chosen are the changes a person made, which are tried again until the file has them.
// Nobody waits for them any more by then.
func (w *writing) chosen() []edit {
	var out []edit
	for _, e := range w.work {
		if !e.note {
			out = append(out, edit{do: e.do, of: e.of})
		}
	}
	return out
}

// promised says that a person waits to hear of one of them.
func (w *writing) promised() bool {
	return slices.ContainsFunc(w.work, func(e edit) bool { return !e.note && e.saved != nil })
}

// edit is a change on its way to the file.
type edit struct {
	do func(*Kept)
	// saved hears that the file has it, on the thread of the surface.
	saved func()
	// tried is closed once the file has it or was not to be written.
	tried chan struct{}
	// of is what the change is about, when it says all there is to say about that.
	of string
	// note is a note of the program itself. Nobody misses it, so when the disk refuses it,
	// it is let go of without a word.
	note bool
}

// NewKeeper is a keeper of what a file remembers. The file is read here, because the
// first screen shows it. failed hears of a file that cannot be read or written.
func NewKeeper(file ownfile.File, post func(func()), failed func(error)) *Keeper {
	k := &Keeper{file: file, post: post, failed: failed}
	now, err := Read(file)
	if err != nil {
		post(func() { k.tell(err) })
	}
	if chosen := now.UnreadChoices(); len(chosen) > 0 {
		post(func() { failed(&UnreadError{Members: chosen}) })
	}
	k.now = now
	return k
}

// Now is what is remembered. A change that could not be written is there too, until the
// window is closed.
func (k *Keeper) Now() Kept { return k.now }

// Path is the file, for a sentence about it.
func (k *Keeper) Path() string { return k.file.Path() }

// Change changes what is remembered, here at once and in the file soon after.
func (k *Keeper) Change(do func(*Kept)) {
	do(&k.now)
	k.waiting = append(k.waiting, edit{do: do})
	k.write()
}

// Latest is Change for something that is remembered as a whole, such as a set. A change of the
// same thing that still waits is let go of: the file would hold it for a moment only, and
// a disk that refuses them would leave more of them here with every run.
func (k *Keeper) Latest(of string, do func(*Kept)) {
	do(&k.now)
	k.waiting = slices.DeleteFunc(k.waiting, func(e edit) bool { return e.of == of })
	k.waiting = append(k.waiting, edit{do: do, of: of})
	k.write()
}

// Leave keeps the set that is on the screen, in place of one the file does not have yet.
func (k *Keeper) Leave(set string) {
	k.Latest(memberSet, func(to *Kept) { to.Leave(set) })
}

// Promise is Change for something a person waits to hear of. saved hears that the file has
// it, and a file that does not take it is told of even when that is known already.
func (k *Keeper) Promise(do func(*Kept), saved func()) {
	do(&k.now)
	k.waiting = append(k.waiting, edit{do: do, saved: saved})
	k.write()
}

// Before is Change for something the file has to say before what comes next is begun. That is
// begun beside the window, and waits until the file has it or cannot be written.
func (k *Keeper) Before(do func(*Kept)) (tried <-chan struct{}) {
	do(&k.now)
	e := edit{do: do, tried: make(chan struct{})}
	k.waiting = append(k.waiting, e)
	k.write()
	return e.tried
}

// Worked counts a day on which the program did what somebody asked of it. ask hears when it
// is time to ask for support, with the number of such days. That is once in the life of the
// file, and only after the file says that it happened: a program that stops at this very
// moment asks never, and not twice.
//
// The count is in the file alone, because another window counts there as well. A day this
// one has put there is not written again.
func (k *Keeper) Worked(day string, ask func(days uint)) {
	if k.now.SupportAsked || day == k.counted {
		return
	}
	var days uint
	k.waiting = append(k.waiting, edit{note: true, do: func(to *Kept) { days = to.Worked(day) }, saved: func() {
		k.counted = day
		if days > 0 {
			k.now.SupportAsked = true
			ask(days)
		}
	}})
	k.write()
}

func (k *Keeper) write() {
	if k.writing != nil || len(k.waiting) == 0 {
		return
	}
	w := &writing{work: k.waiting, over: make(chan struct{})}
	k.waiting, k.writing = nil, w
	jobs.Beside(k.post, func() {
		defer close(w.over)
		w.err = put(k.file, w.work)
		k.post(func() { k.wrote(w) })
	})
}

// put makes changes in the file, and lets go of whoever waits for that.
func put(file ownfile.File, work []edit) error {
	err := change(file, work)
	for _, e := range work {
		if e.tried != nil {
			close(e.tried)
		}
	}
	return err
}

// wrote hears the end of a write on the thread of the surface.
func (k *Keeper) wrote(w *writing) {
	k.writing = nil
	if w.err != nil {
		k.refused(w)
		return
	}
	k.told = false
	for _, e := range w.work {
		if e.saved != nil {
			e.saved()
		}
	}
	k.write()
}

// refused hears that the file did not take the changes. What a person chose waits for the next
// write. That one begins now only for what came meanwhile and was not tried yet, when somebody
// waits for it or when it is all there is: a disk that refuses is not asked over and over.
func (k *Keeper) refused(w *writing) {
	chosen := w.chosen()
	again := len(chosen) == 0 || slices.ContainsFunc(k.waiting, func(e edit) bool { return e.tried != nil })
	k.waiting = append(chosen, k.waiting...)
	if len(chosen) > 0 {
		k.told = k.told && !w.promised()
		k.tell(w.err)
	}
	if again {
		k.write()
	}
}

func (k *Keeper) tell(err error) {
	if !k.told {
		k.told = true
		k.failed(err)
	}
}

// finishWithin is how long a window that is closed already waits for the disk.
const finishWithin = 2 * time.Second

// unwritten is what the file does not have once the write that runs now has ended.
func (k *Keeper) unwritten() []edit {
	w := k.writing
	if w == nil {
		return k.waiting
	}
	if <-w.over; w.err == nil {
		return k.waiting
	}
	return append(w.chosen(), k.waiting...)
}

// Finish writes what is not in the file yet. It is for the end of the program, when the
// thread of the surface is gone and nothing posted to it is heard any more, a write that
// failed just now among it.
func (k *Keeper) Finish() {
	last := make(chan struct{})
	jobs.Beside(k.post, func() {
		defer close(last)
		if left := k.unwritten(); len(left) > 0 {
			_ = put(k.file, left)
		}
	})
	select {
	case <-last:
	case <-time.After(finishWithin):
	}
}
