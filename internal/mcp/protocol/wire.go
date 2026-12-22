package protocol

import (
	"bufio"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// longestLine is the longest message read. The largest thing an assistant sends
// is a recipe, which has a ceiling of its own far below this.
const longestLine = 4 << 20

// lines reads messages, one a line.
type lines struct {
	in *bufio.Reader
}

// next is the next line without its line break, and whether it was too long to
// keep. The rest of such a line is read and dropped, so the one after it is
// found where it starts. The error is the end of the input.
func (l lines) next() (line []byte, tooLong bool, err error) {
	for {
		part, err := l.in.ReadSlice('\n')
		if len(line)+len(part) > longestLine {
			tooLong, line = true, nil
		}
		if !tooLong {
			line = append(line, part...)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if err != nil && (len(line) > 0 || tooLong) {
			// The last line of the input may end without a line break.
			err = nil
		}
		return line, tooLong, err
	}
}

// writer sends messages. Answers come from several goroutines, and two written
// into each other would be two broken lines.
type writer struct {
	mu  sync.Mutex
	out io.Writer
	// gone is set once the client stopped reading.
	gone bool
}

// send writes one message and reports whether there is still somebody to read.
//
// In ASCII alone: every other character goes out as an escape, so a message is
// one line to every reader and no code page can change it on the way. A name
// that is not UTF-8, which Linux allows, goes out with the replacement character
// rather than not at all.
func (w *writer) send(m object) bool {
	text, err := json.Marshal(m, json.Deterministic(true), jsontext.AllowInvalidUTF8(true))
	if err != nil {
		text, _ = json.Marshal(refusal("", errorf(codeInternal, "the answer could not be written as JSON"), ""))
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.gone {
		return false
	}
	if _, err := w.out.Write(append(escaped(text, notASCII), '\n')); err != nil {
		w.gone = true
	}
	return !w.gone
}

// escaped is JSON with every character that is says yes to written as an
// escape. Outside its strings JSON is ASCII, so what is replaced always stands
// where an escape means the same character.
func escaped(text []byte, is func(rune) bool) []byte {
	out := make([]byte, 0, len(text))
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRune(text[i:])
		if is(r) {
			for _, unit := range utf16.Encode([]rune{r}) {
				out = fmt.Appendf(out, `\u%04x`, unit)
			}
		} else {
			out = append(out, text[i:i+size]...)
		}
		i += size
	}
	return out
}

func notASCII(r rune) bool { return r > unicode.MaxASCII }

// unseen is a character a reader does not see and a model does: one that turns
// a line around, or spells a sentence in letters no screen shows. In a file name
// from somewhere else it is where instructions are hidden.
func unseen(r rune) bool { return notASCII(r) && !unicode.IsPrint(r) }

// Clean is text from the other side as one line of at most longest characters:
// what a log line and an error may repeat of it. Characters that move a
// terminal's cursor or reorder a line are dropped.
func Clean(text string, longest int) string {
	kept := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case !unicode.IsPrint(r):
			return -1
		}
		return r
	}, text)
	runes := []rune(kept)
	if len(runes) <= longest {
		return kept
	}
	return string(runes[:longest]) + "..."
}
