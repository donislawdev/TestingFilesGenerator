// Package ownfile is a small file this program keeps for a person from one start to the
// next: what AI assistants may do, and what the window remembers.
//
// It knows where such a file stands and how it is changed, and nothing of what is in it.
// Whoever reads it meanwhile finds the old content or the new one, and two programs that
// change it at one moment do so one after the other.
package ownfile

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// folderName is the folder in the home of the person.
//
// The home folder rather than the settings folder of the system, on every
// system. Claude Desktop on Windows is installed as a package, and what a
// packaged app or anything it starts writes under AppData goes to a private
// copy that shadows the real one. Measured on 2026-12-22: a file written there
// from inside the app was in LocalCache of its package and nowhere else. A
// permission given from in there and taken away from an ordinary terminal
// would then have stayed on for exactly the app it was about. The home folder
// has one copy.
const folderName = ".testing-files-generator"

// Longest is the most of a file that is read. Ours are a few hundred bytes, and
// the server for assistants reads one at every request.
const Longest = 64 << 10

var (
	// ErrNoHome is a file of an account with no home folder, such as the user of
	// a container.
	ErrNoHome = errors.New("this account has no home folder")
	// ErrTooLong is a file longer than anything this program writes there.
	ErrTooLong = errors.New("the file is longer than anything this program writes")
)

// errTurnLost is a change whose turn somebody else took, because nothing was heard of it
// for too long.
var errTurnLost = errors.New("another program is changing the file")

// UnwrittenError is a change the disk did not take. The file is as it was.
type UnwrittenError struct{ Err error }

func (e *UnwrittenError) Error() string { return "the file was not changed: " + e.Err.Error() }
func (e *UnwrittenError) Unwrap() error { return e.Err }

// File is one of these files. The zero value belongs to an account with no home
// folder: it is never there, and it cannot be written.
type File struct{ path string }

// At is a file at a path, for a test.
func At(path string) File { return File{path: path} }

// Named is the file with a name in the folder of the person running this
// program.
func Named(name string) (File, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return File{}, ErrNoHome
	}
	return File{path: filepath.Join(home, folderName, name)}, nil
}

// Path is where the file is, whether it exists or not.
func (f File) Path() string { return f.path }

// Read is the whole content. A file that is not there is fs.ErrNotExist.
func (f File) Read() ([]byte, error) {
	if f.path == "" {
		return nil, fs.ErrNotExist
	}
	var in *os.File
	// Another program may be putting a new one in its place at this moment.
	err := patiently(func() (err error) {
		in, _, err = core.OpenRegular(f.path)
		return err
	})
	if err != nil {
		return nil, err
	}
	defer func() { _ = in.Close() }()
	content, err := io.ReadAll(io.LimitReader(in, Longest+1))
	if err == nil && len(content) > Longest {
		err = ErrTooLong
	}
	if err != nil {
		return nil, err
	}
	return content, nil
}

const (
	// heldFor is how long the same hold on the file has to be seen before it
	// counts as left behind by a program that was killed. A change takes a few
	// milliseconds.
	heldFor = 3 * time.Second
	// changesWithin is how long a change waits for its turn altogether.
	changesWithin = 10 * time.Second
)

// Change writes what edit answers, while nobody else does the same. edit is
// called once the turn is ours, so what it reads there is what it changes.
//
// Two programs can change a file at one moment - a terminal and the window - and
// the later one writes the whole of it from what it read before the earlier one
// wrote. What was taken back in between would quietly be there again. For the same reason
// edit is called once more when the turn went to somebody else meanwhile, as it does after
// a program was halted for a while: a computer that slept, or a debugger.
//
// An error of edit changes nothing and comes back as it is. One of the disk is an
// [UnwrittenError].
func (f File) Change(edit func() ([]byte, error)) error {
	for began := time.Now(); ; {
		err := f.change(edit)
		if !errors.Is(err, errTurnLost) || time.Since(began) > changesWithin {
			return err
		}
	}
}

func (f File) change(edit func() ([]byte, error)) error {
	ours, err := f.hold()
	if err != nil {
		return &UnwrittenError{Err: err}
	}
	defer ours.over()
	content, err := edit()
	if err != nil {
		return err
	}
	if ours.lost() {
		return &UnwrittenError{Err: errTurnLost}
	}
	// What a program killed while it wrote left behind would refuse every later
	// change. While the turn is ours nobody else is writing it.
	half := core.SiblingPath(f.path, core.WritingMarker)
	if left, err := os.Lstat(half); err == nil {
		_ = core.RemoveOwn(half, left)
	}
	if err := f.Write(content); err != nil {
		return &UnwrittenError{Err: err}
	}
	return nil
}

// turn is the right to change the file. It is ours for as long as the file that says so is
// the one we made.
type turn struct {
	lock string
	own  os.FileInfo
}

func (t turn) over()      { _ = core.RemoveOwn(t.lock, t.own) }
func (t turn) lost() bool { return core.StillOwn(t.lock, t.own) != nil }

// hold takes the right to change the file, which is a file beside it that one
// program at a time can create.
//
// One that was killed leaves it there. It is told from one at work by watching:
// the same file, not touched for heldFor. The clock of the file is not compared
// with ours, since a home folder may sit on a server with a clock of its own.
func (f File) hold() (ours turn, err error) {
	if f.path == "" {
		return turn{}, ErrNoHome
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return turn{}, err
	}
	lock := f.path + ".lock"
	var seen os.FileInfo
	began := time.Now()
	for since := began; ; time.Sleep(20 * time.Millisecond) {
		err := patiently(func() (err error) {
			ours, err = take(lock)
			return err
		})
		if err == nil || !errors.Is(err, fs.ErrExist) || time.Since(began) > changesWithin {
			return ours, err
		}
		now, err := os.Lstat(lock)
		if err != nil || seen == nil || !os.SameFile(seen, now) || !seen.ModTime().Equal(now.ModTime()) {
			seen, since = now, time.Now()
		} else if time.Since(since) > heldFor {
			_ = core.RemoveOwn(lock, seen)
		}
	}
}

// take creates the file that says somebody is changing this one.
func take(lock string) (turn, error) {
	f, err := core.CreateNew(lock, 0o600)
	if err != nil {
		return turn{}, err
	}
	own, err := core.Finish(f, nil)
	ours := turn{lock, own}
	if err != nil {
		ours.over()
		return turn{}, err
	}
	return ours, nil
}

// patiently does something again for about a second while the system refuses
// it. Windows answers "access is denied" for a file another program has open
// and for one that is being removed, and both are over in a moment. Measured
// on 2026-12-22 with 8 programs changing one file.
func patiently(do func() error) error {
	for range 50 {
		if err := do(); !core.InUse(err) {
			return err
		}
		time.Sleep(20 * time.Millisecond)
	}
	return do()
}

// Write puts the content in place, whole or not at all. A change of what is there
// goes through Change.
func (f File) Write(content []byte) error {
	if f.path == "" {
		return ErrNoHome
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return err
	}
	return patiently(func() error {
		_, err := core.WriteNew(f.path, content, 0o600)
		if errors.Is(err, fs.ErrExist) {
			return core.ReplaceFile(f.path, content)
		}
		return err
	})
}
