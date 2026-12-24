package core

import (
	"errors"
	"fmt"
	"io/fs"
	"runtime"
	"strings"
	"syscall"
)

// SystemKind is what the system refused, by what the error means rather than
// by its words.
//
// The words are the system's, in the system's language - Windows answers in
// English when it can and in the language of the machine when it cannot - so
// both surfaces put a sentence of their own in their place, with the number
// beside it, which is the part that means the same everywhere. The command
// line has done that since 2026-09-25. The kinds are here so the window and
// the command line cannot come to tell them apart differently (O251).
type SystemKind int

// The kinds a refusal of the system is told apart by.
const (
	SystemRefusedIt SystemKind = iota
	SystemNothingThere
	SystemNoPermission
	SystemAlreadyThere
)

// SystemKindOf is the kind of one error of the system.
func SystemKindOf(errno syscall.Errno) SystemKind {
	switch {
	case errors.Is(errno, fs.ErrNotExist):
		return SystemNothingThere
	case errors.Is(errno, fs.ErrPermission):
		return SystemNoPermission
	case errors.Is(errno, fs.ErrExist):
		return SystemAlreadyThere
	}
	return SystemRefusedIt
}

// InEnglish is what an error says, with what the system said about the cause
// replaced by a sentence of ours, wherever in the message it stands.
func InEnglish(err error) string {
	full := err.Error()
	var errno syscall.Errno
	if !errors.As(err, &errno) || errno.Error() == "" {
		return full
	}
	return strings.ReplaceAll(full, errno.Error(), systemReason(errno))
}

// systemReason is our own English sentence for a system error, with the number
// beside it. The number is the part that survives translation.
func systemReason(errno syscall.Errno) string {
	reason := "the system refused it"
	switch SystemKindOf(errno) {
	case SystemNothingThere:
		reason = "there is nothing at that path"
	case SystemNoPermission:
		reason = "the system refused permission"
	case SystemAlreadyThere:
		reason = "something is already there"
	case SystemRefusedIt:
	}
	return fmt.Sprintf("%s (system error %d)", reason, uintptr(errno))
}

// The two answers Windows gives for a disk without room (System Error Codes,
// ERROR_HANDLE_DISK_FULL and ERROR_DISK_FULL). syscall names neither.
const (
	windowsHandleDiskFull = syscall.Errno(39)
	windowsDiskFull       = syscall.Errno(112)
)

// The two answers Windows gives for a name it cannot hold (System Error Codes,
// ERROR_INVALID_NAME and ERROR_FILENAME_EXCED_RANGE).
const (
	windowsInvalidName = syscall.Errno(123)
	windowsNameTooLong = syscall.Errno(206)
)

// NameRefused says whether an error is about the name of a file rather than the
// place it goes to, so that a file of another name may well be written there.
func NameRefused(err error) bool {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return false
	}
	if runtime.GOOS == "windows" {
		return errno == windowsInvalidName || errno == windowsNameTooLong
	}
	return errno == syscall.ENAMETOOLONG
}

// DiskFull says whether an error is a disk without room left, or a person who
// has used up theirs.
func DiskFull(err error) bool {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return false
	}
	if runtime.GOOS == "windows" {
		return errno == windowsDiskFull || errno == windowsHandleDiskFull
	}
	return errno == syscall.ENOSPC || errno == syscall.EDQUOT
}
