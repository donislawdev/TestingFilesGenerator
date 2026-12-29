package host

import (
	"math"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// SameAsSystem is the theme that follows the computer.
const SameAsSystem = "system"

// TextSizes are the sizes of the letters and of the rows that hold them, in percent, as
// [kit.WholeSizes] are those of everything.
var TextSizes = []int{100, 110, 125, 150}

// Look is what a person chose. Nothing in it stands for the usual: the first
// theme, 100%, and the text as the system has it.
type Look struct {
	Theme string
	// Whole is the size of everything, and Text of the letters alone, 0 while it
	// follows the system.
	Whole, Text int
	// Width and Height are the window at the start, in points of the system.
	Width, Height int
}

// look is that choice with what the system says beside it.
type look struct {
	Look
	systemText                  int
	systemLight, systemContrast bool
	// screen is the monitor the window is on. A person can have several, and drag the
	// window from a large one to a small one.
	screen kit.Monitor
}

// whole is the size of everything the window wears where it is now.
func (l *look) whole() int { return l.screen.Wears(l.Whole) }

func (l *look) theme() *kit.Theme {
	if l.Theme == SameAsSystem {
		return kit.ThemeOfSystem(!l.systemLight, l.systemContrast)
	}
	return kit.ThemeNamed(l.Theme)
}

// text is the size of the letters, where 1 is 100%.
func (l *look) text() float64 {
	n := l.Text
	if n == 0 {
		n = l.systemText
	}
	return float64(max(TextSizes[0], min(n, TextSizes[len(TextSizes)-1]))) / 100
}

// wear puts the look on. It also puts a size right that this version does not
// have.
func (l *look) wear() {
	if !slices.Contains(kit.WholeSizes, l.Whole) {
		l.Whole = 100
	}
	if l.Width == 0 || l.Height == 0 {
		l.Width, l.Height = kit.FirstWidth*l.whole()/100, kit.FirstHeight*l.whole()/100
	}
	kit.Wear(l.theme(), l.text())
}

func (l *look) smallest() (width, height int) {
	return kit.LeastWidth * l.whole() / 100, kit.LeastHeight * l.whole() / 100
}

// points is a length of the window in the points its content is measured in.
func (l *look) points(length int) float64 { return float64(length) * 100 / float64(l.whole()) }

// Offered are the sizes that fit on the screen the window is on.
func (h *Host) Offered() []int { return h.look.screen.Offers() }

// Chosen is the look as the person chose it.
func (h *Host) Chosen() Look { return h.look.Look }

// Choose changes the look of the window that is open.
func (h *Host) Choose(theme string, whole, text int) {
	h.look.Theme, h.look.Whole, h.look.Text = theme, whole, text
	h.dress()
}

// Step goes to the next size up or down, the way browsers do it. Nought goes back
// to 100%.
func (h *Host) Step(by int) {
	before, next := h.look.whole(), 100
	if by != 0 {
		// Where there is no further step the choice stays, for a larger screen.
		if next = h.look.screen.Next(h.look.Whole, by); next == before {
			return
		}
	}
	if h.look.Whole = next; h.look.whole() != before {
		h.dress()
	}
}

// dress puts the look on a window that is open, and builds the window again.
func (h *Host) dress() {
	h.look.wear()
	h.view.ShowTheme(kit.Worn().Library())
	h.scale()
	h.border.dress(h)
}

// border is what belongs to the system around the window: the title bar and the
// smallest size. It is given one look at a time, or two quick changes could end with
// the first one on it. A look that comes meanwhile waits, and only the last of them
// is put on. All of it belongs to the thread of the window.
type border struct {
	// changing says that the system is being given a look, and stale that the person
	// has chosen another one since.
	changing, stale bool
	// tooLarge says that the window opened larger than the monitor, and has to be made
	// smaller once. Later its size is the person's, who may be dragging it.
	tooLarge bool
}

func (b *border) dress(h *Host) {
	if b.changing {
		b.stale = true
		return
	}
	b.changing, b.stale = true, false
	least, lowest := h.look.smallest()
	worn, room := kit.Worn(), kit.Monitor{Width: math.MaxInt, Height: math.MaxInt}
	if b.tooLarge {
		b.tooLarge, room = false, h.look.screen
	}
	// The frame is asked beside the window: it answers from the thread of the
	// system, which may be waiting for this one.
	go func() {
		colourBar(h.frame, worn)
		h.frame.SetMinSize(least, lowest)
		width, height := h.frame.Size()
		if wide, high := min(max(width, least), room.Width), min(max(height, lowest), room.Height); wide != width || high != height {
			h.frame.SetSize(wide, high)
			width, height = h.frame.Size()
		}
		h.o.Surface.Post(func() { b.dressed(h, width, height) })
	}()
}

// dressed is told that the look is on, and puts on the next one if there has been
// another since.
func (b *border) dressed(h *Host, width, height int) {
	b.changing = false
	h.o.Surface.Fit(h.look.points(width), h.look.points(height))
	h.o.Surface.Rebuild()
	if b.stale {
		b.dress(h)
	}
}

// measureScreen finds out what fits. It asks the system, so it does not run while
// drawing.
func (h *Host) measureScreen() {
	screen, err := h.frame.GetScreen()
	on, none := roomOn(screen), kit.Monitor{}
	if err != nil || on == none {
		return
	}
	width, height := h.frame.Size()
	h.o.Surface.Post(func() {
		before, first := h.look.whole(), h.look.screen == none
		h.look.screen = on
		h.border.tooLarge = h.border.tooLarge || first && (width > on.Width || height > on.Height)
		if h.look.whole() != before || h.border.tooLarge {
			h.dress()
		}
	})
}

// roomOn is a monitor without the bars of the system.
func roomOn(s *application.Screen) kit.Monitor {
	if s == nil || s.WorkArea.Width <= 0 || s.WorkArea.Height <= 0 {
		return kit.Monitor{}
	}
	return kit.Monitor{Width: s.WorkArea.Width, Height: s.WorkArea.Height}
}
