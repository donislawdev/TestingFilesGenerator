package kit

import (
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Surface is what a window draws on: the tree of its parts and the ways to change
// it while it is on the screen.
//
// Everything here belongs to the thread of the window. A worker reaches it
// through Post and through nothing else.
type Surface struct {
	tree  *ui.UI
	door  door
	whole func() Element
	names int
	// toasts are the short messages in the corner.
	toasts *ui.Toaster
	// room, low and parts are how much fits, see Fit, and marks is how many marks the
	// rail has.
	room  Room
	low   bool
	parts int
	marks float64
	// collapsed says that the rail shows pictures alone, and width and height are the
	// window as it was fitted last.
	collapsed     bool
	width, height float64
	// Keyboard is where what is typed goes.
	Keyboard *Keyboard
	// Failed hears of a change of the tree that could not be made. It is a
	// mistake in this program, so a guard fails on it and a person reads it.
	Failed func(error)
	// Changed runs after the window was built again or a screen was changed.
	Changed func()
}

const (
	idTop  = "top"
	idHold = "hold"
	idRoot = "root"
	idAsk  = "ask"
	// idFoot is where the bar at the bottom of a screen stands.
	idFoot = "foot"
	// idTurn is the button that collapses the rail.
	idTurn = "collapse"
)

// NewSurface is a window that shows what whole builds.
func NewSurface(whole func() Element) *Surface {
	s := &Surface{whole: whole, room: Usual,
		Failed: func(error) { /* the host of the window listens, and a test need not */ }, Changed: func() { /* the same */ }}
	s.Keyboard = &Keyboard{on: s}
	return s
}

// Content is the tree a window begins with.
func (s *Surface) Content() ui.Element {
	// The messages come last, so they are drawn over the rest.
	return col(0, col(0, s.root()).ID(idHold).Grow(1).Fill(), ui.NewToaster(ui.ToasterOptions{}).Into(&s.toasts)).ID(idTop).Fill()
}

// Attach gives the surface the tree it changes. A window does it when it is made.
func (s *Surface) Attach(tree *ui.UI) {
	s.tree = tree
	tree.SetSkin(face)
	tree.OnKey, tree.OnEvent = s.Keyboard.typed, s.Keyboard.entered
	s.door.open(tree)
}

// Tree is what is on the screen, for a hand that uses it.
func (s *Surface) Tree() *ui.UI { return s.tree }

func (s *Surface) root() ui.Element {
	return s.whole().e.ID(idRoot).Fill().WithFontFamily(Lettering())
}

// Lettering is the typeface of the theme worn now.
func Lettering() ui.FontFamily {
	if th.mono {
		return ui.MonospaceFont
	}
	return ui.SansFont
}

// Post runs something on the thread of the window, after what is on now. Before
// there is a window it waits for one, and once the window is gone it does nothing.
func (s *Surface) Post(do func()) { s.door.post(do) }

// door is where what a worker says comes in. It is the one thing here that is used
// from other threads, so it alone is locked.
type door struct {
	mu    sync.Mutex
	tree  *ui.UI
	early []func()
}

func (d *door) post(do func()) {
	d.mu.Lock()
	tree := d.tree
	if tree == nil {
		d.early = append(d.early, do)
	}
	d.mu.Unlock()
	if tree != nil {
		// It wakes the system's part of the window, so nothing is held meanwhile.
		tree.Post(do)
	}
}

func (d *door) open(tree *ui.UI) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.tree = tree
	for _, do := range d.early {
		tree.Post(do)
	}
	d.early = nil
}

// Room is how much there is to use, and Low says that the window is too low for
// the whole rail.
func (s *Surface) Room() Room { return s.room }
func (s *Surface) Low() bool  { return s.low }

// barHeight is about what the title bar of a system takes, and aroundMarks is
// the room around the marks of the rail and the button over them.
const (
	barHeight   = 32
	aroundMarks = 3 * edgeS
)

// Rail says how many marks the whole rail has, and whether it shows the pictures alone.
func (s *Surface) Rail(marks int, collapsed bool) {
	s.marks, s.collapsed = float64(marks), collapsed
	if s.width > 0 {
		s.Fit(s.width, s.height)
	}
}

// Fit works out the layout for a window of this size, in points at 100%, and says
// whether it is another one than before.
func (s *Surface) Fit(width, height float64) bool {
	s.width, s.height = width, height
	// What a narrow rail leaves is room for the screen.
	room := RoomFor(width + size.nav - railWidth(s.collapsed))
	low := height-barHeight < s.marks*placeHeight(s.collapsed)+aroundMarks+size.turn
	parts := partsIn(height)
	other := room != s.room || low != s.low || parts != s.parts
	s.room, s.low, s.parts = room, low, parts
	return other
}

