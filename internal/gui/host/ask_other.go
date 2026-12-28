//go:build !linux

package host

import "github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"

func askTheSystem(q chooser.Question) chooser.Answer { return chooser.Ask(q) }
