package screens

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// exit is how the window goes: nothing is left half written, and nobody is asked twice.
type exit struct {
	app *App
	// closing says that the window goes as soon as the work has stopped, and leaving that
	// it goes as soon as the permissions are written.
	closing, leaving bool
}

// working says that files are being made or deleted, or that a tool is at work.
func working(a *App) bool { return a.work.Now() != nil || a.tools.work.Now() != nil }

// busy tells the frame of the window whether closing it now would stop something.
func (e *exit) busy() {
	e.app.sys.Busy(working(e.app) || saving(e.app))
}

// saving says that a permission or a set is on its way to the disk, which takes a moment.
func saving(a *App) bool { return a.settings.allowed.Saving() || a.sets.writing > 0 }

// ask is what closing the window comes to while something runs. Once a person said yes
// there is nothing more to ask: the window goes when the work has stopped, and no answer
// would keep it.
func (e *exit) ask() {
	if e.closing || e.leaving {
		return
	}
	now, tool := e.app.work.Now(), e.app.tools.work.Now()
	if now == nil && tool == nil {
		e.leaving = true
		e.leave()
		return
	}
	ask := kit.Ask{Title: words.CloseAsk, Body: words.CloseBody, Yes: words.CloseYes, No: words.CloseNo, Do: e.close}
	switch {
	case now == nil:
		ask.Title, ask.Body, ask.No = words.CloseTool, words.CloseToolBody, words.CloseToolNo
	case now.Deletes:
		ask.Title, ask.Body, ask.No = words.CloseDeleting, words.CloseDeletingBody, words.CloseDeletingNo
	}
	if now != nil && tool != nil {
		ask.Body = words.InTurn(ask.Body, words.CloseBothBody)
	}
	e.app.on.Ask(ask)
}

// close stops the work and waits for it beside the window, so the file that is
// being written is whole or gone and the manifest lists what is there.
func (e *exit) close() {
	e.closing = true
	files, tool := e.app.work.Close(), e.app.tools.work.Close()
	go func() {
		files()
		tool()
		e.app.on.Post(func() {
			e.leaving = true
			e.leave()
		})
	}()
}

// stay gives up on closing. A yes to stopping the work was no answer to what somebody has to
// read now, so the window goes on as if nobody had closed it.
func (e *exit) stay() {
	e.closing = false
	e.app.work.Open()
	e.app.tools.work.Open()
}

// leave closes the window that was asked to, once nothing is being saved, and says
// whether it did. A permission that could not be saved keeps it open once, because
// somebody who took one away has to know that it is still given, and so does a set that
// was not saved. What was started while one was being written is asked about like
// anything that runs.
func (e *exit) leave() bool {
	allowed := e.app.settings.allowed
	if !e.leaving || saving(e.app) {
		return false
	}
	e.leaving = false
	if allowed.Unheard() {
		e.stay()
		e.app.Go(words.PlaceSettings)
		e.app.on.Tell(kit.Careful, words.PermissionNotSaved, words.PermissionKeptOpen)
		return false
	}
	if e.app.sets.unheard() {
		e.stay()
		return false
	}
	if !e.closing && working(e.app) {
		e.ask()
		return false
	}
	e.app.sys.Close()
	return true
}
