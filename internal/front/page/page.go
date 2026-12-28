// Package page is what a form shows, as data.
//
// A form says "a field named Pages, a number, 1 to 5000, holding 3" and knows
// nothing of what draws it. Every surface with a screen - the window, and the
// one for a terminal - holds one table from the kind of a field to a control
// of its own, so a format that gains a setting gains it on every screen with
// no code written for any of them.
package page

import "slices"

// Kind is what a field holds. A surface has one control for each.
type Kind int

const (
	// Text is words of any length: a file name, a purpose, a password.
	Text Kind = iota
	// Number is a number, a size or a length of time. The box is short, and
	// what the field accepts stands beside it.
	Number
	// Choice is one of many values.
	Choice
	// Few is one of up to four short values, all of them on the screen.
	Few
	// Switch is on or off, and its value is "true" or "false".
	Switch
	kinds
)

// Kinds is every kind there is, for the guard that asks each surface for a
// control of each.
func Kinds() []Kind {
	out := make([]Kind, 0, kinds)
	for k := Kind(0); k < kinds; k++ {
		out = append(out, k)
	}
	return out
}

// Option is one value of a choice and the words for it.
type Option struct{ Value, Label string }

// Fix is a repair of a wrong value in one press.
type Fix struct{ Label, Value string }

// Field is one setting.
type Field struct {
	// At is the address a refusal names the setting by, such as
	// targets[1].size. It is also what a surface hands back with a new value.
	At   string
	Name string
	// Help is the whole explanation, behind the question mark.
	Help string
	Kind Kind
	// Value is what is in the control now. Empty means nobody stated it.
	Value string
	// Empty is what the box says while it holds nothing.
	Empty string
	// Beside stands next to a short box: what it accepts, or what it comes to.
	Beside  string
	Options []Option
	// Problem is what is wrong with the value, and Fixes put it right.
	Problem string
	Fixes   []Fix
	// Shapes says that another value of this field changes which fields there
	// are, so a surface lays the form out again after it.
	Shapes bool
}

// Group is fields that belong together. A group with a title opens and
// closes, and Note names what is inside while it is closed.
type Group struct {
	ID, Title, Note string
	Fields          []Field
	// Hidden says which settings are not shown now and what would show them.
	Hidden string
	// InRow puts the fields beside each other, for a row of a small table.
	// Drop is then the address that takes the row away.
	InRow bool
	Drop  string
}

// Card is one block of a form.
type Card struct {
	ID, Title string
	// Says is a sentence under the title, for a card that needs one.
	Says   string
	Groups []Group
	// More adds a row to the card: the words on the button and the address.
	More   string
	MoreAt string
}

// Wrong is the first field of a form that holds a wrong value, or nothing.
func Wrong(cards []Card) (Field, bool) {
	for _, c := range cards {
		if f, wrong := c.wrong(); wrong {
			return f, true
		}
	}
	return Field{}, false
}

func (c Card) wrong() (Field, bool) {
	for _, g := range c.Groups {
		if f, wrong := g.wrong(); wrong {
			return f, true
		}
	}
	return Field{}, false
}

func (g Group) wrong() (Field, bool) {
	at := slices.IndexFunc(g.Fields, func(f Field) bool { return f.Problem != "" })
	if at < 0 {
		return Field{}, false
	}
	return g.Fields[at], true
}

// HoldsWrong says whether a group has to be open for a person to see what is
// wrong.
func (g Group) HoldsWrong() bool {
	_, wrong := g.wrong()
	return wrong
}
