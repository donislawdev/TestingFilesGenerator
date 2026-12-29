package kit

import (
	"slices"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
)

// Form draws the cards of a form and keeps them as they are said to be.
//
// Show takes the whole form after every change and puts in only what differs, so
// a person who types keeps the cursor, the open groups and the place in the
// scroll. No screen has to know which box a change reaches.
type Form struct {
	on    *Surface
	cards sheet
	slots map[string]*Slot
	// held is what each control on the screen holds, by its address.
	held map[string]string
	// open are the groups a person opened.
	open   map[string]bool
	change func(at, value string)
	press  func(at string)
}

// NewForm is a form that hands back a new value through change, and the address
// of a button that adds or takes away a row through press.
func NewForm(on *Surface, change func(at, value string), press func(at string)) *Form {
	return &Form{on: on, slots: map[string]*Slot{}, held: map[string]string{}, open: map[string]bool{}, change: change, press: press}
}

// ControlOf is the name of the control of an address, for Go.
func ControlOf(at string) string { return "at-" + at }

// Element is the form in the tree. The cards stand under one another, and beside
// each other where there is room.
func (f *Form) Element(cards []page.Card) Element {
	f.cards = cards
	f.held, f.slots = map[string]string{}, map[string]*Slot{}
	out := make([]Element, len(cards))
	for i := range cards {
		out[i] = f.slot("card-"+cards[i].ID, func() Element { return f.card(cards[i].ID) }).Element()
	}
	if f.on.room == Large && len(out) > 1 {
		return twice(out)
	}
	return Column(GapL, out...).Wide()
}

// twice puts the first card beside the others.
func twice(cards []Element) Element {
	return Element{row(GapL, cards[0].Share().e, Column(GapL, cards[1:]...).Share().e).Align(ui.AlignStart).Fluid().NoShrink()}
}

func (f *Form) slot(name string, build func() Element) *Slot {
	s := f.on.Slot(build)
	f.slots[name] = s
	return s
}

// sheet is a form as it was last said to be.
type sheet []page.Card

func (s sheet) card(id string) page.Card {
	return s[slices.IndexFunc(s, func(c page.Card) bool { return c.ID == id })]
}

func (s sheet) field(at string) page.Field {
	for _, c := range s {
		if p, there := c.Field(at); there {
			return p
		}
	}
	return page.Field{}
}

// Show puts the form in another state. It says whether it could: a form with
// other cards has to be built again by its screen.
func (f *Form) Show(cards []page.Card) bool {
	if !slices.EqualFunc(f.cards, cards, func(a, b page.Card) bool { return a.ID == b.ID && a.Title == b.Title }) {
		return false
	}
	before := f.cards
	f.cards = cards
	for i, c := range cards {
		if f.sameShape(before[i], c) {
			f.showFields(before[i], c)
			continue
		}
		f.slots["card-"+c.ID].Fill()
	}
	return true
}

// sameShape says that the two show the same boxes, whatever is in them.
func (f *Form) sameShape(a, b page.Card) bool {
	return a.Says == b.Says && a.More == b.More && slices.EqualFunc(a.Groups, b.Groups, func(a, b page.Group) bool {
		opens := b.Title != "" && b.HoldsWrong() && !f.isOpen(a)
		return !opens && a.ID == b.ID && a.Title == b.Title && a.Note == b.Note && a.Hidden == b.Hidden && a.InRow == b.InRow &&
			slices.EqualFunc(a.Fields, b.Fields, sameBox)
	})
}

func sameBox(a, b page.Field) bool {
	return a.At == b.At && a.Name == b.Name && a.Help == b.Help && a.Kind == b.Kind && a.Empty == b.Empty && slices.Equal(a.Options, b.Options)
}

// showFields puts in what the fields of a card hold now. A closed group has no
// boxes on the screen, so it has no slots either.
func (f *Form) showFields(before, now page.Card) {
	for g := range now.Groups {
		for i, p := range now.Groups[g].Fields {
			f.showField(before.Groups[g].Fields[i], p)
		}
	}
}

func (f *Form) showField(before, now page.Field) {
	control, on := f.slots[now.At]
	if !on {
		return
	}
	if now.Value != f.held[now.At] || before.Beside != now.Beside && now.Kind != page.Number && now.Kind != page.Text {
		control.Fill()
	}
	if before.Beside != now.Beside {
		f.slots[besideOf(now.At)].Fill()
	}
	if before.Problem != now.Problem || !slices.Equal(before.Fixes, now.Fixes) {
		f.slots[now.At+"-problem"].Fill()
		f.mark(now.At, now.Problem != "")
	}
}

// mark gives a control the edge of a wrong value, or takes it off, without
// building the control again under the cursor.
func (f *Form) mark(at string, wrong bool) {
	f.on.Post(func() {
		if w, there := f.on.tree.Lookup(ControlOf(at)); there {
			w.Invalid = wrong
		}
	})
}

// ---- a card

