//go:build darwin

package core

import (
	"io/fs"
	"syscall"
)

// The marks from sys/stat.h of the macOS SDK. SF_DATALESS is on a file whose
// content iCloud Drive took off this disk, and UF_HIDDEN on a name Finder does
// not show, such as the Library folder.
const (
	flagHidden   = 0x00008000
	flagDataless = 0x40000000
)

func cloudOnly(info fs.FileInfo) bool { return flagsOf(info)&flagDataless != 0 }

func markedHidden(d fs.DirEntry) bool {
	info, err := d.Info()
	return err == nil && flagsOf(info)&flagHidden != 0
}

func flagsOf(info fs.FileInfo) uint32 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return st.Flags
	}
	return 0
}
