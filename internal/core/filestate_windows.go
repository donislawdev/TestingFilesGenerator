//go:build windows

package core

import (
	"io/fs"
	"os"
	"syscall"
)

// The marks of a file whose content is not on this disk, from the page File
// Attribute Constants on learn.microsoft.com, read on 2026-12-24. The standard
// library names none of them. OFFLINE is what older storage programs set, and
// the two RECALL marks are what OneDrive sets.
const (
	attributeOffline            = 0x00001000
	attributeRecallOnOpen       = 0x00040000
	attributeRecallOnDataAccess = 0x00400000
)

func cloudOnly(info fs.FileInfo) bool {
	const away = attributeOffline | attributeRecallOnOpen | attributeRecallOnDataAccess
	return attributesOf(info)&away != 0
}

// markedHidden costs nothing on Windows: the listing of a folder already holds
// the attributes of every name in it.
func markedHidden(d fs.DirEntry) bool {
	info, err := d.Info()
	return err == nil && attributesOf(info)&syscall.FILE_ATTRIBUTE_HIDDEN != 0
}

func attributesOf(info fs.FileInfo) uint32 {
	if data, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return data.FileAttributes
	}
	return 0
}

// NamesOf is what an open file is and how many names it has on its disk. More
// than one is a hard link: the names share one content, so removing one of
// them frees nothing.
func NamesOf(f *os.File) (FileID, uint64, error) {
	raw, err := f.SyscallConn()
	if err != nil {
		return FileID{}, 0, err
	}
	var info syscall.ByHandleFileInformation
	var asked error
	if err := raw.Control(func(fd uintptr) { asked = syscall.GetFileInformationByHandle(syscall.Handle(fd), &info) }); err != nil {
		return FileID{}, 0, err
	}
	if asked != nil {
		return FileID{}, 0, asked
	}
	return FileID{Volume: uint64(info.VolumeSerialNumber), File: uint64(info.FileIndexHigh)<<32 | uint64(info.FileIndexLow)},
		uint64(info.NumberOfLinks), nil
}
