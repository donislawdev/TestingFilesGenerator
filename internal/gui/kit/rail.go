package kit

import (
	"bytes"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
)

// Place is one mark of the rail: a screen, or a page that opens in the browser.
type Place struct {
	Icon, Name string
	Tip, Keys  string
	// Red is the heart: the one mark with a colour of its own.
	Red bool
	// Away says that it is a page in the browser. These give way when the window is too
	// low for the whole rail.
	Away bool
	Go   func()
}

// Rail is the strip on the left. It holds a few places for good, so a wide column
// of words would mostly be an empty one.
type Rail struct {
	Logo         *ui.Bitmap
	Upper, Lower []Place
	// Here is the place the person is at, and Busy is where something runs and
	// how far it is, from 0 to 1. Both are asked while the rail is painted.
	Here func() string
	Busy func() (place string, part float64)
}

// Frame is the whole window: the rail, and a screen beside it.
func Frame(rail Rail, screen Element) Element {
	side := col(0,
		row(0, ui.FlexRow().Grow(1), paint(sizeLogo, sizeLogo, func(r *ui.Renderer, b ui.Rect) {
			if rail.Logo != nil {
				_ = r.DrawBitmap(b, rail.Logo, ui.ImageContain, 0)
			}
		}), ui.FlexRow().Grow(1)).Fluid().Padding(0, 0, edgeS+2, 0),
		rail.marks(rail.Upper), ui.FlexRow().Grow(1), rail.marks(rail.Lower),
	).Width(ui.Px(size.nav)).NoShrink().Padding(edgeS+4, edgeS, edgeS, edgeS).Background(ui.Solid(ui.ColorSidebar))
	return Element{ui.FlexRow(side, screen.e.Grow(1).Background(ui.Solid(ui.ColorBackground))).Align(ui.AlignStretch)}
}

func (l Rail) marks(places []Place) ui.Element {
	out := make([]ui.Element, len(places))
	for i, p := range places {
		out[i] = l.mark(p)
	}
	return col(0, out...).Fluid().NoShrink()
}

func (l Rail) mark(p Place) ui.Element {
	e := pressed(p.Name, ui.Ghost, p.Go).ID("place-" + p.Name).Height(ui.Px(size.place)).Fluid()
	e.Widget.PaintControl = func(r *ui.Renderer, w *ui.Widget, s ui.ControlState) bool {
		state := railState{here: l.Here() == p.Name}
		if at, part := l.Busy(); at == p.Name {
			state.part = part
		}
		p.draw(r, w.Bounds, s, state)
		return true
	}
	return withTip(ui.HoverRight, e, p.Tip, p.Keys)
}

type railState struct {
	here bool
	part float64
}

// draw is a picture over a word, with a thin bar under it while something runs
// there.
func (p Place) draw(r *ui.Renderer, b ui.Rect, s ui.ControlState, state railState) {
	in, word, picture := ui.Rect{X: b.X, Y: b.Y + 2, W: b.W, H: b.H - 4}, th.soft, th.faint
	switch {
	case state.here:
		r.Fill(in, th.control, th.accentWash)
		word, picture = th.ink, th.accent
		if th.strong {
			r.Border(in, th.control, 2, th.accent)
		}
	case s.Hovered || s.Focused:
		r.Fill(in, th.control, th.raised)
		word = th.ink
	}
	if s.Focused {
		r.Border(in, th.control, th.ring(), th.accent)
	}
	if p.Red {
		picture = th.kinds[catalog.Media]
	}
	icon(r, ui.Rect{X: b.X + (b.W-sizeIconRail)/2, Y: b.Y + mid(9, sizeIconRail), W: sizeIconRail, H: sizeIconRail}, p.Icon, picture)
	name := fit(r, p.Name, textRail, weightLabel+50, b.W-4)
	r.Text(ui.Rect{X: b.X, Y: b.Y + down(34), W: b.W, H: down(16)}, name, textRail, weightLabel+50, word, true)
	if state.part > 0 {
		track := ui.Rect{X: b.X + 12, Y: b.Y + b.H - 6, W: b.W - 24, H: 3}
		r.Fill(track, 1.5, mix(th.side, th.accent, 0.3))
		track.W *= state.part
		r.Fill(track, 1.5, th.accent)
	}
}

// Logo makes a picture of the program out of the bytes of a PNG.
func Logo(png []byte) *ui.Bitmap {
	pic, err := ui.DecodeBitmap(bytes.NewReader(png))
	if err != nil {
		return nil
	}
	return pic
}
