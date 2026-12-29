package assistants

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// refusedFolder is why a folder a person named is not opened to assistants.
func refusedFolder(folder string, why core.Said) error {
	return core.Refuse(core.Says("assistants.FolderRefused",
		"%s cannot be opened to assistants, because %s. Name a folder made for test files, such as test-files inside your project",
		core.A("Folder", core.Shown(folder)), core.A("Why", why)))
}

// Folder is the full path of a folder a person wants to open to assistants, or
// why it is not one to give.
//
// Refused: a folder on another computer, one that is not there, and every folder
// that holds the person's whole home - the home itself, the folder of all users,
// the root of the disk. What an assistant reads can carry instructions somebody
// else wrote, and the folder is the wall between those and everything else on
// the disk, so a wall around everything is none.
func (s Store) Folder(named string) (string, error) {
	full, err := filepath.Abs(named)
	if err != nil {
		return "", refusedFolder(named, core.Says("assistants.FolderNoPath", "its full path cannot be worked out"))
	}
	// The full path as well as the name: a short name typed in a folder of
	// another computer is there too.
	if IsNetworkPath(named) || IsNetworkPath(full) {
		return "", refusedFolder(named, core.Says("assistants.FolderElsewhere", "it is on another computer and assistants work only with folders of this one"))
	}
	info, err := os.Stat(full)
	if err != nil {
		return "", refusedFolder(full, core.Says("assistants.FolderMissing", "there is no folder at that path"))
	}
	if !info.IsDir() {
		return "", refusedFolder(full, core.Says("assistants.FolderIsFile", "it is a file"))
	}
	if filepath.Dir(full) == full {
		return "", refusedFolder(full, core.Says("assistants.FolderWholeDisk", "it is a whole disk"))
	}
	if home, err := os.UserHomeDir(); err == nil && holds(full, info, home) {
		return "", refusedFolder(full, core.Says("assistants.FolderHome", "it holds your whole home folder"))
	}
	if s.Path() != "" && holds(full, info, filepath.Dir(s.Path())) {
		return "", refusedFolder(full, core.Says("assistants.FolderPermissions", "it holds the file with these permissions"))
	}
	return full, nil
}

// holds reports whether folder, described by info, is path or one of the folders
// above it. Asked of the system, folder by folder, so another spelling of a
// name, a link and a junction all give the same answer.
//
// Then whether the way to path can be walked from inside folder too. macOS has
// the disk with everybody's files at /System/Volumes/Data as well as at /, and
// says the two are different folders, although Users is one and the same in
// both: measured on macOS 27.2.1 on 2026-12-22, where opening the first gave an
// assistant the whole disk.
func holds(folder string, info os.FileInfo, path string) bool {
	if followed, err := filepath.EvalSymlinks(path); err == nil {
		path = followed
	}
	if at, err := os.Stat(path); err == nil {
		again, err := os.Stat(filepath.Join(folder, strings.TrimPrefix(path, filepath.VolumeName(path))))
		if err == nil && os.SameFile(at, again) {
			return true
		}
	}
	for {
		if at, err := os.Stat(path); err == nil && os.SameFile(at, info) {
			return true
		}
		up := filepath.Dir(path)
		if up == path {
			return false
		}
		path = up
	}
}

// IsNetworkPath reports whether a path names another computer or a device
// rather than a place on a disk of this one: \\server\share, //server/share,
// \\?\C:\x, \\.\pipe\x. The same answer on every system, because opening one on
// Windows connects to that computer and signs in to it as this person, and a
// path given by an assistant may come from a page it read.
func IsNetworkPath(path string) bool {
	return strings.HasPrefix(strings.ReplaceAll(path, `\`, "/"), "//")
}

// With is the settings with a folder added. One already there is not added
// twice.
func (set Settings) With(folder string) Settings {
	if folder == "" || slices.Contains(set.Folders, folder) {
		return set
	}
	set.Folders = append(slices.Clone(set.Folders), folder)
	return set
}

// Closed is the settings with the folder a person named taken away, and whether
// it was open.
func (set Settings) Closed(named string) (Settings, bool, error) {
	full, err := filepath.Abs(named)
	if err != nil {
		return set, false, err
	}
	kept := slices.DeleteFunc(slices.Clone(set.Folders), func(f string) bool { return samePath(f, full) })
	was := len(kept) != len(set.Folders)
	set.Folders = kept
	return set, was, nil
}

// samePath is whether two full paths name one folder, by their spelling when one
// of them is no longer there to be asked about.
func samePath(a, b string) bool {
	if a == b {
		return true
	}
	at, err := os.Stat(a)
	if err != nil {
		return false
	}
	other, err := os.Stat(b)
	return err == nil && os.SameFile(at, other)
}
