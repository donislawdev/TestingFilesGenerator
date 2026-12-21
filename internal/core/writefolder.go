package core

import (
	"os"
	"path/filepath"
)

// WriteNewFolder makes a whole folder under a name nobody holds: fill is handed
// the folder under a temporary name, and only once it has filled it without an
// error is the folder given its name by Publish. So a run cut short, a disk
// that fills up half way or a name somebody took in the meantime leaves no
// folder under that name - never half of one - and nothing of ours under the
// temporary one either.
//
// WriteNewFrom is the same rule for one file. This is for a kit that has to be
// a folder because the tool that runs it reads nothing else: a Bruno
// collection is a folder holding a file a request (docs/API-TESTING-2026-12-16.md
// section 12). Publish takes a folder the way it takes a file on all three
// systems - MoveFileW, renameat2 and renamex_np move a folder only to a name
// that is free - and TestAFolderIsWrittenWholeOrNotAtAll asks it of each. On a
// filesystem that knows none of them the last resort of Publish is a plain
// rename, and the most that one replaces with a folder is an empty folder: a
// file, or a folder holding anything, is refused by the system.
//
// The files are not flushed one by one, and that is the choice the engine
// makes for the files a run generates rather than the one WriteNewFrom makes
// for a manifest: a folder of ten thousand requests would be ten thousand
// flushes, and what it holds can be written again from the manifest it came
// from (owner's call on 2026-08-25, docs/CODE-REVIEW-2026-08-23.md section 3.4).
//
// The temporary name is claimed by the create of the folder, which refuses a
// name that is taken - a folder a hard kill left behind is refused with its
// name rather than written into. From there on the folder is held open rather
// than found by its name again, because the name is what somebody else could
// put another folder under, or a link leading elsewhere: every file goes into
// the folder that was opened, and the folder is published, and removed after a
// failure, only while its name still leads to it.
func WriteNewFolder(path string, fill func(*Folder) error) error {
	tmp := SiblingPath(path, WritingMarker)
	if err := os.Mkdir(tmp, 0o755); err != nil {
		if _, lookErr := os.Lstat(tmp); lookErr == nil {
			return &NameTakenError{Path: tmp, Err: err}
		}
		return err
	}
	f, err := openFolder(tmp)
	if err != nil {
		return err
	}
	err = fill(f)
	if err == nil {
		err = f.stillThere()
	}
	// Closed before it is renamed: Windows refuses to rename a folder held
	// open, measured on 2026-12-21, and whoever holds this one is this tool.
	if closeErr := f.in.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = Publish(tmp, path)
	}
	if err != nil {
		f.removeOwn()
		return err
	}
	return nil
}

// Folder is a folder WriteNewFolder is filling, under its temporary name.
type Folder struct {
	dir string
	// in is the folder held open, and own is what it is.
	in  *os.Root
	own os.FileInfo
	// made is every file written into it, by what it is, so a failure
	// removes those and nothing else (RemoveOwn).
	made []madeFile
}

// madeFile is one file a Folder wrote, and what it was when it was closed.
type madeFile struct {
	path string
	own  os.FileInfo
}

// openFolder opens the folder made under dir a moment ago. A name that leads
// to something else already is refused and left alone.
func openFolder(dir string) (*Folder, error) {
	in, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	own, err := in.Stat(".")
	f := &Folder{dir: dir, in: in, own: own}
	if err == nil {
		err = f.stillThere()
	}
	if err != nil {
		_ = in.Close()
		return nil, err
	}
	return f, nil
}

// stillThere is nothing while the name of the folder leads to the folder that
// was opened, and the refusal of a name that is not ours otherwise.
func (f *Folder) stillThere() error {
	now, err := os.Lstat(f.dir)
	if err == nil && !os.SameFile(f.own, now) {
		return &NotOursError{Path: f.dir}
	}
	return err
}

// Write puts one file into the folder under a name nobody holds there.
func (f *Folder) Write(name string, content []byte) error {
	path := filepath.Join(f.dir, name)
	file, err := CreateNewIn(f.in, name, 0o644)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	own, err := Finish(file, err)
	if own != nil {
		// Kept even when the write failed, because the file is there
		// either way and a failure is exactly when it has to go.
		f.made = append(f.made, madeFile{path: path, own: own})
	}
	return err
}

// removeOwn removes what the folder wrote, and then the folder while it is
// empty. A file somebody else put into it stays, and the folder with it, and so
// does whatever took the folder's name: untouchable rule 7 is that this tool
// removes only what it wrote.
//
// What stays is not said here. The caller has the failure to report, and the
// next run into the same place is refused with the name of the folder in its
// way (NameTakenError), the same as after a file WriteNewFrom could not remove.
func (f *Folder) removeOwn() {
	for _, m := range f.made {
		_ = RemoveOwn(m.path, m.own)
	}
	if f.stillThere() != nil {
		return
	}
	_ = os.Remove(f.dir)
}
