//go:build windows

package chooser

import (
	"os"
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

// The libraries the dialog is asked through, loaded by name. Both are
// KnownDLLs - measured in the registry on 2026-12-14, "ole32 = ole32.dll" and
// "SHELL32 = SHELL32.dll" - so Windows has them mapped from boot and the
// search order is never consulted (the guard over this form names both).
var (
	ole32   = syscall.NewLazyDLL("ole32.dll")
	shell32 = syscall.NewLazyDLL("shell32.dll")

	coInitializeEx              = ole32.NewProc("CoInitializeEx")
	coUninitialize              = ole32.NewProc("CoUninitialize")
	coCreateInstance            = ole32.NewProc("CoCreateInstance")
	coTaskMemFree               = ole32.NewProc("CoTaskMemFree")
	shCreateItemFromParsingName = shell32.NewProc("SHCreateItemFromParsingName")
)

// guid is a COM identifier, laid out as Windows reads one.
type guid struct {
	data1        uint32
	data2, data3 uint16
	data4        [8]byte
}

// The identifiers this file asks for, from ShObjIdl_core.h of the Windows SDK
// 10.0.28000.0: the classes of the dialog that opens and of the one that saves,
// and the two interfaces they are used through.
var (
	classFileOpenDialog = guid{0xDC1C5A9C, 0xE88A, 0x4DDE, [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	classFileSaveDialog = guid{0xC0B4E2F3, 0xBA21, 0x4773, [8]byte{0x8D, 0xBA, 0x33, 0x5E, 0xC9, 0x46, 0xEB, 0x8B}}
	interfaceFileDialog = guid{0x42F85136, 0xDB7E, 0x439C, [8]byte{0x85, 0xF1, 0xE4, 0x07, 0x5D, 0x13, 0x5F, 0xC8}}
	interfaceShellItem  = guid{0x43826D1E, 0xE718, 0x42EE, [8]byte{0xBC, 0x55, 0xA1, 0xE2, 0x61, 0xC3, 0x7B, 0xFE}}
)

// The places of the methods used here in the table each object carries, in
// the order ShObjIdl_core.h declares them: IUnknown first, then IModalWindow
// and IFileDialog, or IShellItem. A wrong number calls another method, so the
// guard sets a real dialog up and reads it back (Inspect).
const (
	methodRelease      = 2
	methodShow         = 3
	methodSetFileTypes = 4
	methodSetOptions   = 9
	methodGetOptions   = 10
	methodSetFolder    = 12
	methodGetFolder    = 13
	methodSetFileName  = 15
	methodSetTitle     = 17
	methodGetResult    = 20
	methodSetExtension = 22

	itemMethodGetDisplayName = 5
)

// The words of the dialog, from the same header and from combaseapi.h and
// winerror.h.
const (
	optionAskToReplace    = 0x2
	optionPickFolders     = 0x20
	optionForceFileSystem = 0x40
	optionFileMustExist   = 0x1000

	displayFileSystemPath = 0x80058000

	apartmentThreaded = 0x2
	noOLE1DDE         = 0x4
	inProcessServer   = 0x1

	// cancelled is HRESULT_FROM_WIN32(ERROR_CANCELLED), what Show answers
	// when the person closes the dialog without choosing.
	cancelled = 0x800704C7
)

// methodsAtMost is more places than either table has, so that the table can
// be read as an array. Only the places named above are ever read.
const methodsAtMost = 32

// comObject is what COM hands out: its first word points at the table of its
// methods.
type comObject struct {
	methods *[methodsAtMost]uintptr
}

// release lets go of an object this file was handed.
func (o *comObject) release() {
	_, _, _ = syscall.SyscallN(o.methods[methodRelease], uintptr(unsafe.Pointer(o)))
}

// failed reads an HRESULT: a failure has the top bit set.
func failed(result uintptr) bool { return int32(uint32(result)) < 0 }

// Ask shows the file chooser of Windows over the window question.Parent names
// and waits for a person to answer.
//
// It blocks for as long as the person takes, so it is called off the thread
// that draws. Windows keeps the window it stands over still meanwhile, as it
// does for every program, so nothing there can be pressed until the chooser
// closes.
//
// The dialog runs on a thread of its own, set up for COM the way the dialog
// needs: single threaded, as its windows and the extensions of the shell it
// loads expect, and on a thread nothing else runs on, because COM is set up
// for a thread rather than for a goroutine. The thread is never let go. The
// goroutine ends on it, and Go then ends the thread, together with any window
// the shell left there, rather than handing it to other work that would never
// read that window's messages.
func Ask(question Question) Answer {
	ended := make(chan ending, 1)
	go onAThreadOfItsOwn(question, ended)
	end := <-ended
	if end.fault != nil {
		// Said where the window hears a fault of its own work, rather than
		// ending the program from a goroutine nobody watches.
		panic(end.fault)
	}
	return end.answer
}

// onAThreadOfItsOwn asks on the thread its goroutine holds, never let go, and
// says on ended how it ended.
func onAThreadOfItsOwn(question Question, ended chan<- ending) {
	runtime.LockOSThread()
	defer func() {
		if fault := recover(); fault != nil {
			ended <- ending{fault: fault}
		}
	}()
	ended <- ending{answer: onThisThread(question)}
}

// ending is how the thread of a question ended: an answer, or a fault.
type ending struct {
	answer Answer
	fault  any
}

// onThisThread asks on a thread already held for the question.
//
// A dialog that cannot be made or set up, or that ends some way other than a
// person choosing or cancelling, is Unanswered, and so is a choice that names
// no path, so the window asks in a chooser of its own. A computer with no
// dialog to make, Windows Server without its desktop, is the one this was
// written for.
func onThisThread(question Question) Answer {
	dialog, done, made := made(question)
	if !made {
		return Answer{Outcome: Unanswered}
	}
	defer done()
	shown, _, _ := syscall.SyscallN(dialog.methods[methodShow], uintptr(unsafe.Pointer(dialog)), question.Parent)
	// An HRESULT is 32 bits, and what the rest of the register holds is not
	// promised, so it is compared as 32 bits.
	if uint32(shown) == cancelled {
		return Answer{}
	}
	if failed(shown) {
		return Answer{Outcome: Unanswered}
	}
	var item *comObject
	result, _, _ := syscall.SyscallN(dialog.methods[methodGetResult], uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&item)))
	if failed(result) || item == nil {
		return Answer{Outcome: Unanswered}
	}
	defer item.release()
	path := pathOf(item)
	if path == "" {
		return Answer{Outcome: Unanswered}
	}
	return Answer{Path: path}
}

// made is the dialog for a question, set up and not shown, with what lets
// go of it and of COM on this thread, or false when there is no dialog to
// make. The thread is the caller's and is already held.
func made(question Question) (*comObject, func(), bool) {
	if result, _, _ := coInitializeEx.Call(0, apartmentThreaded|noOLE1DDE); failed(result) {
		return nil, nil, false
	}
	class := &classFileOpenDialog
	if question.Kind == NewFile {
		class = &classFileSaveDialog
	}
	var dialog *comObject
	result, _, _ := coCreateInstance.Call(uintptr(unsafe.Pointer(class)), 0, inProcessServer,
		uintptr(unsafe.Pointer(&interfaceFileDialog)), uintptr(unsafe.Pointer(&dialog)))
	if failed(result) || dialog == nil {
		_, _, _ = coUninitialize.Call()
		return nil, nil, false
	}
	done := func() {
		dialog.release()
		_, _, _ = coUninitialize.Call()
	}
	if !put(dialog, question) {
		done()
		return nil, nil, false
	}
	return dialog, done, true
}

// put gives the dialog the question: what it may choose, its title, the
// kinds of file offered and the folder to start in. False when the dialog
// would not take what it may choose, since a dialog left to choose anything
// could answer with a folder for a file.
//
// What the dialog answers to the rest is not heard. Each only makes the
// dialog easier to use, and one that refused it still answers the question
// right.
func put(dialog *comObject, question Question) bool {
	var options uint32
	got, _, _ := syscall.SyscallN(dialog.methods[methodGetOptions], uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&options)))
	if failed(got) {
		return false
	}
	set, _, _ := syscall.SyscallN(dialog.methods[methodSetOptions], uintptr(unsafe.Pointer(dialog)), uintptr(options|optionsFor(question.Kind)))
	if failed(set) {
		return false
	}
	say(dialog, methodSetTitle, question.Title)
	if question.Kind != Folder {
		if kinds := typesOf(question.Sorts, question.Everything); len(kinds) > 0 {
			_, _, _ = syscall.SyscallN(dialog.methods[methodSetFileTypes], uintptr(unsafe.Pointer(dialog)), uintptr(len(kinds)), uintptr(unsafe.Pointer(&kinds[0])))
		}
	}
	if question.Kind == NewFile {
		say(dialog, methodSetFileName, question.Name)
		say(dialog, methodSetExtension, extensionOf(question.Sorts))
	}
	if info, err := os.Stat(question.In); err == nil && info.IsDir() {
		startIn(dialog, question.In)
	}
	return true
}

