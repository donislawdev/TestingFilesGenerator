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
// that is free - and TestAFolderIsWrittenWholeOrNotAtAll asks it of each.
//
// The files are not flushed one by one, and that is the choice the engine
// makes for the files a run generates rather than the one WriteNewFrom makes
// for a manifest: a folder of ten thousand requests would be ten thousand
// flushes, and what it holds can be written again from the manifest it came
// from (owner's call on 2026-08-25, docs/CODE-REVIEW-2026-08-23.md section 3.4).
//
// The temporary name is claimed by the create of the folder, which refuses a
// name that is taken - a folder a hard kill left behind is refused with its
// name rather than written into.
func WriteNewFolder(path string, fill func(*Folder) error) error {
	tmp := SiblingPath(path, WritingMarker)
	if err := os.Mkdir(tmp, 0o755); err != nil {
		if _, lookErr := os.Lstat(tmp); lookErr == nil {
			return &NameTakenError{Path: tmp, Err: err}
		}
		return err
	}
	f := &Folder{dir: tmp}
	err := fill(f)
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
	// made is every file written into it, by what it is, so a failure
	// removes those and nothing else (RemoveOwn).
	made []madeFile
}

// madeFile is one file a Folder wrote, and what it was when it was closed.
type madeFile struct {
	path string
	own  os.FileInfo
}

// Write puts one file into the folder under a name nobody holds there.
func (f *Folder) Write(name string, content []byte) error {
	path := filepath.Join(f.dir, name)
	file, err := CreateNew(path, 0o644)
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
// empty. A file somebody else put into it stays, and the folder with it:
// untouchable rule 7 is that this tool removes only what it wrote.
func (f *Folder) removeOwn() {
	for _, m := range f.made {
		_ = RemoveOwn(m.path, m.own)
	}
	_ = os.Remove(f.dir)
}
