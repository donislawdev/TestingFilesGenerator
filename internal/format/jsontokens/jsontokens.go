// Package jsontokens writes JSON a token at a time, for the formats whose files
// nest too deep to be written as one line of literals: GeoJSON and OTLP. Each
// adds the tokens of its own on top of these.
package jsontokens

import "strconv"

// Emitter appends JSON tokens with the whitespace a layout asks for.
//
// It appends into one slice rather than writing to a stream, because a closing
// record has to be measured before its padding is written, and because one
// allocation per token over a file of millions of numbers is a multiple of the
// file in garbage.
type Emitter struct {
	B []byte
	// Indent puts every element on a line of its own, and Depth is how many
	// containers are open.
	Indent bool
	Depth  int
	// Fresh is true right after a container opens, before its first element,
	// which is the one element not preceded by a comma.
	Fresh bool
}

// Indentation is enough spaces for the deepest token either format has: the
// value of an attribute of a span sits ten levels down, twenty spaces, and a
// number of a ring of a geometry collection nine.
const Indentation = "                                "

func (e *Emitter) newline() {
	e.B = append(e.B, '\n')
	e.B = append(e.B, Indentation[:2*e.Depth]...)
}

// Next is what comes before any element of a container - a member of an object
// or a value of an array.
func (e *Emitter) Next() {
	if !e.Fresh {
		e.B = append(e.B, ',')
	}
	e.Fresh = false
	if e.Indent {
		e.newline()
	}
}

// Open begins a container.
func (e *Emitter) Open(c byte) {
	e.B = append(e.B, c)
	e.Depth++
	e.Fresh = true
}

// Close ends a container that holds at least one element. An empty one is
// written by nothing here.
func (e *Emitter) Close(c byte) {
	e.Depth--
	if e.Indent {
		e.newline()
	}
	e.Fresh = false
	e.B = append(e.B, c)
}

// Key begins a member of an object.
func (e *Emitter) Key(k string) {
	e.Next()
	e.B = append(e.B, '"')
	e.B = append(e.B, k...)
	e.Colon()
}

// Colon ends the name of a member whose opening quote and letters are written.
func (e *Emitter) Colon() {
	e.B = append(e.B, '"', ':')
	if e.Indent {
		e.B = append(e.B, ' ')
	}
}

// Text is a string value. Every string these formats write comes from their
// own vocabularies, none of which needs escaping.
func (e *Emitter) Text(v string) {
	e.B = append(e.B, '"')
	e.B = append(e.B, v...)
	e.B = append(e.B, '"')
}

// Whole is a whole number.
func (e *Emitter) Whole(v int64) { e.B = strconv.AppendInt(e.B, v, 10) }
