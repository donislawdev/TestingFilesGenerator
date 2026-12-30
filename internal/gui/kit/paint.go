package kit

import (
	"embed"
	"image/color"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/legal"
)

type ink = color.NRGBA

// mix is a colour on the way from one to another.
func mix(a, b ink, part float64) ink {
	one := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*part)) }
	return ink{R: one(a.R, b.R), G: one(a.G, b.G), B: one(a.B, b.B), A: 255}
}

func paint(w, h float64, draw func(r *ui.Renderer, b ui.Rect)) ui.Element {
	return ui.NewCustom(draw).Size(w, h).NoShrink()
}

// inside is a square in the middle of a place.
func inside(b ui.Rect, side float64) ui.Rect {
	return ui.Rect{X: b.X + (b.W-side)/2, Y: b.Y + (b.H-side)/2, W: side, H: side}
}

// ---- pictures: one filled set, in the colour the place asks for

//go:embed icons/*.svg icons/formats/*.svg
var iconFiles embed.FS

// packagePath is this package as the licence registry names it.
const packagePath = "github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"

// The icons were drawn by others, so a binary that holds them says so when it is
// asked what it carries.
func init() {
	legal.Carrying(packagePath)
}

var (
	pathOf = regexp.MustCompile(`<path[^>]*? d="([^"]+)"[^>]*>`)
	boxOf  = regexp.MustCompile(`viewBox="0 0 (\d+) `)
)

type pictureKey struct {
	name string
	px   int
	ink  ink
}

// pictures are the icons that were drawn already. A new look empties it, so it
// holds one size and a few colours of each.
var pictures = map[pictureKey]*ui.Bitmap{}

func icon(r *ui.Renderer, b ui.Rect, name string, c ink) {
	key := pictureKey{name, int(math.Ceil(b.W * r.Scale())), c}
	pic, drawn := pictures[key]
	if !drawn {
		pic = rasterised(key)
		pictures[key] = pic
	}
	if pic != nil {
		_ = r.DrawBitmap(onPixels(b, key.px, r.Scale()), pic, ui.ImageFill, 0)
	}
}

// onPixels is where a picture of so many pixels stands, so that each of its pixels falls
// on one of the screen. Half a pixel off, every edge of it is smeared over two.
func onPixels(b ui.Rect, px int, scale float64) ui.Rect {
	side := float64(px) / scale
	return ui.Rect{X: math.Round(b.X*scale) / scale, Y: math.Round(b.Y*scale) / scale, W: side, H: side}
}

func rasterised(key pictureKey) *ui.Bitmap {
	raw, err := iconFiles.ReadFile("icons/" + key.name + ".svg")
	if err != nil {
		return nil
	}
	view := ui.Rect{W: 24, H: 24}
	if m := boxOf.FindSubmatch(raw); m != nil {
		view.W, _ = strconv.ParseFloat(string(m[1]), 64)
		view.H = view.W
	}
	var layers []ui.VectorLayer
	for _, m := range pathOf.FindAllStringSubmatch(string(raw), -1) {
		p, err := ui.ParseVectorPath(m[1])
		if err != nil || strings.Contains(m[0], `fill="none"`) {
			continue
		}
		layers = append(layers, ui.VectorLayer{Path: p, Color: key.ink})
	}
	pic, err := ui.RasterizeVector(key.px, key.px, view, 0, layers...)
	if err != nil {
		return nil
	}
	return pic
}

func glyph(name string, side float64, c func(*Theme) ink) ui.Element {
	return paint(side, side, func(r *ui.Renderer, b ui.Rect) { icon(r, b, name, c(th)) })
}

// ---- words

type fitKey struct {
	s           string
	size, width float64
	weight      int
}

// fitted remembers what a text was shortened to, so a row that is painted again
// costs one look and not a measurement of every letter. It is emptied when it
// is full.
var fitted = map[fitKey]string{}

const mostFitted = 2048

func fit(r *ui.Renderer, s string, size float64, weight int, width float64) string {
	key := fitKey{s, size, width, weight}
	if got, known := fitted[key]; known {
		return got
	}
	if len(fitted) >= mostFitted {
		clear(fitted)
	}
	got := s
	if w, _ := r.Measure(s, size, weight); w > width {
		runes := []rune(s)
		n := sort.Search(len(runes), func(n int) bool {
			w, _ := r.Measure(string(runes[:n+1])+"...", size, weight)
			return w > width
		})
		got = strings.TrimRight(string(runes[:n]), " ") + "..."
	}
	fitted[key] = got
	return got
}

// words is how a line of text is written.
type words struct {
	size   float64
	weight int
	ink    ink
}

// write puts a line of text in a row, shortened to the width it has.
func write(r *ui.Renderer, x, y, w float64, s string, as words) {
	r.Text(ui.Rect{X: x, Y: y, W: w, H: as.size * paintedLine * textScale}, fit(r, s, as.size, as.weight, w), as.size, as.weight, as.ink, false)
}

