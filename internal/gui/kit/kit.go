// Package kit is every part the window is made of: its sizes, its themes and its
// controls.
//
// It is the one package that knows the drawing library. A screen puts parts
// together and hands over what they show as data, so another library, or
// another version of this one, is a change of this package and of no screen.
//
// A part is made here once and used everywhere. The catalogue in pieces.go
// shows each of them in every state it has.
package kit

import (
	ui "github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Element is a part of a screen. What is in it is the business of this package.
type Element struct{ e ui.Element }

// Column puts parts one under another.
func Column(gap Gap, parts ...Element) Element { return Element{col(gap, bare(parts)...)} }

// Row puts parts beside each other, level with one another.
func Row(gap Gap, parts ...Element) Element { return Element{row(gap, bare(parts)...)} }

// Beside puts tall parts beside each other, each as tall as the place.
func Beside(gap Gap, parts ...Element) Element {
	return Element{row(gap, bare(parts)...).Align(ui.AlignStretch).Fluid()}
}

// Space takes the room between two parts, so they stand at both ends.
func Space() Element { return Element{ui.FlexRow().Grow(1)} }

// Grow gives a part the room that is left.
func (p Element) Grow() Element { return Element{p.e.Grow(1)} }

// Wide makes a part as wide as its place, and keeps its height.
func (p Element) Wide() Element { return Element{p.e.Fluid().NoShrink()} }

// Narrow keeps a part as wide as it is when the others need room.
func (p Element) Narrow() Element { return Element{col(0, p.e).NoShrink()} }

// Fill makes a part as large as its place.
func (p Element) Fill() Element { return Element{p.e.Fill()} }

// Share gives a part an even share of a row, whatever is in it.
func (p Element) Share() Element { return Element{p.e.Grow(1).Basis(ui.Px(0))} }

// Off shows a control that cannot be used now.
func (p Element) Off(off bool) Element { return Element{p.e.Disabled(off)} }

// Named gives a part a name it can be found by.
func (p Element) Named(id string) Element { return Element{p.e.ID(id)} }

func bare(parts []Element) []ui.Element {
	out := make([]ui.Element, len(parts))
	for i, p := range parts {
		out[i] = p.e
	}
	return out
}

func col(gap Gap, e ...ui.Element) ui.Element { return ui.FlexColumn(e...).Gap(float64(gap)) }

func row(gap Gap, e ...ui.Element) ui.Element {
	return ui.FlexRow(e...).Gap(float64(gap)).Align(ui.AlignCenter)
}

// ---- words

func say(s string, size float64, weight int) ui.Element {
	return ui.Text(s).FontSize(size).Weight(weight)
}

func hint(s string) ui.Element    { return ui.Text(s).FontSize(textBody).Muted() }
func caption(s string) ui.Element { return ui.Text(s).FontSize(textCaption).Muted() }
func titled(s string) ui.Element  { return say(s, textStrong, weightStrong) }

// Title is the name of a block.
func Title(s string) Element { return Element{titled(s)} }

// Hint is a sentence that explains.
func Hint(s string) Element { return Element{hint(s)} }

// Caption is the small print beside or over something.
func Caption(s string) Element { return Element{caption(s)} }

// Fact is a name over its value, such as a size or a folder.
func Fact(name, value string) Element {
	return Element{col(2, caption(name), ui.Text(value).FontSize(textBody).Fluid()).Fluid()}
}

// Good is a short sentence that everything is well, with a tick before it.
func Good(s string) Element {
	return Element{row(GapS, glyph("check", sizeIcon, Fine.ink), say(s, textBody, weightLabel).Color(th.good).Grow(1)).Fluid()}
}

// Answers is a few marks under each other, on a card.
func Answers(all ...Mark) Element {
	parts := make([]ui.Element, len(all))
	for i, m := range all {
		parts[i] = m.Element().e
	}
	return Element{col(GapXS, parts...).Fluid()}
}

// Line parts two blocks of one card.
func Line() Element { return Element{ui.NewSeparator().Fluid()} }

// ---- the frame of a screen

// Heading is the first line of a screen: its name, a sentence, and what can be
// done with the whole of it.
func Heading(title, body string, right ...Element) Element {
	return heading([]ui.Element{say(title, textTitle, weightHead), hint(body)}, right)
}

// HeadingOver is a heading with one more line, such as the folder it is about.
func HeadingOver(title, body string, under Element, right ...Element) Element {
	return heading([]ui.Element{say(title, textTitle, weightHead), hint(body), under.e}, right)
}

func heading(lines []ui.Element, right []Element) Element {
	return Element{row(GapM, append([]ui.Element{col(GapXS, lines...).Grow(1)}, bare(right)...)...).Fluid().NoShrink()}
}

// Screen is the frame of a screen. The last part takes the room that the others
// leave, and everything above it ends where the rows of a list under it end.
func Screen(parts ...Element) Element {
	in := bare(parts)
	for i := range in[:len(in)-1] {
		in[i] = ends(in[i])
	}
	return Element{col(GapL, in...).Padding(edgeXL, edgeXL-lane, edgeXL, edgeXL).Fill()}
}

// Subject is what a form is about: its picture, its name with a line under it, and what can
// be done with it. The buttons go under the name where both do not fit beside each other.
func Subject(picture Element, name string, under Element, buttons ...Element) Element {
	about := row(GapM, picture.e, col(2, say(name, textName, weightHead), under.e).Grow(1).Basis(ui.Px(0)))
	return Element{row(GapM, about.Grow(1).Basis(ui.Px(size.set)), row(GapS, bare(buttons)...).NoShrink()).Wrap().Fluid().NoShrink()}
}

// BesideList is a list and what stands beside it, as the last part of a screen.
func BesideList(parts ...Element) Element {
	return Element{row(GapL, bare(parts)...).Align(ui.AlignStretch).Padding(0, lane, 0, 0).Grow(1).Fluid()}
}

// Workbench is a screen with a bar under it: what is worked on, and what will
// come of it.
func Workbench(body, bar Element) Element {
	return Element{col(0, col(GapL, body.e.Grow(1)).Padding(edgeXL, edgeXL, 0, edgeXL).Grow(1).Fluid(), col(0, bar.e).ID(idFoot).Fluid().NoShrink()).Fill()}
}

// AboveBar is what is worked on when the last part of it is a list, which ends
// before the bar does. A form ends under it, so that is Scroll.
func AboveBar(parts ...Element) Element {
	return Element{col(GapL, bare(parts)...).Padding(0, 0, edgeL, 0).Fill()}
}

// Bar is the strip at the bottom of a workbench.
func Bar(parts ...Element) Element {
	return Element{row(GapM, bare(parts)...).Height(ui.Px(size.bar)).Padding(0, edgeXL, 0, edgeXL).
		Background(ui.Solid(ui.ColorCard)).Border(1, ui.Solid(ui.ColorBorder)).Fluid().NoShrink()}
}

// Told is a sentence in a bar with a smaller line under it. It gives way before
// the buttons do.
func Told(what string, under Element) Element {
	return Element{col(3, titled(what).Truncate(), under.e.Fluid()).Grow(1).Basis(ui.Px(0))}
}

// ToldWith is a sentence in a bar with how far something is under it, from 0 to 1.
func ToldWith(what, note string, part float64) Element {
	return Element{col(GapS, row(GapM, titled(what).NoShrink(), hint(note).Truncate()).Fluid(), ui.NewProgress(part).Fluid()).Fluid()}
}

// ---- blocks

// Card is a block with a line around it.
func Card(parts ...Element) Element { return Element{card(bare(parts)...)} }

func card(e ...ui.Element) ui.Element {
	return col(GapM, e...).Background(ui.Solid(ui.ColorCard)).Border(1, ui.Solid(th.edge())).Radius(th.corner).Padding(edgeCard).Fluid().NoShrink()
}

// SideCard is a card in the column on the right. It is as tall as what it holds,
// and never taller than the window: a list in it scrolls instead.
func SideCard(parts ...Element) Element {
	all := bare(parts)
	for i, e := range all {
		// A list has a least height, and it alone gives way.
		if !givesWay(e) {
			all[i] = e.NoShrink()
		}
	}
	return Element{card(all...).Width(ui.Px(size.side)).NoShrink().MaxHeight(ui.Percent(100)).AlignSelf(ui.AlignStart)}
}

// Aside is a card on the right that no part of can give way, such as what is known
// about one file. When it is taller than the window it scrolls, under a name.
func Aside(name string, parts ...Element) Element {
	held := scroller(name, col(0, card(bare(parts)...)).Padding(0, lane, 0, 0).Fluid())
	return Element{col(0, held.Fluid().Grow(1)).Width(ui.Px(size.side+lane)).Margin(0, -lane, 0, 0).Grow(1)}
}

func givesWay(e ui.Element) bool {
	return e.Widget.Flex != nil && e.Widget.Flex.MinHeight != (ui.Length{})
}

// SetColumn is the column on the left, for the parts of a set.
func SetColumn(name string, parts ...Element) Element {
	// In a column of its own: a Slot names what it holds, and the list is known by its name.
	held := scroller(name, col(GapS, bare(parts)...).Fluid())
	return Element{col(0, held.Fluid().Grow(1)).Width(ui.Px(size.set + lane)).Grow(1)}
}

// Following is what comes after something and may be nothing. The space before it belongs to
// it, so nothing takes none.
func Following(parts ...Element) Element {
	if len(parts) == 0 {
		return Element{col(0)}
	}
	return Element{col(GapL, bare(parts)...).Padding(float64(GapL), 0, 0, 0).Fluid().NoShrink()}
}

// GroupInSet is the name of a group of rows in that column, apart from the one before it.
func GroupInSet(name string) Element {
	return Element{ends(col(0, caption(name)).Padding(edgeS, 0, 0, 0).Fluid())}
}

// InSetColumn is a part of that column that is no list. It ends where the rows
// of its lists end.
func InSetColumn(p Element) Element { return Element{ends(p.e)} }

// Scroll is a tall block that scrolls in its place, under a name.
func Scroll(name string, p Element) Element {
	return Element{scroller(name, p.e.Fluid().Padding(0, laneOfForm, edgeL, 0)).Grow(1).Fill()}
}

// Tone is what a message or a mark is about.
type Tone int

const (
	Fine Tone = iota
	Careful
	Bad
	// Plain is something to know that is neither good nor bad.
	Plain
)

func (t Tone) ink(in *Theme) ink {
	switch t {
	case Careful:
		return in.warn
	case Bad:
		return in.bad
	case Plain:
		return in.soft
	case Fine:
	}
	return in.good
}

// Picture is the sign of a tone, in its colour.
func (t Tone) Picture() Element { return Element{glyph(t.sign(), sizeIconLarge, t.ink)} }

func (t Tone) sign() string {
	switch t {
	case Fine:
		return "check"
	case Plain:
		return "info"
	case Careful, Bad:
	}
	return "warning"
}

// Notice stays until it is dealt with: what happened, what is safe, and what can
// be done about it.
func Notice(tone Tone, title, body string, buttons ...Element) Element {
	return NoticeOf(tone, Saying(title, body), buttons...)
}

// Saying is a sentence with a smaller one under it, or on its own.
func Saying(title, body string) Element {
	says := []ui.Element{titled(title)}
	if body != "" {
		says = append(says, hint(body))
	}
	return Element{col(2, says...).Fluid()}
}

// NoticeOf is a notice whose words are a part of their own, so they can change
// while a person presses a button beside them.
func NoticeOf(tone Tone, says Element, buttons ...Element) Element {
	in := append([]ui.Element{tone.Picture().e, says.Share().e}, bare(buttons)...)
	ground, edge := th.noticeOf(tone.ink(th))
	return Element{row(GapL, in...).Background(ui.Solid(ground)).Border(1, ui.Solid(edge)).
		Radius(th.corner).Padding(edgeNoticeY, edgeL, edgeNoticeY, edgeL).Fluid().NoShrink()}
}

// Nothing fills a place that has nothing to show: why, and what to do about it.
func Nothing(picture, title, body string, buttons ...Element) Element {
	return Element{col(GapM,
		paint(sizeSpot, sizeSpot, func(r *ui.Renderer, b ui.Rect) {
			r.Fill(b, corner(sizeSpot/2), mix(th.window, th.accent, 0.12))
			icon(r, inside(b, sizeSpotIcon), picture, th.accent)
		}),
		say(title, textHead, weightHead),
		hint(body).MaxWidth(ui.Px(widthNothing)).TextAlign(ui.TextAlignCenter),
		row(GapS, bare(buttons)...).Margin(edgeS, 0, 0, 0),
	).Fill().Align(ui.AlignCenter).Justify(ui.JustifyCenter).Padding(0, 0, edgeNothing, 0)}
}