func (f *Form) card(id string) Element {
	c := f.cards.card(id)
	parts := []ui.Element{titled(c.Title)}
	if c.Says != "" {
		parts = append(parts, hint(c.Says))
	}
	// A row that goes moves the ones under it up, while their buttons name the old
	// places until the card is built again. So one press counts for all of them.
	dropped := false
	drop := func(at string) {
		if !dropped {
			dropped = true
			f.press(at)
		}
	}
	var folds []ui.Element
	names := true
	for _, g := range c.Groups {
		switch {
		case g.InRow:
			parts = append(parts, f.inRow(g, names, drop))
			names = false
		case g.Title == "":
			parts = append(parts, f.fields(g)...)
		default:
			folds = append(folds, f.fold(c.ID, g))
		}
	}
	if c.More != "" {
		at := c.MoreAt
		parts = append(parts, row(0, bareButton(Press{Word: c.More, Do: func() { f.press(at) }})))
	}
	if len(folds) > 0 {
		parts = append(parts, col(0, folds...).Fluid().NoShrink())
	}
	return Element{card(parts...)}
}

func (f *Form) fields(g page.Group) []ui.Element {
	out := make([]ui.Element, 0, len(g.Fields)+1)
	for _, p := range g.Fields {
		out = append(out, f.setting(p))
	}
	if g.Hidden != "" {
		out = append(out, row(GapS, glyph("info", sizeIconSmall, func(t *Theme) ink { return t.faint }), caption(g.Hidden).Grow(1)).Fluid().NoShrink())
	}
	return out
}

// ---- a group that opens

func (f *Form) isOpen(g page.Group) bool { return f.open[g.ID] || g.HoldsWrong() }

func (f *Form) fold(card string, g page.Group) ui.Element {
	open := f.isOpen(g)
	head := foldHead(g.Title, g.Note, open, func() {
		f.open[g.ID] = !open
		f.slots["card-"+card].Fill()
	}).ID("group-" + g.ID)
	if !open {
		return col(0, head).Fluid().NoShrink()
	}
	inside := col(GapM, f.fields(g)...).Padding(edgeS, 0, edgeL, 0).Fluid().NoShrink()
	return col(0, head, inside).Fluid().NoShrink()
}

// foldHead is the line of a group: its name, what is inside, and an arrow. What
// is inside is built when it is opened.
func foldHead(title, note string, open bool, press func()) ui.Element {
	head := ui.NewButton(title, ui.ButtonProps{Variant: ui.Ghost, OnClick: press}).Height(ui.Px(size.fold)).Fluid().NoShrink()
	head.Widget.PaintControl = func(r *ui.Renderer, w *ui.Widget, s ui.ControlState) bool {
		paintFold(r, w.Bounds, s, fold{title, note, open})
		return true
	}
	return head
}

type fold struct {
	title, note string
	open        bool
}

func paintFold(r *ui.Renderer, b ui.Rect, s ui.ControlState, f fold) {
	r.Fill(ui.Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, th.edge())
	in := ui.Rect{X: b.X, Y: b.Y + foldInset, W: b.W, H: b.H - 2*foldInset + 1}
	if s.Hovered || s.Focused {
		r.Fill(in, th.control, th.raised)
	}
	if s.Focused {
		r.Border(in, th.control, th.ring(), th.accent)
	}
	mid := b.Y + b.H/2
	at := b.X + foldArrowAt
	arrow := [][2]float64{{at - foldArrow/2, mid - foldArrow}, {at + foldArrow/2, mid}, {at - foldArrow/2, mid + foldArrow}}
	if f.open {
		arrow = [][2]float64{{at - foldArrow, mid - foldArrow/2}, {at, mid + foldArrow/2}, {at + foldArrow, mid - foldArrow/2}}
	}
	r.Stroke(arrow, lineArrow, th.soft)
	write(r, b.X+foldText, mid-down(9), b.W-foldText-edgeS, f.title, words{textBody, weightStrong, th.ink})
	w, _ := r.Measure(f.title, textBody, weightStrong)
	// What is inside stands in one column, so the names can be read from top to
	// bottom.
	from := max(size.label+foldText, foldText+w+float64(GapL))
	write(r, b.X+from, mid-down(8), b.W-from-edgeS, f.note, words{textCaption, weightText, th.soft})
}

// ---- a field

// setting is one line of a form: the name and its help in the column of names,
// the control beside it, and under it what is wrong.
func (f *Form) setting(p page.Field) ui.Element {
	name := []ui.Element{ui.Text(p.Name).FontSize(textBody).Weight(weightLabel)}
	if p.Help != "" {
		name = append(name, question(p.Name, p.Help))
	}
	if f.on.room == Tight {
		// The name stands over the control, so both have the whole width.
		return col(GapXS, row(gapHelp, name...), row(GapM, f.controlAndBeside(p)...).Fluid(), f.problem(p, 0)).Fluid().NoShrink()
	}
	line := row(GapM, row(gapHelp, name...).Width(ui.Px(size.label)).NoShrink(),
		row(GapM, f.controlAndBeside(p)...).MaxWidth(ui.Px(size.field)).Grow(1)).Fluid().NoShrink()
	return col(0, line, f.problem(p, size.label+float64(GapM))).Fluid().NoShrink()
}

