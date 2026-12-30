package kit

import (
	"math"
	"slices"
	"strings"
	"time"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	wording "github.com/donislawdev/TestingFilesGenerator/internal/front/words"
)

// ---- tooltips: the one place that says how they look and when they open

var tipDelay, helpDelay = 600 * time.Millisecond, 120 * time.Millisecond

func withTip(side ui.HoverCardSide, e ui.Element, says, keys string) ui.Element {
	if says == "" {
		return e
	}
	if keys != "" {
		says = strings.TrimSuffix(says, ".") + " (" + keys + ")"
	}
	return e.WithTooltip(says).WithTooltipOptions(ui.TooltipOptions{Side: side, SideOffset: tipAway, CollisionPadding: edgeS, MaxWidth: roomForTip(says), OpenDelay: &tipDelay})
}

// roomForTip is how wide the tooltip of a sentence is. The library makes the
// lines of a tooltip even and leaves its box as wide as it may be, which is an
// empty strip beside them, so the box is told about how long the lines will come
// out.
func roomForTip(says string) float64 {
	const side = 24
	long := 0.0
	for _, letter := range says {
		if letter < 0x2E80 {
			long += 5.9
		} else {
			long += 12
		}
	}
	lines := math.Ceil(long / (widthTip - side))
	if lines < 2 {
		return widthTip
	}
	return min(widthTip, side+long/lines*1.1)
}

// question is the question mark beside a name. It holds the whole explanation,
// opens under the mouse and when the keyboard reaches it, and Escape closes it.
func question(name, says string) ui.Element {
	says = plain(says)
	side := math.Round(down(sizeHelp))
	e := ui.NewButton(wording.HelpWith(name), ui.ButtonProps{Variant: ui.Ghost}).Size(side, side).NoShrink().
		WithTooltip(says).
		WithTooltipOptions(ui.TooltipOptions{Side: ui.HoverRight, SideOffset: tipAway, CollisionPadding: edgeS, MaxWidth: roomForTip(says), OpenDelay: &helpDelay})
	e.Widget.PaintControl = func(r *ui.Renderer, w *ui.Widget, s ui.ControlState) bool {
		c := th.atRest()
		if s.Hovered || s.Focused || th.strong {
			c = th.accent
		}
		icon(r, inside(w.Bounds, down(sizeIconSmall)), "help", c)
		if s.Focused {
			r.Border(w.Bounds, w.Bounds.H/2, th.ring(), th.accent)
		}
		return true
	}
	return e
}

// Question is the question mark on its own, beside something that is no field.
func Question(name, says string) Element { return Element{question(name, says)} }

// plain takes the marks of the command line out of a sentence of the registers.
func plain(s string) string { return strings.ReplaceAll(s, "`", "") }

// ---- buttons

// Rank is how much a button matters on its screen.
type Rank int

const (
	// Usual actions have a line around them.
	Usually Rank = iota
	// Main is the one thing a screen is for. There is at most one.
	Main
	// Inline is an action in a line of text or under a field. It has its line around
	// it too: coloured words alone were not taken for something to press.
	Inline
	// Deletes is the button that takes something away for good.
	Deletes
)

func (k Rank) variant() ui.Variant {
	switch k {
	case Main:
		return ui.Default
	case Deletes:
		return ui.Destructive
	case Usually, Inline:
	}
	return ui.Outline
}

// Press is a button as data.
type Press struct {
	Word string
	Rank Rank
	// Icon is the picture before the word, for what has a picture everybody knows. A
	// choice, a question and a way to one place have none, or the ones that have it
	// would stop to be seen.
	Icon string
	// Tip says what it does in a sentence, and Keys which keys do the same.
	Tip, Keys string
	Do        func()
	// Name is for a button that stays the same one while the word on it or what
	// stands beside it changes, so the keyboard stays on it.
	Name string
}

// Button is a button with a word on it.
func Button(p Press) Element { return Element{withTip(ui.HoverTop, bareButton(p), p.Tip, p.Keys)} }

// finger is the button that is held down now and since when, and what waits until it is
// let go.
var finger = struct {
	on    *ui.Widget
	since time.Time
	waits map[*Slot]bool
}{waits: map[*Slot]bool{}}

