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
	e.app.sys.Busy(working(e.app) || e.app.settings.allowed.Saving())
}

// ask is what closing the window comes to while something runs. Once a person said yes
// there is nothing more to ask: the window goes when the work has stopped, and no answer
// would keep it.
func (e *exit) ask() {
	if e.closing || e.leaving {
		return
	}
	now, tool := e.app.work.Now(), e.app.tools.work.Now()
	if now == nil && tool == nil {
		// A permission is on its way to the disk, which takes a moment.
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

// leave closes the window that was asked to, once no permission is being written, and says
// whether it did. A permission that could not be saved keeps it open once, because
// somebody who took one away has to know that it is still given. A yes to stopping the
// work was no answer to that, so the window goes on as if nobody had closed it. What was
// started while the permission was being written is asked about like anything that runs.
func (e *exit) leave() bool {
	allowed := e.app.settings.allowed
	if !e.leaving || allowed.Saving() {
		return false
	}
	e.leaving = false
	if allowed.Unheard() {
		e.closing = false
		e.app.work.Open()
		e.app.tools.work.Open()
		e.app.Go(words.PlaceSettings)
		e.app.on.Tell(kit.Careful, words.PermissionNotSaved, words.PermissionKeptOpen)
		return false
	}
	if !e.closing && working(e.app) {
		e.ask()
		return false
	}
	e.app.sys.Close()
	return true
}
