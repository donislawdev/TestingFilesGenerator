package kit

import (
	"strconv"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The parts of a page that is read and not filled in.

// Page is such a page: blocks under each other, no wider than a line is easy to follow,
// scrolled under a name.
func Page(name string, parts ...Element) Element {
	return Scroll(name, Element{col(0, col(GapL, bare(parts)...).Fluid().MaxWidth(ui.Px(size.page))).Fluid()})
}

// Paragraph is a sentence or a few of them.
func Paragraph(s string) Element { return Element{ui.Text(s).FontSize(textBody).Fluid()} }

// Steps is what to do, one thing after another.
func Steps(says []string) Element {
	rows := make([]ui.Element, len(says))
	for i, s := range says {
		number := row(0, say(strconv.Itoa(i+1), textBody, weightStrong).Color(th.accent)).Justify(ui.JustifyCenter).
			Size(down(stepMark), down(stepMark)).Radius(down(stepMark) / 2).Background(ui.Solid(th.accentWash)).NoShrink()
		rows[i] = row(GapM, number, ui.Text(s).FontSize(textBody).Grow(1).Basis(ui.Px(0)).Padding(down(stepText), 0, 0, 0)).Align(ui.AlignStart).Fluid()
	}
	return Element{col(GapM, rows...).Fluid()}
}

// Bullets are things of one kind, in no order.
func Bullets(says []string) Element {
	rows := make([]ui.Element, len(says))
	for i, s := range says {
		dot := paint(bullet, bullet, func(r *ui.Renderer, b ui.Rect) { r.Fill(b, bullet/2, th.accent) })
		rows[i] = row(GapM, dot.Margin(mid(bulletAt, bullet), 0, 0, 0), ui.Text(s).FontSize(textBody).Grow(1).Basis(ui.Px(0))).Align(ui.AlignStart).Fluid()
	}
	return Element{col(GapS, rows...).Fluid()}
}

// Meaning is a thing with a sentence beside it.
type Meaning struct {
	Of   Element
	Says string
}

// Meanings are such things under each other. The sentences begin at one line, and each is
// level with what it is about.
func Meanings(rows ...Meaning) Element {
	out := make([]ui.Element, len(rows))
	for i, m := range rows {
		out[i] = row(GapM, row(0, m.Of.e).Width(ui.Px(size.label)).NoShrink(), hint(m.Says).Grow(1).Basis(ui.Px(0))).Align(ui.AlignBaseline).Fluid()
	}
	return Element{col(GapM, out...).Fluid()}
}

// Known is a thing that was found out: its name, its value, and what can be done with that.
type Known struct {
	Name, Value string
	Buttons     []Element
}

// Findings are such things under each other, for a place with room for a name and its value
// on one line.
func Findings(rows ...Known) Element {
	out := make([]ui.Element, len(rows))
	for i, k := range rows {
		line := append([]ui.Element{hint(k.Name).Width(ui.Px(size.pick)).NoShrink(), ui.Text(k.Value).FontSize(textBody).Grow(1).Basis(ui.Px(0))}, bare(k.Buttons)...)
		out[i] = row(GapL, line...).Fluid()
	}
	return Element{col(GapM, out...).Fluid()}
}

// Word is a word from the screen that a sentence beside it explains.
func Word(s string) Element { return Element{say(s, textBody, weightStrong)} }

// Keycap is a key, or a few pressed together, in the frame that tells them from words.
func Keycap(keys string) Element {
	fill, edge := th.outlined()
	return Element{row(0, say(keys, textCaption, weightStrong)).Padding(keyEdgeY, keyEdgeX, keyEdgeY, keyEdgeX).
		Background(ui.Solid(fill)).Border(1, ui.Solid(edge)).Radius(corner(cornerSmall)).NoShrink()}
}
