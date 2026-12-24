package core

import (
	"io/fs"
	"strings"
)

// What the system says about a file beside its size and its date, for a tool
// that looks through folders somebody keeps: is it hidden, is it only in the
// cloud, does it have more than one name. Each is asked of what a listing or an
// open file already knows, so nothing here opens a file.

// CloudOnly says whether a file is only in the cloud: OneDrive, iCloud Drive
// and the like show the name and the size, and reading a byte of it downloads
// the whole of it. A tool that reads every file of a folder would fill the disk
// with a hundred gigabytes somebody moved off it on purpose.
//
// False on a system that has no such mark, which is Linux.
func CloudOnly(info fs.FileInfo) bool { return cloudOnly(info) }

// Hidden says whether a file manager hides a name found in a folder: one that
// starts with a dot on every system, and on Windows and macOS one that carries
// the mark for it.
func Hidden(d fs.DirEntry) bool {
	return strings.HasPrefix(d.Name(), ".") || markedHidden(d)
}

// FileID is what a file is, whatever it is called: two names with one FileID
// are one file on the disk.
type FileID struct{ Volume, File uint64 }