// writeEnd is a line of text that ends at x, for numbers under one another. It
// hands back where the text begins.
func writeEnd(r *ui.Renderer, x, y float64, s string, as words) float64 {
	w, _ := r.Measure(s, as.size, as.weight)
	write(r, x-w, y, w+4, s, as)
	return x - w
}

// ---- the picture of a file

// Sheet is what the picture of a file says: its ending, a drawing of what such a file
// holds, and the kind that gives both a colour.
type Sheet struct {
	Ending, Symbol string
	Kind           catalog.Kind
}

// SheetOf is the picture of a format.
func SheetOf(f catalog.Format) Sheet { return Sheet{f.Sheet, f.Symbol, f.Kind} }

// draw is a sheet of paper with a folded corner, the drawing on it, and the ending in a
// band across it. A small one is the drawing alone: it stands in a row beside the name of
// the file, which ends the same.
func (s Sheet) draw(r *ui.Renderer, b ui.Rect, under ink) {
	c, symbol := th.kinds[s.Kind], "formats/"+s.Symbol
	if b.W < leastSheet {
		icon(r, inside(b, b.W-1), symbol, c)
		return
	}
	fold := b.W * 0.3
	r.Fill(b, corner(cornerSmall), th.sheetOn(under, c))
	r.Border(b, corner(cornerSmall), 1, mix(under, c, 0.55))
	r.Polygon([][2]float64{{b.X + b.W - fold - 1, b.Y - 1}, {b.X + b.W + 1, b.Y - 1}, {b.X + b.W + 1, b.Y + fold + 1}}, under)
	r.Polygon([][2]float64{{b.X + b.W - fold - 1, b.Y}, {b.X + b.W, b.Y + fold + 1}, {b.X + b.W - fold - 1, b.Y + fold + 1}}, mix(under, c, 0.75))
	// The drawing stands a little to the left, clear of the folded corner.
	side := math.Round(b.W * 0.52)
	icon(r, ui.Rect{X: b.X + b.W*0.44 - side/2, Y: b.Y + b.H*0.12, W: side, H: side}, symbol, c)
	band := ui.Rect{X: b.X - bandOut, Y: b.Y + b.H*0.62, W: b.W + 2*bandOut, H: math.Round(b.H * 0.31)}
	r.Fill(band, corner(cornerBand), c)
	ending := strings.ToUpper(s.Ending)
	size := b.W * 0.29
	for ; size > 6; size -= 0.5 {
		if w, _ := r.Measure(ending, size, weightSheet); w <= b.W+2 {
			break
		}
	}
	r.Text(band, ending, size, weightSheet, th.onBand(), true)
}

// Picture is the sheet beside a name.
func (s Sheet) Picture(large bool) Element {
	of, under := sheetCard, func() ink { return th.card }
	if large {
		of, under = sheetHead, func() ink { return th.window }
	}
	return Element{paint(of.wide+2*bandOut, of.high, func(r *ui.Renderer, b ui.Rect) {
		s.draw(r, ui.Rect{X: b.X + bandOut, Y: b.Y, W: of.wide, H: of.high}, under())
	})}
}

// Spot is the picture beside the name of what is no file: a mark on a square of the
// accent.
func Spot(name string) Element {
	return Element{paint(sizeHead, sizeHead, func(r *ui.Renderer, b ui.Rect) {
		r.Fill(b, th.control+4, th.accentWash)
		icon(r, inside(b, sizeIconRail), name, th.accent)
	})}
}

// ---- marks

// Mark is a short word in its own colour, such as what a system should do with
// a file.
type Mark struct {
	Says string
	Tone Tone
}

func (m Mark) draw(r *ui.Renderer, x, y float64, under ink) {
	c := m.Tone.ink(th)
	w, _ := r.Measure(m.Says, textCaption, weightStrong)
	b := ui.Rect{X: x, Y: y, W: w + 18, H: math.Round(down(22))}
	r.Fill(b, corner(b.H/2), th.markOn(under, c))
	if th.strong {
		r.Border(b, corner(b.H/2), 1, c)
	}
	r.Text(b, m.Says, textCaption, weightStrong, c, true)
}

// Element is the mark on a card.
func (m Mark) Element() Element {
	return Element{paint(100, down(24), func(r *ui.Renderer, b ui.Rect) { m.draw(r, b.X, b.Y, th.card) }).AccessibleName(m.Says).Fluid()}
}

// opens says that a row opens something.
func opens(r *ui.Renderer, b ui.Rect) {
	x, y := b.X+b.W-18, b.Y+b.H/2
	r.Stroke([][2]float64{{x, y - 4.5}, {x + 4.5, y}, {x, y + 4.5}}, 1.6, th.faint)
}