// longPress is how long a part of the window waits for a finger, counted from the press.
// A system can take a press away and tell nobody, and then no finger ever goes up. The
// price is a button that somebody really holds longer than this, in a part that is to
// change meanwhile: it is built again under the finger, and letting go does nothing.
const longPress = 10 * time.Second

// pressed is what every button of the window is made of. The toolkit does what a button
// is for when the finger goes up over the very widget it went down on, so a part of the
// window stays as it is while a button in it is held, see [Slot.now].
func pressed(word string, look ui.Variant, do func()) ui.Element {
	e := ui.NewButton(word, ui.ButtonProps{Variant: look, OnClick: do}).NoShrink()
	e.Widget.OnPointer = func(p ui.PointerEvent) bool {
		switch p.Phase {
		case ui.PointerPress:
			finger.on, finger.since = e.Widget, time.Now()
		case ui.PointerRelease, ui.PointerCancel:
			fingerUp()
		case ui.PointerMove:
		}
		return false
	}
	return e
}

// fingerUp lets the parts of the window that waited be built again.
func fingerUp() {
	finger.on = nil
	for part := range finger.waits {
		part.Fill()
	}
	clear(finger.waits)
}

func bareButton(p Press) ui.Element {
	e := pressed(p.Word, p.Rank.variant(), p.Do)
	if p.Name != "" {
		e = e.ID(p.Name)
	}
	if p.Rank == Inline {
		return withIcon(e, p.Icon, sizeIconSmall).Height(ui.Px(math.Round(down(sizeSmall))))
	}
	return withIcon(e, p.Icon, sizeIcon).Height(ui.Px(size.control))
}

// The library leaves this much for the picture before a word, and this much between them.
const (
	iconInButton = 16
	iconRoom     = iconInButton + 8
)

// withIcon draws one of our icons before the word of a button. The library has thin ones
// alone and makes room for no other, so it is given one of its own that nobody sees, and
// ours stands in its place.
func withIcon(e ui.Element, name string, side float64) ui.Element {
	if name == "" {
		return e
	}
	e.Widget.Icons = ui.IconSlots{Leading: lucide.Square, Options: ui.IconOptions{Color: ink{}}}
	e.Widget.PaintControl = func(r *ui.Renderer, w *ui.Widget, s ui.ControlState) bool {
		if !face.PaintControl(r, w, s) {
			return false
		}
		at, _ := insideButton(r, w)
		icon(r, inside(at, side), name, wordInk(w, s))
		return true
	}
	return e
}

// insideButton is where the library puts the picture and the word of a button.
func insideButton(r *ui.Renderer, w *ui.Widget) (picture, word ui.Rect) {
	b := w.Bounds
	if !w.Icons.Leading.Valid() {
		return ui.Rect{}, b
	}
	wide, _ := r.Measure(w.Text, textBody, weightLabel)
	wide = min(wide, b.W-2*float64(GapS)-iconRoom)
	x := b.X + (b.W-wide-iconRoom)/2
	return ui.Rect{X: x, Y: b.Y, W: iconInButton, H: b.H}, ui.Rect{X: x + iconRoom, Y: b.Y, W: wide, H: b.H}
}

// wordInk is the colour the word of a button is written in.
func wordInk(w *ui.Widget, s ui.ControlState) ink {
	switch {
	case isMain(w) && s.Disabled:
		return th.faint
	case isMain(w):
		_, word := th.button()
		return word
	case w.Variant == ui.Destructive:
		return th.window
	}
	return th.ink
}

// PictureButton is a button that is a picture alone, for a place with no room for
// its words. The words stay for a screen reader.
func PictureButton(picture string, p Press) Element {
	e := pressed(p.Word, ui.Ghost, p.Do).Size(size.control, size.control)
	e.Widget.PaintControl = func(r *ui.Renderer, w *ui.Widget, s ui.ControlState) bool {
		c := th.soft
		if s.Hovered || s.Pressed || s.Focused {
			r.Fill(w.Bounds, th.control, th.raised)
			c = th.ink
		}
		if s.Disabled {
			c = mix(th.card, th.faint, 0.5)
		}
		icon(r, inside(w.Bounds, down(sizeIcon)), picture, c)
		if s.Focused {
			r.Border(w.Bounds, th.control, th.ring(), th.accent)
		}
		return true
	}
	return Element{withTip(ui.HoverTop, e, p.Tip, p.Keys)}
}