// say gives the dialog a text through the method at a place. No text leaves the dialog as
// it is.
func say(dialog *comObject, method int, text string) {
	if text != "" {
		said := wide(text)
		_, _, _ = syscall.SyscallN(dialog.methods[method], uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&said[0])))
	}
}

// extensionOf is what a name written without an extension gets: that of the first kind
// offered. The dialog puts it there before it asks whether to replace a file, so it asks
// about the name the file will have.
func extensionOf(sorts []Sort) string {
	if len(sorts) == 0 || len(sorts[0].Patterns) == 0 {
		return ""
	}
	return strings.TrimPrefix(sorts[0].Patterns[0], "*.")
}

// optionsFor is what the dialog may choose for a kind of question, added to
// what it does by itself, which includes leaving the working folder of the
// program where it was.
//
// Every kind is held to the file system, because a phone or a place in an
// archive has no path to answer with. A file must be there, and a folder is a
// folder. A file to write that is there is chosen only after the dialog asked whether to
// replace it. It does that by itself too, and is told anyway, because whoever hears the
// path takes it for a yes.
func optionsFor(kind Kind) uint32 {
	switch kind {
	case Folder:
		return optionForceFileSystem | optionPickFolders
	case NewFile:
		return optionForceFileSystem | optionAskToReplace
	case File:
	}
	return optionForceFileSystem | optionFileMustExist
}

