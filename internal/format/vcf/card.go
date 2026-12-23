package vcf

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

// style is how this file writes a contact.
type style struct {
	entryfile.Values
	seed uint64
	fold entryfile.Fold
}

func styleOf(v entryfile.Values, seed uint64) style {
	s := style{Values: v, seed: seed}
	s.fold = s.folding()
	return s
}

func (s style) old() bool { return s.Of(Version) == V21 }

// folding is how a long line goes on. Version 2.1 breaks lines only where the
// text has a space, so its note is quoted-printable, which may break anywhere.
func (s style) folding() entryfile.Fold {
	if s.old() {
		return entryfile.Fold{Join: "=" + s.EOL(), Width: entryfile.FoldedLine}
	}
	return entryfile.Fold{Join: s.EOL() + " ", Width: entryfile.FoldedLine}
}

// property is a whole line with a text in it, in the way this version writes
// letters outside ASCII.
func (s style) property(name, value string) string {
	switch {
	case s.old() && !plain(value):
		return quoted(name+";CHARSET=UTF-8;ENCODING=QUOTED-PRINTABLE:", value, s.EOL())
	case len(name)+1+len(value) <= s.fold.Width:
		// One string rather than two: a card names thirty texts, and every
		// contact file builds them anew.
		return name + ":" + value + s.EOL()
	default:
		return s.fold.Line(name+":"+value) + s.EOL()
	}
}

func plain(text string) bool {
	return strings.IndexFunc(text, func(r rune) bool { return r > '~' }) < 0
}

// quoted is a line of quoted-printable. No line is longer than 76 characters
// and no letter of the text is cut in two.
func quoted(name, value, eol string) string {
	var b strings.Builder
	b.WriteString(name)
	column := len(name)
	for i := range len(value) {
		c := value[i]
		letter := string(rune(c))
		if c > '~' || c == '=' {
			letter = fmt.Sprintf("=%02X", c)
		}
		if column+len(letter) > entryfile.FoldedLine {
			b.WriteString("=" + eol)
			column = 0
		}
		b.WriteString(letter)
		column += len(letter)
	}
	return b.String() + eol
}

// card is one contact.
func (s style) card(label string) entryfile.Entry {
	people := entryfile.People(s.Of(entryfile.Letters))
	eol := s.EOL()
	before := []entryfile.Piece{entryfile.Text("BEGIN:VCARD" + eol + "VERSION:" + s.Of(Version) + eol)}
	if label != "" {
		before = append(before, entryfile.OnlyFirst(entryfile.Text(s.signed(label))))
	}
	before = append(before,
		// Drawn here and written nowhere: the line of the name is the first
		// place it stands, spelled in two other ways.
		entryfile.Drawn(people...),
		entryfile.Again(func(who string) string {
			given, family, _ := strings.Cut(who, " ")
			return s.property("N", family+";"+given+";;;") + s.property("FN", who)
		}, people...),
		s.oneOf("ORG", entryfile.Companies()),
		s.oneOf("TITLE", entryfile.Jobs(s.Of(entryfile.Letters))),
	)
	for i := range s.Number(Phones) {
		before = append(before, entryfile.Text(s.phone(i)), entryfile.Between(200, 989), entryfile.Text(" 555 01"), entryfile.Between(10, 99), entryfile.Text(eol))
	}
	before = append(before,
		entryfile.Text(s.mail()), entryfile.Number(), entryfile.Text("@example.com"+eol),
		s.oneOf("ADR", addresses(entryfile.Towns(s.Of(entryfile.Letters)))),
		entryfile.Text(s.picture()+"URL:https://example.com/people/"), entryfile.Number(), entryfile.Text(eol),
		entryfile.Text("REV:20260801T120000Z"+eol+"UID:"+s.uid()), number12(), entryfile.Text(eol),
	)
	note := "NOTE:"
	if s.old() {
		note = "NOTE;ENCODING=QUOTED-PRINTABLE:"
	}
	return entryfile.Entry{
		Before: append(before, entryfile.Text(note)),
		After:  []entryfile.Piece{entryfile.Text(eol + "END:VCARD" + eol)},
		Fold:   s.fold,
	}
}

// signed is the line that carries the label: which program made the card.
// Version 2.1 has no such property, and X- is how it takes one it does not
// know.
func (s style) signed(label string) string {
	name := "PRODID"
	if s.old() {
		name = "X-PRODID"
	}
	return s.property(name, entryfile.Escaped(label))
}

// oneOf is a whole line with one of these texts in it.
func (s style) oneOf(name string, values []string) entryfile.Piece {
	lines := make([]string, 0, len(values))
	for _, v := range values {
		lines = append(lines, s.property(name, v))
	}
	return entryfile.OneOf(lines...)
}

func addresses(towns []string) []string {
	out := make([]string, 0, len(towns))
	for i, town := range towns {
		out = append(out, ";;"+strconv.Itoa(12+i)+" Main Street;"+town+";;"+strconv.Itoa(10001+i*111)+";")
	}
	return out
}

// kinds are the numbers a contact has in turn.
var kinds = []string{"cell", "work", "home"}

func (s style) phone(i int) string {
	kind := kinds[i%len(kinds)]
	switch s.Of(Version) {
	case V21:
		return "TEL;" + strings.ToUpper(kind) + ":+1 "
	case V30:
		return "TEL;TYPE=" + strings.ToUpper(kind) + ":+1 "
	default:
		return "TEL;TYPE=" + kind + ":+1 "
	}
}

func (s style) mail() string {
	switch s.Of(Version) {
	case V21:
		return "EMAIL;INTERNET:person"
	case V30:
		return "EMAIL;TYPE=INTERNET:person"
	default:
		return "EMAIL:person"
	}
}

// uid is all of a contact's UUID but the last twelve digits, which are its
// number. The seed makes two files with the same numbers two sets of contacts.
func (s style) uid() string {
	h := fmt.Sprintf("%016x", s.seed)
	return "urn:uuid:" + h[:8] + "-" + h[8:12] + "-4" + h[12:15] + "-8" + h[15:] + "00-"
}

func number12() entryfile.Piece {
	return entryfile.Made(19, func(dst []byte, d *entryfile.Draw) []byte { return entryfile.Padded(dst, d.Number, 12) })
}

// portrait is a PNG of 16 by 16 pixels, two colours in quarters. Bytes rather
// than a picture drawn at run time, so a new compiler cannot move them (D11).
const portrait = "iVBORw0KGgoAAAANSUhEUgAAABAAAAAQAQMAAAAlPW0iAAAABlBMVEUfb+v/0z0BHsEEAAAAEUlEQVR42mPg/8CAFX3gx4oAfr8P8Sirg8kAAAAASUVORK5CYII="

func (s style) picture() string {
	if !s.On(Photo) {
		return ""
	}
	fold := entryfile.Fold{Join: s.EOL() + " ", Width: entryfile.FoldedLine}
	switch s.Of(Version) {
	case V21:
		// The empty line after the picture is how 2.1 ends one.
		return fold.Line("PHOTO;ENCODING=BASE64;PNG:"+portrait) + s.EOL() + s.EOL()
	case V30:
		return fold.Line("PHOTO;ENCODING=b;TYPE=PNG:"+portrait) + s.EOL()
	default:
		return fold.Line("PHOTO:data:image/png;base64,"+portrait) + s.EOL()
	}
}
