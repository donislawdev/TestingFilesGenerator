// Package chooser asks the file chooser of the system for a file or a folder:
// the window every other program on that computer opens to choose one
// (docs/SYSTEM-CHOOSER-2026-12-14.md, O76).
//
// It knows the system and nothing of the library the window is drawn with. The
// window says what it asks for, says so on the screen when the system does not
// answer, and puts what it heard into the box that asked. The
// question and its answer are the same on every system, in this file. How
// one is asked is not, so each system has a file of its own, and a system
// with none answers every question with Unanswered.
//
// # Windows: the dialog of File Explorer (dialog_windows.go)
//
// Asked through COM, whose objects carry a table of their methods. The
// methods are called through that table with syscall, the way this window
// already calls the system, so no C is written for it and the two libraries
// it loads are loaded by name only because Windows keeps both mapped from
// boot.
//
// # macOS: the open panel of AppKit (panel_darwin.go)
//
// Asked in Objective-C, the only language AppKit offers it in, on the thread
// that draws. The first C of this tree, which is why a guard names the files
// allowed to hold any.
//
// # Linux: the file chooser portal (portal_linux.go)
//
// The chooser of GNOME, of KDE or of whatever the desktop put behind
// xdg-desktop-portal, asked over the session bus, a socket of this computer.
package chooser

// Kind is what a question asks for.
type Kind int

const (
	// File is a file that is there, to be read.
	File Kind = iota
	// Folder is a folder that is there, or one the person makes in the
	// chooser on the way.
	Folder
	// NewFile is a name to write a file under. One that is there already is chosen only
	// after the chooser asked whether to replace it, so whoever hears it may.
	NewFile
)

// Sort is one kind of file offered, under the name a person reads for it,
// and the patterns of the names that are of that kind, such as "*.yaml".
type Sort struct {
	Name     string
	Patterns []string
}

// Question is one question to the chooser of the system.
type Question struct {
	Kind Kind
	// Parent is the window the chooser stands over, as the system names
	// it: a window handle on Windows and an X11 window on Linux. Nought
	// stands it over no window. macOS is given nothing, since its panel
	// waits on the thread that draws.
	Parent uintptr
	// Title says what is being chosen, in the language of the window. The
	// rest of the chooser speaks the language of the system, as it does
	// for every program.
	Title string
	// Sorts are offered first, and Everything, the name of every file,
	// after them. A folder is offered no kinds, and a file with no Sorts is
	// offered every file and no list.
	Sorts      []Sort
	Everything string
	// In is the folder to start in. A chooser given none starts where the
	// system last left it for this program. The dialog of Windows and the
	// portal are given it only when it is there. The panel of macOS takes it
	// as it comes, because it is asked on the main thread, so the asker gives
	// a folder it found to be there.
	In string
	// Name is what a NewFile is called until the person writes another name.
	Name string
}

// Outcome is how a question ended.
type Outcome int

const (
	// Chosen is a path, or nothing when the person changed their mind.
	Chosen Outcome = iota
	// Elsewhere is an address that is not a file on a disk of this
	// computer, which a Linux portal can answer with.
	Elsewhere
	// Unanswered is no chooser shown, or one the system ended without a
	// person or answered in a way that names no path. Whoever asked asks
	// another way.
	Unanswered
)

// Answer is how a question ended, and the path or address it came with.
type Answer struct {
	Path    string
	Outcome Outcome
}
