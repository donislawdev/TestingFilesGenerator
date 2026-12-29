package screens

import (
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// support asks somebody who uses the program a lot whether they want to support it. It
// does so once, right after a run that made every file, and never in the middle of work.
type support struct {
	app *App
	// days is on how many days they used it, from the moment it is time to ask until they
	// are asked.
	days uint
}

// made hears of a run that made every file.
func (s *support) made(run *results.Run) {
	s.app.keep.Ran(run.At.Format(time.DateOnly), func(days uint) {
		s.days = days
		s.ask()
	})
	s.ask()
}

// ask puts the question over the window. While more files are made, or another question
// is open, it waits for the end of the next run.
func (s *support) ask() {
	if s.days == 0 || s.app.queue.Now() != nil || s.app.on.Asked() {
		return
	}
	s.app.on.Ask(kit.Ask{Title: words.SupportAsk, Body: words.SupportBody(s.days), Yes: words.PlaceDonate, No: words.SupportNo,
		Do: func() { s.app.sys.Open(text.SupportURL) }})
	s.days = 0
}
