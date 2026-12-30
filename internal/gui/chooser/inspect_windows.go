//go:build windows

package chooser

import (
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

// Inspection is what a dialog set up for a question holds, read back from
// the dialog itself.
type Inspection struct {
	PicksFolders, FileMustExist, FileSystemOnly, AsksToReplace bool
	// Folder is the folder the dialog would open in, or nothing.
	Folder string
	// Name is the name it would offer for a file to write.
	Name string
	// KindsOffered is whether the dialog already holds kinds of file: it
	// takes one list of them and refuses a second (SetFileTypes in the
	// documentation of IFileDialog), so a second list offered here is
	// refused exactly when the first was taken.
	KindsOffered bool
}

// Inspect sets a dialog up for question, on a thread of its own as Ask does,
// and reads back what it holds without showing it. False when no dialog could
// be made or set up.
//
// It exists for the guard that holds the places of the methods in the
// dialog's table (methodGetOptions and the rest). Those numbers come from a
// header and nothing checks them while the program builds: a wrong one calls
// another method of the dialog, and the dialog then holds something else, or
// nothing, which this reads.
func Inspect(question Question) (Inspection, bool) {
	type read struct {
		seen Inspection
		ok   bool
	}
	ended := make(chan read, 1)
	go func() {
		runtime.LockOSThread()
		dialog, done, made := made(question)
		if !made {
			ended <- read{}
			return
		}
		defer done()
		// The folder above the one asked for, given as the default after
		// it: the folder set wins over a default, and a default set twice
		// does not, which is what tells SetFolder from SetDefaultFolder, the
		// place before it, while the dialog is not shown.
		if question.In != "" {
			offerDefault(dialog, filepath.Dir(question.In))
		}
		seen, ok := readBack(dialog)
		ended <- read{seen: seen, ok: ok}
	}()
	end := <-ended
	return end.seen, end.ok
}

// methodSetDefaultFolder is the place of SetDefaultFolder, which the program
// never calls and Inspect calls to tell it from SetFolder.
const methodSetDefaultFolder = 11

// methodGetFileName is the place of GetFileName, which only Inspect calls.
const methodGetFileName = 16

// offerDefault gives the dialog a default folder, as startIn gives it the
// folder to open in.
func offerDefault(dialog *comObject, folder string) {
	giveFolder(dialog, methodSetDefaultFolder, folder)
}

// nameIn is the name a dialog holds, or nothing.
func nameIn(dialog *comObject) string {
	var text *uint16
	got, _, _ := syscall.SyscallN(dialog.methods[methodGetFileName], uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&text)))
	if failed(got) || text == nil {
		return ""
	}
	defer func() { _, _, _ = coTaskMemFree.Call(uintptr(unsafe.Pointer(text))) }()
	return fromWide(text)
}

// readBack is what a dialog holds: its options, the folder it would open in
// and whether it already holds kinds of file. The dialog is made for this and
// let go after, so the second list offered to it changes nothing anybody
// sees.
func readBack(dialog *comObject) (Inspection, bool) {
	var options uint32
	if got, _, _ := syscall.SyscallN(dialog.methods[methodGetOptions], uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&options))); failed(got) {
		return Inspection{}, false
	}
	seen := Inspection{
		PicksFolders:   options&optionPickFolders != 0,
		FileMustExist:  options&optionFileMustExist != 0,
		FileSystemOnly: options&optionForceFileSystem != 0,
		AsksToReplace:  options&optionAskToReplace != 0,
		Name:           nameIn(dialog),
	}
	// A dialog for a folder refuses every list, so it is asked of a dialog
	// for a file alone (measured 2026-12-14). Never shown, so the names in the
	// list need not say anything.
	if !seen.PicksFolders {
		probe := typesOf([]Sort{{Name: everyFile, Patterns: []string{everyFile}}}, everyFile)
		again, _, _ := syscall.SyscallN(dialog.methods[methodSetFileTypes], uintptr(unsafe.Pointer(dialog)), uintptr(len(probe)), uintptr(unsafe.Pointer(&probe[0])))
		seen.KindsOffered = failed(again)
	}
	var item *comObject
	if got, _, _ := syscall.SyscallN(dialog.methods[methodGetFolder], uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&item))); !failed(got) && item != nil {
		seen.Folder = pathOf(item)
		item.release()
	}
	return seen, true
}
