// Package host is the window as the system knows it: its frame, its size on the
// screen, its keys, and what it asks the system for.
//
// It and internal/gui/kit are the two packages that know the library the window
// is made with. What stands in the window is built by kit, and this package
// knows nothing of it.
package host

import (
	"errors"
	"io"
	"math"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// Key is a press of the keyboard that does something from every screen.
type Key struct {
	Keys string
	Do   func()
}

// Options is what a window begins with.
type Options struct {
	Title, ID string
	Icon      []byte
	Surface   *kit.Surface
	Look      Look
	Keys      []Key
	// Closing is asked on the window's thread when a person closes the window
	// while Busy. It ends with Close, or with nothing for a window that stays.
	Closing func()
	Errors  io.Writer
}

// Host is the one window of the program.
type Host struct {
	desk
	view *window.View
	look look
	// begun says that the window came up. busy says that closing would lose
	// something, and leaving that it was agreed to.
	begun, busy, leaving atomic.Bool
	last                 sync.Once
	border               border
}

// New is a window that is not on the screen yet.
func New(o Options) *Host {
	h := &Host{desk: desk{o: o}}
	h.look.Look = o.Look
	return h
}

// Run shows the window and comes back when it is closed. The error of a window
// that never came up is a sentence for a person.
func (h *Host) Run() error {
	if noDesktop() {
		return errors.New(words.DidNotStart(words.NoDesktop, needs))
	}
	// Where there is no graphics card the window is drawn on the processor: a
	// virtual computer, or one reached from afar. A computer with a card is not
	// changed by this.
	window.AcceptSoftwareDevice()
	h.app = application.New(application.Options{
		Name: h.o.Title, Icon: h.o.Icon,
		// A release build of the library says nothing about a failure unless it
		// is asked to.
		ErrorHandler: h.heardError,
		ShouldQuit:   func() bool { return h.mayClose() },
		Mac:          application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		Linux:        application.LinuxOptions{ApplicationID: h.o.ID, ProgramName: h.o.ID},
	})
	h.o.Surface.Failed = h.failed
	// Where the system tells the main monitor before there is a window, the window opens
	// in a size that fits it. Elsewhere it hears of the monitor when it is shown.
	h.look.screen = roomOn(h.app.Screen.GetPrimary())
	h.look.wear()
	h.keys()
	least, lowest := h.look.smallest()
	h.frame = h.app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: h.o.Title, Width: h.look.Width, Height: h.look.Height, MinWidth: least, MinHeight: lowest,
		Windows: titleBar(kit.Worn()), Content: window.Content(h.o.Surface.Content, window.WithView(h.opened)),
	})
	h.o.Surface.Fit(h.look.points(h.look.Width), h.look.points(h.look.Height))
	h.follow()
	err := h.app.Run()
	if err == nil {
		return nil
	}
	h.lastWords(err)
	if !h.begun.Load() {
		return errors.New(h.why(err))
	}
	return err
}

// heardError hears of everything the library could not do. After the errors it
// calls fatal it ends the program by itself, so a person has to be told first.
func (h *Host) heardError(err error) {
	h.failed(err)
	if fatal := (*application.FatalError)(nil); errors.As(err, &fatal) {
		h.lastWords(fatal.Unwrap())
	}
}

// lastWords says why there is no window, in a dialog of the system. The first line
// is the cause, and what follows it is for whoever repairs the program: it is on
// the standard error already.
//
// The dialog has a thread of its own. On the thread of the window it would keep
// that window's messages going, and a window that has just broken would break again
// under it. It is shown once: whatever breaks meanwhile waits for it.
func (h *Host) lastWords(err error) {
	h.last.Do(func() {
		read := make(chan struct{})
		go func() {
			defer close(read)
			chooser.Alert(h.o.Title, h.why(err))
		}()
		<-read
	})
}

// why is an error of the library as a person reads it: a window that never came up
// is another matter than one that broke.
func (h *Host) why(err error) string {
	cause, _, _ := strings.Cut(strings.TrimSpace(err.Error()), "\n")
	cause = core.ShownText(strings.TrimPrefix(cause, "panic error: "))
	if !h.begun.Load() {
		return words.DidNotStart(cause, needs)
	}
	return words.LastWords(cause)
}

func (h *Host) keys() {
	all := append([]Key{
		{"Ctrl+=", func() { h.Step(1) }}, {words.KeyLarger, func() { h.Step(1) }},
		{words.KeySmaller, func() { h.Step(-1) }}, {words.KeyUsual, func() { h.Step(0) }}}, h.o.Keys...)
	for _, k := range all {
		h.app.KeyBinding.Add(k.Keys, func(application.Window) { h.o.Surface.Post(k.Do) })
	}
}

// opened is called when the window has something to draw on, before the first
// frame.
func (h *Host) opened(v *window.View) {
	h.begun.Store(true)
	h.view, v.Theme = v, kit.Worn().Library()
	h.o.Surface.Attach(v.UI)
	h.scale()
	v.OnSystemPreferences = h.heard
}

func (h *Host) scale() {
	h.failed(h.view.SetScale(float64(h.look.whole()) / 100))
	h.failed(h.view.SetTextScale(h.look.text()))
}

// follow hears of what happens to the frame. The system calls these on threads of
// its own.
func (h *Host) follow() {
	h.frame.OnWindowEvent(events.Common.WindowDidResize, func(*application.WindowEvent) { h.resized() })
	// Linux does not tell that a window was moved. It is asked there when the window
	// gets another size, and when the person comes back to it.
	for _, now := range []events.WindowEventType{
		events.Common.WindowDidMove, events.Common.WindowShow, events.Common.WindowDPIChanged,
		events.Common.WindowDidResize, events.Common.WindowFocus,
	} {
		h.frame.OnWindowEvent(now, func(*application.WindowEvent) { h.measureScreen() })
	}
	h.frame.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !h.mayClose() {
			e.Cancel()
		}
	})
}

// resized builds the screen again when the window grows or shrinks past a place
// where the layout changes. Between those only the library moves things.
func (h *Host) resized() {
	width, height := h.frame.Size()
	h.o.Surface.Post(func() {
		if width > 0 && height > 0 && h.o.Surface.Fit(h.look.points(width), h.look.points(height)) {
			h.o.Surface.Rebuild()
		}
	})
}

// Resize gives the window another size, in points of the system.
func (h *Host) Resize(width, height int) { h.frame.SetSize(width, height) }

// ---- closing

// Busy says whether closing the window now would stop something.
func (h *Host) Busy(on bool) { h.busy.Store(on) }

// mayClose is asked by the system on a thread of its own. A window that is busy
// asks the person first, and one whose thread is gone is let go.
func (h *Host) mayClose() bool {
	if !h.busy.Load() || h.leaving.Load() {
		return true
	}
	return !h.view.UI.Post(h.o.Closing)
}

// Close closes the window without asking.
func (h *Host) Close() {
	h.leaving.Store(true)
	h.frame.Close()
}

// ---- the preferences of the system

// heard is told what the person set in the system, at the start and after every
// change, on the window's thread.
func (h *Host) heard(p fluidui.SystemPreferences) {
	before := h.look
	if p.Known&fluidui.PreferenceTextScale != 0 {
		h.look.systemText = int(math.Round(p.TextScale * 100))
	}
	if p.Known&fluidui.PreferenceColorScheme != 0 {
		h.look.systemLight = !p.Dark
	}
	if p.Known&fluidui.PreferenceHighContrast != 0 {
		h.look.systemContrast = p.HighContrast
	}
	if h.look.text() != before.text() || h.look.theme() != before.theme() {
		h.dress()
	}
}
