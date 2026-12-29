package core

import (
	"os"
	"syscall"
)

// marksThatKeep are the flags of a file that macOS deletes for nobody, from sys/stat.h:
// UF_IMMUTABLE and UF_APPEND of its owner, SF_IMMUTABLE, SF_APPEND and SF_NOUNLINK of the
// administrator. The first is "Locked" in the information window of Finder.
const marksThatKeep = 0x2 | 0x4 | 0x20000 | 0x40000 | 0x100000

// Removable asks whether the system would let this file be deleted now. A file that is
// open can be deleted here, and one that somebody locked cannot.
func Removable(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		// Left for the deletion itself to say.
		return nil //nolint:nilerr // see above
	}
	if of, known := info.Sys().(*syscall.Stat_t); known && of.Flags&marksThatKeep != 0 {
		return &os.PathError{Op: "delete", Path: path, Err: syscall.EPERM}
	}
	return nil
}