// PartsInView is how many parts of a set the window shows before their list is rolled, so
// that what stands under them is seen as well.
func PartsInView(s *Surface) int { return s.parts }

func partsIn(height float64) int {
	title := textStrong * lineHeight * textScale
	// The title of the list with its buttons and the button under it, a line, and the title
	// and the marks under that,
	// with a gap between every two.
	taken := edgeXL + title + 2*size.control + marksOfSet*size.mark + 6*float64(GapS) + size.bar
	return max(leastParts, int((height-barHeight-taken)/size.part))
}

// Rebuild makes the whole window again: after another theme, size or layout. What
// a person typed stays, because it is not in the window but in the state behind
// it.
func (s *Surface) Rebuild() {
	s.Post(func() {
		was := holderIn(s.tree)
		// The window that was painted until now may have had other letters.
		clear(fitted)
		s.put(idHold, idRoot, s.root)
		s.Keyboard.giveBack(was)
		s.Changed()
	})
}

// put replaces the child of a parent that has no other children.
func (s *Surface) put(parent, id string, build func() ui.Element) {
	if _, there := s.tree.Lookup(parent); !there {
		return
	}
	s.noteScrolls()
	if _, there := s.tree.Lookup(id); there {
		if err := s.tree.RemoveTree(id); err != nil {
			s.Failed(err)
			return
		}
	}
	if err := s.tree.AddChildTree(parent, build()); err != nil {
		s.Failed(err)
		return
	}
	s.toasts.KeepFootClear(footOf(s.tree))
	for name, at := range scrolled {
		if w, there := s.tree.Lookup(scrollOf + name); there {
			w.ScrollY = max(at, 0)
			scrolled[name] = w.ScrollY
		}
	}
}

// noteScrolls remembers how far down every list on the screen is.
func (s *Surface) noteScrolls() {
	for name, at := range scrolled {
		if w, there := s.tree.Lookup(scrollOf + name); there && at != toTop {
			scrolled[name] = w.ScrollY
		}
	}
}

// Go brings a control into view and gives it the keyboard.
func (s *Surface) Go(id string) { s.Post(func() { s.Keyboard.stand(id) }) }

// Say tells a screen reader something that changed away from where the person is.
func (s *Surface) Say(text string) {
	if s.tree != nil {
		s.tree.Announce(text)
	}
}

// Tell shows a message in the corner for a while: something that went well, or
// that did not and needs nothing from the person.
func (s *Surface) Tell(tone Tone, title, body string) {
	long := tellFor
	if tone != Fine {
		long *= 2
	}
	if body == "" {
		long /= 2
	}
	s.toasts.KeepFootClear(footOf(s.tree))
	if _, err := s.toasts.Add(ui.ToastOptions{Title: title, Description: body, Duration: long}); err != nil {
		s.Failed(err)
	}
	// The toolkit only draws it, and by itself it is gone in a few seconds.
	s.Say(strings.TrimSuffix(title, ".") + ". " + body)
}

// footOf is how much of the bottom of a window belongs to the bar of its screen, whose
// buttons are the main ones. Messages stay above it, and one may still be there when the
// person goes on to a screen that has a bar.
func footOf(tree *ui.UI) float64 {
	if _, there := tree.Lookup(idFoot); there {
		return size.bar
	}
	return 0
}

// tellFor is long enough to read two sentences without hurry.
const tellFor = 8 * time.Second

// ---- slots

// Slot is a part of a window that is built again on its own.
type Slot struct {
	on      *Surface
	id      string
	build   func() Element
	waiting bool
	// other says that something else will stand there, so the keyboard does not
	// go to whatever comes to stand where it was.
	other bool
}

// Slot is a new place, filled with what build makes.
func (s *Surface) Slot(build func() Element) *Slot {
	s.names++
	return &Slot{on: s, id: "slot-" + strconv.Itoa(s.names), build: build}
}

// Element is the place in the tree. It is as wide as where it stands.
func (p *Slot) Element() Element { return Element{col(0, p.inner()).ID(p.id).Fluid()} }

// Narrow is the place as wide as what stands in it.
func (p *Slot) Narrow() Element { return Element{col(0, p.inner()).ID(p.id).NoShrink()} }

// Tall is the place as large as the room there is.
func (p *Slot) Tall() Element { return Element{col(0, p.inner()).ID(p.id).Grow(1).Fill()} }

