package hand

import (
	"unicode/utf8"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"
	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	inter "github.com/donislawdev/TestingFilesGenerator/internal/gui/font"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// letters is how wide words are. The window asks the card that draws them, and a
// window without a card would give every word no width at all: nothing would wrap,
// nothing would be too long, and a guard on the layout would be asleep.
//
// It reads the same typeface, Inter, in its two weights, and takes the ones in
// between as the drawn typeface has them. Compared with the real window by
// tools/probes/handcheck.
type letters struct {
	regular, bold *sfnt.Font
	buf           sfnt.Buffer
	tree          *ui.UI
	widths        map[rune][2]float64
}

func newLetters(tree *ui.UI) (*letters, error) {
	l := &letters{tree: tree, widths: map[rune][2]float64{}}
	var err error
	if l.regular, err = sfnt.Parse(inter.Regular); err != nil {
		return nil, err
	}
	l.bold, err = sfnt.Parse(inter.Bold)
	return l, err
}

// monoWidth is the width of every letter of the typeface with letters of one
// width, as a part of its size.
const monoWidth = 0.6

// wide is how wide a word is at a size and a weight.
func (l *letters) wide(word string, size float64, weight int, family ui.FontFamily) float64 {
	size *= l.tree.TextScale()
	if family == ui.MonospaceFont {
		return float64(utf8.RuneCountInString(word)) * monoWidth * size
	}
	heavier := float64(min(max(weight, 400), 700)-400) / 300
	sum := 0.0
	for _, r := range word {
		w := l.of(r)
		sum += w[0] + (w[1]-w[0])*heavier
	}
	return sum * size
}

// of is the width of a letter in both weights, at size one.
func (l *letters) of(r rune) [2]float64 {
	w, known := l.widths[r]
	if !known {
		w = [2]float64{l.in(l.regular, r), l.in(l.bold, r)}
		l.widths[r] = w
	}
	return w
}

// in is the width of a letter in one weight. A letter this typeface does not have
// comes from one of the system, where the widest are as wide as they are high.
func (l *letters) in(f *sfnt.Font, r rune) float64 {
	at, err := f.GlyphIndex(&l.buf, r)
	if err != nil || at == 0 {
		return 1
	}
	long, err := f.GlyphAdvance(&l.buf, at, fixed.I(1000), font.HintingNone)
	if err != nil {
		return 1
	}
	return float64(long) / 64 / 1000
}

// measure is the size something has by itself, as the window works it out for the
// kinds of things the kit is made of.
func (l *letters) measure(w *ui.Widget) (width, height float64) {
	family := w.FontFamily
	if family == "" {
		family = kit.Lettering()
	}
	switch w.Kind {
	case ui.ButtonKind:
		wide := l.wide(w.Text, 14, 500, family)
		if w.Variant != ui.Link {
			wide += 32
		}
		return wide, 36
	case ui.SwitchKind:
		return 32, 18.390625
	case ui.InputKind, ui.SelectKind:
		return 240, 36
	case ui.ToggleKind, ui.ToggleGroupKind:
		return l.wide(w.Text, 14, 500, family) + 32, 36
	case ui.ProgressKind:
		return 160, 8
	case ui.SeparatorKind:
		return 1, 1
	case ui.ImageKind:
		x, y := w.Image.Size()
		return float64(x), float64(y)
	default:
		size, weight := w.Size, w.Weight
		if size <= 0 {
			size = 14
		}
		if weight == 0 {
			weight = 400
		}
		return l.wide(w.Text, size, weight, family), ui.TextLineHeight(size)
	}
}
