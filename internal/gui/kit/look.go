package kit

import (
	"slices"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	wording "github.com/donislawdev/TestingFilesGenerator/internal/front/words"
)

// LookTile is a look of the window a person can choose, with a small picture of it. More
// than one theme in it is a choice between them that the computer makes.
type LookTile struct {
	ID, Name string
	Themes   []*Theme
	Chosen   bool
}

// looksInRow is how many tiles stand beside each other, whatever the window is. They share
// its width.
const looksInRow = 4

// Looks are the tiles, a few in a row.
func Looks(tiles []LookTile, pick func(id string)) Element {
	var rows []ui.Element
	for some := range slices.Chunk(tiles, looksInRow) {
		in := make([]ui.Element, 0, looksInRow)
		for _, one := range some {
			in = append(in, one.element(pick).Grow(1).Basis(ui.Px(0)))
		}
		for range looksInRow - len(some) {
			in = append(in, ui.FlexRow().Grow(1).Basis(ui.Px(0)))
		}
		rows = append(rows, row(GapM, in...).Fluid().NoShrink())
	}
	return Element{col(GapM, rows...).Fluid().NoShrink()}
}

func (t LookTile) element(pick func(id string)) ui.Element {
	e := pressed(t.Name, ui.Ghost, func() { pick(t.ID) }).ID("look-" + t.ID).Height(ui.Px(size.look))
	e.Widget.PaintControl = func(r *ui.Renderer, w *ui.Widget, s ui.ControlState) bool {
		t.draw(r, w.Bounds, s)
		return true
	}
	if t.Chosen {
		// The tick is a picture, which nobody hears.
		e.Widget.Accessibility = &ui.AccessibilityOptions{Description: wording.ChosenNow}
	}
	return e
}

func (t LookTile) draw(r *ui.Renderer, b ui.Rect, s ui.ControlState) {
	fill, edge := th.outlined()
	thick := 1.0
	switch {
	case t.Chosen:
		fill, edge, thick = th.accentWash, th.accent, 2
	case s.Hovered:
		fill = th.raised
	}
	r.Fill(b, th.control, fill)
	r.Border(b, th.control, thick, edge)
	if s.Focused {
		r.Border(b, th.control, th.ring(), th.accent)
	}
	foot := down(lookName)
	in := ui.Rect{X: b.X + edgeLook, Y: b.Y + edgeLook, W: b.W - 2*edgeLook, H: b.H - foot - edgeLook}
	each := (in.W - float64(GapXS)*float64(len(t.Themes)-1)) / float64(len(t.Themes))
	for i, one := range t.Themes {
		one.picture(r, ui.Rect{X: in.X + float64(i)*(each+float64(GapXS)), Y: in.Y, W: each, H: in.H})
	}
	tick := ui.Rect{X: b.X + b.W - edgeLook - sizeIcon, Y: b.Y + b.H - foot/2 - sizeIcon/2, W: sizeIcon, H: sizeIcon}
	write(r, b.X+edgeLook, b.Y+b.H-foot/2-down(9), tick.X-b.X-edgeLook-float64(GapXS), t.Name, words{textBody, weightLabel, th.ink})
	if t.Chosen {
		icon(r, tick, "check", th.accent)
	}
}

// The picture of a window in a theme: its rail with three marks, and a card with two lines
// of text and a button. These are the lengths of a drawing, and nothing else has them.
const (
	pictureRail   = 16
	pictureMark   = 6
	pictureMarkY  = 9
	pictureMarks  = 11
	pictureCard   = 8
	pictureInCard = 7
	pictureLine   = 4
	pictureLines  = 9
	pictureButton = 26
)

func (t *Theme) picture(r *ui.Renderer, b ui.Rect) {
	round := min(6, t.corner)
	r.Fill(b, round, t.window)
	r.Fill(ui.Rect{X: b.X, Y: b.Y, W: pictureRail, H: b.H}, round, t.side)
	for i, c := range []ink{t.accent, t.faint, t.faint} {
		r.Fill(ui.Rect{X: b.X + (pictureRail-pictureMark)/2, Y: b.Y + pictureMarkY + float64(i)*pictureMarks, W: pictureMark, H: pictureMark}, min(2, round), c)
	}
	in := ui.Rect{X: b.X + pictureRail + pictureCard, Y: b.Y + pictureCard, W: b.W - pictureRail - 2*pictureCard, H: b.H - 2*pictureCard}
	r.Fill(in, round, t.card)
	r.Border(in, round, 1, t.edge())
	text := ui.Rect{X: in.X + pictureInCard, Y: in.Y + pictureInCard, W: in.W * 0.5, H: pictureLine}
	r.Fill(text, min(2, round), t.ink)
	text.Y, text.W, text.H = text.Y+pictureLines, in.W*0.7, pictureLine-1
	r.Fill(text, min(2, round), t.soft)
	fill, _ := t.button()
	r.Fill(ui.Rect{X: in.X + in.W - pictureInCard - pictureButton, Y: in.Y + in.H - pictureInCard - pictureLines, W: pictureButton, H: pictureLines}, min(3, round), fill)
	r.Border(b, round, 1, t.edge())
}