func (p *Slot) inner() ui.Element { return p.build().e.ID(p.id + "-in") }

// Fill builds the part again, once the event that asked for it is over. Asking
// twice builds it once.
func (p *Slot) Fill() {
	if p.waiting || p.on.tree == nil {
		return
	}
	p.waiting = true
	p.on.Post(p.now)
}

// Swap builds something else in the place.
func (p *Slot) Swap() {
	p.other = true
	p.Fill()
}

func (p *Slot) now() {
	p.waiting = false
	if p.held() {
		p.waitForFinger()
		return
	}
	was := holderIn(p.on.tree)
	if p.other {
		was = holder{}
	}
	p.other = false
	p.on.put(p.id, p.id+"-in", p.inner)
	p.on.Keyboard.giveBack(was)
}

func (p *Slot) waitForFinger() {
	if finger.waits[p] {
		return
	}
	finger.waits[p] = true
	time.AfterFunc(longPress-time.Since(finger.since), func() { p.on.Post(p.late) })
}

// late builds a part that has waited for a finger as long as it may.
func (p *Slot) late() {
	if finger.waits[p] {
		delete(finger.waits, p)
		p.now()
	}
}

// held says that a button in this part is held down. One that has gone from the window
// is not: the toolkit tells nobody that it went.
func (p *Slot) held() bool {
	at := finger.on
	if at == nil || time.Since(finger.since) >= longPress {
		return false
	}
	if now, there := p.on.tree.Lookup(at.ID); !there || now != at {
		return false
	}
	for there := true; there; at, there = p.on.tree.Lookup(at.Parent) {
		if at.ID == p.id {
			return true
		}
	}
	return false
}

// ---- a question before something that cannot be undone

// Ask is a question with two answers. Escape and No are the same.
type Ask struct {
	Title, Body string
	// About is what the question is about and its sentence has no room for, such
	// as a long folder.
	About   []Element
	Yes, No string
	// Deletes makes the answer red.
	Deletes bool
	Do      func()
}

// Ask puts a question over the window. The one before it goes away.
func (s *Surface) Ask(q Ask) {
	s.Post(func() {
		s.put(idTop, idAsk, func() ui.Element { return s.question(q) })
		// A screen reader says this as soon as the question opens.
		if w, there := s.tree.Lookup(idAsk); there {
			w.Accessibility = &ui.AccessibilityOptions{Description: q.Body}
		}
		// Opened once it is in the tree and not born open: this is what moves the
		// keyboard into it, to the answer that changes nothing.
		if err := s.tree.OpenOverlay(idAsk); err != nil {
			s.Failed(err)
		}
	})
}

// Asked says that a question stands over the window and waits for its answer.
func (s *Surface) Asked() bool {
	_, there := s.tree.Lookup(idAsk)
	return there
}

// answered takes the question away. It is closed first, which gives the keyboard back
// to the control that asked.
func (s *Surface) answered() {
	s.Post(func() {
		if err := errors.Join(s.tree.CloseOverlay(idAsk), s.tree.RemoveTree(idAsk)); err != nil {
			s.Failed(err)
		}
	})
}

// reply is what a person says to one question. A quick hand presses twice before
// the question is gone, and only the first press counts.
type reply struct {
	s     *Surface
	given bool
}

func (r *reply) give(do func()) {
	if r.given {
		return
	}
	r.given = true
	r.s.answered()
	do()
}

func (s *Surface) question(q Ask) ui.Element {
	rank := Main
	if q.Deletes {
		rank = Deletes
	}
	says := reply{s: s}
	leave := func() { says.give(func() { /* everything stays as it is */ }) }
	no := bareButton(Press{Word: q.No, Do: leave}).ID(idAsk + "-no")
	yes := bareButton(Press{Word: q.Yes, Rank: rank, Do: func() { says.give(q.Do) }}).ID(idAsk + "-yes")
	// The library has a place for the sentence too. Its lines stay as high as they are when
	// the letters grow, and run into each other at 150%.
	in := append([]ui.Element{hint(q.Body).Fluid()}, bare(q.About)...)
	in = append(in, ui.FlexRow(no, yes).Gap(float64(GapS)).Justify(ui.JustifyEnd).Fluid())
	// A press beside it answers nothing, so nobody deletes or stops by a slip.
	return ui.NewDialog(ui.DialogProps{Title: q.Title, HideClose: true,
		Options: ui.DialogOptions{StayOpen: true},
		OnOpenChange: func(open bool) {
			if !open {
				leave()
			}
		}}, in...).ID(idAsk)
}
