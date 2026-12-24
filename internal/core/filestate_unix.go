//go:build !windows

package core

import (
	"os"
	"syscall"
)

// NamesOf is what an open file is and how many names it has on its disk. More
// than one is a hard link: the names share one content, so removing one of
// them frees nothing.
func NamesOf(f *os.File) (FileID, uint64, error) {
	info, err := f.Stat()
	if err != nil {
		return FileID{}, 0, err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return FileID{}, 1, nil
	}
	// Converted because the width of each field is a property of the system:
	// macOS has a 32 bit device and a 16 bit count, Linux 64 bits of both.
	return FileID{Volume: uint64(st.Dev), File: uint64(st.Ino)}, uint64(st.Nlink), nil
}