// startIn points the dialog at a folder.
func startIn(dialog *comObject, folder string) {
	giveFolder(dialog, methodSetFolder, folder)
}

// giveFolder hands the dialog a folder through the method at a place, as the
// item of the shell that names the folder. A folder the shell cannot name is
// not given.
func giveFolder(dialog *comObject, method int, folder string) {
	path := wide(folder)
	var item *comObject
	result, _, _ := shCreateItemFromParsingName.Call(uintptr(unsafe.Pointer(&path[0])), 0,
		uintptr(unsafe.Pointer(&interfaceShellItem)), uintptr(unsafe.Pointer(&item)))
	if failed(result) || item == nil {
		return
	}
	defer item.release()
	_, _, _ = syscall.SyscallN(dialog.methods[method], uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(item)))
}

// pathOf is the path an item of the shell names on a disk, or nothing for an
// item that has none.
func pathOf(item *comObject) string {
	var text *uint16
	result, _, _ := syscall.SyscallN(item.methods[itemMethodGetDisplayName], uintptr(unsafe.Pointer(item)), displayFileSystemPath,
		uintptr(unsafe.Pointer(&text)))
	if failed(result) || text == nil {
		return ""
	}
	defer func() { _, _, _ = coTaskMemFree.Call(uintptr(unsafe.Pointer(text))) }()
	return fromWide(text)
}

// longestPath is the most UTF-16 units a path of Windows can hold, which
// bounds the reading of one the dialog wrote.
const longestPath = 32767

// fromWide is the text of a path the dialog wrote, in UTF-16 ending in a
// zero, in memory COM gave it.
func fromWide(text *uint16) string {
	var units []uint16
	at := unsafe.Pointer(text)
	for range longestPath {
		unit := *(*uint16)(at)
		if unit == 0 {
			break
		}
		units = append(units, unit)
		at = unsafe.Add(at, unsafe.Sizeof(unit))
	}
	return string(utf16.Decode(units))
}

// wide is text the way Windows reads it, in UTF-16 ending in a zero, without
// the zeros it held, since one would end it early.
func wide(text string) []uint16 {
	return append(utf16.Encode([]rune(strings.ReplaceAll(text, "\x00", ""))), 0)
}

// everyFile is the pattern of every file on Windows, which matches a name
// without an extension too.
const everyFile = "*.*"

// patternSeparator stands between two patterns of one kind in what the dialog
// matches by, and shownSeparator in the brackets a person reads, which take no
// semicolon (D17).
const (
	patternSeparator = ";"
	shownSeparator   = ", "
)

// kindOfFile is one kind of file the way the dialog reads it, COMDLG_FILTERSPEC:
// the name a person reads and the patterns, both in UTF-16 ending in a zero.
// The pointers are Go's and keep their texts alive for as long as the kinds
// are.
type kindOfFile struct {
	name     *uint16
	patterns *uint16
}

// typesOf is the kinds of file offered, the way the dialog reads them.
//
// Each kind is the name a person reads, with its patterns after it in
// brackets as every program on Windows shows them, and the patterns the
// dialog matches by. Every file comes last. A kind with no pattern offers
// nothing and is left out, and with none left the dialog is offered no list
// at all, which shows every file.
//
// Windows matches a pattern whatever its case, so each is given once.
func typesOf(sorts []Sort, everything string) []kindOfFile {
	var kinds []kindOfFile
	offer := func(name string, patterns []string) {
		shown := name + " (" + strings.Join(patterns, shownSeparator) + ")"
		kinds = append(kinds, kindOfFile{name: &wide(shown)[0], patterns: &wide(strings.Join(patterns, patternSeparator))[0]})
	}
	for _, sort := range sorts {
		if len(sort.Patterns) > 0 {
			offer(sort.Name, sort.Patterns)
		}
	}
	if len(kinds) == 0 {
		return nil
	}
	offer(everything, []string{everyFile})
	return kinds
}
