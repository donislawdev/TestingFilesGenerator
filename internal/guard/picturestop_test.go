package guard

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	pic "github.com/donislawdev/TestingFilesGenerator/internal/format/picture"
)

// A picture format stops writing soon after the run it belongs to is stopped.
//
// Ctrl+C reaches a generator only through its context, and a generator that
// notices it and writes on regardless keeps a stopped run going: webp did,
// coding a picture to its last row after the stop, 5.2 s for 600 MB (O279,
// measured 2026-10-14 through a page carrying the picture). A picture inside a
// page or a mail message is written by the same generator, so this holds them
// too.
//
// Counted in bytes rather than timed, so a slow machine cannot turn it red and
// a fast one cannot hide the defect: the writer below stops the run once the
// first MiB has reached it, and what comes after has to be a small part of the
// file rather than all of it.

// stoppingWriter cancels a run once a number of bytes have reached it, and
// keeps counting what still arrives.
type stoppingWriter struct {
	cancel context.CancelFunc
	after  int64
	n      int64
}

func (s *stoppingWriter) Write(p []byte) (int, error) {
	s.n += int64(len(p))
	if s.n >= s.after {
		s.cancel()
	}
	return len(p), nil
}

func TestEveryPictureFormatStopsSoonAfterARunIsStopped(t *testing.T) {
	const size, stopAt = int64(64 << 20), int64(1 << 20)
	formats := pic.Formats()
	if len(formats) == 0 {
		t.Fatal("this build has no picture format, so nothing below is asked")
	}
	for _, id := range formats {
		d, err := format.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		p, err := d.Generator.Plan(format.Request{Bytes: size, Seed: 7741, Label: true})
		if err != nil {
			t.Errorf("%s: %d B cannot be planned, so its stop is not asked: %v", id, size, err)
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		w := &stoppingWriter{cancel: cancel, after: stopAt}
		err = d.Generator.Write(ctx, w, p)
		cancel()
		if !errors.Is(err, context.Canceled) {
			t.Errorf("%s: stopped after 1 MiB of %d B and the write ended with %v, not the stop", id, size, err)
		}
		if w.n > size/4 {
			t.Errorf("%s: stopped after 1 MiB and wrote %d B of %d B before it noticed", id, w.n, size)
		}
	}
}

// fullDisk takes the first bytes of a file and refuses the rest. It is also the
// context the file is written under, and counts how often the generator asks it
// whether to go on: over the whole file, or since a write failed.
type fullDisk struct {
	context.Context
	room  int64
	asked atomic.Int64
}

var errDiskFull = errors.New("guard: no space left on the disk")

func (f *fullDisk) Write(p []byte) (int, error) {
	if int64(len(p)) > f.room {
		if f.room >= 0 {
			f.asked.Store(0)
		}
		f.room = -1
		return 0, errDiskFull
	}
	f.room -= int64(len(p))
	return len(p), nil
}

func (f *fullDisk) Done() <-chan struct{} { f.asked.Add(1); return f.Context.Done() }
func (f *fullDisk) Err() error            { f.asked.Add(1); return f.Context.Err() }

// A picture that cannot be written any more is not drawn to its end.
//
// Every picture format hands the failure on, so the run said the right thing
// either way. webp said it after coding every row left, 2.3 s for 256 MiB
// (measured 2026-12-25), while a window waited for it.
//
// Counted in questions rather than timed, for the reason given above: a
// generator asks whether to go on every few rows, so one that draws on after a
// failed write goes on asking.
func TestEveryPictureFormatStopsSoonAfterItsFileCannotBeWritten(t *testing.T) {
	const size, limit = int64(64 << 20), 8
	asks := func(d format.Descriptor, room int64) (int64, error) {
		p, err := d.Generator.Plan(format.Request{Bytes: size, Seed: 7741, Label: true})
		if err != nil {
			t.Fatalf("%s: %d B cannot be planned: %v", d.ID, size, err)
		}
		disk := &fullDisk{Context: context.Background(), room: room}
		err = d.Generator.Write(disk, disk, p)
		return disk.asked.Load(), err
	}
	formats := pic.Formats()
	if len(formats) == 0 {
		t.Fatal("this build has no picture format, so nothing below is asked")
	}
	for _, id := range formats {
		d, err := format.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		whole, err := asks(d, size)
		if err != nil {
			t.Fatalf("%s: a disk with room for the file refused it: %v", id, err)
		}
		after, err := asks(d, 64<<10)
		if !errors.Is(err, errDiskFull) {
			t.Errorf("%s: the disk was full after 64 KiB of %d B and the write ended with %v", id, size, err)
		}
		t.Logf("%s asks %d times over a whole file and %d times after a write failed", id, whole, after)
		// The canary: a format that asks no oftener than this over a whole
		// file tells nothing here, whatever it does after a failure. The
		// fewest was 76 on 2026-12-25.
		if whole <= limit {
			t.Errorf("%s asks whether to stop %d times over %d B, too seldom to tell drawing on from stopping", id, whole, size)
		}
		if after > limit {
			t.Errorf("%s: a write failed after 64 KiB and the picture was drawn on, asking %d more times whether to stop", id, after)
		}
	}
}
