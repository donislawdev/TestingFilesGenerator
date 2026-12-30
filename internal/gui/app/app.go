// Package app is the desktop program: its window, what stands in it and how it
// is started.
package app

import (
	"fmt"
	"io"
	"runtime/debug"

	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all" // puts every format in the registry
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/host"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/icon"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/screens"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/tool/all" // and every tool in its own
	"github.com/donislawdev/TestingFilesGenerator/internal/version"
)

// id is the name of the program for the system, the same as in its packages.
const id = "com.donislawdev.tfg-gui"

// heapGrowth is how much the memory of the program may grow before it is swept,
// in percent. The usual 100 lets a window that stands open hold twice what it
// needs.
const heapGrowth = 50

// Run opens the window and comes back with the exit code when it is closed.
func Run(args []string, errOut io.Writer) int {
	debug.SetGCPercent(heapGrowth)
	if ReadLaunch(args).Catalogue {
		_, h := Catalogue(kept.Look{}, errOut)
		return show(h, errOut)
	}
	a, h := Program(kept.Look{}, errOut)
	defer func() { a.Finish(h.Stood()) }()
	return show(h, errOut)
}

func show(h *host.Host, errOut io.Writer) int {
	if err := h.Run(); err != nil {
		fmt.Fprintf(errOut, "tfg-gui: %v\n", err)
		return 1
	}
	return 0
}

// Launch is what the program was started with.
type Launch struct {
	// Catalogue shows every part of the window in every state, for whoever
	// builds it.
	Catalogue bool
}

// ReadLaunch reads the arguments. The catalogue has two spellings, because a flag
// typed the other way would open the usual window without a word.
func ReadLaunch(args []string) Launch {
	var l Launch
	for _, arg := range args {
		if arg == "--catalogue" || arg == "--catalog" {
			l.Catalogue = true
		}
	}
	return l
}

// Program is the program and its window, not on the screen yet. Without a look it has the
// one the person gave it last.
func Program(look kept.Look, errOut io.Writer) (*screens.App, *host.Host) {
	// An account with no home folder has no such file, which the window says when
	// there is something to remember.
	remembered, _ := ownfile.Named(kept.FileName)
	a := screens.New(state.StartingDirectory(), remembered)
	if look == (kept.Look{}) {
		look = a.Look()
	}
	keys := make([]host.Key, 0, len(a.Keys()))
	for _, k := range a.Keys() {
		keys = append(keys, host.Key{Keys: k.Keys, Do: k.Do})
	}
	h := host.New(host.Options{Title: text.WindowTitle(version.Version), ID: id, Icon: icon.PNG, Surface: a.Surface(),
		Look: look, Looked: a.Looked, Keys: keys, Closing: a.AskToClose, Errors: errOut})
	a.Use(h)
	return a, h
}

// Catalogue is the window with every part of it in every state.
func Catalogue(look kept.Look, errOut io.Writer) (*kit.Surface, *host.Host) {
	var h *host.Host
	var on *kit.Surface
	on = kit.NewSurface(func() kit.Element { return kit.Pieces(on, func(theme string) { h.Choose(kept.InTheme(theme)) }) })
	h = host.New(host.Options{Title: text.WindowTitle(version.Version), ID: id, Icon: icon.PNG,
		Surface: on, Look: look, Looked: func(...kept.Choice) { /* nothing is remembered here */ }, Closing: func() { /* nothing runs here that would have to end first */ }, Errors: errOut})
	return on, h
}
