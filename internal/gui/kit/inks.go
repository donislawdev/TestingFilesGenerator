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
	for i, c := range t.kinds {
		add(fmt.Sprintf("ending on a sheet, kind %d", i), c, t.sheetOn(t.card, c))
		add(fmt.Sprintf("ending on a large sheet, kind %d", i), c, t.sheetOn(t.window, c))
	}
	return append(all, Reading{"question mark", mix(t.card, t.faint, 0.75), t.card, leastPicture})
}
