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
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// The folder in the home of the person, and the file in it.
//
// The home folder rather than the settings folder of the system, on every
// system. Claude Desktop on Windows is installed as a package, and what a
// packaged app or anything it starts writes under AppData goes to a private
// copy that shadows the real one. Measured on 2026-12-22: a file written there
// from inside the app was in LocalCache of its package and nowhere else. A
// permission given from in there and taken away from an ordinary terminal
// would then have stayed on for exactly the app it was about. The home folder
// has one copy.
const (
	folderName = ".testing-files-generator"
	fileName   = "assistants.json"
)

// schemaVersion is the shape of the file. A file of any other is not read.
const schemaVersion = 1

// longestFile is the most of the file that is read. Ours is a few hundred
// bytes, and the server reads it at every request.
const longestFile = 64 << 10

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
		core.A("File", core.Shown(s.path)), core.A("Why", why)))
}

// unreadable is the reason for a file the system does not hand over.
func unreadable() core.Said {
	return core.Says("assistants.FileUnreadable", "it cannot be read")
}

// Store is the file of one account.
type Store struct {
	path string
}

// At is the store in a named file, for a test.
func At(path string) Store { return Store{path: path} }

// Open is the store of the person running this program. The error is an account
// with no home folder, such as the user of a container.
func Open() (Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Store{}, fmt.Errorf("this account has no home folder to keep the permission in: %w", err)
	}
	return Store{path: filepath.Join(home, folderName, fileName)}, nil
}

// Path is where the file is, whether it exists or not.
func (s Store) Path() string { return s.path }

// Load reads what is allowed. A file that is not there allows nothing and is no
// error. With an error, the settings are always the zero value.
func (s Store) Load() (Settings, error) {
	if s.path == "" {
		return Settings{}, nil
	}
	f, _, err := core.OpenRegular(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, s.unusable(unreadable())
	}
	defer func() { _ = f.Close() }()
	content, err := io.ReadAll(io.LimitReader(f, longestFile+1))
	if err != nil {
		return Settings{}, s.unusable(unreadable())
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
	if len(content) > longestFile {
		return Settings{}, core.Says("assistants.FileTooLarge", "it is far larger than anything this program writes there")
	}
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

// Save writes what is allowed, whole or not at all: whoever reads the file
// meanwhile finds the old answer or the new one.
func (s Store) Save(set Settings) error {
	if s.path == "" {
		return errors.New("there is no home folder to keep the permission in")
	}
	d := document{Schema: schemaVersion, Read: set.Read, Act: set.Read && set.Act, Folders: slices.Clone(set.Folders)}
	if d.Folders == nil {
		d.Folders = []string{}
	}
	content, err := json.Marshal(d)
	if err != nil {
		return err
	}
	content = append(content, '\n')
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	_, err = core.WriteNew(s.path, content, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return core.ReplaceFile(s.path, content)
	}
	return err
}
