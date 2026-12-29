// Package onlysystem keeps Windows from taking a library of the system out of the
// folder this program stands in.
//
// A program that loads "dwmapi.dll" by its name gets the one beside itself when
// there is one, and a program people download stands in Downloads, where any page
// can put a file. Windows keeps a short list of libraries it never looks for that
// way, and the ones that dress a window are not on it. The library our window is
// drawn with asks for several by name, the first of them while the program is
// still starting, and so may anything it comes to use later. So the rule is set
// for the whole process instead of being watched call by call: from here on a name
// means the folder of the system.
//
// It has to be in force before that first call. Go starts the packages of a
// program in the order of their import paths, each after the ones it needs, and
// this one needs nothing but syscall, so it runs before every package of the
// library. A guard holds both halves of that sentence.
package onlysystem

import "syscall"

// searchSystem is LOAD_LIBRARY_SEARCH_SYSTEM32. A path written in full still loads
// what it names.
const searchSystem = 0x00000800

// Kept says that the rule is in force, which a guard asks.
var Kept bool

func init() {
	// kernel32 is on the list, so asking for it by name is safe. The call is in
	// every Windows this program runs on.
	set := syscall.NewLazyDLL("kernel32.dll").NewProc("SetDefaultDllDirectories")
	if set.Find() != nil {
		return
	}
	done, _, _ := set.Call(searchSystem)
	Kept = done != 0
}
