package screens

import (
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// support asks somebody who uses the program a lot whether they want to support it. It
// does so once, right after something they asked for is done, and never when the program
// starts or in the middle of work.
type support struct {
	app *App
	// days is on how many days they used it, from the moment it is time to ask until they
	// are asked.
	days uint
	// well says that what ended last did all that was asked of it.
	well bool
}

// ended hears of every run, of the ones that make files and of the tools. well is one that
// made every file, or that found nothing wrong.
func (s *support) ended(well bool) {
	if s.well = well; !well {
		return
	}
	s.app.keep.Worked(time.Now().Format(time.DateOnly), func(days uint) {
		s.days = days
		s.ask()
	})
	s.ask()
}

// ask puts the question over the window. While something else runs, or another question
// is open, it waits for the end of the next run, and so it does when a run was stopped
// before the disk answered.
func (s *support) ask() {
	if s.days == 0 || !s.well || working(s.app) || s.app.on.Asked() {
		return
	}
	s.app.on.Ask(kit.Ask{Title: words.SupportAsk, Body: words.SupportBody(s.days), Yes: words.PlaceDonate, No: words.SupportNo,
		Do: func() { s.app.sys.Open(text.SupportURL) }})
	s.days = 0
}
