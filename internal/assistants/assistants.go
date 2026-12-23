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
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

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
		return Store{}, errNoHome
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

const (
	// heldFor is how long the same hold on the file has to be seen before it
	// counts as left behind by a program that was killed. A change takes a few
	// milliseconds.
	heldFor = 3 * time.Second
	// changesWithin is how long a change waits for its turn altogether.
	changesWithin = 10 * time.Second
)

// Change reads what is allowed, hands it to edit and writes what edit answers,
// while nobody else does the same.
//
// Two programs can change the permission at one moment - a terminal and the
// window - and the later one writes the whole file from what it read before the
// earlier one wrote. A folder closed or a permission taken back in between
// would quietly be there again. edit is also given why the file could not be
// used, when it could not, and an error it answers with changes nothing.
func (s Store) Change(edit func(set Settings, unusable error) (Settings, error)) (Settings, error) {
	release, err := s.hold()
	if err != nil {
		return Settings{}, s.unwritten(err)
	}
	defer release()
	set, err := edit(s.Load())
	if err != nil {
		return Settings{}, err
	}
	content, err := written(set)
	if err != nil {
		return Settings{}, err
	}
	// What a program killed while it wrote left behind would refuse every later
	// change. While the turn is ours nobody else is writing it.
	half := core.SiblingPath(s.path, core.WritingMarker)
	if left, err := os.Lstat(half); err == nil {
		_ = core.RemoveOwn(half, left)
	}
	if err := s.write(content); err != nil {
		return Settings{}, s.unwritten(err)
	}
	return set, nil
}

// unwritten is a permission that could not be changed.
func (s Store) unwritten(why error) error {
	if s.path == "" {
		return errNoHome
	}
	return core.Refuse(core.Says("assistants.NotSaved",
		"the permission was not changed, because %s could not be written. Check that you can write to that folder, then try again. The system says: %w",
		core.A("File", core.Shown(s.path)), core.A("Cause", why)))
}

// hold takes the right to change the file, which is a file beside it that one
// program at a time can create.
//
// One that was killed leaves it there. It is told from one at work by watching:
// the same file, not touched for heldFor. The clock of the file is not compared
// with ours, since a home folder may sit on a server with a clock of its own.
func (s Store) hold() (release func(), err error) {
	if s.path == "" {
		return nil, errNoHome
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return nil, err
	}
	lock := s.path + ".lock"
	var seen os.FileInfo
	began := time.Now()
	for since := began; ; time.Sleep(20 * time.Millisecond) {
		err := patiently(func() (err error) {
			release, err = take(lock)
			return err
		})
		if err == nil || !errors.Is(err, fs.ErrExist) || time.Since(began) > changesWithin {
			return release, err
		}
		now, err := os.Lstat(lock)
		if err != nil || seen == nil || !os.SameFile(seen, now) || !seen.ModTime().Equal(now.ModTime()) {
			seen, since = now, time.Now()
		} else if time.Since(since) > heldFor {
			_ = core.RemoveOwn(lock, seen)
		}
	}
}

// take creates the file that says somebody is changing the permission, and gives
// what removes it.
func take(lock string) (release func(), err error) {
	f, err := core.CreateNew(lock, 0o600)
	if err != nil {
		return nil, err
	}
	own, err := core.Finish(f, nil)
	release = func() { _ = core.RemoveOwn(lock, own) }
	if err != nil {
		release()
		return nil, err
	}
	return release, nil
}

// patiently does something again for about a second while the system refuses
// it. Windows answers "access is denied" for a file another program has open
// and for one that is being removed, and both are over in a moment. Measured
// on 2026-12-22 with 8 programs changing one file.
func patiently(do func() error) error {
	for range 50 {
		if err := do(); !errors.Is(err, fs.ErrPermission) {
			return err
		}
		time.Sleep(20 * time.Millisecond)
	}
	return do()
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
	return s.write(content)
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
	if len(content) > longestFile {
		// It would be written and then refused by every reading of it, which
		// turns everything off.
		return nil, ErrFull
	}
	return content, nil
}

func (s Store) write(content []byte) error {
	if s.path == "" {
		return errNoHome
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	return patiently(func() error {
		_, err := core.WriteNew(s.path, content, 0o600)
		if errors.Is(err, fs.ErrExist) {
			return core.ReplaceFile(s.path, content)
		}
		return err
	})
}
