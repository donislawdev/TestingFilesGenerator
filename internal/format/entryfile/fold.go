package entryfile

import (
	"bytes"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// Fold is how a format goes on with a line that is too long: iCalendar and
// vCard break it and open the next one with a space, and quoted-printable ends
// it with an equals sign.
type Fold struct {
	// Join is what stands between two parts of one line: the characters in
	// front of the break, the break, and what opens the next line.
	Join string
	// Width is the most bytes a line holds before Join, the characters that
	// open a continued line included. Zero means a line has no limit.
	Width int
}

// FoldedLine is the most octets a line of iCalendar and of vCard holds, the
// break left out (RFC 5545 section 3.1, RFC 6350 section 3.2).
const FoldedLine = 75

var escapes = strings.NewReplacer(`\`, `\\`, ",", `\,`, ";", `\;`)

// Escaped is text as a value of iCalendar and vCard writes it.
func Escaped(text string) string { return escapes.Replace(text) }

// Line is a whole line, broken where it is too long.
func (f Fold) Line(text string) string {
	if len(text) <= f.Width {
		return text
	}
	return string(f.wrap(nil, []byte(text)))
}

// later is how much text a continued line has room for.
func (f Fold) later() int {
	return f.Width - (len(f.Join) - 1 - strings.LastIndexByte(f.Join, '\n'))
}

// wrap adds text to a line that already holds something, broken wherever the
// line would grow past the limit.
func (f Fold) wrap(dst, text []byte) []byte {
	if f.Width == 0 {
		return append(dst, text...)
	}
	room := f.Width - columnOf(dst)
	for len(text) > room {
		dst = append(append(dst, text[:room]...), f.Join...)
		text, room = text[room:], f.later()
	}
	return append(dst, text...)
}

// exactly is words that take n bytes with the breaks counted in, for a line
// that already holds column bytes.
//
// The breaks are counted from the total rather than placed as the text goes,
// because a text one byte past the limit needs a break that costs more than
// the byte. There the last break comes earlier, so the last line always holds
// something.
func (f Fold) exactly(n int64, column int) []byte {
	if n <= 0 {
		return nil
	}
	room := int64(f.Width - column)
	if f.Width == 0 || n <= room {
		return core.AppendFiller(nil, words, n, nil)
	}
	later, join := int64(f.later()), int64(len(f.Join))
	breaks := (n - room + join + later - 1) / (join + later)
	text := core.AppendFiller(nil, words, n-breaks*join, nil)

	out := make([]byte, 0, n)
	for ; breaks > 0; breaks-- {
		// Every line still to come keeps at least one byte of the text.
		take := min(room, int64(len(text))-breaks)
		out = append(append(out, text[:take]...), f.Join...)
		text, room = text[take:], later
	}
	return append(out, text...)
}

// columnOf is how many bytes the last line of text holds.
func columnOf(text []byte) int { return len(text) - 1 - bytes.LastIndexByte(text, '\n') }
