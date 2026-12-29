//go:build windows

package core

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
)

// accessDelete is the DELETE right of a file, from the page Standard Access
// Rights on learn.microsoft.com. The standard library does not name it.
const accessDelete = 0x00010000

// errorSharing is ERROR_SHARING_VIOLATION, the answer about a file that another
// program holds open and lets nobody delete.
const errorSharing = syscall.Errno(32)

// Removable asks whether the system would let this file be deleted now, and
// changes nothing. A file another program has open is the common reason why not:
// a workbook in Excel, a document in a reader.
//
// Only the refusals that mean this are answered. Anything else that is wrong
// with the name is left for the deletion itself to say.
func Removable(path string) error {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	h, err := syscall.CreateFile(name, accessDelete, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	switch {
	case err == nil:
		_ = syscall.CloseHandle(h)
	case InUse(err):
		return &os.PathError{Op: "delete", Path: path, Err: err}
	}
	return nil
}

// InUse says that the system refused a file it may give a moment later: another program
// has it open, or it is being removed.
func InUse(err error) bool { return errors.Is(err, errorSharing) || errors.Is(err, fs.ErrPermission) }
