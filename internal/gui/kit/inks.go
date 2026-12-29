package kit

import "fmt"

// What is written on what. A ground that is mixed from two colours is mixed here
// and nowhere else, so the painters and the guard on contrast speak of one colour.

// sheetOn is the paper of a picture of a file, on what it lies on.
func (t *Theme) sheetOn(under, c ink) ink {
	if t.Dark {
		return mix(under, c, 0.2)
	}
	return mix(under, c, 0.13)
}

// onBand is the ending of a file on a band in the colour of its kind. The window is the
// darkest ground of a dark theme and nearly the lightest of a light one.
func (t *Theme) onBand() ink { return t.window }

// atRest is a picture on a card that can be pressed and is not under the mouse: a question
// mark, or the empty star of a tile.
func (t *Theme) atRest() ink { return mix(t.card, t.faint, 0.75) }

// outlined is a button that is not the main one: a ground a little off the card, and an
// edge that is seen on a card and on the window alike. Without them it is words on the
// card, and nobody knows it can be pressed. A field that can be typed in has the edge too.
func (t *Theme) outlined() (fill, edge ink) {
	switch {
	case t.strong:
		return t.card, t.line
	case t.Dark:
		return mix(t.card, t.ink, 0.10), mix(t.card, t.ink, 0.40)
	}
	return mix(t.card, t.ink, 0.03), mix(t.card, t.ink, 0.56)
}

// markOn is the ground of a short word in its own colour.
func (t *Theme) markOn(under, c ink) ink { return mix(under, c, 0.16) }

// noticeOf is the ground of a message and the line around it.
func (t *Theme) noticeOf(c ink) (ground, edge ink) {
	return mix(t.card, c, 0.10), mix(t.card, c, 0.55)
}

// Reading is something a person has to read: its colour, what it stands on, and
// the least contrast between the two.
type Reading struct {
	What          string
	Words, Ground ink
	Least         float64
}

// The least contrast of a text, of a picture that says something, and of a text in
// a theme made for people who need more (WCAG 2.2, 1.4.3, 1.4.11 and 1.4.6).
const (
	leastText    = 4.5
	leastPicture = 3
	leastStrong  = 7
)

// Readings are all of them. A colour a screen writes in stands here with every
// ground it is written on.
func (t *Theme) Readings() []Reading {
	least := leastText
	if t.strong {
		least = leastStrong
	}
	var all []Reading
	add := func(what string, words, ground ink) { all = append(all, Reading{what, words, ground, least}) }
	grounds := map[string]ink{"window": t.window, "side": t.side, "card": t.card, "raised": t.raised, "field": t.field}
	for ground, on := range grounds {
		for name, c := range map[string]ink{"ink": t.ink, "soft": t.soft, "faint": t.faint, "accent": t.accent} {
			add(name+" on "+ground, c, on)
		}
	}
	for name, c := range map[string]ink{"good": t.good, "warn": t.warn, "bad": t.bad} {
		add(name+" on card", c, t.card)
		add(name+" on window", c, t.window)
		add("mark "+name, c, t.markOn(t.card, c))
		ground, _ := t.noticeOf(c)
		add("title of a message, "+name, t.ink, ground)
		add("body of a message, "+name, t.soft, ground)
	}
	fill, word := t.chosen()
	add("chosen", word, fill)
	fill, word = t.button()
	add("main button", word, fill)
	add("button that deletes", t.window, t.bad)
	fill, edge := t.outlined()
	add("button", t.ink, fill)
	add("knob of a switch that is on", t.onAccent, t.accent)
	for i, c := range t.kinds {
		add(fmt.Sprintf("ending on its band, kind %d", i), t.onBand(), c)
		for ground, on := range map[string]ink{"card": t.card, "window": t.window, "chosen row": t.accentWash} {
			all = append(all, Reading{fmt.Sprintf("drawing on a sheet on the %s, kind %d", ground, i), c, t.sheetOn(on, c), leastPicture},
				Reading{fmt.Sprintf("drawing alone on the %s, kind %d", ground, i), c, on, leastPicture})
		}
	}
	return append(all, Reading{"picture at rest", t.atRest(), t.card, leastPicture},
		Reading{"edge of a button on a card", edge, t.card, leastPicture}, Reading{"edge of a button on the window", edge, t.window, leastPicture})
}
