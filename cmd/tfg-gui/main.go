// Command tfg-gui is the desktop interface.
//
// It is a separate binary, so the command line carries nothing that draws a
// window and runs on a computer that has none.
package main

import (
	"os"

	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/app"

	// First in the process, so no library of Windows is taken from the folder the
	// program was downloaded to.
	_ "github.com/donislawdev/TestingFilesGenerator/internal/gui/onlysystem"
)

func main() {
	// This process is the window's own, so the memory setting holds each
	// whole run and not only its plan - engine/processmemory.go says why only
	// the two main functions say so.
	engine.OwnProcess()
	os.Exit(app.Run(os.Args[1:], os.Stderr))
}