// Path is a folder or a file in a sentence. A long one is cut before its last name,
// which is the one a person knows it by, and its tooltip holds the whole of it.
func Path(says, whole string) Element {
	last := strings.LastIndexFunc(says, func(r rune) bool { return r == '/' || r == '\\' })
	if last < 0 || len(says)-last > longName {
		return Element{withTip(ui.HoverTop, hint(says).Truncate(), whole, "")}
	}
	return Element{withTip(ui.HoverTop, row(0, hint(says[:last]).Truncate(), hint(says[last:]).NoShrink()), whole, "")}
}

// longName is a last name that would leave no room for anything before it.
const longName = 40

// ---- choices

// Option is one of a few things to choose from.
type Option struct{ Value, Label string }

// Filters narrow a list down: one of them is on.
func Filters(chosen string, options []Option, pick func(string)) Element {
	return Element{group(chosen, options, true, pick).Wrap().NoShrink()}
}

// Pick is a list to choose one from, in the heading of a screen. Nothing stands
// beside it that says what it is, so it has a name for a screen reader.
func Pick(name, chosen string, options []Option, pick func(string)) Element {
	wide := size.pick
	if th.mono {
		wide *= 1.25
	}
	return Element{choice(chosen, options, pick).AccessibleName(name).Width(ui.Px(wide))}
}

// marked and unmarked put a sign before a value and take it off again. Nothing is
// a value like any other here, such as "every kind", and the library takes no
// empty one.
func marked(value string) string { return "=" + value }

func unmarked(value string) string { return strings.TrimPrefix(value, "=") }

func choice(chosen string, options []Option, pick func(string)) ui.Element {
	in := make([]ui.SelectOption, len(options))
	for i, o := range options {
		in[i] = ui.SelectOption{Value: marked(o.Value), Label: o.Label}
	}
	return ui.NewSelect(ui.SelectProps{Value: marked(chosen), Options: in, OnChange: func(v string) { pick(unmarked(v)) }})
}

// group is a row of values with one of them on. The library turns the one that is on
// off when it is pressed, and then none of them would be, so it is turned on again. It
// is picked as well: a value nobody chose yet is the person's own from then on.
//
// A value that is none of the options leaves all of them off, until one is picked.
func group(chosen string, options []Option, apart bool, pick func(string)) ui.Element {
	var row ui.Element
	row = ui.NewToggleGroup(ui.ToggleGroupProps{Options: turns(options), Values: turnedOn(options, chosen), Spaced: apart, Variant: ui.Outline, OnChange: func(on []string) {
		if len(on) == 0 {
			turnOn(row, marked(chosen))
		} else {
			chosen = unmarked(on[0])
		}
		pick(chosen)
	}})
	return row
}

// several is a row of values with any number of them on, but never none: the last one that
// is on stays on when it is pressed.
func several(on []string, options []Option, pick func([]string)) ui.Element {
	var row ui.Element
	row = ui.NewToggleGroup(ui.ToggleGroupProps{Options: turns(options), Values: turnedOn(options, on...), Multiple: true, Spaced: true, Variant: ui.Outline, OnChange: func(now []string) {
		if len(now) == 0 {
			turnOn(row, marked(on[0]))
			return
		}
		on = make([]string, len(now))
		for i, one := range now {
			on[i] = unmarked(one)
		}
		pick(on)
	}})
	return row
}

func turns(options []Option) []ui.Choice {
	out := make([]ui.Choice, len(options))
	for i, o := range options {
		out[i] = ui.Choice{Value: marked(o.Value), Text: o.Label}
	}
	return out
}

// turnedOn is those of the values that are options. The library takes no others.
func turnedOn(options []Option, values ...string) []string {
	var out []string
	for _, o := range options {
		if slices.Contains(values, o.Value) {
			out = append(out, marked(o.Value))
		}
	}
	return out
}

// turnOn leaves one value of a row on.
func turnOn(row ui.Element, value string) {
	for _, one := range row.Children {
		one.Widget.Checked = one.Widget.Choice == value
	}
}