func (f *Form) controlAndBeside(p page.Field) []ui.Element {
	control := f.slot(p.At, func() Element { return f.control(p.At) }).Element().e
	beside := f.slot(besideOf(p.At), func() Element { return Caption(f.cards.field(p.At).Beside) })
	if p.Kind == page.Number {
		return []ui.Element{control.Width(ui.Px(size.number)).NoShrink(), beside.Element().e.Grow(1)}
	}
	if p.Beside == "" {
		return []ui.Element{control.Grow(1)}
	}
	return []ui.Element{control.Grow(1), beside.Narrow().e}
}

// inRow is a row of a small table, with a button that takes the row away. The
// names stand once, over the first row.
func (f *Form) inRow(g page.Group, names bool, drop func(at string)) ui.Element {
	var cells, problems []ui.Element
	for _, p := range g.Fields {
		cell := f.slot(p.At, func() Element { return f.control(p.At) }).Element().e
		if names {
			cell = col(GapXS, caption(p.Name), cell)
		}
		f.slot(besideOf(p.At), func() Element { return Caption(f.cards.field(p.At).Beside) })
		cells = append(cells, cell.Grow(1).Basis(ui.Px(0)))
		problems = append(problems, f.problem(p, 0))
	}
	if g.Drop != "" {
		cells = append(cells, PictureButton("close", Press{Word: g.Note, Tip: g.Note, Do: func() { drop(g.Drop) }}).e)
	}
	return col(0, append([]ui.Element{row(GapS, cells...).Align(ui.AlignEnd).Fluid().NoShrink()}, problems...)...).Fluid().NoShrink()
}

// problem stands under the field it is about: what is wrong, and one press for
// each way to put it right. It takes no room while there is nothing wrong.
func (f *Form) problem(p page.Field, under float64) ui.Element {
	return f.slot(p.At+"-problem", func() Element { return f.wrong(f.cards.field(p.At), under) }).Element().e
}

func (f *Form) wrong(p page.Field, under float64) Element {
	if p.Problem == "" {
		return Element{col(0)}
	}
	says := []ui.Element{ui.Text(p.Problem).FontSize(textCaption).Color(th.bad).Fluid()}
	for _, x := range p.Fixes {
		says = append(says, bareButton(Press{Word: x.Label, Rank: InText, Do: func() { f.change(p.At, x.Value) }}))
	}
	return Element{row(0, ui.FlexRow().Width(ui.Px(under)).NoShrink(), glyph("warning", sizeIconSmall, Bad.ink),
		col(GapXS, says...).Align(ui.AlignStart).Grow(1).Basis(ui.Px(0)).Margin(0, 0, 0, edgeS)).Align(ui.AlignStart).Padding(edgeS-2, 0, 0, 0).Fluid()}
}

// ---- controls: one for each kind of field, and a new kind is a new row here

var controls = map[page.Kind]func(f *Form, p page.Field) ui.Element{
	page.Text:   (*Form).typed,
	page.Number: (*Form).typed,
	page.Choice: func(f *Form, p page.Field) ui.Element {
		return choice(p.Value, options(p), func(v string) { f.put(p.At, v) }).Fluid()
	},
	page.Few: func(f *Form, p page.Field) ui.Element {
		return group(p.Value, options(p), false, func(v string) { f.put(p.At, v) })
	},
	page.Switch: func(f *Form, p page.Field) ui.Element {
		return ui.NewSwitch(ui.SwitchProps{Checked: p.Value == "true", OnChange: func(on bool) {
			if on {
				f.put(p.At, "true")
				return
			}
			f.put(p.At, "false")
		}})
	},
}

// HasControl says whether a kind of field can be shown.
func HasControl(k page.Kind) bool { return controls[k] != nil }

func (f *Form) control(at string) Element {
	p := f.cards.field(at)
	f.held[at] = p.Value
	e := controls[p.Kind](f, p).ID(ControlOf(at)).AccessibleName(p.Name).Invalid(p.Problem != "")
	// A slot gives a name of its own to what stands in it, and the control has to
	// keep the one it is looked for by.
	if p.Kind == page.Few || p.Kind == page.Switch {
		return Element{row(0, e)}
	}
	return Element{col(0, e).Fluid()}
}

func (f *Form) typed(p page.Field) ui.Element {
	return ui.NewInput(ui.InputProps{Value: p.Value, Placeholder: p.Empty, OnChange: func(v string) { f.put(p.At, v) }}).Fluid()
}

func options(p page.Field) []Option {
	out := make([]Option, len(p.Options))
	for i, o := range p.Options {
		out[i] = Option(o)
	}
	return out
}

// put hands a new value back. The control holds it already.
func (f *Form) put(at, value string) {
	f.held[at] = value
	f.change(at, value)
}

// besideOf is the slot of what is said beside a box.
func besideOf(at string) string { return at + "-beside" }
