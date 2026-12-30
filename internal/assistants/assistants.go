// Package assistants is what a person allows AI assistants to do with this
// program, and what they paste into an assistant app so it can start it.
//
// Two switches and a list of folders, in one small file of the person's own.
// The command line and the window write it. The server for assistants
// (internal/mcp) only reads it, at every request, and has nothing that could
// change it - so an assistant cannot allow itself anything.
//
// Off is the answer to every doubt: no file, a file of another shape, a version
// this build does not know. A switch that came on because a file was damaged
// would be the one failure this package exists to rule out.
package assistants

import (
	"encoding/json/v2"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// fileName is the file in the folder of the person. Why it is in their home and not
// among the settings of the system is said there.
const fileName = "assistants.json"

// schemaVersion is the shape of the file. A file of any other is not read.
const schemaVersion = 1

// Settings is what a person allows. The zero value allows nothing.
type Settings struct {
	// Read lets an assistant ask what this program can make, plan a run
	// without writing it, and read files inside Folders.
	Read bool
	// Act lets it write files inside Folders as well. Never on without Read.
	Act bool
	// Folders are the only places on the disk an assistant can read or write
	// in, as full paths. Empty means it can only ask and plan.
	Folders []string
}

// document is the file as it is written.
type document struct {
	Schema  int      `json:"schema"`
	Read    bool     `json:"read"`
	Act     bool     `json:"act"`
	Folders []string `json:"folders"`
}

// unusable is a file that is there and cannot be relied on. Everything is off
// while it stands.
func (s Store) unusable(why core.Said) error {
	return core.Refuse(core.Says("assistants.FileUnusable",
		"%s cannot be used, because %s. Assistants are allowed nothing until the permission is given again",
		core.A("File", core.Shown(s.Path())), core.A("Why", why)))
}

// Store is the file of one account.
type Store struct {
	file ownfile.File
}

// At is the store in a named file, for a test.
func At(path string) Store { return Store{file: ownfile.At(path)} }

// Open is the store of the person running this program. The error is an account
// with no home folder, such as the user of a container.
func Open() (Store, error) {
	file, err := ownfile.Named(fileName)
	if err != nil {
		return Store{}, errNoHome
	}
	return Store{file: file}, nil
}

// Path is where the file is, whether it exists or not.
func (s Store) Path() string { return s.file.Path() }

// Load reads what is allowed. A file that is not there allows nothing and is no
// error. With an error, the settings are always the zero value.
func (s Store) Load() (Settings, error) {
	content, err := s.file.Read()
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Settings{}, nil
	case errors.Is(err, ownfile.ErrTooLong):
		return Settings{}, s.unusable(core.Says("assistants.FileTooLarge", "it is far larger than anything this program writes there"))
	case err != nil:
		return Settings{}, s.unusable(core.Says("assistants.FileUnreadable", "it cannot be read"))
	}
	got, why := parse(content)
	if !why.IsZero() {
		return Settings{}, s.unusable(why)
	}
	return got, nil
}

// parse reads the content of the file, or says why it does not count.
//
// Strict in every direction - a key twice, a key this build does not know, a
// "yes" where true belongs - because each of them is somebody meaning something
// this program would have to guess.
func parse(content []byte) (Settings, core.Said) {
	var d document
	if err := json.Unmarshal(content, &d, json.RejectUnknownMembers(true)); err != nil {
		return Settings{}, core.Says("assistants.FileNotOurs", "it is not the settings file this program writes")
	}
	if d.Schema != schemaVersion {
		return Settings{}, core.Says("assistants.FileOtherVersion", "it is written for version %d of these settings and this program knows version %d",
			core.A("Version", d.Schema), core.A("Known", schemaVersion))
	}
	for _, folder := range d.Folders {
		if !filepath.IsAbs(folder) {
			return Settings{}, core.Says("assistants.FileRelativeFolder", "it names a folder without its full path")
		}
	}
	return Settings{Read: d.Read, Act: d.Read && d.Act, Folders: d.Folders}, core.Said{}
}

// Edit is a change of what is allowed. It is also given why the file could not be used,
// when it could not, and an error it answers with changes nothing.
type Edit func(set Settings, unusable error) (Settings, error)

// Partly is a change that leaves a part of what is allowed as it was. It is refused where
// the file cannot be used: the rest would be gone, and nobody would be told.
func Partly(edit func(Settings) (Settings, error)) Edit {
	return func(set Settings, unusable error) (Settings, error) {
		if unusable != nil {
			return set, unusable
		}
		return edit(set)
	}
}

// Change hands what is allowed to edit and writes what edit answers, while nobody
// else does the same.
func (s Store) Change(edit Edit) (Settings, error) {
	var set Settings
	err := s.file.Change(func() (content []byte, err error) {
		if set, err = edit(s.Load()); err != nil {
			return nil, err
		}
		return written(set)
	})
	var disk *ownfile.UnwrittenError
	if errors.As(err, &disk) {
		err = s.unwritten(disk.Err)
	}
	if err != nil {
		return Settings{}, err
	}
	return set, nil
}

// unwritten is a permission that could not be changed.
func (s Store) unwritten(why error) error {
	if errors.Is(why, ownfile.ErrNoHome) {
		return errNoHome
	}
	return core.Refuse(core.Says("assistants.NotSaved",
		"the permission was not changed, because %s could not be written. Check that you can write to that folder, then try again. The system says: %w",
		core.A("File", core.Shown(s.Path())), core.A("Cause", why)))
}

// ErrFull is a list of open folders too long for the file.
var ErrFull = core.Refuse(core.Says("assistants.FileFull",
	"the permission was not changed, because the file that keeps it has no room for another folder. Close one that is open first"))

// errNoHome is a store of no account.
var errNoHome = core.Refuse(core.Says("assistants.NoHome",
	"this account has no home folder to keep the permission in. Set HOME, or USERPROFILE on Windows, to a folder of yours and try again"))

// Save writes what is allowed, whole or not at all: whoever reads the file
// meanwhile finds the old answer or the new one. A change goes through Change.
func (s Store) Save(set Settings) error {
	content, err := written(set)
	if err != nil {
		return err
	}
	if err := s.file.Write(content); errors.Is(err, ownfile.ErrNoHome) {
		return errNoHome
	} else if err != nil {
		return err
	}
	return nil
}

// written is the settings as the file holds them.
func written(set Settings) ([]byte, error) {
	d := document{Schema: schemaVersion, Read: set.Read, Act: set.Read && set.Act, Folders: slices.Clone(set.Folders)}
	if d.Folders == nil {
		d.Folders = []string{}
	}
	content, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	content = append(content, '\n')
	if len(content) > ownfile.Longest {
		// It would be written and then refused by every reading of it, which
		// turns everything off.
		return nil, ErrFull
	}
	return content, nil
}
