package chooser

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	shParseDisplayName         = shell32.NewProc("SHParseDisplayName")
	shOpenFolderAndSelectItems = shell32.NewProc("SHOpenFolderAndSelectItems")
	shellExecuteEx             = shell32.NewProc("ShellExecuteExW")
)

// The words of ShellExecuteExW, from shellapi.h of the Windows SDK 10.0.28000.0.
const (
	// finishFirst has the call done with its work before it comes back, because
	// the thread it is made on ends right after.
	finishFirst = 0x00000100
	// keepQuiet leaves the saying of a failure to this program.
	keepQuiet  = 0x00000400
	showNormal = 1
)

// execution is SHELLEXECUTEINFOW, laid out as Windows reads it.
type execution struct {
	size                              uint32
	mask                              uint32
	window                            uintptr
	verb, file, parameters, directory *uint16
	show                              int32
	instance, idList                  uintptr
	class                             *uint16
	classKey                          uintptr
	hotKey                            uint32
	icon, process                     uintptr
}

// Show opens a folder in File Explorer, or the folder of a file with the file
// marked.
//
// It is asked of the shell and not of explorer.exe, which takes over a second to
// answer whoever started it. It still waits for the shell, so it is called off
// the thread that draws, in a goroutine that ends after it: the thread is set up
// for COM and is never let go, for the reason Ask gives.
func Show(path string, file bool) error {
	runtime.LockOSThread()
	if result, _, _ := coInitializeEx.Call(0, apartmentThreaded|noOLE1DDE); failed(result) {
		return fmt.Errorf("the system did not open its file manager (%#x)", uint32(result))
	}
	defer func() { _, _, _ = coUninitialize.Call() }()
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	if file {
		return markFile(name)
	}
	// "explore" is for folders alone, so nothing that took the place of the folder
	// can be started by it.
	verb, err := syscall.UTF16PtrFromString("explore")
	if err != nil {
		return err
	}
	asked := execution{mask: finishFirst | keepQuiet, verb: verb, file: name, show: showNormal}
	asked.size = uint32(unsafe.Sizeof(asked))
	if done, _, why := shellExecuteEx.Call(uintptr(unsafe.Pointer(&asked))); done == 0 {
		return why
	}
	return nil
}

func markFile(name *uint16) error {
	var item uintptr
	if result, _, _ := shParseDisplayName.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&item)), 0, 0); failed(result) {
		return syscall.Errno(result & 0xFFFF)
	}
	defer func() { _, _, _ = coTaskMemFree.Call(item) }()
	if result, _, _ := shOpenFolderAndSelectItems.Call(item, 0, 0, 0); failed(result) {
		return syscall.Errno(result & 0xFFFF)
	}
	return nil
}
