//go:build !linux

package host

import "github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"

func askTheSystem(q chooser.Question) chooser.Answer { return chooser.Ask(q) }

// needs is nothing here: every Windows and macOS the program starts on has what a
// window asks for, a desktop included.
const needs = ""

func noDesktop() bool { return false }
